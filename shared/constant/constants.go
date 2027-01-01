package constant

import (
	shimjson "github.com/anthropics/anthropic-sdk-go/v2/internal/encoding/json"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/paramutil"
)

// ModelNonStreamingTokens defines the maximum tokens for models that should limit
// non-streaming requests.
var ModelNonStreamingTokens = map[string]int{
	"claude-opus-4-20250514":                  8192,
	"claude-4-opus-20250514":                  8192,
	"claude-opus-4-0":                         8192,
	"anthropic.claude-opus-4-20250514-v1:0":   8192,
	"claude-opus-4@20250514":                  8192,
	"anthropic.claude-opus-4-1-20250805-v1:0": 8192,
	"claude-opus-4-1@20250805":                8192,
}

type Constant[T any] interface {
	Default() T
}

// ValueOf gives the default value of a constant from its type. It's helpful when
// constructing constants as variants in a one-of. Note that empty structs are
// marshalled by default. Usage: constant.ValueOf[constant.Foo]()
func ValueOf[T Constant[T]]() T {
	var t T
	return t.Default()
}

type AcademyEnrollment string                                      // Always "academy_enrollment"
type Accept string                                                 // Always "accept"
type Active string                                                 // Always "active"
type Adaptive string                                               // Always "adaptive"
type Advisor string                                                // Always "advisor"
type Advisor20260301 string                                        // Always "advisor_20260301"
type AdvisorMessage string                                         // Always "advisor_message"
type AdvisorRedactedResult string                                  // Always "advisor_redacted_result"
type AdvisorResult string                                          // Always "advisor_result"
type AdvisorToolResult string                                      // Always "advisor_tool_result"
type AdvisorToolResultError string                                 // Always "advisor_tool_result_error"
type Agent string                                                  // Always "agent"
type AgentArchivedError string                                     // Always "agent_archived_error"
type AgentToolset20260401 string                                   // Always "agent_toolset_20260401"
type AgentWithOverrides string                                     // Always "agent_with_overrides"
type AgentArchived string                                          // Always "agent.archived"
type AgentCreated string                                           // Always "agent.created"
type AgentCustomToolUse string                                     // Always "agent.custom_tool_use"
type AgentDeleted string                                           // Always "agent.deleted"
type AgentMCPElicitation string                                    // Always "agent.mcp_elicitation"
type AgentMCPToolResult string                                     // Always "agent.mcp_tool_result"
type AgentMCPToolUse string                                        // Always "agent.mcp_tool_use"
type AgentMessage string                                           // Always "agent.message"
type AgentThinking string                                          // Always "agent.thinking"
type AgentThreadContextCompacted string                            // Always "agent.thread_context_compacted"
type AgentThreadMessageReceived string                             // Always "agent.thread_message_received"
type AgentThreadMessageSent string                                 // Always "agent.thread_message_sent"
type AgentToolResult string                                        // Always "agent.tool_result"
type AgentToolUse string                                           // Always "agent.tool_use"
type AgentUpdated string                                           // Always "agent.updated"
type All string                                                    // Always "all"
type AllConnectors string                                          // Always "all_connectors"
type Allow string                                                  // Always "allow"
type AlreadyMemberErrorCode string                                 // Always "already_member"
type AlwaysAllow string                                            // Always "always_allow"
type AlwaysAsk string                                              // Always "always_ask"
type AlwaysAwake string                                            // Always "always_awake"
type Amount string                                                 // Always "amount"
type Anthropic string                                              // Always "anthropic"
type AnthropicOIDC string                                          // Always "anthropic_oidc"
type Any string                                                    // Always "any"
type AnyAddress string                                             // Always "any_address"
type APIActor string                                               // Always "api_actor"
type APIError string                                               // Always "api_error"
type APIKey string                                                 // Always "api_key"
type APIKeyRequesterUnconfirmedErrorCode string                    // Always "api_key_requester_unconfirmed"
type BetaAPIKeyScopeMissingErrorCode string                        // Always "api_key_scope_missing"
type ApplicationPDF string                                         // Always "application/pdf"
type BetaApprovalRequiredErrorCode string                          // Always "approval_required"
type Approximate string                                            // Always "approximate"
type Ask string                                                    // Always "ask"
type Assistant string                                              // Always "assistant"
type Attached string                                               // Always "attached"
type AuthenticationError string                                    // Always "authentication_error"
type BetaAuthorizationCheckUnavailableErrorCode string             // Always "authorization_check_unavailable"
type Auto string                                                   // Always "auto"
type AutoApproval string                                           // Always "auto_approval"
type Automatic string                                              // Always "automatic"
type Available string                                              // Always "available"
type AvailableOnOtherModel string                                  // Always "available_on_other_model"
type AvailableToolsLimitExceededErrorCode string                   // Always "available_tools_limit_exceeded"
type AWS string                                                    // Always "aws"
type AWSAgentcoreGateway string                                    // Always "aws_agentcore_gateway"
type AWSRole string                                                // Always "aws_role"
type AWSSigV4 string                                               // Always "aws_sigv4"
type Azure string                                                  // Always "azure"
type BAAConfirmationRequiredErrorCode string                       // Always "baa_confirmation_required"
type Ban string                                                    // Always "ban"
type Base64 string                                                 // Always "base64"
type Bash string                                                   // Always "bash"
type Bash20241022 string                                           // Always "bash_20241022"
type Bash20250124 string                                           // Always "bash_20250124"
type BashCodeExecutionOutput string                                // Always "bash_code_execution_output"
type BashCodeExecutionResult string                                // Always "bash_code_execution_result"
type BashCodeExecutionToolResult string                            // Always "bash_code_execution_tool_result"
type BashCodeExecutionToolResultError string                       // Always "bash_code_execution_tool_result_error"
type Basic string                                                  // Always "basic"
type Batch string                                                  // Always "batch"
type Bearer string                                                 // Always "bearer"
type BetweenTools string                                           // Always "between_tools"
type BillingError string                                           // Always "billing_error"
type BillingPolicy string                                          // Always "billing_policy"
type Block string                                                  // Always "block"
type BetaBlockNotRecordedErrorCode string                          // Always "block_not_recorded"
type BetaBlockNotRemovedErrorCode string                           // Always "block_not_removed"
type BodyParam string                                              // Always "body_param"
type Branch string                                                 // Always "branch"
type Browser string                                                // Always "browser"
type BrowserState string                                           // Always "browser_state"
type BrowserToolset20260801 string                                 // Always "browser_toolset_20260801"
type BudgetReached string                                          // Always "budget_reached"
type BuiltIn string                                                // Always "built_in"
type Bundle string                                                 // Always "bundle"
type BetaBundleAttachmentNotSupportedErrorCode string              // Always "bundle_attachment_not_supported"
type BundleCredential string                                       // Always "bundle_credential"
type BundleCredentialDeleted string                                // Always "bundle_credential_deleted"
type BundleDomain string                                           // Always "bundle_domain"
type BundleDomainDeleted string                                    // Always "bundle_domain_deleted"
type BetaBundleLimitExceededErrorCode string                       // Always "bundle_limit_exceeded"
type BetaBundleOnCallErrorCode string                              // Always "bundle_on_call"
type BundlePlugins string                                          // Always "bundle_plugins"
type BundleRepositories string                                     // Always "bundle_repositories"
type BundleTargetDeleted string                                    // Always "bundle_target_deleted"
type Caller string                                                 // Always "caller"
type Cancel string                                                 // Always "cancel"
type Canceled string                                               // Always "canceled"
type CannotInviteEmailsWithUnverifiedDomainsErrorCode string       // Always "cannot_invite_emails_with_unverified_domains"
type CannotRemoveLastMemberErrorCode string                        // Always "cannot_remove_last_member"
type BetaCannotSignOutManagedMemberErrorCode string                // Always "cannot_sign_out_managed_member"
type BetaCannotSignOutMembershipAdminErrorCode string              // Always "cannot_sign_out_membership_admin"
type BetaCannotSignOutOwnerErrorCode string                        // Always "cannot_sign_out_owner"
type BetaCannotSignOutPrimaryOwnerErrorCode string                 // Always "cannot_sign_out_primary_owner"
type BetaCannotSignOutPrivilegedMemberErrorCode string             // Always "cannot_sign_out_privileged_member"
type BetaCannotSignOutSelfErrorCode string                         // Always "cannot_sign_out_self"
type ChangeOutcomeUnknownErrorCode string                          // Always "change_outcome_unknown"
type ChannelOnly string                                            // Always "channel_only"
type CharLocation string                                           // Always "char_location"
type CitationsDelta string                                         // Always "citations_delta"
type ClaudeCodeKeyCreatorNotMemberErrorCode string                 // Always "claude_code_key_creator_not_member"
type ClaudeCodeManagedSettingsConfiguration string                 // Always "claude_code_managed_settings_configuration"
type ClaudeCodeRBACGroupDefaultManagedSettings string              // Always "claude_code_rbac_group_default_managed_settings"
type ClaudeCodeRBACGroupManagedSettings string                     // Always "claude_code_rbac_group_managed_settings"
type ClaudeCodeRBACGroupManagedSettingsDeleted string              // Always "claude_code_rbac_group_managed_settings_deleted"
type ClaudeCodeRBACGroupManagedSettingsSummary string              // Always "claude_code_rbac_group_managed_settings_summary"
type ClaudeCodeVersionTooOldErrorCode string                       // Always "claude_code_version_too_old"
type BetaClaudeTagCredentialsNotEnabledErrorCode string            // Always "claude_tag_credentials_not_enabled"
type BetaClaudeTagWritesNotEnabledErrorCode string                 // Always "claude_tag_writes_not_enabled"
type ClearThinking20251015 string                                  // Always "clear_thinking_20251015"
type ClearToolUses20250919 string                                  // Always "clear_tool_uses_20250919"
type ClientSecretBasic string                                      // Always "client_secret_basic"
type ClientSecretPost string                                       // Always "client_secret_post"
type CloseTab string                                               // Always "close_tab"
type Closed string                                                 // Always "closed"
type Cloud string                                                  // Always "cloud"
type CMEKContextUnavailableErrorCode string                        // Always "cmek_context_unavailable"
type BetaCMEKFeatureUnsupportedErrorCode string                    // Always "cmek_feature_unsupported"
type CMEKKeyDisabledErrorCode string                               // Always "cmek_key_disabled"
type CMEKKeyNetworkBlockedErrorCode string                         // Always "cmek_key_network_blocked"
type CMEKKeyUnreachableErrorCode string                            // Always "cmek_key_unreachable"
type CMEKNotApprovedErrorCode string                               // Always "cmek_not_approved"
type BetaCMEKNotRuledOutErrorCode string                           // Always "cmek_not_ruled_out"
type BetaCMEKOperationUnsupportedErrorCode string                  // Always "cmek_operation_unsupported"
type CodeExecution string                                          // Always "code_execution"
type CodeExecution20250522 string                                  // Always "code_execution_20250522"
type CodeExecution20250825 string                                  // Always "code_execution_20250825"
type CodeExecution20260120 string                                  // Always "code_execution_20260120"
type CodeExecution20260521 string                                  // Always "code_execution_20260521"
type CodeExecutionOutput string                                    // Always "code_execution_output"
type CodeExecutionResult string                                    // Always "code_execution_result"
type CodeExecutionToolResult string                                // Always "code_execution_tool_result"
type CodeExecutionToolResultError string                           // Always "code_execution_tool_result_error"
type Commit string                                                 // Always "commit"
type Compact20260112 string                                        // Always "compact_20260112"
type Compaction string                                             // Always "compaction"
type CompactionBlockAmbiguousErrorCode string                      // Always "compaction_block_ambiguous"
type CompactionBlockMisplacedErrorCode string                      // Always "compaction_block_misplaced"
type CompactionContentMismatchErrorCode string                     // Always "compaction_content_mismatch"
type CompactionDelta string                                        // Always "compaction_delta"
type CompactionIncompleteTurnErrorCode string                      // Always "compaction_incomplete_turn"
type CompactionLimitReachedError string                            // Always "compaction_limit_reached_error"
type CompactionNothingToSummarizeErrorCode string                  // Always "compaction_nothing_to_summarize"
type CompactionSignatureInvalidErrorCode string                    // Always "compaction_signature_invalid"
type CompactionTooManyToolReferencesErrorCode string               // Always "compaction_too_many_tool_references"
type CompactionToolChangesMismatchErrorCode string                 // Always "compaction_tool_changes_mismatch"
type CompactionUnavailableErrorCode string                         // Always "compaction_unavailable"
type Completed string                                              // Always "completed"
type ComplianceAPIInUseErrorCode string                            // Always "compliance_api_in_use"
type BetaComplianceConfigurationRestrictedErrorCode string         // Always "compliance_configuration_restricted"
type ComplianceReviewCase string                                   // Always "compliance_review_case"
type ComplianceReviewItem string                                   // Always "compliance_review_item"
type ComplianceReviewNotice string                                 // Always "compliance_review_notice"
type ComplianceSettings string                                     // Always "compliance_settings"
type Computer string                                               // Always "computer"
type Computer20241022 string                                       // Always "computer_20241022"
type Computer20250124 string                                       // Always "computer_20250124"
type Computer20251124 string                                       // Always "computer_20251124"
type ComputerToolset20260801 string                                // Always "computer_toolset_20260801"
type ConcurrentMembershipChangeErrorCode string                    // Always "concurrent_membership_change"
type ConflictError string                                          // Always "conflict_error"
type Connector string                                              // Always "connector"
type BetaConnectorPreviouslyRemovedErrorCode string                // Always "connector_previously_removed"
type ConnectorRBACRole string                                      // Always "connector_rbac_role"
type ConnectorRequest string                                       // Always "connector_request"
type BetaConnectorRequestApprovedErrorCode string                  // Always "connector_request_approved"
type ConnectorRequestBlock string                                  // Always "connector_request_block"
type ConnectorRequestBlockDeleted string                           // Always "connector_request_block_deleted"
type BetaConnectorRequestDeniedErrorCode string                    // Always "connector_request_denied"
type ConnectorRequestRequester string                              // Always "connector_request_requester"
type BetaConnectorRequiresSetupErrorCode string                    // Always "connector_requires_setup"
type ConnectorScope string                                         // Always "connector_scope"
type ConnectorTool string                                          // Always "connector_tool"
type BetaConnectorUnavailableErrorCode string                      // Always "connector_unavailable"
type ContainerUpload string                                        // Always "container_upload"
type Content string                                                // Always "content"
type ContentBlockDelta string                                      // Always "content_block_delta"
type ContentBlockLocation string                                   // Always "content_block_location"
type ContentBlockStart string                                      // Always "content_block_start"
type ContentBlockStop string                                       // Always "content_block_stop"
type ContentDelta string                                           // Always "content_delta"
type ContentSha256 string                                          // Always "content_sha256"
type Continue string                                               // Always "continue"
type ContractSpendLimitReachedErrorCode string                     // Always "contract_spend_limit_reached"
type Coordinate string                                             // Always "coordinate"
type Coordinator string                                            // Always "coordinator"
type Create string                                                 // Always "create"
type CreateMessage string                                          // Always "create_message"
type CreateNew string                                              // Always "create_new"
type BetaCredentialAlreadyExistsErrorCode string                   // Always "credential_already_exists"
type BetaCredentialAuthRequiredErrorCode string                    // Always "credential_auth_required"
type BetaCredentialHostInUseErrorCode string                       // Always "credential_host_in_use"
type BetaCredentialHostNotAllowedErrorCode string                  // Always "credential_host_not_allowed"
type BetaCredentialHostRestrictedErrorCode string                  // Always "credential_host_restricted"
type CredentialHostUnreachableError string                         // Always "credential_host_unreachable_error"
type BetaCredentialLimitExceededErrorCode string                   // Always "credential_limit_exceeded"
type BetaCredentialReadOnlyErrorCode string                        // Always "credential_read_only"
type Cron string                                                   // Always "cron"
type CursorPosition string                                         // Always "cursor_position"
type Custom string                                                 // Always "custom"
type Decision string                                               // Always "decision"
type Decline string                                                // Always "decline"
type Default string                                                // Always "default"
type Delete string                                                 // Always "delete"
type Deleted string                                                // Always "deleted"
type Deny string                                                   // Always "deny"
type Deployment string                                             // Always "deployment"
type DeploymentRun string                                          // Always "deployment_run"
type DeploymentRunFailed string                                    // Always "deployment_run.failed"
type DeploymentRunStarted string                                   // Always "deployment_run.started"
type DeploymentRunSucceeded string                                 // Always "deployment_run.succeeded"
type DeploymentArchived string                                     // Always "deployment.archived"
type DeploymentCreated string                                      // Always "deployment.created"
type DeploymentDeleted string                                      // Always "deployment.deleted"
type DeploymentPaused string                                       // Always "deployment.paused"
type DeploymentUnpaused string                                     // Always "deployment.unpaused"
type DeploymentUpdated string                                      // Always "deployment.updated"
type Direct string                                                 // Always "direct"
type DirectoryConnector string                                     // Always "directory_connector"
type Disabled string                                               // Always "disabled"
type Discovery string                                              // Always "discovery"
type Document string                                               // Always "document"
type DocumentTextLimitExceededErrorCode string                     // Always "document_text_limit_exceeded"
type BetaDomainAlreadyExistsErrorCode string                       // Always "domain_already_exists"
type BetaDomainLimitExceededErrorCode string                       // Always "domain_limit_exceeded"
type BetaDomainReadOnlyErrorCode string                            // Always "domain_read_only"
type DoubleClick string                                            // Always "double_click"
type DownloadCompleted string                                      // Always "download_completed"
type DownloadFailed string                                         // Always "download_failed"
type DownloadStarted string                                        // Always "download_started"
type Draining string                                               // Always "draining"
type Dream string                                                  // Always "dream"
type Edit string                                                   // Always "edit"
type EligibilityList string                                        // Always "eligibility_list"
type BetaEligibilityListFileRetiredErrorCode string                // Always "eligibility_list_file_retired"
type BetaEligibilityListNotFoundErrorCode string                   // Always "eligibility_list_not_found"
type EmailDomainNotAllowedErrorCode string                         // Always "email_domain_not_allowed"
type Enabled string                                                // Always "enabled"
type EncryptedCodeExecutionResult string                           // Always "encrypted_code_execution_result"
type EndTurn string                                                // Always "end_turn"
type EnforcedSpendLimitReachedErrorCode string                     // Always "enforced_spend_limit_reached"
type EnrollEndUser string                                          // Always "enroll_end_user"
type Enrolled string                                               // Always "enrolled"
type EnrollmentURL string                                          // Always "enrollment_url"
type Environment string                                            // Always "environment"
type BetaEnvironmentArchivedErrorCode string                       // Always "environment_archived"
type EnvironmentArchivedError string                               // Always "environment_archived_error"
type BetaEnvironmentCreateDisabledErrorCode string                 // Always "environment_create_disabled"
type EnvironmentDeletedResponseType string                         // Always "environment_deleted"
type BetaEnvironmentNotFoundErrorCode string                       // Always "environment_not_found"
type EnvironmentNotFoundError string                               // Always "environment_not_found_error"
type BetaEnvironmentUpdateDisabledErrorCode string                 // Always "environment_update_disabled"
type EnvironmentVariable string                                    // Always "environment_variable"
type EnvironmentArchived string                                    // Always "environment.archived"
type EnvironmentCreated string                                     // Always "environment.created"
type EnvironmentDeleted string                                     // Always "environment.deleted"
type EnvironmentUpdated string                                     // Always "environment.updated"
type Ephemeral string                                              // Always "ephemeral"
type Error string                                                  // Always "error"
type Errored string                                                // Always "errored"
type Event string                                                  // Always "event"
type EventDelta string                                             // Always "event_delta"
type EventStart string                                             // Always "event_start"
type Except string                                                 // Always "except"
type Exclude string                                                // Always "exclude"
type Exhausted string                                              // Always "exhausted"
type Expired string                                                // Always "expired"
type ExplicitURL string                                            // Always "explicit_url"
type External string                                               // Always "external"
type ExternalKey string                                            // Always "external_key"
type ExternalKeyChangedErrorCode string                            // Always "external_key_changed"
type ExternalKeyDeleted string                                     // Always "external_key_deleted"
type ExternalKeyInWorkspacePolicyErrorCode string                  // Always "external_key_in_workspace_policy"
type BetaExternalKeyNotFoundErrorCode string                       // Always "external_key_not_found"
type BetaExternalKeyProviderMismatchErrorCode string               // Always "external_key_provider_mismatch"
type ExternalKeyValidation string                                  // Always "external_key_validation"
type ExternalKeyValidationFailedErrorCode string                   // Always "external_key_validation_failed"
type ExternalKeyValidationTimedOutErrorCode string                 // Always "external_key_validation_timed_out"
type ExternalKeyFailed string                                      // Always "external_key.failed"
type ExternalKeyRecovered string                                   // Always "external_key.recovered"
type ExternalStorage string                                        // Always "external_storage"
type ExternalStorageDeleted string                                 // Always "external_storage_deleted"
type BetaExternalStorageInUseErrorCode string                      // Always "external_storage_in_use"
type BetaExternalStorageInWorkspacePolicyErrorCode string          // Always "external_storage_in_workspace_policy"
type BetaExternalStorageNotAvailableErrorCode string               // Always "external_storage_not_available"
type ExternalStorageFailed string                                  // Always "external_storage.failed"
type ExternalStorageRecovered string                               // Always "external_storage.recovered"
type Failed string                                                 // Always "failed"
type Failure string                                                // Always "failure"
type Fallback string                                               // Always "fallback"
type FallbackMessage string                                        // Always "fallback_message"
type FederatedActor string                                         // Always "federated_actor"
type FederationIssuer string                                       // Always "federation_issuer"
type FederationRule string                                         // Always "federation_rule"
type FederationRuleWorkspace string                                // Always "federation_rule_workspace"
type FederationRuleWorkspaceDeleted string                         // Always "federation_rule_workspace_deleted"
type File string                                                   // Always "file"
type FileExpiredErrorCode string                                   // Always "file_expired"
type FileNotDownloadableErrorCode string                           // Always "file_not_downloadable"
type FileNotFoundError string                                      // Always "file_not_found_error"
type FileUpload string                                             // Always "file_upload"
type Files string                                                  // Always "files"
type Find string                                                   // Always "find"
type FormInput string                                              // Always "form_input"
type GCP string                                                    // Always "gcp"
type GCPIAP string                                                 // Always "gcp_iap"
type BetaGCPProjectControlledByAnotherOrganizationErrorCode string // Always "gcp_project_controlled_by_another_organization"
type BetaGCPProjectNotVerifiedErrorCode string                     // Always "gcp_project_not_verified"
type GCPServiceAccountKey string                                   // Always "gcp_service_account_key"
type GetPageText string                                            // Always "get_page_text"
type GitHubRepository string                                       // Always "github_repository"
type Glob string                                                   // Always "glob"
type GoogleManagedDataControls string                              // Always "google_managed_data_controls"
type GoogleManagedProjectDataControls string                       // Always "google_managed_project_data_controls"
type BetaGrantRequiredErrorCode string                             // Always "grant_required"
type Grep string                                                   // Always "grep"
type BetaHeartbeatPreconditionFailedErrorCode string               // Always "heartbeat_precondition_failed"
type High string                                                   // Always "high"
type HoldKey string                                                // Always "hold_key"
type Hover string                                                  // Always "hover"
type BetaHumanReviewNotAvailableErrorCode string                   // Always "human_review_not_available"
type BetaHumanReviewOnWithExternalStorageErrorCode string          // Always "human_review_on_with_external_storage"
type IAMUserActor string                                           // Always "iam_user_actor"
type Image string                                                  // Always "image"
type ImageDimensionsTooLargeErrorCode string                       // Always "image_dimensions_too_large"
type ImageDimensionsTooLargeError string                           // Always "image_dimensions_too_large_error"
type InProgress string                                             // Always "in_progress"
type Include string                                                // Always "include"
type IncompleteMCPToolUse string                                   // Always "incomplete_mcp_tool_use"
type IncompleteServerToolUse string                                // Always "incomplete_server_tool_use"
type IncompleteText string                                         // Always "incomplete_text"
type IncompleteThinking string                                     // Always "incomplete_thinking"
type IncompleteToolUse string                                      // Always "incomplete_tool_use"
type InferenceGeoRequiredErrorCode string                          // Always "inference_geo_required"
type Inherited string                                              // Always "inherited"
type Inline string                                                 // Always "inline"
type InputJSONDelta string                                         // Always "input_json_delta"
type InputTokens string                                            // Always "input_tokens"
type Insert string                                                 // Always "insert"
type Internal string                                               // Always "internal"
type InvalidAddress string                                         // Always "invalid_address"
type BetaInvalidConfigTypeChangeErrorCode string                   // Always "invalid_config_type_change"
type BetaInvalidMetadataErrorCode string                           // Always "invalid_metadata"
type InvalidRequestError string                                    // Always "invalid_request_error"
type BetaInvalidStorageARNErrorCode string                         // Always "invalid_storage_arn"
type BetaInvalidTagValueErrorCode string                           // Always "invalid_tag_value"
type Invite string                                                 // Always "invite"
type InviteAlreadyExistsErrorCode string                           // Always "invite_already_exists"
type InviteDeleted string                                          // Always "invite_deleted"
type IPAllowlist string                                            // Always "ip_allowlist"
type BetaIPAllowlistBusyErrorCode string                           // Always "ip_allowlist_busy"
type BetaIPAllowlistCannotRemoveLastRangeErrorCode string          // Always "ip_allowlist_cannot_remove_last_range"
type BetaIPAllowlistChangesDisabledErrorCode string                // Always "ip_allowlist_changes_disabled"
type BetaIPAllowlistDuplicateRangeErrorCode string                 // Always "ip_allowlist_duplicate_range"
type BetaIPAllowlistRangeTooBroadErrorCode string                  // Always "ip_allowlist_range_too_broad"
type BetaIPAllowlistTooManyChangesErrorCode string                 // Always "ip_allowlist_too_many_changes"
type BetaIPAllowlistTooManyRangesErrorCode string                  // Always "ip_allowlist_too_many_ranges"
type BetaIPAllowlistVersionMismatchErrorCode string                // Always "ip_allowlist_version_mismatch"
type BetaIPAllowlistWouldLockOutErrorCode string                   // Always "ip_allowlist_would_lock_out"
type BetaIPNotInAllowedRangeErrorCode string                       // Always "ip_not_in_allowed_range"
type JavascriptExec string                                         // Always "javascript_exec"
type JSONSchema string                                             // Always "json_schema"
type Key string                                                    // Always "key"
type KeyProfileMismatchErrorCode string                            // Always "key_profile_mismatch"
type LeftClick string                                              // Always "left_click"
type LeftClickDrag string                                          // Always "left_click_drag"
type LeftMouseDown string                                          // Always "left_mouse_down"
type LeftMouseUp string                                            // Always "left_mouse_up"
type BetaLegalAttestationRequiredErrorCode string                  // Always "legal_attestation_required"
type Limit string                                                  // Always "limit"
type Limited string                                                // Always "limited"
type LinkedBillingRequiredErrorCode string                         // Always "linked_billing_required"
type LinkedOrganizationBillingUnavailableErrorCode string          // Always "linked_organization_billing_unavailable"
type LinkedOrganizationSpendLimitReachedErrorCode string           // Always "linked_organization_spend_limit_reached"
type List string                                                   // Always "list"
type ListTabs string                                               // Always "list_tabs"
type ListedAddressesOnly string                                    // Always "listed_addresses_only"
type Low string                                                    // Always "low"
type Managed string                                                // Always "managed"
type Manual string                                                 // Always "manual"
type Max string                                                    // Always "max"
type MaxTokens string                                              // Always "max_tokens"
type MaxWorkflowRunsError string                                   // Always "max_workflow_runs_error"
type MCPAuthenticationFailedError string                           // Always "mcp_authentication_failed_error"
type MCPConnectionFailedError string                               // Always "mcp_connection_failed_error"
type MCPEgressBlockedError string                                  // Always "mcp_egress_blocked_error"
type MCPOAuth string                                               // Always "mcp_oauth"
type BetaMCPServerNameInvalidErrorCode string                      // Always "mcp_server_name_invalid"
type MCPToolListing string                                         // Always "mcp_tool_listing"
type MCPToolReference string                                       // Always "mcp_tool_reference"
type MCPToolResult string                                          // Always "mcp_tool_result"
type MCPToolUse string                                             // Always "mcp_tool_use"
type MCPToolset string                                             // Always "mcp_toolset"
type MCPToolsetReference string                                    // Always "mcp_toolset_reference"
type MediaDownloadFailedErrorCode string                           // Always "media_download_failed"
type MediaDownloadFailedError string                               // Always "media_download_failed_error"
type MediaProcessingFailedErrorCode string                         // Always "media_processing_failed"
type MediaProcessingFailedError string                             // Always "media_processing_failed_error"
type MediaRejectedError string                                     // Always "media_rejected_error"
type Medium string                                                 // Always "medium"
type Memory string                                                 // Always "memory"
type Memory20250818 string                                         // Always "memory_20250818"
type MemoryDeleted string                                          // Always "memory_deleted"
type MemoryPathConflictError string                                // Always "memory_path_conflict_error"
type MemoryPreconditionFailedError string                          // Always "memory_precondition_failed_error"
type MemoryPrefix string                                           // Always "memory_prefix"
type MemoryStore string                                            // Always "memory_store"
type MemoryStoreArchivedError string                               // Always "memory_store_archived_error"
type MemoryStoreDeletedResponseType string                         // Always "memory_store_deleted"
type MemoryStoreArchived string                                    // Always "memory_store.archived"
type MemoryStoreCreated string                                     // Always "memory_store.created"
type MemoryStoreDeleted string                                     // Always "memory_store.deleted"
type MemoryToolset20261030 string                                  // Always "memory_toolset_20261030"
type MemoryVersion string                                          // Always "memory_version"
type MentionOnly string                                            // Always "mention_only"
type Message string                                                // Always "message"
type MessageBatch string                                           // Always "message_batch"
type MessageBatchDeleted string                                    // Always "message_batch_deleted"
type MessageDelta string                                           // Always "message_delta"
type MessageStart string                                           // Always "message_start"
type MessageStop string                                            // Always "message_stop"
type MessagesChanged string                                        // Always "messages_changed"
type MiddleClick string                                            // Always "middle_click"
type Model string                                                  // Always "model"
type ModelChanged string                                           // Always "model_changed"
type ModelContextWindowExceeded string                             // Always "model_context_window_exceeded"
type ModelGroup string                                             // Always "model_group"
type ModelOverloadedError string                                   // Always "model_overloaded_error"
type ModelRateLimitedError string                                  // Always "model_rate_limited_error"
type ModelRequestFailedError string                                // Always "model_request_failed_error"
type MountPathConflictError string                                 // Always "mount_path_conflict_error"
type MouseMove string                                              // Always "mouse_move"
type Multiagent20261001 string                                     // Always "multiagent_20261001"
type Navigate string                                               // Always "navigate"
type NewTab string                                                 // Always "new_tab"
type None string                                                   // Always "none"
type NotApplied string                                             // Always "not_applied"
type NotCaptured string                                            // Always "not_captured"
type NotConfigured string                                          // Always "not_configured"
type NotFoundError string                                          // Always "not_found_error"
type OAuth2AuthorizationCode string                                // Always "oauth2_authorization_code"
type OAuth2ClientCredentials string                                // Always "oauth2_client_credentials"
type OAuth2JWTBearer string                                        // Always "oauth2_jwt_bearer"
type Object string                                                 // Always "object"
type OIDC string                                                   // Always "oidc"
type Only string                                                   // Always "only"
type Open string                                                   // Always "open"
type OrgAPIKeyLimitExceededErrorCode string                        // Always "org_api_key_limit_exceeded"
type OrgMemberLimitExceededErrorCode string                        // Always "org_member_limit_exceeded"
type Organization string                                           // Always "organization"
type OrganizationDisabledError string                              // Always "organization_disabled_error"
type BetaOrganizationLevelScopedAPIKeyRequiredErrorCode string     // Always "organization_level_scoped_api_key_required"
type BetaOrganizationMCPServersDisabledErrorCode string            // Always "organization_mcp_servers_disabled"
type OrganizationMediaURLsDisabledErrorCode string                 // Always "organization_media_urls_disabled"
type OrganizationMember string                                     // Always "organization_member"
type BetaOrganizationNotEligibleErrorCode string                   // Always "organization_not_eligible"
type BetaOrganizationNotEnrolledInBetaErrorCode string             // Always "organization_not_enrolled_in_beta"
type OrganizationOnHoldErrorCode string                            // Always "organization_on_hold"
type OrganizationService string                                    // Always "organization_service"
type OrganizationTypeNotSupportedErrorCode string                  // Always "organization_type_not_supported"
type OrganizationURLFetchDisabledErrorCode string                  // Always "organization_url_fetch_disabled"
type OutcomeEvaluation string                                      // Always "outcome_evaluation"
type OverloadedError string                                        // Always "overloaded_error"
type PageLocation string                                           // Always "page_location"
type ParentOrganizationRequiredErrorCode string                    // Always "parent_organization_required"
type PauseTurn string                                              // Always "pause_turn"
type Pending string                                                // Always "pending"
type PendingConfiguration string                                   // Always "pending_configuration"
type PermissionError string                                        // Always "permission_error"
type PersonActor string                                            // Always "person_actor"
type Plugin string                                                 // Always "plugin"
type PluginDeleted string                                          // Always "plugin_deleted"
type PluginInstallationSetting string                              // Always "plugin_installation_setting"
type PluginInstallationSettingDeleted string                       // Always "plugin_installation_setting_deleted"
type BetaPluginLimitExceededErrorCode string                       // Always "plugin_limit_exceeded"
type PluginMarketplace string                                      // Always "plugin_marketplace"
type PluginMarketplaceValidationReport string                      // Always "plugin_marketplace_validation_report"
type PluginNameTakenErrorCode string                               // Always "plugin_name_taken"
type BetaPluginNotAvailableErrorCode string                        // Always "plugin_not_available"
type PluginShare string                                            // Always "plugin_share"
type PluginVersion string                                          // Always "plugin_version"
type Policy string                                                 // Always "policy"
type PreviousMessageNotFound string                                // Always "previous_message_not_found"
type ProgramError string                                           // Always "program_error"
type ProjectTagKey string                                          // Always "project_tag_key"
type ProjectTagValue string                                        // Always "project_tag_value"
type ProjectTags string                                            // Always "project_tags"
type BetaProviderNotAllowedErrorCode string                        // Always "provider_not_allowed"
type RampLimitExceededErrorCode string                             // Always "ramp_limit_exceeded"
type RateLimit string                                              // Always "rate_limit"
type RateLimitError string                                         // Always "rate_limit_error"
type RBACGroup string                                              // Always "rbac_group"
type RBACGroupDeleted string                                       // Always "rbac_group_deleted"
type RBACGroupGrantsOwnerAccessErrorCode string                    // Always "rbac_group_grants_owner_access"
type BetaRBACGroupManagedSettingsNotFoundErrorCode string          // Always "rbac_group_managed_settings_not_found"
type RBACGroupMember string                                        // Always "rbac_group_member"
type RBACGroupMemberDeleted string                                 // Always "rbac_group_member_deleted"
type BetaRBACGroupNotFoundErrorCode string                         // Always "rbac_group_not_found"
type BetaRBACGroupOrderLimitExceededErrorCode string               // Always "rbac_group_order_limit_exceeded"
type RBACGroupOwnerAccessUnconfirmedErrorCode string               // Always "rbac_group_owner_access_unconfirmed"
type RBACGroups string                                             // Always "rbac_groups"
type RBACRole string                                               // Always "rbac_role"
type RBACRoleNotFoundErrorCode string                              // Always "rbac_role_not_found"
type RBACRolePermission string                                     // Always "rbac_role_permission"
type Read string                                                   // Always "read"
type ReadConsole string                                            // Always "read_console"
type ReadNetwork string                                            // Always "read_network"
type ReadPage string                                               // Always "read_page"
type Redacted string                                               // Always "redacted"
type RedactedThinking string                                       // Always "redacted_thinking"
type Redeemed string                                               // Always "redeemed"
type Redirect string                                               // Always "redirect"
type Ref string                                                    // Always "ref"
type Refusal string                                                // Always "refusal"
type BetaRegionNotSupportedErrorCode string                        // Always "region_not_supported"
type RegistrationPendingErrorCode string                           // Always "registration_pending"
type BetaRemoteSessionsNotEnabledErrorCode string                  // Always "remote_sessions_not_enabled"
type Rename string                                                 // Always "rename"
type BetaReportPageTooLargeErrorCode string                        // Always "report_page_too_large"
type RepositoryAuthenticationError string                          // Always "repository_authentication_error"
type RepositoryCheckoutError string                                // Always "repository_checkout_error"
type RepositoryCloneError string                                   // Always "repository_clone_error"
type RepositoryForbiddenError string                               // Always "repository_forbidden_error"
type BetaRepositoryLimitExceededErrorCode string                   // Always "repository_limit_exceeded"
type BetaRepositoryNotAvailableErrorCode string                    // Always "repository_not_available"
type RepositoryNotFoundError string                                // Always "repository_not_found_error"
type BetaRepositoryReadOnlyErrorCode string                        // Always "repository_read_only"
type BetaRepositoryRenamedErrorCode string                         // Always "repository_renamed"
type BetaRepositoryWritableErrorCode string                        // Always "repository_writable"
type RequestBodyEncodingInvalidErrorCode string                    // Always "request_body_encoding_invalid"
type RequestBodyEncodingUnsupportedErrorCode string                // Always "request_body_encoding_unsupported"
type BetaRequestBodyTimeoutErrorCode string                        // Always "request_body_timeout"
type RequestBodyTooLargeAfterDecodingErrorCode string              // Always "request_body_too_large_after_decoding"
type RequestJSONValuesLimitExceededErrorCode string                // Always "request_json_values_limit_exceeded"
type RequiresAction string                                         // Always "requires_action"
type Restrict string                                               // Always "restrict"
type Restriction string                                            // Always "restriction"
type BetaResumptionRequestChangedErrorCode string                  // Always "resumption_request_changed"
type BetaResumptionTokenCheckUnavailableErrorCode string           // Always "resumption_token_check_unavailable"
type BetaResumptionTokenInvalidErrorCode string                    // Always "resumption_token_invalid"
type BetaResumptionTokenRequiredErrorCode string                   // Always "resumption_token_required"
type BetaResumptionTokenUnusableErrorCode string                   // Always "resumption_token_unusable"
type RetriesExhausted string                                       // Always "retries_exhausted"
type Retrying string                                               // Always "retrying"
type RightClick string                                             // Always "right_click"
type RoleActor string                                              // Always "role_actor"
type RootUserActor string                                          // Always "root_user_actor"
type S3AccessDeniedError string                                    // Always "s3_access_denied_error"
type S3CopyError string                                            // Always "s3_copy_error"
type S3Mount string                                                // Always "s3_mount"
type S3MountError string                                           // Always "s3_mount_error"
type S3NotFoundError string                                        // Always "s3_not_found_error"
type S3Object string                                               // Always "s3_object"
type SafeguardsReview string                                       // Always "safeguards_review"
type SandboxEgressRestrictedErrorCode string                       // Always "sandbox_egress_restricted"
type SandboxPath string                                            // Always "sandbox_path"
type ScanFailedErrorCode string                                    // Always "scan_failed"
type ScanPendingErrorCode string                                   // Always "scan_pending"
type Schedule string                                               // Always "schedule"
type SchemaCompilationRateLimitExceededErrorCode string            // Always "schema_compilation_rate_limit_exceeded"
type SchemaEnforcementFailed string                                // Always "schema_enforcement_failed"
type ScopedAPIKeyActor string                                      // Always "scoped_api_key_actor"
type Screenshot string                                             // Always "screenshot"
type Scroll string                                                 // Always "scroll"
type ScrollTo string                                               // Always "scroll_to"
type SearchResult string                                           // Always "search_result"
type SearchResultLocation string                                   // Always "search_result_location"
type SeatTier string                                               // Always "seat_tier"
type Self string                                                   // Always "self"
type SelfHosted string                                             // Always "self_hosted"
type SelfHostedResourcesUnsupportedError string                    // Always "self_hosted_resources_unsupported_error"
type ServerTimeout string                                          // Always "server_timeout"
type ServerToolUse string                                          // Always "server_tool_use"
type ServiceAccount string                                         // Always "service_account"
type ServiceAccountActor string                                    // Always "service_account_actor"
type ServiceAccountWorkspaceMember string                          // Always "service_account_workspace_member"
type ServiceAccountWorkspaceMemberDeleted string                   // Always "service_account_workspace_member_deleted"
type Session string                                                // Always "session"
type SessionActor string                                           // Always "session_actor"
type SessionCreationRejectedError string                           // Always "session_creation_rejected_error"
type SessionDeletedResponseType string                             // Always "session_deleted"
type SessionRateLimitedError string                                // Always "session_rate_limited_error"
type SessionResourceDeleted string                                 // Always "session_resource_deleted"
type SessionResourceNotFoundError string                           // Always "session_resource_not_found_error"
type SessionThread string                                          // Always "session_thread"
type SessionArchived string                                        // Always "session.archived"
type SessionBudgetReached string                                   // Always "session.budget_reached"
type SessionCreated string                                         // Always "session.created"
type SessionDeleted string                                         // Always "session.deleted"
type SessionError string                                           // Always "session.error"
type SessionIdled string                                           // Always "session.idled"
type SessionOutcomeEvaluationEnded string                          // Always "session.outcome_evaluation_ended"
type SessionPending string                                         // Always "session.pending"
type SessionRequiresAction string                                  // Always "session.requires_action"
type SessionRunning string                                         // Always "session.running"
type SessionStatusIdle string                                      // Always "session.status_idle"
type SessionStatusIdled string                                     // Always "session.status_idled"
type SessionStatusRescheduled string                               // Always "session.status_rescheduled"
type SessionStatusRunStarted string                                // Always "session.status_run_started"
type SessionStatusRunning string                                   // Always "session.status_running"
type SessionStatusTerminated string                                // Always "session.status_terminated"
type SessionThreadCreated string                                   // Always "session.thread_created"
type SessionThreadIdled string                                     // Always "session.thread_idled"
type SessionThreadStatusIdle string                                // Always "session.thread_status_idle"
type SessionThreadStatusRescheduled string                         // Always "session.thread_status_rescheduled"
type SessionThreadStatusRunning string                             // Always "session.thread_status_running"
type SessionThreadStatusTerminated string                          // Always "session.thread_status_terminated"
type SessionThreadTerminated string                                // Always "session.thread_terminated"
type SessionUpdated string                                         // Always "session.updated"
type SessionUsage string                                           // Always "session.usage"
type Sessions string                                               // Always "sessions"
type BetaSettingsDocumentLimitExceededErrorCode string             // Always "settings_document_limit_exceeded"
type BetaSettingsHistoryLimitExceededErrorCode string              // Always "settings_history_limit_exceeded"
type SignatureDelta string                                         // Always "signature_delta"
type Skill string                                                  // Always "skill"
type SkillDeleted string                                           // Always "skill_deleted"
type SkillNameTakenErrorCode string                                // Always "skill_name_taken"
type SkillNotFoundError string                                     // Always "skill_not_found_error"
type SkillReadBlockedUndecryptableErrorCode string                 // Always "skill_read_blocked_undecryptable"
type SkillVersion string                                           // Always "skill_version"
type SkillVersionDeleted string                                    // Always "skill_version_deleted"
type Skills string                                                 // Always "skills"
type SlackChannel string                                           // Always "slack_channel"
type SlackChannelDeleted string                                    // Always "slack_channel_deleted"
type BetaSlackChannelSetUpEnvironmentNotFoundErrorCode string      // Always "slack_channel_set_up_environment_not_found"
type BetaSlackChannelSetUpSettingsConflictErrorCode string         // Always "slack_channel_set_up_settings_conflict"
type BetaSlackChannelSetUpSettingsRefusedErrorCode string          // Always "slack_channel_set_up_settings_refused"
type SlackDefault string                                           // Always "slack_default"
type SlackGridChannel string                                       // Always "slack_grid_channel"
type SlackParentChannel string                                     // Always "slack_parent_channel"
type SlackWorkspace string                                         // Always "slack_workspace"
type SpanModelRequestEnd string                                    // Always "span.model_request_end"
type SpanModelRequestStart string                                  // Always "span.model_request_start"
type SpanOutcomeEvaluationEnd string                               // Always "span.outcome_evaluation_end"
type SpanOutcomeEvaluationOngoing string                           // Always "span.outcome_evaluation_ongoing"
type SpanOutcomeEvaluationStart string                             // Always "span.outcome_evaluation_start"
type SpendLimit string                                             // Always "spend_limit"
type SpendLimitDeleted string                                      // Always "spend_limit_deleted"
type SpendLimitIncreaseRequest string                              // Always "spend_limit_increase_request"
type BetaSpendLimitsAdminAPIWritesNotEnabledErrorCode string       // Always "spend_limits_admin_api_writes_not_enabled"
type StaticBearer string                                           // Always "static_bearer"
type StopSequence string                                           // Always "stop_sequence"
type Stopped string                                                // Always "stopped"
type BetaStorageAlreadyRegisteredErrorCode string                  // Always "storage_already_registered"
type BetaStorageAttachLimitReachedErrorCode string                 // Always "storage_attach_limit_reached"
type StorageAttachedDuringArchiveErrorCode string                  // Always "storage_attached_during_archive"
type BetaStorageCapacityReachedErrorCode string                    // Always "storage_capacity_reached"
type BetaStorageChangedConcurrentlyErrorCode string                // Always "storage_changed_concurrently"
type BetaStorageInUseErrorCode string                              // Always "storage_in_use"
type BetaStorageNotApprovedErrorCode string                        // Always "storage_not_approved"
type BetaStorageNotAttachableErrorCode string                      // Always "storage_not_attachable"
type StorageNotReadyErrorCode string                               // Always "storage_not_ready"
type StorageProfileMismatchErrorCode string                        // Always "storage_profile_mismatch"
type BetaStorageProfileStillRequiredErrorCode string               // Always "storage_profile_still_required"
type StorageQuotaExceededErrorCode string                          // Always "storage_quota_exceeded"
type BetaStorageVerificationFailedErrorCode string                 // Always "storage_verification_failed"
type StoredCopyUnavailable string                                  // Always "stored_copy_unavailable"
type StrReplace string                                             // Always "str_replace"
type StrReplaceBasedEditTool string                                // Always "str_replace_based_edit_tool"
type StrReplaceEditor string                                       // Always "str_replace_editor"
type Succeeded string                                              // Always "succeeded"
type Success string                                                // Always "success"
type Summarize string                                              // Always "summarize"
type Suspended string                                              // Always "suspended"
type SustainedFailure string                                       // Always "sustained_failure"
type SwitchTab string                                              // Always "switch_tab"
type System string                                                 // Always "system"
type SystemActor string                                            // Always "system_actor"
type SystemChanged string                                          // Always "system_changed"
type SystemMessage string                                          // Always "system.message"
type TabOpened string                                              // Always "tab_opened"
type BetaTagKeyArchivedErrorCode string                            // Always "tag_key_archived"
type BetaTagKeyNotListErrorCode string                             // Always "tag_key_not_list"
type BetaTagValueArchivedErrorCode string                          // Always "tag_value_archived"
type BetaTagValueNotOnListErrorCode string                         // Always "tag_value_not_on_list"
type TelemetryDestination string                                   // Always "telemetry_destination"
type TelemetryDestinationDeleted string                            // Always "telemetry_destination_deleted"
type TelemetryDestinationTest string                               // Always "telemetry_destination_test"
type TelemetryDestinationWorkspace string                          // Always "telemetry_destination_workspace"
type TelemetryDestinationWorkspaceDeleted string                   // Always "telemetry_destination_workspace_deleted"
type Terminal string                                               // Always "terminal"
type Text string                                                   // Always "text"
type TextDelta string                                              // Always "text_delta"
type TextEditor20241022 string                                     // Always "text_editor_20241022"
type TextEditor20250124 string                                     // Always "text_editor_20250124"
type TextEditor20250429 string                                     // Always "text_editor_20250429"
type TextEditor20250728 string                                     // Always "text_editor_20250728"
type TextEditorCodeExecutionCreateResult string                    // Always "text_editor_code_execution_create_result"
type TextEditorCodeExecutionStrReplaceResult string                // Always "text_editor_code_execution_str_replace_result"
type TextEditorCodeExecutionToolResult string                      // Always "text_editor_code_execution_tool_result"
type TextEditorCodeExecutionToolResultError string                 // Always "text_editor_code_execution_tool_result_error"
type TextEditorCodeExecutionViewResult string                      // Always "text_editor_code_execution_view_result"
type TextPlain string                                              // Always "text/plain"
type Thinking string                                               // Always "thinking"
type ThinkingDelta string                                          // Always "thinking_delta"
type ThinkingDropped string                                        // Always "thinking_dropped"
type ThinkingMismatchAllowed string                                // Always "thinking_mismatch_allowed"
type ThinkingTurns string                                          // Always "thinking_turns"
type Thread string                                                 // Always "thread"
type ThreadAlreadyContinuedErrorCode string                        // Always "thread_already_continued"
type ThreadContinueInFlightErrorCode string                        // Always "thread_continue_in_flight"
type ThreadFingerprintMismatchErrorCode string                     // Always "thread_fingerprint_mismatch"
type ThreadLimitError string                                       // Always "thread_limit_error"
type ThreadNotFoundErrorCode string                                // Always "thread_not_found"
type ThreadUnsupportedRequestErrorCode string                      // Always "thread_unsupported_request"
type TimeoutError string                                           // Always "timeout_error"
type TokenCount string                                             // Always "token_count"
type Tokens string                                                 // Always "tokens"
type BetaTooManyConnectorRequestsErrorCode string                  // Always "too_many_connector_requests"
type BetaTooManyConnectorsErrorCode string                         // Always "too_many_connectors"
type BetaTooManyListedTagValuesErrorCode string                    // Always "too_many_listed_tag_values"
type BetaTooManyReportGroupsErrorCode string                       // Always "too_many_report_groups"
type BetaTooManyUnlistedTagValuesErrorCode string                  // Always "too_many_unlisted_tag_values"
type Tool string                                                   // Always "tool"
type ToolAddition string                                           // Always "tool_addition"
type ToolDefinition string                                         // Always "tool_definition"
type ToolNameConflictErrorCode string                              // Always "tool_name_conflict"
type ToolReference string                                          // Always "tool_reference"
type ToolReferenceUnresolvedErrorCode string                       // Always "tool_reference_unresolved"
type ToolRemoval string                                            // Always "tool_removal"
type ToolResult string                                             // Always "tool_result"
type ToolSearchToolBm25 string                                     // Always "tool_search_tool_bm25"
type ToolSearchToolRegex string                                    // Always "tool_search_tool_regex"
type ToolSearchToolResult string                                   // Always "tool_search_tool_result"
type ToolSearchToolResultError string                              // Always "tool_search_tool_result_error"
type ToolSearchToolSearchResult string                             // Always "tool_search_tool_search_result"
type ToolUse string                                                // Always "tool_use"
type ToolUseLimitReachedError string                               // Always "tool_use_limit_reached_error"
type ToolUses string                                               // Always "tool_uses"
type ToolsChanged string                                           // Always "tools_changed"
type BetaTranscriptsStorageRequiredErrorCode string                // Always "transcripts_storage_required"
type TripleClick string                                            // Always "triple_click"
type Tunnel string                                                 // Always "tunnel"
type TunnelCertificate string                                      // Always "tunnel_certificate"
type TunnelToken string                                            // Always "tunnel_token"
type Type string                                                   // Always "type"
type Unattached string                                             // Always "unattached"
type Unavailable string                                            // Always "unavailable"
type Unknown string                                                // Always "unknown"
type UnknownError string                                           // Always "unknown_error"
type BetaUnknownTagKeyErrorCode string                             // Always "unknown_tag_key"
type Unrestricted string                                           // Always "unrestricted"
type Unspecified string                                            // Always "unspecified"
type UnsupportedCharsetErrorCode string                            // Always "unsupported_charset"
type BetaUnsupportedRegionErrorCode string                         // Always "unsupported_region"
type UpdateExisting string                                         // Always "update_existing"
type URL string                                                    // Always "url"
type UsageTier string                                              // Always "usage_tier"
type User string                                                   // Always "user"
type UserActor string                                              // Always "user_actor"
type UserDeleted string                                            // Always "user_deleted"
type UserProfile string                                            // Always "user_profile"
type UserProfileActionURL string                                   // Always "user_profile_action_url"
type UserProfileBillingNotAuthorizedErrorCode string               // Always "user_profile_billing_not_authorized"
type UserProfileClearedErrorCode string                            // Always "user_profile_cleared"
type UserProfileDeleted string                                     // Always "user_profile_deleted"
type UserProfileNotBillableErrorCode string                        // Always "user_profile_not_billable"
type UserProfileNotFoundErrorCode string                           // Always "user_profile_not_found"
type UserProfileRequiredErrorCode string                           // Always "user_profile_required"
type UserProfileEnforcementActionOpened string                     // Always "user_profile.enforcement_action_opened"
type UserProfileEnforcementActionResolved string                   // Always "user_profile.enforcement_action_resolved"
type UserProfileProgramStatusUpdated string                        // Always "user_profile.program_status_updated"
type UserCustomToolResult string                                   // Always "user.custom_tool_result"
type UserDefineOutcome string                                      // Always "user.define_outcome"
type UserInterrupt string                                          // Always "user.interrupt"
type UserMCPElicitationResponse string                             // Always "user.mcp_elicitation_response"
type UserMessage string                                            // Always "user.message"
type UserToolConfirmation string                                   // Always "user.tool_confirmation"
type UserToolResult string                                         // Always "user.tool_result"
type Vault string                                                  // Always "vault"
type VaultArchivedError string                                     // Always "vault_archived_error"
type VaultCredential string                                        // Always "vault_credential"
type VaultCredentialDeletedResponseType string                     // Always "vault_credential_deleted"
type VaultCredentialValidation string                              // Always "vault_credential_validation"
type VaultCredentialArchived string                                // Always "vault_credential.archived"
type VaultCredentialCreated string                                 // Always "vault_credential.created"
type VaultCredentialDeleted string                                 // Always "vault_credential.deleted"
type VaultCredentialRefreshFailed string                           // Always "vault_credential.refresh_failed"
type VaultDeletedResponseType string                               // Always "vault_deleted"
type VaultNotFoundError string                                     // Always "vault_not_found_error"
type VaultArchived string                                          // Always "vault.archived"
type VaultCreated string                                           // Always "vault.created"
type VaultDeleted string                                           // Always "vault.deleted"
type View string                                                   // Always "view"
type Wait string                                                   // Always "wait"
type Wait20261101 string                                           // Always "wait_20261101"
type WebFetch string                                               // Always "web_fetch"
type WebFetch20250910 string                                       // Always "web_fetch_20250910"
type WebFetch20260209 string                                       // Always "web_fetch_20260209"
type WebFetch20260309 string                                       // Always "web_fetch_20260309"
type WebFetch20260318 string                                       // Always "web_fetch_20260318"
type WebFetchResult string                                         // Always "web_fetch_result"
type WebFetchToolResult string                                     // Always "web_fetch_tool_result"
type WebFetchToolResultError string                                // Always "web_fetch_tool_result_error"
type WebSearch string                                              // Always "web_search"
type WebSearch20250305 string                                      // Always "web_search_20250305"
type WebSearch20260209 string                                      // Always "web_search_20260209"
type WebSearch20260318 string                                      // Always "web_search_20260318"
type WebSearchResult string                                        // Always "web_search_result"
type WebSearchResultLocation string                                // Always "web_search_result_location"
type WebSearchToolResult string                                    // Always "web_search_tool_result"
type WebSearchToolResultError string                               // Always "web_search_tool_result_error"
type WebhookEndpointDeleted string                                 // Always "webhook_endpoint_deleted"
type Withdrawn string                                              // Always "withdrawn"
type Work string                                                   // Always "work"
type WorkHeartbeat string                                          // Always "work_heartbeat"
type WorkQueueStats string                                         // Always "work_queue_stats"
type WorkflowRunCreated string                                     // Always "workflow_run.created"
type WorkflowRunError string                                       // Always "workflow_run.error"
type WorkflowRunPhaseEnded string                                  // Always "workflow_run.phase_ended"
type WorkflowRunPhaseStarted string                                // Always "workflow_run.phase_started"
type WorkflowRunStatusEnded string                                 // Always "workflow_run.status_ended"
type WorkflowRunStatusIdle string                                  // Always "workflow_run.status_idle"
type WorkflowRunStatusRunning string                               // Always "workflow_run.status_running"
type WorkingDirectoryError string                                  // Always "working_directory_error"
type Workspace string                                              // Always "workspace"
type WorkspaceAPIKeyLimitExceededErrorCode string                  // Always "workspace_api_key_limit_exceeded"
type WorkspaceArchivedError string                                 // Always "workspace_archived_error"
type BetaWorkspaceChangedConcurrentlyErrorCode string              // Always "workspace_changed_concurrently"
type WorkspaceCreatedIncompleteErrorCode string                    // Always "workspace_created_incomplete"
type WorkspaceHumanReviewDisabledErrorCode string                  // Always "workspace_human_review_disabled"
type WorkspaceMember string                                        // Always "workspace_member"
type WorkspaceMemberDeleted string                                 // Always "workspace_member_deleted"
type WorkspaceMemberLimitExceededErrorCode string                  // Always "workspace_member_limit_exceeded"
type WorkspacePolicyViolationErrorCode string                      // Always "workspace_policy_violation"
type WorkspaceRateLimit string                                     // Always "workspace_rate_limit"
type Write string                                                  // Always "write"
type Xhigh string                                                  // Always "xhigh"
type Zoom string                                                   // Always "zoom"

