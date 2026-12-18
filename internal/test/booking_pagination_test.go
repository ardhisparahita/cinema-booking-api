package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/models"
)

// Menguji FindBookingByUserID dengan DB sungguhan. Semua booking sengaja dibuat dengan
// created_at yang sama, supaya terbukti urutannya tetap stabil (id DESC sebagai pembeda)
// dan halaman tidak saling tumpang tindih.
func TestBookingPagination(t *testing.T) {
	deps := SetupTestDependencies(t)
	data := createBookingTestData(t, deps.DB)
	ctx := context.Background()

	sameTime := time.Now().Add(-time.Hour).Truncate(time.Second)
	expiresAt := time.Now().Add(time.Hour)
	prefix := time.Now().UnixMilli()

	const count = 5
	ids := make([]uint, 0, count)

	for i := 0; i < count; i++ {
		booking := models.Booking{
			BookingCode: fmt.Sprintf("PG%d%d", prefix, i),
			UserID:      data.User.ID,
			ShowtimeID:  data.Showtime.ID,
			TotalPrice:  35000,
			Status:      "cancelled",
			ExpiresAt:   &expiresAt,
			CreatedAt:   sameTime,
		}

		if err := deps.DB.Create(&booking).Error; err != nil {
			t.Fatalf("failed to create booking %d: %v", i, err)
		}

		ids = append(ids, booking.ID)
	}

	// Urutan yang diharapkan: id terbesar (terakhir dibuat) lebih dulu.
	want := make([]uint, 0, count)
	for i := len(ids) - 1; i >= 0; i-- {
		want = append(want, ids[i])
	}

	var got []uint

	for page, wantLen := range []int{2, 2, 1, 0} {
		rows, total, err := deps.BookingRepo.FindBookingByUserID(ctx, data.User.ID, page+1, 2)
		if err != nil {
			t.Fatalf("page %d: unexpected error: %v", page+1, err)
		}

		if total != count {
			t.Errorf("page %d: total = %d, want %d", page+1, total, count)
		}

		if len(rows) != wantLen {
			t.Fatalf("page %d: got %d rows, want %d", page+1, len(rows), wantLen)
		}

		for _, row := range rows {
			got = append(got, row.ID)
		}
	}

	if len(got) != len(want) {
		t.Fatalf("pages returned %d bookings in total, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order across pages = %v, want %v (no duplicates, newest first)", got, want)
		}
	}

	t.Run("limit larger than total returns everything", func(t *testing.T) {
		rows, total, err := deps.BookingRepo.FindBookingByUserID(ctx, data.User.ID, 1, 50)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(rows) != count || total != count {
			t.Errorf("got %d rows with total %d, want %d", len(rows), total, count)
		}
	})

	t.Run("user without bookings", func(t *testing.T) {
		rows, total, err := deps.BookingRepo.FindBookingByUserID(ctx, data.User.ID+100000, 1, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(rows) != 0 || total != 0 {
			t.Errorf("got %d rows with total %d, want none", len(rows), total)
		}
	})
}
