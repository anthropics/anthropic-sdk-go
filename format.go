package anthropic

import (
	"fmt"
)

func (r UserProfileActionURL) Format(s fmt.State, verb rune) {
	type UserProfileActionURL struct{ ExpiresAt, Type, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), UserProfileActionURL{r.ExpiresAt, r.Type, redacted{}, r.JSON})
}

func (r OrganizationTelemetryDestinationNewParams) Format(s fmt.State, verb rune) {
	type OrganizationTelemetryDestinationNewParams struct{ EndpointURL, Workspaces, DisplayName, Headers, Traces any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), OrganizationTelemetryDestinationNewParams{r.EndpointURL, r.Workspaces, r.DisplayName, redacted{}, r.Traces})
}

func (r OrganizationTelemetryDestinationUpdateParams) Format(s fmt.State, verb rune) {
	type OrganizationTelemetryDestinationUpdateParams struct{ DisplayName, EndpointURL, Headers, State, Traces, Workspaces any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), OrganizationTelemetryDestinationUpdateParams{r.DisplayName, r.EndpointURL, redacted{}, r.State, r.Traces, r.Workspaces})
}

func (r BetaRequestMCPServerURLDefinitionParam) Format(s fmt.State, verb rune) {
	type BetaRequestMCPServerURLDefinitionParam struct{ Name, URL, AuthorizationToken, ToolConfiguration, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaRequestMCPServerURLDefinitionParam{r.Name, redacted{}, redacted{}, r.ToolConfiguration, r.Type})
}

func (r BetaManagedAgentsMCPServerURLDefinition) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPServerURLDefinition struct{ Name, Type, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPServerURLDefinition{r.Name, r.Type, redacted{}, r.JSON})
}

func (r BetaManagedAgentsURLMCPServerParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsURLMCPServerParams struct{ Name, URL, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsURLMCPServerParams{r.Name, redacted{}, r.Type})
}

func (r BetaSelfHostedWork) Format(s fmt.State, verb rune) {
	type BetaSelfHostedWork struct{ ID, AcknowledgedAt, CreatedAt, Data, EnvironmentID, LatestHeartbeatAt, Metadata, Secret, StartedAt, State, StopRequestedAt, StoppedAt, Type, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaSelfHostedWork{r.ID, r.AcknowledgedAt, r.CreatedAt, r.Data, r.EnvironmentID, r.LatestHeartbeatAt, r.Metadata, redacted{}, r.StartedAt, r.State, r.StopRequestedAt, r.StoppedAt, r.Type, r.JSON})
}

func (r BetaManagedAgentsGitHubRepositoryResourceParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsGitHubRepositoryResourceParams struct{ URL, MountPath, Checkout, AuthorizationToken, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsGitHubRepositoryResourceParams{r.URL, r.MountPath, r.Checkout, redacted{}, r.Type})
}

func (r BetaSessionResourceUpdateParams) Format(s fmt.State, verb rune) {
	type BetaSessionResourceUpdateParams struct{ SessionID, AuthorizationToken, WorkspaceID, Betas any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaSessionResourceUpdateParams{r.SessionID, redacted{}, r.WorkspaceID, r.Betas})
}

func (r BetaManagedAgentsCredentialAuthUnion) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsCredentialAuthUnion struct{ MCPServerURL, Type, ExpiresAt, Refresh, InjectionLocation, Networking, SecretName, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsCredentialAuthUnion{redacted{}, r.Type, r.ExpiresAt, r.Refresh, r.InjectionLocation, r.Networking, r.SecretName, r.JSON})
}

func (r BetaManagedAgentsEnvironmentVariableCreateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsEnvironmentVariableCreateParams struct{ Networking, SecretName, SecretValue, InjectionLocation, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsEnvironmentVariableCreateParams{r.Networking, r.SecretName, redacted{}, r.InjectionLocation, r.Type})
}

func (r BetaManagedAgentsEnvironmentVariableUpdateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsEnvironmentVariableUpdateParams struct{ SecretValue, InjectionLocation, Networking, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsEnvironmentVariableUpdateParams{redacted{}, r.InjectionLocation, r.Networking, r.Type})
}

func (r BetaManagedAgentsMCPOAuthAuthResponse) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthAuthResponse struct{ MCPServerURL, Type, ExpiresAt, Refresh, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthAuthResponse{redacted{}, r.Type, r.ExpiresAt, r.Refresh, r.JSON})
}