func (c AcademyEnrollment) Default() AcademyEnrollment           { return "academy_enrollment" }
func (c Accept) Default() Accept                                 { return "accept" }
func (c Active) Default() Active                                 { return "active" }
func (c Adaptive) Default() Adaptive                             { return "adaptive" }
func (c Advisor) Default() Advisor                               { return "advisor" }
func (c Advisor20260301) Default() Advisor20260301               { return "advisor_20260301" }
func (c AdvisorMessage) Default() AdvisorMessage                 { return "advisor_message" }
func (c AdvisorRedactedResult) Default() AdvisorRedactedResult   { return "advisor_redacted_result" }
func (c AdvisorResult) Default() AdvisorResult                   { return "advisor_result" }
func (c AdvisorToolResult) Default() AdvisorToolResult           { return "advisor_tool_result" }
func (c AdvisorToolResultError) Default() AdvisorToolResultError { return "advisor_tool_result_error" }
func (c Agent) Default() Agent                                   { return "agent" }
func (c AgentArchivedError) Default() AgentArchivedError         { return "agent_archived_error" }
func (c AgentToolset20260401) Default() AgentToolset20260401     { return "agent_toolset_20260401" }
func (c AgentWithOverrides) Default() AgentWithOverrides         { return "agent_with_overrides" }
func (c AgentArchived) Default() AgentArchived                   { return "agent.archived" }
func (c AgentCreated) Default() AgentCreated                     { return "agent.created" }
func (c AgentCustomToolUse) Default() AgentCustomToolUse         { return "agent.custom_tool_use" }
func (c AgentDeleted) Default() AgentDeleted                     { return "agent.deleted" }
func (c AgentMCPElicitation) Default() AgentMCPElicitation       { return "agent.mcp_elicitation" }
func (c AgentMCPToolResult) Default() AgentMCPToolResult         { return "agent.mcp_tool_result" }
func (c AgentMCPToolUse) Default() AgentMCPToolUse               { return "agent.mcp_tool_use" }
func (c AgentMessage) Default() AgentMessage                     { return "agent.message" }
func (c AgentThinking) Default() AgentThinking                   { return "agent.thinking" }
func (c AgentThreadContextCompacted) Default() AgentThreadContextCompacted {
	return "agent.thread_context_compacted"
}
func (c AgentThreadMessageReceived) Default() AgentThreadMessageReceived {
	return "agent.thread_message_received"
}
func (c AgentThreadMessageSent) Default() AgentThreadMessageSent { return "agent.thread_message_sent" }
func (c AgentToolResult) Default() AgentToolResult               { return "agent.tool_result" }
func (c AgentToolUse) Default() AgentToolUse                     { return "agent.tool_use" }
func (c AgentUpdated) Default() AgentUpdated                     { return "agent.updated" }
func (c All) Default() All                                       { return "all" }
func (c AllConnectors) Default() AllConnectors                   { return "all_connectors" }
func (c Allow) Default() Allow                                   { return "allow" }
func (c AlreadyMemberErrorCode) Default() AlreadyMemberErrorCode { return "already_member" }
func (c AlwaysAllow) Default() AlwaysAllow                       { return "always_allow" }
func (c AlwaysAsk) Default() AlwaysAsk                           { return "always_ask" }
func (c AlwaysAwake) Default() AlwaysAwake                       { return "always_awake" }
func (c Amount) Default() Amount                                 { return "amount" }
func (c Anthropic) Default() Anthropic                           { return "anthropic" }
func (c AnthropicOIDC) Default() AnthropicOIDC                   { return "anthropic_oidc" }
func (c Any) Default() Any                                       { return "any" }
func (c AnyAddress) Default() AnyAddress                         { return "any_address" }
func (c APIActor) Default() APIActor                             { return "api_actor" }
func (c APIError) Default() APIError                             { return "api_error" }
func (c APIKey) Default() APIKey                                 { return "api_key" }
func (c APIKeyRequesterUnconfirmedErrorCode) Default() APIKeyRequesterUnconfirmedErrorCode {
	return "api_key_requester_unconfirmed"
}
func (c BetaAPIKeyScopeMissingErrorCode) Default() BetaAPIKeyScopeMissingErrorCode {
	return "api_key_scope_missing"
}
func (c ApplicationPDF) Default() ApplicationPDF { return "application/pdf" }
func (c BetaApprovalRequiredErrorCode) Default() BetaApprovalRequiredErrorCode {
	return "approval_required"
}
func (c Approximate) Default() Approximate                 { return "approximate" }
func (c Ask) Default() Ask                                 { return "ask" }
func (c Assistant) Default() Assistant                     { return "assistant" }
func (c Attached) Default() Attached                       { return "attached" }
func (c AuthenticationError) Default() AuthenticationError { return "authentication_error" }
func (c BetaAuthorizationCheckUnavailableErrorCode) Default() BetaAuthorizationCheckUnavailableErrorCode {
	return "authorization_check_unavailable"
}
func (c Auto) Default() Auto                                   { return "auto" }
func (c AutoApproval) Default() AutoApproval                   { return "auto_approval" }
func (c Automatic) Default() Automatic                         { return "automatic" }
func (c Available) Default() Available                         { return "available" }
func (c AvailableOnOtherModel) Default() AvailableOnOtherModel { return "available_on_other_model" }
func (c AvailableToolsLimitExceededErrorCode) Default() AvailableToolsLimitExceededErrorCode {
	return "available_tools_limit_exceeded"
}
func (c AWS) Default() AWS                                 { return "aws" }
func (c AWSAgentcoreGateway) Default() AWSAgentcoreGateway { return "aws_agentcore_gateway" }
func (c AWSRole) Default() AWSRole                         { return "aws_role" }
func (c AWSSigV4) Default() AWSSigV4                       { return "aws_sigv4" }
func (c Azure) Default() Azure                             { return "azure" }
func (c BAAConfirmationRequiredErrorCode) Default() BAAConfirmationRequiredErrorCode {
	return "baa_confirmation_required"
}
func (c Ban) Default() Ban                   { return "ban" }
func (c Base64) Default() Base64             { return "base64" }
func (c Bash) Default() Bash                 { return "bash" }
func (c Bash20241022) Default() Bash20241022 { return "bash_20241022" }
func (c Bash20250124) Default() Bash20250124 { return "bash_20250124" }
func (c BashCodeExecutionOutput) Default() BashCodeExecutionOutput {
	return "bash_code_execution_output"
}
func (c BashCodeExecutionResult) Default() BashCodeExecutionResult {
	return "bash_code_execution_result"
}
func (c BashCodeExecutionToolResult) Default() BashCodeExecutionToolResult {
	return "bash_code_execution_tool_result"
}
func (c BashCodeExecutionToolResultError) Default() BashCodeExecutionToolResultError {
	return "bash_code_execution_tool_result_error"
}
func (c Basic) Default() Basic                 { return "basic" }
func (c Batch) Default() Batch                 { return "batch" }
func (c Bearer) Default() Bearer               { return "bearer" }
func (c BetweenTools) Default() BetweenTools   { return "between_tools" }
func (c BillingError) Default() BillingError   { return "billing_error" }
func (c BillingPolicy) Default() BillingPolicy { return "billing_policy" }
func (c Block) Default() Block                 { return "block" }
func (c BetaBlockNotRecordedErrorCode) Default() BetaBlockNotRecordedErrorCode {
	return "block_not_recorded"
}
func (c BetaBlockNotRemovedErrorCode) Default() BetaBlockNotRemovedErrorCode {
	return "block_not_removed"
}
func (c BodyParam) Default() BodyParam                           { return "body_param" }
func (c Branch) Default() Branch                                 { return "branch" }
func (c Browser) Default() Browser                               { return "browser" }
func (c BrowserState) Default() BrowserState                     { return "browser_state" }
func (c BrowserToolset20260801) Default() BrowserToolset20260801 { return "browser_toolset_20260801" }
func (c BudgetReached) Default() BudgetReached                   { return "budget_reached" }
func (c BuiltIn) Default() BuiltIn                               { return "built_in" }
func (c Bundle) Default() Bundle                                 { return "bundle" }
func (c BetaBundleAttachmentNotSupportedErrorCode) Default() BetaBundleAttachmentNotSupportedErrorCode {
	return "bundle_attachment_not_supported"
}
func (c BundleCredential) Default() BundleCredential { return "bundle_credential" }
func (c BundleCredentialDeleted) Default() BundleCredentialDeleted {
	return "bundle_credential_deleted"
}
func (c BundleDomain) Default() BundleDomain               { return "bundle_domain" }
func (c BundleDomainDeleted) Default() BundleDomainDeleted { return "bundle_domain_deleted" }
func (c BetaBundleLimitExceededErrorCode) Default() BetaBundleLimitExceededErrorCode {
	return "bundle_limit_exceeded"
}
func (c BetaBundleOnCallErrorCode) Default() BetaBundleOnCallErrorCode { return "bundle_on_call" }
func (c BundlePlugins) Default() BundlePlugins                         { return "bundle_plugins" }
func (c BundleRepositories) Default() BundleRepositories               { return "bundle_repositories" }
func (c BundleTargetDeleted) Default() BundleTargetDeleted             { return "bundle_target_deleted" }
func (c Caller) Default() Caller                                       { return "caller" }
func (c Cancel) Default() Cancel                                       { return "cancel" }
func (c Canceled) Default() Canceled                                   { return "canceled" }
func (c CannotInviteEmailsWithUnverifiedDomainsErrorCode) Default() CannotInviteEmailsWithUnverifiedDomainsErrorCode {
	return "cannot_invite_emails_with_unverified_domains"
}
func (c CannotRemoveLastMemberErrorCode) Default() CannotRemoveLastMemberErrorCode {
	return "cannot_remove_last_member"
}
func (c BetaCannotSignOutManagedMemberErrorCode) Default() BetaCannotSignOutManagedMemberErrorCode {
	return "cannot_sign_out_managed_member"
}
func (c BetaCannotSignOutMembershipAdminErrorCode) Default() BetaCannotSignOutMembershipAdminErrorCode {
	return "cannot_sign_out_membership_admin"
}
func (c BetaCannotSignOutOwnerErrorCode) Default() BetaCannotSignOutOwnerErrorCode {
	return "cannot_sign_out_owner"
}
func (c BetaCannotSignOutPrimaryOwnerErrorCode) Default() BetaCannotSignOutPrimaryOwnerErrorCode {
	return "cannot_sign_out_primary_owner"
}
func (c BetaCannotSignOutPrivilegedMemberErrorCode) Default() BetaCannotSignOutPrivilegedMemberErrorCode {
	return "cannot_sign_out_privileged_member"
}
func (c BetaCannotSignOutSelfErrorCode) Default() BetaCannotSignOutSelfErrorCode {
	return "cannot_sign_out_self"
}
func (c ChangeOutcomeUnknownErrorCode) Default() ChangeOutcomeUnknownErrorCode {
	return "change_outcome_unknown"
}
func (c ChannelOnly) Default() ChannelOnly       { return "channel_only" }
func (c CharLocation) Default() CharLocation     { return "char_location" }
func (c CitationsDelta) Default() CitationsDelta { return "citations_delta" }
func (c ClaudeCodeKeyCreatorNotMemberErrorCode) Default() ClaudeCodeKeyCreatorNotMemberErrorCode {
	return "claude_code_key_creator_not_member"
}
func (c ClaudeCodeManagedSettingsConfiguration) Default() ClaudeCodeManagedSettingsConfiguration {
	return "claude_code_managed_settings_configuration"
}
func (c ClaudeCodeRBACGroupDefaultManagedSettings) Default() ClaudeCodeRBACGroupDefaultManagedSettings {
	return "claude_code_rbac_group_default_managed_settings"
}
func (c ClaudeCodeRBACGroupManagedSettings) Default() ClaudeCodeRBACGroupManagedSettings {
	return "claude_code_rbac_group_managed_settings"
}
func (c ClaudeCodeRBACGroupManagedSettingsDeleted) Default() ClaudeCodeRBACGroupManagedSettingsDeleted {
	return "claude_code_rbac_group_managed_settings_deleted"
}
func (c ClaudeCodeRBACGroupManagedSettingsSummary) Default() ClaudeCodeRBACGroupManagedSettingsSummary {
	return "claude_code_rbac_group_managed_settings_summary"
}
func (c ClaudeCodeVersionTooOldErrorCode) Default() ClaudeCodeVersionTooOldErrorCode {
	return "claude_code_version_too_old"
}
func (c BetaClaudeTagCredentialsNotEnabledErrorCode) Default() BetaClaudeTagCredentialsNotEnabledErrorCode {
	return "claude_tag_credentials_not_enabled"
}
func (c BetaClaudeTagWritesNotEnabledErrorCode) Default() BetaClaudeTagWritesNotEnabledErrorCode {
	return "claude_tag_writes_not_enabled"
}
func (c ClearThinking20251015) Default() ClearThinking20251015 { return "clear_thinking_20251015" }
func (c ClearToolUses20250919) Default() ClearToolUses20250919 { return "clear_tool_uses_20250919" }
func (c ClientSecretBasic) Default() ClientSecretBasic         { return "client_secret_basic" }
func (c ClientSecretPost) Default() ClientSecretPost           { return "client_secret_post" }
func (c CloseTab) Default() CloseTab                           { return "close_tab" }
func (c Closed) Default() Closed                               { return "closed" }
func (c Cloud) Default() Cloud                                 { return "cloud" }
func (c CMEKContextUnavailableErrorCode) Default() CMEKContextUnavailableErrorCode {
	return "cmek_context_unavailable"
}
func (c BetaCMEKFeatureUnsupportedErrorCode) Default() BetaCMEKFeatureUnsupportedErrorCode {
	return "cmek_feature_unsupported"
}
func (c CMEKKeyDisabledErrorCode) Default() CMEKKeyDisabledErrorCode { return "cmek_key_disabled" }
func (c CMEKKeyNetworkBlockedErrorCode) Default() CMEKKeyNetworkBlockedErrorCode {
	return "cmek_key_network_blocked"
}
func (c CMEKKeyUnreachableErrorCode) Default() CMEKKeyUnreachableErrorCode {
	return "cmek_key_unreachable"
}
func (c CMEKNotApprovedErrorCode) Default() CMEKNotApprovedErrorCode { return "cmek_not_approved" }
func (c BetaCMEKNotRuledOutErrorCode) Default() BetaCMEKNotRuledOutErrorCode {
	return "cmek_not_ruled_out"
}
func (c BetaCMEKOperationUnsupportedErrorCode) Default() BetaCMEKOperationUnsupportedErrorCode {
	return "cmek_operation_unsupported"
}
func (c CodeExecution) Default() CodeExecution                 { return "code_execution" }
func (c CodeExecution20250522) Default() CodeExecution20250522 { return "code_execution_20250522" }
func (c CodeExecution20250825) Default() CodeExecution20250825 { return "code_execution_20250825" }
func (c CodeExecution20260120) Default() CodeExecution20260120 { return "code_execution_20260120" }
func (c CodeExecution20260521) Default() CodeExecution20260521 { return "code_execution_20260521" }
func (c CodeExecutionOutput) Default() CodeExecutionOutput     { return "code_execution_output" }
func (c CodeExecutionResult) Default() CodeExecutionResult     { return "code_execution_result" }
func (c CodeExecutionToolResult) Default() CodeExecutionToolResult {
	return "code_execution_tool_result"
}
func (c CodeExecutionToolResultError) Default() CodeExecutionToolResultError {
	return "code_execution_tool_result_error"
}
func (c Commit) Default() Commit                   { return "commit" }
func (c Compact20260112) Default() Compact20260112 { return "compact_20260112" }
func (c Compaction) Default() Compaction           { return "compaction" }
func (c CompactionBlockAmbiguousErrorCode) Default() CompactionBlockAmbiguousErrorCode {
	return "compaction_block_ambiguous"
}
func (c CompactionBlockMisplacedErrorCode) Default() CompactionBlockMisplacedErrorCode {
	return "compaction_block_misplaced"
}
func (c CompactionContentMismatchErrorCode) Default() CompactionContentMismatchErrorCode {
	return "compaction_content_mismatch"
}
func (c CompactionDelta) Default() CompactionDelta { return "compaction_delta" }
func (c CompactionIncompleteTurnErrorCode) Default() CompactionIncompleteTurnErrorCode {
	return "compaction_incomplete_turn"
}
func (c CompactionLimitReachedError) Default() CompactionLimitReachedError {
	return "compaction_limit_reached_error"
}
func (c CompactionNothingToSummarizeErrorCode) Default() CompactionNothingToSummarizeErrorCode {
	return "compaction_nothing_to_summarize"
}
func (c CompactionSignatureInvalidErrorCode) Default() CompactionSignatureInvalidErrorCode {
	return "compaction_signature_invalid"
}
func (c CompactionTooManyToolReferencesErrorCode) Default() CompactionTooManyToolReferencesErrorCode {
	return "compaction_too_many_tool_references"
}
func (c CompactionToolChangesMismatchErrorCode) Default() CompactionToolChangesMismatchErrorCode {
	return "compaction_tool_changes_mismatch"
}
func (c CompactionUnavailableErrorCode) Default() CompactionUnavailableErrorCode {
	return "compaction_unavailable"
}
func (c Completed) Default() Completed { return "completed" }
func (c ComplianceAPIInUseErrorCode) Default() ComplianceAPIInUseErrorCode {
	return "compliance_api_in_use"
}
func (c BetaComplianceConfigurationRestrictedErrorCode) Default() BetaComplianceConfigurationRestrictedErrorCode {
	return "compliance_configuration_restricted"
}
func (c ComplianceReviewCase) Default() ComplianceReviewCase     { return "compliance_review_case" }
func (c ComplianceReviewItem) Default() ComplianceReviewItem     { return "compliance_review_item" }
func (c ComplianceReviewNotice) Default() ComplianceReviewNotice { return "compliance_review_notice" }
func (c ComplianceSettings) Default() ComplianceSettings         { return "compliance_settings" }
func (c Computer) Default() Computer                             { return "computer" }
func (c Computer20241022) Default() Computer20241022             { return "computer_20241022" }
func (c Computer20250124) Default() Computer20250124             { return "computer_20250124" }
func (c Computer20251124) Default() Computer20251124             { return "computer_20251124" }
func (c ComputerToolset20260801) Default() ComputerToolset20260801 {
	return "computer_toolset_20260801"
}
func (c ConcurrentMembershipChangeErrorCode) Default() ConcurrentMembershipChangeErrorCode {
	return "concurrent_membership_change"
}
func (c ConflictError) Default() ConflictError { return "conflict_error" }
func (c Connector) Default() Connector         { return "connector" }
func (c BetaConnectorPreviouslyRemovedErrorCode) Default() BetaConnectorPreviouslyRemovedErrorCode {
	return "connector_previously_removed"
}
func (c ConnectorRBACRole) Default() ConnectorRBACRole { return "connector_rbac_role" }
func (c ConnectorRequest) Default() ConnectorRequest   { return "connector_request" }
func (c BetaConnectorRequestApprovedErrorCode) Default() BetaConnectorRequestApprovedErrorCode {
	return "connector_request_approved"
}
func (c ConnectorRequestBlock) Default() ConnectorRequestBlock { return "connector_request_block" }
func (c ConnectorRequestBlockDeleted) Default() ConnectorRequestBlockDeleted {
	return "connector_request_block_deleted"
}
func (c BetaConnectorRequestDeniedErrorCode) Default() BetaConnectorRequestDeniedErrorCode {
	return "connector_request_denied"
}
func (c ConnectorRequestRequester) Default() ConnectorRequestRequester {
	return "connector_request_requester"
}
func (c BetaConnectorRequiresSetupErrorCode) Default() BetaConnectorRequiresSetupErrorCode {
	return "connector_requires_setup"
}
func (c ConnectorScope) Default() ConnectorScope { return "connector_scope" }
func (c ConnectorTool) Default() ConnectorTool   { return "connector_tool" }
func (c BetaConnectorUnavailableErrorCode) Default() BetaConnectorUnavailableErrorCode {
	return "connector_unavailable"
}
func (c ContainerUpload) Default() ContainerUpload           { return "container_upload" }
func (c Content) Default() Content                           { return "content" }
func (c ContentBlockDelta) Default() ContentBlockDelta       { return "content_block_delta" }
func (c ContentBlockLocation) Default() ContentBlockLocation { return "content_block_location" }
func (c ContentBlockStart) Default() ContentBlockStart       { return "content_block_start" }
func (c ContentBlockStop) Default() ContentBlockStop         { return "content_block_stop" }
func (c ContentDelta) Default() ContentDelta                 { return "content_delta" }
func (c ContentSha256) Default() ContentSha256               { return "content_sha256" }
func (c Continue) Default() Continue                         { return "continue" }
func (c ContractSpendLimitReachedErrorCode) Default() ContractSpendLimitReachedErrorCode {
	return "contract_spend_limit_reached"
}
func (c Coordinate) Default() Coordinate       { return "coordinate" }
func (c Coordinator) Default() Coordinator     { return "coordinator" }
func (c Create) Default() Create               { return "create" }
func (c CreateMessage) Default() CreateMessage { return "create_message" }
func (c CreateNew) Default() CreateNew         { return "create_new" }
func (c BetaCredentialAlreadyExistsErrorCode) Default() BetaCredentialAlreadyExistsErrorCode {
	return "credential_already_exists"
}
func (c BetaCredentialAuthRequiredErrorCode) Default() BetaCredentialAuthRequiredErrorCode {
	return "credential_auth_required"
}
func (c BetaCredentialHostInUseErrorCode) Default() BetaCredentialHostInUseErrorCode {
	return "credential_host_in_use"
}
func (c BetaCredentialHostNotAllowedErrorCode) Default() BetaCredentialHostNotAllowedErrorCode {
	return "credential_host_not_allowed"
}
func (c BetaCredentialHostRestrictedErrorCode) Default() BetaCredentialHostRestrictedErrorCode {
	return "credential_host_restricted"
}
func (c CredentialHostUnreachableError) Default() CredentialHostUnreachableError {
	return "credential_host_unreachable_error"
}
func (c BetaCredentialLimitExceededErrorCode) Default() BetaCredentialLimitExceededErrorCode {
	return "credential_limit_exceeded"
}
func (c BetaCredentialReadOnlyErrorCode) Default() BetaCredentialReadOnlyErrorCode {
	return "credential_read_only"
}
func (c Cron) Default() Cron                                     { return "cron" }
func (c CursorPosition) Default() CursorPosition                 { return "cursor_position" }
func (c Custom) Default() Custom                                 { return "custom" }
func (c Decision) Default() Decision                             { return "decision" }
func (c Decline) Default() Decline                               { return "decline" }
func (c Default) Default() Default                               { return "default" }
func (c Delete) Default() Delete                                 { return "delete" }
func (c Deleted) Default() Deleted                               { return "deleted" }
func (c Deny) Default() Deny                                     { return "deny" }
func (c Deployment) Default() Deployment                         { return "deployment" }
func (c DeploymentRun) Default() DeploymentRun                   { return "deployment_run" }
func (c DeploymentRunFailed) Default() DeploymentRunFailed       { return "deployment_run.failed" }
func (c DeploymentRunStarted) Default() DeploymentRunStarted     { return "deployment_run.started" }
func (c DeploymentRunSucceeded) Default() DeploymentRunSucceeded { return "deployment_run.succeeded" }
func (c DeploymentArchived) Default() DeploymentArchived         { return "deployment.archived" }
func (c DeploymentCreated) Default() DeploymentCreated           { return "deployment.created" }
func (c DeploymentDeleted) Default() DeploymentDeleted           { return "deployment.deleted" }
func (c DeploymentPaused) Default() DeploymentPaused             { return "deployment.paused" }
func (c DeploymentUnpaused) Default() DeploymentUnpaused         { return "deployment.unpaused" }
func (c DeploymentUpdated) Default() DeploymentUpdated           { return "deployment.updated" }
func (c Direct) Default() Direct                                 { return "direct" }
func (c DirectoryConnector) Default() DirectoryConnector         { return "directory_connector" }
func (c Disabled) Default() Disabled                             { return "disabled" }
func (c Discovery) Default() Discovery                           { return "discovery" }
func (c Document) Default() Document                             { return "document" }
func (c DocumentTextLimitExceededErrorCode) Default() DocumentTextLimitExceededErrorCode {
	return "document_text_limit_exceeded"
}
func (c BetaDomainAlreadyExistsErrorCode) Default() BetaDomainAlreadyExistsErrorCode {
	return "domain_already_exists"
}
func (c BetaDomainLimitExceededErrorCode) Default() BetaDomainLimitExceededErrorCode {
	return "domain_limit_exceeded"
}
func (c BetaDomainReadOnlyErrorCode) Default() BetaDomainReadOnlyErrorCode { return "domain_read_only" }
func (c DoubleClick) Default() DoubleClick                                 { return "double_click" }
func (c DownloadCompleted) Default() DownloadCompleted                     { return "download_completed" }
func (c DownloadFailed) Default() DownloadFailed                           { return "download_failed" }
func (c DownloadStarted) Default() DownloadStarted                         { return "download_started" }
func (c Draining) Default() Draining                                       { return "draining" }
func (c Dream) Default() Dream                                             { return "dream" }
func (c Edit) Default() Edit                                               { return "edit" }
func (c EligibilityList) Default() EligibilityList                         { return "eligibility_list" }
func (c BetaEligibilityListFileRetiredErrorCode) Default() BetaEligibilityListFileRetiredErrorCode {
	return "eligibility_list_file_retired"
}
func (c BetaEligibilityListNotFoundErrorCode) Default() BetaEligibilityListNotFoundErrorCode {
	return "eligibility_list_not_found"
}
func (c EmailDomainNotAllowedErrorCode) Default() EmailDomainNotAllowedErrorCode {
	return "email_domain_not_allowed"
}
func (c Enabled) Default() Enabled { return "enabled" }
func (c EncryptedCodeExecutionResult) Default() EncryptedCodeExecutionResult {
	return "encrypted_code_execution_result"
}
func (c EndTurn) Default() EndTurn { return "end_turn" }
func (c EnforcedSpendLimitReachedErrorCode) Default() EnforcedSpendLimitReachedErrorCode {
	return "enforced_spend_limit_reached"
}
func (c EnrollEndUser) Default() EnrollEndUser { return "enroll_end_user" }
func (c Enrolled) Default() Enrolled           { return "enrolled" }
func (c EnrollmentURL) Default() EnrollmentURL { return "enrollment_url" }
func (c Environment) Default() Environment     { return "environment" }
func (c BetaEnvironmentArchivedErrorCode) Default() BetaEnvironmentArchivedErrorCode {
	return "environment_archived"
}
func (c EnvironmentArchivedError) Default() EnvironmentArchivedError {
	return "environment_archived_error"
}
func (c BetaEnvironmentCreateDisabledErrorCode) Default() BetaEnvironmentCreateDisabledErrorCode {
	return "environment_create_disabled"
}
func (c EnvironmentDeletedResponseType) Default() EnvironmentDeletedResponseType {
	return "environment_deleted"
}
func (c BetaEnvironmentNotFoundErrorCode) Default() BetaEnvironmentNotFoundErrorCode {
	return "environment_not_found"
}
func (c EnvironmentNotFoundError) Default() EnvironmentNotFoundError {
	return "environment_not_found_error"
}
func (c BetaEnvironmentUpdateDisabledErrorCode) Default() BetaEnvironmentUpdateDisabledErrorCode {
	return "environment_update_disabled"
}
func (c EnvironmentVariable) Default() EnvironmentVariable { return "environment_variable" }
func (c EnvironmentArchived) Default() EnvironmentArchived { return "environment.archived" }
func (c EnvironmentCreated) Default() EnvironmentCreated   { return "environment.created" }
func (c EnvironmentDeleted) Default() EnvironmentDeleted   { return "environment.deleted" }
func (c EnvironmentUpdated) Default() EnvironmentUpdated   { return "environment.updated" }
func (c Ephemeral) Default() Ephemeral                     { return "ephemeral" }
func (c Error) Default() Error                             { return "error" }
func (c Errored) Default() Errored                         { return "errored" }
func (c Event) Default() Event                             { return "event" }
func (c EventDelta) Default() EventDelta                   { return "event_delta" }
func (c EventStart) Default() EventStart                   { return "event_start" }
func (c Except) Default() Except                           { return "except" }
func (c Exclude) Default() Exclude                         { return "exclude" }
func (c Exhausted) Default() Exhausted                     { return "exhausted" }
func (c Expired) Default() Expired                         { return "expired" }
func (c ExplicitURL) Default() ExplicitURL                 { return "explicit_url" }
func (c External) Default() External                       { return "external" }
func (c ExternalKey) Default() ExternalKey                 { return "external_key" }
func (c ExternalKeyChangedErrorCode) Default() ExternalKeyChangedErrorCode {
	return "external_key_changed"
}
func (c ExternalKeyDeleted) Default() ExternalKeyDeleted { return "external_key_deleted" }
func (c ExternalKeyInWorkspacePolicyErrorCode) Default() ExternalKeyInWorkspacePolicyErrorCode {
	return "external_key_in_workspace_policy"
}
func (c BetaExternalKeyNotFoundErrorCode) Default() BetaExternalKeyNotFoundErrorCode {
	return "external_key_not_found"
}
func (c BetaExternalKeyProviderMismatchErrorCode) Default() BetaExternalKeyProviderMismatchErrorCode {
	return "external_key_provider_mismatch"
}
func (c ExternalKeyValidation) Default() ExternalKeyValidation { return "external_key_validation" }
func (c ExternalKeyValidationFailedErrorCode) Default() ExternalKeyValidationFailedErrorCode {
	return "external_key_validation_failed"
}
func (c ExternalKeyValidationTimedOutErrorCode) Default() ExternalKeyValidationTimedOutErrorCode {
	return "external_key_validation_timed_out"
}
func (c ExternalKeyFailed) Default() ExternalKeyFailed           { return "external_key.failed" }
func (c ExternalKeyRecovered) Default() ExternalKeyRecovered     { return "external_key.recovered" }
func (c ExternalStorage) Default() ExternalStorage               { return "external_storage" }
func (c ExternalStorageDeleted) Default() ExternalStorageDeleted { return "external_storage_deleted" }
func (c BetaExternalStorageInUseErrorCode) Default() BetaExternalStorageInUseErrorCode {
	return "external_storage_in_use"
}
func (c BetaExternalStorageInWorkspacePolicyErrorCode) Default() BetaExternalStorageInWorkspacePolicyErrorCode {
	return "external_storage_in_workspace_policy"
}
func (c BetaExternalStorageNotAvailableErrorCode) Default() BetaExternalStorageNotAvailableErrorCode {
	return "external_storage_not_available"
}
func (c ExternalStorageFailed) Default() ExternalStorageFailed { return "external_storage.failed" }
func (c ExternalStorageRecovered) Default() ExternalStorageRecovered {
	return "external_storage.recovered"
}
func (c Failed) Default() Failed                     { return "failed" }
func (c Failure) Default() Failure                   { return "failure" }
func (c Fallback) Default() Fallback                 { return "fallback" }
func (c FallbackMessage) Default() FallbackMessage   { return "fallback_message" }
func (c FederatedActor) Default() FederatedActor     { return "federated_actor" }
func (c FederationIssuer) Default() FederationIssuer { return "federation_issuer" }
func (c FederationRule) Default() FederationRule     { return "federation_rule" }
func (c FederationRuleWorkspace) Default() FederationRuleWorkspace {
	return "federation_rule_workspace"
}
func (c FederationRuleWorkspaceDeleted) Default() FederationRuleWorkspaceDeleted {
	return "federation_rule_workspace_deleted"
}
func (c File) Default() File                                 { return "file" }
func (c FileExpiredErrorCode) Default() FileExpiredErrorCode { return "file_expired" }
func (c FileNotDownloadableErrorCode) Default() FileNotDownloadableErrorCode {
	return "file_not_downloadable"
}
func (c FileNotFoundError) Default() FileNotFoundError { return "file_not_found_error" }
func (c FileUpload) Default() FileUpload               { return "file_upload" }
func (c Files) Default() Files                         { return "files" }
func (c Find) Default() Find                           { return "find" }
func (c FormInput) Default() FormInput                 { return "form_input" }
func (c GCP) Default() GCP                             { return "gcp" }
func (c GCPIAP) Default() GCPIAP                       { return "gcp_iap" }
func (c BetaGCPProjectControlledByAnotherOrganizationErrorCode) Default() BetaGCPProjectControlledByAnotherOrganizationErrorCode {
	return "gcp_project_controlled_by_another_organization"
}
func (c BetaGCPProjectNotVerifiedErrorCode) Default() BetaGCPProjectNotVerifiedErrorCode {
	return "gcp_project_not_verified"
}
func (c GCPServiceAccountKey) Default() GCPServiceAccountKey { return "gcp_service_account_key" }
func (c GetPageText) Default() GetPageText                   { return "get_page_text" }
func (c GitHubRepository) Default() GitHubRepository         { return "github_repository" }
func (c Glob) Default() Glob                                 { return "glob" }
func (c GoogleManagedDataControls) Default() GoogleManagedDataControls {
	return "google_managed_data_controls"
}
func (c GoogleManagedProjectDataControls) Default() GoogleManagedProjectDataControls {
	return "google_managed_project_data_controls"
}
func (c BetaGrantRequiredErrorCode) Default() BetaGrantRequiredErrorCode { return "grant_required" }
func (c Grep) Default() Grep                                             { return "grep" }
func (c BetaHeartbeatPreconditionFailedErrorCode) Default() BetaHeartbeatPreconditionFailedErrorCode {
	return "heartbeat_precondition_failed"
}
func (c High) Default() High       { return "high" }
func (c HoldKey) Default() HoldKey { return "hold_key" }
func (c Hover) Default() Hover     { return "hover" }
func (c BetaHumanReviewNotAvailableErrorCode) Default() BetaHumanReviewNotAvailableErrorCode {
	return "human_review_not_available"
}
func (c BetaHumanReviewOnWithExternalStorageErrorCode) Default() BetaHumanReviewOnWithExternalStorageErrorCode {
	return "human_review_on_with_external_storage"
}
func (c IAMUserActor) Default() IAMUserActor { return "iam_user_actor" }
func (c Image) Default() Image               { return "image" }
func (c ImageDimensionsTooLargeErrorCode) Default() ImageDimensionsTooLargeErrorCode {
	return "image_dimensions_too_large"
}
func (c ImageDimensionsTooLargeError) Default() ImageDimensionsTooLargeError {
	return "image_dimensions_too_large_error"
}
func (c InProgress) Default() InProgress                     { return "in_progress" }
func (c Include) Default() Include                           { return "include" }
func (c IncompleteMCPToolUse) Default() IncompleteMCPToolUse { return "incomplete_mcp_tool_use" }
func (c IncompleteServerToolUse) Default() IncompleteServerToolUse {
	return "incomplete_server_tool_use"
}
func (c IncompleteText) Default() IncompleteText         { return "incomplete_text" }
func (c IncompleteThinking) Default() IncompleteThinking { return "incomplete_thinking" }
func (c IncompleteToolUse) Default() IncompleteToolUse   { return "incomplete_tool_use" }
func (c InferenceGeoRequiredErrorCode) Default() InferenceGeoRequiredErrorCode {
	return "inference_geo_required"
}
func (c Inherited) Default() Inherited           { return "inherited" }
func (c Inline) Default() Inline                 { return "inline" }
func (c InputJSONDelta) Default() InputJSONDelta { return "input_json_delta" }
func (c InputTokens) Default() InputTokens       { return "input_tokens" }
func (c Insert) Default() Insert                 { return "insert" }
func (c Internal) Default() Internal             { return "internal" }
func (c InvalidAddress) Default() InvalidAddress { return "invalid_address" }
func (c BetaInvalidConfigTypeChangeErrorCode) Default() BetaInvalidConfigTypeChangeErrorCode {
	return "invalid_config_type_change"
}
func (c BetaInvalidMetadataErrorCode) Default() BetaInvalidMetadataErrorCode {
	return "invalid_metadata"
}
func (c InvalidRequestError) Default() InvalidRequestError { return "invalid_request_error" }
func (c BetaInvalidStorageARNErrorCode) Default() BetaInvalidStorageARNErrorCode {
	return "invalid_storage_arn"
}
func (c BetaInvalidTagValueErrorCode) Default() BetaInvalidTagValueErrorCode {
	return "invalid_tag_value"
}
func (c Invite) Default() Invite { return "invite" }
func (c InviteAlreadyExistsErrorCode) Default() InviteAlreadyExistsErrorCode {
	return "invite_already_exists"
}
func (c InviteDeleted) Default() InviteDeleted { return "invite_deleted" }
func (c IPAllowlist) Default() IPAllowlist     { return "ip_allowlist" }
func (c BetaIPAllowlistBusyErrorCode) Default() BetaIPAllowlistBusyErrorCode {
	return "ip_allowlist_busy"
}
func (c BetaIPAllowlistCannotRemoveLastRangeErrorCode) Default() BetaIPAllowlistCannotRemoveLastRangeErrorCode {
	return "ip_allowlist_cannot_remove_last_range"
}
func (c BetaIPAllowlistChangesDisabledErrorCode) Default() BetaIPAllowlistChangesDisabledErrorCode {
	return "ip_allowlist_changes_disabled"
}
func (c BetaIPAllowlistDuplicateRangeErrorCode) Default() BetaIPAllowlistDuplicateRangeErrorCode {
	return "ip_allowlist_duplicate_range"
}
func (c BetaIPAllowlistRangeTooBroadErrorCode) Default() BetaIPAllowlistRangeTooBroadErrorCode {
	return "ip_allowlist_range_too_broad"
}
func (c BetaIPAllowlistTooManyChangesErrorCode) Default() BetaIPAllowlistTooManyChangesErrorCode {
	return "ip_allowlist_too_many_changes"
}
func (c BetaIPAllowlistTooManyRangesErrorCode) Default() BetaIPAllowlistTooManyRangesErrorCode {
	return "ip_allowlist_too_many_ranges"
}
func (c BetaIPAllowlistVersionMismatchErrorCode) Default() BetaIPAllowlistVersionMismatchErrorCode {
	return "ip_allowlist_version_mismatch"
}
func (c BetaIPAllowlistWouldLockOutErrorCode) Default() BetaIPAllowlistWouldLockOutErrorCode {
	return "ip_allowlist_would_lock_out"
}
func (c BetaIPNotInAllowedRangeErrorCode) Default() BetaIPNotInAllowedRangeErrorCode {
	return "ip_not_in_allowed_range"
}
func (c JavascriptExec) Default() JavascriptExec { return "javascript_exec" }
func (c JSONSchema) Default() JSONSchema         { return "json_schema" }
func (c Key) Default() Key                       { return "key" }
func (c KeyProfileMismatchErrorCode) Default() KeyProfileMismatchErrorCode {
	return "key_profile_mismatch"
}
func (c LeftClick) Default() LeftClick         { return "left_click" }
func (c LeftClickDrag) Default() LeftClickDrag { return "left_click_drag" }
func (c LeftMouseDown) Default() LeftMouseDown { return "left_mouse_down" }
func (c LeftMouseUp) Default() LeftMouseUp     { return "left_mouse_up" }
func (c BetaLegalAttestationRequiredErrorCode) Default() BetaLegalAttestationRequiredErrorCode {
	return "legal_attestation_required"
}
func (c Limit) Default() Limit     { return "limit" }
func (c Limited) Default() Limited { return "limited" }
func (c LinkedBillingRequiredErrorCode) Default() LinkedBillingRequiredErrorCode {
	return "linked_billing_required"
}
func (c LinkedOrganizationBillingUnavailableErrorCode) Default() LinkedOrganizationBillingUnavailableErrorCode {
	return "linked_organization_billing_unavailable"
}
func (c LinkedOrganizationSpendLimitReachedErrorCode) Default() LinkedOrganizationSpendLimitReachedErrorCode {
	return "linked_organization_spend_limit_reached"
}
func (c List) Default() List                                 { return "list" }
func (c ListTabs) Default() ListTabs                         { return "list_tabs" }
func (c ListedAddressesOnly) Default() ListedAddressesOnly   { return "listed_addresses_only" }
func (c Low) Default() Low                                   { return "low" }
func (c Managed) Default() Managed                           { return "managed" }
func (c Manual) Default() Manual                             { return "manual" }
func (c Max) Default() Max                                   { return "max" }
func (c MaxTokens) Default() MaxTokens                       { return "max_tokens" }
func (c MaxWorkflowRunsError) Default() MaxWorkflowRunsError { return "max_workflow_runs_error" }
func (c MCPAuthenticationFailedError) Default() MCPAuthenticationFailedError {
	return "mcp_authentication_failed_error"
}
func (c MCPConnectionFailedError) Default() MCPConnectionFailedError {
	return "mcp_connection_failed_error"
}
func (c MCPEgressBlockedError) Default() MCPEgressBlockedError { return "mcp_egress_blocked_error" }
func (c MCPOAuth) Default() MCPOAuth                           { return "mcp_oauth" }
func (c BetaMCPServerNameInvalidErrorCode) Default() BetaMCPServerNameInvalidErrorCode {
	return "mcp_server_name_invalid"
}
func (c MCPToolListing) Default() MCPToolListing           { return "mcp_tool_listing" }
func (c MCPToolReference) Default() MCPToolReference       { return "mcp_tool_reference" }
func (c MCPToolResult) Default() MCPToolResult             { return "mcp_tool_result" }
func (c MCPToolUse) Default() MCPToolUse                   { return "mcp_tool_use" }
func (c MCPToolset) Default() MCPToolset                   { return "mcp_toolset" }
func (c MCPToolsetReference) Default() MCPToolsetReference { return "mcp_toolset_reference" }
func (c MediaDownloadFailedErrorCode) Default() MediaDownloadFailedErrorCode {
	return "media_download_failed"
}
func (c MediaDownloadFailedError) Default() MediaDownloadFailedError {
	return "media_download_failed_error"
}
func (c MediaProcessingFailedErrorCode) Default() MediaProcessingFailedErrorCode {
	return "media_processing_failed"
}
func (c MediaProcessingFailedError) Default() MediaProcessingFailedError {
	return "media_processing_failed_error"
}
func (c MediaRejectedError) Default() MediaRejectedError { return "media_rejected_error" }
func (c Medium) Default() Medium                         { return "medium" }
func (c Memory) Default() Memory                         { return "memory" }
func (c Memory20250818) Default() Memory20250818         { return "memory_20250818" }
func (c MemoryDeleted) Default() MemoryDeleted           { return "memory_deleted" }
func (c MemoryPathConflictError) Default() MemoryPathConflictError {
	return "memory_path_conflict_error"
}
func (c MemoryPreconditionFailedError) Default() MemoryPreconditionFailedError {
	return "memory_precondition_failed_error"
}
func (c MemoryPrefix) Default() MemoryPrefix { return "memory_prefix" }
func (c MemoryStore) Default() MemoryStore   { return "memory_store" }
func (c MemoryStoreArchivedError) Default() MemoryStoreArchivedError {
	return "memory_store_archived_error"
}
func (c MemoryStoreDeletedResponseType) Default() MemoryStoreDeletedResponseType {
	return "memory_store_deleted"
}
func (c MemoryStoreArchived) Default() MemoryStoreArchived     { return "memory_store.archived" }
func (c MemoryStoreCreated) Default() MemoryStoreCreated       { return "memory_store.created" }
func (c MemoryStoreDeleted) Default() MemoryStoreDeleted       { return "memory_store.deleted" }
func (c MemoryToolset20261030) Default() MemoryToolset20261030 { return "memory_toolset_20261030" }
func (c MemoryVersion) Default() MemoryVersion                 { return "memory_version" }
func (c MentionOnly) Default() MentionOnly                     { return "mention_only" }
func (c Message) Default() Message                             { return "message" }
func (c MessageBatch) Default() MessageBatch                   { return "message_batch" }
func (c MessageBatchDeleted) Default() MessageBatchDeleted     { return "message_batch_deleted" }
func (c MessageDelta) Default() MessageDelta                   { return "message_delta" }
func (c MessageStart) Default() MessageStart                   { return "message_start" }
func (c MessageStop) Default() MessageStop                     { return "message_stop" }
func (c MessagesChanged) Default() MessagesChanged             { return "messages_changed" }
func (c MiddleClick) Default() MiddleClick                     { return "middle_click" }
func (c Model) Default() Model                                 { return "model" }
func (c ModelChanged) Default() ModelChanged                   { return "model_changed" }
func (c ModelContextWindowExceeded) Default() ModelContextWindowExceeded {
	return "model_context_window_exceeded"
}
func (c ModelGroup) Default() ModelGroup                       { return "model_group" }
func (c ModelOverloadedError) Default() ModelOverloadedError   { return "model_overloaded_error" }
func (c ModelRateLimitedError) Default() ModelRateLimitedError { return "model_rate_limited_error" }
func (c ModelRequestFailedError) Default() ModelRequestFailedError {
	return "model_request_failed_error"
}
func (c MountPathConflictError) Default() MountPathConflictError { return "mount_path_conflict_error" }
func (c MouseMove) Default() MouseMove                           { return "mouse_move" }
func (c Multiagent20261001) Default() Multiagent20261001         { return "multiagent_20261001" }
func (c Navigate) Default() Navigate                             { return "navigate" }
func (c NewTab) Default() NewTab                                 { return "new_tab" }
func (c None) Default() None                                     { return "none" }
func (c NotApplied) Default() NotApplied                         { return "not_applied" }
func (c NotCaptured) Default() NotCaptured                       { return "not_captured" }
func (c NotConfigured) Default() NotConfigured                   { return "not_configured" }
func (c NotFoundError) Default() NotFoundError                   { return "not_found_error" }
func (c OAuth2AuthorizationCode) Default() OAuth2AuthorizationCode {
	return "oauth2_authorization_code"
}
func (c OAuth2ClientCredentials) Default() OAuth2ClientCredentials {
	return "oauth2_client_credentials"
}
func (c OAuth2JWTBearer) Default() OAuth2JWTBearer { return "oauth2_jwt_bearer" }
func (c Object) Default() Object                   { return "object" }
func (c OIDC) Default() OIDC                       { return "oidc" }
func (c Only) Default() Only                       { return "only" }
func (c Open) Default() Open                       { return "open" }
func (c OrgAPIKeyLimitExceededErrorCode) Default() OrgAPIKeyLimitExceededErrorCode {
	return "org_api_key_limit_exceeded"
}
func (c OrgMemberLimitExceededErrorCode) Default() OrgMemberLimitExceededErrorCode {
	return "org_member_limit_exceeded"
}
func (c Organization) Default() Organization { return "organization" }
func (c OrganizationDisabledError) Default() OrganizationDisabledError {
	return "organization_disabled_error"
}
func (c BetaOrganizationLevelScopedAPIKeyRequiredErrorCode) Default() BetaOrganizationLevelScopedAPIKeyRequiredErrorCode {
	return "organization_level_scoped_api_key_required"
}
func (c BetaOrganizationMCPServersDisabledErrorCode) Default() BetaOrganizationMCPServersDisabledErrorCode {
	return "organization_mcp_servers_disabled"
}
func (c OrganizationMediaURLsDisabledErrorCode) Default() OrganizationMediaURLsDisabledErrorCode {
	return "organization_media_urls_disabled"
}
func (c OrganizationMember) Default() OrganizationMember { return "organization_member" }
func (c BetaOrganizationNotEligibleErrorCode) Default() BetaOrganizationNotEligibleErrorCode {
	return "organization_not_eligible"
}
func (c BetaOrganizationNotEnrolledInBetaErrorCode) Default() BetaOrganizationNotEnrolledInBetaErrorCode {
	return "organization_not_enrolled_in_beta"
}
func (c OrganizationOnHoldErrorCode) Default() OrganizationOnHoldErrorCode {
	return "organization_on_hold"
}
func (c OrganizationService) Default() OrganizationService { return "organization_service" }
func (c OrganizationTypeNotSupportedErrorCode) Default() OrganizationTypeNotSupportedErrorCode {
	return "organization_type_not_supported"
}
func (c OrganizationURLFetchDisabledErrorCode) Default() OrganizationURLFetchDisabledErrorCode {
	return "organization_url_fetch_disabled"
}
func (c OutcomeEvaluation) Default() OutcomeEvaluation { return "outcome_evaluation" }
func (c OverloadedError) Default() OverloadedError     { return "overloaded_error" }
func (c PageLocation) Default() PageLocation           { return "page_location" }
func (c ParentOrganizationRequiredErrorCode) Default() ParentOrganizationRequiredErrorCode {
	return "parent_organization_required"
}
func (c PauseTurn) Default() PauseTurn                       { return "pause_turn" }
func (c Pending) Default() Pending                           { return "pending" }
func (c PendingConfiguration) Default() PendingConfiguration { return "pending_configuration" }
func (c PermissionError) Default() PermissionError           { return "permission_error" }
func (c PersonActor) Default() PersonActor                   { return "person_actor" }
func (c Plugin) Default() Plugin                             { return "plugin" }
func (c PluginDeleted) Default() PluginDeleted               { return "plugin_deleted" }
func (c PluginInstallationSetting) Default() PluginInstallationSetting {
	return "plugin_installation_setting"
}
func (c PluginInstallationSettingDeleted) Default() PluginInstallationSettingDeleted {
	return "plugin_installation_setting_deleted"
}
func (c BetaPluginLimitExceededErrorCode) Default() BetaPluginLimitExceededErrorCode {
	return "plugin_limit_exceeded"
}
func (c PluginMarketplace) Default() PluginMarketplace { return "plugin_marketplace" }
func (c PluginMarketplaceValidationReport) Default() PluginMarketplaceValidationReport {
	return "plugin_marketplace_validation_report"
}
func (c PluginNameTakenErrorCode) Default() PluginNameTakenErrorCode { return "plugin_name_taken" }
func (c BetaPluginNotAvailableErrorCode) Default() BetaPluginNotAvailableErrorCode {
	return "plugin_not_available"
}
func (c PluginShare) Default() PluginShare     { return "plugin_share" }
func (c PluginVersion) Default() PluginVersion { return "plugin_version" }
func (c Policy) Default() Policy               { return "policy" }
func (c PreviousMessageNotFound) Default() PreviousMessageNotFound {
	return "previous_message_not_found"
}
func (c ProgramError) Default() ProgramError       { return "program_error" }
func (c ProjectTagKey) Default() ProjectTagKey     { return "project_tag_key" }
func (c ProjectTagValue) Default() ProjectTagValue { return "project_tag_value" }
func (c ProjectTags) Default() ProjectTags         { return "project_tags" }
func (c BetaProviderNotAllowedErrorCode) Default() BetaProviderNotAllowedErrorCode {
	return "provider_not_allowed"
}
func (c RampLimitExceededErrorCode) Default() RampLimitExceededErrorCode {
	return "ramp_limit_exceeded"
}
func (c RateLimit) Default() RateLimit               { return "rate_limit" }
func (c RateLimitError) Default() RateLimitError     { return "rate_limit_error" }
func (c RBACGroup) Default() RBACGroup               { return "rbac_group" }
func (c RBACGroupDeleted) Default() RBACGroupDeleted { return "rbac_group_deleted" }
func (c RBACGroupGrantsOwnerAccessErrorCode) Default() RBACGroupGrantsOwnerAccessErrorCode {
	return "rbac_group_grants_owner_access"
}
func (c BetaRBACGroupManagedSettingsNotFoundErrorCode) Default() BetaRBACGroupManagedSettingsNotFoundErrorCode {
	return "rbac_group_managed_settings_not_found"
}
func (c RBACGroupMember) Default() RBACGroupMember               { return "rbac_group_member" }
func (c RBACGroupMemberDeleted) Default() RBACGroupMemberDeleted { return "rbac_group_member_deleted" }
func (c BetaRBACGroupNotFoundErrorCode) Default() BetaRBACGroupNotFoundErrorCode {
	return "rbac_group_not_found"
}
func (c BetaRBACGroupOrderLimitExceededErrorCode) Default() BetaRBACGroupOrderLimitExceededErrorCode {
	return "rbac_group_order_limit_exceeded"
}
func (c RBACGroupOwnerAccessUnconfirmedErrorCode) Default() RBACGroupOwnerAccessUnconfirmedErrorCode {
	return "rbac_group_owner_access_unconfirmed"
}
func (c RBACGroups) Default() RBACGroups                               { return "rbac_groups" }
func (c RBACRole) Default() RBACRole                                   { return "rbac_role" }
func (c RBACRoleNotFoundErrorCode) Default() RBACRoleNotFoundErrorCode { return "rbac_role_not_found" }
func (c RBACRolePermission) Default() RBACRolePermission               { return "rbac_role_permission" }
func (c Read) Default() Read                                           { return "read" }
func (c ReadConsole) Default() ReadConsole                             { return "read_console" }
func (c ReadNetwork) Default() ReadNetwork                             { return "read_network" }
func (c ReadPage) Default() ReadPage                                   { return "read_page" }
func (c Redacted) Default() Redacted                                   { return "redacted" }
func (c RedactedThinking) Default() RedactedThinking                   { return "redacted_thinking" }
func (c Redeemed) Default() Redeemed                                   { return "redeemed" }
func (c Redirect) Default() Redirect                                   { return "redirect" }
func (c Ref) Default() Ref                                             { return "ref" }
func (c Refusal) Default() Refusal                                     { return "refusal" }
func (c BetaRegionNotSupportedErrorCode) Default() BetaRegionNotSupportedErrorCode {
	return "region_not_supported"
}
func (c RegistrationPendingErrorCode) Default() RegistrationPendingErrorCode {
	return "registration_pending"
}
func (c BetaRemoteSessionsNotEnabledErrorCode) Default() BetaRemoteSessionsNotEnabledErrorCode {
	return "remote_sessions_not_enabled"
}
func (c Rename) Default() Rename { return "rename" }
func (c BetaReportPageTooLargeErrorCode) Default() BetaReportPageTooLargeErrorCode {
	return "report_page_too_large"
}
func (c RepositoryAuthenticationError) Default() RepositoryAuthenticationError {
	return "repository_authentication_error"
}
func (c RepositoryCheckoutError) Default() RepositoryCheckoutError {
	return "repository_checkout_error"
}
func (c RepositoryCloneError) Default() RepositoryCloneError { return "repository_clone_error" }
func (c RepositoryForbiddenError) Default() RepositoryForbiddenError {
	return "repository_forbidden_error"
}
func (c BetaRepositoryLimitExceededErrorCode) Default() BetaRepositoryLimitExceededErrorCode {
	return "repository_limit_exceeded"
}
func (c BetaRepositoryNotAvailableErrorCode) Default() BetaRepositoryNotAvailableErrorCode {
	return "repository_not_available"
}
func (c RepositoryNotFoundError) Default() RepositoryNotFoundError {
	return "repository_not_found_error"
}
func (c BetaRepositoryReadOnlyErrorCode) Default() BetaRepositoryReadOnlyErrorCode {
	return "repository_read_only"
}
func (c BetaRepositoryRenamedErrorCode) Default() BetaRepositoryRenamedErrorCode {
	return "repository_renamed"
}
func (c BetaRepositoryWritableErrorCode) Default() BetaRepositoryWritableErrorCode {
	return "repository_writable"
}
func (c RequestBodyEncodingInvalidErrorCode) Default() RequestBodyEncodingInvalidErrorCode {
	return "request_body_encoding_invalid"
}
func (c RequestBodyEncodingUnsupportedErrorCode) Default() RequestBodyEncodingUnsupportedErrorCode {
	return "request_body_encoding_unsupported"
}
func (c BetaRequestBodyTimeoutErrorCode) Default() BetaRequestBodyTimeoutErrorCode {
	return "request_body_timeout"
}
func (c RequestBodyTooLargeAfterDecodingErrorCode) Default() RequestBodyTooLargeAfterDecodingErrorCode {
	return "request_body_too_large_after_decoding"
}
func (c RequestJSONValuesLimitExceededErrorCode) Default() RequestJSONValuesLimitExceededErrorCode {
	return "request_json_values_limit_exceeded"
}
func (c RequiresAction) Default() RequiresAction { return "requires_action" }
func (c Restrict) Default() Restrict             { return "restrict" }
func (c Restriction) Default() Restriction       { return "restriction" }
func (c BetaResumptionRequestChangedErrorCode) Default() BetaResumptionRequestChangedErrorCode {
	return "resumption_request_changed"
}
func (c BetaResumptionTokenCheckUnavailableErrorCode) Default() BetaResumptionTokenCheckUnavailableErrorCode {
	return "resumption_token_check_unavailable"
}
func (c BetaResumptionTokenInvalidErrorCode) Default() BetaResumptionTokenInvalidErrorCode {
	return "resumption_token_invalid"
}
func (c BetaResumptionTokenRequiredErrorCode) Default() BetaResumptionTokenRequiredErrorCode {
	return "resumption_token_required"
}
func (c BetaResumptionTokenUnusableErrorCode) Default() BetaResumptionTokenUnusableErrorCode {
	return "resumption_token_unusable"
}
func (c RetriesExhausted) Default() RetriesExhausted       { return "retries_exhausted" }
func (c Retrying) Default() Retrying                       { return "retrying" }
func (c RightClick) Default() RightClick                   { return "right_click" }
func (c RoleActor) Default() RoleActor                     { return "role_actor" }
func (c RootUserActor) Default() RootUserActor             { return "root_user_actor" }
func (c S3AccessDeniedError) Default() S3AccessDeniedError { return "s3_access_denied_error" }
func (c S3CopyError) Default() S3CopyError                 { return "s3_copy_error" }
func (c S3Mount) Default() S3Mount                         { return "s3_mount" }
func (c S3MountError) Default() S3MountError               { return "s3_mount_error" }
func (c S3NotFoundError) Default() S3NotFoundError         { return "s3_not_found_error" }
func (c S3Object) Default() S3Object                       { return "s3_object" }
func (c SafeguardsReview) Default() SafeguardsReview       { return "safeguards_review" }
func (c SandboxEgressRestrictedErrorCode) Default() SandboxEgressRestrictedErrorCode {
	return "sandbox_egress_restricted"
}
func (c SandboxPath) Default() SandboxPath                   { return "sandbox_path" }
func (c ScanFailedErrorCode) Default() ScanFailedErrorCode   { return "scan_failed" }
func (c ScanPendingErrorCode) Default() ScanPendingErrorCode { return "scan_pending" }
func (c Schedule) Default() Schedule                         { return "schedule" }
func (c SchemaCompilationRateLimitExceededErrorCode) Default() SchemaCompilationRateLimitExceededErrorCode {
	return "schema_compilation_rate_limit_exceeded"
}
func (c SchemaEnforcementFailed) Default() SchemaEnforcementFailed {
	return "schema_enforcement_failed"
}
func (c ScopedAPIKeyActor) Default() ScopedAPIKeyActor       { return "scoped_api_key_actor" }
func (c Screenshot) Default() Screenshot                     { return "screenshot" }
func (c Scroll) Default() Scroll                             { return "scroll" }
func (c ScrollTo) Default() ScrollTo                         { return "scroll_to" }
func (c SearchResult) Default() SearchResult                 { return "search_result" }
func (c SearchResultLocation) Default() SearchResultLocation { return "search_result_location" }
func (c SeatTier) Default() SeatTier                         { return "seat_tier" }
func (c Self) Default() Self                                 { return "self" }
func (c SelfHosted) Default() SelfHosted                     { return "self_hosted" }
func (c SelfHostedResourcesUnsupportedError) Default() SelfHostedResourcesUnsupportedError {
	return "self_hosted_resources_unsupported_error"
}
func (c ServerTimeout) Default() ServerTimeout             { return "server_timeout" }
func (c ServerToolUse) Default() ServerToolUse             { return "server_tool_use" }
func (c ServiceAccount) Default() ServiceAccount           { return "service_account" }
func (c ServiceAccountActor) Default() ServiceAccountActor { return "service_account_actor" }
func (c ServiceAccountWorkspaceMember) Default() ServiceAccountWorkspaceMember {
	return "service_account_workspace_member"
}
func (c ServiceAccountWorkspaceMemberDeleted) Default() ServiceAccountWorkspaceMemberDeleted {
	return "service_account_workspace_member_deleted"
}
func (c Session) Default() Session           { return "session" }
func (c SessionActor) Default() SessionActor { return "session_actor" }
func (c SessionCreationRejectedError) Default() SessionCreationRejectedError {
	return "session_creation_rejected_error"
}
func (c SessionDeletedResponseType) Default() SessionDeletedResponseType { return "session_deleted" }
func (c SessionRateLimitedError) Default() SessionRateLimitedError {
	return "session_rate_limited_error"
}
func (c SessionResourceDeleted) Default() SessionResourceDeleted { return "session_resource_deleted" }
func (c SessionResourceNotFoundError) Default() SessionResourceNotFoundError {
	return "session_resource_not_found_error"
}
func (c SessionThread) Default() SessionThread               { return "session_thread" }
func (c SessionArchived) Default() SessionArchived           { return "session.archived" }
func (c SessionBudgetReached) Default() SessionBudgetReached { return "session.budget_reached" }
func (c SessionCreated) Default() SessionCreated             { return "session.created" }
func (c SessionDeleted) Default() SessionDeleted             { return "session.deleted" }
func (c SessionError) Default() SessionError                 { return "session.error" }
func (c SessionIdled) Default() SessionIdled                 { return "session.idled" }
func (c SessionOutcomeEvaluationEnded) Default() SessionOutcomeEvaluationEnded {
	return "session.outcome_evaluation_ended"
}
func (c SessionPending) Default() SessionPending               { return "session.pending" }
func (c SessionRequiresAction) Default() SessionRequiresAction { return "session.requires_action" }
func (c SessionRunning) Default() SessionRunning               { return "session.running" }
func (c SessionStatusIdle) Default() SessionStatusIdle         { return "session.status_idle" }
func (c SessionStatusIdled) Default() SessionStatusIdled       { return "session.status_idled" }
func (c SessionStatusRescheduled) Default() SessionStatusRescheduled {
	return "session.status_rescheduled"
}
func (c SessionStatusRunStarted) Default() SessionStatusRunStarted {
	return "session.status_run_started"
}
func (c SessionStatusRunning) Default() SessionStatusRunning { return "session.status_running" }
func (c SessionStatusTerminated) Default() SessionStatusTerminated {
	return "session.status_terminated"
}
func (c SessionThreadCreated) Default() SessionThreadCreated { return "session.thread_created" }
func (c SessionThreadIdled) Default() SessionThreadIdled     { return "session.thread_idled" }
func (c SessionThreadStatusIdle) Default() SessionThreadStatusIdle {
	return "session.thread_status_idle"
}
func (c SessionThreadStatusRescheduled) Default() SessionThreadStatusRescheduled {
	return "session.thread_status_rescheduled"
}
func (c SessionThreadStatusRunning) Default() SessionThreadStatusRunning {
	return "session.thread_status_running"
}
func (c SessionThreadStatusTerminated) Default() SessionThreadStatusTerminated {
	return "session.thread_status_terminated"
}
func (c SessionThreadTerminated) Default() SessionThreadTerminated {
	return "session.thread_terminated"
}
func (c SessionUpdated) Default() SessionUpdated { return "session.updated" }
func (c SessionUsage) Default() SessionUsage     { return "session.usage" }
func (c Sessions) Default() Sessions             { return "sessions" }
func (c BetaSettingsDocumentLimitExceededErrorCode) Default() BetaSettingsDocumentLimitExceededErrorCode {
	return "settings_document_limit_exceeded"
}
func (c BetaSettingsHistoryLimitExceededErrorCode) Default() BetaSettingsHistoryLimitExceededErrorCode {
	return "settings_history_limit_exceeded"
}
func (c SignatureDelta) Default() SignatureDelta                   { return "signature_delta" }
func (c Skill) Default() Skill                                     { return "skill" }
func (c SkillDeleted) Default() SkillDeleted                       { return "skill_deleted" }
func (c SkillNameTakenErrorCode) Default() SkillNameTakenErrorCode { return "skill_name_taken" }
func (c SkillNotFoundError) Default() SkillNotFoundError           { return "skill_not_found_error" }
func (c SkillReadBlockedUndecryptableErrorCode) Default() SkillReadBlockedUndecryptableErrorCode {
	return "skill_read_blocked_undecryptable"
}
func (c SkillVersion) Default() SkillVersion               { return "skill_version" }
func (c SkillVersionDeleted) Default() SkillVersionDeleted { return "skill_version_deleted" }
func (c Skills) Default() Skills                           { return "skills" }
func (c SlackChannel) Default() SlackChannel               { return "slack_channel" }
func (c SlackChannelDeleted) Default() SlackChannelDeleted { return "slack_channel_deleted" }
func (c BetaSlackChannelSetUpEnvironmentNotFoundErrorCode) Default() BetaSlackChannelSetUpEnvironmentNotFoundErrorCode {
	return "slack_channel_set_up_environment_not_found"
}
func (c BetaSlackChannelSetUpSettingsConflictErrorCode) Default() BetaSlackChannelSetUpSettingsConflictErrorCode {
	return "slack_channel_set_up_settings_conflict"
}
func (c BetaSlackChannelSetUpSettingsRefusedErrorCode) Default() BetaSlackChannelSetUpSettingsRefusedErrorCode {
	return "slack_channel_set_up_settings_refused"
}
func (c SlackDefault) Default() SlackDefault                   { return "slack_default" }
func (c SlackGridChannel) Default() SlackGridChannel           { return "slack_grid_channel" }
func (c SlackParentChannel) Default() SlackParentChannel       { return "slack_parent_channel" }
func (c SlackWorkspace) Default() SlackWorkspace               { return "slack_workspace" }
func (c SpanModelRequestEnd) Default() SpanModelRequestEnd     { return "span.model_request_end" }
func (c SpanModelRequestStart) Default() SpanModelRequestStart { return "span.model_request_start" }
func (c SpanOutcomeEvaluationEnd) Default() SpanOutcomeEvaluationEnd {
	return "span.outcome_evaluation_end"
}
func (c SpanOutcomeEvaluationOngoing) Default() SpanOutcomeEvaluationOngoing {
	return "span.outcome_evaluation_ongoing"
}
func (c SpanOutcomeEvaluationStart) Default() SpanOutcomeEvaluationStart {
	return "span.outcome_evaluation_start"
}
func (c SpendLimit) Default() SpendLimit               { return "spend_limit" }
func (c SpendLimitDeleted) Default() SpendLimitDeleted { return "spend_limit_deleted" }
func (c SpendLimitIncreaseRequest) Default() SpendLimitIncreaseRequest {
	return "spend_limit_increase_request"
}
func (c BetaSpendLimitsAdminAPIWritesNotEnabledErrorCode) Default() BetaSpendLimitsAdminAPIWritesNotEnabledErrorCode {
	return "spend_limits_admin_api_writes_not_enabled"
}
func (c StaticBearer) Default() StaticBearer { return "static_bearer" }
func (c StopSequence) Default() StopSequence { return "stop_sequence" }
func (c Stopped) Default() Stopped           { return "stopped" }
func (c BetaStorageAlreadyRegisteredErrorCode) Default() BetaStorageAlreadyRegisteredErrorCode {
	return "storage_already_registered"
}
func (c BetaStorageAttachLimitReachedErrorCode) Default() BetaStorageAttachLimitReachedErrorCode {
	return "storage_attach_limit_reached"
}
func (c StorageAttachedDuringArchiveErrorCode) Default() StorageAttachedDuringArchiveErrorCode {
	return "storage_attached_during_archive"
}
func (c BetaStorageCapacityReachedErrorCode) Default() BetaStorageCapacityReachedErrorCode {
	return "storage_capacity_reached"
}
func (c BetaStorageChangedConcurrentlyErrorCode) Default() BetaStorageChangedConcurrentlyErrorCode {
	return "storage_changed_concurrently"
}
func (c BetaStorageInUseErrorCode) Default() BetaStorageInUseErrorCode { return "storage_in_use" }
func (c BetaStorageNotApprovedErrorCode) Default() BetaStorageNotApprovedErrorCode {
	return "storage_not_approved"
}
func (c BetaStorageNotAttachableErrorCode) Default() BetaStorageNotAttachableErrorCode {
	return "storage_not_attachable"
}
func (c StorageNotReadyErrorCode) Default() StorageNotReadyErrorCode { return "storage_not_ready" }
func (c StorageProfileMismatchErrorCode) Default() StorageProfileMismatchErrorCode {
	return "storage_profile_mismatch"
}
func (c BetaStorageProfileStillRequiredErrorCode) Default() BetaStorageProfileStillRequiredErrorCode {
	return "storage_profile_still_required"
}
func (c StorageQuotaExceededErrorCode) Default() StorageQuotaExceededErrorCode {
	return "storage_quota_exceeded"
}
func (c BetaStorageVerificationFailedErrorCode) Default() BetaStorageVerificationFailedErrorCode {
	return "storage_verification_failed"
}
func (c StoredCopyUnavailable) Default() StoredCopyUnavailable { return "stored_copy_unavailable" }
func (c StrReplace) Default() StrReplace                       { return "str_replace" }
func (c StrReplaceBasedEditTool) Default() StrReplaceBasedEditTool {
	return "str_replace_based_edit_tool"
}
func (c StrReplaceEditor) Default() StrReplaceEditor                       { return "str_replace_editor" }
func (c Succeeded) Default() Succeeded                                     { return "succeeded" }
func (c Success) Default() Success                                         { return "success" }
func (c Summarize) Default() Summarize                                     { return "summarize" }
func (c Suspended) Default() Suspended                                     { return "suspended" }
func (c SustainedFailure) Default() SustainedFailure                       { return "sustained_failure" }
func (c SwitchTab) Default() SwitchTab                                     { return "switch_tab" }
func (c System) Default() System                                           { return "system" }
func (c SystemActor) Default() SystemActor                                 { return "system_actor" }
func (c SystemChanged) Default() SystemChanged                             { return "system_changed" }
func (c SystemMessage) Default() SystemMessage                             { return "system.message" }
func (c TabOpened) Default() TabOpened                                     { return "tab_opened" }
func (c BetaTagKeyArchivedErrorCode) Default() BetaTagKeyArchivedErrorCode { return "tag_key_archived" }
func (c BetaTagKeyNotListErrorCode) Default() BetaTagKeyNotListErrorCode   { return "tag_key_not_list" }
func (c BetaTagValueArchivedErrorCode) Default() BetaTagValueArchivedErrorCode {
	return "tag_value_archived"
}
func (c BetaTagValueNotOnListErrorCode) Default() BetaTagValueNotOnListErrorCode {
	return "tag_value_not_on_list"
}
func (c TelemetryDestination) Default() TelemetryDestination { return "telemetry_destination" }
func (c TelemetryDestinationDeleted) Default() TelemetryDestinationDeleted {
	return "telemetry_destination_deleted"
}
func (c TelemetryDestinationTest) Default() TelemetryDestinationTest {
	return "telemetry_destination_test"
}
func (c TelemetryDestinationWorkspace) Default() TelemetryDestinationWorkspace {
	return "telemetry_destination_workspace"
}
func (c TelemetryDestinationWorkspaceDeleted) Default() TelemetryDestinationWorkspaceDeleted {
	return "telemetry_destination_workspace_deleted"
}
func (c Terminal) Default() Terminal                     { return "terminal" }
func (c Text) Default() Text                             { return "text" }
func (c TextDelta) Default() TextDelta                   { return "text_delta" }
func (c TextEditor20241022) Default() TextEditor20241022 { return "text_editor_20241022" }
func (c TextEditor20250124) Default() TextEditor20250124 { return "text_editor_20250124" }
func (c TextEditor20250429) Default() TextEditor20250429 { return "text_editor_20250429" }
func (c TextEditor20250728) Default() TextEditor20250728 { return "text_editor_20250728" }
func (c TextEditorCodeExecutionCreateResult) Default() TextEditorCodeExecutionCreateResult {
	return "text_editor_code_execution_create_result"
}
func (c TextEditorCodeExecutionStrReplaceResult) Default() TextEditorCodeExecutionStrReplaceResult {
	return "text_editor_code_execution_str_replace_result"
}
func (c TextEditorCodeExecutionToolResult) Default() TextEditorCodeExecutionToolResult {
	return "text_editor_code_execution_tool_result"
}
func (c TextEditorCodeExecutionToolResultError) Default() TextEditorCodeExecutionToolResultError {
	return "text_editor_code_execution_tool_result_error"
}
func (c TextEditorCodeExecutionViewResult) Default() TextEditorCodeExecutionViewResult {
	return "text_editor_code_execution_view_result"
}
func (c TextPlain) Default() TextPlain             { return "text/plain" }
func (c Thinking) Default() Thinking               { return "thinking" }
func (c ThinkingDelta) Default() ThinkingDelta     { return "thinking_delta" }
func (c ThinkingDropped) Default() ThinkingDropped { return "thinking_dropped" }
func (c ThinkingMismatchAllowed) Default() ThinkingMismatchAllowed {
	return "thinking_mismatch_allowed"
}
func (c ThinkingTurns) Default() ThinkingTurns { return "thinking_turns" }
func (c Thread) Default() Thread               { return "thread" }
func (c ThreadAlreadyContinuedErrorCode) Default() ThreadAlreadyContinuedErrorCode {
	return "thread_already_continued"
}
func (c ThreadContinueInFlightErrorCode) Default() ThreadContinueInFlightErrorCode {
	return "thread_continue_in_flight"
}
func (c ThreadFingerprintMismatchErrorCode) Default() ThreadFingerprintMismatchErrorCode {
	return "thread_fingerprint_mismatch"
}
func (c ThreadLimitError) Default() ThreadLimitError               { return "thread_limit_error" }
func (c ThreadNotFoundErrorCode) Default() ThreadNotFoundErrorCode { return "thread_not_found" }
func (c ThreadUnsupportedRequestErrorCode) Default() ThreadUnsupportedRequestErrorCode {
	return "thread_unsupported_request"
}
func (c TimeoutError) Default() TimeoutError { return "timeout_error" }
func (c TokenCount) Default() TokenCount     { return "token_count" }
func (c Tokens) Default() Tokens             { return "tokens" }
func (c BetaTooManyConnectorRequestsErrorCode) Default() BetaTooManyConnectorRequestsErrorCode {
	return "too_many_connector_requests"
}
func (c BetaTooManyConnectorsErrorCode) Default() BetaTooManyConnectorsErrorCode {
	return "too_many_connectors"
}
func (c BetaTooManyListedTagValuesErrorCode) Default() BetaTooManyListedTagValuesErrorCode {
	return "too_many_listed_tag_values"
}
func (c BetaTooManyReportGroupsErrorCode) Default() BetaTooManyReportGroupsErrorCode {
	return "too_many_report_groups"
}
func (c BetaTooManyUnlistedTagValuesErrorCode) Default() BetaTooManyUnlistedTagValuesErrorCode {
	return "too_many_unlisted_tag_values"
}
func (c Tool) Default() Tool                                           { return "tool" }
func (c ToolAddition) Default() ToolAddition                           { return "tool_addition" }
func (c ToolDefinition) Default() ToolDefinition                       { return "tool_definition" }
func (c ToolNameConflictErrorCode) Default() ToolNameConflictErrorCode { return "tool_name_conflict" }
func (c ToolReference) Default() ToolReference                         { return "tool_reference" }
func (c ToolReferenceUnresolvedErrorCode) Default() ToolReferenceUnresolvedErrorCode {
	return "tool_reference_unresolved"
}
func (c ToolRemoval) Default() ToolRemoval                   { return "tool_removal" }
func (c ToolResult) Default() ToolResult                     { return "tool_result" }
func (c ToolSearchToolBm25) Default() ToolSearchToolBm25     { return "tool_search_tool_bm25" }
func (c ToolSearchToolRegex) Default() ToolSearchToolRegex   { return "tool_search_tool_regex" }
func (c ToolSearchToolResult) Default() ToolSearchToolResult { return "tool_search_tool_result" }
func (c ToolSearchToolResultError) Default() ToolSearchToolResultError {
	return "tool_search_tool_result_error"
}
func (c ToolSearchToolSearchResult) Default() ToolSearchToolSearchResult {
	return "tool_search_tool_search_result"
}
func (c ToolUse) Default() ToolUse { return "tool_use" }
func (c ToolUseLimitReachedError) Default() ToolUseLimitReachedError {
	return "tool_use_limit_reached_error"
}
func (c ToolUses) Default() ToolUses         { return "tool_uses" }
func (c ToolsChanged) Default() ToolsChanged { return "tools_changed" }
func (c BetaTranscriptsStorageRequiredErrorCode) Default() BetaTranscriptsStorageRequiredErrorCode {
	return "transcripts_storage_required"
}
func (c TripleClick) Default() TripleClick                               { return "triple_click" }
func (c Tunnel) Default() Tunnel                                         { return "tunnel" }
func (c TunnelCertificate) Default() TunnelCertificate                   { return "tunnel_certificate" }
func (c TunnelToken) Default() TunnelToken                               { return "tunnel_token" }
func (c Type) Default() Type                                             { return "type" }
func (c Unattached) Default() Unattached                                 { return "unattached" }
func (c Unavailable) Default() Unavailable                               { return "unavailable" }
func (c Unknown) Default() Unknown                                       { return "unknown" }
func (c UnknownError) Default() UnknownError                             { return "unknown_error" }
func (c BetaUnknownTagKeyErrorCode) Default() BetaUnknownTagKeyErrorCode { return "unknown_tag_key" }
func (c Unrestricted) Default() Unrestricted                             { return "unrestricted" }
func (c Unspecified) Default() Unspecified                               { return "unspecified" }
func (c UnsupportedCharsetErrorCode) Default() UnsupportedCharsetErrorCode {
	return "unsupported_charset"
}
func (c BetaUnsupportedRegionErrorCode) Default() BetaUnsupportedRegionErrorCode {
	return "unsupported_region"
}
func (c UpdateExisting) Default() UpdateExisting             { return "update_existing" }
func (c URL) Default() URL                                   { return "url" }
func (c UsageTier) Default() UsageTier                       { return "usage_tier" }
func (c User) Default() User                                 { return "user" }
func (c UserActor) Default() UserActor                       { return "user_actor" }
func (c UserDeleted) Default() UserDeleted                   { return "user_deleted" }
func (c UserProfile) Default() UserProfile                   { return "user_profile" }
func (c UserProfileActionURL) Default() UserProfileActionURL { return "user_profile_action_url" }
func (c UserProfileBillingNotAuthorizedErrorCode) Default() UserProfileBillingNotAuthorizedErrorCode {
	return "user_profile_billing_not_authorized"
}
func (c UserProfileClearedErrorCode) Default() UserProfileClearedErrorCode {
	return "user_profile_cleared"
}
func (c UserProfileDeleted) Default() UserProfileDeleted { return "user_profile_deleted" }
func (c UserProfileNotBillableErrorCode) Default() UserProfileNotBillableErrorCode {
	return "user_profile_not_billable"
}
func (c UserProfileNotFoundErrorCode) Default() UserProfileNotFoundErrorCode {
	return "user_profile_not_found"
}
func (c UserProfileRequiredErrorCode) Default() UserProfileRequiredErrorCode {
	return "user_profile_required"
}
func (c UserProfileEnforcementActionOpened) Default() UserProfileEnforcementActionOpened {
	return "user_profile.enforcement_action_opened"
}
func (c UserProfileEnforcementActionResolved) Default() UserProfileEnforcementActionResolved {
	return "user_profile.enforcement_action_resolved"
}
func (c UserProfileProgramStatusUpdated) Default() UserProfileProgramStatusUpdated {
	return "user_profile.program_status_updated"
}
func (c UserCustomToolResult) Default() UserCustomToolResult { return "user.custom_tool_result" }
func (c UserDefineOutcome) Default() UserDefineOutcome       { return "user.define_outcome" }
func (c UserInterrupt) Default() UserInterrupt               { return "user.interrupt" }
func (c UserMCPElicitationResponse) Default() UserMCPElicitationResponse {
	return "user.mcp_elicitation_response"
}
func (c UserMessage) Default() UserMessage                   { return "user.message" }
func (c UserToolConfirmation) Default() UserToolConfirmation { return "user.tool_confirmation" }
func (c UserToolResult) Default() UserToolResult             { return "user.tool_result" }
func (c Vault) Default() Vault                               { return "vault" }
func (c VaultArchivedError) Default() VaultArchivedError     { return "vault_archived_error" }
func (c VaultCredential) Default() VaultCredential           { return "vault_credential" }
func (c VaultCredentialDeletedResponseType) Default() VaultCredentialDeletedResponseType {
	return "vault_credential_deleted"
}
func (c VaultCredentialValidation) Default() VaultCredentialValidation {
	return "vault_credential_validation"
}
func (c VaultCredentialArchived) Default() VaultCredentialArchived {
	return "vault_credential.archived"
}
func (c VaultCredentialCreated) Default() VaultCredentialCreated { return "vault_credential.created" }
func (c VaultCredentialDeleted) Default() VaultCredentialDeleted { return "vault_credential.deleted" }
func (c VaultCredentialRefreshFailed) Default() VaultCredentialRefreshFailed {
	return "vault_credential.refresh_failed"
}
func (c VaultDeletedResponseType) Default() VaultDeletedResponseType { return "vault_deleted" }
func (c VaultNotFoundError) Default() VaultNotFoundError             { return "vault_not_found_error" }
func (c VaultArchived) Default() VaultArchived                       { return "vault.archived" }
func (c VaultCreated) Default() VaultCreated                         { return "vault.created" }
func (c VaultDeleted) Default() VaultDeleted                         { return "vault.deleted" }
func (c View) Default() View                                         { return "view" }
func (c Wait) Default() Wait                                         { return "wait" }
func (c Wait20261101) Default() Wait20261101                         { return "wait_20261101" }
func (c WebFetch) Default() WebFetch                                 { return "web_fetch" }
func (c WebFetch20250910) Default() WebFetch20250910                 { return "web_fetch_20250910" }
func (c WebFetch20260209) Default() WebFetch20260209                 { return "web_fetch_20260209" }
func (c WebFetch20260309) Default() WebFetch20260309                 { return "web_fetch_20260309" }
func (c WebFetch20260318) Default() WebFetch20260318                 { return "web_fetch_20260318" }
func (c WebFetchResult) Default() WebFetchResult                     { return "web_fetch_result" }
func (c WebFetchToolResult) Default() WebFetchToolResult             { return "web_fetch_tool_result" }
func (c WebFetchToolResultError) Default() WebFetchToolResultError {
	return "web_fetch_tool_result_error"
}
func (c WebSearch) Default() WebSearch                 { return "web_search" }
func (c WebSearch20250305) Default() WebSearch20250305 { return "web_search_20250305" }
func (c WebSearch20260209) Default() WebSearch20260209 { return "web_search_20260209" }
func (c WebSearch20260318) Default() WebSearch20260318 { return "web_search_20260318" }
func (c WebSearchResult) Default() WebSearchResult     { return "web_search_result" }
func (c WebSearchResultLocation) Default() WebSearchResultLocation {
	return "web_search_result_location"
}
func (c WebSearchToolResult) Default() WebSearchToolResult { return "web_search_tool_result" }
func (c WebSearchToolResultError) Default() WebSearchToolResultError {
	return "web_search_tool_result_error"
}
func (c WebhookEndpointDeleted) Default() WebhookEndpointDeleted { return "webhook_endpoint_deleted" }
func (c Withdrawn) Default() Withdrawn                           { return "withdrawn" }
func (c Work) Default() Work                                     { return "work" }
func (c WorkHeartbeat) Default() WorkHeartbeat                   { return "work_heartbeat" }
func (c WorkQueueStats) Default() WorkQueueStats                 { return "work_queue_stats" }
func (c WorkflowRunCreated) Default() WorkflowRunCreated         { return "workflow_run.created" }
func (c WorkflowRunError) Default() WorkflowRunError             { return "workflow_run.error" }
func (c WorkflowRunPhaseEnded) Default() WorkflowRunPhaseEnded   { return "workflow_run.phase_ended" }
func (c WorkflowRunPhaseStarted) Default() WorkflowRunPhaseStarted {
	return "workflow_run.phase_started"
}
func (c WorkflowRunStatusEnded) Default() WorkflowRunStatusEnded { return "workflow_run.status_ended" }
func (c WorkflowRunStatusIdle) Default() WorkflowRunStatusIdle   { return "workflow_run.status_idle" }
func (c WorkflowRunStatusRunning) Default() WorkflowRunStatusRunning {
	return "workflow_run.status_running"
}
func (c WorkingDirectoryError) Default() WorkingDirectoryError { return "working_directory_error" }
func (c Workspace) Default() Workspace                         { return "workspace" }
func (c WorkspaceAPIKeyLimitExceededErrorCode) Default() WorkspaceAPIKeyLimitExceededErrorCode {
	return "workspace_api_key_limit_exceeded"
}
func (c WorkspaceArchivedError) Default() WorkspaceArchivedError { return "workspace_archived_error" }
func (c BetaWorkspaceChangedConcurrentlyErrorCode) Default() BetaWorkspaceChangedConcurrentlyErrorCode {
	return "workspace_changed_concurrently"
}
func (c WorkspaceCreatedIncompleteErrorCode) Default() WorkspaceCreatedIncompleteErrorCode {
	return "workspace_created_incomplete"
}
func (c WorkspaceHumanReviewDisabledErrorCode) Default() WorkspaceHumanReviewDisabledErrorCode {
	return "workspace_human_review_disabled"
}
func (c WorkspaceMember) Default() WorkspaceMember               { return "workspace_member" }
func (c WorkspaceMemberDeleted) Default() WorkspaceMemberDeleted { return "workspace_member_deleted" }
func (c WorkspaceMemberLimitExceededErrorCode) Default() WorkspaceMemberLimitExceededErrorCode {
	return "workspace_member_limit_exceeded"
}
func (c WorkspacePolicyViolationErrorCode) Default() WorkspacePolicyViolationErrorCode {
	return "workspace_policy_violation"
}
func (c WorkspaceRateLimit) Default() WorkspaceRateLimit { return "workspace_rate_limit" }
func (c Write) Default() Write                           { return "write" }
func (c Xhigh) Default() Xhigh                           { return "xhigh" }
func (c Zoom) Default() Zoom                             { return "zoom" }

