package anthropic

import (
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apierror"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/shared"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

// aliased to make [apijson.Redacted] private when embedding
type redacted = apijson.Redacted

type Error = apierror.Error

// This is an alias to an internal type.
type ErrorCode = apierror.ErrorCode

// The email address already belongs to a user in the organization. The message
// names the user.
//
// Returned with HTTP status 400 and [shared.AlreadyMemberErrorDetails] details.
const ErrorCodeAlreadyMember = apierror.ErrorCodeAlreadyMember

// Turning human review off needs Anthropic's approval for the organization, and
// the organization doesn't have it. Contact Anthropic support to request approval.
//
// Returned with HTTP status 400 and [shared.BetaApprovalRequiredErrorDetails]
// details.
const ErrorCodeBetaApprovalRequired = apierror.ErrorCodeBetaApprovalRequired

// The tools available after a message exceed a limit on their number or their
// size.
//
// Returned with HTTP status 400 and
// [shared.AvailableToolsLimitExceededErrorDetails] details.
const ErrorCodeAvailableToolsLimitExceeded = apierror.ErrorCodeAvailableToolsLimitExceeded

// The organization has a Business Associate Agreement (BAA), which does not cover
// Enterprise Frontier Safeguards, so the request changed nothing. Make the change
// in the Claude Console and confirm that no protected health information (PHI)
// will be sent to the Workspace.
//
// Returned with HTTP status 400 and [shared.BAAConfirmationRequiredErrorDetails]
// details.
const ErrorCodeBAAConfirmationRequired = apierror.ErrorCodeBAAConfirmationRequired

// The Bundle has an attachment this API does not support editing, so the Bundle
// can be changed only in claude.ai.
//
// Returned with HTTP status 400 and
// [shared.BetaBundleAttachmentNotSupportedErrorDetails] details.
const ErrorCodeBetaBundleAttachmentNotSupported = apierror.ErrorCodeBetaBundleAttachmentNotSupported

// The organization has reached the limit on Bundles.
//
// Returned with HTTP status 400 and [shared.BetaBundleLimitExceededErrorDetails]
// details.
const ErrorCodeBetaBundleLimitExceeded = apierror.ErrorCodeBetaBundleLimitExceeded

// This Bundle is managed in claude.ai and can't be changed through the API.
//
// Returned with HTTP status 400 and [shared.BetaBundleOnCallErrorDetails] details.
const ErrorCodeBetaBundleOnCall = apierror.ErrorCodeBetaBundleOnCall

// The email address's domain is not one of the verified domains of the
// organization's parent organization.
//
// Returned with HTTP status 400 and
// [shared.CannotInviteEmailsWithUnverifiedDomainsErrorDetails] details.
const ErrorCodeCannotInviteEmailsWithUnverifiedDomains = apierror.ErrorCodeCannotInviteEmailsWithUnverifiedDomains

// The user is the organization's only member. Add another member before removing
// this one.
//
// Returned with HTTP status 400 and [shared.CannotRemoveLastMemberErrorDetails]
// details.
const ErrorCodeCannotRemoveLastMember = apierror.ErrorCodeCannotRemoveLastMember

// The member is the organization's primary owner, whom no API key or token can
// sign out.
//
// Returned with HTTP status 400 and
// [shared.BetaCannotSignOutPrimaryOwnerErrorDetails] details.
const ErrorCodeBetaCannotSignOutPrimaryOwner = apierror.ErrorCodeBetaCannotSignOutPrimaryOwner

// The member is the user the API key or token belongs to.
//
// Returned with HTTP status 400 and [shared.BetaCannotSignOutSelfErrorDetails]
// details.
const ErrorCodeBetaCannotSignOutSelf = apierror.ErrorCodeBetaCannotSignOutSelf

// The API key belongs to the Claude Code workspace, and the user who created it is
// no longer a member of the organization or of that workspace.
//
// Returned with HTTP status 400 and
// [shared.ClaudeCodeKeyCreatorNotMemberErrorDetails] details.
const ErrorCodeClaudeCodeKeyCreatorNotMember = apierror.ErrorCodeClaudeCodeKeyCreatorNotMember

// The request comes from a Claude Code version older than the minimum that the
// requested model or the organization requires. Update Claude Code, then retry.
//
// Returned with HTTP status 400 and [shared.ClaudeCodeVersionTooOldErrorDetails]
// details.
const ErrorCodeClaudeCodeVersionTooOld = apierror.ErrorCodeClaudeCodeVersionTooOld

// This stored settings document currently cannot be read or replaced. Contact
// support, or, if you no longer need these settings, delete the group's settings
// or clear the default.
//
// Returned with HTTP status 400 and
// [shared.BetaCMEKFeatureUnsupportedErrorDetails] details.
const ErrorCodeBetaCMEKFeatureUnsupported = apierror.ErrorCodeBetaCMEKFeatureUnsupported

// The workspace's customer-managed encryption key is disabled or revoked.
// Re-enable the key, then retry.
//
// Returned with HTTP status 400 and [shared.CMEKKeyDisabledErrorDetails] details.
const ErrorCodeCMEKKeyDisabled = apierror.ErrorCodeCMEKKeyDisabled

// The key management service's network access controls blocked the request to the
// workspace's customer-managed encryption key. The key itself may be healthy.
//
// Returned with HTTP status 400 and [shared.CMEKKeyNetworkBlockedErrorDetails]
// details.
const ErrorCodeCMEKKeyNetworkBlocked = apierror.ErrorCodeCMEKKeyNetworkBlocked

// Anthropic has not approved customer-managed encryption keys for the
// organization, project or user profile this request applies to, or has paused or
// withdrawn its approval. If you did not expect this, contact Anthropic.
//
// Returned with HTTP status 400 and [shared.CMEKNotApprovedErrorDetails] details.
const ErrorCodeCMEKNotApproved = apierror.ErrorCodeCMEKNotApproved

// The request is not supported for an organization that may use customer-managed
// encryption keys.
//
// Returned with HTTP status 400 and [shared.BetaCMEKNotRuledOutErrorDetails]
// details.
const ErrorCodeBetaCMEKNotRuledOut = apierror.ErrorCodeBetaCMEKNotRuledOut

// The request is not supported for an organization that uses customer-managed
// encryption keys.
//
// Returned with HTTP status 400 and
// [shared.BetaCMEKOperationUnsupportedErrorDetails] details.
const ErrorCodeBetaCMEKOperationUnsupported = apierror.ErrorCodeBetaCMEKOperationUnsupported

// `messages` holds more than one `compaction` block with content. Send only the
// block the conversation returned last.
//
// Returned with HTTP status 400 and [shared.CompactionBlockAmbiguousErrorDetails]
// details.
const ErrorCodeCompactionBlockAmbiguous = apierror.ErrorCodeCompactionBlockAmbiguous

// The `compaction` block is not the first block of the conversation, or is in a
// `system` message.
//
// Returned with HTTP status 400 and [shared.CompactionBlockMisplacedErrorDetails]
// details.
const ErrorCodeCompactionBlockMisplaced = apierror.ErrorCodeCompactionBlockMisplaced

// The `compaction` block's `content` differs from the text its `signature`
// recorded.
//
// Returned with HTTP status 400 and [shared.CompactionContentMismatchErrorDetails]
// details.
const ErrorCodeCompactionContentMismatch = apierror.ErrorCodeCompactionContentMismatch

// The compaction request ends on an `assistant` turn that is not finished.
//
// Returned with HTTP status 400 and [shared.CompactionIncompleteTurnErrorDetails]
// details.
const ErrorCodeCompactionIncompleteTurn = apierror.ErrorCodeCompactionIncompleteTurn

// `messages` holds no `user` or `assistant` content to summarize or adopt.
//
// Returned with HTTP status 400 and
// [shared.CompactionNothingToSummarizeErrorDetails] details.
const ErrorCodeCompactionNothingToSummarize = apierror.ErrorCodeCompactionNothingToSummarize

// The `compaction` block's `signature` does not verify.
//
// Returned with HTTP status 400 and
// [shared.CompactionSignatureInvalidErrorDetails] details.
const ErrorCodeCompactionSignatureInvalid = apierror.ErrorCodeCompactionSignatureInvalid

// The conversation references more distinct tools than a `compaction` block can
// record.
//
// Returned with HTTP status 400 and
// [shared.CompactionTooManyToolReferencesErrorDetails] details.
const ErrorCodeCompactionTooManyToolReferences = apierror.ErrorCodeCompactionTooManyToolReferences

// The `compaction` block's `tool_changes` differs from what was returned with the
// block.
//
// Returned with HTTP status 400 and
// [shared.CompactionToolChangesMismatchErrorDetails] details.
const ErrorCodeCompactionToolChangesMismatch = apierror.ErrorCodeCompactionToolChangesMismatch

// The Compliance API can't be disabled because the organization has a feature that
// requires it. The error message says which feature. For help, contact Anthropic
// support.
//
// Returned with HTTP status 400 and [shared.ComplianceAPIInUseErrorDetails]
// details.
const ErrorCodeComplianceAPIInUse = apierror.ErrorCodeComplianceAPIInUse

// The organization enabled this connector earlier and has since removed it, and
// only an owner in claude.ai can enable it again, which approves the Connector
// Request.
//
// Returned with HTTP status 400 and
// [shared.BetaConnectorPreviouslyRemovedErrorDetails] details.
const ErrorCodeBetaConnectorPreviouslyRemoved = apierror.ErrorCodeBetaConnectorPreviouslyRemoved

// The Connector Request is already approved and no member is waiting on it, so it
// cannot be denied. Set a Connector Request Block if members should not be able to
// ask for the connector again.
//
// Returned with HTTP status 400 and
// [shared.BetaConnectorRequestApprovedErrorDetails] details.
const ErrorCodeBetaConnectorRequestApproved = apierror.ErrorCodeBetaConnectorRequestApproved

// The Connector Request was denied and no member is waiting on it, so it cannot be
// approved. Enable the connector in claude.ai's settings, or remove any Connector
// Request Block and approve after a member asks again.
//
// Returned with HTTP status 400 and
// [shared.BetaConnectorRequestDeniedErrorDetails] details.
const ErrorCodeBetaConnectorRequestDenied = apierror.ErrorCodeBetaConnectorRequestDenied

// Enabling the connector needs input that only claude.ai's settings can take, so
// it cannot be enabled through this API. An owner who enables it in claude.ai
// approves the Connector Request.
//
// Returned with HTTP status 400 and
// [shared.BetaConnectorRequiresSetupErrorDetails] details.
const ErrorCodeBetaConnectorRequiresSetup = apierror.ErrorCodeBetaConnectorRequiresSetup

// The connector cannot be enabled for the organization, through this API or in
// claude.ai: for example, the connector directory no longer lists it or does not
// offer it to the organization. Deny the Connector Request so that the members
// waiting on it are answered.
//
// Returned with HTTP status 400 and [shared.BetaConnectorUnavailableErrorDetails]
// details.
const ErrorCodeBetaConnectorUnavailable = apierror.ErrorCodeBetaConnectorUnavailable

// The update lets the credential match a request that it did not match before, or
// changes a setting in `auth`, and leaves the secret out.
//
// Returned with HTTP status 400 and
// [shared.BetaCredentialAuthRequiredErrorDetails] details.
const ErrorCodeBetaCredentialAuthRequired = apierror.ErrorCodeBetaCredentialAuthRequired

// The request includes a host that no credential may reach.
//
// Returned with HTTP status 400 and
// [shared.BetaCredentialHostNotAllowedErrorDetails] details.
const ErrorCodeBetaCredentialHostNotAllowed = apierror.ErrorCodeBetaCredentialHostNotAllowed

// The organization has a network rule that blocks requests to a host in the
// request or requires approval for them.
//
// Returned with HTTP status 400 and
// [shared.BetaCredentialHostRestrictedErrorDetails] details.
const ErrorCodeBetaCredentialHostRestricted = apierror.ErrorCodeBetaCredentialHostRestricted

// The Bundle holds as many credentials as it can. Only a create returns this.
//
// Returned with HTTP status 400 and
// [shared.BetaCredentialLimitExceededErrorDetails] details.
const ErrorCodeBetaCredentialLimitExceeded = apierror.ErrorCodeBetaCredentialLimitExceeded

// The credential is read-only: it is changed in claude.ai.
//
// Returned with HTTP status 400 and [shared.BetaCredentialReadOnlyErrorDetails]
// details.
const ErrorCodeBetaCredentialReadOnly = apierror.ErrorCodeBetaCredentialReadOnly

// The request's PDFs hold too much text, or its cited documents and web search
// results could be split into too many sentences. Send less text.
//
// Returned with HTTP status 400 and [shared.DocumentTextLimitExceededErrorDetails]
// details.
const ErrorCodeDocumentTextLimitExceeded = apierror.ErrorCodeDocumentTextLimitExceeded

// The Bundle holds as many Bundle Domains as it can. Only a create returns this.
//
// Returned with HTTP status 400 and [shared.BetaDomainLimitExceededErrorDetails]
// details.
const ErrorCodeBetaDomainLimitExceeded = apierror.ErrorCodeBetaDomainLimitExceeded

// The Bundle Domain is read-only.
//
// Returned with HTTP status 400 and [shared.BetaDomainReadOnlyErrorDetails]
// details.
const ErrorCodeBetaDomainReadOnly = apierror.ErrorCodeBetaDomainReadOnly

// The organization restricts invites to an allowed list of email domains, and the
// list is empty or does not include the email address's domain.
//
// Returned with HTTP status 400 and [shared.EmailDomainNotAllowedErrorDetails]
// details.
const ErrorCodeEmailDomainNotAllowed = apierror.ErrorCodeEmailDomainNotAllowed

// The environment is archived, so it cannot be updated.
//
// Returned with HTTP status 400 and [shared.BetaEnvironmentArchivedErrorDetails]
// details.
const ErrorCodeBetaEnvironmentArchived = apierror.ErrorCodeBetaEnvironmentArchived

// The External Key can't be deleted or reconfigured while the organization's
// Workspace Policy lists it as an allowed key.
//
// Returned with HTTP status 400 and
// [shared.ExternalKeyInWorkspacePolicyErrorDetails] details.
const ErrorCodeExternalKeyInWorkspacePolicy = apierror.ErrorCodeExternalKeyInWorkspacePolicy

// The organization has no active External Key with this ID. The message names the
// field.
//
// Returned with HTTP status 400 and [shared.BetaExternalKeyNotFoundErrorDetails]
// details.
const ErrorCodeBetaExternalKeyNotFound = apierror.ErrorCodeBetaExternalKeyNotFound

// The External Key is held by a key management service that this endpoint does not
// take. The message names the field and the service it takes.
//
// Returned with HTTP status 400 and
// [shared.BetaExternalKeyProviderMismatchErrorDetails] details.
const ErrorCodeBetaExternalKeyProviderMismatch = apierror.ErrorCodeBetaExternalKeyProviderMismatch

// The External Key failed Anthropic's validation, so the request was refused. The
// message gives the reason, if there is one.
//
// Returned with HTTP status 400 and
// [shared.ExternalKeyValidationFailedErrorDetails] details.
const ErrorCodeExternalKeyValidationFailed = apierror.ErrorCodeExternalKeyValidationFailed

// Anthropic's validation of the External Key did not finish in time, so the
// request was refused. Wait a moment, then send the request again.
//
// Returned with HTTP status 400 and
// [shared.ExternalKeyValidationTimedOutErrorDetails] details.
const ErrorCodeExternalKeyValidationTimedOut = apierror.ErrorCodeExternalKeyValidationTimedOut

// The External Storage is `active` or `draining`, so this delete didn't erase it.
// The message says what to do next. On `draining` storage this delete may have
// started a removal that can't be undone: get the storage and read
// `status.removal_started`.
//
// Returned with HTTP status 400 and [shared.BetaExternalStorageInUseErrorDetails]
// details.
const ErrorCodeBetaExternalStorageInUse = apierror.ErrorCodeBetaExternalStorageInUse

// The External Storage can't be deleted while an Enterprise Frontier Safeguards
// workspace policy lists it as allowed storage.
//
// Returned with HTTP status 400 and
// [shared.BetaExternalStorageInWorkspacePolicyErrorDetails] details.
const ErrorCodeBetaExternalStorageInWorkspacePolicy = apierror.ErrorCodeBetaExternalStorageInWorkspacePolicy

// External Storage isn't available for this Workspace, so only `internal` storage
// is accepted. The error's `message` says why.
//
// Returned with HTTP status 400 and
// [shared.BetaExternalStorageNotAvailableErrorDetails] details.
const ErrorCodeBetaExternalStorageNotAvailable = apierror.ErrorCodeBetaExternalStorageNotAvailable

// The file has `downloadable: false`. Only files generated by a tool, such as the
// code execution tool, can be downloaded.
//
// Returned with HTTP status 400 and [shared.FileNotDownloadableErrorDetails]
// details.
const ErrorCodeFileNotDownloadable = apierror.ErrorCodeFileNotDownloadable

// The organization has not proved that it owns the Google Cloud project that holds
// the key or bucket. The message names the field.
//
// Returned with HTTP status 400 and [shared.BetaGCPProjectNotVerifiedErrorDetails]
// details.
const ErrorCodeBetaGCPProjectNotVerified = apierror.ErrorCodeBetaGCPProjectNotVerified

// Anthropic has not approved External Storage for the organization, for the
// Workspace or, for storage bound to a user profile, for that user profile.
// Contact your Anthropic account team.
//
// Returned with HTTP status 400 and [shared.BetaGrantRequiredErrorDetails]
// details.
const ErrorCodeBetaGrantRequired = apierror.ErrorCodeBetaGrantRequired

// Human review can't be set as requested on this Workspace, so the request changed
// nothing. The error's `message` says what to do instead.
//
// Returned with HTTP status 400 and
// [shared.BetaHumanReviewNotAvailableErrorDetails] details.
const ErrorCodeBetaHumanReviewNotAvailable = apierror.ErrorCodeBetaHumanReviewNotAvailable

// The request would leave the Workspace with
// `inference_data_privacy.safeguards_storage` set to External Storage and
// `inference_data_privacy.human_review` enabled. Anthropic doesn't offer human
// review of data in a customer's own storage. Set `human_review` to `disabled`, or
// `safeguards_storage` to `internal`.
//
// Returned with HTTP status 400 and
// [shared.BetaHumanReviewOnWithExternalStorageErrorDetails] details.
const ErrorCodeBetaHumanReviewOnWithExternalStorage = apierror.ErrorCodeBetaHumanReviewOnWithExternalStorage

// The longest side of one or more images in the request exceeds the image size
// limit. Scale each image in `paths` so that neither side exceeds
// `max_side_length_pixels`, or remove it, then retry.
//
// Returned with HTTP status 400 and [shared.ImageDimensionsTooLargeErrorDetails]
// details.
const ErrorCodeImageDimensionsTooLarge = apierror.ErrorCodeImageDimensionsTooLarge

// The request sets no `inference_geo`, and its workspace has no default inference
// geo that the request can use. Set `inference_geo` on the request, or set the
// workspace's default.
//
// Returned with HTTP status 400 and [shared.InferenceGeoRequiredErrorDetails]
// details.
const ErrorCodeInferenceGeoRequired = apierror.ErrorCodeInferenceGeoRequired

// `config.type` differs from the environment's stored type, which cannot change
// after creation.
//
// Returned with HTTP status 400 and
// [shared.BetaInvalidConfigTypeChangeErrorDetails] details.
const ErrorCodeBetaInvalidConfigTypeChange = apierror.ErrorCodeBetaInvalidConfigTypeChange

// `metadata` has too many keys, a key or value that is too long, or a reserved
// key. The message names each problem.
//
// Returned with HTTP status 400 and [shared.BetaInvalidMetadataErrorDetails]
// details.
const ErrorCodeBetaInvalidMetadata = apierror.ErrorCodeBetaInvalidMetadata

// On Claude Platform on AWS, the External Storage ID in the request is neither a
// bucket ARN nor an `estrg_` ID, or is the `estrg_` ID of AWS storage. Name AWS
// storage by its bucket ARN, `arn:<partition>:s3:::<bucket_name>`, which responses
// return as its `id`.
//
// Returned with HTTP status 400 and [shared.BetaInvalidStorageARNErrorDetails]
// details.
const ErrorCodeBetaInvalidStorageARN = apierror.ErrorCodeBetaInvalidStorageARN

// A tag value is not a string of 1 to 256 characters with no leading or trailing
// whitespace, no `anthropic:` prefix in any letter case, and no control,
// line-break, invisible or blank-looking characters. A project's tags also take
// `null`, which removes a key's value.
//
// Returned with HTTP status 400 and [shared.BetaInvalidTagValueErrorDetails]
// details.
const ErrorCodeBetaInvalidTagValue = apierror.ErrorCodeBetaInvalidTagValue

// A pending invite already exists for the email address. The message names the
// invite.
//
// Returned with HTTP status 400 and [shared.InviteAlreadyExistsErrorDetails]
// details.
const ErrorCodeInviteAlreadyExists = apierror.ErrorCodeInviteAlreadyExists

// The list cannot be empty while it is enforced. Add a range, or turn enforcement
// off first.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistCannotRemoveLastRangeErrorDetails] details.
const ErrorCodeBetaIPAllowlistCannotRemoveLastRange = apierror.ErrorCodeBetaIPAllowlistCannotRemoveLastRange

// Two elements of `ip_ranges` are the same network.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistDuplicateRangeErrorDetails] details.
const ErrorCodeBetaIPAllowlistDuplicateRange = apierror.ErrorCodeBetaIPAllowlistDuplicateRange

// A range the request adds is broader than the API accepts.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistRangeTooBroadErrorDetails] details.
const ErrorCodeBetaIPAllowlistRangeTooBroad = apierror.ErrorCodeBetaIPAllowlistRangeTooBroad

// The request adds and removes more ranges than one request can. Make the change
// over several requests.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistTooManyChangesErrorDetails] details.
const ErrorCodeBetaIPAllowlistTooManyChanges = apierror.ErrorCodeBetaIPAllowlistTooManyChanges

// The list would grow past the most ranges it can hold.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistTooManyRangesErrorDetails] details.
const ErrorCodeBetaIPAllowlistTooManyRanges = apierror.ErrorCodeBetaIPAllowlistTooManyRanges

// The list is enforced, and the new list leaves out the address the request came
// from.
//
// Returned with HTTP status 400 and
// [shared.BetaIPAllowlistWouldLockOutErrorDetails] details.
const ErrorCodeBetaIPAllowlistWouldLockOut = apierror.ErrorCodeBetaIPAllowlistWouldLockOut

// After this request, the External Key and the Workspace would not have the same
// user profile. A key and its Workspace must have the same user profile, or both
// have none.
//
// Returned with HTTP status 400 and [shared.KeyProfileMismatchErrorDetails]
// details.
const ErrorCodeKeyProfileMismatch = apierror.ErrorCodeKeyProfileMismatch

// The organization must accept legal terms each time it enables a connector, which
// only a signed-in owner can do, so the connector cannot be enabled through this
// API. An owner who enables it in claude.ai approves the Connector Request.
//
// Returned with HTTP status 400 and
// [shared.BetaLegalAttestationRequiredErrorDetails] details.
const ErrorCodeBetaLegalAttestationRequired = apierror.ErrorCodeBetaLegalAttestationRequired

// The model does not accept the name of an MCP server that the request names, in
// `mcp_servers` or in an `mcp_tool_use` block. Rename the server everywhere the
// request names it, then retry.
//
// Returned with HTTP status 400 and [shared.BetaMCPServerNameInvalidErrorDetails]
// details.
const ErrorCodeBetaMCPServerNameInvalid = apierror.ErrorCodeBetaMCPServerNameInvalid

// One or more images or documents in the request could not be downloaded from
// their URLs, and trying again is not expected to help. Fix the URL of each block
// in `paths`, send its content another way, or remove it, then retry.
//
// Returned with HTTP status 400 and [shared.MediaDownloadFailedErrorDetails]
// details.
const ErrorCodeMediaDownloadFailed = apierror.ErrorCodeMediaDownloadFailed

// The content of one or more images or documents in the request is corrupt, is not
// the kind of file that the block takes, or cannot be rendered. Replace or remove
// each block in `paths`, then retry. Token counting stops at the first PDF that
// fails, and then lists only that block.
//
// Returned with HTTP status 400 and [shared.MediaProcessingFailedErrorDetails]
// details.
const ErrorCodeMediaProcessingFailed = apierror.ErrorCodeMediaProcessingFailed

// The organization has reached its limit of active API keys.
//
// Returned with HTTP status 400 and [shared.OrgAPIKeyLimitExceededErrorDetails]
// details.
const ErrorCodeOrgAPIKeyLimitExceeded = apierror.ErrorCodeOrgAPIKeyLimitExceeded

// The organization has reached the member limit that Anthropic set for it. Pending
// invites count toward the limit.
//
// Returned with HTTP status 400 and [shared.OrgMemberLimitExceededErrorDetails]
// details.
const ErrorCodeOrgMemberLimitExceeded = apierror.ErrorCodeOrgMemberLimitExceeded

// The feature isn't offered to this organization. The error's `message` names the
// kind of organization or, when it names none, says to contact your Anthropic
// account team.
//
// Returned with HTTP status 400 and
// [shared.BetaOrganizationNotEligibleErrorDetails] details.
const ErrorCodeBetaOrganizationNotEligible = apierror.ErrorCodeBetaOrganizationNotEligible

// The beta that the endpoint requires is not enabled for the organization. The
// message names the beta value.
//
// Returned with HTTP status 400 and
// [shared.BetaOrganizationNotEnrolledInBetaErrorDetails] details.
const ErrorCodeBetaOrganizationNotEnrolledInBeta = apierror.ErrorCodeBetaOrganizationNotEnrolledInBeta

// Anthropic has disabled the organization for trust and safety reasons. An
// organization disabled for any other reason, such as billing, does not get this
// code. `appeal_url`, when present, is where the organization can appeal.
//
// Returned with HTTP status 400 and [shared.OrganizationOnHoldErrorDetails]
// details.
const ErrorCodeOrganizationOnHold = apierror.ErrorCodeOrganizationOnHold

// The endpoint does not support the organization's type. Each endpoint's
// description says which organization types it supports.
//
// Returned with HTTP status 400 and
// [shared.OrganizationTypeNotSupportedErrorDetails] details.
const ErrorCodeOrganizationTypeNotSupported = apierror.ErrorCodeOrganizationTypeNotSupported

// Anthropic has turned off URL image and document sources, the `web_fetch` tool
// and `mcp_servers` for the organization, so the request cannot use them.
//
// Returned with HTTP status 400 and
// [shared.OrganizationURLFetchDisabledErrorDetails] details.
const ErrorCodeOrganizationURLFetchDisabled = apierror.ErrorCodeOrganizationURLFetchDisabled

// The endpoint serves only organizations that belong to a parent organization, and
// this organization belongs to none.
//
// Returned with HTTP status 400 and
// [shared.ParentOrganizationRequiredErrorDetails] details.
const ErrorCodeParentOrganizationRequired = apierror.ErrorCodeParentOrganizationRequired

// The update adds an entry, and the list would hold more distinct entries than the
// limit.
//
// Returned with HTTP status 400 and [shared.BetaPluginLimitExceededErrorDetails]
// details.
const ErrorCodeBetaPluginLimitExceeded = apierror.ErrorCodeBetaPluginLimitExceeded

// The update adds a Plugin that is not available to the organization.
//
// Returned with HTTP status 400 and [shared.BetaPluginNotAvailableErrorDetails]
// details.
const ErrorCodeBetaPluginNotAvailable = apierror.ErrorCodeBetaPluginNotAvailable

// The request can't use External Storage on this cloud provider. The error's
// message says why.
//
// Returned with HTTP status 400 and [shared.BetaProviderNotAllowedErrorDetails]
// details.
const ErrorCodeBetaProviderNotAllowed = apierror.ErrorCodeBetaProviderNotAllowed

// A role attached to an RBAC Group in the request grants owner access, so this API
// does not add members to that group (directly or through an invite), remove its
// members, or delete it. Make the change in the organization's admin settings in
// Claude.
//
// Returned with HTTP status 400 and
// [shared.RBACGroupGrantsOwnerAccessErrorDetails] details.
const ErrorCodeRBACGroupGrantsOwnerAccess = apierror.ErrorCodeRBACGroupGrantsOwnerAccess

// The RBAC Group order already has the most groups allowed. Delete another group's
// settings first.
//
// Returned with HTTP status 400 and
// [shared.BetaRBACGroupOrderLimitExceededErrorDetails] details.
const ErrorCodeBetaRBACGroupOrderLimitExceeded = apierror.ErrorCodeBetaRBACGroupOrderLimitExceeded

// The API could not finish checking whether an RBAC Group in the request grants
// owner access, so it made no change. Retrying the same request will not help.
// Make the change in the organization's admin settings in Claude.
//
// Returned with HTTP status 400 and
// [shared.RBACGroupOwnerAccessUnconfirmedErrorDetails] details.
const ErrorCodeRBACGroupOwnerAccessUnconfirmed = apierror.ErrorCodeRBACGroupOwnerAccessUnconfirmed

// The request names a region code that the control does not take from this
// organization. The message names the field.
//
// Returned with HTTP status 400 and [shared.BetaRegionNotSupportedErrorDetails]
// details.
const ErrorCodeBetaRegionNotSupported = apierror.ErrorCodeBetaRegionNotSupported

// The requested page of the report has more usage than one page can hold. Send a
// lower `limit` and page through the rest.
//
// Returned with HTTP status 400 and [shared.BetaReportPageTooLargeErrorDetails]
// details.
const ErrorCodeBetaReportPageTooLarge = apierror.ErrorCodeBetaReportPageTooLarge

// The update adds an entry, and the request or the Bundle would hold more than the
// limit.
//
// Returned with HTTP status 400 and
// [shared.BetaRepositoryLimitExceededErrorDetails] details.
const ErrorCodeBetaRepositoryLimitExceeded = apierror.ErrorCodeBetaRepositoryLimitExceeded

// An added entry names nothing available to the organization.
//
// Returned with HTTP status 400 and
// [shared.BetaRepositoryNotAvailableErrorDetails] details.
const ErrorCodeBetaRepositoryNotAvailable = apierror.ErrorCodeBetaRepositoryNotAvailable

// An added entry of `repositories` would raise read-only access that the Bundle
// grants, and the request leaves `read_only_repositories` out.
//
// Returned with HTTP status 400 and [shared.BetaRepositoryReadOnlyErrorDetails]
// details.
const ErrorCodeBetaRepositoryReadOnly = apierror.ErrorCodeBetaRepositoryReadOnly

// An added entry is a former name of a repository that is available to the
// organization.
//
// Returned with HTTP status 400 and [shared.BetaRepositoryRenamedErrorDetails]
// details.
const ErrorCodeBetaRepositoryRenamed = apierror.ErrorCodeBetaRepositoryRenamed

// An added entry of `read_only_repositories` names a repository that the Bundle
// grants write access to, and the request leaves `repositories` out.
//
// Returned with HTTP status 400 and [shared.BetaRepositoryWritableErrorDetails]
// details.
const ErrorCodeBetaRepositoryWritable = apierror.ErrorCodeBetaRepositoryWritable

// The request body is not valid for its `Content-Encoding`.
//
// Returned with HTTP status 400 and
// [shared.RequestBodyEncodingInvalidErrorDetails] details.
const ErrorCodeRequestBodyEncodingInvalid = apierror.ErrorCodeRequestBodyEncodingInvalid

// The request's `Content-Encoding` is not supported.
//
// Returned with HTTP status 400 and
// [shared.RequestBodyEncodingUnsupportedErrorDetails] details.
const ErrorCodeRequestBodyEncodingUnsupported = apierror.ErrorCodeRequestBodyEncodingUnsupported

// The request body did not finish arriving in time, so nothing was done. Send a
// smaller body, or send it over a faster connection.
//
// Returned with HTTP status 400 and [shared.BetaRequestBodyTimeoutErrorDetails]
// details.
const ErrorCodeBetaRequestBodyTimeout = apierror.ErrorCodeBetaRequestBodyTimeout

// The request body holds more JSON values than the limit. Each string, number,
// boolean, null, array and object counts, at any depth; object keys do not. Send a
// request with fewer values.
//
// Returned with HTTP status 400 and
// [shared.RequestJSONValuesLimitExceededErrorDetails] details.
const ErrorCodeRequestJSONValuesLimitExceeded = apierror.ErrorCodeRequestJSONValuesLimitExceeded

// The request differs from the paused request in a field that it must keep, or the
// blocks you appended are not the complete blocks returned before the pause. The
// message names the first field that differs. Send the same value, or the complete
// blocks.
//
// Returned with HTTP status 400 and
// [shared.BetaResumptionRequestChangedErrorDetails] details.
const ErrorCodeBetaResumptionRequestChanged = apierror.ErrorCodeBetaResumptionRequestChanged

// `resumption.token` is malformed or was not issued by Anthropic. Send the token
// from the paused response, unchanged.
//
// Returned with HTTP status 400 and
// [shared.BetaResumptionTokenInvalidErrorDetails] details.
const ErrorCodeBetaResumptionTokenInvalid = apierror.ErrorCodeBetaResumptionTokenInvalid

// With `resumption` enabled, only a token can continue this response. Send the
// token from the paused response. If it has no token, start a new turn or disable
// `resumption`.
//
// Returned with HTTP status 400 and
// [shared.BetaResumptionTokenRequiredErrorDetails] details.
const ErrorCodeBetaResumptionTokenRequired = apierror.ErrorCodeBetaResumptionTokenRequired

// The request could not continue from `resumption.token`. To start a new turn,
// remove the token and the blocks you appended, or on a Thread, create a new
// Thread.
//
// Returned with HTTP status 400 and
// [shared.BetaResumptionTokenUnusableErrorDetails] details.
const ErrorCodeBetaResumptionTokenUnusable = apierror.ErrorCodeBetaResumptionTokenUnusable

// The version in `plugin_version_id` did not pass its content scan, so it cannot
// be served.
//
// Returned with HTTP status 400 and [shared.ScanFailedErrorDetails] details.
const ErrorCodeScanFailed = apierror.ErrorCodeScanFailed

// The organization has reached its limit of settings documents, counting unused
// ones. An owner can remove unused documents in claude.ai. Deleting a group's
// settings or clearing the default settings also frees a document, if nothing else
// uses it. None of these works once the organization has also reached its settings
// history limit.
//
// Returned with HTTP status 400 and
// [shared.BetaSettingsDocumentLimitExceededErrorDetails] details.
const ErrorCodeBetaSettingsDocumentLimitExceeded = apierror.ErrorCodeBetaSettingsDocumentLimitExceeded

// The organization has reached its settings history limit, a cap on stored
// versions of its settings documents. Nothing in the API or claude.ai lowers the
// count, so contact support. Creating or deleting group settings, creating or
// clearing the default settings, and reordering are refused. Changing the mode
// still works, unless it would copy the organization settings into a new default.
//
// Returned with HTTP status 400 and
// [shared.BetaSettingsHistoryLimitExceededErrorDetails] details.
const ErrorCodeBetaSettingsHistoryLimitExceeded = apierror.ErrorCodeBetaSettingsHistoryLimitExceeded

// The request set the channel up, and `settings` was then refused. The channel
// stays set up with every setting unset.
//
// Returned with HTTP status 400 and
// [shared.BetaSlackChannelSetUpSettingsRefusedErrorDetails] details.
const ErrorCodeBetaSlackChannelSetUpSettingsRefused = apierror.ErrorCodeBetaSlackChannelSetUpSettingsRefused

// The Workspace has reached its limit of 100 different External Storage resources
// attached over its lifetime. Detached storage counts toward the limit until it is
// deleted.
//
// Returned with HTTP status 400 and
// [shared.BetaStorageAttachLimitReachedErrorDetails] details.
const ErrorCodeBetaStorageAttachLimitReached = apierror.ErrorCodeBetaStorageAttachLimitReached

// Anthropic has no room for this External Storage at the moment. Contact your
// Anthropic account team.
//
// Returned with HTTP status 400 and
// [shared.BetaStorageCapacityReachedErrorDetails] details.
const ErrorCodeBetaStorageCapacityReached = apierror.ErrorCodeBetaStorageCapacityReached

// Anthropic has not approved keeping data in a customer-owned storage bucket for
// the organization, project or user profile this request applies to, or has paused
// or withdrawn its approval. If you did not expect this, contact Anthropic.
//
// Returned with HTTP status 400 and [shared.BetaStorageNotApprovedErrorDetails]
// details.
const ErrorCodeBetaStorageNotApproved = apierror.ErrorCodeBetaStorageNotApproved

// This External Storage can't be attached to the setting named in `field`. The
// error's `message` says why.
//
// Returned with HTTP status 400 and [shared.BetaStorageNotAttachableErrorDetails]
// details.
const ErrorCodeBetaStorageNotAttachable = apierror.ErrorCodeBetaStorageNotAttachable

// The Workspace's storage and its user profile don't match: the Workspace and its
// storage must have the same user profile, or both have none.
//
// Returned with HTTP status 400 and [shared.StorageProfileMismatchErrorDetails]
// details.
const ErrorCodeStorageProfileMismatch = apierror.ErrorCodeStorageProfileMismatch

// This storage is bound to a different user profile from storage the Workspace has
// attached, or from active or draining storage it once had for safeguards data.
// Detaching storage the Workspace uses only for transcripts clears this. Detaching
// safeguards storage doesn't, so use a new Workspace instead.
//
// Returned with HTTP status 400 and
// [shared.BetaStorageProfileStillRequiredErrorDetails] details.
const ErrorCodeBetaStorageProfileStillRequired = apierror.ErrorCodeBetaStorageProfileStillRequired

// The organization's file storage quota is exhausted. Delete files to free up
// space, then retry the upload.
//
// Returned with HTTP status 400 and [shared.StorageQuotaExceededErrorDetails]
// details.
const ErrorCodeStorageQuotaExceeded = apierror.ErrorCodeStorageQuotaExceeded

// The External Storage failed verification, so the request changed nothing.
// `failed_checks` lists what to fix.
//
// Returned with HTTP status 400 and
// [shared.BetaStorageVerificationFailedErrorDetails] details.
const ErrorCodeBetaStorageVerificationFailed = apierror.ErrorCodeBetaStorageVerificationFailed

// The tag key is archived. Values cannot be added to it, and a project's value for
// it can only be removed or sent back unchanged.
//
// Returned with HTTP status 400 and [shared.BetaTagKeyArchivedErrorDetails]
// details.
const ErrorCodeBetaTagKeyArchived = apierror.ErrorCodeBetaTagKeyArchived

// The tag key accepts any value, so this API does not list its values or add
// values to it. An owner can switch it to a list in claude.ai's settings.
//
// Returned with HTTP status 400 and [shared.BetaTagKeyNotListErrorDetails]
// details.
const ErrorCodeBetaTagKeyNotList = apierror.ErrorCodeBetaTagKeyNotList

// The tag key accepts any value except the archived values on its list, and this
// is one of them, so only a project that already has it can keep it. Use another
// value.
//
// Returned with HTTP status 400 and [shared.BetaTagValueArchivedErrorDetails]
// details.
const ErrorCodeBetaTagValueArchived = apierror.ErrorCodeBetaTagValueArchived

// The tag key accepts only its active listed values, or the value the project
// already has. Add the value to the list first; an archived value must be made
// active again in claude.ai's settings.
//
// Returned with HTTP status 400 and [shared.BetaTagValueNotOnListErrorDetails]
// details.
const ErrorCodeBetaTagValueNotOnList = apierror.ErrorCodeBetaTagValueNotOnList

// The response that `previous_message_id` names has already been continued, and
// each response can be continued only once. Continue from the Thread's most recent
// response `id`.
//
// Returned with HTTP status 400 and [shared.ThreadAlreadyContinuedErrorDetails]
// details.
const ErrorCodeThreadAlreadyContinued = apierror.ErrorCodeThreadAlreadyContinued

// Another request is still continuing from the same `previous_message_id`. Wait
// for it to complete and continue from its response `id`, or replay the full
// conversation with `thread: {"type": "create"}`.
//
// Returned with HTTP status 400 and [shared.ThreadContinueInFlightErrorDetails]
// details.
const ErrorCodeThreadContinueInFlight = apierror.ErrorCodeThreadContinueInFlight

// A field that must stay the same across a Thread's turns differs from the value
// stored with the Thread; the message names each such field. Send the stored
// values, or replay the full conversation with `thread: {"type": "create"}` to
// change them.
//
// Returned with HTTP status 400 and [shared.ThreadFingerprintMismatchErrorDetails]
// details.
const ErrorCodeThreadFingerprintMismatch = apierror.ErrorCodeThreadFingerprintMismatch

// The request combines `thread` with a request field or an organization setting
// that Threads do not support; `unsupported`, when present, names it. Send the
// full conversation without `thread`, or change that field.
//
// Returned with HTTP status 400 and [shared.ThreadUnsupportedRequestErrorDetails]
// details.
const ErrorCodeThreadUnsupportedRequest = apierror.ErrorCodeThreadUnsupportedRequest

// There are more connector requests than this endpoint can read in one call, and
// retrying will not help. The message says which filter, if any, narrows the call.
//
// Returned with HTTP status 400 and
// [shared.BetaTooManyConnectorRequestsErrorDetails] details.
const ErrorCodeBetaTooManyConnectorRequests = apierror.ErrorCodeBetaTooManyConnectorRequests

// The organization has more connectors than this endpoint can list or, with the
// `enabled` filter, more connector tool restrictions than it can filter by, and
// retrying will not help. The message says whether listing without `enabled` will.
//
// Returned with HTTP status 400 and [shared.BetaTooManyConnectorsErrorDetails]
// details.
const ErrorCodeBetaTooManyConnectors = apierror.ErrorCodeBetaTooManyConnectors

// The tag key already has the maximum number of active values on its list. Archive
// values in claude.ai's settings first.
//
// Returned with HTTP status 400 and
// [shared.BetaTooManyListedTagValuesErrorDetails] details.
const ErrorCodeBetaTooManyListedTagValues = apierror.ErrorCodeBetaTooManyListedTagValues

// A day in the report has usage in more groups than the report can return. The
// error message names the endpoint to use instead.
//
// Returned with HTTP status 400 and [shared.BetaTooManyReportGroupsErrorDetails]
// details.
const ErrorCodeBetaTooManyReportGroups = apierror.ErrorCodeBetaTooManyReportGroups

// The tag key accepts any value and has reached its limit of different values that
// are not on its list. Use a value it has had before, use another tag key, or have
// an owner switch it to a list in claude.ai's settings and add the value to the
// list.
//
// Returned with HTTP status 400 and
// [shared.BetaTooManyUnlistedTagValuesErrorDetails] details.
const ErrorCodeBetaTooManyUnlistedTagValues = apierror.ErrorCodeBetaTooManyUnlistedTagValues

// A tool made available in `messages` takes a name that an available tool of
// another kind, or of another MCP server, already holds.
//
// Returned with HTTP status 400 and [shared.ToolNameConflictErrorDetails] details.
const ErrorCodeToolNameConflict = apierror.ErrorCodeToolNameConflict

// A tool change or MCP tool listing references a tool or MCP server that is not
// defined at that position in the conversation.
//
// Returned with HTTP status 400 and [shared.ToolReferenceUnresolvedErrorDetails]
// details.
const ErrorCodeToolReferenceUnresolved = apierror.ErrorCodeToolReferenceUnresolved

// The request would leave the Workspace with `inference_data_privacy.human_review`
// disabled and `inference_data_privacy.transcripts_storage` not set to External
// Storage. With human review disabled, the organization reviews its own flagged
// requests, and for this Workspace it can receive them only in that storage.
//
// Returned with HTTP status 400 and
// [shared.BetaTranscriptsStorageRequiredErrorDetails] details.
const ErrorCodeBetaTranscriptsStorageRequired = apierror.ErrorCodeBetaTranscriptsStorageRequired

// A key in `tags` does not exactly match the name of one of the organization's tag
// keys (case-sensitive).
//
// Returned with HTTP status 400 and [shared.BetaUnknownTagKeyErrorDetails]
// details.
const ErrorCodeBetaUnknownTagKey = apierror.ErrorCodeBetaUnknownTagKey

// The request's `Content-Type` header names a charset other than UTF-8, ISO-8859-1
// or US-ASCII. Send the request with no charset, or with one of these.
//
// Returned with HTTP status 400 and [shared.UnsupportedCharsetErrorDetails]
// details.
const ErrorCodeUnsupportedCharset = apierror.ErrorCodeUnsupportedCharset

// `provider_config.region` is not a region where External Storage is available.
//
// Returned with HTTP status 400 and [shared.BetaUnsupportedRegionErrorDetails]
// details.
const ErrorCodeBetaUnsupportedRegion = apierror.ErrorCodeBetaUnsupportedRegion

// An earlier delete of a user profile removed it from the Workspace, and a user
// profile can't be attached to that Workspace again. Create a new Workspace for
// the user profile.
//
// Returned with HTTP status 400 and [shared.UserProfileClearedErrorDetails]
// details.
const ErrorCodeUserProfileCleared = apierror.ErrorCodeUserProfileCleared

// The request depends on a user profile that does not exist in the organization or
// is no longer active. The request either names this user profile by ID, or names
// a resource, such as an External Key, that is bound to it.
//
// Returned with HTTP status 400 and [shared.UserProfileNotFoundErrorDetails]
// details.
const ErrorCodeUserProfileNotFound = apierror.ErrorCodeUserProfileNotFound

// The request sets `billing_policy.bill_to` to `"user_profile"` but names no user
// profile. Name the profile to bill in the `anthropic-user-profile-id` header.
//
// Returned with HTTP status 400 and [shared.UserProfileRequiredErrorDetails]
// details.
const ErrorCodeUserProfileRequired = apierror.ErrorCodeUserProfileRequired

// The workspace has reached its limit of active API keys.
//
// Returned with HTTP status 400 and
// [shared.WorkspaceAPIKeyLimitExceededErrorDetails] details.
const ErrorCodeWorkspaceAPIKeyLimitExceeded = apierror.ErrorCodeWorkspaceAPIKeyLimitExceeded

// The request's Workspace has Human Review turned off, and this operation is not
// available there. Use a Workspace with Human Review on.
//
// Returned with HTTP status 400 and
// [shared.WorkspaceHumanReviewDisabledErrorDetails] details.
const ErrorCodeWorkspaceHumanReviewDisabled = apierror.ErrorCodeWorkspaceHumanReviewDisabled

// The workspace has reached the member limit that Anthropic set for it.
//
// Returned with HTTP status 400 and
// [shared.WorkspaceMemberLimitExceededErrorDetails] details.
const ErrorCodeWorkspaceMemberLimitExceeded = apierror.ErrorCodeWorkspaceMemberLimitExceeded

// The request breaks the organization's Workspace Policy. The message says which
// rule it broke; an organization admin can see and change the policy in the
// Console.
//
// Returned with HTTP status 400 and [shared.WorkspacePolicyViolationErrorDetails]
// details.
const ErrorCodeWorkspacePolicyViolation = apierror.ErrorCodeWorkspacePolicyViolation

// Anthropic cannot currently bill the organization linked to the request's user
// profile, for a reason that lies with that organization's own account. The
// response does not say what the reason is.
//
// Returned with HTTP status 402 and
// [shared.LinkedOrganizationBillingUnavailableErrorDetails] details.
const ErrorCodeLinkedOrganizationBillingUnavailable = apierror.ErrorCodeLinkedOrganizationBillingUnavailable

// The organization linked to the request's user profile has reached a spend limit
// that it set, or lacks credit for the request. The response does not say which
// applies.
//
// Returned with HTTP status 402 and
// [shared.LinkedOrganizationSpendLimitReachedErrorDetails] details.
const ErrorCodeLinkedOrganizationSpendLimitReached = apierror.ErrorCodeLinkedOrganizationSpendLimitReached

// The API could not confirm that this request came from your organization, so it
// refused a change to an API key. If you were updating an API key, the key did not
// change. If you were archiving a service account, it is archived, but some of its
// API keys are not. If you were removing a user, they are still a member, but they
// may be signed out and some of their API keys may be turned off. It is safe to
// send the same request again. If the error continues, contact Anthropic support
// and give them the `request_id` from this response.
//
// Returned with HTTP status 403 and
// [shared.APIKeyRequesterUnconfirmedErrorDetails] details.
const ErrorCodeAPIKeyRequesterUnconfirmed = apierror.ErrorCodeAPIKeyRequesterUnconfirmed

// The API key lacks the scope the request needs: `read:claude_tag` for a read,
// `write:claude_tag` for a change.
//
// Returned with HTTP status 403 and [shared.BetaAPIKeyScopeMissingErrorDetails]
// details.
const ErrorCodeBetaAPIKeyScopeMissing = apierror.ErrorCodeBetaAPIKeyScopeMissing

// The member has the `managed` role, and this API key or token cannot sign them
// out. The error message says which keys and tokens can.
//
// Returned with HTTP status 403 and
// [shared.BetaCannotSignOutManagedMemberErrorDetails] details.
const ErrorCodeBetaCannotSignOutManagedMember = apierror.ErrorCodeBetaCannotSignOutManagedMember

// The member is a membership admin, and the person the API key or token belongs to
// is not allowed to sign out membership admins.
//
// Returned with HTTP status 403 and
// [shared.BetaCannotSignOutMembershipAdminErrorDetails] details.
const ErrorCodeBetaCannotSignOutMembershipAdmin = apierror.ErrorCodeBetaCannotSignOutMembershipAdmin

// The member is an owner or has owner permissions, and this API key or token
// cannot sign them out. In a Claude Enterprise organization, an API key with the
// `write:members` scope can.
//
// Returned with HTTP status 403 and [shared.BetaCannotSignOutOwnerErrorDetails]
// details.
const ErrorCodeBetaCannotSignOutOwner = apierror.ErrorCodeBetaCannotSignOutOwner

// This OAuth token cannot sign out a membership admin or a member whose roles
// grant owner, user management, or identity and access management.
//
// Returned with HTTP status 403 and
// [shared.BetaCannotSignOutPrivilegedMemberErrorDetails] details.
const ErrorCodeBetaCannotSignOutPrivilegedMember = apierror.ErrorCodeBetaCannotSignOutPrivilegedMember

// Bundle Credentials are not enabled for the organization. An organization owner
// can delete the credential in claude.ai.
//
// Returned with HTTP status 403 and
// [shared.BetaClaudeTagCredentialsNotEnabledErrorDetails] details.
const ErrorCodeBetaClaudeTagCredentialsNotEnabled = apierror.ErrorCodeBetaClaudeTagCredentialsNotEnabled

// Changes through the Claude Tag API are not enabled for the organization.
//
// Returned with HTTP status 403 and
// [shared.BetaClaudeTagWritesNotEnabledErrorDetails] details.
const ErrorCodeBetaClaudeTagWritesNotEnabled = apierror.ErrorCodeBetaClaudeTagWritesNotEnabled

// The organization's compliance configuration does not let Claude Tag store
// anything new.
//
// Returned with HTTP status 403 and
// [shared.BetaComplianceConfigurationRestrictedErrorDetails] details.
const ErrorCodeBetaComplianceConfigurationRestricted = apierror.ErrorCodeBetaComplianceConfigurationRestricted

// Anthropic has turned off creating environments for this organization. Existing
// environments still work.
//
// Returned with HTTP status 403 and
// [shared.BetaEnvironmentCreateDisabledErrorDetails] details.
const ErrorCodeBetaEnvironmentCreateDisabled = apierror.ErrorCodeBetaEnvironmentCreateDisabled

// Anthropic has turned off updating environments for this organization. Existing
// environments still work as they are.
//
// Returned with HTTP status 403 and
// [shared.BetaEnvironmentUpdateDisabledErrorDetails] details.
const ErrorCodeBetaEnvironmentUpdateDisabled = apierror.ErrorCodeBetaEnvironmentUpdateDisabled

// Anthropic sets this organization's IP allowlist, so only Anthropic support can
// change it.
//
// Returned with HTTP status 403 and
// [shared.BetaIPAllowlistChangesDisabledErrorDetails] details.
const ErrorCodeBetaIPAllowlistChangesDisabled = apierror.ErrorCodeBetaIPAllowlistChangesDisabled

// The organization's IP allowlist is enforced, and the request came from an
// address outside it or from an unknown address.
//
// Returned with HTTP status 403 and [shared.BetaIPNotInAllowedRangeErrorDetails]
// details.
const ErrorCodeBetaIPNotInAllowedRange = apierror.ErrorCodeBetaIPNotInAllowedRange

// The organization can only send requests that are billed to a customer through
// Linked billing. This request doesn't bill a user profile, or it bills one that's
// linked to the organization itself. Set `billing_policy.bill_to` to
// `"user_profile"` and name the customer's user profile in the
// `anthropic-user-profile-id` header.
//
// Returned with HTTP status 403 and [shared.LinkedBillingRequiredErrorDetails]
// details.
const ErrorCodeLinkedBillingRequired = apierror.ErrorCodeLinkedBillingRequired

// The credential is not a scoped API key that is bound at the organization level.
//
// Returned with HTTP status 403 and
// [shared.BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails] details.
const ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired = apierror.ErrorCodeBetaOrganizationLevelScopedAPIKeyRequired

// An admin of the organization has turned off MCP servers in the Console, so the
// request cannot use `mcp_servers`.
//
// Returned with HTTP status 403 and
// [shared.BetaOrganizationMCPServersDisabledErrorDetails] details.
const ErrorCodeBetaOrganizationMCPServersDisabled = apierror.ErrorCodeBetaOrganizationMCPServersDisabled

// An admin of the organization has turned off URL sources in the Console, so the
// request cannot give an image or document by URL.
//
// Returned with HTTP status 403 and
// [shared.OrganizationMediaURLsDisabledErrorDetails] details.
const ErrorCodeOrganizationMediaURLsDisabled = apierror.ErrorCodeOrganizationMediaURLsDisabled

// Remote sessions are not enabled for the organization.
//
// Returned with HTTP status 403 and
// [shared.BetaRemoteSessionsNotEnabledErrorDetails] details.
const ErrorCodeBetaRemoteSessionsNotEnabled = apierror.ErrorCodeBetaRemoteSessionsNotEnabled

// The request came from a Claude sandbox with restricted network access, which is
// not allowed to make this request. Send it from outside the sandbox, or from a
// sandbox with unrestricted network access.
//
// Returned with HTTP status 403 and [shared.SandboxEgressRestrictedErrorDetails]
// details.
const ErrorCodeSandboxEgressRestricted = apierror.ErrorCodeSandboxEgressRestricted

// The organization cannot retrieve, set or delete spend limits with an Admin API
// credential.
//
// Returned with HTTP status 403 and
// [shared.BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails] details.
const ErrorCodeBetaSpendLimitsAdminAPIWritesNotEnabled = apierror.ErrorCodeBetaSpendLimitsAdminAPIWritesNotEnabled

// The customer that the request's user profile represents has not authorized the
// caller to bill them, or the authorization that the request's credential uses has
// ended. The response does not say which applies.
//
// Returned with HTTP status 403 and
// [shared.UserProfileBillingNotAuthorizedErrorDetails] details.
const ErrorCodeUserProfileBillingNotAuthorized = apierror.ErrorCodeUserProfileBillingNotAuthorized

// The request's user profile cannot be billed. The response gives no more specific
// error code and does not say what the reason is.
//
// Returned with HTTP status 403 and [shared.UserProfileNotBillableErrorDetails]
// details.
const ErrorCodeUserProfileNotBillable = apierror.ErrorCodeUserProfileNotBillable

// The version's file has been retired. List the versions again and download the
// newest.
//
// Returned with HTTP status 404 and
// [shared.BetaEligibilityListFileRetiredErrorDetails] details.
const ErrorCodeBetaEligibilityListFileRetired = apierror.ErrorCodeBetaEligibilityListFileRetired

// No version of an eligibility list that the organization can read has this ID.
//
// Returned with HTTP status 404 and
// [shared.BetaEligibilityListNotFoundErrorDetails] details.
const ErrorCodeBetaEligibilityListNotFound = apierror.ErrorCodeBetaEligibilityListNotFound

// `settings.environment_id` names no Environment within the organization's reach.
//
// Returned with HTTP status 404 and [shared.BetaEnvironmentNotFoundErrorDetails]
// details.
const ErrorCodeBetaEnvironmentNotFound = apierror.ErrorCodeBetaEnvironmentNotFound

// The file's `expires_at` has passed, so its content is no longer available.
//
// Returned with HTTP status 404 and [shared.FileExpiredErrorDetails] details.
const ErrorCodeFileExpired = apierror.ErrorCodeFileExpired

// This RBAC Group has no Claude Code managed settings.
//
// Returned with HTTP status 404 and
// [shared.BetaRBACGroupManagedSettingsNotFoundErrorDetails] details.
const ErrorCodeBetaRBACGroupManagedSettingsNotFound = apierror.ErrorCodeBetaRBACGroupManagedSettingsNotFound

// The RBAC Group is not one of the organization's groups.
//
// Returned with HTTP status 404 and [shared.BetaRBACGroupNotFoundErrorDetails]
// details.
const ErrorCodeBetaRBACGroupNotFound = apierror.ErrorCodeBetaRBACGroupNotFound

// No RBAC Role with this ID was found.
//
// Returned with HTTP status 404 and [shared.RBACRoleNotFoundErrorDetails] details.
const ErrorCodeRBACRoleNotFound = apierror.ErrorCodeRBACRoleNotFound

// `settings.environment_id` names no Environment within the organization's reach,
// and the request had set the channel up by then. The channel stays set up with
// every setting unset.
//
// Returned with HTTP status 404 and
// [shared.BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails] details.
const ErrorCodeBetaSlackChannelSetUpEnvironmentNotFound = apierror.ErrorCodeBetaSlackChannelSetUpEnvironmentNotFound

// No usable Thread state was found for `previous_message_id`. Replay the full
// conversation with `thread: {"type": "create"}` to start a new Thread.
//
// Returned with HTTP status 404 and [shared.ThreadNotFoundErrorDetails] details.
const ErrorCodeThreadNotFound = apierror.ErrorCodeThreadNotFound

// Another change to the organization's members is in progress. Retry the request
// once it completes.
//
// Returned with HTTP status 409 and
// [shared.ConcurrentMembershipChangeErrorDetails] details.
const ErrorCodeConcurrentMembershipChange = apierror.ErrorCodeConcurrentMembershipChange

// Another credential of the Bundle has the same `allowed_hosts` and
// `path_prefixes`.
//
// Returned with HTTP status 409 and
// [shared.BetaCredentialAlreadyExistsErrorDetails] details.
const ErrorCodeBetaCredentialAlreadyExists = apierror.ErrorCodeBetaCredentialAlreadyExists

// `allowed_hosts` covers a host that a read-only credential of the Bundle also
// covers.
//
// Returned with HTTP status 409 and [shared.BetaCredentialHostInUseErrorDetails]
// details.
const ErrorCodeBetaCredentialHostInUse = apierror.ErrorCodeBetaCredentialHostInUse

// Another Bundle Domain of the Bundle has the same `match` and `action`.
//
// Returned with HTTP status 409 and [shared.BetaDomainAlreadyExistsErrorDetails]
// details.
const ErrorCodeBetaDomainAlreadyExists = apierror.ErrorCodeBetaDomainAlreadyExists

// The external key changed while the request was validating it. Send the request
// again.
//
// Returned with HTTP status 409 and [shared.ExternalKeyChangedErrorDetails]
// details.
const ErrorCodeExternalKeyChanged = apierror.ErrorCodeExternalKeyChanged

// Another organization has data controls turned on for this Google Cloud project,
// or turned them off recently. The message says how long to wait.
//
// Returned with HTTP status 409 and
// [shared.BetaGCPProjectControlledByAnotherOrganizationErrorDetails] details.
const ErrorCodeBetaGCPProjectControlledByAnotherOrganization = apierror.ErrorCodeBetaGCPProjectControlledByAnotherOrganization

// Other changes to the organization were in progress, so nothing was saved. Repeat
// the request.
//
// Returned with HTTP status 409 and [shared.BetaIPAllowlistBusyErrorDetails]
// details.
const ErrorCodeBetaIPAllowlistBusy = apierror.ErrorCodeBetaIPAllowlistBusy

// The list has changed since `ip_ranges_version` was read, so nothing was saved.
// Read the list again.
//
// Returned with HTTP status 409 and
// [shared.BetaIPAllowlistVersionMismatchErrorDetails] details.
const ErrorCodeBetaIPAllowlistVersionMismatch = apierror.ErrorCodeBetaIPAllowlistVersionMismatch

// The marketplace already holds this name. `plugin_id` is the Plugin that holds
// it, and can be absent.
//
// Returned with HTTP status 409 and [shared.PluginNameTakenErrorDetails] details.
const ErrorCodePluginNameTaken = apierror.ErrorCodePluginNameTaken

// The content scan of the version in `plugin_version_id` is still running. Retry
// once the scan finishes.
//
// Returned with HTTP status 409 and [shared.ScanPendingErrorDetails] details.
const ErrorCodeScanPending = apierror.ErrorCodeScanPending

// One of the Plugin's skills has the name of an organization skill that this API
// does not list. `skill_name` is that name.
//
// Returned with HTTP status 409 and [shared.SkillNameTakenErrorDetails] details.
const ErrorCodeSkillNameTaken = apierror.ErrorCodeSkillNameTaken

// A custom skill the request names is stored under an encryption key state the
// workspace cannot currently decrypt.
//
// Returned with HTTP status 409 and
// [shared.SkillReadBlockedUndecryptableErrorDetails] details.
const ErrorCodeSkillReadBlockedUndecryptable = apierror.ErrorCodeSkillReadBlockedUndecryptable

// The request set the channel up, and something else then changed the channel or
// removed it. Nothing of `settings` was stored.
//
// Returned with HTTP status 409 and
// [shared.BetaSlackChannelSetUpSettingsConflictErrorDetails] details.
const ErrorCodeBetaSlackChannelSetUpSettingsConflict = apierror.ErrorCodeBetaSlackChannelSetUpSettingsConflict

// The organization already has External Storage for this bucket that it has not
// deleted. List the organization's External Storage to find it.
//
// Returned with HTTP status 409 and
// [shared.BetaStorageAlreadyRegisteredErrorDetails] details.
const ErrorCodeBetaStorageAlreadyRegistered = apierror.ErrorCodeBetaStorageAlreadyRegistered

// The Workspace was archived, but External Storage was attached to it during the
// archive and is still attached. To detach it, archive the Workspace again as a
// caller with the `data-controls:external-storage:attach` permission.
//
// Returned with HTTP status 409 and
// [shared.StorageAttachedDuringArchiveErrorDetails] details.
const ErrorCodeStorageAttachedDuringArchive = apierror.ErrorCodeStorageAttachedDuringArchive

// Another request changed this storage setting while this one was running, so this
// request left it as it is. Read the Workspace and send the request again if you
// still want the change.
//
// Returned with HTTP status 409 and
// [shared.BetaStorageChangedConcurrentlyErrorDetails] details.
const ErrorCodeBetaStorageChangedConcurrently = apierror.ErrorCodeBetaStorageChangedConcurrently

// The bucket is already in use, or was in use recently. Name a different bucket.
//
// Returned with HTTP status 409 and [shared.BetaStorageInUseErrorDetails] details.
const ErrorCodeBetaStorageInUse = apierror.ErrorCodeBetaStorageInUse

// Another request changed the Workspace, so this request left the setting named in
// `field` as it is. The error's `message` says which of this request's other
// changes are in place. Read the Workspace and send the request again if you still
// want the change.
//
// Returned with HTTP status 409 and
// [shared.BetaWorkspaceChangedConcurrentlyErrorDetails] details.
const ErrorCodeBetaWorkspaceChangedConcurrently = apierror.ErrorCodeBetaWorkspaceChangedConcurrently

// `expected_last_heartbeat` does not match the stored heartbeat, so another worker
// may hold the lease.
//
// Returned with HTTP status 412 and
// [shared.BetaHeartbeatPreconditionFailedErrorDetails] details.
const ErrorCodeBetaHeartbeatPreconditionFailed = apierror.ErrorCodeBetaHeartbeatPreconditionFailed

// The compressed request body exceeds the request size limit once decoded.
//
// Returned with HTTP status 413 and
// [shared.RequestBodyTooLargeAfterDecodingErrorDetails] details.
const ErrorCodeRequestBodyTooLargeAfterDecoding = apierror.ErrorCodeRequestBodyTooLargeAfterDecoding

// The organization has reached the spend limit of its contract.
//
// Returned with HTTP status 429 and [shared.ContractSpendLimitReachedErrorDetails]
// details.
const ErrorCodeContractSpendLimitReached = apierror.ErrorCodeContractSpendLimitReached

// The organization has crossed the monthly API usage threshold of its API tier.
//
// Returned with HTTP status 429 and [shared.EnforcedSpendLimitReachedErrorDetails]
// details.
const ErrorCodeEnforcedSpendLimitReached = apierror.ErrorCodeEnforcedSpendLimitReached

// The request would exceed a ramp limit, which caps how fast usage can grow. Retry
// after the time in the `retry-after` header.
//
// Returned with HTTP status 429 and [shared.RampLimitExceededErrorDetails]
// details.
const ErrorCodeRampLimitExceeded = apierror.ErrorCodeRampLimitExceeded

// The request's JSON schemas can't be compiled now, usually because the
// organization reached its schema compilation limit. Retry after the time in the
// `retry-after` header.
//
// Returned with HTTP status 429 and
// [shared.SchemaCompilationRateLimitExceededErrorDetails] details.
const ErrorCodeSchemaCompilationRateLimitExceeded = apierror.ErrorCodeSchemaCompilationRateLimitExceeded

// One of the organization's approvals from Anthropic could not be read right now,
// so nothing was done. Retry, after the `Retry-After` delay if the response gives
// one.
//
// Returned with HTTP status 503 and
// [shared.BetaAuthorizationCheckUnavailableErrorDetails] details.
const ErrorCodeBetaAuthorizationCheckUnavailable = apierror.ErrorCodeBetaAuthorizationCheckUnavailable

// The members waiting on the connector were denied, but the Connector Request
// Block could not be recorded. Repeat the request to finish.
//
// Returned with HTTP status 503 and [shared.BetaBlockNotRecordedErrorDetails]
// details.
const ErrorCodeBetaBlockNotRecorded = apierror.ErrorCodeBetaBlockNotRecorded

// The connector was enabled and the Connector Request approved, but its Connector
// Request Block could not be removed. Repeat the request, or delete the block, to
// finish.
//
// Returned with HTTP status 503 and [shared.BetaBlockNotRemovedErrorDetails]
// details.
const ErrorCodeBetaBlockNotRemoved = apierror.ErrorCodeBetaBlockNotRemoved

// Some of the request's changes may have been saved and others not. Send the same
// request again to finish it; changes already saved aren't repeated.
//
// Returned with HTTP status 503 and [shared.ChangeOutcomeUnknownErrorDetails]
// details.
const ErrorCodeChangeOutcomeUnknown = apierror.ErrorCodeChangeOutcomeUnknown

// The workspace's encryption settings could not be read, so the request was
// refused. Retry in a few minutes.
//
// Returned with HTTP status 503 and [shared.CMEKContextUnavailableErrorDetails]
// details.
const ErrorCodeCMEKContextUnavailable = apierror.ErrorCodeCMEKContextUnavailable

// The workspace's customer-managed encryption key could not be reached. Retry the
// request; if this continues, check that the key is available in your key
// management service, or contact Anthropic support.
//
// Returned with HTTP status 503 and [shared.CMEKKeyUnreachableErrorDetails]
// details.
const ErrorCodeCMEKKeyUnreachable = apierror.ErrorCodeCMEKKeyUnreachable

// The Plugin version was stored but is not yet usable in claude.ai. `plugin_id`
// and `plugin_version_id` identify what was stored.
//
// Returned with HTTP status 503 and [shared.RegistrationPendingErrorDetails]
// details.
const ErrorCodeRegistrationPending = apierror.ErrorCodeRegistrationPending

// This workspace's storage isn't ready. Try again in a minute. If it still isn't
// ready after 10 minutes, check its status under Storage destinations in the
// Claude Console, then contact your Anthropic account team.
//
// Returned with HTTP status 503 and [shared.StorageNotReadyErrorDetails] details.
const ErrorCodeStorageNotReady = apierror.ErrorCodeStorageNotReady

// The Workspace was created, but some of what the request asked for did not take
// effect, or may not have. Don't send the create again. The error's `message` says
// what to do with the Workspace at `workspace_id`.
//
// Returned with HTTP status 503 and
// [shared.WorkspaceCreatedIncompleteErrorDetails] details.
const ErrorCodeWorkspaceCreatedIncomplete = apierror.ErrorCodeWorkspaceCreatedIncomplete

// The compaction could not be completed for a transient server reason. Retry the
// request.
//
// Returned with HTTP status 529 and [shared.CompactionUnavailableErrorDetails]
// details.
const ErrorCodeCompactionUnavailable = apierror.ErrorCodeCompactionUnavailable

// The server cannot check `resumption.token`, for a temporary reason. The token
// stays usable. Send the same request again.
//
// Returned with HTTP status 529 and
// [shared.BetaResumptionTokenCheckUnavailableErrorDetails] details.
const ErrorCodeBetaResumptionTokenCheckUnavailable = apierror.ErrorCodeBetaResumptionTokenCheckUnavailable

// This is an alias to an internal type.
type APIErrorObject = shared.APIErrorObject

// This is an alias to an internal type.
type AuthenticationErrorObject = shared.AuthenticationErrorObject

// This is an alias to an internal type.
type BillingErrorObject = shared.BillingErrorObject

// The API key belongs to the Claude Code workspace, and the user who created it is
// no longer a member of the organization or of that workspace.
//
// This is an alias to an internal type.
type ClaudeCodeKeyCreatorNotMemberErrorDetails = shared.ClaudeCodeKeyCreatorNotMemberErrorDetails

// The request comes from a Claude Code version older than the minimum that the
// requested model or the organization requires. Update Claude Code, then retry.
//
// This is an alias to an internal type.
type ClaudeCodeVersionTooOldErrorDetails = shared.ClaudeCodeVersionTooOldErrorDetails

// The workspace's encryption settings could not be read, so the request was
// refused. Retry in a few minutes.
//
// This is an alias to an internal type.
type CMEKContextUnavailableErrorDetails = shared.CMEKContextUnavailableErrorDetails

// The workspace's customer-managed encryption key is disabled or revoked.
// Re-enable the key, then retry.
//
// This is an alias to an internal type.
type CMEKKeyDisabledErrorDetails = shared.CMEKKeyDisabledErrorDetails

// The key management service's network access controls blocked the request to the
// workspace's customer-managed encryption key. The key itself may be healthy.
//
// This is an alias to an internal type.
type CMEKKeyNetworkBlockedErrorDetails = shared.CMEKKeyNetworkBlockedErrorDetails

// The workspace's customer-managed encryption key could not be reached. Retry the
// request; if this continues, check that the key is available in your key
// management service, or contact Anthropic support.
//
// This is an alias to an internal type.
type CMEKKeyUnreachableErrorDetails = shared.CMEKKeyUnreachableErrorDetails

// Anthropic has not approved customer-managed encryption keys for the
// organization, project or user profile this request applies to, or has paused or
// withdrawn its approval. If you did not expect this, contact Anthropic.
//
// This is an alias to an internal type.
type CMEKNotApprovedErrorDetails = shared.CMEKNotApprovedErrorDetails

// The organization has reached the spend limit of its contract.
//
// This is an alias to an internal type.
type ContractSpendLimitReachedErrorDetails = shared.ContractSpendLimitReachedErrorDetails

// The organization has crossed the monthly API usage threshold of its API tier.
//
// This is an alias to an internal type.
type EnforcedSpendLimitReachedErrorDetails = shared.EnforcedSpendLimitReachedErrorDetails

// This is an alias to an internal type.
type ErrorDetailsUnion = shared.ErrorDetailsUnion

// This is an alias to an internal type.
type ErrorObjectUnion = shared.ErrorObjectUnion

// This is an alias to an internal type.
type ErrorResponse = shared.ErrorResponse

// This is an alias to an internal type.
type ErrorType = shared.ErrorType

// Equals "invalid_request_error"
const ErrorTypeInvalidRequestError = shared.ErrorTypeInvalidRequestError

// Equals "authentication_error"
const ErrorTypeAuthenticationError = shared.ErrorTypeAuthenticationError

// Equals "billing_error"
const ErrorTypeBillingError = shared.ErrorTypeBillingError

// Equals "permission_error"
const ErrorTypePermissionError = shared.ErrorTypePermissionError

// Equals "not_found_error"
const ErrorTypeNotFoundError = shared.ErrorTypeNotFoundError

// Equals "rate_limit_error"
const ErrorTypeRateLimitError = shared.ErrorTypeRateLimitError

// Equals "timeout_error"
const ErrorTypeTimeoutError = shared.ErrorTypeTimeoutError

// Equals "api_error"
const ErrorTypeAPIError = shared.ErrorTypeAPIError

// Equals "overloaded_error"
const ErrorTypeOverloadedError = shared.ErrorTypeOverloadedError

// Equals "memory_precondition_failed_error"
const ErrorTypeMemoryPreconditionFailedError = shared.ErrorTypeMemoryPreconditionFailedError

// Equals "memory_path_conflict_error"
const ErrorTypeMemoryPathConflictError = shared.ErrorTypeMemoryPathConflictError

// Equals "conflict_error"
const ErrorTypeConflictError = shared.ErrorTypeConflictError

// This is an alias to an internal type.
type GatewayTimeoutErrorObject = shared.GatewayTimeoutErrorObject

// The request sets no `inference_geo`, and its workspace has no default inference
// geo that the request can use. Set `inference_geo` on the request, or set the
// workspace's default.
//
// This is an alias to an internal type.
type InferenceGeoRequiredErrorDetails = shared.InferenceGeoRequiredErrorDetails

// This is an alias to an internal type.
type InvalidRequestErrorObject = shared.InvalidRequestErrorObject

// The organization can only send requests that are billed to a customer through
// Linked billing. This request doesn't bill a user profile, or it bills one that's
// linked to the organization itself. Set `billing_policy.bill_to` to
// `"user_profile"` and name the customer's user profile in the
// `anthropic-user-profile-id` header.
//
// This is an alias to an internal type.
type LinkedBillingRequiredErrorDetails = shared.LinkedBillingRequiredErrorDetails

// Anthropic cannot currently bill the organization linked to the request's user
// profile, for a reason that lies with that organization's own account. The
// response does not say what the reason is.
//
// This is an alias to an internal type.
type LinkedOrganizationBillingUnavailableErrorDetails = shared.LinkedOrganizationBillingUnavailableErrorDetails

// The organization linked to the request's user profile has reached a spend limit
// that it set, or lacks credit for the request. The response does not say which
// applies.
//
// This is an alias to an internal type.
type LinkedOrganizationSpendLimitReachedErrorDetails = shared.LinkedOrganizationSpendLimitReachedErrorDetails

// This is an alias to an internal type.
type NotFoundErrorObject = shared.NotFoundErrorObject

// An admin of the organization has turned off URL sources in the Console, so the
// request cannot give an image or document by URL.
//
// This is an alias to an internal type.
type OrganizationMediaURLsDisabledErrorDetails = shared.OrganizationMediaURLsDisabledErrorDetails

// Anthropic has disabled the organization for trust and safety reasons. An
// organization disabled for any other reason, such as billing, does not get this
// code. `appeal_url`, when present, is where the organization can appeal.
//
// This is an alias to an internal type.
type OrganizationOnHoldErrorDetails = shared.OrganizationOnHoldErrorDetails

// The endpoint does not support the organization's type. Each endpoint's
// description says which organization types it supports.
//
// This is an alias to an internal type.
type OrganizationTypeNotSupportedErrorDetails = shared.OrganizationTypeNotSupportedErrorDetails

// Anthropic has turned off URL image and document sources, the `web_fetch` tool
// and `mcp_servers` for the organization, so the request cannot use them.
//
// This is an alias to an internal type.
type OrganizationURLFetchDisabledErrorDetails = shared.OrganizationURLFetchDisabledErrorDetails

// This is an alias to an internal type.
type OverloadedErrorObject = shared.OverloadedErrorObject

// The endpoint serves only organizations that belong to a parent organization, and
// this organization belongs to none.
//
// This is an alias to an internal type.
type ParentOrganizationRequiredErrorDetails = shared.ParentOrganizationRequiredErrorDetails

// This is an alias to an internal type.
type PermissionErrorObject = shared.PermissionErrorObject

// The request would exceed a ramp limit, which caps how fast usage can grow. Retry
// after the time in the `retry-after` header.
//
// This is an alias to an internal type.
type RampLimitExceededErrorDetails = shared.RampLimitExceededErrorDetails

// This is an alias to an internal type.
type RateLimitErrorObject = shared.RateLimitErrorObject

// The request body is not valid for its `Content-Encoding`.
//
// This is an alias to an internal type.
type RequestBodyEncodingInvalidErrorDetails = shared.RequestBodyEncodingInvalidErrorDetails

// The request's `Content-Encoding` is not supported.
//
// This is an alias to an internal type.
type RequestBodyEncodingUnsupportedErrorDetails = shared.RequestBodyEncodingUnsupportedErrorDetails

// The compressed request body exceeds the request size limit once decoded.
//
// This is an alias to an internal type.
type RequestBodyTooLargeAfterDecodingErrorDetails = shared.RequestBodyTooLargeAfterDecodingErrorDetails

// The request body holds more JSON values than the limit. Each string, number,
// boolean, null, array and object counts, at any depth; object keys do not. Send a
// request with fewer values.
//
// This is an alias to an internal type.
type RequestJSONValuesLimitExceededErrorDetails = shared.RequestJSONValuesLimitExceededErrorDetails

// The request came from a Claude sandbox with restricted network access, which is
// not allowed to make this request. Send it from outside the sandbox, or from a
// sandbox with unrestricted network access.
//
// This is an alias to an internal type.
type SandboxEgressRestrictedErrorDetails = shared.SandboxEgressRestrictedErrorDetails

// One of the Plugin's skills has the name of an organization skill that this API
// does not list. `skill_name` is that name.
//
// This is an alias to an internal type.
type SkillNameTakenErrorDetails = shared.SkillNameTakenErrorDetails

// This workspace's storage isn't ready. Try again in a minute. If it still isn't
// ready after 10 minutes, check its status under Storage destinations in the
// Claude Console, then contact your Anthropic account team.
//
// This is an alias to an internal type.
type StorageNotReadyErrorDetails = shared.StorageNotReadyErrorDetails

// The request's `Content-Type` header names a charset other than UTF-8, ISO-8859-1
// or US-ASCII. Send the request with no charset, or with one of these.
//
// This is an alias to an internal type.
type UnsupportedCharsetErrorDetails = shared.UnsupportedCharsetErrorDetails

// The request's Workspace has Human Review turned off, and this operation is not
// available there. Use a Workspace with Human Review on.
//
// This is an alias to an internal type.
type WorkspaceHumanReviewDisabledErrorDetails = shared.WorkspaceHumanReviewDisabledErrorDetails

// The tools available after a message exceed a limit on their number or their
// size.
//
// This is an alias to an internal type.
type AvailableToolsLimitExceededErrorDetails = shared.AvailableToolsLimitExceededErrorDetails

// `messages` holds more than one `compaction` block with content. Send only the
// block the conversation returned last.
//
// This is an alias to an internal type.
type CompactionBlockAmbiguousErrorDetails = shared.CompactionBlockAmbiguousErrorDetails

// The `compaction` block is not the first block of the conversation, or is in a
// `system` message.
//
// This is an alias to an internal type.
type CompactionBlockMisplacedErrorDetails = shared.CompactionBlockMisplacedErrorDetails

// The `compaction` block's `content` differs from the text its `signature`
// recorded.
//
// This is an alias to an internal type.
type CompactionContentMismatchErrorDetails = shared.CompactionContentMismatchErrorDetails

// The compaction request ends on an `assistant` turn that is not finished.
//
// This is an alias to an internal type.
type CompactionIncompleteTurnErrorDetails = shared.CompactionIncompleteTurnErrorDetails

// `messages` holds no `user` or `assistant` content to summarize or adopt.
//
// This is an alias to an internal type.
type CompactionNothingToSummarizeErrorDetails = shared.CompactionNothingToSummarizeErrorDetails

// The `compaction` block's `signature` does not verify.
//
// This is an alias to an internal type.
type CompactionSignatureInvalidErrorDetails = shared.CompactionSignatureInvalidErrorDetails

// The conversation references more distinct tools than a `compaction` block can
// record.
//
// This is an alias to an internal type.
type CompactionTooManyToolReferencesErrorDetails = shared.CompactionTooManyToolReferencesErrorDetails

// The `compaction` block's `tool_changes` differs from what was returned with the
// block.
//
// This is an alias to an internal type.
type CompactionToolChangesMismatchErrorDetails = shared.CompactionToolChangesMismatchErrorDetails

// The longest side of one or more images in the request exceeds the image size
// limit. Scale each image in `paths` so that neither side exceeds
// `max_side_length_pixels`, or remove it, then retry.
//
// This is an alias to an internal type.
type ImageDimensionsTooLargeErrorDetails = shared.ImageDimensionsTooLargeErrorDetails

// One or more images or documents in the request could not be downloaded from
// their URLs, and trying again is not expected to help. Fix the URL of each block
// in `paths`, send its content another way, or remove it, then retry.
//
// This is an alias to an internal type.
type MediaDownloadFailedErrorDetails = shared.MediaDownloadFailedErrorDetails

// The content of one or more images or documents in the request is corrupt, is not
// the kind of file that the block takes, or cannot be rendered. Replace or remove
// each block in `paths`, then retry. Token counting stops at the first PDF that
// fails, and then lists only that block.
//
// This is an alias to an internal type.
type MediaProcessingFailedErrorDetails = shared.MediaProcessingFailedErrorDetails

// The response that `previous_message_id` names has already been continued, and
// each response can be continued only once. Continue from the Thread's most recent
// response `id`.
//
// This is an alias to an internal type.
type ThreadAlreadyContinuedErrorDetails = shared.ThreadAlreadyContinuedErrorDetails

// Another request is still continuing from the same `previous_message_id`. Wait
// for it to complete and continue from its response `id`, or replay the full
// conversation with `thread: {"type": "create"}`.
//
// This is an alias to an internal type.
type ThreadContinueInFlightErrorDetails = shared.ThreadContinueInFlightErrorDetails

// A field that must stay the same across a Thread's turns differs from the value
// stored with the Thread; the message names each such field. Send the stored
// values, or replay the full conversation with `thread: {"type": "create"}` to
// change them.
//
// This is an alias to an internal type.
type ThreadFingerprintMismatchErrorDetails = shared.ThreadFingerprintMismatchErrorDetails

// The request combines `thread` with a request field or an organization setting
// that Threads do not support; `unsupported`, when present, names it. Send the
// full conversation without `thread`, or change that field.
//
// This is an alias to an internal type.
type ThreadUnsupportedRequestErrorDetails = shared.ThreadUnsupportedRequestErrorDetails

// This is an alias to an internal type.
type ThreadUnsupportedFeatureName = shared.ThreadUnsupportedFeatureName

// Equals "cache_control"
const ThreadUnsupportedFeatureNameCacheControl = shared.ThreadUnsupportedFeatureNameCacheControl

// Equals "context_management"
const ThreadUnsupportedFeatureNameContextManagement = shared.ThreadUnsupportedFeatureNameContextManagement

// Equals "fallbacks"
const ThreadUnsupportedFeatureNameFallbacks = shared.ThreadUnsupportedFeatureNameFallbacks

// Equals "hipaa"
const ThreadUnsupportedFeatureNameHipaa = shared.ThreadUnsupportedFeatureNameHipaa

// Equals "inference_hooks"
const ThreadUnsupportedFeatureNameInferenceHooks = shared.ThreadUnsupportedFeatureNameInferenceHooks

// Equals "thinking"
const ThreadUnsupportedFeatureNameThinking = shared.ThreadUnsupportedFeatureNameThinking

// A tool made available in `messages` takes a name that an available tool of
// another kind, or of another MCP server, already holds.
//
// This is an alias to an internal type.
type ToolNameConflictErrorDetails = shared.ToolNameConflictErrorDetails

// A tool change or MCP tool listing references a tool or MCP server that is not
// defined at that position in the conversation.
//
// This is an alias to an internal type.
type ToolReferenceUnresolvedErrorDetails = shared.ToolReferenceUnresolvedErrorDetails

// The request sets `billing_policy.bill_to` to `"user_profile"` but names no user
// profile. Name the profile to bill in the `anthropic-user-profile-id` header.
//
// This is an alias to an internal type.
type UserProfileRequiredErrorDetails = shared.UserProfileRequiredErrorDetails

// The customer that the request's user profile represents has not authorized the
// caller to bill them, or the authorization that the request's credential uses has
// ended. The response does not say which applies.
//
// This is an alias to an internal type.
type UserProfileBillingNotAuthorizedErrorDetails = shared.UserProfileBillingNotAuthorizedErrorDetails

// The request's user profile cannot be billed. The response gives no more specific
// error code and does not say what the reason is.
//
// This is an alias to an internal type.
type UserProfileNotBillableErrorDetails = shared.UserProfileNotBillableErrorDetails

// No usable Thread state was found for `previous_message_id`. Replay the full
// conversation with `thread: {"type": "create"}` to start a new Thread.
//
// This is an alias to an internal type.
type ThreadNotFoundErrorDetails = shared.ThreadNotFoundErrorDetails

// A custom skill the request names is stored under an encryption key state the
// workspace cannot currently decrypt.
//
// This is an alias to an internal type.
type SkillReadBlockedUndecryptableErrorDetails = shared.SkillReadBlockedUndecryptableErrorDetails

// The request's JSON schemas can't be compiled now, usually because the
// organization reached its schema compilation limit. Retry after the time in the
// `retry-after` header.
//
// This is an alias to an internal type.
type SchemaCompilationRateLimitExceededErrorDetails = shared.SchemaCompilationRateLimitExceededErrorDetails

// The compaction could not be completed for a transient server reason. Retry the
// request.
//
// This is an alias to an internal type.
type CompactionUnavailableErrorDetails = shared.CompactionUnavailableErrorDetails

// The request's PDFs hold too much text, or its cited documents and web search
// results could be split into too many sentences. Send less text.
//
// This is an alias to an internal type.
type DocumentTextLimitExceededErrorDetails = shared.DocumentTextLimitExceededErrorDetails

// The organization's file storage quota is exhausted. Delete files to free up
// space, then retry the upload.
//
// This is an alias to an internal type.
type StorageQuotaExceededErrorDetails = shared.StorageQuotaExceededErrorDetails

// The file has `downloadable: false`. Only files generated by a tool, such as the
// code execution tool, can be downloaded.
//
// This is an alias to an internal type.
type FileNotDownloadableErrorDetails = shared.FileNotDownloadableErrorDetails

// The file's `expires_at` has passed, so its content is no longer available.
//
// This is an alias to an internal type.
type FileExpiredErrorDetails = shared.FileExpiredErrorDetails

// The organization has reached its limit of active API keys.
//
// This is an alias to an internal type.
type OrgAPIKeyLimitExceededErrorDetails = shared.OrgAPIKeyLimitExceededErrorDetails

// The workspace has reached its limit of active API keys.
//
// This is an alias to an internal type.
type WorkspaceAPIKeyLimitExceededErrorDetails = shared.WorkspaceAPIKeyLimitExceededErrorDetails

// The API could not confirm that this request came from your organization, so it
// refused a change to an API key. If you were updating an API key, the key did not
// change. If you were archiving a service account, it is archived, but some of its
// API keys are not. If you were removing a user, they are still a member, but they
// may be signed out and some of their API keys may be turned off. It is safe to
// send the same request again. If the error continues, contact Anthropic support
// and give them the `request_id` from this response.
//
// This is an alias to an internal type.
type APIKeyRequesterUnconfirmedErrorDetails = shared.APIKeyRequesterUnconfirmedErrorDetails

// The request depends on a user profile that does not exist in the organization or
// is no longer active. The request either names this user profile by ID, or names
// a resource, such as an External Key, that is bound to it.
//
// This is an alias to an internal type.
type UserProfileNotFoundErrorDetails = shared.UserProfileNotFoundErrorDetails

// The External Key can't be deleted or reconfigured while the organization's
// Workspace Policy lists it as an allowed key.
//
// This is an alias to an internal type.
type ExternalKeyInWorkspacePolicyErrorDetails = shared.ExternalKeyInWorkspacePolicyErrorDetails

// The email address already belongs to a user in the organization. The message
// names the user.
//
// This is an alias to an internal type.
type AlreadyMemberErrorDetails = shared.AlreadyMemberErrorDetails

// The email address's domain is not one of the verified domains of the
// organization's parent organization.
//
// This is an alias to an internal type.
type CannotInviteEmailsWithUnverifiedDomainsErrorDetails = shared.CannotInviteEmailsWithUnverifiedDomainsErrorDetails

// The organization restricts invites to an allowed list of email domains, and the
// list is empty or does not include the email address's domain.
//
// This is an alias to an internal type.
type EmailDomainNotAllowedErrorDetails = shared.EmailDomainNotAllowedErrorDetails

// A pending invite already exists for the email address. The message names the
// invite.
//
// This is an alias to an internal type.
type InviteAlreadyExistsErrorDetails = shared.InviteAlreadyExistsErrorDetails

// The organization has reached the member limit that Anthropic set for it. Pending
// invites count toward the limit.
//
// This is an alias to an internal type.
type OrgMemberLimitExceededErrorDetails = shared.OrgMemberLimitExceededErrorDetails

// A role attached to an RBAC Group in the request grants owner access, so this API
// does not add members to that group (directly or through an invite), remove its
// members, or delete it. Make the change in the organization's admin settings in
// Claude.
//
// This is an alias to an internal type.
type RBACGroupGrantsOwnerAccessErrorDetails = shared.RBACGroupGrantsOwnerAccessErrorDetails

// The API could not finish checking whether an RBAC Group in the request grants
// owner access, so it made no change. Retrying the same request will not help.
// Make the change in the organization's admin settings in Claude.
//
// This is an alias to an internal type.
type RBACGroupOwnerAccessUnconfirmedErrorDetails = shared.RBACGroupOwnerAccessUnconfirmedErrorDetails

// The user is the organization's only member. Add another member before removing
// this one.
//
// This is an alias to an internal type.
type CannotRemoveLastMemberErrorDetails = shared.CannotRemoveLastMemberErrorDetails

// Another change to the organization's members is in progress. Retry the request
// once it completes.
//
// This is an alias to an internal type.
type ConcurrentMembershipChangeErrorDetails = shared.ConcurrentMembershipChangeErrorDetails

// The External Key failed Anthropic's validation, so the request was refused. The
// message gives the reason, if there is one.
//
// This is an alias to an internal type.
type ExternalKeyValidationFailedErrorDetails = shared.ExternalKeyValidationFailedErrorDetails

// Anthropic's validation of the External Key did not finish in time, so the
// request was refused. Wait a moment, then send the request again.
//
// This is an alias to an internal type.
type ExternalKeyValidationTimedOutErrorDetails = shared.ExternalKeyValidationTimedOutErrorDetails

// After this request, the External Key and the Workspace would not have the same
// user profile. A key and its Workspace must have the same user profile, or both
// have none.
//
// This is an alias to an internal type.
type KeyProfileMismatchErrorDetails = shared.KeyProfileMismatchErrorDetails

// The request breaks the organization's Workspace Policy. The message says which
// rule it broke; an organization admin can see and change the policy in the
// Console.
//
// This is an alias to an internal type.
type WorkspacePolicyViolationErrorDetails = shared.WorkspacePolicyViolationErrorDetails

// This is an alias to an internal type.
type WorkspacePolicyField = shared.WorkspacePolicyField

// Equals "external_key_id"
const WorkspacePolicyFieldExternalKeyID = shared.WorkspacePolicyFieldExternalKeyID

// The external key changed while the request was validating it. Send the request
// again.
//
// This is an alias to an internal type.
type ExternalKeyChangedErrorDetails = shared.ExternalKeyChangedErrorDetails

// The Workspace was created, but some of what the request asked for did not take
// effect, or may not have. Don't send the create again. The error's `message` says
// what to do with the Workspace at `workspace_id`.
//
// This is an alias to an internal type.
type WorkspaceCreatedIncompleteErrorDetails = shared.WorkspaceCreatedIncompleteErrorDetails

// The organization has a Business Associate Agreement (BAA), which does not cover
// Enterprise Frontier Safeguards, so the request changed nothing. Make the change
// in the Claude Console and confirm that no protected health information (PHI)
// will be sent to the Workspace.
//
// This is an alias to an internal type.
type BAAConfirmationRequiredErrorDetails = shared.BAAConfirmationRequiredErrorDetails

// The Workspace's storage and its user profile don't match: the Workspace and its
// storage must have the same user profile, or both have none.
//
// This is an alias to an internal type.
type StorageProfileMismatchErrorDetails = shared.StorageProfileMismatchErrorDetails

// An earlier delete of a user profile removed it from the Workspace, and a user
// profile can't be attached to that Workspace again. Create a new Workspace for
// the user profile.
//
// This is an alias to an internal type.
type UserProfileClearedErrorDetails = shared.UserProfileClearedErrorDetails

// Some of the request's changes may have been saved and others not. Send the same
// request again to finish it; changes already saved aren't repeated.
//
// This is an alias to an internal type.
type ChangeOutcomeUnknownErrorDetails = shared.ChangeOutcomeUnknownErrorDetails

// The Workspace was archived, but External Storage was attached to it during the
// archive and is still attached. To detach it, archive the Workspace again as a
// caller with the `data-controls:external-storage:attach` permission.
//
// This is an alias to an internal type.
type StorageAttachedDuringArchiveErrorDetails = shared.StorageAttachedDuringArchiveErrorDetails

// The workspace has reached the member limit that Anthropic set for it.
//
// This is an alias to an internal type.
type WorkspaceMemberLimitExceededErrorDetails = shared.WorkspaceMemberLimitExceededErrorDetails

// The Compliance API can't be disabled because the organization has a feature that
// requires it. The error message says which feature. For help, contact Anthropic
// support.
//
// This is an alias to an internal type.
type ComplianceAPIInUseErrorDetails = shared.ComplianceAPIInUseErrorDetails

// No RBAC Role with this ID was found.
//
// This is an alias to an internal type.
type RBACRoleNotFoundErrorDetails = shared.RBACRoleNotFoundErrorDetails

// The marketplace already holds this name. `plugin_id` is the Plugin that holds
// it, and can be absent.
//
// This is an alias to an internal type.
type PluginNameTakenErrorDetails = shared.PluginNameTakenErrorDetails

// The Plugin version was stored but is not yet usable in claude.ai. `plugin_id`
// and `plugin_version_id` identify what was stored.
//
// This is an alias to an internal type.
type RegistrationPendingErrorDetails = shared.RegistrationPendingErrorDetails

// The version in `plugin_version_id` did not pass its content scan, so it cannot
// be served.
//
// This is an alias to an internal type.
type ScanFailedErrorDetails = shared.ScanFailedErrorDetails

// The content scan of the version in `plugin_version_id` is still running. Retry
// once the scan finishes.
//
// This is an alias to an internal type.
type ScanPendingErrorDetails = shared.ScanPendingErrorDetails

// The model does not accept the name of an MCP server that the request names, in
// `mcp_servers` or in an `mcp_tool_use` block. Rename the server everywhere the
// request names it, then retry.
//
// This is an alias to an internal type.
type BetaMCPServerNameInvalidErrorDetails = shared.BetaMCPServerNameInvalidErrorDetails

// The request differs from the paused request in a field that it must keep, or the
// blocks you appended are not the complete blocks returned before the pause. The
// message names the first field that differs. Send the same value, or the complete
// blocks.
//
// This is an alias to an internal type.
type BetaResumptionRequestChangedErrorDetails = shared.BetaResumptionRequestChangedErrorDetails

// `resumption.token` is malformed or was not issued by Anthropic. Send the token
// from the paused response, unchanged.
//
// This is an alias to an internal type.
type BetaResumptionTokenInvalidErrorDetails = shared.BetaResumptionTokenInvalidErrorDetails

// With `resumption` enabled, only a token can continue this response. Send the
// token from the paused response. If it has no token, start a new turn or disable
// `resumption`.
//
// This is an alias to an internal type.
type BetaResumptionTokenRequiredErrorDetails = shared.BetaResumptionTokenRequiredErrorDetails

// The request could not continue from `resumption.token`. To start a new turn,
// remove the token and the blocks you appended, or on a Thread, create a new
// Thread.
//
// This is an alias to an internal type.
type BetaResumptionTokenUnusableErrorDetails = shared.BetaResumptionTokenUnusableErrorDetails

// An admin of the organization has turned off MCP servers in the Console, so the
// request cannot use `mcp_servers`.
//
// This is an alias to an internal type.
type BetaOrganizationMCPServersDisabledErrorDetails = shared.BetaOrganizationMCPServersDisabledErrorDetails

// The server cannot check `resumption.token`, for a temporary reason. The token
// stays usable. Send the same request again.
//
// This is an alias to an internal type.
type BetaResumptionTokenCheckUnavailableErrorDetails = shared.BetaResumptionTokenCheckUnavailableErrorDetails

// Anthropic has turned off creating environments for this organization. Existing
// environments still work.
//
// This is an alias to an internal type.
type BetaEnvironmentCreateDisabledErrorDetails = shared.BetaEnvironmentCreateDisabledErrorDetails

// The environment is archived, so it cannot be updated.
//
// This is an alias to an internal type.
type BetaEnvironmentArchivedErrorDetails = shared.BetaEnvironmentArchivedErrorDetails

// `config.type` differs from the environment's stored type, which cannot change
// after creation.
//
// This is an alias to an internal type.
type BetaInvalidConfigTypeChangeErrorDetails = shared.BetaInvalidConfigTypeChangeErrorDetails

// Anthropic has turned off updating environments for this organization. Existing
// environments still work as they are.
//
// This is an alias to an internal type.
type BetaEnvironmentUpdateDisabledErrorDetails = shared.BetaEnvironmentUpdateDisabledErrorDetails

// `expected_last_heartbeat` does not match the stored heartbeat, so another worker
// may hold the lease.
//
// This is an alias to an internal type.
type BetaHeartbeatPreconditionFailedErrorDetails = shared.BetaHeartbeatPreconditionFailedErrorDetails

// A work item's lease as the server holds it.
//
// This is an alias to an internal type.
type BetaWorkLeaseState = shared.BetaWorkLeaseState

// Current state of the work item
//
// This is an alias to an internal type.
type BetaWorkLeaseStateState = shared.BetaWorkLeaseStateState

// Equals "queued"
const BetaWorkLeaseStateStateQueued = shared.BetaWorkLeaseStateStateQueued

// Equals "starting"
const BetaWorkLeaseStateStateStarting = shared.BetaWorkLeaseStateStateStarting

// Equals "active"
const BetaWorkLeaseStateStateActive = shared.BetaWorkLeaseStateStateActive

// Equals "stopping"
const BetaWorkLeaseStateStateStopping = shared.BetaWorkLeaseStateStateStopping

// Equals "stopped"
const BetaWorkLeaseStateStateStopped = shared.BetaWorkLeaseStateStateStopped

// `metadata` has too many keys, a key or value that is too long, or a reserved
// key. The message names each problem.
//
// This is an alias to an internal type.
type BetaInvalidMetadataErrorDetails = shared.BetaInvalidMetadataErrorDetails

// One of the organization's approvals from Anthropic could not be read right now,
// so nothing was done. Retry, after the `Retry-After` delay if the response gives
// one.
//
// This is an alias to an internal type.
type BetaAuthorizationCheckUnavailableErrorDetails = shared.BetaAuthorizationCheckUnavailableErrorDetails

// No version of an eligibility list that the organization can read has this ID.
//
// This is an alias to an internal type.
type BetaEligibilityListNotFoundErrorDetails = shared.BetaEligibilityListNotFoundErrorDetails

// The version's file has been retired. List the versions again and download the
// newest.
//
// This is an alias to an internal type.
type BetaEligibilityListFileRetiredErrorDetails = shared.BetaEligibilityListFileRetiredErrorDetails

// Anthropic has not approved External Storage for the organization, for the
// Workspace or, for storage bound to a user profile, for that user profile.
// Contact your Anthropic account team.
//
// This is an alias to an internal type.
type BetaGrantRequiredErrorDetails = shared.BetaGrantRequiredErrorDetails

// The feature isn't offered to this organization. The error's `message` names the
// kind of organization or, when it names none, says to contact your Anthropic
// account team.
//
// This is an alias to an internal type.
type BetaOrganizationNotEligibleErrorDetails = shared.BetaOrganizationNotEligibleErrorDetails

// The request can't use External Storage on this cloud provider. The error's
// message says why.
//
// This is an alias to an internal type.
type BetaProviderNotAllowedErrorDetails = shared.BetaProviderNotAllowedErrorDetails

// `provider_config.region` is not a region where External Storage is available.
//
// This is an alias to an internal type.
type BetaUnsupportedRegionErrorDetails = shared.BetaUnsupportedRegionErrorDetails

// The organization already has External Storage for this bucket that it has not
// deleted. List the organization's External Storage to find it.
//
// This is an alias to an internal type.
type BetaStorageAlreadyRegisteredErrorDetails = shared.BetaStorageAlreadyRegisteredErrorDetails

// On Claude Platform on AWS, the External Storage ID in the request is neither a
// bucket ARN nor an `estrg_` ID, or is the `estrg_` ID of AWS storage. Name AWS
// storage by its bucket ARN, `arn:<partition>:s3:::<bucket_name>`, which responses
// return as its `id`.
//
// This is an alias to an internal type.
type BetaInvalidStorageARNErrorDetails = shared.BetaInvalidStorageARNErrorDetails

// The External Storage is `active` or `draining`, so this delete didn't erase it.
// The message says what to do next. On `draining` storage this delete may have
// started a removal that can't be undone: get the storage and read
// `status.removal_started`.
//
// This is an alias to an internal type.
type BetaExternalStorageInUseErrorDetails = shared.BetaExternalStorageInUseErrorDetails

// The External Storage can't be deleted while an Enterprise Frontier Safeguards
// workspace policy lists it as allowed storage.
//
// This is an alias to an internal type.
type BetaExternalStorageInWorkspacePolicyErrorDetails = shared.BetaExternalStorageInWorkspacePolicyErrorDetails

// The External Storage failed verification, so the request changed nothing.
// `failed_checks` lists what to fix.
//
// This is an alias to an internal type.
type BetaStorageVerificationFailedErrorDetails = shared.BetaStorageVerificationFailedErrorDetails

// One check that an External Storage's verification failed.
//
// This is an alias to an internal type.
type BetaExternalStorageFailedCheck = shared.BetaExternalStorageFailedCheck

// Name of the check that failed, such as `versioning`, for code to branch on. New
// names may be added; `other` is a check this API does not name. The value is a
// name with no data of its own.
//
// This is an alias to an internal type.
type BetaExternalStorageFailedCheckCheck = shared.BetaExternalStorageFailedCheckCheck

// Equals "already_registered"
const BetaExternalStorageFailedCheckCheckAlreadyRegistered = shared.BetaExternalStorageFailedCheckCheckAlreadyRegistered

// Equals "assume_role"
const BetaExternalStorageFailedCheckCheckAssumeRole = shared.BetaExternalStorageFailedCheckCheckAssumeRole

// Equals "bucket_empty"
const BetaExternalStorageFailedCheckCheckBucketEmpty = shared.BetaExternalStorageFailedCheckCheckBucketEmpty

// Equals "bucket_not_confirmed"
const BetaExternalStorageFailedCheckCheckBucketNotConfirmed = shared.BetaExternalStorageFailedCheckCheckBucketNotConfirmed

// Equals "bucket_policy"
const BetaExternalStorageFailedCheckCheckBucketPolicy = shared.BetaExternalStorageFailedCheckCheckBucketPolicy

// Equals "bucket_settings"
const BetaExternalStorageFailedCheckCheckBucketSettings = shared.BetaExternalStorageFailedCheckCheckBucketSettings

// Equals "default_encryption"
const BetaExternalStorageFailedCheckCheckDefaultEncryption = shared.BetaExternalStorageFailedCheckCheckDefaultEncryption

// Equals "deletion_policy"
const BetaExternalStorageFailedCheckCheckDeletionPolicy = shared.BetaExternalStorageFailedCheckCheckDeletionPolicy

// Equals "encryption"
const BetaExternalStorageFailedCheckCheckEncryption = shared.BetaExternalStorageFailedCheckCheckEncryption

// Equals "grant_mismatch"
const BetaExternalStorageFailedCheckCheckGrantMismatch = shared.BetaExternalStorageFailedCheckCheckGrantMismatch

// Equals "key_usable"
const BetaExternalStorageFailedCheckCheckKeyUsable = shared.BetaExternalStorageFailedCheckCheckKeyUsable

// Equals "kms_key_refused"
const BetaExternalStorageFailedCheckCheckKMSKeyRefused = shared.BetaExternalStorageFailedCheckCheckKMSKeyRefused

// Equals "lifecycle_no_archive"
const BetaExternalStorageFailedCheckCheckLifecycleNoArchive = shared.BetaExternalStorageFailedCheckCheckLifecycleNoArchive

// Equals "lifecycle_rules"
const BetaExternalStorageFailedCheckCheckLifecycleRules = shared.BetaExternalStorageFailedCheckCheckLifecycleRules

// Equals "lifecycle_template"
const BetaExternalStorageFailedCheckCheckLifecycleTemplate = shared.BetaExternalStorageFailedCheckCheckLifecycleTemplate

// Equals "location_mismatch"
const BetaExternalStorageFailedCheckCheckLocationMismatch = shared.BetaExternalStorageFailedCheckCheckLocationMismatch

// Equals "object_lock"
const BetaExternalStorageFailedCheckCheckObjectLock = shared.BetaExternalStorageFailedCheckCheckObjectLock

// Equals "other"
const BetaExternalStorageFailedCheckCheckOther = shared.BetaExternalStorageFailedCheckCheckOther

// Equals "ownership_enforced"
const BetaExternalStorageFailedCheckCheckOwnershipEnforced = shared.BetaExternalStorageFailedCheckCheckOwnershipEnforced

// Equals "probe_failed"
const BetaExternalStorageFailedCheckCheckProbeFailed = shared.BetaExternalStorageFailedCheckCheckProbeFailed

// Equals "probe_object"
const BetaExternalStorageFailedCheckCheckProbeObject = shared.BetaExternalStorageFailedCheckCheckProbeObject

// Equals "probe_storage_class"
const BetaExternalStorageFailedCheckCheckProbeStorageClass = shared.BetaExternalStorageFailedCheckCheckProbeStorageClass

// Equals "public_access_block"
const BetaExternalStorageFailedCheckCheckPublicAccessBlock = shared.BetaExternalStorageFailedCheckCheckPublicAccessBlock

// Equals "region"
const BetaExternalStorageFailedCheckCheckRegion = shared.BetaExternalStorageFailedCheckCheckRegion

// Equals "replication"
const BetaExternalStorageFailedCheckCheckReplication = shared.BetaExternalStorageFailedCheckCheckReplication

// Equals "request_metrics"
const BetaExternalStorageFailedCheckCheckRequestMetrics = shared.BetaExternalStorageFailedCheckCheckRequestMetrics

// Equals "request_payment"
const BetaExternalStorageFailedCheckCheckRequestPayment = shared.BetaExternalStorageFailedCheckCheckRequestPayment

// Equals "transcripts_support"
const BetaExternalStorageFailedCheckCheckTranscriptsSupport = shared.BetaExternalStorageFailedCheckCheckTranscriptsSupport

// Equals "trust_ingest_role"
const BetaExternalStorageFailedCheckCheckTrustIngestRole = shared.BetaExternalStorageFailedCheckCheckTrustIngestRole

// Equals "trust_maintenance_role"
const BetaExternalStorageFailedCheckCheckTrustMaintenanceRole = shared.BetaExternalStorageFailedCheckCheckTrustMaintenanceRole

// Equals "trust_media_erasure_role"
const BetaExternalStorageFailedCheckCheckTrustMediaErasureRole = shared.BetaExternalStorageFailedCheckCheckTrustMediaErasureRole

// Equals "trust_read_role"
const BetaExternalStorageFailedCheckCheckTrustReadRole = shared.BetaExternalStorageFailedCheckCheckTrustReadRole

// Equals "trust_transcripts_role"
const BetaExternalStorageFailedCheckCheckTrustTranscriptsRole = shared.BetaExternalStorageFailedCheckCheckTrustTranscriptsRole

// Equals "trust_transcripts_verify_role"
const BetaExternalStorageFailedCheckCheckTrustTranscriptsVerifyRole = shared.BetaExternalStorageFailedCheckCheckTrustTranscriptsVerifyRole

// Equals "trust_verify_role"
const BetaExternalStorageFailedCheckCheckTrustVerifyRole = shared.BetaExternalStorageFailedCheckCheckTrustVerifyRole

// Equals "versioning"
const BetaExternalStorageFailedCheckCheckVersioning = shared.BetaExternalStorageFailedCheckCheckVersioning

// The part of your access grant that the check is about, such as `ingest`: on AWS,
// one of the IAM roles your setup created; on Google Cloud, the grant to one of
// Anthropic's service accounts. `null` when the check is not about one. New names
// may be added. The value is a name with no data of its own.
//
// This is an alias to an internal type.
type BetaExternalStorageFailedCheckRole = shared.BetaExternalStorageFailedCheckRole

// Equals "ingest"
const BetaExternalStorageFailedCheckRoleIngest = shared.BetaExternalStorageFailedCheckRoleIngest

// Equals "maintenance"
const BetaExternalStorageFailedCheckRoleMaintenance = shared.BetaExternalStorageFailedCheckRoleMaintenance

// Equals "media_erasure"
const BetaExternalStorageFailedCheckRoleMediaErasure = shared.BetaExternalStorageFailedCheckRoleMediaErasure

// Equals "read"
const BetaExternalStorageFailedCheckRoleRead = shared.BetaExternalStorageFailedCheckRoleRead

// Equals "transcripts"
const BetaExternalStorageFailedCheckRoleTranscripts = shared.BetaExternalStorageFailedCheckRoleTranscripts

// Equals "transcripts_verify"
const BetaExternalStorageFailedCheckRoleTranscriptsVerify = shared.BetaExternalStorageFailedCheckRoleTranscriptsVerify

// Equals "verify"
const BetaExternalStorageFailedCheckRoleVerify = shared.BetaExternalStorageFailedCheckRoleVerify

// The organization has no active External Key with this ID. The message names the
// field.
//
// This is an alias to an internal type.
type BetaExternalKeyNotFoundErrorDetails = shared.BetaExternalKeyNotFoundErrorDetails

// The External Key is held by a key management service that this endpoint does not
// take. The message names the field and the service it takes.
//
// This is an alias to an internal type.
type BetaExternalKeyProviderMismatchErrorDetails = shared.BetaExternalKeyProviderMismatchErrorDetails

// The organization has not proved that it owns the Google Cloud project that holds
// the key or bucket. The message names the field.
//
// This is an alias to an internal type.
type BetaGCPProjectNotVerifiedErrorDetails = shared.BetaGCPProjectNotVerifiedErrorDetails

// The request names a region code that the control does not take from this
// organization. The message names the field.
//
// This is an alias to an internal type.
type BetaRegionNotSupportedErrorDetails = shared.BetaRegionNotSupportedErrorDetails

// Anthropic has not approved keeping data in a customer-owned storage bucket for
// the organization, project or user profile this request applies to, or has paused
// or withdrawn its approval. If you did not expect this, contact Anthropic.
//
// This is an alias to an internal type.
type BetaStorageNotApprovedErrorDetails = shared.BetaStorageNotApprovedErrorDetails

// Another organization has data controls turned on for this Google Cloud project,
// or turned them off recently. The message says how long to wait.
//
// This is an alias to an internal type.
type BetaGCPProjectControlledByAnotherOrganizationErrorDetails = shared.BetaGCPProjectControlledByAnotherOrganizationErrorDetails

// The bucket is already in use, or was in use recently. Name a different bucket.
//
// This is an alias to an internal type.
type BetaStorageInUseErrorDetails = shared.BetaStorageInUseErrorDetails

// The member is the organization's primary owner, whom no API key or token can
// sign out.
//
// This is an alias to an internal type.
type BetaCannotSignOutPrimaryOwnerErrorDetails = shared.BetaCannotSignOutPrimaryOwnerErrorDetails

// The member is the user the API key or token belongs to.
//
// This is an alias to an internal type.
type BetaCannotSignOutSelfErrorDetails = shared.BetaCannotSignOutSelfErrorDetails

// The beta that the endpoint requires is not enabled for the organization. The
// message names the beta value.
//
// This is an alias to an internal type.
type BetaOrganizationNotEnrolledInBetaErrorDetails = shared.BetaOrganizationNotEnrolledInBetaErrorDetails

// The member has the `managed` role, and this API key or token cannot sign them
// out. The error message says which keys and tokens can.
//
// This is an alias to an internal type.
type BetaCannotSignOutManagedMemberErrorDetails = shared.BetaCannotSignOutManagedMemberErrorDetails

// The member is a membership admin, and the person the API key or token belongs to
// is not allowed to sign out membership admins.
//
// This is an alias to an internal type.
type BetaCannotSignOutMembershipAdminErrorDetails = shared.BetaCannotSignOutMembershipAdminErrorDetails

// The member is an owner or has owner permissions, and this API key or token
// cannot sign them out. In a Claude Enterprise organization, an API key with the
// `write:members` scope can.
//
// This is an alias to an internal type.
type BetaCannotSignOutOwnerErrorDetails = shared.BetaCannotSignOutOwnerErrorDetails

// This OAuth token cannot sign out a membership admin or a member whose roles
// grant owner, user management, or identity and access management.
//
// This is an alias to an internal type.
type BetaCannotSignOutPrivilegedMemberErrorDetails = shared.BetaCannotSignOutPrivilegedMemberErrorDetails

// Turning human review off needs Anthropic's approval for the organization, and
// the organization doesn't have it. Contact Anthropic support to request approval.
//
// This is an alias to an internal type.
type BetaApprovalRequiredErrorDetails = shared.BetaApprovalRequiredErrorDetails

// External Storage isn't available for this Workspace, so only `internal` storage
// is accepted. The error's `message` says why.
//
// This is an alias to an internal type.
type BetaExternalStorageNotAvailableErrorDetails = shared.BetaExternalStorageNotAvailableErrorDetails

// Human review can't be set as requested on this Workspace, so the request changed
// nothing. The error's `message` says what to do instead.
//
// This is an alias to an internal type.
type BetaHumanReviewNotAvailableErrorDetails = shared.BetaHumanReviewNotAvailableErrorDetails

// The request would leave the Workspace with
// `inference_data_privacy.safeguards_storage` set to External Storage and
// `inference_data_privacy.human_review` enabled. Anthropic doesn't offer human
// review of data in a customer's own storage. Set `human_review` to `disabled`, or
// `safeguards_storage` to `internal`.
//
// This is an alias to an internal type.
type BetaHumanReviewOnWithExternalStorageErrorDetails = shared.BetaHumanReviewOnWithExternalStorageErrorDetails

// Anthropic has no room for this External Storage at the moment. Contact your
// Anthropic account team.
//
// This is an alias to an internal type.
type BetaStorageCapacityReachedErrorDetails = shared.BetaStorageCapacityReachedErrorDetails

// This External Storage can't be attached to the setting named in `field`. The
// error's `message` says why.
//
// This is an alias to an internal type.
type BetaStorageNotAttachableErrorDetails = shared.BetaStorageNotAttachableErrorDetails

// The request would leave the Workspace with `inference_data_privacy.human_review`
// disabled and `inference_data_privacy.transcripts_storage` not set to External
// Storage. With human review disabled, the organization reviews its own flagged
// requests, and for this Workspace it can receive them only in that storage.
//
// This is an alias to an internal type.
type BetaTranscriptsStorageRequiredErrorDetails = shared.BetaTranscriptsStorageRequiredErrorDetails

// The Workspace has reached its limit of 100 different External Storage resources
// attached over its lifetime. Detached storage counts toward the limit until it is
// deleted.
//
// This is an alias to an internal type.
type BetaStorageAttachLimitReachedErrorDetails = shared.BetaStorageAttachLimitReachedErrorDetails

// This storage is bound to a different user profile from storage the Workspace has
// attached, or from active or draining storage it once had for safeguards data.
// Detaching storage the Workspace uses only for transcripts clears this. Detaching
// safeguards storage doesn't, so use a new Workspace instead.
//
// This is an alias to an internal type.
type BetaStorageProfileStillRequiredErrorDetails = shared.BetaStorageProfileStillRequiredErrorDetails

// Another request changed this storage setting while this one was running, so this
// request left it as it is. Read the Workspace and send the request again if you
// still want the change.
//
// This is an alias to an internal type.
type BetaStorageChangedConcurrentlyErrorDetails = shared.BetaStorageChangedConcurrentlyErrorDetails

// Another request changed the Workspace, so this request left the setting named in
// `field` as it is. The error's `message` says which of this request's other
// changes are in place. Read the Workspace and send the request again if you still
// want the change.
//
// This is an alias to an internal type.
type BetaWorkspaceChangedConcurrentlyErrorDetails = shared.BetaWorkspaceChangedConcurrentlyErrorDetails

// This is an alias to an internal type.
type BetaWorkspaceChangedConcurrentlyField = shared.BetaWorkspaceChangedConcurrentlyField

// Equals "inference_data_privacy.human_review"
const BetaWorkspaceChangedConcurrentlyFieldInferenceDataPrivacyHumanReview = shared.BetaWorkspaceChangedConcurrentlyFieldInferenceDataPrivacyHumanReview

// The organization's IP allowlist is enforced, and the request came from an
// address outside it or from an unknown address.
//
// This is an alias to an internal type.
type BetaIPNotInAllowedRangeErrorDetails = shared.BetaIPNotInAllowedRangeErrorDetails

// The list cannot be empty while it is enforced. Add a range, or turn enforcement
// off first.
//
// This is an alias to an internal type.
type BetaIPAllowlistCannotRemoveLastRangeErrorDetails = shared.BetaIPAllowlistCannotRemoveLastRangeErrorDetails

// Two elements of `ip_ranges` are the same network.
//
// This is an alias to an internal type.
type BetaIPAllowlistDuplicateRangeErrorDetails = shared.BetaIPAllowlistDuplicateRangeErrorDetails

// A range the request adds is broader than the API accepts.
//
// This is an alias to an internal type.
type BetaIPAllowlistRangeTooBroadErrorDetails = shared.BetaIPAllowlistRangeTooBroadErrorDetails

// The request adds and removes more ranges than one request can. Make the change
// over several requests.
//
// This is an alias to an internal type.
type BetaIPAllowlistTooManyChangesErrorDetails = shared.BetaIPAllowlistTooManyChangesErrorDetails

// The list would grow past the most ranges it can hold.
//
// This is an alias to an internal type.
type BetaIPAllowlistTooManyRangesErrorDetails = shared.BetaIPAllowlistTooManyRangesErrorDetails

// The list is enforced, and the new list leaves out the address the request came
// from.
//
// This is an alias to an internal type.
type BetaIPAllowlistWouldLockOutErrorDetails = shared.BetaIPAllowlistWouldLockOutErrorDetails

// Anthropic sets this organization's IP allowlist, so only Anthropic support can
// change it.
//
// This is an alias to an internal type.
type BetaIPAllowlistChangesDisabledErrorDetails = shared.BetaIPAllowlistChangesDisabledErrorDetails

// Other changes to the organization were in progress, so nothing was saved. Repeat
// the request.
//
// This is an alias to an internal type.
type BetaIPAllowlistBusyErrorDetails = shared.BetaIPAllowlistBusyErrorDetails

// The list has changed since `ip_ranges_version` was read, so nothing was saved.
// Read the list again.
//
// This is an alias to an internal type.
type BetaIPAllowlistVersionMismatchErrorDetails = shared.BetaIPAllowlistVersionMismatchErrorDetails

// The requested page of the report has more usage than one page can hold. Send a
// lower `limit` and page through the rest.
//
// This is an alias to an internal type.
type BetaReportPageTooLargeErrorDetails = shared.BetaReportPageTooLargeErrorDetails

// A day in the report has usage in more groups than the report can return. The
// error message names the endpoint to use instead.
//
// This is an alias to an internal type.
type BetaTooManyReportGroupsErrorDetails = shared.BetaTooManyReportGroupsErrorDetails

// The organization cannot retrieve, set or delete spend limits with an Admin API
// credential.
//
// This is an alias to an internal type.
type BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails = shared.BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails

// The organization has more connectors than this endpoint can list or, with the
// `enabled` filter, more connector tool restrictions than it can filter by, and
// retrying will not help. The message says whether listing without `enabled` will.
//
// This is an alias to an internal type.
type BetaTooManyConnectorsErrorDetails = shared.BetaTooManyConnectorsErrorDetails

// There are more connector requests than this endpoint can read in one call, and
// retrying will not help. The message says which filter, if any, narrows the call.
//
// This is an alias to an internal type.
type BetaTooManyConnectorRequestsErrorDetails = shared.BetaTooManyConnectorRequestsErrorDetails

// The organization enabled this connector earlier and has since removed it, and
// only an owner in claude.ai can enable it again, which approves the Connector
// Request.
//
// This is an alias to an internal type.
type BetaConnectorPreviouslyRemovedErrorDetails = shared.BetaConnectorPreviouslyRemovedErrorDetails

// The Connector Request was denied and no member is waiting on it, so it cannot be
// approved. Enable the connector in claude.ai's settings, or remove any Connector
// Request Block and approve after a member asks again.
//
// This is an alias to an internal type.
type BetaConnectorRequestDeniedErrorDetails = shared.BetaConnectorRequestDeniedErrorDetails

// Enabling the connector needs input that only claude.ai's settings can take, so
// it cannot be enabled through this API. An owner who enables it in claude.ai
// approves the Connector Request.
//
// This is an alias to an internal type.
type BetaConnectorRequiresSetupErrorDetails = shared.BetaConnectorRequiresSetupErrorDetails

// The input the connector needs: `url_choice`, a choice of URL;
// `organization_url`, an organization-specific URL; `oauth_client`, the
// organization's own OAuth client; `install_settings`, a choice of sign-in method
// or other install settings; `publisher_confirmation`, an owner's confirmation of
// its unverified publisher; `owner_account`, a signed-in owner's account. Values
// may be added, and any value means that an owner must enable the connector in
// claude.ai.
//
// This is an alias to an internal type.
type BetaConnectorRequiresSetupErrorDetailsSetup = shared.BetaConnectorRequiresSetupErrorDetailsSetup

// Equals "install_settings"
const BetaConnectorRequiresSetupErrorDetailsSetupInstallSettings = shared.BetaConnectorRequiresSetupErrorDetailsSetupInstallSettings

// Equals "oauth_client"
const BetaConnectorRequiresSetupErrorDetailsSetupOAuthClient = shared.BetaConnectorRequiresSetupErrorDetailsSetupOAuthClient

// Equals "organization_url"
const BetaConnectorRequiresSetupErrorDetailsSetupOrganizationURL = shared.BetaConnectorRequiresSetupErrorDetailsSetupOrganizationURL

// Equals "owner_account"
const BetaConnectorRequiresSetupErrorDetailsSetupOwnerAccount = shared.BetaConnectorRequiresSetupErrorDetailsSetupOwnerAccount

// Equals "publisher_confirmation"
const BetaConnectorRequiresSetupErrorDetailsSetupPublisherConfirmation = shared.BetaConnectorRequiresSetupErrorDetailsSetupPublisherConfirmation

// Equals "url_choice"
const BetaConnectorRequiresSetupErrorDetailsSetupURLChoice = shared.BetaConnectorRequiresSetupErrorDetailsSetupURLChoice

// The connector cannot be enabled for the organization, through this API or in
// claude.ai: for example, the connector directory no longer lists it or does not
// offer it to the organization. Deny the Connector Request so that the members
// waiting on it are answered.
//
// This is an alias to an internal type.
type BetaConnectorUnavailableErrorDetails = shared.BetaConnectorUnavailableErrorDetails

// The organization must accept legal terms each time it enables a connector, which
// only a signed-in owner can do, so the connector cannot be enabled through this
// API. An owner who enables it in claude.ai approves the Connector Request.
//
// This is an alias to an internal type.
type BetaLegalAttestationRequiredErrorDetails = shared.BetaLegalAttestationRequiredErrorDetails

// The connector was enabled and the Connector Request approved, but its Connector
// Request Block could not be removed. Repeat the request, or delete the block, to
// finish.
//
// This is an alias to an internal type.
type BetaBlockNotRemovedErrorDetails = shared.BetaBlockNotRemovedErrorDetails

// The Connector Request is already approved and no member is waiting on it, so it
// cannot be denied. Set a Connector Request Block if members should not be able to
// ask for the connector again.
//
// This is an alias to an internal type.
type BetaConnectorRequestApprovedErrorDetails = shared.BetaConnectorRequestApprovedErrorDetails

// The members waiting on the connector were denied, but the Connector Request
// Block could not be recorded. Repeat the request to finish.
//
// This is an alias to an internal type.
type BetaBlockNotRecordedErrorDetails = shared.BetaBlockNotRecordedErrorDetails

// The tag key accepts any value, so this API does not list its values or add
// values to it. An owner can switch it to a list in claude.ai's settings.
//
// This is an alias to an internal type.
type BetaTagKeyNotListErrorDetails = shared.BetaTagKeyNotListErrorDetails

// A tag value is not a string of 1 to 256 characters with no leading or trailing
// whitespace, no `anthropic:` prefix in any letter case, and no control,
// line-break, invisible or blank-looking characters. A project's tags also take
// `null`, which removes a key's value.
//
// This is an alias to an internal type.
type BetaInvalidTagValueErrorDetails = shared.BetaInvalidTagValueErrorDetails

// The tag key is archived. Values cannot be added to it, and a project's value for
// it can only be removed or sent back unchanged.
//
// This is an alias to an internal type.
type BetaTagKeyArchivedErrorDetails = shared.BetaTagKeyArchivedErrorDetails

// The tag key already has the maximum number of active values on its list. Archive
// values in claude.ai's settings first.
//
// This is an alias to an internal type.
type BetaTooManyListedTagValuesErrorDetails = shared.BetaTooManyListedTagValuesErrorDetails

// The tag key accepts any value except the archived values on its list, and this
// is one of them, so only a project that already has it can keep it. Use another
// value.
//
// This is an alias to an internal type.
type BetaTagValueArchivedErrorDetails = shared.BetaTagValueArchivedErrorDetails

// The tag key accepts only its active listed values, or the value the project
// already has. Add the value to the list first; an archived value must be made
// active again in claude.ai's settings.
//
// This is an alias to an internal type.
type BetaTagValueNotOnListErrorDetails = shared.BetaTagValueNotOnListErrorDetails

// The tag key accepts any value and has reached its limit of different values that
// are not on its list. Use a value it has had before, use another tag key, or have
// an owner switch it to a list in claude.ai's settings and add the value to the
// list.
//
// This is an alias to an internal type.
type BetaTooManyUnlistedTagValuesErrorDetails = shared.BetaTooManyUnlistedTagValuesErrorDetails

// A key in `tags` does not exactly match the name of one of the organization's tag
// keys (case-sensitive).
//
// This is an alias to an internal type.
type BetaUnknownTagKeyErrorDetails = shared.BetaUnknownTagKeyErrorDetails

// The request body did not finish arriving in time, so nothing was done. Send a
// smaller body, or send it over a faster connection.
//
// This is an alias to an internal type.
type BetaRequestBodyTimeoutErrorDetails = shared.BetaRequestBodyTimeoutErrorDetails

// The organization has reached its limit of settings documents, counting unused
// ones. An owner can remove unused documents in claude.ai. Deleting a group's
// settings or clearing the default settings also frees a document, if nothing else
// uses it. None of these works once the organization has also reached its settings
// history limit.
//
// This is an alias to an internal type.
type BetaSettingsDocumentLimitExceededErrorDetails = shared.BetaSettingsDocumentLimitExceededErrorDetails

// The organization has reached its settings history limit, a cap on stored
// versions of its settings documents. Nothing in the API or claude.ai lowers the
// count, so contact support. Creating or deleting group settings, creating or
// clearing the default settings, and reordering are refused. Changing the mode
// still works, unless it would copy the organization settings into a new default.
//
// This is an alias to an internal type.
type BetaSettingsHistoryLimitExceededErrorDetails = shared.BetaSettingsHistoryLimitExceededErrorDetails

// This stored settings document currently cannot be read or replaced. Contact
// support, or, if you no longer need these settings, delete the group's settings
// or clear the default.
//
// This is an alias to an internal type.
type BetaCMEKFeatureUnsupportedErrorDetails = shared.BetaCMEKFeatureUnsupportedErrorDetails

// This RBAC Group has no Claude Code managed settings.
//
// This is an alias to an internal type.
type BetaRBACGroupManagedSettingsNotFoundErrorDetails = shared.BetaRBACGroupManagedSettingsNotFoundErrorDetails

// The RBAC Group order already has the most groups allowed. Delete another group's
// settings first.
//
// This is an alias to an internal type.
type BetaRBACGroupOrderLimitExceededErrorDetails = shared.BetaRBACGroupOrderLimitExceededErrorDetails

// The RBAC Group is not one of the organization's groups.
//
// This is an alias to an internal type.
type BetaRBACGroupNotFoundErrorDetails = shared.BetaRBACGroupNotFoundErrorDetails

// The request set the channel up, and `settings` was then refused. The channel
// stays set up with every setting unset.
//
// This is an alias to an internal type.
type BetaSlackChannelSetUpSettingsRefusedErrorDetails = shared.BetaSlackChannelSetUpSettingsRefusedErrorDetails

// The API key lacks the scope the request needs: `read:claude_tag` for a read,
// `write:claude_tag` for a change.
//
// This is an alias to an internal type.
type BetaAPIKeyScopeMissingErrorDetails = shared.BetaAPIKeyScopeMissingErrorDetails

// Changes through the Claude Tag API are not enabled for the organization.
//
// This is an alias to an internal type.
type BetaClaudeTagWritesNotEnabledErrorDetails = shared.BetaClaudeTagWritesNotEnabledErrorDetails

// The organization's compliance configuration does not let Claude Tag store
// anything new.
//
// This is an alias to an internal type.
type BetaComplianceConfigurationRestrictedErrorDetails = shared.BetaComplianceConfigurationRestrictedErrorDetails

// The credential is not a scoped API key that is bound at the organization level.
//
// This is an alias to an internal type.
type BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails = shared.BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails

// `settings.environment_id` names no Environment within the organization's reach.
//
// This is an alias to an internal type.
type BetaEnvironmentNotFoundErrorDetails = shared.BetaEnvironmentNotFoundErrorDetails

// `settings.environment_id` names no Environment within the organization's reach,
// and the request had set the channel up by then. The channel stays set up with
// every setting unset.
//
// This is an alias to an internal type.
type BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails = shared.BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails

// The request set the channel up, and something else then changed the channel or
// removed it. Nothing of `settings` was stored.
//
// This is an alias to an internal type.
type BetaSlackChannelSetUpSettingsConflictErrorDetails = shared.BetaSlackChannelSetUpSettingsConflictErrorDetails

// The organization has reached the limit on Bundles.
//
// This is an alias to an internal type.
type BetaBundleLimitExceededErrorDetails = shared.BetaBundleLimitExceededErrorDetails

// The request is not supported for an organization that may use customer-managed
// encryption keys.
//
// This is an alias to an internal type.
type BetaCMEKNotRuledOutErrorDetails = shared.BetaCMEKNotRuledOutErrorDetails

// The request is not supported for an organization that uses customer-managed
// encryption keys.
//
// This is an alias to an internal type.
type BetaCMEKOperationUnsupportedErrorDetails = shared.BetaCMEKOperationUnsupportedErrorDetails

// Remote sessions are not enabled for the organization.
//
// This is an alias to an internal type.
type BetaRemoteSessionsNotEnabledErrorDetails = shared.BetaRemoteSessionsNotEnabledErrorDetails

// The Bundle has an attachment this API does not support editing, so the Bundle
// can be changed only in claude.ai.
//
// This is an alias to an internal type.
type BetaBundleAttachmentNotSupportedErrorDetails = shared.BetaBundleAttachmentNotSupportedErrorDetails

// This Bundle is managed in claude.ai and can't be changed through the API.
//
// This is an alias to an internal type.
type BetaBundleOnCallErrorDetails = shared.BetaBundleOnCallErrorDetails

// The update adds an entry, and the list would hold more distinct entries than the
// limit.
//
// This is an alias to an internal type.
type BetaPluginLimitExceededErrorDetails = shared.BetaPluginLimitExceededErrorDetails

// The update adds a Plugin that is not available to the organization.
//
// This is an alias to an internal type.
type BetaPluginNotAvailableErrorDetails = shared.BetaPluginNotAvailableErrorDetails

// The update adds an entry, and the request or the Bundle would hold more than the
// limit.
//
// This is an alias to an internal type.
type BetaRepositoryLimitExceededErrorDetails = shared.BetaRepositoryLimitExceededErrorDetails

// An added entry names nothing available to the organization.
//
// This is an alias to an internal type.
type BetaRepositoryNotAvailableErrorDetails = shared.BetaRepositoryNotAvailableErrorDetails

// An added entry of `repositories` would raise read-only access that the Bundle
// grants, and the request leaves `read_only_repositories` out.
//
// This is an alias to an internal type.
type BetaRepositoryReadOnlyErrorDetails = shared.BetaRepositoryReadOnlyErrorDetails

// An added entry is a former name of a repository that is available to the
// organization.
//
// This is an alias to an internal type.
type BetaRepositoryRenamedErrorDetails = shared.BetaRepositoryRenamedErrorDetails

// An added entry of `read_only_repositories` names a repository that the Bundle
// grants write access to, and the request leaves `repositories` out.
//
// This is an alias to an internal type.
type BetaRepositoryWritableErrorDetails = shared.BetaRepositoryWritableErrorDetails

// The update lets the credential match a request that it did not match before, or
// changes a setting in `auth`, and leaves the secret out.
//
// This is an alias to an internal type.
type BetaCredentialAuthRequiredErrorDetails = shared.BetaCredentialAuthRequiredErrorDetails

// The request includes a host that no credential may reach.
//
// This is an alias to an internal type.
type BetaCredentialHostNotAllowedErrorDetails = shared.BetaCredentialHostNotAllowedErrorDetails

// The organization has a network rule that blocks requests to a host in the
// request or requires approval for them.
//
// This is an alias to an internal type.
type BetaCredentialHostRestrictedErrorDetails = shared.BetaCredentialHostRestrictedErrorDetails

// The Bundle holds as many credentials as it can. Only a create returns this.
//
// This is an alias to an internal type.
type BetaCredentialLimitExceededErrorDetails = shared.BetaCredentialLimitExceededErrorDetails

// Another credential of the Bundle has the same `allowed_hosts` and
// `path_prefixes`.
//
// This is an alias to an internal type.
type BetaCredentialAlreadyExistsErrorDetails = shared.BetaCredentialAlreadyExistsErrorDetails

// `allowed_hosts` covers a host that a read-only credential of the Bundle also
// covers.
//
// This is an alias to an internal type.
type BetaCredentialHostInUseErrorDetails = shared.BetaCredentialHostInUseErrorDetails

// The credential is read-only: it is changed in claude.ai.
//
// This is an alias to an internal type.
type BetaCredentialReadOnlyErrorDetails = shared.BetaCredentialReadOnlyErrorDetails

// Bundle Credentials are not enabled for the organization. An organization owner
// can delete the credential in claude.ai.
//
// This is an alias to an internal type.
type BetaClaudeTagCredentialsNotEnabledErrorDetails = shared.BetaClaudeTagCredentialsNotEnabledErrorDetails

// The Bundle holds as many Bundle Domains as it can. Only a create returns this.
//
// This is an alias to an internal type.
type BetaDomainLimitExceededErrorDetails = shared.BetaDomainLimitExceededErrorDetails

// Another Bundle Domain of the Bundle has the same `match` and `action`.
//
// This is an alias to an internal type.
type BetaDomainAlreadyExistsErrorDetails = shared.BetaDomainAlreadyExistsErrorDetails

// The Bundle Domain is read-only.
//
// This is an alias to an internal type.
type BetaDomainReadOnlyErrorDetails = shared.BetaDomainReadOnlyErrorDetails

// Deprecated: AuthenticationError has been renamed to AuthenticationErrorObject
//
// This is an alias to an internal type.
type AuthenticationError = shared.AuthenticationError

// Deprecated: InvalidRequestError has been renamed to InvalidRequestErrorObject
//
// This is an alias to an internal type.
type InvalidRequestError = shared.InvalidRequestError

// Deprecated: BillingError has been renamed to BillingErrorObject
//
// This is an alias to an internal type.
type BillingError = shared.BillingError

// Deprecated: GatewayTimeoutError has been renamed to GatewayTimeoutErrorObject
//
// This is an alias to an internal type.
type GatewayTimeoutError = shared.GatewayTimeoutError

// Deprecated: NotFoundError has been renamed to NotFoundErrorObject
//
// This is an alias to an internal type.
type NotFoundError = shared.NotFoundError

// Deprecated: OverloadedError has been renamed to OverloadedErrorObject
//
// This is an alias to an internal type.
type OverloadedError = shared.OverloadedError

// Deprecated: PermissionError has been renamed to PermissionErrorObject
//
// This is an alias to an internal type.
type PermissionError = shared.PermissionError

// Deprecated: RateLimitError has been renamed to RateLimitErrorObject
//
// This is an alias to an internal type.
type RateLimitError = shared.RateLimitError

// Backward-compatible type aliases for renamed types.
// These ensure existing code continues to compile after
// UserLocation and ErrorCode types were consolidated.

type WebSearchToolRequestErrorErrorCode = WebSearchToolResultErrorCode
type WebSearchToolResultErrorErrorCode = WebSearchToolResultErrorCode
type WebSearchTool20250305UserLocationParam = UserLocationParam
type WebSearchTool20260209UserLocationParam = UserLocationParam

const WebSearchToolRequestErrorErrorCodeInvalidToolInput = WebSearchToolResultErrorCodeInvalidToolInput
const WebSearchToolRequestErrorErrorCodeUnavailable = WebSearchToolResultErrorCodeUnavailable
const WebSearchToolRequestErrorErrorCodeMaxUsesExceeded = WebSearchToolResultErrorCodeMaxUsesExceeded
const WebSearchToolRequestErrorErrorCodeTooManyRequests = WebSearchToolResultErrorCodeTooManyRequests
const WebSearchToolRequestErrorErrorCodeQueryTooLong = WebSearchToolResultErrorCodeQueryTooLong
const WebSearchToolRequestErrorErrorCodeRequestTooLarge = WebSearchToolResultErrorCodeRequestTooLarge
const WebSearchToolResultErrorErrorCodeInvalidToolInput = WebSearchToolResultErrorCodeInvalidToolInput
const WebSearchToolResultErrorErrorCodeUnavailable = WebSearchToolResultErrorCodeUnavailable
const WebSearchToolResultErrorErrorCodeMaxUsesExceeded = WebSearchToolResultErrorCodeMaxUsesExceeded
const WebSearchToolResultErrorErrorCodeTooManyRequests = WebSearchToolResultErrorCodeTooManyRequests
const WebSearchToolResultErrorErrorCodeQueryTooLong = WebSearchToolResultErrorCodeQueryTooLong
const WebSearchToolResultErrorErrorCodeRequestTooLarge = WebSearchToolResultErrorCodeRequestTooLarge

// Deprecated: use [BetaCurrencyUSD]. Kept so code written before the USD
// initialism casing continues to compile.
const BetaCurrencyUsd = BetaCurrencyUSD
