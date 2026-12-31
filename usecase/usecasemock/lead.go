package usecasemock

import (
	"context"
	"time"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// LeadUsecase mocks *usecase.LeadUsecase.
type LeadUsecase struct {
	CreateFunc     func(ctx context.Context, ownerID int64, req usecase.CreateLeadRequest) (*domain.Lead, error)
	ImportFunc     func(ctx context.Context, ownerID int64, rows []usecase.CreateLeadRequest) (*usecase.ImportResult, error)
	GetFunc        func(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	ListFunc       func(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error)
	UpdateFunc     func(ctx context.Context, ownerID, id int64, req usecase.UpdateLeadRequest) (*domain.Lead, error)
	DeleteFunc     func(ctx context.Context, ownerID, id int64) error
	LogEventFunc   func(ctx context.Context, ownerID, id int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error)
	ListEventsFunc func(ctx context.Context, ownerID, id, beforeID int64, limit int32) ([]domain.LeadEvent, error)
	StatsFunc      func(ctx context.Context, ownerID int64, tz string) (*domain.LeadStats, error)
}

func (m *LeadUsecase) Create(ctx context.Context, ownerID int64, req usecase.CreateLeadRequest) (*domain.Lead, error) {
	if m.CreateFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateFunc(ctx, ownerID, req)
}

func (m *LeadUsecase) Import(ctx context.Context, ownerID int64, rows []usecase.CreateLeadRequest) (*usecase.ImportResult, error) {
	if m.ImportFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ImportFunc(ctx, ownerID, rows)
}

func (m *LeadUsecase) Get(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	if m.GetFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.GetFunc(ctx, ownerID, id)
}

func (m *LeadUsecase) List(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
	if m.ListFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListFunc(ctx, ownerID, filter, after, limit)
}

func (m *LeadUsecase) Update(ctx context.Context, ownerID, id int64, req usecase.UpdateLeadRequest) (*domain.Lead, error) {
	if m.UpdateFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.UpdateFunc(ctx, ownerID, id, req)
}

func (m *LeadUsecase) Delete(ctx context.Context, ownerID, id int64) error {
	if m.DeleteFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteFunc(ctx, ownerID, id)
}

func (m *LeadUsecase) LogEvent(ctx context.Context, ownerID, id int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
	if m.LogEventFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.LogEventFunc(ctx, ownerID, id, kind, body)
}

func (m *LeadUsecase) ListEvents(ctx context.Context, ownerID, id, beforeID int64, limit int32) ([]domain.LeadEvent, error) {
	if m.ListEventsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListEventsFunc(ctx, ownerID, id, beforeID, limit)
}

func (m *LeadUsecase) Stats(ctx context.Context, ownerID int64, tz string) (*domain.LeadStats, error) {
	if m.StatsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.StatsFunc(ctx, ownerID, tz)
}

// LeadRepository mocks usecase.LeadRepository. RunInTx runs the function directly
// unless RunInTxFunc is set.
type LeadRepository struct {
	RunInTxFunc          func(ctx context.Context, fn func(context.Context) error) error
	CreateLeadFunc       func(ctx context.Context, lead domain.Lead) (*domain.Lead, error)
	ImportLeadsFunc      func(ctx context.Context, ownerID int64, leads []domain.Lead) ([]int64, error)
	GetLeadFunc          func(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	LockLeadFunc         func(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	LockLeadByEmailFunc  func(ctx context.Context, ownerID int64, email string) (*domain.Lead, error)
	ListLeadsFunc        func(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error)
	UpdateLeadFunc       func(ctx context.Context, lead domain.Lead) (*domain.Lead, error)
	DeleteLeadFunc       func(ctx context.Context, ownerID, id int64) error
	CreateLeadEventFunc  func(ctx context.Context, ownerID, leadID int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error)
	CreateLeadEventsFunc func(ctx context.Context, ownerID int64, leadIDs []int64, kind domain.LeadEventKind, body string) error
	ListLeadEventsFunc   func(ctx context.Context, ownerID, leadID, beforeID int64, limit int32) ([]domain.LeadEvent, error)
	LeadStatsFunc        func(ctx context.Context, ownerID int64, tz string, today, since time.Time) (*domain.LeadStats, error)
}

var _ usecase.LeadRepository = (*LeadRepository)(nil)

func (m *LeadRepository) CreateLead(ctx context.Context, lead domain.Lead) (*domain.Lead, error) {
	if m.CreateLeadFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateLeadFunc(ctx, lead)
}

func (m *LeadRepository) ImportLeads(ctx context.Context, ownerID int64, leads []domain.Lead) ([]int64, error) {
	if m.ImportLeadsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ImportLeadsFunc(ctx, ownerID, leads)
}

func (m *LeadRepository) GetLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	if m.GetLeadFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.GetLeadFunc(ctx, ownerID, id)
}

func (m *LeadRepository) LockLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	if m.LockLeadFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.LockLeadFunc(ctx, ownerID, id)
}

func (m *LeadRepository) LockLeadByEmail(ctx context.Context, ownerID int64, email string) (*domain.Lead, error) {
	if m.LockLeadByEmailFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.LockLeadByEmailFunc(ctx, ownerID, email)
}

func (m *LeadRepository) ListLeads(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
	if m.ListLeadsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListLeadsFunc(ctx, ownerID, filter, after, limit)
}

func (m *LeadRepository) UpdateLead(ctx context.Context, lead domain.Lead) (*domain.Lead, error) {
	if m.UpdateLeadFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.UpdateLeadFunc(ctx, lead)
}

func (m *LeadRepository) DeleteLead(ctx context.Context, ownerID, id int64) error {
	if m.DeleteLeadFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteLeadFunc(ctx, ownerID, id)
}

func (m *LeadRepository) CreateLeadEvent(ctx context.Context, ownerID, leadID int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
	if m.CreateLeadEventFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateLeadEventFunc(ctx, ownerID, leadID, kind, body)
}

func (m *LeadRepository) CreateLeadEvents(ctx context.Context, ownerID int64, leadIDs []int64, kind domain.LeadEventKind, body string) error {
	if m.CreateLeadEventsFunc == nil {
		return ErrNotImplemented
	}
	return m.CreateLeadEventsFunc(ctx, ownerID, leadIDs, kind, body)
}

func (m *LeadRepository) ListLeadEvents(ctx context.Context, ownerID, leadID, beforeID int64, limit int32) ([]domain.LeadEvent, error) {
	if m.ListLeadEventsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListLeadEventsFunc(ctx, ownerID, leadID, beforeID, limit)
}

func (m *LeadRepository) LeadStats(ctx context.Context, ownerID int64, tz string, today, since time.Time) (*domain.LeadStats, error) {
	if m.LeadStatsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.LeadStatsFunc(ctx, ownerID, tz, today, since)
}

func (m *LeadRepository) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	if m.RunInTxFunc == nil {
		return fn(ctx)
	}
	return m.RunInTxFunc(ctx, fn)
}
