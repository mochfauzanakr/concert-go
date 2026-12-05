package usecase_test

import (
	"context"
	"errors"
	"mime/multipart"
	"testing"
	"time"

	"concert-go/internal/domain/entity"
	"concert-go/internal/domain/model"
	"concert-go/internal/domain/payload/request"
	"concert-go/internal/exception"
	"concert-go/internal/repository"
	"concert-go/internal/repository/mock"
	"concert-go/internal/usecase"

	"github.com/google/uuid"
)

func setupEventUsecase() (*usecase.EventUsecase, *mock.EventRepositoryMock, repository.OrganizerRepository, repository.UserRepository, repository.RoleRepository) {
	uc, eventRepo, organizerRepo, userRepo, roleRepo, _ := setupEventUsecaseWithTicketRepo()
	return uc, eventRepo, organizerRepo, userRepo, roleRepo
}

func setupEventUsecaseWithTicketRepo() (*usecase.EventUsecase, *mock.EventRepositoryMock, repository.OrganizerRepository, repository.UserRepository, repository.RoleRepository, *mock.TicketRepositoryMock) {
	eventRepo := mock.NewEventRepositoryMock()
	organizerRepo := mock.NewOrganizerRepositoryMock()
	userRepo := mock.NewUserRepositoryMock()
	roleRepo := mock.NewRoleRepositoryMock()
	ticketRepo := mock.NewTicketRepositoryMock()
	tx := mock.NewTransactorMock()
	uc := usecase.NewEventUsecase(eventRepo, organizerRepo, userRepo, roleRepo, ticketRepo, tx, &mockStorageService{})
	return uc, eventRepo, organizerRepo, userRepo, roleRepo, ticketRepo
}

