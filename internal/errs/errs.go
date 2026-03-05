package errs

import (
	"fmt"
	"strings"
)

type Code string

const (
	CodeAuthMissing   Code = "AUTH_MISSING"
	CodeAuthInvalid   Code = "AUTH_INVALID"
	CodeNotFound      Code = "NOT_FOUND"
	CodeInvalidInput  Code = "INVALID_INPUT"
	CodeNetworkFailed Code = "NETWORK_FAILED"
	CodeAPIError      Code = "API_ERROR"
	CodeNoGitRepo    Code = "NO_GIT_REPO"
	CodeTeamNotFound Code = "TEAM_NOT_FOUND"
	CodeStateNotFound Code = "STATE_NOT_FOUND"
)

type E struct {
	Code    Code
	Message string
	Hint    string
	Context []string
}

func (e *E) Error() string { return e.Message }

func (e *E) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "ERROR[%s] %s\n", e.Code, e.Message)
	if e.Hint != "" {
		fmt.Fprintf(&b, "  hint: %s\n", e.Hint)
	}
	for _, c := range e.Context {
		fmt.Fprintf(&b, "  context: %s\n", c)
	}
	return b.String()
}

func (e *E) WithHint(hint string) *E    { e.Hint = hint; return e }
func (e *E) WithCtx(kv ...string) *E   { e.Context = append(e.Context, kv...); return e }

func New(code Code, msg string) *E { return &E{Code: code, Message: msg} }

func Wrap(code Code, msg string, cause error) *E {
	return &E{Code: code, Message: msg, Context: []string{"cause=" + cause.Error()}}
}

func Is(err error, code Code) bool {
	e, ok := err.(*E)
	return ok && e.Code == code
}

func MissingAPIKey() *E {
	return New(CodeAuthMissing, "LINEAR_API_KEY is not set").
		WithHint("Get your API key at https://linear.app/settings/api\nthen: export LINEAR_API_KEY=lin_api_xxxx")
}

func IssueNotFound(id string) *E {
	return New(CodeNotFound, fmt.Sprintf("issue %q not found", id)).
		WithHint("Check the identifier (e.g. ABC-123) and try again").
		WithCtx("issue_id=" + id)
}

func InvalidStatus(alias string) *E {
	return New(CodeInvalidInput, fmt.Sprintf("unknown status %q", alias)).
		WithHint("Valid statuses: todo, doing, done, cancelled").
		WithCtx("provided=" + alias)
}

func CommentRequired() *E {
	return New(CodeInvalidInput, "a comment is required when updating status").
		WithHint("Usage: linear update <id> <status> \"<comment>\"\nExample: linear update ABC-123 done \"Deployed to production\"")
}

func NotInGitRepo() *E {
	return New(CodeNoGitRepo, "not in a git repository").
		WithHint("Run from within a git repository for project-scoped issues.\nRun `linear init` to set your team, `linear config` for language and ping URL.")
}

func NetworkError(cause error) *E {
	return Wrap(CodeNetworkFailed, "failed to reach Linear API", cause).
		WithHint("Check your network connection and try again")
}

func GraphQLError(msg string) *E {
	return New(CodeAPIError, "Linear API error: "+msg).
		WithHint("Check that your API key has the required scopes at https://linear.app/settings/api")
}