func (r BetaManagedAgentsMCPOAuthCreateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthCreateParams struct{ AccessToken, MCPServerURL, ExpiresAt, Refresh, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthCreateParams{redacted{}, redacted{}, r.ExpiresAt, r.Refresh, r.Type})
}

func (r BetaManagedAgentsMCPOAuthRefreshParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthRefreshParams struct{ ClientID, RefreshToken, TokenEndpoint, TokenEndpointAuth, Resource, Scope any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthRefreshParams{r.ClientID, redacted{}, redacted{}, r.TokenEndpointAuth, r.Resource, r.Scope})
}

func (r BetaManagedAgentsMCPOAuthRefreshResponse) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthRefreshResponse struct{ ClientID, TokenEndpoint, TokenEndpointAuth, Resource, Scope, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthRefreshResponse{r.ClientID, redacted{}, r.TokenEndpointAuth, r.Resource, r.Scope, r.JSON})
}

func (r BetaManagedAgentsMCPOAuthRefreshUpdateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthRefreshUpdateParams struct{ RefreshToken, Scope, TokenEndpointAuth any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthRefreshUpdateParams{redacted{}, r.Scope, r.TokenEndpointAuth})
}

func (r BetaManagedAgentsMCPOAuthUpdateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsMCPOAuthUpdateParams struct{ AccessToken, ExpiresAt, Refresh, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsMCPOAuthUpdateParams{redacted{}, r.ExpiresAt, r.Refresh, r.Type})
}

func (r BetaManagedAgentsStaticBearerAuthResponse) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsStaticBearerAuthResponse struct{ MCPServerURL, Type, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsStaticBearerAuthResponse{redacted{}, r.Type, r.JSON})
}

func (r BetaManagedAgentsStaticBearerCreateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsStaticBearerCreateParams struct{ Token, MCPServerURL, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsStaticBearerCreateParams{redacted{}, redacted{}, r.Type})
}

func (r BetaManagedAgentsStaticBearerUpdateParams) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsStaticBearerUpdateParams struct{ Token, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsStaticBearerUpdateParams{redacted{}, r.Type})
}

func (r BetaManagedAgentsTokenEndpointAuthBasicParam) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsTokenEndpointAuthBasicParam struct{ ClientSecret, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsTokenEndpointAuthBasicParam{redacted{}, r.Type})
}

func (r BetaManagedAgentsTokenEndpointAuthBasicUpdateParam) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsTokenEndpointAuthBasicUpdateParam struct{ ClientSecret, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsTokenEndpointAuthBasicUpdateParam{redacted{}, r.Type})
}

func (r BetaManagedAgentsTokenEndpointAuthPostParam) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsTokenEndpointAuthPostParam struct{ ClientSecret, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsTokenEndpointAuthPostParam{redacted{}, r.Type})
}

func (r BetaManagedAgentsTokenEndpointAuthPostUpdateParam) Format(s fmt.State, verb rune) {
	type BetaManagedAgentsTokenEndpointAuthPostUpdateParam struct{ ClientSecret, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaManagedAgentsTokenEndpointAuthPostUpdateParam{redacted{}, r.Type})
}

func (r BetaUserProfileEnrollmentURL) Format(s fmt.State, verb rune) {
	type BetaUserProfileEnrollmentURL struct{ ExpiresAt, Type, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaUserProfileEnrollmentURL{r.ExpiresAt, r.Type, redacted{}, r.JSON})
}

func (r BetaUserProfileActionURL) Format(s fmt.State, verb rune) {
	type BetaUserProfileActionURL struct{ ExpiresAt, Type, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaUserProfileActionURL{r.ExpiresAt, r.Type, redacted{}, r.JSON})
}

func (r BetaTunnelToken) Format(s fmt.State, verb rune) {
	type BetaTunnelToken struct{ ID, TunnelToken, Type, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaTunnelToken{r.ID, redacted{}, r.Type, r.JSON})
}

func (r BetaOrganizationTelemetryDestinationNewParams) Format(s fmt.State, verb rune) {
	type BetaOrganizationTelemetryDestinationNewParams struct{ EndpointURL, Workspaces, DisplayName, Headers, Traces, Betas any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationTelemetryDestinationNewParams{r.EndpointURL, r.Workspaces, r.DisplayName, redacted{}, r.Traces, r.Betas})
}

func (r BetaOrganizationTelemetryDestinationUpdateParams) Format(s fmt.State, verb rune) {
	type BetaOrganizationTelemetryDestinationUpdateParams struct{ DisplayName, EndpointURL, Headers, State, Traces, Workspaces, Betas any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationTelemetryDestinationUpdateParams{r.DisplayName, r.EndpointURL, redacted{}, r.State, r.Traces, r.Workspaces, r.Betas})
}

