package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// BetaOrganizationClaudeTagService contains methods and other services that help
// with interacting with the anthropic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaOrganizationClaudeTagService] method instead.
type BetaOrganizationClaudeTagService struct {
	Options         []option.RequestOption
	SlackChannels   BetaOrganizationClaudeTagSlackChannelService
	SlackWorkspaces BetaOrganizationClaudeTagSlackWorkspaceService
	Bundles         BetaOrganizationClaudeTagBundleService
}

// NewBetaOrganizationClaudeTagService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaOrganizationClaudeTagService(opts ...option.RequestOption) (r BetaOrganizationClaudeTagService) {
	r = BetaOrganizationClaudeTagService{}
	r.Options = opts
	r.SlackChannels = NewBetaOrganizationClaudeTagSlackChannelService(opts...)
	r.SlackWorkspaces = NewBetaOrganizationClaudeTagSlackWorkspaceService(opts...)
	r.Bundles = NewBetaOrganizationClaudeTagBundleService(opts...)
	return
}

// No settings level sets a value, and the built-in default applies.
type BetaClaudeTagDefaultSettingSource struct {
	Type constant.Default `json:"type" default:"default"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// What Claude does in a channel while a Slack guest is in it, for everyone in the
// channel. It changes nothing in a channel without Slack guests. More types can be
// added.
//
// BetaClaudeTagGuestPolicyUnion contains all possible properties and values from
// [BetaClaudeTagGuestPolicyAllow], [BetaClaudeTagGuestPolicyRestrict],
// [BetaClaudeTagGuestPolicyChannelOnly].
//
// Use the [BetaClaudeTagGuestPolicyUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaClaudeTagGuestPolicyUnion struct {
	// Any of "allow", "restrict", "channel_only".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// What Claude does in a channel while a Slack guest is in it, for everyone in the
// channel. It changes nothing in a channel without Slack guests. More types can be
// added.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClaudeTagGuestPolicyUnionParam struct {
	OfAllow       *BetaClaudeTagGuestPolicyAllowParam       `json:",omitzero,inline" variant:"allow"`
	OfRestrict    *BetaClaudeTagGuestPolicyRestrictParam    `json:",omitzero,inline" variant:"restrict"`
	OfChannelOnly *BetaClaudeTagGuestPolicyChannelOnlyParam `json:",omitzero,inline" variant:"channel_only"`
	paramUnion    `discriminator:"type"`
}

// Claude answers in the channel.
type BetaClaudeTagGuestPolicyAllow struct {
	Type constant.Allow `json:"type" default:"allow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagGuestPolicyAllowParam() BetaClaudeTagGuestPolicyAllowParam {
	return BetaClaudeTagGuestPolicyAllowParam{
		Type: "allow",
	}
}

// Claude answers in the channel.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagGuestPolicyAllowParam].
type BetaClaudeTagGuestPolicyAllowParam struct {
	Type constant.Allow `json:"type" default:"allow"`
	paramObj
}

// Claude answers with only the Bundles attached to the channel itself.
type BetaClaudeTagGuestPolicyChannelOnly struct {
	Type constant.ChannelOnly `json:"type" default:"channel_only"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagGuestPolicyChannelOnlyParam() BetaClaudeTagGuestPolicyChannelOnlyParam {
	return BetaClaudeTagGuestPolicyChannelOnlyParam{
		Type: "channel_only",
	}
}

// Claude answers with only the Bundles attached to the channel itself.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagGuestPolicyChannelOnlyParam].
type BetaClaudeTagGuestPolicyChannelOnlyParam struct {
	Type constant.ChannelOnly `json:"type" default:"channel_only"`
	paramObj
}

// Claude does not answer in the channel.
type BetaClaudeTagGuestPolicyRestrict struct {
	Type constant.Restrict `json:"type" default:"restrict"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagGuestPolicyRestrictParam() BetaClaudeTagGuestPolicyRestrictParam {
	return BetaClaudeTagGuestPolicyRestrictParam{
		Type: "restrict",
	}
}

// Claude does not answer in the channel.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagGuestPolicyRestrictParam].
type BetaClaudeTagGuestPolicyRestrictParam struct {
	Type constant.Restrict `json:"type" default:"restrict"`
	paramObj
}

// How Claude takes part in a Slack channel. A channel alone stores one. More types
// can be added.
//
// BetaClaudeTagReplyModeUnion contains all possible properties and values from
// [BetaClaudeTagReplyModeAutomatic], [BetaClaudeTagReplyModeMentionOnly],
// [BetaClaudeTagReplyModeAlwaysAwake], [BetaClaudeTagReplyModeThread].
//
// Use the [BetaClaudeTagReplyModeUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaClaudeTagReplyModeUnion struct {
	// Any of "automatic", "mention_only", "always_awake", "thread".
	Type string `json:"type"`
	JSON struct {
		Type respjson.Field
		raw  string
	} `json:"-"`
}

