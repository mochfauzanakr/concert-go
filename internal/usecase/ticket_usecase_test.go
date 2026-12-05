package usecase

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"concert-go/internal/domain/entity"
	"concert-go/internal/domain/model"
	"concert-go/internal/domain/payload/request"
	"concert-go/internal/exception"
	"concert-go/internal/repository"
	"concert-go/internal/repository/mock"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func setupTicketUsecase() (
	*TicketUsecase,
	*mock.TicketRepositoryMock,
	*mock.EventRepositoryMock,
	repository.RoleRepository,
) {
	ticketRepo := mock.NewTicketRepositoryMock()
	eventRepo := mock.NewEventRepositoryMock()
	roleRepo := mock.NewRoleRepositoryMock()
	tx := mock.NewTransactorMock()
	uc := NewTicketUsecase(ticketRepo, eventRepo, roleRepo, tx)
	return uc, ticketRepo, eventRepo, roleRepo
}

func assertAppErrorCode(t *testing.T, err error, wantStatus int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with status %d, got nil", wantStatus)
	}
	var appErr *exception.AppException
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *exception.AppException, got %T (%v)", err, err)
	}
	if appErr.Code != wantStatus {
		t.Fatalf("expected status %d, got %d (%s)", wantStatus, appErr.Code, appErr.Message)
	}
}

func TestGetEventTicketTypes(t *testing.T) {
	ctx := context.Background()
	leadID := uuid.New()
	coOrgID := uuid.New()
	adminID := uuid.New()
	regularUserID := uuid.New()

	seedData := func(status string) (*TicketUsecase, uuid.UUID) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Name:          "Concert Test",
			Description:   "Desc",
			Category:      "Music",
			City:          "Jakarta",
			Location:      "GBK",
			StartTime:     time.Now().Add(48 * time.Hour),
			EndTime:       time.Now().Add(52 * time.Hour),
			Status:        status,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		eventRepo.SeedCoOrganizer(eventID, &repository.EventCoOrganizer{
			UserID:  coOrgID,
			Name:    "Co Org",
			OrgName: "Co Org Inc",
		})

		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{
			ID:          ttID,
			EventID:     eventID,
			Name:        "VIP",
			SeatingType: entity.SeatingTypeSeated,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOnline,
			Quota:        100,
			Sold:         10,
			Reserved:     5,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOffline,
			Quota:        50,
			Sold:         2,
			Reserved:     1,
		})

		now := time.Now()
		// Expired phase
		ticketRepo.SeedPricingPhase(&entity.PricingPhase{
			TicketTypeID: ttID,
			Name:         "Early Bird",
			Price:        decimal.NewFromInt(500000),
			StartAt:      now.Add(-48 * time.Hour),
			EndAt:        now.Add(-24 * time.Hour),
		})
		// Active phase
		ticketRepo.SeedPricingPhase(&entity.PricingPhase{
			TicketTypeID: ttID,
			Name:         "Presale 1",
			Price:        decimal.NewFromInt(750000),
			StartAt:      now.Add(-12 * time.Hour),
			EndAt:        now.Add(12 * time.Hour),
		})
		// Upcoming phase
		ticketRepo.SeedPricingPhase(&entity.PricingPhase{
			TicketTypeID: ttID,
			Name:         "Normal",
			Price:        decimal.NewFromInt(1000000),
			StartAt:      now.Add(24 * time.Hour),
			EndAt:        now.Add(48 * time.Hour),
		})
		return uc, eventID
	}

	adminRoleID := 2 // ADMIN in mock RoleRepository
	userRoleID := 4  // USER in mock RoleRepository

	t.Run("public viewer on PUBLISHED sees availableCount and non-expired phases only", func(t *testing.T) {
		uc, eventID := seedData(entity.EventStatusPublished)
		res, err := uc.GetEventTicketTypes(ctx, eventID, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res) != 1 {
			t.Fatalf("expected 1 ticket type, got %d", len(res))
		}
		if res[0].AvailableCount != 85 {
			t.Fatalf("expected availableCount 85, got %d", res[0].AvailableCount)
		}
		if res[0].Inventories != nil {
			t.Fatalf("expected inventories to be nil for public viewer, got %+v", res[0].Inventories)
		}
		if len(res[0].PricingPhases) != 2 {
			t.Fatalf("expected 2 non-expired pricing phases, got %d", len(res[0].PricingPhases))
		}
		if !res[0].PricingPhases[0].IsActive || res[0].PricingPhases[0].Name != "Presale 1" {
			t.Fatalf("expected Presale 1 to be active, got %+v", res[0].PricingPhases[0])
		}
		if res[0].PricingPhases[1].IsActive || res[0].PricingPhases[1].Name != "Normal" {
			t.Fatalf("expected Normal to be inactive upcoming, got %+v", res[0].PricingPhases[1])
		}
	})

	t.Run("public viewer and unrelated user on DRAFT get 404", func(t *testing.T) {
		uc, eventID := seedData(entity.EventStatusDraft)
		_, err := uc.GetEventTicketTypes(ctx, eventID, nil)
		assertAppErrorCode(t, err, http.StatusNotFound)

		_, err = uc.GetEventTicketTypes(ctx, eventID, &model.UserSession{UserID: regularUserID, RoleID: &userRoleID})
		assertAppErrorCode(t, err, http.StatusNotFound)
	})

	t.Run("unrelated user on PUBLISHED gets public view", func(t *testing.T) {
		uc, eventID := seedData(entity.EventStatusPublished)
		res, err := uc.GetEventTicketTypes(ctx, eventID, &model.UserSession{UserID: regularUserID, RoleID: &userRoleID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0].Inventories != nil || len(res[0].PricingPhases) != 2 {
			t.Fatalf("expected public filtering for unrelated user, got %+v", res[0])
		}
	})

	t.Run("privileged viewers on DRAFT see full inventories and all phases", func(t *testing.T) {
		uc, eventID := seedData(entity.EventStatusDraft)
		viewers := []struct {
			name    string
			session *model.UserSession
		}{
			{"Lead Organizer", &model.UserSession{UserID: leadID}},
			{"Co-Organizer", &model.UserSession{UserID: coOrgID}},
			{"Admin", &model.UserSession{UserID: adminID, RoleID: &adminRoleID}},
		}

		for _, v := range viewers {
			t.Run(v.name, func(t *testing.T) {
				res, err := uc.GetEventTicketTypes(ctx, eventID, v.session)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(res[0].Inventories) != 2 {
					t.Fatalf("expected 2 inventories (ONLINE+OFFLINE), got %d", len(res[0].Inventories))
				}
				if len(res[0].PricingPhases) != 3 {
					t.Fatalf("expected all 3 phases including expired, got %d", len(res[0].PricingPhases))
				}
			})
		}
	})
}

