package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
	"github.com/prosite-id/demo-kalender/backend/internal/repo/memory"
	"github.com/prosite-id/demo-kalender/backend/internal/usecase"
)

func newService() *usecase.EventService {
	fixed := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	return usecase.NewEventService(memory.NewEvents(), func() time.Time { return fixed })
}

func TestCreateAndListMonth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService()

	if _, err := svc.Create(ctx, "  Libur nasional  ", "", "2027-01-01"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Create(ctx, "Rapat", "", "2027-02-10"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := svc.ListMonth(ctx, "2027-01")
	if err != nil {
		t.Fatalf("ListMonth: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Libur nasional" {
		t.Fatalf("ListMonth(2027-01) = %+v, want only the holiday with its title trimmed", got)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	_, err := newService().Create(context.Background(), "", "", "2027-01-01")
	if !errors.Is(err, entity.ErrInvalid) {
		t.Fatalf("Create with blank title = %v, want ErrInvalid", err)
	}
}

func TestListMonthRejectsBadMonth(t *testing.T) {
	t.Parallel()
	_, err := newService().ListMonth(context.Background(), "2027-13")
	if !errors.Is(err, entity.ErrInvalid) {
		t.Fatalf("ListMonth(2027-13) = %v, want ErrInvalid", err)
	}
}

func TestDeleteTwiceReportsNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService()
	e, err := svc.Create(ctx, "Ujian", "", "2027-03-15")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Delete(ctx, e.ID); err != nil {
		t.Fatalf("first Delete: %v", err)
	}
	if err := svc.Delete(ctx, e.ID); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("second Delete = %v, want ErrNotFound", err)
	}
}
