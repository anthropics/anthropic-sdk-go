package agenttoolset

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"syscall"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	skillMaxEntries = 10_000
	skillMaxBytes   = 1 << 30
)

type downloadedSkill struct {
	skills *securefs.Root
	name   string
}

// SetupSkillsFromSession downloads the session agent's skills into
// {e.Workdir}/skills/<name>/. It reads the resolved agent off session, and for
// each skill fetches the files via client.Beta.Skills.Versions.Download and
// extracts the zip archive under a directory named after the skill. Archive
// members and skill names that would escape the workspace are refused; a
// failure on one skill is logged and does not block the others. Call this before starting the dispatcher (e.g. right
// after the workdir is ready).
//
// The skills of the agent's subagents are downloaded too. A skill that fails
// leaves its directory as it was, and a skill is skipped if an earlier skill
// was extracted to its directory.
//
// Pass the session. A session's resources cannot change while it runs, so the
// caller fetches it once and shares that snapshot with the memory-store
// download — the two can then never disagree about the attached resources.
// Callers holding only an id have the deprecated [AgentToolContext.SetupSkills].
//
// opts are applied to every request this makes (each skill version
// list/get/download). Self-hosted-environment callers must pass the
// environment key here — the skill endpoints are environment-scoped, and
// without it the requests fall back to the client's default credentials and
// fail. Pair it with an X-Api-Key delete, so that an X-Api-Key header set on
// the client doesn't land on the wire next to it:
//
//	opts := []option.RequestOption{
//		option.WithHeaderDel("X-Api-Key"),
//		option.WithAuthToken(environmentKey),
//	}
//	session, err := client.Beta.Sessions.Get(ctx, sessionID, anthropic.BetaSessionGetParams{}, opts...)
//	// ...
//	env.SetupSkillsFromSession(ctx, client, session, opts...)
func (e *AgentToolContext) SetupSkillsFromSession(ctx context.Context, client anthropic.Client, session *anthropic.BetaManagedAgentsSession, opts ...option.RequestOption) error {
	log := slog.Default().With(slog.String("component", "tool-env"), slog.String("session_id", session.ID))
	fromEarlierSetups := len(e.downloadedSkills)
	for _, skill := range skillsWithSubagents(&session.Agent) {
		if err := e.downloadSkill(ctx, client, e.downloadedSkills[fromEarlierSetups:], skill.skillID, skill.version, log, opts...); err != nil {
			if ctx.Err() != nil {
				break
			}
			log.Warn("failed to download skill", slog.String("skill_id", skill.skillID), slog.Any("error", err))
		}
	}
	return nil
}

type skillVersion struct{ skillID, version string }

// skillsWithSubagents returns each skill once, in the version of the first agent that has it.
func skillsWithSubagents(agent *anthropic.BetaManagedAgentsSessionAgent) []skillVersion {
	var skills []skillVersion
	add := func(skillID, version string) {
		if !slices.ContainsFunc(skills, func(added skillVersion) bool { return added.skillID == skillID }) {
			skills = append(skills, skillVersion{skillID, version})
		}
	}
	addAll := func(subagentSkills []anthropic.BetaManagedAgentsSessionThreadAgentSkillUnion) {
		for _, skill := range subagentSkills {
			add(skill.SkillID, skill.Version)
		}
	}

	for _, skill := range agent.Skills {
		add(skill.SkillID, skill.Version)
	}
	switch multiagent := agent.Multiagent; multiagent.Type {
	case "coordinator":
		for _, member := range multiagent.Agents {
			if member.Type == "agent" {
				addAll(member.Skills)
			}
		}
	case "multiagent_20261001":
		var subagents []anthropic.BetaManagedAgentsSessionThreadAgent
		if multiagent.Subagents.Type == "enabled" {
			subagents = append(subagents, multiagent.Subagents.PredefinedAgents...)
		}
		if multiagent.Workflows.Type == "enabled" {
			subagents = append(subagents, multiagent.Workflows.PredefinedAgents...)
		}
		for _, subagent := range subagents {
			addAll(subagent.Skills)
		}
	}
	return skills
}

// SetupSkills is [AgentToolContext.SetupSkillsFromSession] for a caller that holds
// only the session's id: it fetches the session — opts authorize that lookup
// as well — and delegates.
//
// Deprecated: prefer [AgentToolContext.SetupSkillsFromSession]. This entry point costs an
// extra session fetch on every call; a caller that uses it
// and then downloads the session's memory stores fetches the session twice,
// and two fetches can disagree about the attached resources. It remains
// supported for callers written before the session-taking form existed.
func (e *AgentToolContext) SetupSkills(ctx context.Context, client anthropic.Client, sessionID string, opts ...option.RequestOption) error {
	slog.Default().With(slog.String("component", "tool-env"), slog.String("session_id", sessionID)).
		Warn("SetupSkills(sessionID) is deprecated and costs an extra session fetch; " +
			"fetch the session once and pass it to SetupSkillsFromSession instead")
	session, err := client.Beta.Sessions.Get(ctx, sessionID, anthropic.BetaSessionGetParams{}, opts...)
	if err != nil {
		return fmt.Errorf("retrieve session %s: %w", sessionID, err)
	}
	return e.SetupSkillsFromSession(ctx, client, session, opts...)
}

