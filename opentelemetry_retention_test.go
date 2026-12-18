package anthropic_test

import (
	"context"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// heapAfterGC returns the bytes of live heap objects after a full collection.
func heapAfterGC() uint64 {
	var stats runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// queuedClient returns a client whose spans go to the queue of a batch span
// processor, as they do with an OTLP exporter, and stay there: the queue only
// exports when flush is called. flush returns how many spans it exported.
func queuedClient(t *testing.T, rt http.RoundTripper) (client anthropic.Client, flush func() int) {
	t.Helper()
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sdktrace.NewBatchSpanProcessor(exporter,
		sdktrace.WithBatchTimeout(time.Hour), sdktrace.WithMaxQueueSize(1024), sdktrace.WithMaxExportBatchSize(1024))))
	t.Cleanup(func() { provider.Shutdown(context.Background()) })
	client = anthropic.NewClient(
		option.WithAPIKey("key"),
		option.WithBaseURL("http://localhost:4010"),
		option.WithHTTPClient(&http.Client{Transport: rt}),
		option.WithMaxRetries(0),
		option.WithTracerProvider(provider),
	)
	return client, func() int {
		if err := provider.ForceFlush(context.Background()); err != nil {
			t.Fatal(err)
		}
		return len(exporter.GetSpans())
	}
}

// retainedPerSpan makes calls calls, each answered with the response that body
// returns for the call's index, and drops every result. Every span waits in the
// queue of a batch span processor meanwhile. It returns the heap that stays per
// span, and checks that every span was queued.
func retainedPerSpan(t *testing.T, calls, bodyBytes int, call func(anthropic.Client) error, body func(i int) (contentType, body string)) uint64 {
	t.Helper()
	i := 0
	client, flush := queuedClient(t, &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
		contentType, b := body(i)
		i++
		return respond(200, contentType, b).fn(req)
	}})
	// One call first, so that what the client allocates once is not counted.
	if err := call(client); err != nil {
		t.Fatal(err)
	}
	before := heapAfterGC()
	for range calls {
		if err := call(client); err != nil {
			t.Fatal(err)
		}
	}
	after := heapAfterGC()
	if got := flush(); got != calls+1 {
		t.Fatalf("exported %d spans, want %d", got, calls+1)
	}
	if after < before {
		return 0
	}
	return (after - before) / uint64(calls)
}

// largeMessageJSON returns the JSON of a Message whose text is n bytes. Its id
// and model are unique to i, so that no two responses share a string.
func largeMessageJSON(i, n int) string {
	return `{"id":"msg_` + strconv.Itoa(i) + `","type":"message","role":"assistant","model":"claude-served-` + strconv.Itoa(i) +
		`","content":[{"type":"text","text":"` + strings.Repeat("x", n) + `"}],"stop_reason":"end_turn",` +
		`"usage":{"input_tokens":1,"output_tokens":1,"service_tier":"standard"}}`
}

// TestOpenTelemetryMessageSpanDoesNotPinResponseBody checks that a span which
// outlives its call in the queue of a batch span processor, as it does before an
// OTLP exporter sends it, does not keep the response body alive. The response attributes, such as
// gen_ai.response.id and gen_ai.response.model, are read from the body: they
// must be copies, not substrings of it.
func TestOpenTelemetryMessageSpanDoesNotPinResponseBody(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	perSpan := retainedPerSpan(t, calls, bodyBytes, func(client anthropic.Client) error {
		_, err := client.Messages.New(context.Background(), messageParams())
		return err
	}, func(i int) (string, string) { return "application/json", largeMessageJSON(i, bodyBytes) })
	t.Logf("retained per span: %d bytes (body %d bytes)", perSpan, bodyBytes)
	if perSpan > bodyBytes/8 {
		t.Errorf("each span keeps %d bytes alive, the response body is %d bytes: its attributes pin the body", perSpan, bodyBytes)
	}
}

