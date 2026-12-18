package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
)

const credentialsTypeOAuthToken = "oauth_token"

// CredentialsFileVersion is the version written to credentials/<profile>.json.
// Absent on read implies "1.0". Major.minor format: bump major on
// backwards-incompatible shape changes, minor on additive changes.
const CredentialsFileVersion = "1.0"

// Credentials is the in-memory form of a credentials/<profile>.json file.
// Not every field is populated for every authentication variant: federation
// grants, for example, do not return a refresh token.
type Credentials struct {
	AccessToken  string
	RefreshToken string
	// ExpiresAt is the absolute expiry time of AccessToken. Nil means the
	// token's lifetime is unknown to the SDK (treated as non-expiring by
	// the in-memory cache).
	ExpiresAt *time.Time

	// Scope, OrganizationUUID, OrganizationName, and AccountEmail record
	// what the current AccessToken was actually granted/minted for. They are
	// written on every login and reflect the token's view of the world at
	// mint time. This is distinct from [Config.OrganizationID] on the profile
	// config side, which is the user's intended target org; the two may
	// diverge if the user is reassigned or the token was minted before the
	// profile was edited.
	Scope            string
	OrganizationUUID string
	OrganizationName string
	// AccountEmail is the email of the account that minted the token, taken
	// from the /v1/oauth/token response's account.email_address.
	AccountEmail string
	// AccountUUID is the ID of that account, from the same response's
	// account.uuid.
	AccountUUID string
	// WorkspaceID and WorkspaceName record the workspace the token was
	// bound to at mint time (when the authorization carried one). Stored
	// as the tagged `wrkspc_...` form — the same format the CLI flag,
	// profile config, and anthropic-workspace-id header accept. Sourced
	// from the /v1/oauth/token response's workspace.id. Empty for tokens
	// that aren't workspace-scoped.
	WorkspaceID   string
	WorkspaceName string

	// unknownFields is a JSON object of what other programs saved in the file.
	// It is a string because a map would stop callers comparing with ==.
	unknownFields string
}

type credentialsWireShape struct {
	Version          string `json:"version,omitempty"`
	Type             string `json:"type"`
	AccessToken      string `json:"access_token"`
	ExpiresAt        *int64 `json:"expires_at,omitempty"`
	RefreshToken     string `json:"refresh_token,omitempty"`
	Scope            string `json:"scope,omitempty"`
	OrganizationUUID string `json:"organization_uuid,omitempty"`
	OrganizationName string `json:"organization_name,omitempty"`
	AccountEmail     string `json:"account_email,omitempty"`
	AccountUUID      string `json:"account_uuid,omitempty"`
	WorkspaceID      string `json:"workspace_id,omitempty"`
	WorkspaceName    string `json:"workspace_name,omitempty"`
}

func (c Credentials) MarshalJSON() ([]byte, error) {
	w := credentialsWireShape{
		Version:          CredentialsFileVersion,
		Type:             credentialsTypeOAuthToken,
		AccessToken:      c.AccessToken,
		RefreshToken:     c.RefreshToken,
		Scope:            c.Scope,
		OrganizationUUID: c.OrganizationUUID,
		OrganizationName: c.OrganizationName,
		AccountEmail:     c.AccountEmail,
		AccountUUID:      c.AccountUUID,
		WorkspaceID:      c.WorkspaceID,
		WorkspaceName:    c.WorkspaceName,
	}
	if c.ExpiresAt != nil {
		exp := c.ExpiresAt.Unix()
		w.ExpiresAt = &exp
	}
	known, err := json.Marshal(w)
	if err != nil || c.unknownFields == "" {
		return known, err
	}
	return []byte(strings.TrimSuffix(string(known), "}") + "," + strings.TrimPrefix(c.unknownFields, "{")), nil
}

// UnmarshalJSON decodes a credentials/<profile>.json file. Unknown fields
// are kept, and [Credentials.MarshalJSON] writes them back. A missing
// "type" is treated as equivalent to "oauth_token" — this is a concession
// to interop with external tooling (credential daemons, sidecars) that
// may write plain bearer-token blobs without the discriminator. Every
// SDK writer emits "type" on write, so missing-type files can only come
// from outside the SDK; rejecting them would break valid integrations.
// A type that is set but not "oauth_token" still fails loud.
func (c *Credentials) UnmarshalJSON(data []byte) error {
	var w credentialsWireShape
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	if w.Type != "" && w.Type != credentialsTypeOAuthToken {
		return fmt.Errorf("credentials: unknown type %q", w.Type)
	}
	unknownFields, err := unknownCredentialsFields(data)
	if err != nil {
		return err
	}
	c.unknownFields = unknownFields
	c.AccessToken = w.AccessToken
	c.RefreshToken = w.RefreshToken
	c.Scope = w.Scope
	c.OrganizationUUID = w.OrganizationUUID
	c.OrganizationName = w.OrganizationName
	c.AccountEmail = w.AccountEmail
	c.AccountUUID = w.AccountUUID
	c.WorkspaceID = w.WorkspaceID
	c.WorkspaceName = w.WorkspaceName
	c.ExpiresAt = nil
	if w.ExpiresAt != nil {
		exp := time.Unix(*w.ExpiresAt, 0)
		c.ExpiresAt = &exp
	}
	return nil
}

