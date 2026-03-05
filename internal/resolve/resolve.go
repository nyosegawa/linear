package resolve

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/nyosegawa/linear/internal/errs"
)

// GlobalConfig is persisted at ~/.config/linear/config.json.
type GlobalConfig struct {
	TeamID   string `json:"team_id,omitempty"`
	TeamKey  string `json:"team_key,omitempty"`
	TeamName string `json:"team_name,omitempty"`
	Language string `json:"language,omitempty"` // e.g. "Japanese", "English"
	PingURL  string `json:"ping_url,omitempty"` // local ping endpoint; "off" to disable
}

func globalConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "linear", "config.json"), nil
}

// LoadGlobalConfig reads ~/.config/linear/config.json.
// Returns a zero-value GlobalConfig (not an error) if the file is missing.
func LoadGlobalConfig() *GlobalConfig {
	p, err := globalConfigPath()
	if err != nil {
		return &GlobalConfig{}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return &GlobalConfig{}
	}
	var c GlobalConfig
	if json.Unmarshal(data, &c) != nil {
		return &GlobalConfig{}
	}
	return &c
}

// SaveGlobalConfig writes ~/.config/linear/config.json.
func SaveGlobalConfig(c *GlobalConfig) error {
	p, err := globalConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0644)
}

// Project is a minimal struct for matching.
type Project struct {
	ID   string
	Name string
}

// BestProject resolves the best-matching project for a repo name.
// Uses the base repo name (e.g. "agent-task-web" from "nyosegawa/agent-task-web").
// Returns nil if no match scores above the threshold.
func BestProject(repoName string, projects []Project) (*Project, int) {
	if len(projects) == 0 {
		return nil, 0
	}
	// Use the base name (part after last "/") for matching
	base := repoName
	if i := strings.LastIndex(repoName, "/"); i >= 0 {
		base = repoName[i+1:]
	}

	candidates := make([]string, len(projects))
	for i, p := range projects {
		candidates[i] = p.Name
	}
	idx, score := bestMatch(base, candidates)
	if idx < 0 {
		return nil, 0
	}
	return &projects[idx], score
}

// RequiredStates maps canonical aliases to their Linear display name and system type.
var RequiredStates = map[string]struct{ Name, Type string }{
	"triage":     {"Triage", "triage"},
	"backlog":    {"Backlog", "backlog"},
	"planning":   {"Planning", "unstarted"},
	"plan_check": {"Plan Check", "unstarted"},
	"todo":       {"Todo", "unstarted"},
	"doing":      {"In Progress", "started"},
	"blocked":    {"Blocked", "started"},
	"review":     {"In Review", "started"},
	"done":       {"Done", "completed"},
	"cancel":     {"Canceled", "canceled"},
}

// aliases maps backward-compatible aliases to canonical RequiredStates keys.
var aliases = map[string]string{
	"in-progress": "doing",
	"inprogress":  "doing",
	"started":     "doing",
	"completed":   "done",
	"cancelled":   "cancel",
	"canceled":    "cancel",
}

// StateType converts a user alias to a Linear state type string.
func StateType(alias string) (string, error) {
	if alias == "" {
		return "", nil
	}
	key := strings.ToLower(alias)
	if s, ok := RequiredStates[key]; ok {
		return s.Type, nil
	}
	if canonical, ok := aliases[key]; ok {
		return RequiredStates[canonical].Type, nil
	}
	return "", errs.InvalidStatus(alias)
}

// ResolveState converts a user alias to the Linear state Name and Type.
func ResolveState(alias string) (name, stateType string, err error) {
	if alias == "" {
		return "", "", errs.InvalidStatus(alias)
	}
	key := strings.ToLower(alias)
	if s, ok := RequiredStates[key]; ok {
		return s.Name, s.Type, nil
	}
	if canonical, ok := aliases[key]; ok {
		s := RequiredStates[canonical]
		return s.Name, s.Type, nil
	}
	return "", "", errs.InvalidStatus(alias)
}

// Fuzzy matching

func bestMatch(query string, candidates []string) (idx, score int) {
	idx, score = -1, 0
	for i, c := range candidates {
		if s := matchScore(query, c); s > score {
			score, idx = s, i
		}
	}
	return
}

func matchScore(a, b string) int {
	qa, qb := normalize(a), normalize(b)
	if qa == "" || qb == "" {
		return 0
	}
	if qa == qb {
		return 100
	}
	if strings.Contains(qb, qa) || strings.Contains(qa, qb) {
		return 80
	}
	aw, bw := words(qa), words(qb)
	matched := 0
	for _, w := range aw {
		for _, bword := range bw {
			if strings.Contains(bword, w) || strings.Contains(w, bword) {
				matched++
				break
			}
		}
	}
	if len(aw) > 0 && matched == len(aw) {
		return 70
	}
	if matched > 0 {
		return 40 * matched / len(aw)
	}
	return charSimilarity(qa, qb)
}

func normalize(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(b.String(), " "))
}

func words(s string) []string { return strings.Fields(s) }

func charSimilarity(a, b string) int {
	freq := make(map[rune]int)
	for _, r := range a {
		freq[r]++
	}
	common := 0
	for _, r := range b {
		if freq[r] > 0 {
			common++
			freq[r]--
		}
	}
	if total := len(a) + len(b); total > 0 {
		return 30 * (2 * common) / total
	}
	return 0
}