// TestOpenTelemetryBetaMessageSpanDoesNotPinResponseBody is
// [TestOpenTelemetryMessageSpanDoesNotPinResponseBody] for the beta method.
func TestOpenTelemetryBetaMessageSpanDoesNotPinResponseBody(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	perSpan := retainedPerSpan(t, calls, bodyBytes, func(client anthropic.Client) error {
		_, err := client.Beta.Messages.New(context.Background(), anthropic.BetaMessageNewParams{
			Model:     "claude-requested",
			MaxTokens: 100,
			Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("hello"))},
		})
		return err
	}, func(i int) (string, string) { return "application/json", largeMessageJSON(i, bodyBytes) })
	t.Logf("retained per span: %d bytes (body %d bytes)", perSpan, bodyBytes)
	if perSpan > bodyBytes/8 {
		t.Errorf("each span keeps %d bytes alive, the response body is %d bytes: its attributes pin the body", perSpan, bodyBytes)
	}
}

// TestOpenTelemetryStreamSpanDoesNotPinMessage is
// [TestOpenTelemetryMessageSpanDoesNotPinResponseBody] for a stream in content
// mode: the response attributes are read from the Message that the events
// built, which holds the whole streamed text.
func TestOpenTelemetryStreamSpanDoesNotPinMessage(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	// The content attributes keep up to this many bytes of their own.
	const maxContent = 1 << 10
	perSpan := retainedPerSpan(t, calls, bodyBytes, func(client anthropic.Client) error {
		stream := client.Messages.NewStreaming(context.Background(), messageParams(),
			option.WithOpenTelemetryTracesContentMode(option.OpenTelemetryContentModeContent), option.WithOpenTelemetryTracesMaxContentBytes(maxContent))
		for stream.Next() {
		}
		return stream.Err()
	}, func(i int) (string, string) {
		return "text/event-stream", "event: message_start\n" +
			`data: {"type":"message_start","message":{"id":"msg_` + strconv.Itoa(i) + `","type":"message","role":"assistant","model":"claude-served-` + strconv.Itoa(i) + `","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":1,"service_tier":"standard"}}}` + "\n\n" +
			"event: content_block_start\n" +
			`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n" +
			"event: content_block_delta\n" +
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"` + strings.Repeat("x", bodyBytes) + `"}}` + "\n\n" +
			"event: content_block_stop\n" +
			`data: {"type":"content_block_stop","index":0}` + "\n\n" +
			"event: message_delta\n" +
			`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}` + "\n\n" +
			"event: message_stop\n" +
			`data: {"type":"message_stop"}` + "\n\n"
	})
	t.Logf("retained per span: %d bytes (streamed text %d bytes)", perSpan, bodyBytes)
	if perSpan > bodyBytes/8 {
		t.Errorf("each span keeps %d bytes alive, the streamed text is %d bytes: its attributes pin the Message", perSpan, bodyBytes)
	}
}

// TestOpenTelemetryErrorSpanDoesNotPinResponseBody is
// [TestOpenTelemetryMessageSpanDoesNotPinResponseBody] for an error response:
// error.type is read from the body's error envelope.
func TestOpenTelemetryErrorSpanDoesNotPinResponseBody(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	i := 0
	client, flush := queuedClient(t, &closureTransport{fn: func(req *http.Request) (*http.Response, error) {
		i++
		body := `{"type":"error","error":{"type":"overloaded_error_` + strconv.Itoa(i) + `","message":"` + strings.Repeat("x", bodyBytes) + `"}}`
		return respond(529, "application/json", body).fn(req)
	}})
	call := func() {
		if _, err := client.Messages.New(context.Background(), messageParams()); err == nil {
			t.Fatal("want an error")
		}
	}
	call()
	before := heapAfterGC()
	for range calls {
		call()
	}
	after := heapAfterGC()
	if got := flush(); got != calls+1 {
		t.Fatalf("exported %d spans, want %d", got, calls+1)
	}
	perSpan := uint64(0)
	if after > before {
		perSpan = (after - before) / calls
	}
	t.Logf("retained per span: %d bytes (body %d bytes)", perSpan, bodyBytes)
	if perSpan > bodyBytes/8 {
		t.Errorf("each span keeps %d bytes alive, the error body is %d bytes: error.type pins the body", perSpan, bodyBytes)
	}
}

