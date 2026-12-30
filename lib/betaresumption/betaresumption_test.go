package betaresumption_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betaresumption"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type options = []option.RequestOption

func TestResumingStopsAtTheFirstLimitReached(t *testing.T) {
	count, noFunc := betaresumption.WithResumes, betaresumption.ResumeIf(nil)
	for name, test := range map[string]struct {
		opts    options
		resumes int
	}{
		"count":                  {options{count(1)}, 1},
		"func":                   {options{allow(2)}, 2},
		"lower count first":      {options{count(1), allow(2)}, 1},
		"lower count last":       {options{allow(2), count(1)}, 1},
		"lower func first":       {options{allow(2), count(3)}, 2},
		"lower func last":        {options{count(3), allow(2)}, 2},
		"count of zero":          {options{count(0), allow(2)}, 0},
		"nil func with no count": {options{allow(2), noFunc}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.resumes, countResumes(t.Context(), t, newClient(t, test.opts...)))
		})
	}
}

func TestACallReplacesOneSettingForItselfOnly(t *testing.T) {
	client := newClient(t, betaresumption.WithResumes(3), allow(2))
	for name, test := range map[string]struct {
		opts    options
		resumes int
	}{
		"lower count":  {options{betaresumption.WithResumes(1)}, 1},
		"higher count": {options{betaresumption.WithResumes(5)}, 2},
		"higher func":  {options{allow(4)}, 3},
		"both higher":  {options{betaresumption.WithResumes(5), allow(4)}, 4},
		"nil func":     {options{betaresumption.ResumeIf(nil)}, 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, test.resumes, countResumes(t.Context(), t, client, test.opts...))
			require.Equal(t, 2, countResumes(t.Context(), t, client))
		})
	}
}

func TestACallWithTheContextOfAnotherHasItsOwnSettings(t *testing.T) {
	client := newClient(t)
	var nested []int
	callAgain := betaresumption.ResumeIf(func(c betaresumption.Context) bool {
		nested = append(nested, countResumes(c.Request.Context(), t, client, allow(2)))
		return true
	})

	countResumes(t.Context(), t, client, betaresumption.WithResumes(1), callAgain)

	require.Equal(t, []int{2}, nested)
}

func allow(resumes int) option.RequestOption {
	return betaresumption.ResumeIf(func(c betaresumption.Context) bool { return c.ResumesTaken["max_tokens"] < resumes })
}

func newClient(t *testing.T, opts ...option.RequestOption) anthropic.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stop := `"stop_reason":"max_tokens","stop_details":{"type":"max_tokens","resumption":{"type":"available","token":"T"}}`
		if body, _ := io.ReadAll(r.Body); gjson.GetBytes(body, "messages.1.content.#").Int() >= 10 {
			stop = `"stop_reason":"end_turn"`
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"type":"message","content":[{"type":"text","text":"a"}],`+stop+`}`)
	}))
	t.Cleanup(server.Close)
	return anthropic.NewClient(append(options{option.WithBaseURL(server.URL), option.WithAPIKey("my-anthropic-api-key")}, opts...)...)
}

func countResumes(ctx context.Context, t *testing.T, client anthropic.Client, opts ...option.RequestOption) int {
	t.Helper()
	message, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     "m",
		MaxTokens: 8000,
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("hi"))},
	}, opts...)
	require.NoError(t, err)
	return len(message.Content) - 1
}

func TestInvalidResumedMessageReturnsDecodeError(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want error
	}{
		{"empty", "", io.EOF},
		{"truncated", `{"id":`, io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				request, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if gjson.GetBytes(request, "resumption.token").Exists() {
					_, _ = io.WriteString(w, tc.body)
					return
				}
				_, _ = io.WriteString(w, `{"type":"message","content":[{"type":"text","text":"part"}],"stop_reason":"max_tokens","stop_details":{"type":"max_tokens","resumption":{"type":"available","token":"T"}}}`)
			}))
			t.Cleanup(server.Close)
			client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
			_, err := client.Beta.Messages.New(t.Context(), anthropic.BetaMessageNewParams{
				Model: "m", MaxTokens: 10,
				Messages: []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("hi"))},
			}, betaresumption.WithResumes(1))
			require.ErrorIs(t, err, tc.want)
		})
	}
}