func unknownCredentialsFields(data []byte) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return "", err
	}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[credentialsWireShape]()) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		// encoding/json ignores case, so a kept "Access_Token" would override the new token.
		maps.DeleteFunc(fields, func(key string, _ json.RawMessage) bool { return strings.EqualFold(key, name) })
	}
	if len(fields) == 0 {
		return "", nil
	}
	unknown, err := json.Marshal(fields)
	return string(unknown), err
}

// DefaultDir returns the SDK's default configuration directory (the same
// one [LoadConfig] reads from when ANTHROPIC_CONFIG_DIR is unset). Returns
// an empty string if the platform home directory cannot be resolved — the
// writers in this package surface that as an explicit error.
func DefaultDir() string { return defaultConfigDir() }

// configsSubdir and credentialsSubdir are the directories under the config
// root that hold one JSON file per profile. Defined once here so the layout
// has a single source of truth across path helpers and [ListProfiles].
const (
	configsSubdir     = "configs"
	credentialsSubdir = "credentials"
)

// ProfilesDir returns the directory containing profile config JSON files.
func ProfilesDir(dir string) string { return filepath.Join(dir, configsSubdir) }

// CredentialsDir returns the directory containing per-profile credentials files.
func CredentialsDir(dir string) string { return filepath.Join(dir, credentialsSubdir) }

// ProfilePath returns the path to configs/<profile>.json under dir.
func ProfilePath(dir, profile string) string {
	return filepath.Join(ProfilesDir(dir), profile+".json")
}

// ProfileCredentialsPath returns the path to credentials/<profile>.json under dir.
func ProfileCredentialsPath(dir, profile string) string {
	return filepath.Join(CredentialsDir(dir), profile+".json")
}

// ActiveConfigPath returns the path to the active_config pointer file under dir.
func ActiveConfigPath(dir string) string {
	return filepath.Join(dir, "active_config")
}

// ListProfiles returns the names of all profiles stored under dir's configs
// subdirectory, sorted for stable output. A missing configs directory is
// treated as "no profiles" and returns a nil slice with no error, so callers
// can enumerate a fresh config root without special-casing first run.
func ListProfiles(dir string) ([]string, error) {
	configs, err := securefs.Trust(ProfilesDir(dir))
	if err != nil {
		return nil, err
	}
	var names []string
	err = securefs.RootAt(configs, securefs.OwnerOnly).Walk("", securefs.SkipUnlistable, securefs.NoLimit(), securefs.AtMost(1), func(e securefs.Entry) error {
		name, ok := strings.CutSuffix(e.Path, ".json")
		if ok && name != "" && e.Kind != securefs.KindDir {
			names = append(names, name)
		}
		return nil
	})
	if errors.Is(err, securefs.NotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	return names, nil
}

// validateDirAndProfile rejects empty dirs and unsafe profile names so
// callers that pass zero values or untrusted input get a clean error
// instead of a path-traversal.
func validateDirAndProfile(dir, profile string) error {
	if dir == "" {
		return fmt.Errorf("config dir is empty (DefaultDir returned empty; set ANTHROPIC_CONFIG_DIR)")
	}
	if err := validateProfileName(profile); err != nil {
		return err
	}
	return nil
}

// SaveProfile persists cfg to configs/<profile>.json under dir. The write
// is atomic; the target file is mode 0644 and the
// configs/ parent is 0755, matching the spec's "non-secret, checkin-safe"
// positioning for config files. A process that runs as another user, such as
// a sidecar, refuses to load the file unless one of the two users is root.
//
// If cfg.AuthenticationInfo.CredentialsPath exactly matches the default
// resolved path for this profile (i.e. it was populated by LoadConfig
// defaulting the value, not set explicitly by the caller), it is cleared
// on write. Otherwise a load → save round-trip would pin the profile
// config file to the current $HOME via an absolute path, breaking the
// "checkin-safe, relocatable" design goal.
func SaveProfile(dir, profile string, cfg *Config) error {
	if err := validateDirAndProfile(dir, profile); err != nil {
		return fmt.Errorf("SaveProfile: %w", err)
	}
	if cfg == nil {
		return fmt.Errorf("SaveProfile: cfg is nil")
	}
	if cfg.AuthenticationInfo == nil {
		return fmt.Errorf("SaveProfile: cfg.AuthenticationInfo is required")
	}

	toWrite := *cfg
	toWrite.Version = ConfigFileVersion
	authCopy := *cfg.AuthenticationInfo
	toWrite.AuthenticationInfo = &authCopy
	if authCopy.CredentialsPath == ProfileCredentialsPath(dir, profile) {
		authCopy.CredentialsPath = ""
	}

	body, err := json.MarshalIndent(&toWrite, "", "  ")
	if err != nil {
		return fmt.Errorf("SaveProfile: marshal: %w", err)
	}
	target := ProfilePath(dir, profile)
	if err := writeConfigFile(target, body); err != nil {
		return fmt.Errorf("SaveProfile: write %q: %w", target, err)
	}
	return nil
}

// WriteCredentials persists creds to path atomically. The target file is
// mode 0600 and the parent directory 0700. A symlink at path is replaced.
// Callers typically build path with [ProfileCredentialsPath]; the signature
// takes a raw path so tests and non-profile layouts can target arbitrary
// locations.
func WriteCredentials(path string, creds Credentials) error {
	if path == "" {
		return fmt.Errorf("WriteCredentials: path is empty")
	}
	body, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("WriteCredentials: marshal: %w", err)
	}
	target, err := securefs.Trust(path)
	if err != nil {
		return fmt.Errorf("WriteCredentials: write %q: %w", path, err)
	}
	// Hold the lock from before the file is replaced until it has been, so a
	// login or a logout in another program is not lost to this write. A file
	// system that cannot lock is written anyway, as it was before.
	if unlock, lockErr := lockCredentials(path); lockErr == nil {
		defer unlock()
	}
	if err := securefs.WriteSecretFile(target, body); err != nil {
		return fmt.Errorf("WriteCredentials: write %q: %w", path, err)
	}
	return nil
}