func (r BetaNewOrganizationWebhookEndpoint) Format(s fmt.State, verb rune) {
	type BetaNewOrganizationWebhookEndpoint struct{ ID, CreatedAt, Description, DisabledReason, EnabledEvents, Name, SigningSecret, State, UpdatedAt, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaNewOrganizationWebhookEndpoint{r.ID, r.CreatedAt, r.Description, r.DisabledReason, r.EnabledEvents, r.Name, redacted{}, r.State, r.UpdatedAt, redacted{}, r.JSON})
}

func (r BetaOrganizationWebhookEndpoint) Format(s fmt.State, verb rune) {
	type BetaOrganizationWebhookEndpoint struct{ ID, CreatedAt, Description, DisabledReason, EnabledEvents, Name, State, UpdatedAt, URL, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationWebhookEndpoint{r.ID, r.CreatedAt, r.Description, r.DisabledReason, r.EnabledEvents, r.Name, r.State, r.UpdatedAt, redacted{}, r.JSON})
}

func (r BetaOrganizationWebhookEndpointSigningSecret) Format(s fmt.State, verb rune) {
	type BetaOrganizationWebhookEndpointSigningSecret struct{ SigningSecret, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationWebhookEndpointSigningSecret{redacted{}, r.JSON})
}

func (r BetaOrganizationWebhookNewParams) Format(s fmt.State, verb rune) {
	type BetaOrganizationWebhookNewParams struct{ EnabledEvents, URL, Description, Name, Betas any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationWebhookNewParams{r.EnabledEvents, redacted{}, r.Description, r.Name, r.Betas})
}

func (r BetaOrganizationWebhookUpdateParams) Format(s fmt.State, verb rune) {
	type BetaOrganizationWebhookUpdateParams struct{ Description, Name, URL, EnabledEvents, State, Betas any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaOrganizationWebhookUpdateParams{r.Description, r.Name, redacted{}, r.EnabledEvents, r.State, r.Betas})
}

func (r BetaClaudeTagBundleCredentialAuthUnion) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialAuthUnion struct{ Headers, Type, Scope, Subject, Audience, Issuer, JWTLifetimeSeconds, TokenEndpoint, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialAuthUnion{r.Headers, r.Type, r.Scope, r.Subject, r.Audience, r.Issuer, r.JWTLifetimeSeconds, redacted{}, r.JSON})
}

func (r BetaClaudeTagBundleCredentialBasicAuthParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialBasicAuthParam struct{ Password, Username, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialBasicAuthParam{redacted{}, redacted{}, r.Type})
}

func (r BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam struct{ Key, Scope, Subject, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthParam{redacted{}, r.Scope, r.Subject, r.Type})
}

func (r BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthUpdateParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthUpdateParam struct{ Subject, Key, Scope, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialGCPServiceAccountKeyAuthUpdateParam{r.Subject, redacted{}, r.Scope, r.Type})
}

func (r BetaClaudeTagBundleCredentialHeaderParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialHeaderParam struct{ Name, Value any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialHeaderParam{r.Name, redacted{}})
}

func (r BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth struct{ Audience, Issuer, JWTLifetimeSeconds, Scope, Subject, TokenEndpoint, Type, JSON any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialOAuth2JWTBearerAuth{r.Audience, r.Issuer, r.JWTLifetimeSeconds, r.Scope, r.Subject, redacted{}, r.Type, r.JSON})
}

func (r BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthParam struct{ Audience, Issuer, PrivateKey, TokenEndpoint, JWTLifetimeSeconds, Scope, Subject, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthParam{r.Audience, r.Issuer, redacted{}, redacted{}, r.JWTLifetimeSeconds, r.Scope, r.Subject, r.Type})
}

func (r BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthUpdateParam) Format(s fmt.State, verb rune) {
	type BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthUpdateParam struct{ JWTLifetimeSeconds, Scope, Subject, Audience, Issuer, PrivateKey, TokenEndpoint, Type any }
	fmt.Fprintf(s, fmt.FormatString(s, verb), BetaClaudeTagBundleCredentialOAuth2JWTBearerAuthUpdateParam{r.JWTLifetimeSeconds, r.Scope, r.Subject, r.Audience, r.Issuer, redacted{}, redacted{}, r.Type})
}
