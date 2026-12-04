package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type InventoryResponse struct {
	ID        uuid.UUID `json:"id"`
	Channel   string    `json:"channel"`
	Quota     int       `json:"quota"`
	Sold      int       `json:"sold"`
	Reserved  int       `json:"reserved"`
	Available int       `json:"available"`
}

type PricingPhaseResponse struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Price    decimal.Decimal `json:"price"`
	Quota    *int            `json:"quota"`
	Sold     int             `json:"sold"`
	StartAt  time.Time       `json:"startAt"`
	EndAt    time.Time       `json:"endAt"`
	IsActive bool            `json:"isActive"`
}

type TicketTypeResponse struct {
	ID             uuid.UUID              `json:"id"`
	EventID        uuid.UUID              `json:"eventId"`
	Name           string                 `json:"name"`
	Description    *string                `json:"description,omitempty"`
	SeatingType    string                 `json:"seatingType"`
	AvailableCount int                    `json:"availableCount"`
	Inventories    []InventoryResponse    `json:"inventories,omitempty"`
	PricingPhases  []PricingPhaseResponse `json:"pricingPhases"`
	CreatedAt      time.Time              `json:"createdAt"`
	UpdatedAt      time.Time              `json:"updatedAt"`
}
