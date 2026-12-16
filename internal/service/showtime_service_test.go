package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
)

func validShowtimeRequest() request.CreateAndUpdateShowtimeRequest {
	start := time.Now().Add(2 * time.Hour)

	return request.CreateAndUpdateShowtimeRequest{
		MovieID:   1,
		StudioID:  2,
		StartTime: start,
		EndTime:   start.Add(2 * time.Hour),
		Price:     50000,
	}
}

func newShowtimeService(
	showtimeRepo *fakeShowtimeRepo,
	movieRepo *fakeMovieRepo,
	studioRepo *fakeStudioRepo,
) service.ShowtimeService {
	return service.NewShowtimeService(showtimeRepo, movieRepo, studioRepo)
}

func TestCreateShowtime_Success(t *testing.T) {
	repo := newFakeShowtimeRepo()
	svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))
	req := validShowtimeRequest()

	res, err := svc.CreateShowtime(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.MovieID != 1 || res.StudioID != 2 || res.Price != 50000 {
		t.Errorf("unexpected response: %+v", res)
	}

	if len(repo.created) != 1 {
		t.Fatalf("created = %d showtimes, want 1", len(repo.created))
	}

	if len(repo.conflictCalls) != 1 {
		t.Fatalf("conflict check calls = %d, want 1", len(repo.conflictCalls))
	}

	// Showtime baru belum punya ID, jadi tidak ada yang dikecualikan.
	if repo.conflictCalls[0].excludeID != 0 {
		t.Errorf("excludeID = %d, want 0", repo.conflictCalls[0].excludeID)
	}
}

func TestCreateShowtime_Validation(t *testing.T) {
	past := time.Now().Add(-2 * time.Hour)

	tests := []struct {
		name    string
		mutate  func(r *request.CreateAndUpdateShowtimeRequest)
		wantErr error
	}{
		{
			name: "end equals start",
			mutate: func(r *request.CreateAndUpdateShowtimeRequest) {
				r.EndTime = r.StartTime
			},
			wantErr: appErrors.ErrInvalidShowtimeTime,
		},
		{
			name: "end before start",
			mutate: func(r *request.CreateAndUpdateShowtimeRequest) {
				r.EndTime = r.StartTime.Add(-time.Hour)
			},
			wantErr: appErrors.ErrInvalidShowtimeTime,
		},
		{
			name: "start in the past",
			mutate: func(r *request.CreateAndUpdateShowtimeRequest) {
				r.StartTime = past
				r.EndTime = past.Add(time.Hour)
			},
			wantErr: appErrors.ErrInvalidShowtimeInPast,
		},
		{
			name: "zero price",
			mutate: func(r *request.CreateAndUpdateShowtimeRequest) {
				r.Price = 0
			},
			wantErr: appErrors.ErrInvalidShowtimePrice,
		},
		{
			name: "negative price",
			mutate: func(r *request.CreateAndUpdateShowtimeRequest) {
				r.Price = -1
			},
			wantErr: appErrors.ErrInvalidShowtimePrice,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeShowtimeRepo()
			svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

			req := validShowtimeRequest()
			tt.mutate(&req)

			_, err := svc.CreateShowtime(context.Background(), req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if len(repo.created) != 0 {
				t.Errorf("showtime must not be created, got %d", len(repo.created))
			}
		})
	}
}

func TestCreateShowtime_DependenciesAndConflict(t *testing.T) {
	t.Run("movie not found", func(t *testing.T) {
		repo := newFakeShowtimeRepo()
		svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo(2))

		_, err := svc.CreateShowtime(context.Background(), validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrMovieNotFound) {
			t.Fatalf("error = %v, want ErrMovieNotFound", err)
		}
	})

	t.Run("studio not found", func(t *testing.T) {
		repo := newFakeShowtimeRepo()
		svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo())

		_, err := svc.CreateShowtime(context.Background(), validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrStudioNotFound) {
			t.Fatalf("error = %v, want ErrStudioNotFound", err)
		}
	})

	t.Run("unexpected movie repo error is passed through", func(t *testing.T) {
		dbErr := errors.New("db down")
		movieRepo := newFakeMovieRepo(1)
		movieRepo.err = dbErr

		svc := newShowtimeService(newFakeShowtimeRepo(), movieRepo, newFakeStudioRepo(2))

		_, err := svc.CreateShowtime(context.Background(), validShowtimeRequest())
		if !errors.Is(err, dbErr) {
			t.Fatalf("error = %v, want %v", err, dbErr)
		}
	})

	t.Run("conflicting showtime", func(t *testing.T) {
		repo := newFakeShowtimeRepo()
		repo.conflicts = []models.Showtime{{ID: 9}}
		svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

		_, err := svc.CreateShowtime(context.Background(), validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrShowtimeConflict) {
			t.Fatalf("error = %v, want ErrShowtimeConflict", err)
		}

		if len(repo.created) != 0 {
			t.Errorf("showtime must not be created on conflict")
		}
	})

	t.Run("conflict lookup error is passed through", func(t *testing.T) {
		dbErr := errors.New("db down")
		repo := newFakeShowtimeRepo()
		repo.conflictErr = dbErr
		svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

		_, err := svc.CreateShowtime(context.Background(), validShowtimeRequest())
		if !errors.Is(err, dbErr) {
			t.Fatalf("error = %v, want %v", err, dbErr)
		}
	})
}

