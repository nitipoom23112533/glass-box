package llm

import (
	"context"
	"glass-box-back-end/internal/prompt"
	"glass-box-back-end/internal/state"
)

func (e *Extractor) Extract(
	ctx context.Context,
	message string,
	conv *state.ConversationState,
) []state.Signal {

	p := prompt.BuildExtractorPrompt(message)
	raw := ""
	if e.Client != nil {
		raw = e.Client.Call(ctx, p)
	}

	return ParseSignals(raw)
}
