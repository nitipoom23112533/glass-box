package llm

import (
	"context"
	"glass-box-back-end/internal/state"
)

type LLMClient struct{}

func (c *LLMClient) Call(ctx context.Context, prompt string) string {
	return ""
}

type Extractor struct {
	Client *LLMClient
}

type Interviewer struct{}

type Decider struct{}

type Summarizer struct{}

func (i *Interviewer) Ask(ctx context.Context, s *state.ConversationState, target string) string {
	return "Can you tell me more about " + target + "?"
}

func (s *Summarizer) Generate(ctx context.Context, st *state.ConversationState) string {
	return "Summary: ..."
}

type Decision struct {
	Action string
	Target string
}

func ParseSignals(raw string) []state.Signal {
	return []state.Signal{}
}
