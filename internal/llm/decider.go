package llm

import "glass-box-back-end/internal/state"

func (d *Decider) Decide(
    state *state.ConversationState,
) Decision {

    for dim, v := range state.Insights {
        if v.Confidence < 0.8 {
            return Decision{Action: "ask", Target: dim}
        }
    }
    return Decision{Action: "summarize"}
}