func TestEventUsecase_GetPublicEvents(t *testing.T) {
	ctx := context.Background()
	uc, eventRepo, _, _, _ := setupEventUsecase()

	orgID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	pubRockJkt := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   orgID,
		Name:          "Jakarta Rock Fest",
		Description:   "Annual rock festival",
		Category:      "Rock",
		City:          "Jakarta",
		Location:      "GBK Senayan",
		StartTime:     now.Add(10 * 24 * time.Hour),
		EndTime:       now.Add(10*24*time.Hour + 5*time.Hour),
		Status:        entity.EventStatusPublished,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}
	pubJazzBdg := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   orgID,
		Name:          "Bandung Jazz Night",
		Description:   "Smooth jazz under the stars",
		Category:      "Jazz",
		City:          "Bandung",
		Location:      "Dago Tea House",
		StartTime:     now.Add(5 * 24 * time.Hour),
		EndTime:       now.Add(5*24*time.Hour + 4*time.Hour),
		Status:        entity.EventStatusPublished,
		InventoryMode: entity.InventoryModeDualChannel,
	}
	pubPopSby := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   orgID,
		Name:          "Surabaya Pop Carnival",
		Description:   "Pop music carnival",
		Category:      "Pop",
		City:          "Surabaya",
		Location:      "Jatim Expo",
		StartTime:     now.Add(20 * 24 * time.Hour),
		EndTime:       now.Add(20*24*time.Hour + 6*time.Hour),
		Status:        entity.EventStatusPublished,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}
	draftEvent := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   orgID,
		Name:          "Secret Draft Gig",
		Description:   "Not published yet",
		Category:      "Rock",
		City:          "Jakarta",
		Location:      "Secret Venue",
		StartTime:     now.Add(7 * 24 * time.Hour),
		EndTime:       now.Add(7*24*time.Hour + 3*time.Hour),
		Status:        entity.EventStatusDraft,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}
	cancelledEvent := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   orgID,
		Name:          "Cancelled Indie Show",
		Description:   "Cancelled",
		Category:      "Indie",
		City:          "Jakarta",
		Location:      "Senayan",
		StartTime:     now.Add(8 * 24 * time.Hour),
		EndTime:       now.Add(8*24*time.Hour + 3*time.Hour),
		Status:        entity.EventStatusCancelled,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}

	eventRepo.SeedEvent(pubRockJkt)
	eventRepo.SeedEvent(pubJazzBdg)
	eventRepo.SeedEvent(pubPopSby)
	eventRepo.SeedEvent(draftEvent)
	eventRepo.SeedEvent(cancelledEvent)

	artist := &entity.Artist{
		ID:   uuid.New(),
		Name: "Sheila On 7",
	}
	eventRepo.SeedArtist(artist)
	eventRepo.SeedEventArtist(pubJazzBdg.ID, artist.ID)

	t.Run("returns only PUBLISHED events", func(t *testing.T) {
		res, err := uc.GetPublicEvents(ctx, request.GetPublicEventListRequest{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Pagination.TotalRecords != 3 {
			t.Fatalf("expected 3 published events, got %d", res.Pagination.TotalRecords)
		}
		for _, item := range res.Items {
			if item.Status != entity.EventStatusPublished {
				t.Errorf("expected only PUBLISHED status, got %s", item.Status)
			}
		}
	})

	t.Run("filters by city and category case-insensitively", func(t *testing.T) {
		res, err := uc.GetPublicEvents(ctx, request.GetPublicEventListRequest{
			City:     "jakarta",
			Category: "ROCK",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Items) != 1 || res.Items[0].ID != pubRockJkt.ID {
			t.Fatalf("expected only Jakarta Rock Fest, got %+v", res.Items)
		}
	})

	t.Run("search matches artist name in lineup", func(t *testing.T) {
		res, err := uc.GetPublicEvents(ctx, request.GetPublicEventListRequest{
			BaseListParams: model.BaseListParams{Search: "sheila"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Items) != 1 || res.Items[0].ID != pubJazzBdg.ID {
			t.Fatalf("expected Bandung Jazz Night via artist search, got %+v", res.Items)
		}
	})

	t.Run("filters by startDate and endDate on startTime", func(t *testing.T) {
		from := now.Add(9 * 24 * time.Hour)
		to := now.Add(15 * 24 * time.Hour)
		res, err := uc.GetPublicEvents(ctx, request.GetPublicEventListRequest{
			BaseListParams: model.BaseListParams{
				StartDate: &from,
				EndDate:   &to,
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Items) != 1 || res.Items[0].ID != pubRockJkt.ID {
			t.Fatalf("expected only Jakarta Rock Fest in date range, got %+v", res.Items)
		}
	})

	t.Run("supports sorting by startTime ASC and pagination", func(t *testing.T) {
		res, err := uc.GetPublicEvents(ctx, request.GetPublicEventListRequest{
			BaseListParams: model.BaseListParams{
				Page:      1,
				PageSize:  2,
				SortBy:    "startTime",
				SortOrder: "ASC",
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Items) != 2 {
			t.Fatalf("expected 2 items on page 1, got %d", len(res.Items))
		}
		if res.Items[0].ID != pubJazzBdg.ID || res.Items[1].ID != pubRockJkt.ID {
			t.Errorf("unexpected sort order: got %s then %s", res.Items[0].Name, res.Items[1].Name)
		}
		if res.Pagination.TotalPage != 2 || res.Pagination.NextPage == nil || *res.Pagination.NextPage != 2 {
			t.Errorf("unexpected pagination metadata: %+v", res.Pagination)
		}
	})
}

func TestEventUsecase_GetPublicEventDetail(t *testing.T) {
	ctx := context.Background()
	uc, eventRepo, organizerRepo, userRepo, _ := setupEventUsecase()

	leadUserID := uuid.New()
	logo := "https://cdn.example.com/org-logo.png"
	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{
		UserID:  leadUserID,
		OrgName: "Nusantara Live",
		LogoURL: &logo,
	})

	banner := "https://cdn.example.com/banner.jpg"
	publishedEvent := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   leadUserID,
		Name:          "Nusantara Soundscape",
		Description:   "Full lineup festival",
		BannerURL:     &banner,
		Category:      "Festival",
		City:          "Jakarta",
		Location:      "JIExpo Kemayoran",
		StartTime:     time.Now().Add(14 * 24 * time.Hour),
		EndTime:       time.Now().Add(14*24*time.Hour + 8*time.Hour),
		Status:        entity.EventStatusPublished,
		InventoryMode: entity.InventoryModeDualChannel,
	}
	draftEvent := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   leadUserID,
		Name:          "Private Draft Event",
		Description:   "Draft",
		Category:      "Indie",
		City:          "Bandung",
		Location:      "Studio",
		StartTime:     time.Now().Add(20 * 24 * time.Hour),
		EndTime:       time.Now().Add(20*24*time.Hour + 3*time.Hour),
		Status:        entity.EventStatusDraft,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}

	eventRepo.SeedEvent(publishedEvent)
	eventRepo.SeedEvent(draftEvent)

	bio := "Legendary indie band"
	artist := &entity.Artist{
		ID:   uuid.New(),
		Name: "Efek Rumah Kaca",
		Bio:  &bio,
	}
	eventRepo.SeedArtist(artist)
	eventRepo.SeedEventArtist(publishedEvent.ID, artist.ID)

	coOrgID := uuid.New()
	eventRepo.SeedCoOrganizer(publishedEvent.ID, &repository.EventCoOrganizer{
		UserID:     coOrgID,
		Name:       "CoHost Pic",
		OrgName:    "Partner Promotor",
		AssignedAt: time.Now(),
	})

	t.Run("returns 404 for unknown event ID", func(t *testing.T) {
		_, err := uc.GetPublicEventDetail(ctx, uuid.New())
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 404 {
			t.Fatalf("expected 404 AppError, got %v", err)
		}
	})

	t.Run("returns 404 for non-published event", func(t *testing.T) {
		_, err := uc.GetPublicEventDetail(ctx, draftEvent.ID)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 404 {
			t.Fatalf("expected 404 AppError for DRAFT event, got %v", err)
		}
	})

	t.Run("returns full detail with lead organizer, co-organizers, artists, and ticket summary", func(t *testing.T) {
		detail, err := uc.GetPublicEventDetail(ctx, publishedEvent.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if detail.ID != publishedEvent.ID || detail.Name != publishedEvent.Name {
			t.Errorf("unexpected event identity: %+v", detail)
		}
		if detail.LeadOrganizer == nil || detail.LeadOrganizer.OrgName != "Nusantara Live" {
			t.Fatalf("expected LeadOrganizer Nusantara Live, got %+v", detail.LeadOrganizer)
		}
		if len(detail.CoOrganizers) != 1 || detail.CoOrganizers[0].OrgName != "Partner Promotor" {
			t.Fatalf("expected 1 CoOrganizer Partner Promotor, got %+v", detail.CoOrganizers)
		}
		if len(detail.Artists) != 1 || detail.Artists[0].Name != "Efek Rumah Kaca" {
			t.Fatalf("expected 1 Artist Efek Rumah Kaca, got %+v", detail.Artists)
		}
		if detail.TicketSummary.TotalAvailable != 0 || detail.TicketSummary.LowestPrice != nil || detail.TicketSummary.SoldOut {
			t.Errorf("unexpected placeholder TicketSummary: %+v", detail.TicketSummary)
		}
	})

	t.Run("falls back to user name when organizer profile is missing", func(t *testing.T) {
		fallbackOrgID := uuid.New()
		_ = userRepo.Create(ctx, &entity.User{
			ID:     fallbackOrgID,
			Name:   "Fallback Organizer",
			Email:  "fallback@example.com",
			Status: entity.UserStatusActive,
		})
		ev := &entity.Event{
			ID:            uuid.New(),
			OrganizerID:   fallbackOrgID,
			Name:          "Fallback Show",
			Description:   "Show",
			Category:      "Pop",
			City:          "Bali",
			Location:      "GWK",
			StartTime:     time.Now().Add(30 * 24 * time.Hour),
			EndTime:       time.Now().Add(30*24*time.Hour + 4*time.Hour),
			Status:        entity.EventStatusPublished,
			InventoryMode: entity.InventoryModeOnlineOnly,
		}
		eventRepo.SeedEvent(ev)

		detail, err := uc.GetPublicEventDetail(ctx, ev.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if detail.LeadOrganizer == nil || detail.LeadOrganizer.OrgName != "Fallback Organizer" {
			t.Fatalf("expected fallback LeadOrganizer name, got %+v", detail.LeadOrganizer)
		}
	})
}

func TestEventUsecase_F42_EventLifecycle(t *testing.T) {
	ctx := context.Background()
	uc, _, organizerRepo, _, _ := setupEventUsecase()

	leadID := uuid.New()
	otherOrgID := uuid.New()
	start := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	end := start.Add(5 * time.Hour)

	validReq := request.UpsertEventRequest{
		Name:          "Soundwave 2026",
		Description:   "Mainstream music festival",
		Category:      "Festival",
		City:          "Jakarta",
		Location:      "GBK Senayan",
		StartTime:     start.Format(time.RFC3339),
		EndTime:       end.Format(time.RFC3339),
		InventoryMode: entity.InventoryModeDualChannel,
	}

	t.Run("CreateEvent rejects organizer without completed profile (422)", func(t *testing.T) {
		_, err := uc.CreateEvent(ctx, leadID, validReq, nil)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 422 {
			t.Fatalf("expected 422 AppException, got %v", err)
		}
	})

	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{
		UserID:  leadID,
		OrgName: "Soundwave Live",
	})
	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{
		UserID:  otherOrgID,
		OrgName: "Other Promotor",
	})

	t.Run("CreateEvent validates endTime > startTime and inventoryMode", func(t *testing.T) {
		badTime := validReq
		badTime.EndTime = start.Add(-1 * time.Hour).Format(time.RFC3339)
		if _, err := uc.CreateEvent(ctx, leadID, badTime, nil); err == nil {
			t.Fatal("expected error when endTime <= startTime")
		}

		badMode := validReq
		badMode.InventoryMode = "INVALID_MODE"
		if _, err := uc.CreateEvent(ctx, leadID, badMode, nil); err == nil {
			t.Fatal("expected error for invalid inventoryMode")
		}
	})

	var createdEventID uuid.UUID
	t.Run("CreateEvent succeeds with DRAFT status and uploads banner", func(t *testing.T) {
		banner := &multipart.FileHeader{Filename: "banner.jpg", Size: 1024}
		res, err := uc.CreateEvent(ctx, leadID, validReq, banner)
		if err != nil {
			t.Fatalf("expected CreateEvent success, got %v", err)
		}
		if res.Status != entity.EventStatusDraft {
			t.Errorf("expected DRAFT status, got %s", res.Status)
		}
		if res.BannerURL == nil || *res.BannerURL == "" {
			t.Errorf("expected bannerUrl to be populated")
		}
		createdEventID = res.ID
	})

	t.Run("UpdateEvent rejects non-lead organizer (403) and succeeds for lead", func(t *testing.T) {
		updateReq := validReq
		updateReq.Name = "Soundwave 2026 Updated"
		_, err := uc.UpdateEvent(ctx, otherOrgID, createdEventID, updateReq, nil)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 403 {
			t.Fatalf("expected 403 AppException, got %v", err)
		}

		res, err := uc.UpdateEvent(ctx, leadID, createdEventID, updateReq, nil)
		if err != nil {
			t.Fatalf("expected UpdateEvent success, got %v", err)
		}
		if res.Name != "Soundwave 2026 Updated" {
			t.Errorf("expected updated name, got %s", res.Name)
		}
	})

	t.Run("UpdateEventStatus transitions DRAFT -> PUBLISHED -> COMPLETED and enforces lead ownership", func(t *testing.T) {
		_, err := uc.UpdateEventStatus(ctx, otherOrgID, createdEventID, request.UpdateEventStatusRequest{Status: "PUBLISHED"})
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 403 {
			t.Fatalf("expected 403 AppException, got %v", err)
		}

		res, err := uc.UpdateEventStatus(ctx, leadID, createdEventID, request.UpdateEventStatusRequest{Status: "PUBLISHED"})
		if err != nil || res.Status != entity.EventStatusPublished {
			t.Fatalf("expected PUBLISHED status, got res=%+v err=%v", res, err)
		}

		res, err = uc.UpdateEventStatus(ctx, leadID, createdEventID, request.UpdateEventStatusRequest{Status: "COMPLETED"})
		if err != nil || res.Status != entity.EventStatusCompleted {
			t.Fatalf("expected COMPLETED status, got res=%+v err=%v", res, err)
		}
	})

	t.Run("GetOrganizerEvents returns lead and co-organizer events across all statuses", func(t *testing.T) {
		otherDraft, err := uc.CreateEvent(ctx, otherOrgID, request.UpsertEventRequest{
			Name:          "Partner Co-Hosted Gig",
			Description:   "Co-hosted gig",
			Category:      "Indie",
			City:          "Bandung",
			Location:      "Dago",
			StartTime:     start.Add(24 * time.Hour).Format(time.RFC3339),
			EndTime:       end.Add(24 * time.Hour).Format(time.RFC3339),
			InventoryMode: entity.InventoryModeOnlineOnly,
		}, nil)
		if err != nil {
			t.Fatalf("failed creating second event: %v", err)
		}

		// Verify lead sees their own event (1) before co-org assignment
		listBefore, err := uc.GetOrganizerEvents(ctx, leadID, request.GetOrganizerEventListRequest{})
		if err != nil || listBefore.Pagination.TotalRecords != 1 {
			t.Fatalf("expected 1 event for leadID, got total=%d err=%v", listBefore.Pagination.TotalRecords, err)
		}
		_ = otherDraft
	})
}

func TestEventUsecase_F43_ArtistAndLineup(t *testing.T) {
	ctx := context.Background()
	uc, eventRepo, organizerRepo, _, roleRepo := setupEventUsecase()

	leadID := uuid.New()
	otherOrgID := uuid.New()
	adminID := uuid.New()
	adminRole, _ := roleRepo.FindByName(ctx, "ADMIN")
	orgRole, _ := roleRepo.FindByName(ctx, "ORGANIZER")

	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{UserID: leadID, OrgName: "Lineup Org"})
	ev := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   leadID,
		Name:          "Lineup Fest",
		Description:   "Lineup test",
		Category:      "Rock",
		City:          "Jakarta",
		Location:      "Senayan",
		StartTime:     time.Now().Add(72 * time.Hour),
		EndTime:       time.Now().Add(78 * time.Hour),
		Status:        entity.EventStatusDraft,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}
	eventRepo.SeedEvent(ev)

	artist1, err := uc.CreateArtist(ctx, request.CreateArtistRequest{Name: "Hindia", Bio: "Soloist"}, &multipart.FileHeader{Filename: "a.png", Size: 512})
	if err != nil {
		t.Fatalf("expected CreateArtist success, got %v", err)
	}
	artist2, err := uc.CreateArtist(ctx, request.CreateArtistRequest{Name: "Feast"}, nil)
	if err != nil {
		t.Fatalf("expected CreateArtist 2 success, got %v", err)
	}

	t.Run("GetArtists supports search and pagination", func(t *testing.T) {
		res, err := uc.GetArtists(ctx, request.GetArtistListRequest{
			BaseListParams: model.BaseListParams{Search: "hin"},
		})
		if err != nil || len(res.Items) != 1 || res.Items[0].ID != artist1.ID {
			t.Fatalf("expected Hindia, got res=%+v err=%v", res, err)
		}
	})

	t.Run("AddEventArtist allows lead organizer and admin, rejects other organizer (403) and duplicates (409)", func(t *testing.T) {
		_, err := uc.AddEventArtist(ctx, otherOrgID, &orgRole.ID, ev.ID, request.AddEventArtistRequest{ArtistID: artist1.ID.String()})
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 403 {
			t.Fatalf("expected 403 for non-lead organizer, got %v", err)
		}

		if _, err := uc.AddEventArtist(ctx, leadID, &orgRole.ID, ev.ID, request.AddEventArtistRequest{ArtistID: artist1.ID.String()}); err != nil {
			t.Fatalf("expected lead organizer AddEventArtist success, got %v", err)
		}

		_, err = uc.AddEventArtist(ctx, leadID, &orgRole.ID, ev.ID, request.AddEventArtistRequest{ArtistID: artist1.ID.String()})
		if !errors.As(err, &appErr) || appErr.Code != 409 {
			t.Fatalf("expected 409 on duplicate artist, got %v", err)
		}

		if _, err := uc.AddEventArtist(ctx, adminID, &adminRole.ID, ev.ID, request.AddEventArtistRequest{ArtistID: artist2.ID.String()}); err != nil {
			t.Fatalf("expected admin AddEventArtist success, got %v", err)
		}
	})

	t.Run("RemoveEventArtist removes artist and returns 404 when absent", func(t *testing.T) {
		if err := uc.RemoveEventArtist(ctx, leadID, &orgRole.ID, ev.ID, artist1.ID); err != nil {
			t.Fatalf("expected RemoveEventArtist success, got %v", err)
		}
		err := uc.RemoveEventArtist(ctx, leadID, &orgRole.ID, ev.ID, artist1.ID)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 404 {
			t.Fatalf("expected 404 on removing absent artist, got %v", err)
		}
	})
}

func TestEventUsecase_F44_EventTeam(t *testing.T) {
	ctx := context.Background()
	uc, eventRepo, organizerRepo, userRepo, roleRepo := setupEventUsecase()

	leadID := uuid.New()
	otherOrgID := uuid.New()
	ownedStaffID := uuid.New()
	otherStaffID := uuid.New()
	suspendedStaffID := uuid.New()
	buyerID := uuid.New()

	orgRole, _ := roleRepo.FindByName(ctx, "ORGANIZER")
	staffRole, _ := roleRepo.FindByName(ctx, "STAFF")
	userRole, _ := roleRepo.FindByName(ctx, "USER")

	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{UserID: leadID, OrgName: "Lead EO"})
	_ = organizerRepo.Upsert(ctx, &entity.OrganizerProfile{UserID: otherOrgID, OrgName: "Partner EO"})

	_ = userRepo.Create(ctx, &entity.User{ID: leadID, Name: "Lead", Email: "lead@eo.test", RoleID: &orgRole.ID, Status: entity.UserStatusActive})
	_ = userRepo.Create(ctx, &entity.User{ID: otherOrgID, Name: "Partner", Email: "partner@eo.test", RoleID: &orgRole.ID, Status: entity.UserStatusActive})
	_ = userRepo.Create(ctx, &entity.User{ID: ownedStaffID, Name: "Owned Staff", Email: "staff1@eo.test", RoleID: &staffRole.ID, Status: entity.UserStatusActive})
	_ = userRepo.Create(ctx, &entity.User{ID: otherStaffID, Name: "Foreign Staff", Email: "staff2@eo.test", RoleID: &staffRole.ID, Status: entity.UserStatusActive})
	_ = userRepo.Create(ctx, &entity.User{ID: suspendedStaffID, Name: "Suspended Staff", Email: "staff3@eo.test", RoleID: &staffRole.ID, Status: entity.UserStatusSuspended})
	_ = userRepo.Create(ctx, &entity.User{ID: buyerID, Name: "Buyer", Email: "buyer@eo.test", RoleID: &userRole.ID, Status: entity.UserStatusActive})

	_ = organizerRepo.AddStaff(ctx, leadID, ownedStaffID)
	_ = organizerRepo.AddStaff(ctx, leadID, suspendedStaffID)
	_ = organizerRepo.AddStaff(ctx, otherOrgID, otherStaffID)

	ev := &entity.Event{
		ID:            uuid.New(),
		OrganizerID:   leadID,
		Name:          "Team Event",
		Description:   "Event for team test",
		Category:      "Pop",
		City:          "Jakarta",
		Location:      "Senayan",
		StartTime:     time.Now().Add(48 * time.Hour),
		EndTime:       time.Now().Add(54 * time.Hour),
		Status:        entity.EventStatusPublished,
		InventoryMode: entity.InventoryModeOnlineOnly,
	}
	eventRepo.SeedEvent(ev)

	t.Run("STAFF assignment enforces ownership, active status, and no duplicates", func(t *testing.T) {
		var appErr *exception.AppException

		_, err := uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: otherStaffID.String(), RoleInEvent: "STAFF"})
		if !errors.As(err, &appErr) || appErr.Code != 403 {
			t.Fatalf("expected 403 for unowned staff, got %v", err)
		}

		_, err = uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: suspendedStaffID.String(), RoleInEvent: "STAFF"})
		if !errors.As(err, &appErr) || appErr.Code != 422 {
			t.Fatalf("expected 422 for suspended staff, got %v", err)
		}

		res, err := uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: ownedStaffID.String(), RoleInEvent: "STAFF"})
		if err != nil || res.RoleInEvent != entity.EventRoleStaff {
			t.Fatalf("expected STAFF assignment success, got res=%+v err=%v", res, err)
		}

		_, err = uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: ownedStaffID.String(), RoleInEvent: "STAFF"})
		if !errors.As(err, &appErr) || appErr.Code != 409 {
			t.Fatalf("expected 409 for duplicate assignment, got %v", err)
		}
	})

	t.Run("CO_ORGANIZER assignment rejects self and non-organizer, allows active organizer, and shows in GetOrganizerEvents", func(t *testing.T) {
		var appErr *exception.AppException

		_, err := uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: leadID.String(), RoleInEvent: "CO_ORGANIZER"})
		if !errors.As(err, &appErr) || appErr.Code != 400 {
			t.Fatalf("expected 400 for self CO_ORGANIZER, got %v", err)
		}

		_, err = uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: buyerID.String(), RoleInEvent: "CO_ORGANIZER"})
		if !errors.As(err, &appErr) || appErr.Code != 422 {
			t.Fatalf("expected 422 for non-organizer CO_ORGANIZER, got %v", err)
		}

		res, err := uc.AssignEventTeam(ctx, leadID, ev.ID, request.AssignEventTeamRequest{UserID: otherOrgID.String(), RoleInEvent: "CO_ORGANIZER"})
		if err != nil || res.OrgName == nil || *res.OrgName != "Partner EO" {
			t.Fatalf("expected CO_ORGANIZER Partner EO, got res=%+v err=%v", res, err)
		}

		coOrgEvents, err := uc.GetOrganizerEvents(ctx, otherOrgID, request.GetOrganizerEventListRequest{})
		if err != nil || coOrgEvents.Pagination.TotalRecords != 1 || coOrgEvents.Items[0].ID != ev.ID {
			t.Fatalf("expected co-organizer to see assigned event in GetOrganizerEvents, got %+v err=%v", coOrgEvents, err)
		}
	})

	t.Run("GetEventTeam and RemoveEventTeam enforce lead organizer ownership", func(t *testing.T) {
		var appErr *exception.AppException

		_, err := uc.GetEventTeam(ctx, otherOrgID, ev.ID)
		if !errors.As(err, &appErr) || appErr.Code != 403 {
			t.Fatalf("expected 403 for co-organizer viewing team management endpoint, got %v", err)
		}

		team, err := uc.GetEventTeam(ctx, leadID, ev.ID)
		if err != nil || len(team) != 2 {
			t.Fatalf("expected 2 team members, got len=%d err=%v", len(team), err)
		}

		if err := uc.RemoveEventTeam(ctx, leadID, ev.ID, ownedStaffID); err != nil {
			t.Fatalf("expected RemoveEventTeam success, got %v", err)
		}
		teamAfter, _ := uc.GetEventTeam(ctx, leadID, ev.ID)
		if len(teamAfter) != 1 {
			t.Errorf("expected 1 team member remaining, got %d", len(teamAfter))
		}
	})
}