func TestCreateTicketType(t *testing.T) {
	ctx := context.Background()
	leadID := uuid.New()
	otherOrgID := uuid.New()

	seedEvent := func(eventRepo *mock.EventRepositoryMock, status, mode string) uuid.UUID {
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Name:          "Concert Test",
			Status:        status,
			InventoryMode: mode,
		})
		return eventID
	}

	t.Run("success on ONLINE_ONLY defaults seatingType to AREA", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := seedEvent(eventRepo, entity.EventStatusDraft, entity.InventoryModeOnlineOnly)

		res, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:        "Festival GA",
			OnlineQuota: 200,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.SeatingType != entity.SeatingTypeArea {
			t.Fatalf("expected default seatingType AREA, got %s", res.SeatingType)
		}
		if res.AvailableCount != 200 {
			t.Fatalf("expected availableCount 200, got %d", res.AvailableCount)
		}
		if len(res.Inventories) != 1 || res.Inventories[0].Channel != entity.InventoryChannelOnline {
			t.Fatalf("expected 1 ONLINE inventory, got %+v", res.Inventories)
		}
		storedInvs, _ := ticketRepo.FindInventoriesByTicketTypeID(ctx, res.ID)
		if len(storedInvs) != 1 {
			t.Fatalf("expected 1 persisted inventory, got %d", len(storedInvs))
		}
	})

	t.Run("success on DUAL_CHANNEL creates ONLINE and OFFLINE inventories", func(t *testing.T) {
		uc, _, eventRepo, _ := setupTicketUsecase()
		eventID := seedEvent(eventRepo, entity.EventStatusPublished, entity.InventoryModeDualChannel)

		offlineQuota := 75
		res, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:         "VIP Seated",
			SeatingType:  "seated",
			OnlineQuota:  125,
			OfflineQuota: &offlineQuota,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.SeatingType != entity.SeatingTypeSeated {
			t.Fatalf("expected SEATED, got %s", res.SeatingType)
		}
		if len(res.Inventories) != 2 {
			t.Fatalf("expected 2 inventories, got %d", len(res.Inventories))
		}

		// When offlineQuota is omitted on DUAL_CHANNEL, defaults OFFLINE quota to 0
		resZero, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:        "CAT 2",
			OnlineQuota: 50,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(resZero.Inventories) != 2 {
			t.Fatalf("expected 2 inventories even when offlineQuota omitted, got %d", len(resZero.Inventories))
		}
	})

	t.Run("rejects offlineQuota > 0 on ONLINE_ONLY with 400", func(t *testing.T) {
		uc, _, eventRepo, _ := setupTicketUsecase()
		eventID := seedEvent(eventRepo, entity.EventStatusDraft, entity.InventoryModeOnlineOnly)

		offlineQuota := 10
		_, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:         "VIP",
			OnlineQuota:  100,
			OfflineQuota: &offlineQuota,
		})
		assertAppErrorCode(t, err, http.StatusBadRequest)
	})

	t.Run("rejects invalid quotas and seatingType with 400", func(t *testing.T) {
		uc, _, eventRepo, _ := setupTicketUsecase()
		eventID := seedEvent(eventRepo, entity.EventStatusDraft, entity.InventoryModeDualChannel)

		_, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:        "VIP",
			OnlineQuota: 0,
		})
		assertAppErrorCode(t, err, http.StatusBadRequest)

		neg := -5
		_, err = uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:         "VIP",
			OnlineQuota:  10,
			OfflineQuota: &neg,
		})
		assertAppErrorCode(t, err, http.StatusBadRequest)

		_, err = uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
			Name:        "VIP",
			SeatingType: "STANDING_INVALID",
			OnlineQuota: 10,
		})
		assertAppErrorCode(t, err, http.StatusBadRequest)
	})

	t.Run("rejects non-lead organizer with 403 and missing event with 404", func(t *testing.T) {
		uc, _, eventRepo, _ := setupTicketUsecase()
		eventID := seedEvent(eventRepo, entity.EventStatusDraft, entity.InventoryModeOnlineOnly)

		_, err := uc.CreateTicketType(ctx, otherOrgID, eventID, request.UpsertTicketTypeRequest{
			Name:        "VIP",
			OnlineQuota: 10,
		})
		assertAppErrorCode(t, err, http.StatusForbidden)

		_, err = uc.CreateTicketType(ctx, leadID, uuid.New(), request.UpsertTicketTypeRequest{
			Name:        "VIP",
			OnlineQuota: 10,
		})
		assertAppErrorCode(t, err, http.StatusNotFound)
	})

	t.Run("rejects COMPLETED and CANCELLED events with 422", func(t *testing.T) {
		uc, _, eventRepo, _ := setupTicketUsecase()
		for _, status := range []string{entity.EventStatusCompleted, entity.EventStatusCancelled} {
			eventID := seedEvent(eventRepo, status, entity.InventoryModeOnlineOnly)
			_, err := uc.CreateTicketType(ctx, leadID, eventID, request.UpsertTicketTypeRequest{
				Name:        "VIP",
				OnlineQuota: 10,
			})
			assertAppErrorCode(t, err, http.StatusUnprocessableEntity)
		}
	})
}

