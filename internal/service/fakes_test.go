package service_test

import (
	"context"
	"time"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
)

// ---------------------------------------------------------------------------
// fakeShowtimeRepo
// ---------------------------------------------------------------------------

type conflictCall struct {
	studioID  uint
	start     time.Time
	end       time.Time
	excludeID uint
}

type fakeShowtimeRepo struct {
	byID        map[uint]*models.Showtime
	conflicts   []models.Showtime
	conflictErr error

	listResult []models.Showtime
	listTotal  int64
	listErr    error
	listCalls  int
	listPage   int
	listLimit  int
	listFilter repository.ShowtimeFilter

	conflictCalls []conflictCall
	created       []models.Showtime
	updated       []models.Showtime
	deleted       []uint
}

func newFakeShowtimeRepo(existing ...*models.Showtime) *fakeShowtimeRepo {
	r := &fakeShowtimeRepo{byID: make(map[uint]*models.Showtime)}
	for _, s := range existing {
		r.byID[s.ID] = s
	}
	return r
}

func (r *fakeShowtimeRepo) CreateShowtime(_ context.Context, showtime *models.Showtime) error {
	showtime.ID = 100
	r.created = append(r.created, *showtime)
	return nil
}

func (r *fakeShowtimeRepo) FindAllShowtimes(_ context.Context, page, limit int, filter repository.ShowtimeFilter) ([]models.Showtime, int64, error) {
	r.listCalls++
	r.listPage = page
	r.listLimit = limit
	r.listFilter = filter

	return r.listResult, r.listTotal, r.listErr
}

func (r *fakeShowtimeRepo) FindShowtimeByID(_ context.Context, id uint) (*models.Showtime, error) {
	s, ok := r.byID[id]
	if !ok {
		return nil, appErrors.ErrShowtimeNotFound
	}
	copied := *s
	return &copied, nil
}

func (r *fakeShowtimeRepo) FindShowtimeByStudioAndTime(_ context.Context, studioID uint, startTime time.Time, endTime time.Time, excludeID uint) ([]models.Showtime, error) {
	r.conflictCalls = append(r.conflictCalls, conflictCall{
		studioID:  studioID,
		start:     startTime,
		end:       endTime,
		excludeID: excludeID,
	})
	return r.conflicts, r.conflictErr
}

func (r *fakeShowtimeRepo) UpdateShowtime(_ context.Context, showtime *models.Showtime) error {
	r.updated = append(r.updated, *showtime)
	return nil
}

func (r *fakeShowtimeRepo) DeleteShowtime(_ context.Context, id uint) error {
	r.deleted = append(r.deleted, id)
	return nil
}

// ---------------------------------------------------------------------------
// fakeMovieRepo
// ---------------------------------------------------------------------------

type fakeMovieRepo struct {
	exists map[uint]bool
	err    error
}

func newFakeMovieRepo(ids ...uint) *fakeMovieRepo {
	r := &fakeMovieRepo{exists: make(map[uint]bool)}
	for _, id := range ids {
		r.exists[id] = true
	}
	return r
}

func (r *fakeMovieRepo) CreateMovie(_ context.Context, _ *models.Movie) error { return nil }

func (r *fakeMovieRepo) FindAllMovies(_ context.Context, _, _ int) ([]models.Movie, int64, error) {
	return nil, 0, nil
}

func (r *fakeMovieRepo) FindMovieByID(_ context.Context, id uint) (*models.Movie, error) {
	if r.err != nil {
		return nil, r.err
	}
	if !r.exists[id] {
		return nil, appErrors.ErrMovieNotFound
	}
	return &models.Movie{ID: id}, nil
}

func (r *fakeMovieRepo) UpdateMovie(_ context.Context, _ *models.Movie) error { return nil }
func (r *fakeMovieRepo) DeleteMovie(_ context.Context, _ uint) error          { return nil }

func (r *fakeMovieRepo) CreateMovieGenres(_ context.Context, _ []models.MovieGenre) error {
	return nil
}

