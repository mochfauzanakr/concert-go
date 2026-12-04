package handler

import (
	"concert-go/internal/domain/model"
	"concert-go/internal/middleware"
	"concert-go/internal/usecase"
	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
)

type TicketHandler struct {
	ticketUsecase *usecase.TicketUsecase
}

func NewTicketHandler(ticketUsecase *usecase.TicketUsecase) *TicketHandler {
	return &TicketHandler{ticketUsecase: ticketUsecase}
}

func (h *TicketHandler) GetEventTicketTypes(c *gin.Context) {
	eventID, ok := parseUUIDParam(c, "id", "event ID")
	if !ok {
		return
	}

	var session *model.UserSession
	if sess, exists := middleware.GetUserSession(c); exists {
		session = sess
	}

	res, err := h.ticketUsecase.GetEventTicketTypes(c.Request.Context(), eventID, session)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Ticket types fetched successfully", res, nil)
}