// Regression: sebelumnya UpdateShowtime membandingkan StartTime dengan dirinya
// sendiri sehingga update selalu gagal dengan ErrInvalidShowtimeTime.
func TestUpdateShowtime_Success(t *testing.T) {
	existing := &models.Showtime{ID: 5, MovieID: 1, StudioID: 2, Price: 40000}
	repo := newFakeShowtimeRepo(existing)
	svc := newShowtimeService(repo, newFakeMovieRepo(1, 3), newFakeStudioRepo(2, 4))

	req := validShowtimeRequest()
	req.MovieID = 3
	req.StudioID = 4
	req.Price = 65000

	res, err := svc.UpdateShowtime(context.Background(), 5, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.MovieID != 3 || res.StudioID != 4 || res.Price != 65000 {
		t.Errorf("unexpected response: %+v", res)
	}

	if len(repo.updated) != 1 {
		t.Fatalf("updated = %d showtimes, want 1", len(repo.updated))
	}

	got := repo.updated[0]
	if got.ID != 5 || got.MovieID != 3 || got.StudioID != 4 || got.Price != 65000 {
		t.Errorf("unexpected persisted showtime: %+v", got)
	}
	if !got.StartTime.Equal(req.StartTime) || !got.EndTime.Equal(req.EndTime) {
		t.Errorf("times were not updated: %+v", got)
	}
}

// Regression: cek konflik harus mengecualikan showtime yang sedang diedit,
// kalau tidak jadwal itu bentrok dengan dirinya sendiri.
func TestUpdateShowtime_ConflictCheckExcludesItself(t *testing.T) {
	repo := newFakeShowtimeRepo(&models.Showtime{ID: 5, MovieID: 1, StudioID: 2})
	svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

	if _, err := svc.UpdateShowtime(context.Background(), 5, validShowtimeRequest()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repo.conflictCalls) != 1 {
		t.Fatalf("conflict check calls = %d, want 1", len(repo.conflictCalls))
	}

	if repo.conflictCalls[0].excludeID != 5 {
		t.Errorf("excludeID = %d, want 5", repo.conflictCalls[0].excludeID)
	}
}

func TestUpdateShowtime_Errors(t *testing.T) {
	t.Run("showtime not found", func(t *testing.T) {
		svc := newShowtimeService(newFakeShowtimeRepo(), newFakeMovieRepo(1), newFakeStudioRepo(2))

		_, err := svc.UpdateShowtime(context.Background(), 99, validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrShowtimeNotFound) {
			t.Fatalf("error = %v, want ErrShowtimeNotFound", err)
		}
	})

	t.Run("end before start", func(t *testing.T) {
		repo := newFakeShowtimeRepo(&models.Showtime{ID: 5})
		svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

		req := validShowtimeRequest()
		req.EndTime = req.StartTime.Add(-time.Minute)

		_, err := svc.UpdateShowtime(context.Background(), 5, req)
		if !errors.Is(err, appErrors.ErrInvalidShowtimeTime) {
			t.Fatalf("error = %v, want ErrInvalidShowtimeTime", err)
		}

		if len(repo.updated) != 0 {
			t.Errorf("showtime must not be updated")
		}
	})

	t.Run("conflict with another showtime", func(t *testing.T) {
		repo := newFakeShowtimeRepo(&models.Showtime{ID: 5})
		repo.conflicts = []models.Showtime{{ID: 6}}
		svc := newShowtimeService(repo, newFakeMovieRepo(1), newFakeStudioRepo(2))

		_, err := svc.UpdateShowtime(context.Background(), 5, validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrShowtimeConflict) {
			t.Fatalf("error = %v, want ErrShowtimeConflict", err)
		}

		if len(repo.updated) != 0 {
			t.Errorf("showtime must not be updated on conflict")
		}
	})

	t.Run("movie not found", func(t *testing.T) {
		repo := newFakeShowtimeRepo(&models.Showtime{ID: 5})
		svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo(2))

		_, err := svc.UpdateShowtime(context.Background(), 5, validShowtimeRequest())
		if !errors.Is(err, appErrors.ErrMovieNotFound) {
			t.Fatalf("error = %v, want ErrMovieNotFound", err)
		}
	})
}

func TestDeleteShowtime(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		repo := newFakeShowtimeRepo()
		svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

		err := svc.DeleteShowtime(context.Background(), 99)
		if !errors.Is(err, appErrors.ErrShowtimeNotFound) {
			t.Fatalf("error = %v, want ErrShowtimeNotFound", err)
		}

		if len(repo.deleted) != 0 {
			t.Errorf("nothing should be deleted")
		}
	})

	t.Run("success", func(t *testing.T) {
		repo := newFakeShowtimeRepo(&models.Showtime{ID: 5})
		svc := newShowtimeService(repo, newFakeMovieRepo(), newFakeStudioRepo())

		if err := svc.DeleteShowtime(context.Background(), 5); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(repo.deleted) != 1 || repo.deleted[0] != 5 {
			t.Errorf("deleted = %v, want [5]", repo.deleted)
		}
	})
}
