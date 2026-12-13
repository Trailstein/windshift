package services

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"windshift/internal/database"
	"windshift/internal/repository"
)

// AgentPRTrigger shares literal command boundaries between admission and reply stripping.
type AgentPRTrigger struct {
	token *regexp.Regexp
}

func LoadAgentPRTrigger(ctx context.Context, db database.Database, workspaceID int) (AgentPRTrigger, error) {
	token, err := repository.NewWorkspaceRepository(db).AgentPRTriggerToken(ctx, workspaceID)
	if err != nil {
		return AgentPRTrigger{}, err
	}
	return NewAgentPRTrigger(token), nil
}

func NewAgentPRTrigger(token string) AgentPRTrigger {
	return AgentPRTrigger{token: regexp.MustCompile(`(?i)` + regexp.QuoteMeta(token))}
}

// Keep commands distinct from file paths, longer commands and email addresses.
func commandBoundary(text string, start, end int) bool {
	before, _ := utf8.DecodeLastRuneInString(text[:start])
	after, _ := utf8.DecodeRuneInString(text[end:])
	if unicode.IsLetter(before) || unicode.IsNumber(before) || strings.ContainsRune("_.+-/@", before) {
		return false
	}
	if unicode.IsLetter(after) || unicode.IsNumber(after) || strings.ContainsRune("_+-/@", after) {
		return false
	}
	if after == '.' {
		next, _ := utf8.DecodeRuneInString(text[end+1:])
		return !unicode.IsLetter(next) && !unicode.IsNumber(next)
	}
	return true
}

func (t AgentPRTrigger) Matches(text string) bool {
	for _, loc := range t.token.FindAllStringIndex(text, -1) {
		if commandBoundary(text, loc[0], loc[1]) {
			return true
		}
	}
	return false
}

func (t AgentPRTrigger) Strip(text string) string {
	var b strings.Builder
	start := 0
	for _, loc := range t.token.FindAllStringIndex(text, -1) {
		if commandBoundary(text, loc[0], loc[1]) {
			b.WriteString(text[start:loc[0]])
			start = loc[1]
		}
	}
	if start == 0 {
		return text
	}
	b.WriteString(text[start:])
	return b.String()
}