func (r *fakeMovieRepo) FindMovieGenres(_ context.Context, _ uint) ([]models.MovieGenre, error) {
	return nil, nil
}

func (r *fakeMovieRepo) DeleteMovieGenres(_ context.Context, _ uint) error { return nil }

func (r *fakeMovieRepo) FindGenresByIDs(_ context.Context, _ []uint) ([]models.Genre, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// fakeStudioRepo
// ---------------------------------------------------------------------------

type fakeStudioRepo struct {
	exists map[uint]bool
	err    error
}

func newFakeStudioRepo(ids ...uint) *fakeStudioRepo {
	r := &fakeStudioRepo{exists: make(map[uint]bool)}
	for _, id := range ids {
		r.exists[id] = true
	}
	return r
}

func (r *fakeStudioRepo) CreateStudio(_ context.Context, _ *models.Studio) error { return nil }

func (r *fakeStudioRepo) FindAllStudios(_ context.Context, _ uint) ([]models.Studio, error) {
	return nil, nil
}

func (r *fakeStudioRepo) FindStudioByID(_ context.Context, id uint) (*models.Studio, error) {
	if r.err != nil {
		return nil, r.err
	}
	if !r.exists[id] {
		return nil, appErrors.ErrStudioNotFound
	}
	return &models.Studio{ID: id}, nil
}

func (r *fakeStudioRepo) FindStudioByName(_ context.Context, _ uint, _ string) (*models.Studio, error) {
	return nil, nil
}

func (r *fakeStudioRepo) UpdateStudio(_ context.Context, _ *models.Studio) error { return nil }
func (r *fakeStudioRepo) DeleteStudio(_ context.Context, _ uint) error           { return nil }

// ---------------------------------------------------------------------------
// fakeUserRepo
// ---------------------------------------------------------------------------

type fakeUserRepo struct {
	users         []*models.User
	findEmailErr  error // dikembalikan oleh FindUserByEmail kalau diisi
	refreshTokens map[string]*models.RefreshToken

	createdUsers   []models.User
	createdRefresh []models.RefreshToken
	revoked        []string
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{refreshTokens: make(map[string]*models.RefreshToken)}
}

func (r *fakeUserRepo) addUser(u *models.User) {
	r.users = append(r.users, u)
}

func (r *fakeUserRepo) CreateUser(_ context.Context, user *models.User) error {
	user.ID = uint(len(r.users) + 1)
	r.users = append(r.users, user)
	r.createdUsers = append(r.createdUsers, *user)
	return nil
}

func (r *fakeUserRepo) FindUserByEmail(_ context.Context, email string) (*models.User, error) {
	if r.findEmailErr != nil {
		return nil, r.findEmailErr
	}
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, appErrors.ErrUserNotFound
}

func (r *fakeUserRepo) FindUserByID(_ context.Context, id uint) (*models.User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, appErrors.ErrUserNotFound
}

func (r *fakeUserRepo) CreateRefreshToken(_ context.Context, token *models.RefreshToken) error {
	r.createdRefresh = append(r.createdRefresh, *token)
	r.refreshTokens[token.Token] = token
	return nil
}

func (r *fakeUserRepo) FindRefreshToken(_ context.Context, tokenHash string) (*models.RefreshToken, error) {
	t, ok := r.refreshTokens[tokenHash]
	if !ok {
		return nil, appErrors.ErrRefreshNotFound
	}
	return t, nil
}

func (r *fakeUserRepo) RevokeRefreshToken(_ context.Context, tokenHash string, _ time.Time) error {
	if _, ok := r.refreshTokens[tokenHash]; !ok {
		return appErrors.ErrRefreshNotFound
	}
	r.revoked = append(r.revoked, tokenHash)
	return nil
}

func (r *fakeUserRepo) UpdateUser(_ context.Context, _ *models.User) error { return nil }
func (r *fakeUserRepo) DeleteUser(_ context.Context, _ uint) error         { return nil }
