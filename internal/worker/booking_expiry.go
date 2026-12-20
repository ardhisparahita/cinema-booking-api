package worker

import (
	"context"
	"log/slog"
	"time"
)

// BookingExpirer dipenuhi oleh service.BookingService. Interface ini sengaja sempit
// supaya worker tidak bergantung pada seluruh service dan mudah dites.
type BookingExpirer interface {
	ExpireBooking(ctx context.Context) error
}

type BookingExpiryWorker struct {
	Service  BookingExpirer
	Interval time.Duration
}

func NewBookingExpiryWorker(service BookingExpirer, interval time.Duration) *BookingExpiryWorker {
	return &BookingExpiryWorker{
		Service:  service,
		Interval: interval,
	}
}

// Start menjalankan worker sampai ctx dibatalkan. Pekerjaan yang sedang berjalan saat
// shutdown dimulai dibiarkan selesai (context.WithoutCancel), supaya tidak berhenti di
// tengah transaksi dan meninggalkan booking setengah kedaluwarsa. Tick berikutnya tidak
// akan dimulai karena loop langsung keluar.
func (w *BookingExpiryWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := w.Service.ExpireBooking(context.WithoutCancel(ctx)); err != nil {
				slog.Error("failed to expire bookings", "error", err)
			}
		case <-ctx.Done():
			return
		}
	}
}
