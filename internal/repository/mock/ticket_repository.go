package mock

import (
	"context"
	"sort"
	"sync"
	"time"

	"concert-go/internal/domain/entity"

	"github.com/google/uuid"
)

// TicketRepositoryMock is an in-memory thread-safe implementation of repository.TicketRepository.
type TicketRepositoryMock struct {
	mu            sync.RWMutex
	ticketTypes   map[uuid.UUID]*entity.TicketType
	inventories   map[uuid.UUID]*entity.Inventory
	pricingPhases map[uuid.UUID]*entity.PricingPhase
	seats         map[uuid.UUID]*entity.Seat
}

// NewTicketRepositoryMock creates a new in-memory mock TicketRepository.
func NewTicketRepositoryMock() *TicketRepositoryMock {
	return &TicketRepositoryMock{
		ticketTypes:   make(map[uuid.UUID]*entity.TicketType),
		inventories:   make(map[uuid.UUID]*entity.Inventory),
		pricingPhases: make(map[uuid.UUID]*entity.PricingPhase),
		seats:         make(map[uuid.UUID]*entity.Seat),
	}
}

// SeedTicketType inserts or replaces a ticket type in the mock store for testing.
func (m *TicketRepositoryMock) SeedTicketType(tt *entity.TicketType) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tt.ID == uuid.Nil {
		tt.ID = uuid.New()
	}
	now := time.Now()
	if tt.CreatedAt.IsZero() {
		tt.CreatedAt = now
	}
	if tt.UpdatedAt.IsZero() {
		tt.UpdatedAt = now
	}
	copyTT := *tt
	m.ticketTypes[tt.ID] = &copyTT
}

// SeedInventory inserts or replaces an inventory record in the mock store for testing.
func (m *TicketRepositoryMock) SeedInventory(inv *entity.Inventory) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if inv.ID == uuid.Nil {
		inv.ID = uuid.New()
	}
	now := time.Now()
	if inv.CreatedAt.IsZero() {
		inv.CreatedAt = now
	}
	if inv.UpdatedAt.IsZero() {
		inv.UpdatedAt = now
	}
	copyInv := *inv
	m.inventories[inv.ID] = &copyInv
}

// SeedPricingPhase inserts or replaces a pricing phase in the mock store for testing.
func (m *TicketRepositoryMock) SeedPricingPhase(phase *entity.PricingPhase) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if phase.ID == uuid.Nil {
		phase.ID = uuid.New()
	}
	now := time.Now()
	if phase.CreatedAt.IsZero() {
		phase.CreatedAt = now
	}
	if phase.UpdatedAt.IsZero() {
		phase.UpdatedAt = now
	}
	copyPhase := *phase
	m.pricingPhases[phase.ID] = &copyPhase
}

// SeedSeat inserts or replaces a seat record in the mock store for testing.
func (m *TicketRepositoryMock) SeedSeat(seat *entity.Seat) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if seat.ID == uuid.Nil {
		seat.ID = uuid.New()
	}
	now := time.Now()
	if seat.CreatedAt.IsZero() {
		seat.CreatedAt = now
	}
	if seat.UpdatedAt.IsZero() {
		seat.UpdatedAt = now
	}
	copySeat := *seat
	m.seats[seat.ID] = &copySeat
}

func (m *TicketRepositoryMock) CreateTicketType(ctx context.Context, tt *entity.TicketType) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tt.ID == uuid.Nil {
		tt.ID = uuid.New()
	}
	now := time.Now()
	if tt.CreatedAt.IsZero() {
		tt.CreatedAt = now
	}
	if tt.UpdatedAt.IsZero() {
		tt.UpdatedAt = now
	}
	prev, existed := m.ticketTypes[tt.ID]
	copyTT := *tt
	m.ticketTypes[tt.ID] = &copyTT

	ttID := tt.ID
	registerRollback(ctx, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if existed {
			m.ticketTypes[ttID] = prev
		} else {
			delete(m.ticketTypes, ttID)
		}
	})
	return nil
}

func (m *TicketRepositoryMock) FindTicketTypeByID(_ context.Context, id uuid.UUID) (*entity.TicketType, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tt, ok := m.ticketTypes[id]
	if !ok {
		return nil, nil
	}
	copyTT := *tt
	return &copyTT, nil
}

func (m *TicketRepositoryMock) FindTicketTypesByEventID(_ context.Context, eventID uuid.UUID) ([]*entity.TicketType, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*entity.TicketType
	for _, tt := range m.ticketTypes {
		if tt.EventID == eventID {
			copyTT := *tt
			result = append(result, &copyTT)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].ID.String() < result[j].ID.String()
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result, nil
}

func (m *TicketRepositoryMock) UpdateTicketType(ctx context.Context, tt *entity.TicketType) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	prev, existed := m.ticketTypes[tt.ID]
	tt.UpdatedAt = time.Now()
	copyTT := *tt
	m.ticketTypes[tt.ID] = &copyTT

	ttID := tt.ID
	registerRollback(ctx, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if existed {
			m.ticketTypes[ttID] = prev
		} else {
			delete(m.ticketTypes, ttID)
		}
	})
	return nil
}

func (m *TicketRepositoryMock) DeleteTicketType(ctx context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	prev, existed := m.ticketTypes[id]
	delete(m.ticketTypes, id)
	if existed {
		registerRollback(ctx, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.ticketTypes[id] = prev
		})
	}
	return nil
}

