package usecasemock

import (
	"context"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// FormUsecase mocks *usecase.FormUsecase.
type FormUsecase struct {
	CreateFunc func(ctx context.Context, ownerID int64, req usecase.SaveFormRequest) (*domain.Form, error)
	ListFunc   func(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error)
	UpdateFunc func(ctx context.Context, ownerID, id int64, req usecase.SaveFormRequest) (*domain.Form, error)
	DeleteFunc func(ctx context.Context, ownerID, id int64) error
	ViewFunc   func(ctx context.Context, slug string) (*domain.Form, error)
	SubmitFunc func(ctx context.Context, slug string, req usecase.SubmitFormRequest) error
}

func (m *FormUsecase) Create(ctx context.Context, ownerID int64, req usecase.SaveFormRequest) (*domain.Form, error) {
	if m.CreateFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateFunc(ctx, ownerID, req)
}

func (m *FormUsecase) List(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error) {
	if m.ListFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListFunc(ctx, ownerID, afterID, limit)
}

func (m *FormUsecase) Update(ctx context.Context, ownerID, id int64, req usecase.SaveFormRequest) (*domain.Form, error) {
	if m.UpdateFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.UpdateFunc(ctx, ownerID, id, req)
}

func (m *FormUsecase) Delete(ctx context.Context, ownerID, id int64) error {
	if m.DeleteFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteFunc(ctx, ownerID, id)
}

func (m *FormUsecase) View(ctx context.Context, slug string) (*domain.Form, error) {
	if m.ViewFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ViewFunc(ctx, slug)
}

func (m *FormUsecase) Submit(ctx context.Context, slug string, req usecase.SubmitFormRequest) error {
	if m.SubmitFunc == nil {
		return ErrNotImplemented
	}
	return m.SubmitFunc(ctx, slug, req)
}

// FormRepository mocks usecase.FormRepository.
type FormRepository struct {
	CreateFormFunc       func(ctx context.Context, form domain.Form) (*domain.Form, error)
	ListFormsFunc        func(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error)
	UpdateFormFunc       func(ctx context.Context, form domain.Form) (*domain.Form, error)
	DeleteFormFunc       func(ctx context.Context, ownerID, id int64) error
	ViewActiveFormFunc   func(ctx context.Context, slug string) (*domain.Form, error)
	SubmitActiveFormFunc func(ctx context.Context, slug string) (*domain.Form, error)
}

var _ usecase.FormRepository = (*FormRepository)(nil)

func (m *FormRepository) CreateForm(ctx context.Context, form domain.Form) (*domain.Form, error) {
	if m.CreateFormFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateFormFunc(ctx, form)
}

func (m *FormRepository) ListForms(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error) {
	if m.ListFormsFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ListFormsFunc(ctx, ownerID, afterID, limit)
}

func (m *FormRepository) UpdateForm(ctx context.Context, form domain.Form) (*domain.Form, error) {
	if m.UpdateFormFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.UpdateFormFunc(ctx, form)
}

func (m *FormRepository) DeleteForm(ctx context.Context, ownerID, id int64) error {
	if m.DeleteFormFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteFormFunc(ctx, ownerID, id)
}

func (m *FormRepository) ViewActiveForm(ctx context.Context, slug string) (*domain.Form, error) {
	if m.ViewActiveFormFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.ViewActiveFormFunc(ctx, slug)
}

func (m *FormRepository) SubmitActiveForm(ctx context.Context, slug string) (*domain.Form, error) {
	if m.SubmitActiveFormFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.SubmitActiveFormFunc(ctx, slug)
}
