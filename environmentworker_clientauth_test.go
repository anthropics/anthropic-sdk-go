package anthropic_test

import (
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/require"
)

func TestEnvironmentWorker_ClientAuthReachesSessionToolRunner(t *testing.T) {
	opts := until(5).with(func(w *workerConfig) {
		w.UseClientAuth = true
		w.EnvironmentKey = "ignored-environment-key"
		w.RequestOptions = []option.RequestOption{option.WithHeader("X-Trace-ID", "client-auth")}
	})
	// The fake API accepts this token for work and session operations. It also
	// issues a distinct per-item sessions token, which must not override it.
	opts.client = []option.RequestOption{option.WithAPIKey(environmentKey)}

	for _, mode := range []string{"run", "handle-item"} {
		t.Run(mode, func(t *testing.T) {
			steps := waitingOnA.attachSkills("one")
			run := opts
			if mode == "handle-item" {
				run.handleItem = &itemWithToken
				steps = steps.dispatch()
			}
			trace := runWorkers(t, steps, run)
			require.Empty(t, trace.errors)
			require.Equal(t, aRanA, trace.started())
			require.Equal(t, []string{environmentKey}, trace.of().credentials())
			require.Equal(t, []string{"client-auth"}, trace.of().headers("X-Trace-ID"))
			require.NotEmpty(t, trace.of("heartbeat"))
			require.NotEmpty(t, trace.of("skill", "skill_content"))
			require.NotEmpty(t, trace.of("stream"))
			require.NotEmpty(t, trace.of("list"))
			require.NotEmpty(t, trace.of("send"))
			require.NotEmpty(t, trace.of("stop"))
		})
	}
}