func (m *TicketRepositoryMock) CreateInventory(ctx context.Context, inv *entity.Inventory) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if inv.ID == uuid.Nil {
		inv.ID = uuid.New()
	}
	now := time.Now()
	if inv.CreatedAt.IsZero() {
		inv.CreatedAt = now
	}
	if inv.UpdatedAt.IsZero() {
		inv.UpdatedAt = now
	}
	prev, existed := m.inventories[inv.ID]
	copyInv := *inv
	m.inventories[inv.ID] = &copyInv

	invID := inv.ID
	registerRollback(ctx, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if existed {
			m.inventories[invID] = prev
		} else {
			delete(m.inventories, invID)
		}
	})
	return nil
}

func (m *TicketRepositoryMock) UpsertInventoryQuota(ctx context.Context, ticketTypeID uuid.UUID, channel string, quota int) (*entity.Inventory, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for id, existing := range m.inventories {
		if existing.TicketTypeID == ticketTypeID && existing.Channel == channel {
			prev := *existing
			existing.Quota = quota
			existing.UpdatedAt = now
			copyInv := *existing

			invID := id
			registerRollback(ctx, func() {
				m.mu.Lock()
				defer m.mu.Unlock()
				m.inventories[invID] = &prev
			})
			return &copyInv, nil
		}
	}

	inv := &entity.Inventory{
		ID:           uuid.New(),
		TicketTypeID: ticketTypeID,
		Channel:      channel,
		Quota:        quota,
		Sold:         0,
		Reserved:     0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	copyInv := *inv
	m.inventories[inv.ID] = &copyInv

	invID := inv.ID
	registerRollback(ctx, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.inventories, invID)
	})
	return inv, nil
}

func (m *TicketRepositoryMock) FindInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) ([]*entity.Inventory, error) {
	return m.FindInventoriesByTicketTypeIDs(ctx, []uuid.UUID{ticketTypeID})
}

func (m *TicketRepositoryMock) FindInventoriesByTicketTypeIDs(_ context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.Inventory, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	idSet := make(map[uuid.UUID]struct{}, len(ticketTypeIDs))
	for _, id := range ticketTypeIDs {
		idSet[id] = struct{}{}
	}

	var result []*entity.Inventory
	for _, inv := range m.inventories {
		if _, ok := idSet[inv.TicketTypeID]; ok {
			copyInv := *inv
			result = append(result, &copyInv)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Channel < result[j].Channel
	})
	return result, nil
}

func (m *TicketRepositoryMock) DeleteInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := make(map[uuid.UUID]*entity.Inventory)
	for id, inv := range m.inventories {
		if inv.TicketTypeID == ticketTypeID {
			removed[id] = inv
			delete(m.inventories, id)
		}
	}
	if len(removed) > 0 {
		registerRollback(ctx, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			for id, inv := range removed {
				m.inventories[id] = inv
			}
		})
	}
	return nil
}

func (m *TicketRepositoryMock) HasOfflineSalesByEventID(_ context.Context, eventID uuid.UUID) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, inv := range m.inventories {
		if inv.Channel != entity.InventoryChannelOffline {
			continue
		}
		if inv.Sold == 0 && inv.Reserved == 0 {
			continue
		}
		if tt, ok := m.ticketTypes[inv.TicketTypeID]; ok && tt.EventID == eventID {
			return true, nil
		}
	}
	return false, nil
}

func (m *TicketRepositoryMock) DeleteOfflineInventoriesByEventID(ctx context.Context, eventID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := make(map[uuid.UUID]*entity.Inventory)
	for id, inv := range m.inventories {
		if inv.Channel != entity.InventoryChannelOffline {
			continue
		}
		if tt, ok := m.ticketTypes[inv.TicketTypeID]; ok && tt.EventID == eventID {
			removed[id] = inv
			delete(m.inventories, id)
		}
	}
	if len(removed) > 0 {
		registerRollback(ctx, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			for id, inv := range removed {
				m.inventories[id] = inv
			}
		})
	}
	return nil
}

func (m *TicketRepositoryMock) FindPricingPhasesByTicketTypeIDs(_ context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.PricingPhase, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	idSet := make(map[uuid.UUID]struct{}, len(ticketTypeIDs))
	for _, id := range ticketTypeIDs {
		idSet[id] = struct{}{}
	}

	var result []*entity.PricingPhase
	for _, p := range m.pricingPhases {
		if _, ok := idSet[p.TicketTypeID]; ok {
			copyPhase := *p
			result = append(result, &copyPhase)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].StartAt.Equal(result[j].StartAt) {
			return result[i].ID.String() < result[j].ID.String()
		}
		return result[i].StartAt.Before(result[j].StartAt)
	})
	return result, nil
}

func (m *TicketRepositoryMock) DeletePricingPhasesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := make(map[uuid.UUID]*entity.PricingPhase)
	for id, p := range m.pricingPhases {
		if p.TicketTypeID == ticketTypeID {
			removed[id] = p
			delete(m.pricingPhases, id)
		}
	}
	if len(removed) > 0 {
		registerRollback(ctx, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			for id, p := range removed {
				m.pricingPhases[id] = p
			}
		})
	}
	return nil
}

func (m *TicketRepositoryMock) CountSeatsByTicketTypeID(_ context.Context, ticketTypeID uuid.UUID) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := 0
	for _, s := range m.seats {
		if s.TicketTypeID == ticketTypeID {
			count++
		}
	}
	return count, nil
}

func (m *TicketRepositoryMock) DeleteSeatsByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := make(map[uuid.UUID]*entity.Seat)
	for id, s := range m.seats {
		if s.TicketTypeID == ticketTypeID {
			removed[id] = s
			delete(m.seats, id)
		}
	}
	if len(removed) > 0 {
		registerRollback(ctx, func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			for id, s := range removed {
				m.seats[id] = s
			}
		})
	}
	return nil
}
