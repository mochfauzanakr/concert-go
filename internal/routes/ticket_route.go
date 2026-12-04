package routes

import (
	"concert-go/internal/handler"
	"concert-go/internal/middleware"
	"concert-go/internal/repository"

	"github.com/gin-gonic/gin"
)

// TicketRoute registers ticket type and inventory endpoints under /api/events/:id.
func TicketRoute(api *gin.RouterGroup, ticketHandler *handler.TicketHandler, jwtSecret string, _ repository.RoleRepository) {
	api.GET("/events/:id/ticket-types", middleware.OptionalAuthMiddleware(jwtSecret), ticketHandler.GetEventTicketTypes)
}
