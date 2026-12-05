package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"concert-go/internal/domain/entity"
	"concert-go/internal/repository"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type ticketRepositoryImpl struct {
	db *sql.DB
}

// NewTicketRepository returns a pure SQL implementation of TicketRepository.
func NewTicketRepository(db *sql.DB) repository.TicketRepository {
	return &ticketRepositoryImpl{db: db}
}

func (r *ticketRepositoryImpl) CreateTicketType(ctx context.Context, tt *entity.TicketType) error {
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

	query := `
		INSERT INTO ticket_types (id, event_id, name, description, seating_type, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := execer(ctx, r.db).ExecContext(ctx, query,
		tt.ID, tt.EventID, tt.Name, tt.Description, tt.SeatingType, tt.CreatedAt, tt.UpdatedAt,
	)
	if err != nil {
		log.Printf("[SQL Error - TicketType Create] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) FindTicketTypeByID(ctx context.Context, id uuid.UUID) (*entity.TicketType, error) {
	query := `
		SELECT id, event_id, name, description, seating_type, created_at, updated_at
		FROM ticket_types
		WHERE id = $1
	`
	var tt entity.TicketType
	err := execer(ctx, r.db).QueryRowContext(ctx, query, id).Scan(
		&tt.ID, &tt.EventID, &tt.Name, &tt.Description, &tt.SeatingType, &tt.CreatedAt, &tt.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		log.Printf("[SQL Error - TicketType FindByID] %v", err)
		return nil, err
	}
	return &tt, nil
}

func (r *ticketRepositoryImpl) FindTicketTypesByEventID(ctx context.Context, eventID uuid.UUID) ([]*entity.TicketType, error) {
	query := `
		SELECT id, event_id, name, description, seating_type, created_at, updated_at
		FROM ticket_types
		WHERE event_id = $1
		ORDER BY created_at ASC, id ASC
	`
	rows, err := execer(ctx, r.db).QueryContext(ctx, query, eventID)
	if err != nil {
		log.Printf("[SQL Error - TicketType FindByEventID] %v", err)
		return nil, err
	}
	defer rows.Close()

	var result []*entity.TicketType
	for rows.Next() {
		var tt entity.TicketType
		if err := rows.Scan(&tt.ID, &tt.EventID, &tt.Name, &tt.Description, &tt.SeatingType, &tt.CreatedAt, &tt.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &tt)
	}
	return result, rows.Err()
}

func (r *ticketRepositoryImpl) UpdateTicketType(ctx context.Context, tt *entity.TicketType) error {
	tt.UpdatedAt = time.Now()
	query := `
		UPDATE ticket_types
		SET name = $1, description = $2, seating_type = $3, updated_at = $4
		WHERE id = $5
	`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, tt.Name, tt.Description, tt.SeatingType, tt.UpdatedAt, tt.ID)
	if err != nil {
		log.Printf("[SQL Error - TicketType Update] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) DeleteTicketType(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM ticket_types WHERE id = $1`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, id)
	if err != nil {
		log.Printf("[SQL Error - TicketType Delete] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) CreateInventory(ctx context.Context, inv *entity.Inventory) error {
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

	query := `
		INSERT INTO inventories (id, ticket_type_id, channel, quota, sold, reserved, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := execer(ctx, r.db).ExecContext(ctx, query,
		inv.ID, inv.TicketTypeID, inv.Channel, inv.Quota, inv.Sold, inv.Reserved, inv.CreatedAt, inv.UpdatedAt,
	)
	if err != nil {
		log.Printf("[SQL Error - Inventory Create] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) UpsertInventoryQuota(ctx context.Context, ticketTypeID uuid.UUID, channel string, quota int) (*entity.Inventory, error) {
	now := time.Now()
	query := `
		INSERT INTO inventories (id, ticket_type_id, channel, quota, sold, reserved, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 0, 0, $5, $5)
		ON CONFLICT (ticket_type_id, channel)
		DO UPDATE SET quota = EXCLUDED.quota, updated_at = EXCLUDED.updated_at
		RETURNING id, ticket_type_id, channel, quota, sold, reserved, created_at, updated_at
	`
	var inv entity.Inventory
	err := execer(ctx, r.db).QueryRowContext(ctx, query, uuid.New(), ticketTypeID, channel, quota, now).Scan(
		&inv.ID, &inv.TicketTypeID, &inv.Channel, &inv.Quota, &inv.Sold, &inv.Reserved, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		log.Printf("[SQL Error - Inventory UpsertQuota] %v", err)
		return nil, err
	}
	return &inv, nil
}

func (r *ticketRepositoryImpl) FindInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) ([]*entity.Inventory, error) {
	return r.FindInventoriesByTicketTypeIDs(ctx, []uuid.UUID{ticketTypeID})
}

func (r *ticketRepositoryImpl) FindInventoriesByTicketTypeIDs(ctx context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.Inventory, error) {
	if len(ticketTypeIDs) == 0 {
		return nil, nil
	}
	query := `
		SELECT id, ticket_type_id, channel, quota, sold, reserved, created_at, updated_at
		FROM inventories
		WHERE ticket_type_id = ANY($1::uuid[])
		ORDER BY channel ASC
	`
	rows, err := execer(ctx, r.db).QueryContext(ctx, query, pq.Array(uuidSliceToStrings(ticketTypeIDs)))
	if err != nil {
		log.Printf("[SQL Error - Inventory FindByTicketTypeIDs] %v", err)
		return nil, err
	}
	defer rows.Close()

	var result []*entity.Inventory
	for rows.Next() {
		var inv entity.Inventory
		if err := rows.Scan(&inv.ID, &inv.TicketTypeID, &inv.Channel, &inv.Quota, &inv.Sold, &inv.Reserved, &inv.CreatedAt, &inv.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &inv)
	}
	return result, rows.Err()
}

func (r *ticketRepositoryImpl) DeleteInventoriesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	query := `DELETE FROM inventories WHERE ticket_type_id = $1`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, ticketTypeID)
	if err != nil {
		log.Printf("[SQL Error - Inventory DeleteByTicketTypeID] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) HasOfflineSalesByEventID(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := `
		SELECT i.sold, i.reserved
		FROM inventories i
		JOIN ticket_types tt ON tt.id = i.ticket_type_id
		WHERE tt.event_id = $1 AND i.channel = $2
		ORDER BY i.id ASC
		FOR UPDATE OF i
	`
	rows, err := execer(ctx, r.db).QueryContext(ctx, query, eventID, entity.InventoryChannelOffline)
	if err != nil {
		log.Printf("[SQL Error - HasOfflineSalesByEventID] %v", err)
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var sold, reserved int
		if err := rows.Scan(&sold, &reserved); err != nil {
			return false, err
		}
		if sold > 0 || reserved > 0 {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return false, nil
}

func (r *ticketRepositoryImpl) DeleteOfflineInventoriesByEventID(ctx context.Context, eventID uuid.UUID) error {
	query := `
		DELETE FROM inventories
		WHERE channel = $1 AND ticket_type_id IN (SELECT id FROM ticket_types WHERE event_id = $2)
	`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, entity.InventoryChannelOffline, eventID)
	if err != nil {
		log.Printf("[SQL Error - DeleteOfflineInventoriesByEventID] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) FindPricingPhasesByTicketTypeIDs(ctx context.Context, ticketTypeIDs []uuid.UUID) ([]*entity.PricingPhase, error) {
	if len(ticketTypeIDs) == 0 {
		return nil, nil
	}
	query := `
		SELECT id, ticket_type_id, name, price, quota, sold, start_at, end_at, created_at, updated_at
		FROM pricing_phases
		WHERE ticket_type_id = ANY($1::uuid[])
		ORDER BY start_at ASC, id ASC
	`
	rows, err := execer(ctx, r.db).QueryContext(ctx, query, pq.Array(uuidSliceToStrings(ticketTypeIDs)))
	if err != nil {
		log.Printf("[SQL Error - PricingPhase FindByTicketTypeIDs] %v", err)
		return nil, err
	}
	defer rows.Close()

	var result []*entity.PricingPhase
	for rows.Next() {
		var p entity.PricingPhase
		if err := rows.Scan(&p.ID, &p.TicketTypeID, &p.Name, &p.Price, &p.Quota, &p.Sold, &p.StartAt, &p.EndAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, &p)
	}
	return result, rows.Err()
}

func (r *ticketRepositoryImpl) DeletePricingPhasesByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	query := `DELETE FROM pricing_phases WHERE ticket_type_id = $1`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, ticketTypeID)
	if err != nil {
		log.Printf("[SQL Error - PricingPhase DeleteByTicketTypeID] %v", err)
	}
	return err
}

func (r *ticketRepositoryImpl) CountSeatsByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM seats WHERE ticket_type_id = $1`
	var count int
	if err := execer(ctx, r.db).QueryRowContext(ctx, query, ticketTypeID).Scan(&count); err != nil {
		log.Printf("[SQL Error - Seat CountByTicketTypeID] %v", err)
		return 0, err
	}
	return count, nil
}

func (r *ticketRepositoryImpl) DeleteSeatsByTicketTypeID(ctx context.Context, ticketTypeID uuid.UUID) error {
	query := `DELETE FROM seats WHERE ticket_type_id = $1`
	_, err := execer(ctx, r.db).ExecContext(ctx, query, ticketTypeID)
	if err != nil {
		log.Printf("[SQL Error - Seat DeleteByTicketTypeID] %v", err)
	}
	return err
}

func uuidSliceToStrings(ids []uuid.UUID) []string {
	res := make([]string, len(ids))
	for i, id := range ids {
		res[i] = id.String()
	}
	return res
}