// How Claude takes part in a Slack channel. A channel alone stores one. More types
// can be added.
//
// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaClaudeTagReplyModeUnionParam struct {
	OfAutomatic   *BetaClaudeTagReplyModeAutomaticParam   `json:",omitzero,inline" variant:"automatic"`
	OfMentionOnly *BetaClaudeTagReplyModeMentionOnlyParam `json:",omitzero,inline" variant:"mention_only"`
	OfAlwaysAwake *BetaClaudeTagReplyModeAlwaysAwakeParam `json:",omitzero,inline" variant:"always_awake"`
	OfThread      *BetaClaudeTagReplyModeThreadParam      `json:",omitzero,inline" variant:"thread"`
	paramUnion    `discriminator:"type"`
}

// Like `automatic`, but Claude never pauses on its own. Available where it is
// enabled for the channel.
type BetaClaudeTagReplyModeAlwaysAwake struct {
	Type constant.AlwaysAwake `json:"type" default:"always_awake"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagReplyModeAlwaysAwakeParam() BetaClaudeTagReplyModeAlwaysAwakeParam {
	return BetaClaudeTagReplyModeAlwaysAwakeParam{
		Type: "always_awake",
	}
}

// Like `automatic`, but Claude never pauses on its own. Available where it is
// enabled for the channel.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagReplyModeAlwaysAwakeParam].
type BetaClaudeTagReplyModeAlwaysAwakeParam struct {
	Type constant.AlwaysAwake `json:"type" default:"always_awake"`
	paramObj
}

// Claude reads along and joins in when it can help, and pauses on its own in quiet
// or busy channels.
type BetaClaudeTagReplyModeAutomatic struct {
	Type constant.Automatic `json:"type" default:"automatic"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagReplyModeAutomaticParam() BetaClaudeTagReplyModeAutomaticParam {
	return BetaClaudeTagReplyModeAutomaticParam{
		Type: "automatic",
	}
}

// Claude reads along and joins in when it can help, and pauses on its own in quiet
// or busy channels.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagReplyModeAutomaticParam].
type BetaClaudeTagReplyModeAutomaticParam struct {
	Type constant.Automatic `json:"type" default:"automatic"`
	paramObj
}

// Claude replies only when it is @-mentioned.
type BetaClaudeTagReplyModeMentionOnly struct {
	Type constant.MentionOnly `json:"type" default:"mention_only"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagReplyModeMentionOnlyParam() BetaClaudeTagReplyModeMentionOnlyParam {
	return BetaClaudeTagReplyModeMentionOnlyParam{
		Type: "mention_only",
	}
}

// Claude replies only when it is @-mentioned.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagReplyModeMentionOnlyParam].
type BetaClaudeTagReplyModeMentionOnlyParam struct {
	Type constant.MentionOnly `json:"type" default:"mention_only"`
	paramObj
}

// Every new top-level message in the channel gets its own reply from Claude, in a
// thread under it. Available where it is enabled for the channel, and only once
// Claude has been used in the channel.
type BetaClaudeTagReplyModeThread struct {
	Type constant.Thread `json:"type" default:"thread"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func NewBetaClaudeTagReplyModeThreadParam() BetaClaudeTagReplyModeThreadParam {
	return BetaClaudeTagReplyModeThreadParam{
		Type: "thread",
	}
}

// Every new top-level message in the channel gets its own reply from Claude, in a
// thread under it. Available where it is enabled for the channel, and only once
// Claude has been used in the channel.
//
// This struct has a constant value, construct it with
// [NewBetaClaudeTagReplyModeThreadParam].
type BetaClaudeTagReplyModeThreadParam struct {
	Type constant.Thread `json:"type" default:"thread"`
	paramObj
}

// The settings level a value comes from. More types can be added.
//
// BetaClaudeTagSettingSourceUnion contains all possible properties and values from
// [BetaClaudeTagSlackChannelSettingSource],
// [BetaClaudeTagSlackWorkspaceSettingSource],
// [BetaClaudeTagSlackParentChannelSettingSource],
// [BetaClaudeTagSlackDefaultSettingSource], [BetaClaudeTagDefaultSettingSource],
// [BetaClaudeTagSlackGridChannelSettingSource].
//
// Use the [BetaClaudeTagSettingSourceUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BetaClaudeTagSettingSourceUnion struct {
	SlackChannelID string `json:"slack_channel_id"`
	// Any of "slack_channel", "slack_workspace", "slack_parent_channel",
	// "slack_default", "default", "slack_grid_channel".
	Type string `json:"type"`
	// This field is from variant [BetaClaudeTagSlackWorkspaceSettingSource].
	SlackWorkspaceID string `json:"slack_workspace_id"`
	// This field is from variant [BetaClaudeTagSlackGridChannelSettingSource].
	Slack BetaClaudeTagSlackChannelIdentifiers `json:"slack"`
	JSON  struct {
		SlackChannelID   respjson.Field
		Type             respjson.Field
		SlackWorkspaceID respjson.Field
		Slack            respjson.Field
		raw              string
	} `json:"-"`
}

// For each setting, the settings level its value in `settings` comes from. Without
// `include_inherited`, a setting the channel or workspace stores has a source that
// names the channel or workspace itself, and one it does not store has null, or an
// empty list for `instructions`. With `include_inherited=true` no member is null:
// a value that no settings level sets has the source `default`.
type BetaClaudeTagSettingSources struct {
	// The settings level `enabled` comes from.
	Enabled BetaClaudeTagSettingSourceUnion `json:"enabled" api:"required"`
	// The settings level `environment_id` comes from.
	EnvironmentID BetaClaudeTagSettingSourceUnion `json:"environment_id" api:"required"`
	// The settings level `guest_policy` comes from.
	GuestPolicy BetaClaudeTagSettingSourceUnion `json:"guest_policy" api:"required"`
	// Every settings level that contributes text to `instructions`, broadest first, in
	// the order their text is joined. Empty when none does.
	Instructions []BetaClaudeTagSettingSourceUnion `json:"instructions" api:"required"`
	// The settings level `model` comes from.
	Model BetaClaudeTagSettingSourceUnion `json:"model" api:"required"`
	// The settings level `reply_mode` comes from: the channel when it stores one. With
	// `include_inherited=true` and no stored mode it is `default`.
	ReplyMode BetaClaudeTagSettingSourceUnion `json:"reply_mode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled       respjson.Field
		EnvironmentID respjson.Field
		GuestPolicy   respjson.Field
		Instructions  respjson.Field
		Model         respjson.Field
		ReplyMode     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Claude Tag settings. Without `include_inherited`, a setting that is null is not
// set on the settings level and is inherited. With it, `enabled` and
// `guest_policy` are never null, `instructions`, `model` and `environment_id` are
// null when no settings level sets them, and `reply_mode` is null unless the
// channel itself stores one.
type BetaClaudeTagSettings struct {
	// Whether Claude is on. The nearest settings level that sets it decides.
	Enabled bool `json:"enabled" api:"required"`
	// The environment Claude's sessions run in, starting with `env_`, or the
	// identifier of a self-hosted runner pool, starting with `ccpool_`. The nearest
	// settings level that sets it decides.
	EnvironmentID string `json:"environment_id" api:"required"`
	// What Claude does in a channel while a Slack guest is in it. The nearest settings
	// level that sets it decides.
	GuestPolicy BetaClaudeTagGuestPolicyUnion `json:"guest_policy" api:"required"`
	// Instructions for Claude. Instructions add up: the text of every settings level
	// that sets it is joined, broadest first.
	Instructions string `json:"instructions" api:"required"`
	// The model Claude uses: a model identifier or the name of a model line. The
	// nearest settings level that sets it decides. When none does, Claude uses the
	// product's default model.
	Model string `json:"model" api:"required"`
	// How Claude takes part in the channel. Only a channel stores one, and no settings
	// level passes one on, so it is always null on a workspace. Null on a channel
	// means the channel stores none yet: Claude then follows the reply mode chosen in
	// Slack, if one was, else `automatic`. A stored reply mode can be changed but
	// never cleared.
	ReplyMode BetaClaudeTagReplyModeUnion `json:"reply_mode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled       respjson.Field
		EnvironmentID respjson.Field
		GuestPolicy   respjson.Field
		Instructions  respjson.Field
		Model         respjson.Field
		ReplyMode     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// The settings in a request that sets a Slack channel up. A setting left out is
// not set. A setting sent as null is cleared.
type BetaClaudeTagSettingsCreateParam struct {
	// Whether Claude is on. `true` on a channel turns Claude on in it even when its
	// workspace stores `false`. Null clears it.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// The environment Claude's sessions run in: the identifier of an active
	// environment of the organization, starting with `env_`, or of a self-hosted
	// runner pool of the organization that every member may use, starting with
	// `ccpool_`. Null clears it.
	EnvironmentID param.Opt[string] `json:"environment_id,omitzero"`
	// Instructions for Claude, up to 8,192 characters after leading and trailing white
	// space is trimmed. Null or blank text clears them.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The model Claude uses: the identifier of a model, or the name of a model line,
	// that the organization is entitled to for Claude Tag. Null clears it.
	Model param.Opt[string] `json:"model,omitzero"`
	// What Claude does in a channel while a Slack guest is in it. Null clears it.
	GuestPolicy BetaClaudeTagGuestPolicyUnionParam `json:"guest_policy,omitzero"`
	// How Claude takes part in the channel: `automatic`, `mention_only`,
	// `always_awake` or `thread`. Only a channel takes one: an update of a workspace
	// that sends a value is refused, and one that sends null changes nothing. Null
	// never clears it: sent to a channel that stores none it changes nothing, and sent
	// to a channel that stores one it is refused, because a stored reply mode can be
	// changed but never cleared; a caller that wants Claude's default behavior sends
	// `automatic`.
	ReplyMode BetaClaudeTagReplyModeUnionParam `json:"reply_mode,omitzero"`
	paramObj
}

// The settings to change. A setting left out is unchanged. A setting sent as null
// is cleared, so it is inherited.
type BetaClaudeTagSettingsUpdateParam struct {
	// Whether Claude is on. `true` on a channel turns Claude on in it even when its
	// workspace stores `false`. Null clears it.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// The environment Claude's sessions run in: the identifier of an active
	// environment of the organization, starting with `env_`, or of a self-hosted
	// runner pool of the organization that every member may use, starting with
	// `ccpool_`. Null clears it.
	EnvironmentID param.Opt[string] `json:"environment_id,omitzero"`
	// Instructions for Claude, up to 8,192 characters after leading and trailing white
	// space is trimmed. Null or blank text clears them.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The model Claude uses: the identifier of a model, or the name of a model line,
	// that the organization is entitled to for Claude Tag. Null clears it.
	Model param.Opt[string] `json:"model,omitzero"`
	// What Claude does in a channel while a Slack guest is in it. Null clears it.
	GuestPolicy BetaClaudeTagGuestPolicyUnionParam `json:"guest_policy,omitzero"`
	// How Claude takes part in the channel: `automatic`, `mention_only`,
	// `always_awake` or `thread`. Only a channel takes one: an update of a workspace
	// that sends a value is refused, and one that sends null changes nothing. Null
	// never clears it: sent to a channel that stores none it changes nothing, and sent
	// to a channel that stores one it is refused, because a stored reply mode can be
	// changed but never cleared; a caller that wants Claude's default behavior sends
	// `automatic`.
	ReplyMode BetaClaudeTagReplyModeUnionParam `json:"reply_mode,omitzero"`
	paramObj
}

// The identifiers Slack shows for a channel. They are Slack's own, not identifiers
// of this API.
type BetaClaudeTagSlackChannelIdentifiers struct {
	// Slack's identifier for the channel, starting with `C` or `G`, such as
	// `C0456EFGH`.
	ChannelID string `json:"channel_id" api:"required"`
	// Slack's identifier for the workspace the channel is in, starting with `T`, such
	// as `T0123ABCD`.
	WorkspaceID string `json:"workspace_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChannelID   respjson.Field
		WorkspaceID respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The identifiers Slack shows for a channel. They are Slack's own, not identifiers
// of this API.
//
// The properties ChannelID, WorkspaceID are required.
type BetaClaudeTagSlackChannelIdentifiersParam struct {
	// Slack's identifier for the channel, starting with `C` or `G`, such as
	// `C0456EFGH`.
	ChannelID string `json:"channel_id" api:"required"`
	// Slack's identifier for the workspace the channel is in, starting with `T`, such
	// as `T0123ABCD`.
	WorkspaceID string `json:"workspace_id" api:"required"`
	paramObj
}

// The value comes from the addressed Slack channel itself.
type BetaClaudeTagSlackChannelSettingSource struct {
	// The channel's identifier, starting with `slch_`.
	SlackChannelID string                `json:"slack_channel_id" api:"required"`
	Type           constant.SlackChannel `json:"type" default:"slack_channel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SlackChannelID respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The value comes from the organization's Slack defaults, which have no
// identifier.
type BetaClaudeTagSlackDefaultSettingSource struct {
	Type constant.SlackDefault `json:"type" default:"slack_default"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The value comes from the addressed channel as it is set up under another
// workspace of its Enterprise Grid: a channel shared across the Grid keeps one
// Slack channel identifier in every workspace that sees it.
type BetaClaudeTagSlackGridChannelSettingSource struct {
	// Slack's own identifiers for the channel under that other workspace.
	Slack BetaClaudeTagSlackChannelIdentifiers `json:"slack" api:"required"`
	Type  constant.SlackGridChannel            `json:"type" default:"slack_grid_channel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Slack       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The value comes from the channel that a code channel was started from. A parent
// channel contributes `instructions` and `environment_id` only.
type BetaClaudeTagSlackParentChannelSettingSource struct {
	// The parent channel's identifier, starting with `slch_`.
	SlackChannelID string                      `json:"slack_channel_id" api:"required"`
	Type           constant.SlackParentChannel `json:"type" default:"slack_parent_channel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SlackChannelID respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// The identifier Slack shows for a workspace. It is Slack's own, not an identifier
// of this API.
type BetaClaudeTagSlackWorkspaceIdentifiers struct {
	// Slack's identifier for the workspace, starting with `T`, such as `T0123ABCD`.
	WorkspaceID string `json:"workspace_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		WorkspaceID respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// The value comes from a Slack workspace of the organization.
type BetaClaudeTagSlackWorkspaceSettingSource struct {
	// The workspace's identifier, starting with `slws_`.
	SlackWorkspaceID string                  `json:"slack_workspace_id" api:"required"`
	Type             constant.SlackWorkspace `json:"type" default:"slack_workspace"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SlackWorkspaceID respjson.Field
		Type             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}
