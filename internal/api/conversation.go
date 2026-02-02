package api

import (
	"glass-box-back-end/internal/models"
	"glass-box-back-end/internal/orchestrator"

	"github.com/labstack/echo/v4"
)

type ConversationRoute struct {
}

func NewConversationRoute() *ConversationRoute {
	return &ConversationRoute{}
}

func (cr *ConversationRoute) Group(g *echo.Group) {
	g.POST("/user-messages", cr.userMessages)

}

func (cr *ConversationRoute) userMessages(c echo.Context) error {

	req := new(models.UserMessageRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(400, err)
	}

	ctx := c.Request().Context()

	// create a new orchestrator instance (simple DI)
	orch := orchestrator.NewOrchestrator()

	response, err := orch.HandleMessage(ctx, req)
	if err != nil {
		return c.JSON(500, err)
	}

	return c.JSON(200, response)
}
