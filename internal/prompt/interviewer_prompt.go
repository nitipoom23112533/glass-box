package prompt

import (
	"fmt"

	"glass-box-back-end/internal/state"
)

func BuildInterviewerPrompt(
	s *state.ConversationState,
	target string,
) string {
	return fmt.Sprintf(
		"Ask a natural question to understand %s",
		target,
	)
}
