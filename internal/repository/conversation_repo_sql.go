package repository

import "glass-box-back-end/internal/state"

func (r *ConversationRepo) LoadState(id string) (*state.ConversationState, error) {
	assembledState := &state.ConversationState{
		ID:           id,
		Insights:     map[string]state.Insight{},
		History:      []state.Message{},
		ResearchGoal: state.ResearchGoal{},
		Status:       state.Status{Stage: "interview"},
	}
	return assembledState, nil
}

func (r *ConversationRepo) SaveState(s *state.ConversationState) error {
	// no-op in-memory save for now
	return nil
}
