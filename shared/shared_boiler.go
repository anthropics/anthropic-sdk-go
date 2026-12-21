package shared

import (
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
)

// Returns the unmodified JSON received from the API
func (r APIErrorObject) RawJSON() string { return r.JSON.raw }
func (r *APIErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (APIErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r AuthenticationErrorObject) RawJSON() string { return r.JSON.raw }
func (r *AuthenticationErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (AuthenticationErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r BillingErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BillingErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BillingErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r ClaudeCodeKeyCreatorNotMemberErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ClaudeCodeKeyCreatorNotMemberErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ClaudeCodeKeyCreatorNotMemberErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ClaudeCodeVersionTooOldErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ClaudeCodeVersionTooOldErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ClaudeCodeVersionTooOldErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CMEKContextUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CMEKContextUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CMEKContextUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CMEKKeyDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CMEKKeyDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CMEKKeyDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CMEKKeyNetworkBlockedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CMEKKeyNetworkBlockedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CMEKKeyNetworkBlockedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CMEKKeyUnreachableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CMEKKeyUnreachableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CMEKKeyUnreachableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CMEKNotApprovedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CMEKNotApprovedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CMEKNotApprovedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ContractSpendLimitReachedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ContractSpendLimitReachedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ContractSpendLimitReachedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r EnforcedSpendLimitReachedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *EnforcedSpendLimitReachedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (EnforcedSpendLimitReachedErrorDetails) ImplErrorDetailsUnion() {}

// anyErrorDetails is implemented by each variant of [ErrorDetailsUnion] to add
// type safety for the return type of [ErrorDetailsUnion.AsAny]
type anyErrorDetails interface {
	ImplErrorDetailsUnion()
}

// Use the following switch statement to find the correct variant
//
//	switch variant := ErrorDetailsUnion.AsAny().(type) {
//	case shared.AvailableToolsLimitExceededErrorDetails:
//	case shared.ClaudeCodeKeyCreatorNotMemberErrorDetails:
//	case shared.ClaudeCodeVersionTooOldErrorDetails:
//	case shared.CMEKKeyDisabledErrorDetails:
//	case shared.CMEKKeyNetworkBlockedErrorDetails:
//	case shared.CMEKNotApprovedErrorDetails:
//	case shared.CompactionBlockAmbiguousErrorDetails:
//	case shared.CompactionBlockMisplacedErrorDetails:
//	case shared.CompactionContentMismatchErrorDetails:
//	case shared.CompactionIncompleteTurnErrorDetails:
//	case shared.CompactionNothingToSummarizeErrorDetails:
//	case shared.CompactionSignatureInvalidErrorDetails:
//	case shared.CompactionTooManyToolReferencesErrorDetails:
//	case shared.CompactionToolChangesMismatchErrorDetails:
//	case shared.ImageDimensionsTooLargeErrorDetails:
//	case shared.InferenceGeoRequiredErrorDetails:
//	case shared.MediaDownloadFailedErrorDetails:
//	case shared.MediaProcessingFailedErrorDetails:
//	case shared.OrganizationOnHoldErrorDetails:
//	case shared.OrganizationURLFetchDisabledErrorDetails:
//	case shared.RequestBodyEncodingInvalidErrorDetails:
//	case shared.RequestBodyEncodingUnsupportedErrorDetails:
//	case shared.RequestJSONValuesLimitExceededErrorDetails:
//	case shared.ThreadAlreadyContinuedErrorDetails:
//	case shared.ThreadContinueInFlightErrorDetails:
//	case shared.ThreadFingerprintMismatchErrorDetails:
//	case shared.ThreadUnsupportedRequestErrorDetails:
//	case shared.ToolNameConflictErrorDetails:
//	case shared.ToolReferenceUnresolvedErrorDetails:
//	case shared.UserProfileRequiredErrorDetails:
//	case shared.LinkedOrganizationBillingUnavailableErrorDetails:
//	case shared.LinkedOrganizationSpendLimitReachedErrorDetails:
//	case shared.LinkedBillingRequiredErrorDetails:
//	case shared.OrganizationMediaURLsDisabledErrorDetails:
//	case shared.UserProfileBillingNotAuthorizedErrorDetails:
//	case shared.UserProfileNotBillableErrorDetails:
//	case shared.ThreadNotFoundErrorDetails:
//	case shared.SkillReadBlockedUndecryptableErrorDetails:
//	case shared.RequestBodyTooLargeAfterDecodingErrorDetails:
//	case shared.ContractSpendLimitReachedErrorDetails:
//	case shared.EnforcedSpendLimitReachedErrorDetails:
//	case shared.RampLimitExceededErrorDetails:
//	case shared.SchemaCompilationRateLimitExceededErrorDetails:
//	case shared.CMEKKeyUnreachableErrorDetails:
//	case shared.StorageNotReadyErrorDetails:
//	case shared.CompactionUnavailableErrorDetails:
//	case shared.DocumentTextLimitExceededErrorDetails:
//	case shared.WorkspaceHumanReviewDisabledErrorDetails:
//	case shared.StorageQuotaExceededErrorDetails:
//	case shared.FileNotDownloadableErrorDetails:
//	case shared.FileExpiredErrorDetails:
//	case shared.CMEKContextUnavailableErrorDetails:
//	case shared.OrgAPIKeyLimitExceededErrorDetails:
//	case shared.WorkspaceAPIKeyLimitExceededErrorDetails:
//	case shared.APIKeyRequesterUnconfirmedErrorDetails:
//	case shared.SandboxEgressRestrictedErrorDetails:
//	case shared.UserProfileNotFoundErrorDetails:
//	case shared.ExternalKeyInWorkspacePolicyErrorDetails:
//	case shared.AlreadyMemberErrorDetails:
//	case shared.CannotInviteEmailsWithUnverifiedDomainsErrorDetails:
//	case shared.EmailDomainNotAllowedErrorDetails:
//	case shared.InviteAlreadyExistsErrorDetails:
//	case shared.OrgMemberLimitExceededErrorDetails:
//	case shared.RBACGroupGrantsOwnerAccessErrorDetails:
//	case shared.RBACGroupOwnerAccessUnconfirmedErrorDetails:
//	case shared.CannotRemoveLastMemberErrorDetails:
//	case shared.ConcurrentMembershipChangeErrorDetails:
//	case shared.ExternalKeyValidationFailedErrorDetails:
//	case shared.ExternalKeyValidationTimedOutErrorDetails:
//	case shared.KeyProfileMismatchErrorDetails:
//	case shared.WorkspacePolicyViolationErrorDetails:
//	case shared.ExternalKeyChangedErrorDetails:
//	case shared.WorkspaceCreatedIncompleteErrorDetails:
//	case shared.BAAConfirmationRequiredErrorDetails:
//	case shared.StorageProfileMismatchErrorDetails:
//	case shared.UserProfileClearedErrorDetails:
//	case shared.ChangeOutcomeUnknownErrorDetails:
//	case shared.StorageAttachedDuringArchiveErrorDetails:
//	case shared.WorkspaceMemberLimitExceededErrorDetails:
//	case shared.ComplianceAPIInUseErrorDetails:
//	case shared.OrganizationTypeNotSupportedErrorDetails:
//	case shared.ParentOrganizationRequiredErrorDetails:
//	case shared.RBACRoleNotFoundErrorDetails:
//	case shared.UnsupportedCharsetErrorDetails:
//	case shared.PluginNameTakenErrorDetails:
//	case shared.SkillNameTakenErrorDetails:
//	case shared.RegistrationPendingErrorDetails:
//	case shared.ScanFailedErrorDetails:
//	case shared.ScanPendingErrorDetails:
//	case shared.BetaMCPServerNameInvalidErrorDetails:
//	case shared.BetaResumptionRequestChangedErrorDetails:
//	case shared.BetaResumptionTokenInvalidErrorDetails:
//	case shared.BetaResumptionTokenRequiredErrorDetails:
//	case shared.BetaResumptionTokenUnusableErrorDetails:
//	case shared.BetaOrganizationMCPServersDisabledErrorDetails:
//	case shared.BetaResumptionTokenCheckUnavailableErrorDetails:
//	case shared.BetaEnvironmentCreateDisabledErrorDetails:
//	case shared.BetaEnvironmentArchivedErrorDetails:
//	case shared.BetaInvalidConfigTypeChangeErrorDetails:
//	case shared.BetaEnvironmentUpdateDisabledErrorDetails:
//	case shared.BetaHeartbeatPreconditionFailedErrorDetails:
//	case shared.BetaInvalidMetadataErrorDetails:
//	case shared.BetaAuthorizationCheckUnavailableErrorDetails:
//	case shared.BetaEligibilityListNotFoundErrorDetails:
//	case shared.BetaEligibilityListFileRetiredErrorDetails:
//	case shared.BetaGrantRequiredErrorDetails:
//	case shared.BetaOrganizationNotEligibleErrorDetails:
//	case shared.BetaProviderNotAllowedErrorDetails:
//	case shared.BetaUnsupportedRegionErrorDetails:
//	case shared.BetaStorageAlreadyRegisteredErrorDetails:
//	case shared.BetaInvalidStorageARNErrorDetails:
//	case shared.BetaExternalStorageInUseErrorDetails:
//	case shared.BetaExternalStorageInWorkspacePolicyErrorDetails:
//	case shared.BetaStorageVerificationFailedErrorDetails:
//	case shared.BetaExternalKeyNotFoundErrorDetails:
//	case shared.BetaExternalKeyProviderMismatchErrorDetails:
//	case shared.BetaGCPProjectNotVerifiedErrorDetails:
//	case shared.BetaRegionNotSupportedErrorDetails:
//	case shared.BetaStorageNotApprovedErrorDetails:
//	case shared.BetaGCPProjectControlledByAnotherOrganizationErrorDetails:
//	case shared.BetaStorageInUseErrorDetails:
//	case shared.BetaCannotSignOutPrimaryOwnerErrorDetails:
//	case shared.BetaCannotSignOutSelfErrorDetails:
//	case shared.BetaOrganizationNotEnrolledInBetaErrorDetails:
//	case shared.BetaCannotSignOutManagedMemberErrorDetails:
//	case shared.BetaCannotSignOutMembershipAdminErrorDetails:
//	case shared.BetaCannotSignOutOwnerErrorDetails:
//	case shared.BetaCannotSignOutPrivilegedMemberErrorDetails:
//	case shared.BetaApprovalRequiredErrorDetails:
//	case shared.BetaExternalStorageNotAvailableErrorDetails:
//	case shared.BetaHumanReviewNotAvailableErrorDetails:
//	case shared.BetaHumanReviewOnWithExternalStorageErrorDetails:
//	case shared.BetaStorageCapacityReachedErrorDetails:
//	case shared.BetaStorageNotAttachableErrorDetails:
//	case shared.BetaTranscriptsStorageRequiredErrorDetails:
//	case shared.BetaStorageAttachLimitReachedErrorDetails:
//	case shared.BetaStorageProfileStillRequiredErrorDetails:
//	case shared.BetaStorageChangedConcurrentlyErrorDetails:
//	case shared.BetaWorkspaceChangedConcurrentlyErrorDetails:
//	case shared.BetaIPNotInAllowedRangeErrorDetails:
//	case shared.BetaIPAllowlistCannotRemoveLastRangeErrorDetails:
//	case shared.BetaIPAllowlistDuplicateRangeErrorDetails:
//	case shared.BetaIPAllowlistRangeTooBroadErrorDetails:
//	case shared.BetaIPAllowlistTooManyChangesErrorDetails:
//	case shared.BetaIPAllowlistTooManyRangesErrorDetails:
//	case shared.BetaIPAllowlistWouldLockOutErrorDetails:
//	case shared.BetaIPAllowlistChangesDisabledErrorDetails:
//	case shared.BetaIPAllowlistBusyErrorDetails:
//	case shared.BetaIPAllowlistVersionMismatchErrorDetails:
//	case shared.BetaReportPageTooLargeErrorDetails:
//	case shared.BetaTooManyReportGroupsErrorDetails:
//	case shared.BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails:
//	case shared.BetaTooManyConnectorsErrorDetails:
//	case shared.BetaTooManyConnectorRequestsErrorDetails:
//	case shared.BetaConnectorPreviouslyRemovedErrorDetails:
//	case shared.BetaConnectorRequestDeniedErrorDetails:
//	case shared.BetaConnectorRequiresSetupErrorDetails:
//	case shared.BetaConnectorUnavailableErrorDetails:
//	case shared.BetaLegalAttestationRequiredErrorDetails:
//	case shared.BetaBlockNotRemovedErrorDetails:
//	case shared.BetaConnectorRequestApprovedErrorDetails:
//	case shared.BetaBlockNotRecordedErrorDetails:
//	case shared.BetaTagKeyNotListErrorDetails:
//	case shared.BetaInvalidTagValueErrorDetails:
//	case shared.BetaTagKeyArchivedErrorDetails:
//	case shared.BetaTooManyListedTagValuesErrorDetails:
//	case shared.BetaTagValueArchivedErrorDetails:
//	case shared.BetaTagValueNotOnListErrorDetails:
//	case shared.BetaTooManyUnlistedTagValuesErrorDetails:
//	case shared.BetaUnknownTagKeyErrorDetails:
//	case shared.BetaRequestBodyTimeoutErrorDetails:
//	case shared.BetaSettingsDocumentLimitExceededErrorDetails:
//	case shared.BetaSettingsHistoryLimitExceededErrorDetails:
//	case shared.BetaCMEKFeatureUnsupportedErrorDetails:
//	case shared.BetaRBACGroupManagedSettingsNotFoundErrorDetails:
//	case shared.BetaRBACGroupOrderLimitExceededErrorDetails:
//	case shared.BetaRBACGroupNotFoundErrorDetails:
//	case shared.BetaSlackChannelSetUpSettingsRefusedErrorDetails:
//	case shared.BetaAPIKeyScopeMissingErrorDetails:
//	case shared.BetaClaudeTagWritesNotEnabledErrorDetails:
//	case shared.BetaComplianceConfigurationRestrictedErrorDetails:
//	case shared.BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails:
//	case shared.BetaEnvironmentNotFoundErrorDetails:
//	case shared.BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails:
//	case shared.BetaSlackChannelSetUpSettingsConflictErrorDetails:
//	case shared.BetaBundleLimitExceededErrorDetails:
//	case shared.BetaCMEKNotRuledOutErrorDetails:
//	case shared.BetaCMEKOperationUnsupportedErrorDetails:
//	case shared.BetaRemoteSessionsNotEnabledErrorDetails:
//	case shared.BetaBundleAttachmentNotSupportedErrorDetails:
//	case shared.BetaBundleOnCallErrorDetails:
//	case shared.BetaPluginLimitExceededErrorDetails:
//	case shared.BetaPluginNotAvailableErrorDetails:
//	case shared.BetaRepositoryLimitExceededErrorDetails:
//	case shared.BetaRepositoryNotAvailableErrorDetails:
//	case shared.BetaRepositoryReadOnlyErrorDetails:
//	case shared.BetaRepositoryRenamedErrorDetails:
//	case shared.BetaRepositoryWritableErrorDetails:
//	case shared.BetaCredentialAuthRequiredErrorDetails:
//	case shared.BetaCredentialHostNotAllowedErrorDetails:
//	case shared.BetaCredentialHostRestrictedErrorDetails:
//	case shared.BetaCredentialLimitExceededErrorDetails:
//	case shared.BetaCredentialAlreadyExistsErrorDetails:
//	case shared.BetaCredentialHostInUseErrorDetails:
//	case shared.BetaCredentialReadOnlyErrorDetails:
//	case shared.BetaClaudeTagCredentialsNotEnabledErrorDetails:
//	case shared.BetaDomainLimitExceededErrorDetails:
//	case shared.BetaDomainAlreadyExistsErrorDetails:
//	case shared.BetaDomainReadOnlyErrorDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ErrorDetailsUnion) AsAny() anyErrorDetails {
	switch u.ErrorCode {
	case "available_tools_limit_exceeded":
		return u.AsAvailableToolsLimitExceeded()
	case "claude_code_key_creator_not_member":
		return u.AsClaudeCodeKeyCreatorNotMember()
	case "claude_code_version_too_old":
		return u.AsClaudeCodeVersionTooOld()
	case "cmek_key_disabled":
		return u.AsCMEKKeyDisabled()
	case "cmek_key_network_blocked":
		return u.AsCMEKKeyNetworkBlocked()
	case "cmek_not_approved":
		return u.AsCMEKNotApproved()
	case "compaction_block_ambiguous":
		return u.AsCompactionBlockAmbiguous()
	case "compaction_block_misplaced":
		return u.AsCompactionBlockMisplaced()
	case "compaction_content_mismatch":
		return u.AsCompactionContentMismatch()
	case "compaction_incomplete_turn":
		return u.AsCompactionIncompleteTurn()
	case "compaction_nothing_to_summarize":
		return u.AsCompactionNothingToSummarize()
	case "compaction_signature_invalid":
		return u.AsCompactionSignatureInvalid()
	case "compaction_too_many_tool_references":
		return u.AsCompactionTooManyToolReferences()
	case "compaction_tool_changes_mismatch":
		return u.AsCompactionToolChangesMismatch()
	case "image_dimensions_too_large":
		return u.AsImageDimensionsTooLarge()
	case "inference_geo_required":
		return u.AsInferenceGeoRequired()
	case "media_download_failed":
		return u.AsMediaDownloadFailed()
	case "media_processing_failed":
		return u.AsMediaProcessingFailed()
	case "organization_on_hold":
		return u.AsOrganizationOnHold()
	case "organization_url_fetch_disabled":
		return u.AsOrganizationURLFetchDisabled()
	case "request_body_encoding_invalid":
		return u.AsRequestBodyEncodingInvalid()
	case "request_body_encoding_unsupported":
		return u.AsRequestBodyEncodingUnsupported()
	case "request_json_values_limit_exceeded":
		return u.AsRequestJSONValuesLimitExceeded()
	case "thread_already_continued":
		return u.AsThreadAlreadyContinued()
	case "thread_continue_in_flight":
		return u.AsThreadContinueInFlight()
	case "thread_fingerprint_mismatch":
		return u.AsThreadFingerprintMismatch()
	case "thread_unsupported_request":
		return u.AsThreadUnsupportedRequest()
	case "tool_name_conflict":
		return u.AsToolNameConflict()
	case "tool_reference_unresolved":
		return u.AsToolReferenceUnresolved()
	case "user_profile_required":
		return u.AsUserProfileRequired()
	case "linked_organization_billing_unavailable":
		return u.AsLinkedOrganizationBillingUnavailable()
	case "linked_organization_spend_limit_reached":
		return u.AsLinkedOrganizationSpendLimitReached()
	case "linked_billing_required":
		return u.AsLinkedBillingRequired()
	case "organization_media_urls_disabled":
		return u.AsOrganizationMediaURLsDisabled()
	case "user_profile_billing_not_authorized":
		return u.AsUserProfileBillingNotAuthorized()
	case "user_profile_not_billable":
		return u.AsUserProfileNotBillable()
	case "thread_not_found":
		return u.AsThreadNotFound()
	case "skill_read_blocked_undecryptable":
		return u.AsSkillReadBlockedUndecryptable()
	case "request_body_too_large_after_decoding":
		return u.AsRequestBodyTooLargeAfterDecoding()
	case "contract_spend_limit_reached":
		return u.AsContractSpendLimitReached()
	case "enforced_spend_limit_reached":
		return u.AsEnforcedSpendLimitReached()
	case "ramp_limit_exceeded":
		return u.AsRampLimitExceeded()
	case "schema_compilation_rate_limit_exceeded":
		return u.AsSchemaCompilationRateLimitExceeded()
	case "cmek_key_unreachable":
		return u.AsCMEKKeyUnreachable()
	case "storage_not_ready":
		return u.AsStorageNotReady()
	case "compaction_unavailable":
		return u.AsCompactionUnavailable()
	case "document_text_limit_exceeded":
		return u.AsDocumentTextLimitExceeded()
	case "workspace_human_review_disabled":
		return u.AsWorkspaceHumanReviewDisabled()
	case "storage_quota_exceeded":
		return u.AsStorageQuotaExceeded()
	case "file_not_downloadable":
		return u.AsFileNotDownloadable()
	case "file_expired":
		return u.AsFileExpired()
	case "cmek_context_unavailable":
		return u.AsCMEKContextUnavailable()
	case "org_api_key_limit_exceeded":
		return u.AsOrgAPIKeyLimitExceeded()
	case "workspace_api_key_limit_exceeded":
		return u.AsWorkspaceAPIKeyLimitExceeded()
	case "api_key_requester_unconfirmed":
		return u.AsAPIKeyRequesterUnconfirmed()
	case "sandbox_egress_restricted":
		return u.AsSandboxEgressRestricted()
	case "user_profile_not_found":
		return u.AsUserProfileNotFound()
	case "external_key_in_workspace_policy":
		return u.AsExternalKeyInWorkspacePolicy()
	case "already_member":
		return u.AsAlreadyMember()
	case "cannot_invite_emails_with_unverified_domains":
		return u.AsCannotInviteEmailsWithUnverifiedDomains()
	case "email_domain_not_allowed":
		return u.AsEmailDomainNotAllowed()
	case "invite_already_exists":
		return u.AsInviteAlreadyExists()
	case "org_member_limit_exceeded":
		return u.AsOrgMemberLimitExceeded()
	case "rbac_group_grants_owner_access":
		return u.AsRBACGroupGrantsOwnerAccess()
	case "rbac_group_owner_access_unconfirmed":
		return u.AsRBACGroupOwnerAccessUnconfirmed()
	case "cannot_remove_last_member":
		return u.AsCannotRemoveLastMember()
	case "concurrent_membership_change":
		return u.AsConcurrentMembershipChange()
	case "external_key_validation_failed":
		return u.AsExternalKeyValidationFailed()
	case "external_key_validation_timed_out":
		return u.AsExternalKeyValidationTimedOut()
	case "key_profile_mismatch":
		return u.AsKeyProfileMismatch()
	case "workspace_policy_violation":
		return u.AsWorkspacePolicyViolation()
	case "external_key_changed":
		return u.AsExternalKeyChanged()
	case "workspace_created_incomplete":
		return u.AsWorkspaceCreatedIncomplete()
	case "baa_confirmation_required":
		return u.AsBAAConfirmationRequired()
	case "storage_profile_mismatch":
		return u.AsStorageProfileMismatch()
	case "user_profile_cleared":
		return u.AsUserProfileCleared()
	case "change_outcome_unknown":
		return u.AsChangeOutcomeUnknown()
	case "storage_attached_during_archive":
		return u.AsStorageAttachedDuringArchive()
	case "workspace_member_limit_exceeded":
		return u.AsWorkspaceMemberLimitExceeded()
	case "compliance_api_in_use":
		return u.AsComplianceAPIInUse()
	case "organization_type_not_supported":
		return u.AsOrganizationTypeNotSupported()
	case "parent_organization_required":
		return u.AsParentOrganizationRequired()
	case "rbac_role_not_found":
		return u.AsRBACRoleNotFound()
	case "unsupported_charset":
		return u.AsUnsupportedCharset()
	case "plugin_name_taken":
		return u.AsPluginNameTaken()
	case "skill_name_taken":
		return u.AsSkillNameTaken()
	case "registration_pending":
		return u.AsRegistrationPending()
	case "scan_failed":
		return u.AsScanFailed()
	case "scan_pending":
		return u.AsScanPending()
	case "mcp_server_name_invalid":
		return u.AsMCPServerNameInvalid()
	case "resumption_request_changed":
		return u.AsResumptionRequestChanged()
	case "resumption_token_invalid":
		return u.AsResumptionTokenInvalid()
	case "resumption_token_required":
		return u.AsResumptionTokenRequired()
	case "resumption_token_unusable":
		return u.AsResumptionTokenUnusable()
	case "organization_mcp_servers_disabled":
		return u.AsOrganizationMCPServersDisabled()
	case "resumption_token_check_unavailable":
		return u.AsResumptionTokenCheckUnavailable()
	case "environment_create_disabled":
		return u.AsEnvironmentCreateDisabled()
	case "environment_archived":
		return u.AsEnvironmentArchived()
	case "invalid_config_type_change":
		return u.AsInvalidConfigTypeChange()
	case "environment_update_disabled":
		return u.AsEnvironmentUpdateDisabled()
	case "heartbeat_precondition_failed":
		return u.AsHeartbeatPreconditionFailed()
	case "invalid_metadata":
		return u.AsInvalidMetadata()
	case "authorization_check_unavailable":
		return u.AsAuthorizationCheckUnavailable()
	case "eligibility_list_not_found":
		return u.AsEligibilityListNotFound()
	case "eligibility_list_file_retired":
		return u.AsEligibilityListFileRetired()
	case "grant_required":
		return u.AsGrantRequired()
	case "organization_not_eligible":
		return u.AsOrganizationNotEligible()
	case "provider_not_allowed":
		return u.AsProviderNotAllowed()
	case "unsupported_region":
		return u.AsUnsupportedRegion()
	case "storage_already_registered":
		return u.AsStorageAlreadyRegistered()
	case "invalid_storage_arn":
		return u.AsInvalidStorageARN()
	case "external_storage_in_use":
		return u.AsExternalStorageInUse()
	case "external_storage_in_workspace_policy":
		return u.AsExternalStorageInWorkspacePolicy()
	case "storage_verification_failed":
		return u.AsStorageVerificationFailed()
	case "external_key_not_found":
		return u.AsExternalKeyNotFound()
	case "external_key_provider_mismatch":
		return u.AsExternalKeyProviderMismatch()
	case "gcp_project_not_verified":
		return u.AsGCPProjectNotVerified()
	case "region_not_supported":
		return u.AsRegionNotSupported()
	case "storage_not_approved":
		return u.AsStorageNotApproved()
	case "gcp_project_controlled_by_another_organization":
		return u.AsGCPProjectControlledByAnotherOrganization()
	case "storage_in_use":
		return u.AsStorageInUse()
	case "cannot_sign_out_primary_owner":
		return u.AsCannotSignOutPrimaryOwner()
	case "cannot_sign_out_self":
		return u.AsCannotSignOutSelf()
	case "organization_not_enrolled_in_beta":
		return u.AsOrganizationNotEnrolledInBeta()
	case "cannot_sign_out_managed_member":
		return u.AsCannotSignOutManagedMember()
	case "cannot_sign_out_membership_admin":
		return u.AsCannotSignOutMembershipAdmin()
	case "cannot_sign_out_owner":
		return u.AsCannotSignOutOwner()
	case "cannot_sign_out_privileged_member":
		return u.AsCannotSignOutPrivilegedMember()
	case "approval_required":
		return u.AsApprovalRequired()
	case "external_storage_not_available":
		return u.AsExternalStorageNotAvailable()
	case "human_review_not_available":
		return u.AsHumanReviewNotAvailable()
	case "human_review_on_with_external_storage":
		return u.AsHumanReviewOnWithExternalStorage()
	case "storage_capacity_reached":
		return u.AsStorageCapacityReached()
	case "storage_not_attachable":
		return u.AsStorageNotAttachable()
	case "transcripts_storage_required":
		return u.AsTranscriptsStorageRequired()
	case "storage_attach_limit_reached":
		return u.AsStorageAttachLimitReached()
	case "storage_profile_still_required":
		return u.AsStorageProfileStillRequired()
	case "storage_changed_concurrently":
		return u.AsStorageChangedConcurrently()
	case "workspace_changed_concurrently":
		return u.AsWorkspaceChangedConcurrently()
	case "ip_not_in_allowed_range":
		return u.AsIPNotInAllowedRange()
	case "ip_allowlist_cannot_remove_last_range":
		return u.AsIPAllowlistCannotRemoveLastRange()
	case "ip_allowlist_duplicate_range":
		return u.AsIPAllowlistDuplicateRange()
	case "ip_allowlist_range_too_broad":
		return u.AsIPAllowlistRangeTooBroad()
	case "ip_allowlist_too_many_changes":
		return u.AsIPAllowlistTooManyChanges()
	case "ip_allowlist_too_many_ranges":
		return u.AsIPAllowlistTooManyRanges()
	case "ip_allowlist_would_lock_out":
		return u.AsIPAllowlistWouldLockOut()
	case "ip_allowlist_changes_disabled":
		return u.AsIPAllowlistChangesDisabled()
	case "ip_allowlist_busy":
		return u.AsIPAllowlistBusy()
	case "ip_allowlist_version_mismatch":
		return u.AsIPAllowlistVersionMismatch()
	case "report_page_too_large":
		return u.AsReportPageTooLarge()
	case "too_many_report_groups":
		return u.AsTooManyReportGroups()
	case "spend_limits_admin_api_writes_not_enabled":
		return u.AsSpendLimitsAdminAPIWritesNotEnabled()
	case "too_many_connectors":
		return u.AsTooManyConnectors()
	case "too_many_connector_requests":
		return u.AsTooManyConnectorRequests()
	case "connector_previously_removed":
		return u.AsConnectorPreviouslyRemoved()
	case "connector_request_denied":
		return u.AsConnectorRequestDenied()
	case "connector_requires_setup":
		return u.AsConnectorRequiresSetup()
	case "connector_unavailable":
		return u.AsConnectorUnavailable()
	case "legal_attestation_required":
		return u.AsLegalAttestationRequired()
	case "block_not_removed":
		return u.AsBlockNotRemoved()
	case "connector_request_approved":
		return u.AsConnectorRequestApproved()
	case "block_not_recorded":
		return u.AsBlockNotRecorded()
	case "tag_key_not_list":
		return u.AsTagKeyNotList()
	case "invalid_tag_value":
		return u.AsInvalidTagValue()
	case "tag_key_archived":
		return u.AsTagKeyArchived()
	case "too_many_listed_tag_values":
		return u.AsTooManyListedTagValues()
	case "tag_value_archived":
		return u.AsTagValueArchived()
	case "tag_value_not_on_list":
		return u.AsTagValueNotOnList()
	case "too_many_unlisted_tag_values":
		return u.AsTooManyUnlistedTagValues()
	case "unknown_tag_key":
		return u.AsUnknownTagKey()
	case "request_body_timeout":
		return u.AsRequestBodyTimeout()
	case "settings_document_limit_exceeded":
		return u.AsSettingsDocumentLimitExceeded()
	case "settings_history_limit_exceeded":
		return u.AsSettingsHistoryLimitExceeded()
	case "cmek_feature_unsupported":
		return u.AsCMEKFeatureUnsupported()
	case "rbac_group_managed_settings_not_found":
		return u.AsRBACGroupManagedSettingsNotFound()
	case "rbac_group_order_limit_exceeded":
		return u.AsRBACGroupOrderLimitExceeded()
	case "rbac_group_not_found":
		return u.AsRBACGroupNotFound()
	case "slack_channel_set_up_settings_refused":
		return u.AsSlackChannelSetUpSettingsRefused()
	case "api_key_scope_missing":
		return u.AsAPIKeyScopeMissing()
	case "claude_tag_writes_not_enabled":
		return u.AsClaudeTagWritesNotEnabled()
	case "compliance_configuration_restricted":
		return u.AsComplianceConfigurationRestricted()
	case "organization_level_scoped_api_key_required":
		return u.AsOrganizationLevelScopedAPIKeyRequired()
	case "environment_not_found":
		return u.AsEnvironmentNotFound()
	case "slack_channel_set_up_environment_not_found":
		return u.AsSlackChannelSetUpEnvironmentNotFound()
	case "slack_channel_set_up_settings_conflict":
		return u.AsSlackChannelSetUpSettingsConflict()
	case "bundle_limit_exceeded":
		return u.AsBundleLimitExceeded()
	case "cmek_not_ruled_out":
		return u.AsCMEKNotRuledOut()
	case "cmek_operation_unsupported":
		return u.AsCMEKOperationUnsupported()
	case "remote_sessions_not_enabled":
		return u.AsRemoteSessionsNotEnabled()
	case "bundle_attachment_not_supported":
		return u.AsBundleAttachmentNotSupported()
	case "bundle_on_call":
		return u.AsBundleOnCall()
	case "plugin_limit_exceeded":
		return u.AsPluginLimitExceeded()
	case "plugin_not_available":
		return u.AsPluginNotAvailable()
	case "repository_limit_exceeded":
		return u.AsRepositoryLimitExceeded()
	case "repository_not_available":
		return u.AsRepositoryNotAvailable()
	case "repository_read_only":
		return u.AsRepositoryReadOnly()
	case "repository_renamed":
		return u.AsRepositoryRenamed()
	case "repository_writable":
		return u.AsRepositoryWritable()
	case "credential_auth_required":
		return u.AsCredentialAuthRequired()
	case "credential_host_not_allowed":
		return u.AsCredentialHostNotAllowed()
	case "credential_host_restricted":
		return u.AsCredentialHostRestricted()
	case "credential_limit_exceeded":
		return u.AsCredentialLimitExceeded()
	case "credential_already_exists":
		return u.AsCredentialAlreadyExists()
	case "credential_host_in_use":
		return u.AsCredentialHostInUse()
	case "credential_read_only":
		return u.AsCredentialReadOnly()
	case "claude_tag_credentials_not_enabled":
		return u.AsClaudeTagCredentialsNotEnabled()
	case "domain_limit_exceeded":
		return u.AsDomainLimitExceeded()
	case "domain_already_exists":
		return u.AsDomainAlreadyExists()
	case "domain_read_only":
		return u.AsDomainReadOnly()
	}
	return nil
}

func (u ErrorDetailsUnion) AsAvailableToolsLimitExceeded() (v AvailableToolsLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsClaudeCodeKeyCreatorNotMember() (v ClaudeCodeKeyCreatorNotMemberErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsClaudeCodeVersionTooOld() (v ClaudeCodeVersionTooOldErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKKeyDisabled() (v CMEKKeyDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKKeyNetworkBlocked() (v CMEKKeyNetworkBlockedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKNotApproved() (v CMEKNotApprovedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionBlockAmbiguous() (v CompactionBlockAmbiguousErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionBlockMisplaced() (v CompactionBlockMisplacedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionContentMismatch() (v CompactionContentMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionIncompleteTurn() (v CompactionIncompleteTurnErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionNothingToSummarize() (v CompactionNothingToSummarizeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionSignatureInvalid() (v CompactionSignatureInvalidErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionTooManyToolReferences() (v CompactionTooManyToolReferencesErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionToolChangesMismatch() (v CompactionToolChangesMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsImageDimensionsTooLarge() (v ImageDimensionsTooLargeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInferenceGeoRequired() (v InferenceGeoRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsMediaDownloadFailed() (v MediaDownloadFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsMediaProcessingFailed() (v MediaProcessingFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationOnHold() (v OrganizationOnHoldErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationURLFetchDisabled() (v OrganizationURLFetchDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRequestBodyEncodingInvalid() (v RequestBodyEncodingInvalidErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRequestBodyEncodingUnsupported() (v RequestBodyEncodingUnsupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRequestJSONValuesLimitExceeded() (v RequestJSONValuesLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsThreadAlreadyContinued() (v ThreadAlreadyContinuedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsThreadContinueInFlight() (v ThreadContinueInFlightErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsThreadFingerprintMismatch() (v ThreadFingerprintMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsThreadUnsupportedRequest() (v ThreadUnsupportedRequestErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsToolNameConflict() (v ToolNameConflictErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsToolReferenceUnresolved() (v ToolReferenceUnresolvedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUserProfileRequired() (v UserProfileRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsLinkedOrganizationBillingUnavailable() (v LinkedOrganizationBillingUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsLinkedOrganizationSpendLimitReached() (v LinkedOrganizationSpendLimitReachedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsLinkedBillingRequired() (v LinkedBillingRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationMediaURLsDisabled() (v OrganizationMediaURLsDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUserProfileBillingNotAuthorized() (v UserProfileBillingNotAuthorizedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUserProfileNotBillable() (v UserProfileNotBillableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsThreadNotFound() (v ThreadNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSkillReadBlockedUndecryptable() (v SkillReadBlockedUndecryptableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRequestBodyTooLargeAfterDecoding() (v RequestBodyTooLargeAfterDecodingErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsContractSpendLimitReached() (v ContractSpendLimitReachedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEnforcedSpendLimitReached() (v EnforcedSpendLimitReachedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRampLimitExceeded() (v RampLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSchemaCompilationRateLimitExceeded() (v SchemaCompilationRateLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKKeyUnreachable() (v CMEKKeyUnreachableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageNotReady() (v StorageNotReadyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCompactionUnavailable() (v CompactionUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsDocumentTextLimitExceeded() (v DocumentTextLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspaceHumanReviewDisabled() (v WorkspaceHumanReviewDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageQuotaExceeded() (v StorageQuotaExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsFileNotDownloadable() (v FileNotDownloadableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsFileExpired() (v FileExpiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKContextUnavailable() (v CMEKContextUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrgAPIKeyLimitExceeded() (v OrgAPIKeyLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspaceAPIKeyLimitExceeded() (v WorkspaceAPIKeyLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsAPIKeyRequesterUnconfirmed() (v APIKeyRequesterUnconfirmedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSandboxEgressRestricted() (v SandboxEgressRestrictedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUserProfileNotFound() (v UserProfileNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyInWorkspacePolicy() (v ExternalKeyInWorkspacePolicyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsAlreadyMember() (v AlreadyMemberErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotInviteEmailsWithUnverifiedDomains() (v CannotInviteEmailsWithUnverifiedDomainsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEmailDomainNotAllowed() (v EmailDomainNotAllowedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInviteAlreadyExists() (v InviteAlreadyExistsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrgMemberLimitExceeded() (v OrgMemberLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACGroupGrantsOwnerAccess() (v RBACGroupGrantsOwnerAccessErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACGroupOwnerAccessUnconfirmed() (v RBACGroupOwnerAccessUnconfirmedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotRemoveLastMember() (v CannotRemoveLastMemberErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConcurrentMembershipChange() (v ConcurrentMembershipChangeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyValidationFailed() (v ExternalKeyValidationFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyValidationTimedOut() (v ExternalKeyValidationTimedOutErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsKeyProfileMismatch() (v KeyProfileMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspacePolicyViolation() (v WorkspacePolicyViolationErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyChanged() (v ExternalKeyChangedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspaceCreatedIncomplete() (v WorkspaceCreatedIncompleteErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBAAConfirmationRequired() (v BAAConfirmationRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageProfileMismatch() (v StorageProfileMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUserProfileCleared() (v UserProfileClearedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsChangeOutcomeUnknown() (v ChangeOutcomeUnknownErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageAttachedDuringArchive() (v StorageAttachedDuringArchiveErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspaceMemberLimitExceeded() (v WorkspaceMemberLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsComplianceAPIInUse() (v ComplianceAPIInUseErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationTypeNotSupported() (v OrganizationTypeNotSupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsParentOrganizationRequired() (v ParentOrganizationRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACRoleNotFound() (v RBACRoleNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUnsupportedCharset() (v UnsupportedCharsetErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsPluginNameTaken() (v PluginNameTakenErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSkillNameTaken() (v SkillNameTakenErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRegistrationPending() (v RegistrationPendingErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsScanFailed() (v ScanFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsScanPending() (v ScanPendingErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsMCPServerNameInvalid() (v BetaMCPServerNameInvalidErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsResumptionRequestChanged() (v BetaResumptionRequestChangedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsResumptionTokenInvalid() (v BetaResumptionTokenInvalidErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsResumptionTokenRequired() (v BetaResumptionTokenRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsResumptionTokenUnusable() (v BetaResumptionTokenUnusableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationMCPServersDisabled() (v BetaOrganizationMCPServersDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsResumptionTokenCheckUnavailable() (v BetaResumptionTokenCheckUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEnvironmentCreateDisabled() (v BetaEnvironmentCreateDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEnvironmentArchived() (v BetaEnvironmentArchivedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInvalidConfigTypeChange() (v BetaInvalidConfigTypeChangeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEnvironmentUpdateDisabled() (v BetaEnvironmentUpdateDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsHeartbeatPreconditionFailed() (v BetaHeartbeatPreconditionFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInvalidMetadata() (v BetaInvalidMetadataErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsAuthorizationCheckUnavailable() (v BetaAuthorizationCheckUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEligibilityListNotFound() (v BetaEligibilityListNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEligibilityListFileRetired() (v BetaEligibilityListFileRetiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsGrantRequired() (v BetaGrantRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationNotEligible() (v BetaOrganizationNotEligibleErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsProviderNotAllowed() (v BetaProviderNotAllowedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUnsupportedRegion() (v BetaUnsupportedRegionErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageAlreadyRegistered() (v BetaStorageAlreadyRegisteredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInvalidStorageARN() (v BetaInvalidStorageARNErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalStorageInUse() (v BetaExternalStorageInUseErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalStorageInWorkspacePolicy() (v BetaExternalStorageInWorkspacePolicyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageVerificationFailed() (v BetaStorageVerificationFailedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyNotFound() (v BetaExternalKeyNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalKeyProviderMismatch() (v BetaExternalKeyProviderMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsGCPProjectNotVerified() (v BetaGCPProjectNotVerifiedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRegionNotSupported() (v BetaRegionNotSupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageNotApproved() (v BetaStorageNotApprovedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsGCPProjectControlledByAnotherOrganization() (v BetaGCPProjectControlledByAnotherOrganizationErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageInUse() (v BetaStorageInUseErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutPrimaryOwner() (v BetaCannotSignOutPrimaryOwnerErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutSelf() (v BetaCannotSignOutSelfErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationNotEnrolledInBeta() (v BetaOrganizationNotEnrolledInBetaErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutManagedMember() (v BetaCannotSignOutManagedMemberErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutMembershipAdmin() (v BetaCannotSignOutMembershipAdminErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutOwner() (v BetaCannotSignOutOwnerErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCannotSignOutPrivilegedMember() (v BetaCannotSignOutPrivilegedMemberErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsApprovalRequired() (v BetaApprovalRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsExternalStorageNotAvailable() (v BetaExternalStorageNotAvailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsHumanReviewNotAvailable() (v BetaHumanReviewNotAvailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsHumanReviewOnWithExternalStorage() (v BetaHumanReviewOnWithExternalStorageErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageCapacityReached() (v BetaStorageCapacityReachedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageNotAttachable() (v BetaStorageNotAttachableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTranscriptsStorageRequired() (v BetaTranscriptsStorageRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageAttachLimitReached() (v BetaStorageAttachLimitReachedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageProfileStillRequired() (v BetaStorageProfileStillRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsStorageChangedConcurrently() (v BetaStorageChangedConcurrentlyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsWorkspaceChangedConcurrently() (v BetaWorkspaceChangedConcurrentlyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPNotInAllowedRange() (v BetaIPNotInAllowedRangeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistCannotRemoveLastRange() (v BetaIPAllowlistCannotRemoveLastRangeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistDuplicateRange() (v BetaIPAllowlistDuplicateRangeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistRangeTooBroad() (v BetaIPAllowlistRangeTooBroadErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistTooManyChanges() (v BetaIPAllowlistTooManyChangesErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistTooManyRanges() (v BetaIPAllowlistTooManyRangesErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistWouldLockOut() (v BetaIPAllowlistWouldLockOutErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistChangesDisabled() (v BetaIPAllowlistChangesDisabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistBusy() (v BetaIPAllowlistBusyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsIPAllowlistVersionMismatch() (v BetaIPAllowlistVersionMismatchErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsReportPageTooLarge() (v BetaReportPageTooLargeErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTooManyReportGroups() (v BetaTooManyReportGroupsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSpendLimitsAdminAPIWritesNotEnabled() (v BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTooManyConnectors() (v BetaTooManyConnectorsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTooManyConnectorRequests() (v BetaTooManyConnectorRequestsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConnectorPreviouslyRemoved() (v BetaConnectorPreviouslyRemovedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConnectorRequestDenied() (v BetaConnectorRequestDeniedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConnectorRequiresSetup() (v BetaConnectorRequiresSetupErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConnectorUnavailable() (v BetaConnectorUnavailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsLegalAttestationRequired() (v BetaLegalAttestationRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBlockNotRemoved() (v BetaBlockNotRemovedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsConnectorRequestApproved() (v BetaConnectorRequestApprovedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBlockNotRecorded() (v BetaBlockNotRecordedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTagKeyNotList() (v BetaTagKeyNotListErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsInvalidTagValue() (v BetaInvalidTagValueErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTagKeyArchived() (v BetaTagKeyArchivedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTooManyListedTagValues() (v BetaTooManyListedTagValuesErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTagValueArchived() (v BetaTagValueArchivedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTagValueNotOnList() (v BetaTagValueNotOnListErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsTooManyUnlistedTagValues() (v BetaTooManyUnlistedTagValuesErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsUnknownTagKey() (v BetaUnknownTagKeyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRequestBodyTimeout() (v BetaRequestBodyTimeoutErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSettingsDocumentLimitExceeded() (v BetaSettingsDocumentLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSettingsHistoryLimitExceeded() (v BetaSettingsHistoryLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKFeatureUnsupported() (v BetaCMEKFeatureUnsupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACGroupManagedSettingsNotFound() (v BetaRBACGroupManagedSettingsNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACGroupOrderLimitExceeded() (v BetaRBACGroupOrderLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRBACGroupNotFound() (v BetaRBACGroupNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSlackChannelSetUpSettingsRefused() (v BetaSlackChannelSetUpSettingsRefusedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsAPIKeyScopeMissing() (v BetaAPIKeyScopeMissingErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsClaudeTagWritesNotEnabled() (v BetaClaudeTagWritesNotEnabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsComplianceConfigurationRestricted() (v BetaComplianceConfigurationRestrictedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsOrganizationLevelScopedAPIKeyRequired() (v BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsEnvironmentNotFound() (v BetaEnvironmentNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSlackChannelSetUpEnvironmentNotFound() (v BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsSlackChannelSetUpSettingsConflict() (v BetaSlackChannelSetUpSettingsConflictErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBundleLimitExceeded() (v BetaBundleLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKNotRuledOut() (v BetaCMEKNotRuledOutErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCMEKOperationUnsupported() (v BetaCMEKOperationUnsupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRemoteSessionsNotEnabled() (v BetaRemoteSessionsNotEnabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBundleAttachmentNotSupported() (v BetaBundleAttachmentNotSupportedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsBundleOnCall() (v BetaBundleOnCallErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsPluginLimitExceeded() (v BetaPluginLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsPluginNotAvailable() (v BetaPluginNotAvailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRepositoryLimitExceeded() (v BetaRepositoryLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRepositoryNotAvailable() (v BetaRepositoryNotAvailableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRepositoryReadOnly() (v BetaRepositoryReadOnlyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRepositoryRenamed() (v BetaRepositoryRenamedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsRepositoryWritable() (v BetaRepositoryWritableErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialAuthRequired() (v BetaCredentialAuthRequiredErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialHostNotAllowed() (v BetaCredentialHostNotAllowedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialHostRestricted() (v BetaCredentialHostRestrictedErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialLimitExceeded() (v BetaCredentialLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialAlreadyExists() (v BetaCredentialAlreadyExistsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialHostInUse() (v BetaCredentialHostInUseErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsCredentialReadOnly() (v BetaCredentialReadOnlyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsClaudeTagCredentialsNotEnabled() (v BetaClaudeTagCredentialsNotEnabledErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsDomainLimitExceeded() (v BetaDomainLimitExceededErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsDomainAlreadyExists() (v BetaDomainAlreadyExistsErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorDetailsUnion) AsDomainReadOnly() (v BetaDomainReadOnlyErrorDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ErrorDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *ErrorDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyErrorObject is implemented by each variant of [ErrorObjectUnion] to add type
// safety for the return type of [ErrorObjectUnion.AsAny]
type anyErrorObject interface {
	ImplErrorObjectUnion()
}

// Use the following switch statement to find the correct variant
//
//	switch variant := ErrorObjectUnion.AsAny().(type) {
//	case shared.InvalidRequestErrorObject:
//	case shared.AuthenticationErrorObject:
//	case shared.BillingErrorObject:
//	case shared.PermissionErrorObject:
//	case shared.NotFoundErrorObject:
//	case shared.RateLimitErrorObject:
//	case shared.GatewayTimeoutErrorObject:
//	case shared.APIErrorObject:
//	case shared.OverloadedErrorObject:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u ErrorObjectUnion) AsAny() anyErrorObject {
	switch u.Type {
	case "invalid_request_error":
		return u.AsInvalidRequestError()
	case "authentication_error":
		return u.AsAuthenticationError()
	case "billing_error":
		return u.AsBillingError()
	case "permission_error":
		return u.AsPermissionError()
	case "not_found_error":
		return u.AsNotFoundError()
	case "rate_limit_error":
		return u.AsRateLimitError()
	case "timeout_error":
		return u.AsTimeoutError()
	case "api_error":
		return u.AsAPIError()
	case "overloaded_error":
		return u.AsOverloadedError()
	}
	return nil
}

func (u ErrorObjectUnion) AsInvalidRequestError() (v InvalidRequestErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsAuthenticationError() (v AuthenticationErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsBillingError() (v BillingErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsPermissionError() (v PermissionErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsNotFoundError() (v NotFoundErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsRateLimitError() (v RateLimitErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsTimeoutError() (v GatewayTimeoutErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsAPIError() (v APIErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ErrorObjectUnion) AsOverloadedError() (v OverloadedErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ErrorObjectUnion) RawJSON() string { return u.JSON.raw }

func (r *ErrorObjectUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r ErrorResponse) RawJSON() string { return r.JSON.raw }
func (r *ErrorResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r GatewayTimeoutErrorObject) RawJSON() string { return r.JSON.raw }
func (r *GatewayTimeoutErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (GatewayTimeoutErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r InferenceGeoRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *InferenceGeoRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (InferenceGeoRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r InvalidRequestErrorObject) RawJSON() string { return r.JSON.raw }
func (r *InvalidRequestErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (InvalidRequestErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r LinkedBillingRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *LinkedBillingRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (LinkedBillingRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r LinkedOrganizationBillingUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *LinkedOrganizationBillingUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (LinkedOrganizationBillingUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r LinkedOrganizationSpendLimitReachedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *LinkedOrganizationSpendLimitReachedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (LinkedOrganizationSpendLimitReachedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r NotFoundErrorObject) RawJSON() string { return r.JSON.raw }
func (r *NotFoundErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (NotFoundErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r OrganizationMediaURLsDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrganizationMediaURLsDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrganizationMediaURLsDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OrganizationOnHoldErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrganizationOnHoldErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrganizationOnHoldErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OrganizationTypeNotSupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrganizationTypeNotSupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrganizationTypeNotSupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OrganizationURLFetchDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrganizationURLFetchDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrganizationURLFetchDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OverloadedErrorObject) RawJSON() string { return r.JSON.raw }
func (r *OverloadedErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OverloadedErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r ParentOrganizationRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ParentOrganizationRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ParentOrganizationRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r PermissionErrorObject) RawJSON() string { return r.JSON.raw }
func (r *PermissionErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (PermissionErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r RampLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RampLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RampLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RateLimitErrorObject) RawJSON() string { return r.JSON.raw }
func (r *RateLimitErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RateLimitErrorObject) ImplErrorObjectUnion() {}

// Returns the unmodified JSON received from the API
func (r RequestBodyEncodingInvalidErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RequestBodyEncodingInvalidErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RequestBodyEncodingInvalidErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RequestBodyEncodingUnsupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RequestBodyEncodingUnsupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RequestBodyEncodingUnsupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RequestBodyTooLargeAfterDecodingErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RequestBodyTooLargeAfterDecodingErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RequestBodyTooLargeAfterDecodingErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RequestJSONValuesLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RequestJSONValuesLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RequestJSONValuesLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r SandboxEgressRestrictedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *SandboxEgressRestrictedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (SandboxEgressRestrictedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r SkillNameTakenErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *SkillNameTakenErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (SkillNameTakenErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r StorageNotReadyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *StorageNotReadyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (StorageNotReadyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UnsupportedCharsetErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UnsupportedCharsetErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UnsupportedCharsetErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r WorkspaceHumanReviewDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *WorkspaceHumanReviewDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (WorkspaceHumanReviewDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r AvailableToolsLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *AvailableToolsLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (AvailableToolsLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionBlockAmbiguousErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionBlockAmbiguousErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionBlockAmbiguousErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionBlockMisplacedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionBlockMisplacedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionBlockMisplacedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionContentMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionContentMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionContentMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionIncompleteTurnErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionIncompleteTurnErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionIncompleteTurnErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionNothingToSummarizeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionNothingToSummarizeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionNothingToSummarizeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionSignatureInvalidErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionSignatureInvalidErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionSignatureInvalidErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionTooManyToolReferencesErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionTooManyToolReferencesErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionTooManyToolReferencesErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionToolChangesMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionToolChangesMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionToolChangesMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ImageDimensionsTooLargeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ImageDimensionsTooLargeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ImageDimensionsTooLargeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r MediaDownloadFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *MediaDownloadFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (MediaDownloadFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r MediaProcessingFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *MediaProcessingFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (MediaProcessingFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ThreadAlreadyContinuedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ThreadAlreadyContinuedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ThreadAlreadyContinuedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ThreadContinueInFlightErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ThreadContinueInFlightErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ThreadContinueInFlightErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ThreadFingerprintMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ThreadFingerprintMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ThreadFingerprintMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ThreadUnsupportedRequestErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ThreadUnsupportedRequestErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ThreadUnsupportedRequestErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ToolNameConflictErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ToolNameConflictErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ToolNameConflictErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ToolReferenceUnresolvedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ToolReferenceUnresolvedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ToolReferenceUnresolvedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UserProfileRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UserProfileRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UserProfileRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UserProfileBillingNotAuthorizedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UserProfileBillingNotAuthorizedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UserProfileBillingNotAuthorizedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UserProfileNotBillableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UserProfileNotBillableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UserProfileNotBillableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ThreadNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ThreadNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ThreadNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r SkillReadBlockedUndecryptableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *SkillReadBlockedUndecryptableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (SkillReadBlockedUndecryptableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r SchemaCompilationRateLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *SchemaCompilationRateLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (SchemaCompilationRateLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CompactionUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CompactionUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CompactionUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r DocumentTextLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *DocumentTextLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (DocumentTextLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r StorageQuotaExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *StorageQuotaExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (StorageQuotaExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r FileNotDownloadableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *FileNotDownloadableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (FileNotDownloadableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r FileExpiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *FileExpiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (FileExpiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OrgAPIKeyLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrgAPIKeyLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrgAPIKeyLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r WorkspaceAPIKeyLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *WorkspaceAPIKeyLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (WorkspaceAPIKeyLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r APIKeyRequesterUnconfirmedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *APIKeyRequesterUnconfirmedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (APIKeyRequesterUnconfirmedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UserProfileNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UserProfileNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UserProfileNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ExternalKeyInWorkspacePolicyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ExternalKeyInWorkspacePolicyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ExternalKeyInWorkspacePolicyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r AlreadyMemberErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *AlreadyMemberErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (AlreadyMemberErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CannotInviteEmailsWithUnverifiedDomainsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CannotInviteEmailsWithUnverifiedDomainsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CannotInviteEmailsWithUnverifiedDomainsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r EmailDomainNotAllowedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *EmailDomainNotAllowedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (EmailDomainNotAllowedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r InviteAlreadyExistsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *InviteAlreadyExistsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (InviteAlreadyExistsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r OrgMemberLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *OrgMemberLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (OrgMemberLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RBACGroupGrantsOwnerAccessErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RBACGroupGrantsOwnerAccessErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RBACGroupGrantsOwnerAccessErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RBACGroupOwnerAccessUnconfirmedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RBACGroupOwnerAccessUnconfirmedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RBACGroupOwnerAccessUnconfirmedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r CannotRemoveLastMemberErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *CannotRemoveLastMemberErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (CannotRemoveLastMemberErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ConcurrentMembershipChangeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ConcurrentMembershipChangeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ConcurrentMembershipChangeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ExternalKeyValidationFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ExternalKeyValidationFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ExternalKeyValidationFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ExternalKeyValidationTimedOutErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ExternalKeyValidationTimedOutErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ExternalKeyValidationTimedOutErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r KeyProfileMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *KeyProfileMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (KeyProfileMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyViolationErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyViolationErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (WorkspacePolicyViolationErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ExternalKeyChangedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ExternalKeyChangedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ExternalKeyChangedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r WorkspaceCreatedIncompleteErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *WorkspaceCreatedIncompleteErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (WorkspaceCreatedIncompleteErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BAAConfirmationRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BAAConfirmationRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BAAConfirmationRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r StorageProfileMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *StorageProfileMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (StorageProfileMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r UserProfileClearedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *UserProfileClearedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (UserProfileClearedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ChangeOutcomeUnknownErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ChangeOutcomeUnknownErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ChangeOutcomeUnknownErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r StorageAttachedDuringArchiveErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *StorageAttachedDuringArchiveErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (StorageAttachedDuringArchiveErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r WorkspaceMemberLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *WorkspaceMemberLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (WorkspaceMemberLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ComplianceAPIInUseErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ComplianceAPIInUseErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ComplianceAPIInUseErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RBACRoleNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RBACRoleNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RBACRoleNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r PluginNameTakenErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *PluginNameTakenErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (PluginNameTakenErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r RegistrationPendingErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *RegistrationPendingErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (RegistrationPendingErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ScanFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ScanFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ScanFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r ScanPendingErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *ScanPendingErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (ScanPendingErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaMCPServerNameInvalidErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPServerNameInvalidErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaMCPServerNameInvalidErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaResumptionRequestChangedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionRequestChangedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaResumptionRequestChangedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaResumptionTokenInvalidErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionTokenInvalidErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaResumptionTokenInvalidErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaResumptionTokenRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionTokenRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaResumptionTokenRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaResumptionTokenUnusableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionTokenUnusableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaResumptionTokenUnusableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaOrganizationMCPServersDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaOrganizationMCPServersDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaOrganizationMCPServersDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaResumptionTokenCheckUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionTokenCheckUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaResumptionTokenCheckUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEnvironmentCreateDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEnvironmentCreateDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEnvironmentCreateDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEnvironmentArchivedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEnvironmentArchivedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEnvironmentArchivedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaInvalidConfigTypeChangeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaInvalidConfigTypeChangeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaInvalidConfigTypeChangeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEnvironmentUpdateDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEnvironmentUpdateDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEnvironmentUpdateDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaHeartbeatPreconditionFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaHeartbeatPreconditionFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaHeartbeatPreconditionFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaWorkLeaseState) RawJSON() string { return r.JSON.raw }
func (r *BetaWorkLeaseState) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaInvalidMetadataErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaInvalidMetadataErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaInvalidMetadataErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaAuthorizationCheckUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaAuthorizationCheckUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaAuthorizationCheckUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEligibilityListNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEligibilityListNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEligibilityListNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEligibilityListFileRetiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEligibilityListFileRetiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEligibilityListFileRetiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaGrantRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaGrantRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaGrantRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaOrganizationNotEligibleErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaOrganizationNotEligibleErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaOrganizationNotEligibleErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaProviderNotAllowedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaProviderNotAllowedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaProviderNotAllowedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaUnsupportedRegionErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaUnsupportedRegionErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaUnsupportedRegionErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageAlreadyRegisteredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageAlreadyRegisteredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageAlreadyRegisteredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaInvalidStorageARNErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaInvalidStorageARNErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaInvalidStorageARNErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaExternalStorageInUseErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalStorageInUseErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaExternalStorageInUseErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaExternalStorageInWorkspacePolicyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalStorageInWorkspacePolicyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaExternalStorageInWorkspacePolicyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageVerificationFailedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageVerificationFailedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageVerificationFailedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaExternalStorageFailedCheck) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalStorageFailedCheck) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaExternalKeyNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalKeyNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaExternalKeyNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaExternalKeyProviderMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalKeyProviderMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaExternalKeyProviderMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaGCPProjectNotVerifiedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaGCPProjectNotVerifiedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaGCPProjectNotVerifiedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRegionNotSupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRegionNotSupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRegionNotSupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageNotApprovedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageNotApprovedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageNotApprovedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaGCPProjectControlledByAnotherOrganizationErrorDetails) RawJSON() string {
	return r.JSON.raw
}
func (r *BetaGCPProjectControlledByAnotherOrganizationErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaGCPProjectControlledByAnotherOrganizationErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageInUseErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageInUseErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageInUseErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutPrimaryOwnerErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutPrimaryOwnerErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutPrimaryOwnerErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutSelfErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutSelfErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutSelfErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaOrganizationNotEnrolledInBetaErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaOrganizationNotEnrolledInBetaErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaOrganizationNotEnrolledInBetaErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutManagedMemberErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutManagedMemberErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutManagedMemberErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutMembershipAdminErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutMembershipAdminErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutMembershipAdminErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutOwnerErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutOwnerErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutOwnerErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCannotSignOutPrivilegedMemberErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCannotSignOutPrivilegedMemberErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCannotSignOutPrivilegedMemberErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaApprovalRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaApprovalRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaApprovalRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaExternalStorageNotAvailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaExternalStorageNotAvailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaExternalStorageNotAvailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaHumanReviewNotAvailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaHumanReviewNotAvailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaHumanReviewNotAvailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaHumanReviewOnWithExternalStorageErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaHumanReviewOnWithExternalStorageErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaHumanReviewOnWithExternalStorageErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageCapacityReachedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageCapacityReachedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageCapacityReachedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageNotAttachableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageNotAttachableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageNotAttachableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTranscriptsStorageRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTranscriptsStorageRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTranscriptsStorageRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageAttachLimitReachedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageAttachLimitReachedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageAttachLimitReachedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageProfileStillRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageProfileStillRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageProfileStillRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaStorageChangedConcurrentlyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStorageChangedConcurrentlyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaStorageChangedConcurrentlyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaWorkspaceChangedConcurrentlyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaWorkspaceChangedConcurrentlyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaWorkspaceChangedConcurrentlyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPNotInAllowedRangeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPNotInAllowedRangeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPNotInAllowedRangeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistCannotRemoveLastRangeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistCannotRemoveLastRangeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistCannotRemoveLastRangeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistDuplicateRangeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistDuplicateRangeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistDuplicateRangeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistRangeTooBroadErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistRangeTooBroadErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistRangeTooBroadErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistTooManyChangesErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistTooManyChangesErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistTooManyChangesErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistTooManyRangesErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistTooManyRangesErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistTooManyRangesErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistWouldLockOutErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistWouldLockOutErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistWouldLockOutErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistChangesDisabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistChangesDisabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistChangesDisabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistBusyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistBusyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistBusyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaIPAllowlistVersionMismatchErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaIPAllowlistVersionMismatchErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaIPAllowlistVersionMismatchErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaReportPageTooLargeErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaReportPageTooLargeErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaReportPageTooLargeErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTooManyReportGroupsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTooManyReportGroupsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTooManyReportGroupsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSpendLimitsAdminAPIWritesNotEnabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTooManyConnectorsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTooManyConnectorsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTooManyConnectorsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTooManyConnectorRequestsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTooManyConnectorRequestsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTooManyConnectorRequestsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaConnectorPreviouslyRemovedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorPreviouslyRemovedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaConnectorPreviouslyRemovedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequestDeniedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequestDeniedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaConnectorRequestDeniedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequiresSetupErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequiresSetupErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaConnectorRequiresSetupErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaConnectorUnavailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorUnavailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaConnectorUnavailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaLegalAttestationRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaLegalAttestationRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaLegalAttestationRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaBlockNotRemovedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaBlockNotRemovedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaBlockNotRemovedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaConnectorRequestApprovedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaConnectorRequestApprovedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaConnectorRequestApprovedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaBlockNotRecordedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaBlockNotRecordedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaBlockNotRecordedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTagKeyNotListErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTagKeyNotListErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTagKeyNotListErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaInvalidTagValueErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaInvalidTagValueErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaInvalidTagValueErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTagKeyArchivedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTagKeyArchivedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTagKeyArchivedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTooManyListedTagValuesErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTooManyListedTagValuesErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTooManyListedTagValuesErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTagValueArchivedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTagValueArchivedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTagValueArchivedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTagValueNotOnListErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTagValueNotOnListErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTagValueNotOnListErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaTooManyUnlistedTagValuesErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaTooManyUnlistedTagValuesErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaTooManyUnlistedTagValuesErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaUnknownTagKeyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaUnknownTagKeyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaUnknownTagKeyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRequestBodyTimeoutErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRequestBodyTimeoutErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRequestBodyTimeoutErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSettingsDocumentLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSettingsDocumentLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSettingsDocumentLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSettingsHistoryLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSettingsHistoryLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSettingsHistoryLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCMEKFeatureUnsupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCMEKFeatureUnsupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCMEKFeatureUnsupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRBACGroupManagedSettingsNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRBACGroupManagedSettingsNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRBACGroupManagedSettingsNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRBACGroupOrderLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRBACGroupOrderLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRBACGroupOrderLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRBACGroupNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRBACGroupNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRBACGroupNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSlackChannelSetUpSettingsRefusedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSlackChannelSetUpSettingsRefusedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSlackChannelSetUpSettingsRefusedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaAPIKeyScopeMissingErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaAPIKeyScopeMissingErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaAPIKeyScopeMissingErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaClaudeTagWritesNotEnabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaClaudeTagWritesNotEnabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaClaudeTagWritesNotEnabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaComplianceConfigurationRestrictedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaComplianceConfigurationRestrictedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaComplianceConfigurationRestrictedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaOrganizationLevelScopedAPIKeyRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaEnvironmentNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEnvironmentNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaEnvironmentNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSlackChannelSetUpEnvironmentNotFoundErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaSlackChannelSetUpSettingsConflictErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSlackChannelSetUpSettingsConflictErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaSlackChannelSetUpSettingsConflictErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaBundleLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaBundleLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaBundleLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCMEKNotRuledOutErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCMEKNotRuledOutErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCMEKNotRuledOutErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCMEKOperationUnsupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCMEKOperationUnsupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCMEKOperationUnsupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRemoteSessionsNotEnabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRemoteSessionsNotEnabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRemoteSessionsNotEnabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaBundleAttachmentNotSupportedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaBundleAttachmentNotSupportedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaBundleAttachmentNotSupportedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaBundleOnCallErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaBundleOnCallErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaBundleOnCallErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaPluginLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaPluginLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaPluginLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaPluginNotAvailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaPluginNotAvailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaPluginNotAvailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRepositoryLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRepositoryLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRepositoryLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRepositoryNotAvailableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRepositoryNotAvailableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRepositoryNotAvailableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRepositoryReadOnlyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRepositoryReadOnlyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRepositoryReadOnlyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRepositoryRenamedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRepositoryRenamedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRepositoryRenamedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaRepositoryWritableErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRepositoryWritableErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaRepositoryWritableErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialAuthRequiredErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialAuthRequiredErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialAuthRequiredErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialHostNotAllowedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialHostNotAllowedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialHostNotAllowedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialHostRestrictedErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialHostRestrictedErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialHostRestrictedErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialAlreadyExistsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialAlreadyExistsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialAlreadyExistsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialHostInUseErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialHostInUseErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialHostInUseErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaCredentialReadOnlyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCredentialReadOnlyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaCredentialReadOnlyErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaClaudeTagCredentialsNotEnabledErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaClaudeTagCredentialsNotEnabledErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaClaudeTagCredentialsNotEnabledErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaDomainLimitExceededErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaDomainLimitExceededErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaDomainLimitExceededErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaDomainAlreadyExistsErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaDomainAlreadyExistsErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaDomainAlreadyExistsErrorDetails) ImplErrorDetailsUnion() {}

// Returns the unmodified JSON received from the API
func (r BetaDomainReadOnlyErrorDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaDomainReadOnlyErrorDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (BetaDomainReadOnlyErrorDetails) ImplErrorDetailsUnion() {}