// RemoveCredentials removes the credentials file at path under the same lock
// WriteCredentials takes, so a login or a logout in another program is not
// lost to a removal that races it. A file that is already gone is not an
// error, and a file system that cannot lock is removed anyway.
func RemoveCredentials(path string) error {
	if path == "" {
		return fmt.Errorf("RemoveCredentials: path is empty")
	}
	if unlock, lockErr := lockCredentials(path); lockErr == nil {
		defer unlock()
	}
	if err := removeFile(path); err != nil {
		return fmt.Errorf("RemoveCredentials: remove %q: %w", path, err)
	}
	return nil
}

// SetActiveProfile writes the active_config pointer under dir so that
// subsequent [LoadConfig] calls (without ANTHROPIC_PROFILE set) resolve
// to profile. The pointer file sits next to configs/ and is written with
// the "public" config modes.
func SetActiveProfile(dir, profile string) error {
	if err := validateDirAndProfile(dir, profile); err != nil {
		return fmt.Errorf("SetActiveProfile: %w", err)
	}
	target := ActiveConfigPath(dir)
	if err := writeConfigFile(target, []byte(profile+"\n")); err != nil {
		return fmt.Errorf("SetActiveProfile: write %q: %w", target, err)
	}
	return nil
}

// DeleteProfile removes configs/<profile>.json and credentials/<profile>.json
// under dir. If active_config currently points at profile, the pointer file
// is also cleared so the next [LoadConfig] call falls back to "default".
// Missing files are not an error — DeleteProfile is idempotent.
func DeleteProfile(dir, profile string) error {
	if err := validateDirAndProfile(dir, profile); err != nil {
		return fmt.Errorf("DeleteProfile: %w", err)
	}

	profilePath := ProfilePath(dir, profile)
	if err := removeFile(profilePath); err != nil {
		return fmt.Errorf("DeleteProfile: remove %q: %w", profilePath, err)
	}
	// The credentials file goes under the write lock, so a login in another
	// program cannot be lost to this removal.
	if err := RemoveCredentials(ProfileCredentialsPath(dir, profile)); err != nil {
		return fmt.Errorf("DeleteProfile: %w", err)
	}

	if active, _ := readActiveConfigPointer(dir); active == profile {
		if err := removeFile(ActiveConfigPath(dir)); err != nil {
			return fmt.Errorf("DeleteProfile: clear active_config: %w", err)
		}
	}
	return nil
}

func readActiveConfigPointer(dir string) (string, error) {
	data, err := readFile(ActiveConfigPath(dir))
	if errors.Is(err, securefs.InsecurePermissions) {
		return "", fmt.Errorf("failed to read active_config: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func readFile(path string) ([]byte, error) {
	trusted, err := securefs.Trust(path)
	if err != nil {
		return nil, err
	}
	data, found, err := securefs.ReadConfigFile(trusted)
	if err == nil && !found {
		err = fs.ErrNotExist
	}
	return data, err
}

func writeConfigFile(path string, data []byte) error {
	trusted, err := securefs.Trust(path)
	if err != nil {
		return err
	}
	return securefs.WriteConfigFile(trusted, data)
}

// removeFile does nothing if there is no file.
func removeFile(path string) error {
	dir, err := securefs.Trust(filepath.Dir(path))
	if err != nil {
		return err
	}
	err = securefs.RootAt(dir, securefs.OwnerOnly).Remove(filepath.Base(path))
	if errors.Is(err, securefs.NotFound) {
		return nil
	}
	return err
}
