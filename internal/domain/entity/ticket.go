package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	SeatingTypeArea   = "AREA"
	SeatingTypeSeated = "SEATED"

	InventoryChannelOnline  = "ONLINE"
	InventoryChannelOffline = "OFFLINE"

	SeatStatusAvailable = "AVAILABLE"
	SeatStatusReserved  = "RESERVED"
	SeatStatusSold      = "SOLD"
)

type TicketType struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EventID     uuid.UUID `gorm:"column:event_id;type:uuid;not null;index" json:"eventId"`
	Name        string    `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Description *string   `gorm:"column:description;type:text" json:"description,omitempty"`
	SeatingType string    `gorm:"column:seating_type;type:varchar(20);not null;default:'AREA'" json:"seatingType"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

type PricingPhase struct {
	ID           uuid.UUID       `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketTypeID uuid.UUID       `gorm:"column:ticket_type_id;type:uuid;not null;index" json:"ticketTypeId"`
	Name         string          `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Price        decimal.Decimal `gorm:"column:price;type:numeric(15,2);not null" json:"price"`
	Quota        *int            `gorm:"column:quota;type:int" json:"quota"`
	Sold         int             `gorm:"column:sold;type:int;not null;default:0" json:"sold"`
	StartAt      time.Time       `gorm:"column:start_at;not null" json:"startAt"`
	EndAt        time.Time       `gorm:"column:end_at;not null" json:"endAt"`
	CreatedAt    time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

type Inventory struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketTypeID uuid.UUID `gorm:"column:ticket_type_id;type:uuid;not null;uniqueIndex:idx_inventories_tt_channel" json:"ticketTypeId"`
	Channel      string    `gorm:"column:channel;type:varchar(20);not null;uniqueIndex:idx_inventories_tt_channel" json:"channel"`
	Quota        int       `gorm:"column:quota;type:int;not null;default:0" json:"quota"`
	Sold         int       `gorm:"column:sold;type:int;not null;default:0" json:"sold"`
	Reserved     int       `gorm:"column:reserved;type:int;not null;default:0" json:"reserved"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

type Seat struct {
	ID                uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketTypeID      uuid.UUID  `gorm:"column:ticket_type_id;type:uuid;not null;uniqueIndex:idx_seats_tt_label" json:"ticketTypeId"`
	RowLabel          string     `gorm:"column:row_label;type:varchar(20);not null" json:"rowLabel"`
	SeatNumber        int        `gorm:"column:seat_number;type:int;not null" json:"seatNumber"`
	Label             string     `gorm:"column:label;type:varchar(50);not null;uniqueIndex:idx_seats_tt_label" json:"label"`
	Status            string     `gorm:"column:status;type:varchar(20);not null;default:'AVAILABLE'" json:"status"`
	ReservedByOrderID *uuid.UUID `gorm:"column:reserved_by_order_id;type:uuid" json:"reservedByOrderId,omitempty"`
	ReservedUntil     *time.Time `gorm:"column:reserved_until" json:"reservedUntil,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}