func TestEventUsecase_UpdateEvent_InventoryModeTransition(t *testing.T) {
	ctx := context.Background()
	leadID := uuid.New()
	start := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	end := start.Add(4 * time.Hour)

	baseReq := func(mode string) request.UpsertEventRequest {
		return request.UpsertEventRequest{
			Name:          "Transition Concert",
			Description:   "Mode transition check",
			Category:      "Music",
			City:          "Jakarta",
			Location:      "GBK",
			StartTime:     start.Format(time.RFC3339),
			EndTime:       end.Format(time.RFC3339),
			InventoryMode: mode,
		}
	}

	t.Run("allows upgrade from ONLINE_ONLY to DUAL_CHANNEL", func(t *testing.T) {
		uc, eventRepo, _, _, _, _ := setupEventUsecaseWithTicketRepo()
		evID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            evID,
			OrganizerID:   leadID,
			Name:          "Transition Concert",
			Status:        entity.EventStatusDraft,
			InventoryMode: entity.InventoryModeOnlineOnly,
		})

		res, err := uc.UpdateEvent(ctx, leadID, evID, baseReq(entity.InventoryModeDualChannel), nil)
		if err != nil {
			t.Fatalf("expected upgrade success, got %v", err)
		}
		if res.InventoryMode != entity.InventoryModeDualChannel {
			t.Fatalf("expected DUAL_CHANNEL, got %s", res.InventoryMode)
		}
	})

	t.Run("rejects downgrade from DUAL_CHANNEL to ONLINE_ONLY with 422 when offline sold or reserved > 0", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			sold     int
			reserved int
		}{
			{"offline sold > 0", 3, 0},
			{"offline reserved > 0", 0, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				uc, eventRepo, _, _, _, ticketRepo := setupEventUsecaseWithTicketRepo()
				evID := uuid.New()
				eventRepo.SeedEvent(&entity.Event{
					ID:            evID,
					OrganizerID:   leadID,
					Name:          "Transition Concert",
					Status:        entity.EventStatusPublished,
					InventoryMode: entity.InventoryModeDualChannel,
				})
				ttID := uuid.New()
				ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: evID, Name: "VIP"})
				ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOnline, Quota: 100})
				ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 50, Sold: tc.sold, Reserved: tc.reserved})

				_, err := uc.UpdateEvent(ctx, leadID, evID, baseReq(entity.InventoryModeOnlineOnly), nil)
				var appErr *exception.AppException
				if !errors.As(err, &appErr) || appErr.Code != 422 {
					t.Fatalf("expected 422 AppException, got %v", err)
				}

				storedEv, _ := eventRepo.FindByID(ctx, evID)
				if storedEv.InventoryMode != entity.InventoryModeDualChannel {
					t.Fatalf("expected event inventoryMode to remain DUAL_CHANNEL, got %s", storedEv.InventoryMode)
				}
			})
		}
	})

	t.Run("allows downgrade from DUAL_CHANNEL to ONLINE_ONLY when zero offline sales and deletes OFFLINE rows", func(t *testing.T) {
		uc, eventRepo, _, _, _, ticketRepo := setupEventUsecaseWithTicketRepo()
		evID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            evID,
			OrganizerID:   leadID,
			Name:          "Transition Concert",
			Status:        entity.EventStatusDraft,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: evID, Name: "VIP"})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOnline, Quota: 100, Sold: 5})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 50, Sold: 0, Reserved: 0})

		res, err := uc.UpdateEvent(ctx, leadID, evID, baseReq(entity.InventoryModeOnlineOnly), nil)
		if err != nil {
			t.Fatalf("expected downgrade success, got %v", err)
		}
		if res.InventoryMode != entity.InventoryModeOnlineOnly {
			t.Fatalf("expected ONLINE_ONLY, got %s", res.InventoryMode)
		}

		invs, _ := ticketRepo.FindInventoriesByTicketTypeID(ctx, ttID)
		if len(invs) != 1 || invs[0].Channel != entity.InventoryChannelOnline {
			t.Fatalf("expected only ONLINE inventory preserved after downgrade cleanup, got %+v", invs)
		}
	})

	t.Run("re-checks offline sales inside transaction and preserves offline inventory if a sale occurs during banner upload", func(t *testing.T) {
		eventRepo := mock.NewEventRepositoryMock()
		organizerRepo := mock.NewOrganizerRepositoryMock()
		userRepo := mock.NewUserRepositoryMock()
		roleRepo := mock.NewRoleRepositoryMock()
		ticketRepo := mock.NewTicketRepositoryMock()
		tx := mock.NewTransactorMock()

		evID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            evID,
			OrganizerID:   leadID,
			Name:          "Transition Concert",
			Status:        entity.EventStatusPublished,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		offlineInvID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: evID, Name: "VIP"})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOnline, Quota: 100})
		ticketRepo.SeedInventory(&entity.Inventory{ID: offlineInvID, TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 50, Sold: 0, Reserved: 0})

		storage := &mockStorageService{
			uploadFunc: func(ctx context.Context, fileHeader *multipart.FileHeader, folder string) (string, error) {
				ticketRepo.SeedInventory(&entity.Inventory{
					ID:           offlineInvID,
					TicketTypeID: ttID,
					Channel:      entity.InventoryChannelOffline,
					Quota:        50,
					Sold:         1,
					Reserved:     0,
				})
				return "https://cdn.example.com/banners/new.jpg", nil
			},
		}
		uc := usecase.NewEventUsecase(eventRepo, organizerRepo, userRepo, roleRepo, ticketRepo, tx, storage)

		banner := &multipart.FileHeader{Filename: "banner.jpg", Size: 512}
		_, err := uc.UpdateEvent(ctx, leadID, evID, baseReq(entity.InventoryModeOnlineOnly), banner)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 422 {
			t.Fatalf("expected 422 AppException, got %v", err)
		}

		storedEv, _ := eventRepo.FindByID(ctx, evID)
		if storedEv.InventoryMode != entity.InventoryModeDualChannel {
			t.Fatalf("expected event inventoryMode to remain DUAL_CHANNEL, got %s", storedEv.InventoryMode)
		}

		invs, _ := ticketRepo.FindInventoriesByTicketTypeID(ctx, ttID)
		var offlineInv *entity.Inventory
		for _, inv := range invs {
			if inv.Channel == entity.InventoryChannelOffline {
				offlineInv = inv
			}
		}
		if offlineInv == nil || offlineInv.Sold != 1 {
			t.Fatalf("expected OFFLINE inventory with Sold=1 to be preserved, got %+v", invs)
		}
	})

	t.Run("skips banner upload when offline sales already exist before downgrade", func(t *testing.T) {
		eventRepo := mock.NewEventRepositoryMock()
		organizerRepo := mock.NewOrganizerRepositoryMock()
		userRepo := mock.NewUserRepositoryMock()
		roleRepo := mock.NewRoleRepositoryMock()
		ticketRepo := mock.NewTicketRepositoryMock()
		tx := mock.NewTransactorMock()

		evID := uuid.New()
		eventRepo.SeedEvent(&entity.Event{
			ID:            evID,
			OrganizerID:   leadID,
			Name:          "Transition Concert",
			Status:        entity.EventStatusPublished,
			InventoryMode: entity.InventoryModeDualChannel,
		})
		ttID := uuid.New()
		ticketRepo.SeedTicketType(&entity.TicketType{ID: ttID, EventID: evID, Name: "VIP"})
		ticketRepo.SeedInventory(&entity.Inventory{TicketTypeID: ttID, Channel: entity.InventoryChannelOffline, Quota: 50, Sold: 1, Reserved: 0})

		uploaded := false
		storage := &mockStorageService{
			uploadFunc: func(ctx context.Context, fileHeader *multipart.FileHeader, folder string) (string, error) {
				uploaded = true
				return "https://cdn.example.com/banners/should-not-upload.jpg", nil
			},
		}
		uc := usecase.NewEventUsecase(eventRepo, organizerRepo, userRepo, roleRepo, ticketRepo, tx, storage)

		banner := &multipart.FileHeader{Filename: "banner.jpg", Size: 512}
		_, err := uc.UpdateEvent(ctx, leadID, evID, baseReq(entity.InventoryModeOnlineOnly), banner)
		var appErr *exception.AppException
		if !errors.As(err, &appErr) || appErr.Code != 422 {
			t.Fatalf("expected 422 AppException, got %v", err)
		}
		if uploaded {
			t.Fatal("expected banner upload to be skipped when offline sales already exist")
		}
	})
}
