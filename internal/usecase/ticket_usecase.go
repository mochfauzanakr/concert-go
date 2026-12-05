package usecase

import (
	"context"
	"strings"
	"time"

	"concert-go/internal/domain/entity"
	"concert-go/internal/domain/model"
	"concert-go/internal/domain/payload/request"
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

type parsedTicketTypeInput struct {
	name         string
	description  *string
	seatingType  string
	onlineQuota  int
	offlineQuota *int
}

func validateTicketTypeInput(req request.UpsertTicketTypeRequest) (*parsedTicketTypeInput, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, exception.BadRequest("ticket type name is required")
	}
	if len(name) > 100 {
		return nil, exception.BadRequest("ticket type name cannot exceed 100 characters")
	}

	var desc *string
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	seatingType := strings.ToUpper(strings.TrimSpace(req.SeatingType))
	if seatingType == "" {
		seatingType = entity.SeatingTypeArea
	}
	if seatingType != entity.SeatingTypeArea && seatingType != entity.SeatingTypeSeated {
		return nil, exception.BadRequest("seatingType must be AREA or SEATED")
	}

	if req.OnlineQuota <= 0 {
		return nil, exception.BadRequest("onlineQuota must be greater than 0")
	}
	if req.OfflineQuota != nil && *req.OfflineQuota < 0 {
		return nil, exception.BadRequest("offlineQuota cannot be negative")
	}

	return &parsedTicketTypeInput{
		name:         name,
		description:  desc,
		seatingType:  seatingType,
		onlineQuota:  req.OnlineQuota,
		offlineQuota: req.OfflineQuota,
	}, nil
}

func (u *TicketUsecase) requireEditableEventForLead(ctx context.Context, organizerID, eventID uuid.UUID) (*entity.Event, error) {
	ev, err := u.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if ev == nil {
		return nil, exception.NotFound("event not found")
	}
	if ev.OrganizerID != organizerID {
		return nil, exception.Forbidden("only the lead organizer can manage ticket types for this event")
	}
	if ev.Status == entity.EventStatusCompleted || ev.Status == entity.EventStatusCancelled {
		return nil, exception.UnprocessableEntity("cannot modify ticket types for a completed or cancelled event")
	}
	return ev, nil
}

