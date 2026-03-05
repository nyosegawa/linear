package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/git"
	"github.com/nyosegawa/linear/internal/linear"
	"github.com/nyosegawa/linear/internal/resolve"
)

type context struct {
	teamID    string
	teamKey   string
	projectID string
	language  string
	pingURL   string
	client    *linear.Client
}

// formatReminder prints language and format reminders after mutations.
// Does nothing when no language is configured.
func (c *context) formatReminder() {
	if c.language == "" {
		return
	}
	fmt.Printf("💬 Reminder: descriptions and comments should be written in %s and formatted in Markdown.\n", c.language)
}

// sendLocalPing notifies a local Agent Task Web process that data has changed.
// Does nothing when no ping URL is configured.
// Failures are silently ignored so the CLI works even when the web server is down.
func (c *context) sendLocalPing() {
	if c.pingURL == "" {
		return
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(c.pingURL, "application/json", nil)
	if err != nil {
		return
	}
	resp.Body.Close()
}

func newContext() (*context, error) {
	client, err := linear.NewClient()
	if err != nil {
		return nil, err
	}

	gc := resolve.LoadGlobalConfig()

	if gc.TeamID == "" {
		return nil, errs.New(errs.CodeTeamNotFound, "no team configured").
			WithHint("Run `linear init` to select your team")
	}

	ctx := &context{
		teamID:   gc.TeamID,
		teamKey:  gc.TeamKey,
		language: gc.Language,
		pingURL:  gc.PingURL,
		client:   client,
	}

	// Auto-resolve project from git repo name; no-op outside a git repo
	if repo, err := git.Detect(); err == nil && repo.Name != "" {
		ctx.projectID = autoResolveProject(client, ctx.teamID, repo.Name)
	}

	return ctx, nil
}

// autoResolveProject fuzzy-matches the git repo name to a Linear project.
// If no match is found, a new project is created automatically.
func autoResolveProject(client *linear.Client, teamID, repoName string) string {
	if repoName == "" || teamID == "" {
		return ""
	}

	// Extract base name (e.g. "agent-task-web" from "nyosegawa/agent-task-web")
	base := repoName
	if i := strings.LastIndex(repoName, "/"); i >= 0 {
		base = repoName[i+1:]
	}

	projects, err := client.TeamProjects(teamID)
	if err != nil {
		return ""
	}

	// Try to match existing project
	if len(projects) > 0 {
		rprojects := make([]resolve.Project, len(projects))
		for i, p := range projects {
			rprojects[i] = resolve.Project{ID: p.ID, Name: p.Name}
		}
		if matched, score := resolve.BestProject(repoName, rprojects); matched != nil && score >= 40 {
			return matched.ID
		}
	}

	// No match — create a new project
	proj, err := client.CreateProject(teamID, base)
	if err != nil {
		return ""
	}

	// First-time setup: provision any missing workflow states
	provisionStates(client, teamID)

	return proj.ID
}

// provisionStates ensures all RequiredStates exist on the team.
// Called once when a project is first created; idempotent.
func provisionStates(client *linear.Client, teamID string) {
	existing, err := client.TeamStates(teamID)
	if err != nil {
		return
	}
	have := make(map[string]bool)
	for _, s := range existing {
		have[s.Name] = true
	}
	for _, req := range resolve.RequiredStates {
		if !have[req.Name] {
			client.CreateState(teamID, req.Name, req.Type)
		}
	}
}

// normalizeID expands "123" to "ABC-123" using the team key.
func normalizeID(id, teamKey string) string {
	id = strings.ToUpper(strings.TrimSpace(id))
	if !strings.Contains(id, "-") && teamKey != "" {
		return fmt.Sprintf("%s-%s", teamKey, id)
	}
	return id
}
