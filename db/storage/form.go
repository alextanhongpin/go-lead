package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/alextanhongpin/dbtx"
	"github.com/alextanhongpin/go-lead/db/postgres"
	"github.com/alextanhongpin/go-lead/domain"
)

// FormRepository stores capture forms.
type FormRepository struct {
	*dbtx.DB
}

func NewFormRepository(db *dbtx.DB) *FormRepository {
	return &FormRepository{DB: db}
}

func (r *FormRepository) db(ctx context.Context) postgres.Querier {
	return postgres.New(r.DBTx(ctx))
}

func (r *FormRepository) CreateForm(ctx context.Context, f domain.Form) (*domain.Form, error) {
	return formResult(r.db(ctx).CreateForm(ctx, postgres.CreateFormParams{
		OwnerID:     f.OwnerID,
		Slug:        f.Slug,
		Name:        f.Name,
		Headline:    f.Headline,
		Intro:       f.Intro,
		ButtonLabel: f.ButtonLabel,
		Thanks:      f.Thanks,
		AskCompany:  f.AskCompany,
		AskTitle:    f.AskTitle,
		AskPhone:    f.AskPhone,
		AskMessage:  f.AskMessage,
		Active:      f.Active,
		Services:    f.Services,
	}))
}

func (r *FormRepository) ListForms(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error) {
	rows, err := r.db(ctx).ListForms(ctx, postgres.ListFormsParams{OwnerID: ownerID, AfterID: afterID, PageSize: limit})
	if err != nil {
		return nil, err
	}
	forms := make([]domain.Form, len(rows))
	for i, row := range rows {
		forms[i] = *toForm(row)
	}
	return forms, nil
}

func (r *FormRepository) UpdateForm(ctx context.Context, f domain.Form) (*domain.Form, error) {
	return formResult(r.db(ctx).UpdateForm(ctx, postgres.UpdateFormParams{
		ID:          f.ID,
		OwnerID:     f.OwnerID,
		Name:        f.Name,
		Headline:    f.Headline,
		Intro:       f.Intro,
		ButtonLabel: f.ButtonLabel,
		Thanks:      f.Thanks,
		AskCompany:  f.AskCompany,
		AskTitle:    f.AskTitle,
		AskPhone:    f.AskPhone,
		AskMessage:  f.AskMessage,
		Active:      f.Active,
		Services:    f.Services,
	}))
}

func (r *FormRepository) DeleteForm(ctx context.Context, ownerID, id int64) error {
	n, err := r.db(ctx).DeleteForm(ctx, postgres.DeleteFormParams{ID: id, OwnerID: ownerID})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrFormNotFound
	}
	return nil
}

func (r *FormRepository) ViewActiveForm(ctx context.Context, slug string) (*domain.Form, error) {
	return formResult(r.db(ctx).ViewActiveForm(ctx, slug))
}

func (r *FormRepository) SubmitActiveForm(ctx context.Context, slug string) (*domain.Form, error) {
	return formResult(r.db(ctx).SubmitActiveForm(ctx, slug))
}

func formResult(row *postgres.AppForm, err error) (*domain.Form, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, domain.ErrFormNotFound
	case IsForeignKeyViolation(err):
		// forms_owner_id_fkey: the user was deleted after their token was issued.
		return nil, domain.ErrUserNotFound
	case IsCheckViolation(err):
		if ConstraintName(err) == "forms_name_length_check" {
			return nil, domain.ErrInvalidFormName
		}
		return nil, domain.ErrInvalidFormText
	case err != nil:
		return nil, err
	}
	return toForm(row), nil
}

func toForm(f *postgres.AppForm) *domain.Form {
	return &domain.Form{
		ID:          f.ID,
		OwnerID:     f.OwnerID,
		Slug:        f.Slug,
		Name:        f.Name,
		Headline:    f.Headline,
		Intro:       f.Intro,
		ButtonLabel: f.ButtonLabel,
		Thanks:      f.Thanks,
		AskCompany:  f.AskCompany,
		AskTitle:    f.AskTitle,
		AskPhone:    f.AskPhone,
		AskMessage:  f.AskMessage,
		Active:      f.Active,
		Services:    f.Services,
		Views:       f.Views,
		Submissions: f.Submissions,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}