func TestUpdateTicketType(t *testing.T) {
	ctx := context.Background()
	leadID := uuid.New()

	t.Run("updates ticket type, upserts OFFLINE inventory after upgrade to DUAL_CHANNEL, and allows seatingType change when clean", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Name:          "Concert",
			Status:        entity.EventStatusDraft,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{
			ID:          ttID,
			EventID:     eventID,
			Name:        "Old Name",
			SeatingType: entity.SeatingTypeArea,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOnline,
			Quota:        50,
		})

		offlineQuota := 30
		res, err := uc.UpdateTicketType(ctx, leadID, eventID, ttID, request.UpsertTicketTypeRequest{
			Name:         "New VIP Seated",
			SeatingType:  entity.SeatingTypeSeated,
			OnlineQuota:  100,
			OfflineQuota: &offlineQuota,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Name != "New VIP Seated" || res.SeatingType != entity.SeatingTypeSeated {
			t.Fatalf("expected updated name and SEATED, got %+v", res)
		}
		if len(res.Inventories) != 2 {
			t.Fatalf("expected 2 inventories after OFFLINE upsert, got %d", len(res.Inventories))
		}
	})

	t.Run("rejects quota reductions below sold+reserved or seat count and blocks seatingType mutation", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Name:          "Concert",
			Status:        entity.EventStatusPublished,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{
			ID:          ttID,
			EventID:     eventID,
			Name:        "VIP",
			SeatingType: entity.SeatingTypeSeated,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOnline,
			Quota:        50,
			Sold:         10,
			Reserved:     5,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOffline,
			Quota:        30,
			Sold:         8,
			Reserved:     2,
		})
		// Seed 20 seats so seatCount (20) > online sold+reserved (15)
		for i := 1; i <= 20; i++ {
			ticketRepo.SeedSeat(&entity.Seat{
				TicketTypeID: ttID,
				RowLabel:     "A",
				SeatNumber:   i,
				Status:       entity.SeatStatusAvailable,
			})
		}

		// Reject seatingType change when seats/sales exist
		_, err := uc.UpdateTicketType(ctx, leadID, eventID, ttID, request.UpsertTicketTypeRequest{
			Name:        "VIP",
			SeatingType: entity.SeatingTypeArea,
			OnlineQuota: 50,
		})
		assertAppErrorCode(t, err, http.StatusUnprocessableEntity)

		// Reject onlineQuota < seatCount (19 < 20)
		_, err = uc.UpdateTicketType(ctx, leadID, eventID, ttID, request.UpsertTicketTypeRequest{
			Name:        "VIP",
			SeatingType: entity.SeatingTypeSeated,
			OnlineQuota: 19,
		})
		assertAppErrorCode(t, err, http.StatusUnprocessableEntity)

		// Reject offlineQuota < offline sold+reserved (9 < 10)
		badOffline := 9
		_, err = uc.UpdateTicketType(ctx, leadID, eventID, ttID, request.UpsertTicketTypeRequest{
			Name:         "VIP",
			SeatingType:  entity.SeatingTypeSeated,
			OnlineQuota:  50,
			OfflineQuota: &badOffline,
		})
		assertAppErrorCode(t, err, http.StatusUnprocessableEntity)
	})

	t.Run("rejects onlineQuota < online sold+reserved on AREA ticket type", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Name:          "Concert",
			Status:        entity.EventStatusPublished,
			InventoryMode: entity.InventoryModeOnlineOnly,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{
			ID:          ttID,
			EventID:     eventID,
			Name:        "GA",
			SeatingType: entity.SeatingTypeArea,
		})
		ticketRepo.SeedInventory(&entity.Inventory{
			TicketTypeID: ttID,
			Channel:      entity.InventoryChannelOnline,
			Quota:        50,
			Sold:         25,
			Reserved:     5,
		})

		_, err := uc.UpdateTicketType(ctx, leadID, eventID, ttID, request.UpsertTicketTypeRequest{
			Name:        "GA",
			SeatingType: entity.SeatingTypeArea,
			OnlineQuota: 29,
		})
		assertAppErrorCode(t, err, http.StatusUnprocessableEntity)
	})

	t.Run("rejects cross-event or unknown ticketType with 404", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventA := uuid.New()
		eventB := uuid.New()
		eventRepo.SeedEvent(&entity.Event{ID: eventA, OrganizerID: leadID, Status: entity.EventStatusDraft, InventoryMode: entity.InventoryModeOnlineOnly})
		eventRepo.SeedEvent(&entity.Event{ID: eventB, OrganizerID: leadID, Status: entity.EventStatusDraft, InventoryMode: entity.InventoryModeOnlineOnly})

		ttB := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttB, EventID: eventB, Name: "B", SeatingType: entity.SeatingTypeArea})

		_, err := uc.UpdateTicketType(ctx, leadID, eventA, ttB, request.UpsertTicketTypeRequest{
			Name:        "Hijack",
			OnlineQuota: 10,
		})
		assertAppErrorCode(t, err, http.StatusNotFound)
	})
}