// CreateTicketType creates a new ticket type and initializes its channel-based inventory records atomically.
func (u *TicketUsecase) CreateTicketType(
	ctx context.Context,
	organizerID uuid.UUID,
	eventID uuid.UUID,
	req request.UpsertTicketTypeRequest,
) (*response.TicketTypeResponse, error) {
	ev, err := u.requireEditableEventForLead(ctx, organizerID, eventID)
	if err != nil {
		return nil, err
	}

	parsed, err := validateTicketTypeInput(req)
	if err != nil {
		return nil, err
	}

	offlineQuota := 0
	if parsed.offlineQuota != nil {
		offlineQuota = *parsed.offlineQuota
	}
	if ev.InventoryMode == entity.InventoryModeOnlineOnly && offlineQuota > 0 {
		return nil, exception.BadRequest("offlineQuota is not allowed for ONLINE_ONLY events")
	}

	tt := &entity.TicketType{
		ID:          uuid.New(),
		EventID:     eventID,
		Name:        parsed.name,
		Description: parsed.description,
		SeatingType: parsed.seatingType,
	}
	inventories := []*entity.Inventory{
		{
			ID:           uuid.New(),
			TicketTypeID: tt.ID,
			Channel:      entity.InventoryChannelOnline,
			Quota:        parsed.onlineQuota,
		},
	}
	if ev.InventoryMode == entity.InventoryModeDualChannel {
		inventories = append(inventories, &entity.Inventory{
			ID:           uuid.New(),
			TicketTypeID: tt.ID,
			Channel:      entity.InventoryChannelOffline,
			Quota:        offlineQuota,
		})
	}

	if err := u.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := u.ticketRepo.CreateTicketType(txCtx, tt); err != nil {
			return err
		}
		for _, inv := range inventories {
			if err := u.ticketRepo.CreateInventory(txCtx, inv); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	res := buildTicketTypeResponse(tt, inventories, nil, true, time.Now())
	return &res, nil
}

// UpdateTicketType updates ticket type attributes and channel quotas while enforcing sales and seat invariants.
func (u *TicketUsecase) UpdateTicketType(
	ctx context.Context,
	organizerID uuid.UUID,
	eventID uuid.UUID,
	ticketTypeID uuid.UUID,
	req request.UpsertTicketTypeRequest,
) (*response.TicketTypeResponse, error) {
	ev, err := u.requireEditableEventForLead(ctx, organizerID, eventID)
	if err != nil {
		return nil, err
	}

	tt, err := u.ticketRepo.FindTicketTypeByID(ctx, ticketTypeID)
	if err != nil {
		return nil, err
	}
	if tt == nil || tt.EventID != eventID {
		return nil, exception.NotFound("ticket type not found")
	}

	parsed, err := validateTicketTypeInput(req)
	if err != nil {
		return nil, err
	}

	if ev.InventoryMode == entity.InventoryModeOnlineOnly && parsed.offlineQuota != nil && *parsed.offlineQuota > 0 {
		return nil, exception.BadRequest("offlineQuota is not allowed for ONLINE_ONLY events")
	}

	existingInvs, err := u.ticketRepo.FindInventoriesByTicketTypeID(ctx, tt.ID)
	if err != nil {
		return nil, err
	}
	seatCount, err := u.ticketRepo.CountSeatsByTicketTypeID(ctx, tt.ID)
	if err != nil {
		return nil, err
	}

	var onlineUsed, offlineUsed int
	for _, inv := range existingInvs {
		used := inv.Sold + inv.Reserved
		switch inv.Channel {
		case entity.InventoryChannelOnline:
			onlineUsed = used
		case entity.InventoryChannelOffline:
			offlineUsed = used
		}
	}

	if tt.SeatingType != parsed.seatingType && (seatCount > 0 || onlineUsed+offlineUsed > 0) {
		return nil, exception.UnprocessableEntity("cannot change seatingType after seats are generated or tickets are sold or reserved")
	}

	minOnline := max(onlineUsed, seatCount)
	if parsed.onlineQuota < minOnline {
		return nil, exception.UnprocessableEntity("onlineQuota cannot be less than sold, reserved, or generated seats")
	}
	if ev.InventoryMode == entity.InventoryModeDualChannel && parsed.offlineQuota != nil && *parsed.offlineQuota < offlineUsed {
		return nil, exception.UnprocessableEntity("offlineQuota cannot be less than sold or reserved offline tickets")
	}

	tt.Name = parsed.name
	tt.Description = parsed.description
	tt.SeatingType = parsed.seatingType

	var updatedInvs []*entity.Inventory
	var phases []*entity.PricingPhase
	if err := u.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := u.ticketRepo.UpdateTicketType(txCtx, tt); err != nil {
			return err
		}
		if _, err := u.ticketRepo.UpsertInventoryQuota(txCtx, tt.ID, entity.InventoryChannelOnline, parsed.onlineQuota); err != nil {
			return err
		}
		if ev.InventoryMode == entity.InventoryModeDualChannel && parsed.offlineQuota != nil {
			if _, err := u.ticketRepo.UpsertInventoryQuota(txCtx, tt.ID, entity.InventoryChannelOffline, *parsed.offlineQuota); err != nil {
				return err
			}
		}
		updatedInvs, err = u.ticketRepo.FindInventoriesByTicketTypeID(txCtx, tt.ID)
		if err != nil {
			return err
		}
		phases, err = u.ticketRepo.FindPricingPhasesByTicketTypeIDs(txCtx, []uuid.UUID{tt.ID})
		return err
	}); err != nil {
		return nil, err
	}

	res := buildTicketTypeResponse(tt, updatedInvs, phases, true, time.Now())
	return &res, nil
}

// DeleteTicketType atomically deletes a ticket type and its child seats, pricing phases, and inventories when unsold.
func (u *TicketUsecase) DeleteTicketType(
	ctx context.Context,
	organizerID uuid.UUID,
	eventID uuid.UUID,
	ticketTypeID uuid.UUID,
) error {
	if _, err := u.requireEditableEventForLead(ctx, organizerID, eventID); err != nil {
		return err
	}

	tt, err := u.ticketRepo.FindTicketTypeByID(ctx, ticketTypeID)
	if err != nil {
		return err
	}
	if tt == nil || tt.EventID != eventID {
		return exception.NotFound("ticket type not found")
	}

	inventories, err := u.ticketRepo.FindInventoriesByTicketTypeID(ctx, tt.ID)
	if err != nil {
		return err
	}
	for _, inv := range inventories {
		if inv.Sold > 0 || inv.Reserved > 0 {
			return exception.UnprocessableEntity("cannot delete ticket type with sold or reserved tickets")
		}
	}

	return u.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := u.ticketRepo.DeleteSeatsByTicketTypeID(txCtx, tt.ID); err != nil {
			return err
		}
		if err := u.ticketRepo.DeletePricingPhasesByTicketTypeID(txCtx, tt.ID); err != nil {
			return err
		}
		if err := u.ticketRepo.DeleteInventoriesByTicketTypeID(txCtx, tt.ID); err != nil {
			return err
		}
		return u.ticketRepo.DeleteTicketType(txCtx, tt.ID)
	})
}
