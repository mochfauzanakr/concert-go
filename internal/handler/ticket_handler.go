package handler

import (
	"concert-go/internal/domain/model"
	"concert-go/internal/domain/payload/request"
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

func (h *TicketHandler) CreateTicketType(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	eventID, ok := parseUUIDParam(c, "id", "event ID")
	if !ok {
		return
	}

	var req request.UpsertTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	res, err := h.ticketUsecase.CreateTicketType(c.Request.Context(), session.UserID, eventID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondCreated(c, "Ticket type created successfully", res)
}

func (h *TicketHandler) UpdateTicketType(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	eventID, ok := parseUUIDParam(c, "id", "event ID")
	if !ok {
		return
	}

	ticketTypeID, ok := parseUUIDParam(c, "ticketTypeId", "ticket type ID")
	if !ok {
		return
	}

	var req request.UpsertTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	res, err := h.ticketUsecase.UpdateTicketType(c.Request.Context(), session.UserID, eventID, ticketTypeID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Ticket type updated successfully", res, nil)
}

func (h *TicketHandler) DeleteTicketType(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	eventID, ok := parseUUIDParam(c, "id", "event ID")
	if !ok {
		return
	}

	ticketTypeID, ok := parseUUIDParam(c, "ticketTypeId", "ticket type ID")
	if !ok {
		return
	}

	if err := h.ticketUsecase.DeleteTicketType(c.Request.Context(), session.UserID, eventID, ticketTypeID); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Ticket type deleted successfully", nil, nil)
}