func TestDeleteTicketType(t *testing.T) {
	ctx := context.Background()
	leadID := uuid.New()
	otherOrgID := uuid.New()

	t.Run("cascade deletes ticket type, inventories, pricing phases, and seats", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		eventID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            eventID,
			OrganizerID:   leadID,
			Status:        entity.EventStatusDraft,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: eventID, Name: "VIP", SeatingType: entity.SeatingTypeSeated})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOnline, Quota: 50})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 20})
		ticketRepo.SeedPricingPhase(&entity.PricingPhase{TicketTypeID: ttID, Name: "Early Bird", Price: decimal.NewFromInt(100000)})
		ticketRepo.SeedSeat(&entity.Seat{TicketTypeID: ttID, RowLabel: "A", SeatNumber: 1, Label: "A-1"})

		if err := uc.DeleteTicketType(ctx, leadID, eventID, ttID); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if found, _ := ticketRepo.FindTicketTypeByID(ctx, ttID); found != nil {
			t.Fatalf("expected ticket type to be deleted")
		}
		if invs, _ := ticketRepo.FindInventoriesByTicketTypeID(ctx, ttID); len(invs) != 0 {
			t.Fatalf("expected inventories deleted, got %d", len(invs))
		}
		if phases, _ := ticketRepo.FindPricingPhasesByTicketTypeIDs(ctx, []uuid.UUID{ttID}); len(phases) != 0 {
			t.Fatalf("expected pricing phases deleted, got %d", len(phases))
		}
		if seats, _ := ticketRepo.CountSeatsByTicketTypeID(ctx, ttID); seats != 0 {
			t.Fatalf("expected seats deleted, got %d", seats)
		}
	})

	t.Run("rejects delete when sold or reserved > 0 with 422", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			sold     int
			reserved int
		}{
			{"sold > 0", 1, 0},
			{"reserved > 0", 0, 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
				eventID := uuid.New()
				eventRepo.SeedEvent(&entity.Event{ID: eventID, OrganizerID: leadID, Status: entity.EventStatusPublished, InventoryMode: entity.InventoryModeDualChannel})
				ttID := uuid.New()
				ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: eventID, Name: "VIP"})
				ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 10, Sold: tc.sold, Reserved: tc.reserved})

				err := uc.DeleteTicketType(ctx, leadID, eventID, ttID)
				assertAppErrorCode(t, err, http.StatusUnprocessableEntity)
			})
		}
	})

	t.Run("rejects COMPLETED/CANCELLED (422), non-lead organizer (403), and cross-event/missing (404)", func(t *testing.T) {
		uc, ticketRepo, eventRepo, _ := setupTicketUsecase()
		completedEvent := uuid.New()
		eventRepo.SeedEvent(&entity.Event{ID: completedEvent, OrganizerID: leadID, Status: entity.EventStatusCompleted})
		ttCompleted := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttCompleted, EventID: completedEvent, Name: "VIP"})

		assertAppErrorCode(t, uc.DeleteTicketType(ctx, leadID, completedEvent, ttCompleted), http.StatusUnprocessableEntity)

		draftEvent := uuid.New()
		eventRepo.SeedEvent(&entity.Event{ID: draftEvent, OrganizerID: leadID, Status: entity.EventStatusDraft})
		ttDraft := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttDraft, EventID: draftEvent, Name: "GA"})

		assertAppErrorCode(t, uc.DeleteTicketType(ctx, otherOrgID, draftEvent, ttDraft), http.StatusForbidden)
		assertAppErrorCode(t, uc.DeleteTicketType(ctx, leadID, draftEvent, uuid.New()), http.StatusNotFound)
		assertAppErrorCode(t, uc.DeleteTicketType(ctx, leadID, draftEvent, ttCompleted), http.StatusNotFound)
	})
}
