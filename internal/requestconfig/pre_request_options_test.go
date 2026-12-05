package requestconfig_test

import (
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreRequestOptionsAppliesJoinedOptions(t *testing.T) {
	cfg, err := requestconfig.PreRequestOptions(
		option.Join(
			option.WithRequestTimeout(3*time.Second),
			option.Join(
				option.WithRequestTimeout(7*time.Second),
				option.WithWebhookKey("whsec_test"),
			),
		),
	)

	require.NoError(t, err)
	assert.Equal(t, 7*time.Second, cfg.RequestTimeout)
	assert.Equal(t, "whsec_test", cfg.WebhookKey)
}
