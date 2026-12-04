package usecase

import (
	"context"
	"time"

	"concert-go/internal/domain/entity"
	"concert-go/internal/domain/model"
	"concert-go/internal/domain/payload/response"
	"concert-go/internal/exception"
	"concert-go/internal/repository"

	"github.com/google/uuid"
)

type TicketUsecase struct {
	ticketRepo repository.TicketRepository
	eventRepo  repository.EventRepository
	roleRepo   repository.RoleRepository
	tx         repository.Transactor
}

func NewTicketUsecase(
	ticketRepo repository.TicketRepository,
	eventRepo repository.EventRepository,
	roleRepo repository.RoleRepository,
	tx repository.Transactor,
) *TicketUsecase {
	return &TicketUsecase{
		ticketRepo: ticketRepo,
		eventRepo:  eventRepo,
		roleRepo:   roleRepo,
		tx:         tx,
	}
}

func (u *TicketUsecase) isPrivilegedEventViewer(ctx context.Context, ev *entity.Event, session *model.UserSession) (bool, error) {
	if session == nil {
		return false, nil
	}
	if ev.OrganizerID == session.UserID {
		return true, nil
	}
	if session.RoleID != nil && u.roleRepo != nil {
		role, err := u.roleRepo.FindByID(ctx, *session.RoleID)
		if err != nil {
			return false, err
		}
		if role != nil && (role.Name == "ADMIN" || role.Name == "SUPER_ADMIN") {
			return true, nil
		}
	}
	coOrgs, err := u.eventRepo.FindCoOrganizersByEventID(ctx, ev.ID)
	if err != nil {
		return false, err
	}
	for _, co := range coOrgs {
		if co.UserID == session.UserID {
			return true, nil
		}
	}
	return false, nil
}

// GetEventTicketTypes returns ticket types for an event, tailoring inventory and pricing-phase visibility to the viewer role.
func (u *TicketUsecase) GetEventTicketTypes(ctx context.Context, eventID uuid.UUID, session *model.UserSession) ([]response.TicketTypeResponse, error) {
	ev, err := u.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if ev == nil {
		return nil, exception.NotFound("event not found")
	}

	privileged, err := u.isPrivilegedEventViewer(ctx, ev, session)
	if err != nil {
		return nil, err
	}
	if !privileged && ev.Status != entity.EventStatusPublished {
		return nil, exception.NotFound("event not found")
	}

	ticketTypes, err := u.ticketRepo.FindTicketTypesByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if len(ticketTypes) == 0 {
		return []response.TicketTypeResponse{}, nil
	}

	ids := make([]uuid.UUID, len(ticketTypes))
	for i, tt := range ticketTypes {
		ids[i] = tt.ID
	}

	inventories, err := u.ticketRepo.FindInventoriesByTicketTypeIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	invByTT := make(map[uuid.UUID][]*entity.Inventory, len(ticketTypes))
	for _, inv := range inventories {
		invByTT[inv.TicketTypeID] = append(invByTT[inv.TicketTypeID], inv)
	}

	phases, err := u.ticketRepo.FindPricingPhasesByTicketTypeIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	phaseByTT := make(map[uuid.UUID][]*entity.PricingPhase, len(ticketTypes))
	for _, p := range phases {
		phaseByTT[p.TicketTypeID] = append(phaseByTT[p.TicketTypeID], p)
	}

	now := time.Now()
	result := make([]response.TicketTypeResponse, 0, len(ticketTypes))
	for _, tt := range ticketTypes {
		result = append(result, buildTicketTypeResponse(tt, invByTT[tt.ID], phaseByTT[tt.ID], privileged, now))
	}
	return result, nil
}

func buildTicketTypeResponse(
	tt *entity.TicketType,
	inventories []*entity.Inventory,
	phases []*entity.PricingPhase,
	privileged bool,
	now time.Time,
) response.TicketTypeResponse {
	availableCount := 0
	var invRes []response.InventoryResponse
	if privileged {
		invRes = make([]response.InventoryResponse, 0, len(inventories))
	}

	for _, inv := range inventories {
		avail := max(0, inv.Quota-inv.Sold-inv.Reserved)
		if inv.Channel == entity.InventoryChannelOnline {
			availableCount = avail
		}
		if privileged {
			invRes = append(invRes, response.InventoryResponse{
				ID:        inv.ID,
				Channel:   inv.Channel,
				Quota:     inv.Quota,
				Sold:      inv.Sold,
				Reserved:  inv.Reserved,
				Available: avail,
			})
		}
	}

	phaseRes := make([]response.PricingPhaseResponse, 0, len(phases))
	for _, p := range phases {
		if !privileged && now.After(p.EndAt) {
			continue
		}
		phaseRes = append(phaseRes, response.PricingPhaseResponse{
			ID:       p.ID,
			Name:     p.Name,
			Price:    p.Price,
			Quota:    p.Quota,
			Sold:     p.Sold,
			StartAt:  p.StartAt,
			EndAt:    p.EndAt,
			IsActive: !now.Before(p.StartAt) && !now.After(p.EndAt),
		})
	}

	return response.TicketTypeResponse{
		ID:             tt.ID,
		EventID:        tt.EventID,
		Name:           tt.Name,
		Description:    tt.Description,
		SeatingType:    tt.SeatingType,
		AvailableCount: availableCount,
		Inventories:    invRes,
		PricingPhases:  phaseRes,
		CreatedAt:      tt.CreatedAt,
		UpdatedAt:      tt.UpdatedAt,
	}
}