// Cleanup removes the per-skill directories
// [AgentToolContext.SetupSkillsFromSession] downloaded under {Workdir}/skills
// — exactly those, and nothing else. The skills directory itself, and
// anything else the caller placed in it, survive: the directory lives inside
// the caller's workdir and its other contents are the caller's, not ours to
// delete. (A caller directory whose name collides with a downloaded skill is
// already replaced at download time, so there is nothing of the caller's left
// for Cleanup to spare.) The EnvironmentWorker calls this when a work item is done so one
// session's skills do not leak into the next item served by the same worker.
func (e *AgentToolContext) Cleanup() error {
	var errs []error
	for _, skill := range e.downloadedSkills {
		errs = append(errs, skill.skills.RemoveTree(skill.name))
	}
	e.downloadedSkills = nil
	return errors.Join(errs...)
}

func (e *AgentToolContext) downloadSkill(ctx context.Context, client anthropic.Client, claimed []downloadedSkill, skillID, skillVersion string, log *slog.Logger, opts ...option.RequestOption) error {
	version, err := client.Beta.Skills.Versions.Get(ctx, skillVersion, anthropic.BetaSkillVersionGetParams{SkillID: skillID}, opts...)
	if err != nil {
		return fmt.Errorf("retrieve skill version: %w", err)
	}
	if slices.ContainsFunc(claimed, func(skill downloadedSkill) bool { return skill.name == version.Name }) {
		return fmt.Errorf("an earlier skill has the name %q", version.Name)
	}
	workdir, err := securefs.Trust(e.Workdir)
	if err != nil {
		return err
	}
	skillsDir, err := workdir.Child("skills")
	if err != nil {
		return err
	}
	dest, err := skillsDir.Child(version.Name)
	if err != nil {
		return err
	}

	// skillVersion may be the alias "latest", which only the retrieve
	// endpoint resolves; download by the concrete id it returned.
	resp, err := client.Beta.Skills.Versions.Download(ctx, version.ID, anthropic.BetaSkillVersionDownloadParams{SkillID: skillID}, opts...)
	if err != nil {
		return fmt.Errorf("download skill: %w", err)
	}
	defer resp.Body.Close()
	archive, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("download skill: %w", err)
	}

	root, err := securefs.EnsureRootAt(workdir, securefs.OwnerOnly)
	if err != nil {
		return err
	}
	skills, err := root.EnsureRoot("skills")
	if err != nil {
		return err
	}
	if err := installSkill(skills, version.Name, archive); err != nil {
		return fmt.Errorf("extract skill: %w", err)
	}
	e.downloadedSkills = append(e.downloadedSkills, downloadedSkill{skills, version.Name})
	log.Info("downloaded skill",
		slog.String("skill_id", skillID),
		slog.String("version", version.ID),
		slog.String("dest", dest.Value()))
	return nil
}

// installSkill replaces nothing until the whole archive is written. It leaves out the archive's single wrapper directory.
func installSkill(skills *securefs.Root, name string, archive []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	files := slices.DeleteFunc(reader.File, func(file *zip.File) bool { return !file.Mode().IsRegular() })
	for _, file := range files {
		file.Name = strings.TrimPrefix(file.Name, "./")
	}
	wrapper := ""
	if len(files) > 0 {
		top, _, _ := strings.Cut(files[0].Name, "/")
		wrapper = top + "/"
	}
	for _, file := range files {
		if slices.Contains(strings.FieldsFunc(file.Name, func(r rune) bool { return r == '/' || r == '\\' }), "..") {
			return fmt.Errorf("the skill archive has an unsafe path: %q", file.Name)
		}
		if !strings.HasPrefix(file.Name, wrapper) {
			wrapper = ""
		}
	}
	entries := func(yield func(securefs.TreeEntry, error) bool) {
		if !yield(securefs.TreeDir{Path: "new"}, nil) {
			return
		}
		for _, file := range files {
			content, err := file.Open()
			if err != nil {
				yield(nil, err)
				return
			}
			entry := securefs.TreeFile{
				Path:       "new/" + strings.TrimPrefix(file.Name, wrapper),
				Executable: file.Mode()&0o111 != 0,
				Content:    content,
			}
			goOn := yield(entry, nil)
			content.Close()
			if !goOn {
				return
			}
		}
	}

	work := ".skill-" + rand.Text()
	staged, err := skills.WriteTree(work, entries, securefs.AtMost(skillMaxEntries), securefs.AtMost(skillMaxBytes))
	if err != nil {
		return err
	}
	defer staged.Destroy()
	err = skills.Rename(name, work+"/old")
	// A directory of a container image can be removed, but not renamed.
	if errors.Is(err, syscall.EXDEV) {
		err = skills.RemoveTree(name)
	}
	if err != nil && !errors.Is(err, securefs.NotFound) {
		return err
	}
	return skills.Rename(work+"/new", name)
}
