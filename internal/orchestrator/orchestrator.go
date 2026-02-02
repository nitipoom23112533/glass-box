package orchestrator

import (
	"context"
	"glass-box-back-end/internal/llm"
	"glass-box-back-end/internal/models"
	"glass-box-back-end/internal/repository"
	"glass-box-back-end/internal/state"
)

type Orchestrator struct {
	repo        repository.ConversationRepository
	interviewer *llm.Interviewer
	extractor   *llm.Extractor
	decider     *llm.Decider
	summarizer  *llm.Summarizer
}

func NewOrchestrator() *Orchestrator {
	return &Orchestrator{
		repo:        repository.NewConversationRepo(),
		interviewer: &llm.Interviewer{},
		extractor:   &llm.Extractor{Client: &llm.LLMClient{}},
		decider:     &llm.Decider{},
		summarizer:  &llm.Summarizer{},
	}
}

func (o *Orchestrator) HandleMessage(
	ctx context.Context,
	req *models.UserMessageRequest,
) (*models.AssistantResponse, error) {

	st, _ := o.repo.LoadState(req.ConversationID)

	msgID := st.AppendUserMessage(req.Message)

	signals := []state.Signal{}
	if o.extractor != nil {
		// extractor expects state package type; extract returns llm.Signal
		// we convert to state.Signal via UpdateInsights which expects llm.Signal-like
		// but UpdateInsights takes []llm.Signal through Signal alias in state package usage
		signals = o.extractor.Extract(ctx, req.Message, st)
	}
	st.UpdateInsights(signals, msgID)

	decision := llm.Decision{Action: "summarize"}
	if o.decider != nil {
		decision = o.decider.Decide(st)
	}

	switch decision.Action {
	case "ask":
		question := ""
		if o.interviewer != nil {
			question = o.interviewer.Ask(ctx, st, decision.Target)
		}
		st.AppendAssistantMessage(question)

	case "summarize":
		summary := ""
		if o.summarizer != nil {
			summary = o.summarizer.Generate(ctx, st)
		}
		st.MarkCompleted()
		st.AppendAssistantMessage(summary)
	}

	o.repo.SaveState(st)

	return &models.AssistantResponse{
		Message: st.LastAssistantMessage(),
		Status:  st.Status.Stage,
	}, nil
}
