package models

type UserMessageRequest struct {
    ConversationID string `json:"conversation_id"`
    Message        string `json:"message"`
}

type AssistantResponse struct {
    Message string `json:"message"`
    Status  string `json:"status"` // interview | summarize | completed
}
