package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
)

func TestGetAllShowtimes_NoFilter(t *testing.T) {
	repo := newFakeShowtimeRepo()
	svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

	if _, _, err := svc.GetAllShowtimes(context.Background(), 2, 5, request.ShowtimeFilterRequest{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.listCalls != 1 || repo.listPage != 2 || repo.listLimit != 5 {
		t.Errorf("repo called %d times with page=%d limit=%d, want 1 call with page=2 limit=5",
			repo.listCalls, repo.listPage, repo.listLimit)
	}

	if !reflect.DeepEqual(repo.listFilter, repository.ShowtimeFilter{}) {
		t.Errorf("filter = %+v, want empty filter", repo.listFilter)
	}
}

func TestGetAllShowtimes_MovieAndTheaterFilter(t *testing.T) {
	repo := newFakeShowtimeRepo()
	svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

	_, _, err := svc.GetAllShowtimes(context.Background(), 1, 10, request.ShowtimeFilterRequest{
		MovieID:   3,
		TheaterID: 2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.listFilter.MovieID != 3 || repo.listFilter.TheaterID != 2 {
		t.Errorf("filter = %+v, want MovieID=3 TheaterID=2", repo.listFilter)
	}

	if repo.listFilter.From != nil || repo.listFilter.To != nil {
		t.Errorf("date range must stay empty when no date is given: %+v", repo.listFilter)
	}
}

func TestGetAllShowtimes_DateBecomesOneDayRangeInLocalTime(t *testing.T) {
	repo := newFakeShowtimeRepo()
	svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

	_, _, err := svc.GetAllShowtimes(context.Background(), 1, 10, request.ShowtimeFilterRequest{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFrom := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	wantTo := time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)

	if repo.listFilter.From == nil || !repo.listFilter.From.Equal(wantFrom) {
		t.Errorf("From = %v, want %v", repo.listFilter.From, wantFrom)
	}

	if repo.listFilter.To == nil || !repo.listFilter.To.Equal(wantTo) {
		t.Errorf("To = %v, want %v", repo.listFilter.To, wantTo)
	}
}

func TestGetAllShowtimes_InvalidDate(t *testing.T) {
	invalid := []string{
		"20-12-2026",
		"2026/12/20",
		"2026-13-01",
		"2026-02-30",
		"besok",
		"2026-12-20T10:00:00Z",
	}

	for _, date := range invalid {
		t.Run(date, func(t *testing.T) {
			repo := newFakeShowtimeRepo()
			svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

			_, _, err := svc.GetAllShowtimes(context.Background(), 1, 10, request.ShowtimeFilterRequest{Date: date})
			if !errors.Is(err, appErrors.ErrInvalidShowtimeFilterDate) {
				t.Fatalf("error = %v, want ErrInvalidShowtimeFilterDate", err)
			}

			if repo.listCalls != 0 {
				t.Errorf("repository must not be queried for an invalid date")
			}
		})
	}
}

func TestGetAllShowtimes_ReturnsMappedResultAndTotal(t *testing.T) {
	repo := newFakeShowtimeRepo()
	repo.listResult = []models.Showtime{
		{ID: 1, MovieID: 3, StudioID: 4, Price: 35000},
		{ID: 2, MovieID: 3, StudioID: 5, Price: 50000},
	}
	repo.listTotal = 12
	svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

	res, total, err := svc.GetAllShowtimes(context.Background(), 1, 2, request.ShowtimeFilterRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if total != 12 {
		t.Errorf("total = %d, want 12", total)
	}

	if len(res) != 2 || res[0].ID != 1 || res[1].ID != 2 || res[1].Price != 50000 {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestGetAllShowtimes_EmptyResultIsNotNil(t *testing.T) {
	svc := newShowtimeService(newFakeShowtimeRepo(), newFakeMovieRepo(), newFakeStudioRepo())

	res, total, err := svc.GetAllShowtimes(context.Background(), 1, 10, request.ShowtimeFilterRequest{MovieID: 99})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res == nil || len(res) != 0 || total != 0 {
		t.Errorf("result = %#v total = %d, want empty non-nil slice (JSON []) and total 0", res, total)
	}
}

func TestGetAllShowtimes_RepositoryError(t *testing.T) {
	dbErr := errors.New("db down")
	repo := newFakeShowtimeRepo()
	repo.listErr = dbErr
	svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

	_, _, err := svc.GetAllShowtimes(context.Background(), 1, 10, request.ShowtimeFilterRequest{})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want %v", err, dbErr)
	}
}
