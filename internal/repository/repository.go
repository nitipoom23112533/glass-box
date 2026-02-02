package repository

import "glass-box-back-end/internal/state"

type ConversationRepository interface {
    LoadState(conversationID string) (*state.ConversationState, error)
    SaveState(state *state.ConversationState) error
}

type ConversationRepo struct{}

func NewConversationRepo() *ConversationRepo {
    return &ConversationRepo{}
}