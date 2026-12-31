package usecase

import (
	"context"
	"errors"

	"github.com/alextanhongpin/go-lead/domain"
)

// SaveFormRequest is the full editable content of a form.
type SaveFormRequest struct {
	Name        string
	Headline    string
	Intro       string
	ButtonLabel string
	Thanks      string
	AskCompany  bool
	AskTitle    bool
	AskPhone    bool
	AskMessage  bool
	Active      bool
	Services    []string
}

// SubmitFormRequest is what a visitor sent.
type SubmitFormRequest struct {
	Name     string
	Email    string
	Company  string
	Title    string
	Phone    string
	Message  string
	Campaign string
	Service  string
}

// FormRepository persists capture forms. A form that is not ownerID's must be
// reported as domain.ErrFormNotFound. ViewActiveForm and SubmitActiveForm are
// public and find active forms only.
type FormRepository interface {
	CreateForm(ctx context.Context, form domain.Form) (*domain.Form, error)
	// ListForms returns up to limit forms with id greater than afterID.
	ListForms(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error)
	UpdateForm(ctx context.Context, form domain.Form) (*domain.Form, error)
	DeleteForm(ctx context.Context, ownerID, id int64) error
	// ViewActiveForm returns a form and counts one view.
	ViewActiveForm(ctx context.Context, slug string) (*domain.Form, error)
	// SubmitActiveForm returns a form and counts one submission.
	SubmitActiveForm(ctx context.Context, slug string) (*domain.Form, error)
}

// SlugGenerator makes unguessable public identifiers.
type SlugGenerator interface {
	NewSlug() string
}

type FormUsecase struct {
	forms FormRepository
	leads LeadRepository
	slugs SlugGenerator
}

func NewFormUsecase(forms FormRepository, leads LeadRepository, slugs SlugGenerator) *FormUsecase {
	return &FormUsecase{forms: forms, leads: leads, slugs: slugs}
}

func (uc *FormUsecase) Create(ctx context.Context, ownerID int64, req SaveFormRequest) (*domain.Form, error) {
	form := newForm(ownerID, req)
	if err := form.Normalize(); err != nil {
		return nil, err
	}
	form.Slug = uc.slugs.NewSlug()
	return uc.forms.CreateForm(ctx, form)
}

func (uc *FormUsecase) List(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error) {
	return uc.forms.ListForms(ctx, ownerID, afterID, limit)
}

// Update replaces the form's content. The slug, and so the public link, stays.
func (uc *FormUsecase) Update(ctx context.Context, ownerID, id int64, req SaveFormRequest) (*domain.Form, error) {
	form := newForm(ownerID, req)
	if err := form.Normalize(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, domain.ErrFormNotFound
	}
	form.ID = id
	return uc.forms.UpdateForm(ctx, form)
}

// Delete removes a form. Its leads stay.
func (uc *FormUsecase) Delete(ctx context.Context, ownerID, id int64) error {
	if id <= 0 {
		return domain.ErrFormNotFound
	}
	return uc.forms.DeleteForm(ctx, ownerID, id)
}

// View returns an active form to a visitor and counts the view.
func (uc *FormUsecase) View(ctx context.Context, slug string) (*domain.Form, error) {
	return uc.forms.ViewActiveForm(ctx, slug)
}

// Submit turns a visitor's answers into a lead of the form's owner. If the
// owner already has the email, the submission is added to that lead's timeline
// and only its blank fields are filled in. The visitor cannot tell the two
// cases apart.
func (uc *FormUsecase) Submit(ctx context.Context, slug string, req SubmitFormRequest) error {
	submit := func(ctx context.Context) error {
		form, err := uc.forms.SubmitActiveForm(ctx, slug)
		if err != nil {
			return err
		}
		lead, err := form.Accept(domain.Lead{
			Name:     req.Name,
			Email:    req.Email,
			Company:  req.Company,
			Title:    req.Title,
			Phone:    req.Phone,
			Message:  req.Message,
			Campaign: req.Campaign,
			Service:  req.Service,
		})
		if err != nil {
			return err
		}
		body := "Sent “" + form.Name + "”"
		if lead.Service != "" {
			body += "\nService: " + lead.Service
		}
		if lead.Message != "" {
			body += "\n" + lead.Message
		}
		return captureLead(ctx, uc.leads, lead, body)
	}

	err := uc.leads.RunInTx(ctx, submit)
	if errors.Is(err, domain.ErrLeadExists) {
		// Someone created the same email between the lookup and the insert. It
		// is committed now, so the second run finds it.
		err = uc.leads.RunInTx(ctx, submit)
	}
	return err
}

func newForm(ownerID int64, req SaveFormRequest) domain.Form {
	return domain.Form{
		OwnerID:     ownerID,
		Name:        req.Name,
		Headline:    req.Headline,
		Intro:       req.Intro,
		ButtonLabel: req.ButtonLabel,
		Thanks:      req.Thanks,
		AskCompany:  req.AskCompany,
		AskTitle:    req.AskTitle,
		AskPhone:    req.AskPhone,
		AskMessage:  req.AskMessage,
		Active:      req.Active,
		Services:    req.Services,
	}
}
