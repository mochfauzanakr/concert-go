package repository

import (
	"context"

	"concert-go/internal/domain/entity"

	"github.com/google/uuid"
)

type TicketRepository interface {
	CreateTicketType(ctx context.Context, tt *entity.TicketType) error
	FindTicketTypeByID(ctx context.Context, id uuid.UUID) (*entity.TicketType, error)
	FindTicketTypesByEventID(ctx context.Context, eventID uuid.UUID) ([]*entity.TicketType, error)
	UpdateTicketType(ctx context.Context, tt *entity.TicketType) error
	DeleteTicketType(ctx context.Context, id uuid.UUID) error

	CreateInventory(ctx context.Context, inv *entity.Inventory) error
	UpsertInventoryQuota(ctx context.Context, ticketTypeID uuid.UUID, channel string, quota int) (*entity.Inventory, error)
	FindInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) ([]*entity.Inventory, error)
	FindInventoriesByTicketTypeIDs(ctx context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.Inventory, error)
	DeleteInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error
	HasOfflineSalesByEventID(ctx context.Context, eventID uuid.UUID) (bool, error)
	DeleteOfflineInventoriesByEventID(ctx context.Context, eventID uuid.UUID) error

	FindPricingPhasesByTicketTypeIDs(ctx context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.PricingPhase, error)
	DeletePricingPhasesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error

	CountSeatsByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) (int, error)
	DeleteSeatsByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error
}