// TestOpenTelemetryCreatedIDDoesNotPinResponseBody is
// [TestOpenTelemetryMessageSpanDoesNotPinResponseBody] for the ID of a created
// object, which the span reads from the decoded object: a string field of it is
// a substring of the body.
func TestOpenTelemetryCreatedIDDoesNotPinResponseBody(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	perSpan := retainedPerSpan(t, calls, bodyBytes, func(client anthropic.Client) error {
		_, err := client.Messages.Batches.New(context.Background(), anthropic.MessageBatchNewParams{
			Requests: []anthropic.MessageBatchNewParamsRequest{{CustomID: "r", Params: anthropic.MessageBatchNewParamsRequestParams{Model: "claude-requested", MaxTokens: 100, Messages: messageParams().Messages}}},
		})
		return err
	}, func(i int) (string, string) {
		return "application/json", `{"id":"msgbatch_` + strconv.Itoa(i) + `","type":"message_batch","processing_status":"in_progress","padding":"` + strings.Repeat("x", bodyBytes) + `"}`
	})
	t.Logf("retained per span: %d bytes (body %d bytes)", perSpan, bodyBytes)
	if perSpan > bodyBytes/8 {
		t.Errorf("each span keeps %d bytes alive, the response body is %d bytes: anthropic.message.batch.id pins the body", perSpan, bodyBytes)
	}
}

// aliasedRequestParams returns the parameters of a call whose strings are
// substrings of a request body of n bytes, as those of an application that
// reads them out of a body it received with gjson are.
func aliasedRequestParams(i, n int) anthropic.MessageNewParams {
	suffix := strconv.Itoa(i)
	body := strings.Repeat("x", n) + "claude-requested-" + suffix + "|standard_only|high|STOP" + suffix
	fields := strings.Split(body[n:], "|")
	params := messageParams()
	params.Model = anthropic.Model(fields[0])
	params.ServiceTier = anthropic.MessageNewParamsServiceTier(fields[1])
	params.OutputConfig.Effort = anthropic.OutputConfigEffort(fields[2])
	params.StopSequences = []string{fields[3]}
	return params
}

// TestOpenTelemetryMessageSpanDoesNotPinRequestBody is
// [TestOpenTelemetryMessageSpanDoesNotPinResponseBody] for the request: the
// span's request attributes, such as gen_ai.request.model, and in content mode
// gen_ai.request.stop_sequences, must be copies of the parameters' strings.
func TestOpenTelemetryMessageSpanDoesNotPinRequestBody(t *testing.T) {
	const calls, bodyBytes = 32, 1 << 20
	for _, mode := range []option.OpenTelemetryContentMode{option.OpenTelemetryContentModeMetadataOnly, option.OpenTelemetryContentModeContent} {
		t.Run(string(mode), func(t *testing.T) {
			i := 0
			perSpan := retainedPerSpan(t, calls, bodyBytes, func(client anthropic.Client) error {
				i++
				_, err := client.Messages.New(context.Background(), aliasedRequestParams(i, bodyBytes), option.WithOpenTelemetryTracesContentMode(mode))
				return err
			}, func(int) (string, string) { return "application/json", messageJSON })
			t.Logf("retained per span: %d bytes (request body %d bytes)", perSpan, bodyBytes)
			if perSpan > bodyBytes/8 {
				t.Errorf("each span keeps %d bytes alive, the request body is %d bytes: its attributes pin the body", perSpan, bodyBytes)
			}
		})
	}
}
