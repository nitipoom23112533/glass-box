package state

import (
	"github.com/google/uuid"
)

type Message struct {
	ID   string
	Role string // user | assistant
	Text string
}

type ResearchGoal struct {
	Text string
}

type Status struct {
	Stage string // interview | summarize | completed
}

type Signal struct {
	Name       string
	Value      string
	Confidence float64
}

type ConversationState struct {
	ID           string
	Insights     map[string]Insight
	History      []Message
	ResearchGoal ResearchGoal
	Status       Status
}

func NewUserMessage(id, text string) Message {
	return Message{ID: id, Role: "user", Text: text}
}

func NewAssistantMessage(id, text string) Message {
	return Message{ID: id, Role: "assistant", Text: text}
}

func (s *ConversationState) AppendUserMessage(msg string) string {
	id := uuid.New().String()
	s.History = append(s.History, NewUserMessage(id, msg))
	return id
}

func (s *ConversationState) AppendAssistantMessage(msg string) string {
	id := uuid.New().String()
	s.History = append(s.History, NewAssistantMessage(id, msg))
	return id
}

func (s *ConversationState) LastAssistantMessage() string {
	for i := len(s.History) - 1; i >= 0; i-- {
		if s.History[i].Role == "assistant" {
			return s.History[i].Text
		}
	}
	return ""
}

func (s *ConversationState) UpdateInsights(signals []Signal, msgID string) {
	if s.Insights == nil {
		s.Insights = map[string]Insight{}
	}
	for _, sig := range signals {
		s.Insights[sig.Name] = Insight{Value: sig.Value, Confidence: sig.Confidence}
	}
}

func (s *ConversationState) MarkCompleted() {
	s.Status.Stage = "completed"
}
