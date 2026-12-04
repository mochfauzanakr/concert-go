package handler

import (
	"concert-go/internal/domain/model"
	"concert-go/internal/middleware"
	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func requireSession(c *gin.Context) (*model.UserSession, bool) {
	session, ok := middleware.GetUserSession(c)
	if !ok || session == nil {
		util.RespondUnauthorized(c, "Unauthorized")
		return nil, false
	}
	return session, true
}

func parseUUIDParam(c *gin.Context, paramName, label string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(paramName))
	if err != nil {
		util.RespondBadRequest(c, "Invalid "+label+" format", err.Error())
		return uuid.Nil, false
	}
	return id, true
}