func (c AcademyEnrollment) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Accept) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Active) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Adaptive) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Advisor) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Advisor20260301) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c AdvisorMessage) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c AdvisorRedactedResult) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c AdvisorResult) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c AdvisorToolResult) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c AdvisorToolResultError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c Agent) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c AgentArchivedError) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c AgentToolset20260401) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c AgentWithOverrides) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c AgentArchived) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c AgentCreated) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c AgentCustomToolUse) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c AgentDeleted) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c AgentMCPElicitation) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c AgentMCPToolResult) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c AgentMCPToolUse) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c AgentMessage) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c AgentThinking) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c AgentThreadContextCompacted) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c AgentThreadMessageReceived) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c AgentThreadMessageSent) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c AgentToolResult) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c AgentToolUse) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c AgentUpdated) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c All) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c AllConnectors) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Allow) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c AlreadyMemberErrorCode) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c AlwaysAllow) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c AlwaysAsk) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c AlwaysAwake) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Amount) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Anthropic) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c AnthropicOIDC) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Any) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c AnyAddress) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c APIActor) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c APIError) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c APIKey) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c APIKeyRequesterUnconfirmedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaAPIKeyScopeMissingErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c ApplicationPDF) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c BetaApprovalRequiredErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Approximate) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Ask) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Assistant) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Attached) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c AuthenticationError) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c BetaAuthorizationCheckUnavailableErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c Auto) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c AutoApproval) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Automatic) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Available) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c AvailableOnOtherModel) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c AvailableToolsLimitExceededErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c AWS) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c AWSAgentcoreGateway) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c AWSRole) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c AWSSigV4) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Azure) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c BAAConfirmationRequiredErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c Ban) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c Base64) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Bash) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Bash20241022) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Bash20250124) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BashCodeExecutionOutput) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BashCodeExecutionResult) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BashCodeExecutionToolResult) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BashCodeExecutionToolResultError) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c Basic) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Batch) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Bearer) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c BetweenTools) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BillingError) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BillingPolicy) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Block) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c BetaBlockNotRecordedErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BetaBlockNotRemovedErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BodyParam) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Branch) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Browser) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c BrowserState) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BrowserToolset20260801) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c BudgetReached) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c BuiltIn) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Bundle) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c BetaBundleAttachmentNotSupportedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BundleCredential) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c BundleCredentialDeleted) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BundleDomain) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c BundleDomainDeleted) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BetaBundleLimitExceededErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaBundleOnCallErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BundlePlugins) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c BundleRepositories) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c BundleTargetDeleted) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c Caller) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Cancel) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Canceled) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c CannotInviteEmailsWithUnverifiedDomainsErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c CannotRemoveLastMemberErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaCannotSignOutManagedMemberErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaCannotSignOutMembershipAdminErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaCannotSignOutOwnerErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaCannotSignOutPrimaryOwnerErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaCannotSignOutPrivilegedMemberErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaCannotSignOutSelfErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ChangeOutcomeUnknownErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c ChannelOnly) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c CharLocation) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c CitationsDelta) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c ClaudeCodeKeyCreatorNotMemberErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClaudeCodeManagedSettingsConfiguration) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClaudeCodeRBACGroupDefaultManagedSettings) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClaudeCodeRBACGroupManagedSettings) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ClaudeCodeRBACGroupManagedSettingsDeleted) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClaudeCodeRBACGroupManagedSettingsSummary) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClaudeCodeVersionTooOldErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaClaudeTagCredentialsNotEnabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaClaudeTagWritesNotEnabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ClearThinking20251015) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c ClearToolUses20250919) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c ClientSecretBasic) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c ClientSecretPost) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c CloseTab) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Closed) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Cloud) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c CMEKContextUnavailableErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c BetaCMEKFeatureUnsupportedErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c CMEKKeyDisabledErrorCode) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c CMEKKeyNetworkBlockedErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c CMEKKeyUnreachableErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c CMEKNotApprovedErrorCode) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BetaCMEKNotRuledOutErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BetaCMEKOperationUnsupportedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c CodeExecution) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c CodeExecution20250522) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c CodeExecution20250825) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c CodeExecution20260120) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c CodeExecution20260521) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c CodeExecutionOutput) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c CodeExecutionResult) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c CodeExecutionToolResult) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c CodeExecutionToolResultError) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c Commit) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Compact20260112) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Compaction) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c CompactionBlockAmbiguousErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c CompactionBlockMisplacedErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c CompactionContentMismatchErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c CompactionDelta) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c CompactionIncompleteTurnErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c CompactionLimitReachedError) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c CompactionNothingToSummarizeErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c CompactionSignatureInvalidErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c CompactionTooManyToolReferencesErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c CompactionToolChangesMismatchErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c CompactionUnavailableErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Completed) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c ComplianceAPIInUseErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c BetaComplianceConfigurationRestrictedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ComplianceReviewCase) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c ComplianceReviewItem) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c ComplianceReviewNotice) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c ComplianceSettings) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c Computer) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Computer20241022) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Computer20250124) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Computer20251124) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c ComputerToolset20260801) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c ConcurrentMembershipChangeErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ConflictError) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Connector) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c BetaConnectorPreviouslyRemovedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ConnectorRBACRole) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c ConnectorRequest) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c BetaConnectorRequestApprovedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ConnectorRequestBlock) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c ConnectorRequestBlockDeleted) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BetaConnectorRequestDeniedErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c ConnectorRequestRequester) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c BetaConnectorRequiresSetupErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c ConnectorScope) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c ConnectorTool) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BetaConnectorUnavailableErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c ContainerUpload) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Content) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c ContentBlockDelta) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c ContentBlockLocation) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ContentBlockStart) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c ContentBlockStop) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c ContentDelta) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ContentSha256) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Continue) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c ContractSpendLimitReachedErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c Coordinate) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Coordinator) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Create) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c CreateMessage) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c CreateNew) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c BetaCredentialAlreadyExistsErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c BetaCredentialAuthRequiredErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaCredentialHostInUseErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaCredentialHostNotAllowedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaCredentialHostRestrictedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c CredentialHostUnreachableError) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BetaCredentialLimitExceededErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c BetaCredentialReadOnlyErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Cron) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c CursorPosition) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Custom) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Decision) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Decline) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Default) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Delete) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Deleted) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Deny) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c Deployment) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c DeploymentRun) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c DeploymentRunFailed) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c DeploymentRunStarted) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c DeploymentRunSucceeded) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c DeploymentArchived) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c DeploymentCreated) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c DeploymentDeleted) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c DeploymentPaused) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c DeploymentUnpaused) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c DeploymentUpdated) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c Direct) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c DirectoryConnector) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Disabled) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Discovery) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Document) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c DocumentTextLimitExceededErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c BetaDomainAlreadyExistsErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaDomainLimitExceededErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaDomainReadOnlyErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c DoubleClick) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c DownloadCompleted) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c DownloadFailed) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c DownloadStarted) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Draining) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Dream) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Edit) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c EligibilityList) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c BetaEligibilityListFileRetiredErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaEligibilityListNotFoundErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c EmailDomainNotAllowedErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Enabled) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c EncryptedCodeExecutionResult) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c EndTurn) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c EnforcedSpendLimitReachedErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c EnrollEndUser) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Enrolled) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c EnrollmentURL) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Environment) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c BetaEnvironmentArchivedErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c EnvironmentArchivedError) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c BetaEnvironmentCreateDisabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c EnvironmentDeletedResponseType) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaEnvironmentNotFoundErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c EnvironmentNotFoundError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BetaEnvironmentUpdateDisabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c EnvironmentVariable) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c EnvironmentArchived) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c EnvironmentCreated) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c EnvironmentDeleted) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c EnvironmentUpdated) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Ephemeral) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Error) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Errored) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Event) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c EventDelta) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c EventStart) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Except) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c Exclude) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Exhausted) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Expired) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c ExplicitURL) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c External) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c ExternalKey) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c ExternalKeyChangedErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c ExternalKeyDeleted) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c ExternalKeyInWorkspacePolicyErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaExternalKeyNotFoundErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaExternalKeyProviderMismatchErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ExternalKeyValidation) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c ExternalKeyValidationFailedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ExternalKeyValidationTimedOutErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ExternalKeyFailed) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c ExternalKeyRecovered) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c ExternalStorage) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c ExternalStorageDeleted) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c BetaExternalStorageInUseErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaExternalStorageInWorkspacePolicyErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaExternalStorageNotAvailableErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c ExternalStorageFailed) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c ExternalStorageRecovered) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Failed) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Failure) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Fallback) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c FallbackMessage) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c FederatedActor) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c FederationIssuer) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c FederationRule) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c FederationRuleWorkspace) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c FederationRuleWorkspaceDeleted) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c File) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c FileExpiredErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c FileNotDownloadableErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c FileNotFoundError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c FileUpload) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c Files) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c Find) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c FormInput) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c GCP) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c GCPIAP) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c BetaGCPProjectControlledByAnotherOrganizationErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaGCPProjectNotVerifiedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c GCPServiceAccountKey) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c GetPageText) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c GitHubRepository) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Glob) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c GoogleManagedDataControls) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c GoogleManagedProjectDataControls) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaGrantRequiredErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c Grep) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c BetaHeartbeatPreconditionFailedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c High) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c HoldKey) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Hover) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c BetaHumanReviewNotAvailableErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaHumanReviewOnWithExternalStorageErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c IAMUserActor) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Image) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c ImageDimensionsTooLargeErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c ImageDimensionsTooLargeError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c InProgress) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Include) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c IncompleteMCPToolUse) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c IncompleteServerToolUse) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c IncompleteText) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c IncompleteThinking) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c IncompleteToolUse) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c InferenceGeoRequiredErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c Inherited) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Inline) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c InputJSONDelta) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c InputTokens) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c Insert) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Internal) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c InvalidAddress) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c BetaInvalidConfigTypeChangeErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaInvalidMetadataErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c InvalidRequestError) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c BetaInvalidStorageARNErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c BetaInvalidTagValueErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c Invite) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c InviteAlreadyExistsErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c InviteDeleted) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c IPAllowlist) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c BetaIPAllowlistBusyErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BetaIPAllowlistCannotRemoveLastRangeErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaIPAllowlistChangesDisabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaIPAllowlistDuplicateRangeErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaIPAllowlistRangeTooBroadErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaIPAllowlistTooManyChangesErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaIPAllowlistTooManyRangesErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaIPAllowlistVersionMismatchErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaIPAllowlistWouldLockOutErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c BetaIPNotInAllowedRangeErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c JavascriptExec) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c JSONSchema) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Key) MarshalJSON() ([]byte, error)                                   { return marshalString(c) }
func (c KeyProfileMismatchErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c LeftClick) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c LeftClickDrag) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c LeftMouseDown) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c LeftMouseUp) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c BetaLegalAttestationRequiredErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Limit) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Limited) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c LinkedBillingRequiredErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c LinkedOrganizationBillingUnavailableErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c LinkedOrganizationSpendLimitReachedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c List) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c ListTabs) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ListedAddressesOnly) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Low) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c Managed) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Manual) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Max) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c MaxTokens) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c MaxWorkflowRunsError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c MCPAuthenticationFailedError) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c MCPConnectionFailedError) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c MCPEgressBlockedError) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c MCPOAuth) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c BetaMCPServerNameInvalidErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c MCPToolListing) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c MCPToolReference) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c MCPToolResult) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c MCPToolUse) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c MCPToolset) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c MCPToolsetReference) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c MediaDownloadFailedErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c MediaDownloadFailedError) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c MediaProcessingFailedErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c MediaProcessingFailedError) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c MediaRejectedError) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Medium) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Memory) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Memory20250818) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c MemoryDeleted) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c MemoryPathConflictError) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c MemoryPreconditionFailedError) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c MemoryPrefix) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c MemoryStore) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c MemoryStoreArchivedError) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c MemoryStoreDeletedResponseType) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c MemoryStoreArchived) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c MemoryStoreCreated) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c MemoryStoreDeleted) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c MemoryToolset20261030) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c MemoryVersion) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c MentionOnly) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Message) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c MessageBatch) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c MessageBatchDeleted) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c MessageDelta) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c MessageStart) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c MessageStop) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c MessagesChanged) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c MiddleClick) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c Model) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c ModelChanged) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c ModelContextWindowExceeded) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c ModelGroup) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c ModelOverloadedError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c ModelRateLimitedError) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c ModelRequestFailedError) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c MountPathConflictError) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c MouseMove) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Multiagent20261001) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Navigate) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c NewTab) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c None) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c NotApplied) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c NotCaptured) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c NotConfigured) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c NotFoundError) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c OAuth2AuthorizationCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c OAuth2ClientCredentials) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c OAuth2JWTBearer) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Object) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c OIDC) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Only) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Open) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c OrgAPIKeyLimitExceededErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c OrgMemberLimitExceededErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c Organization) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c OrganizationDisabledError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BetaOrganizationLevelScopedAPIKeyRequiredErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaOrganizationMCPServersDisabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c OrganizationMediaURLsDisabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c OrganizationMember) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c BetaOrganizationNotEligibleErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaOrganizationNotEnrolledInBetaErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c OrganizationOnHoldErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c OrganizationService) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c OrganizationTypeNotSupportedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c OrganizationURLFetchDisabledErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c OutcomeEvaluation) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c OverloadedError) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c PageLocation) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ParentOrganizationRequiredErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c PauseTurn) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Pending) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c PendingConfiguration) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c PermissionError) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c PersonActor) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Plugin) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c PluginDeleted) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c PluginInstallationSetting) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c PluginInstallationSettingDeleted) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaPluginLimitExceededErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c PluginMarketplace) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c PluginMarketplaceValidationReport) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c PluginNameTakenErrorCode) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BetaPluginNotAvailableErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c PluginShare) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c PluginVersion) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Policy) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c PreviousMessageNotFound) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c ProgramError) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ProjectTagKey) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c ProjectTagValue) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c ProjectTags) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c BetaProviderNotAllowedErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c RampLimitExceededErrorCode) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c RateLimit) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c RateLimitError) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c RBACGroup) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c RBACGroupDeleted) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c RBACGroupGrantsOwnerAccessErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaRBACGroupManagedSettingsNotFoundErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c RBACGroupMember) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c RBACGroupMemberDeleted) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BetaRBACGroupNotFoundErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaRBACGroupOrderLimitExceededErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c RBACGroupOwnerAccessUnconfirmedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c RBACGroups) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c RBACRole) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c RBACRoleNotFoundErrorCode) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c RBACRolePermission) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Read) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c ReadConsole) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c ReadNetwork) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c ReadPage) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Redacted) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c RedactedThinking) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c Redeemed) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Redirect) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Ref) MarshalJSON() ([]byte, error)                                   { return marshalString(c) }
func (c Refusal) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c BetaRegionNotSupportedErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c RegistrationPendingErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BetaRemoteSessionsNotEnabledErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Rename) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c BetaReportPageTooLargeErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c RepositoryAuthenticationError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c RepositoryCheckoutError) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c RepositoryCloneError) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c RepositoryForbiddenError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c BetaRepositoryLimitExceededErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c BetaRepositoryNotAvailableErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c RepositoryNotFoundError) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c BetaRepositoryReadOnlyErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c BetaRepositoryRenamedErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BetaRepositoryWritableErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c RequestBodyEncodingInvalidErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c RequestBodyEncodingUnsupportedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaRequestBodyTimeoutErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c RequestBodyTooLargeAfterDecodingErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c RequestJSONValuesLimitExceededErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c RequiresAction) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Restrict) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Restriction) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c BetaResumptionRequestChangedErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaResumptionTokenCheckUnavailableErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaResumptionTokenInvalidErrorCode) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c BetaResumptionTokenRequiredErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaResumptionTokenUnusableErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c RetriesExhausted) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c Retrying) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c RightClick) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c RoleActor) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c RootUserActor) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c S3AccessDeniedError) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c S3CopyError) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c S3Mount) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c S3MountError) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c S3NotFoundError) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c S3Object) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c SafeguardsReview) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c SandboxEgressRestrictedErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c SandboxPath) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ScanFailedErrorCode) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ScanPendingErrorCode) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Schedule) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c SchemaCompilationRateLimitExceededErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c SchemaEnforcementFailed) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c ScopedAPIKeyActor) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Screenshot) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Scroll) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c ScrollTo) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c SearchResult) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c SearchResultLocation) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SeatTier) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Self) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c SelfHosted) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c SelfHostedResourcesUnsupportedError) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c ServerTimeout) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c ServerToolUse) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c ServiceAccount) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c ServiceAccountActor) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ServiceAccountWorkspaceMember) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c ServiceAccountWorkspaceMemberDeleted) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Session) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c SessionActor) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c SessionCreationRejectedError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c SessionDeletedResponseType) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c SessionRateLimitedError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SessionResourceDeleted) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c SessionResourceNotFoundError) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c SessionThread) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c SessionArchived) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c SessionBudgetReached) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SessionCreated) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c SessionDeleted) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c SessionError) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c SessionIdled) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c SessionOutcomeEvaluationEnded) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c SessionPending) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c SessionRequiresAction) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c SessionRunning) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c SessionStatusIdle) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c SessionStatusIdled) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c SessionStatusRescheduled) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c SessionStatusRunStarted) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SessionStatusRunning) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SessionStatusTerminated) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SessionThreadCreated) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SessionThreadIdled) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c SessionThreadStatusIdle) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SessionThreadStatusRescheduled) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c SessionThreadStatusRunning) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c SessionThreadStatusTerminated) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c SessionThreadTerminated) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SessionUpdated) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c SessionUsage) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Sessions) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c BetaSettingsDocumentLimitExceededErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaSettingsHistoryLimitExceededErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c SignatureDelta) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c Skill) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c SkillDeleted) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c SkillNameTakenErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c SkillNotFoundError) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c SkillReadBlockedUndecryptableErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c SkillVersion) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c SkillVersionDeleted) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Skills) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c SlackChannel) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c SlackChannelDeleted) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaSlackChannelSetUpEnvironmentNotFoundErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaSlackChannelSetUpSettingsConflictErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaSlackChannelSetUpSettingsRefusedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c SlackDefault) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SlackGridChannel) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c SlackParentChannel) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c SlackWorkspace) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c SpanModelRequestEnd) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c SpanModelRequestStart) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c SpanOutcomeEvaluationEnd) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c SpanOutcomeEvaluationOngoing) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c SpanOutcomeEvaluationStart) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c SpendLimit) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c SpendLimitDeleted) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c SpendLimitIncreaseRequest) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c BetaSpendLimitsAdminAPIWritesNotEnabledErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c StaticBearer) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c StopSequence) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c Stopped) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c BetaStorageAlreadyRegisteredErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaStorageAttachLimitReachedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c StorageAttachedDuringArchiveErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaStorageCapacityReachedErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaStorageChangedConcurrentlyErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c BetaStorageInUseErrorCode) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c BetaStorageNotApprovedErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaStorageNotAttachableErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c StorageNotReadyErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c StorageProfileMismatchErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaStorageProfileStillRequiredErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c StorageQuotaExceededErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaStorageVerificationFailedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c StoredCopyUnavailable) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c StrReplace) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c StrReplaceBasedEditTool) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c StrReplaceEditor) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c Succeeded) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Success) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c Summarize) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Suspended) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c SustainedFailure) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c SwitchTab) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c System) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c SystemActor) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c SystemChanged) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c SystemMessage) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c TabOpened) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c BetaTagKeyArchivedErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c BetaTagKeyNotListErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c BetaTagValueArchivedErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BetaTagValueNotOnListErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c TelemetryDestination) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c TelemetryDestinationDeleted) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c TelemetryDestinationTest) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c TelemetryDestinationWorkspace) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c TelemetryDestinationWorkspaceDeleted) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Terminal) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Text) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c TextDelta) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c TextEditor20241022) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c TextEditor20250124) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c TextEditor20250429) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c TextEditor20250728) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c TextEditorCodeExecutionCreateResult) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c TextEditorCodeExecutionStrReplaceResult) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c TextEditorCodeExecutionToolResult) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c TextEditorCodeExecutionToolResultError) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c TextEditorCodeExecutionViewResult) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c TextPlain) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Thinking) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c ThinkingDelta) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c ThinkingDropped) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c ThinkingMismatchAllowed) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c ThinkingTurns) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c Thread) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c ThreadAlreadyContinuedErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c ThreadContinueInFlightErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c ThreadFingerprintMismatchErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c ThreadLimitError) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c ThreadNotFoundErrorCode) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c ThreadUnsupportedRequestErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c TimeoutError) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c TokenCount) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c Tokens) MarshalJSON() ([]byte, error)                                { return marshalString(c) }
func (c BetaTooManyConnectorRequestsErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c BetaTooManyConnectorsErrorCode) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c BetaTooManyListedTagValuesErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c BetaTooManyReportGroupsErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c BetaTooManyUnlistedTagValuesErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Tool) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c ToolAddition) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c ToolDefinition) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c ToolNameConflictErrorCode) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c ToolReference) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c ToolReferenceUnresolvedErrorCode) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c ToolRemoval) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c ToolResult) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c ToolSearchToolBm25) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c ToolSearchToolRegex) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c ToolSearchToolResult) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ToolSearchToolResultError) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c ToolSearchToolSearchResult) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c ToolUse) MarshalJSON() ([]byte, error)                               { return marshalString(c) }
func (c ToolUseLimitReachedError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c ToolUses) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c ToolsChanged) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c BetaTranscriptsStorageRequiredErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c TripleClick) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Tunnel) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c TunnelCertificate) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c TunnelToken) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Type) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c Unattached) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c Unavailable) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Unknown) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c UnknownError) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c BetaUnknownTagKeyErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c Unrestricted) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Unspecified) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c UnsupportedCharsetErrorCode) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c BetaUnsupportedRegionErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c UpdateExisting) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c URL) MarshalJSON() ([]byte, error)                            { return marshalString(c) }
func (c UsageTier) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c User) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c UserActor) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c UserDeleted) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c UserProfile) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c UserProfileActionURL) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c UserProfileBillingNotAuthorizedErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c UserProfileClearedErrorCode) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c UserProfileDeleted) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c UserProfileNotBillableErrorCode) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c UserProfileNotFoundErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c UserProfileRequiredErrorCode) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c UserProfileEnforcementActionOpened) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c UserProfileEnforcementActionResolved) MarshalJSON() ([]byte, error)  { return marshalString(c) }
func (c UserProfileProgramStatusUpdated) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c UserCustomToolResult) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c UserDefineOutcome) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c UserInterrupt) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c UserMCPElicitationResponse) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c UserMessage) MarshalJSON() ([]byte, error)                           { return marshalString(c) }
func (c UserToolConfirmation) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c UserToolResult) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c Vault) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c VaultArchivedError) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c VaultCredential) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c VaultCredentialDeletedResponseType) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c VaultCredentialValidation) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c VaultCredentialArchived) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c VaultCredentialCreated) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c VaultCredentialDeleted) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c VaultCredentialRefreshFailed) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c VaultDeletedResponseType) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c VaultNotFoundError) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c VaultArchived) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c VaultCreated) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c VaultDeleted) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c View) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c Wait) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c Wait20261101) MarshalJSON() ([]byte, error)                          { return marshalString(c) }
func (c WebFetch) MarshalJSON() ([]byte, error)                              { return marshalString(c) }
func (c WebFetch20250910) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c WebFetch20260209) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c WebFetch20260309) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c WebFetch20260318) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c WebFetchResult) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c WebFetchToolResult) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c WebFetchToolResultError) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c WebSearch) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c WebSearch20250305) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c WebSearch20260209) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c WebSearch20260318) MarshalJSON() ([]byte, error)                     { return marshalString(c) }
func (c WebSearchResult) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c WebSearchResultLocation) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c WebSearchToolResult) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c WebSearchToolResultError) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c WebhookEndpointDeleted) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Withdrawn) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c Work) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }
func (c WorkHeartbeat) MarshalJSON() ([]byte, error)                         { return marshalString(c) }
func (c WorkQueueStats) MarshalJSON() ([]byte, error)                        { return marshalString(c) }
func (c WorkflowRunCreated) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c WorkflowRunError) MarshalJSON() ([]byte, error)                      { return marshalString(c) }
func (c WorkflowRunPhaseEnded) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c WorkflowRunPhaseStarted) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c WorkflowRunStatusEnded) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c WorkflowRunStatusIdle) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c WorkflowRunStatusRunning) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c WorkingDirectoryError) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Workspace) MarshalJSON() ([]byte, error)                             { return marshalString(c) }
func (c WorkspaceAPIKeyLimitExceededErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c WorkspaceArchivedError) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c BetaWorkspaceChangedConcurrentlyErrorCode) MarshalJSON() ([]byte, error) {
	return marshalString(c)
}
func (c WorkspaceCreatedIncompleteErrorCode) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c WorkspaceHumanReviewDisabledErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c WorkspaceMember) MarshalJSON() ([]byte, error)                       { return marshalString(c) }
func (c WorkspaceMemberDeleted) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c WorkspaceMemberLimitExceededErrorCode) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c WorkspacePolicyViolationErrorCode) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c WorkspaceRateLimit) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Write) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Xhigh) MarshalJSON() ([]byte, error)                                 { return marshalString(c) }
func (c Zoom) MarshalJSON() ([]byte, error)                                  { return marshalString(c) }

func marshalString[T interface {
	~string
	Constant[T]
}](v T) ([]byte, error) {
	return shimjson.Marshal(paramutil.AddrOrDefault(v))
}
