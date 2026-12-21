// Package betaresumption finishes turns that stop early, so that one call returns the
// whole turn. Beta surface; may change.
//
//	client := anthropic.NewClient(betaresumption.WithResumes(3))
//
// When a response stops at max_tokens, the server timeout or pause_turn, the client
// resumes the turn: it sends another request that continues where the response stopped.
//
// Pass [WithResumes], [ResumeIf] or both. With both, resuming stops when the count
// is reached or the function returns false, whichever comes first. Passing one again, such
// as on a call, replaces its earlier value and keeps the other.
//
// The options apply to New and NewStreaming on client.Beta.Messages, unless the request
// sets Thread. To turn resuming off for one call, disable Resumption.
//
// Other requests, such as CountTokens and batches, do not get the resumption-2026-10-08
// beta. If they need it, pass it in Betas.
//
// A thread from NewThread resumes its turns within the same limits. A tool runner stops at
// a turn that reaches them.
//
// MaxTokens and the request timeout apply to each request, not to the whole turn. Usage
// is the total of the turn. If more than one model served the turn, Usage covers only the
// last one, and Usage.Iterations covers them all.
//
// A turn that cannot be resumed, such as one with a small MaxTokens, is returned as it is,
// with any block that was cut off in IncompleteContent. Content can then be empty.
//
// An answer that is still cut off is not parsed into your struct: New returns the message
// with [anthropic.ErrStructuredOutputParse] if Schema is a struct pointer, and
// [anthropic.BetaMessage.ParseOutput] returns the same error.
//
// Middleware runs again on each resume, so the API rejects most body edits that differ per
// request, such as a timestamp in System. Middleware sees each response, not the joined one.
//
// The options cannot be combined with betafallback.BetaRefusalFallbackMiddleware. To
// handle refusals, use the Fallbacks request param, where it is available. Fallbacks are
// not tried once a turn resumes. With these options, a fallback model starts the text
// again instead of continuing it, so text before a fallback block can be repeated after
// it. To avoid showing it twice, clear the reply's displayed text since the last tool
// result when that block arrives, and send the history back unchanged.
package betaresumption

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// WithResumes resumes a turn that stops early, at most n times. With 0, you get the turn
// as it is, with the token to resume it yourself.
func WithResumes(n int) option.RequestOption {
	return withSetting(func(cfg *config) { cfg.maxResumes = param.NewOpt(n) })
}

// ResumeIf resumes a turn that stops early if shouldResume returns true. The function
// is not called once the count of [WithResumes] is reached. With no count, it is the only
// limit.
//
// Passing nil removes an earlier function. With no count either, nothing is resumed.
func ResumeIf(shouldResume func(Context) bool) option.RequestOption {
	return withSetting(func(cfg *config) { cfg.shouldResume = shouldResume })
}

// Context describes a turn that stopped early, for [ResumeIf] to decide whether to
// resume it.
type Context struct {
	// Message is the turn so far, with its StopReason and Usage.
	Message *anthropic.BetaMessage
	// Request is the request that started the turn.
	Request *http.Request
	// RequestID is the request-id of the last response.
	RequestID string
	// ResumesTaken is how many times the turn was resumed after each stop reason. The
	// current stop reason always has a key.
	ResumesTaken map[anthropic.BetaStopReason]int
}

type config struct {
	maxResumes   param.Opt[int]
	shouldResume func(Context) bool
}

type configKey struct{ request *requestconfig.RequestConfig }

func withSetting(set func(*config)) option.RequestOption {
	return requestconfig.RequestOptionFunc(func(r *requestconfig.RequestConfig) error {
		cfg, _ := r.Context.Value(configKey{r}).(config)
		set(&cfg)
		r.Context = context.WithValue(r.Context, configKey{r}, cfg)

		r.OuterMiddleware = nil
		if cfg.maxResumes.Valid() || cfg.shouldResume != nil {
			r.OuterMiddleware = middleware(cfg)
		}
		return nil
	})
}
