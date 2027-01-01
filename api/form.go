package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/core/http/request"
	"github.com/alextanhongpin/core/http/response"
	"github.com/alextanhongpin/go-lead/api/gen/apiclientmodel"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// maxSubmissionSize bounds the body of the one public write.
const maxSubmissionSize = 64 << 10

// FormUsecase is what the form handlers need; *usecase.FormUsecase and
// *usecasemock.FormUsecase both satisfy it.
type FormUsecase interface {
	Create(ctx context.Context, ownerID int64, req usecase.SaveFormRequest) (*domain.Form, error)
	List(ctx context.Context, ownerID, afterID int64, limit int32) ([]domain.Form, error)
	Update(ctx context.Context, ownerID, id int64, req usecase.SaveFormRequest) (*domain.Form, error)
	Delete(ctx context.Context, ownerID, id int64) error
	View(ctx context.Context, slug string) (*domain.Form, error)
	Submit(ctx context.Context, slug string, req usecase.SubmitFormRequest) error
}

type FormHandler struct {
	ownerHandler
	forms FormUsecase
}

func NewFormHandler(forms FormUsecase, logger *slog.Logger) *FormHandler {
	return &FormHandler{ownerHandler: newOwnerHandler(logger), forms: forms}
}

// Register mounts the owner's form routes behind requireAuth, and the two
// rate limited /public routes that visitors use.
func (h *FormHandler) Register(mux *http.ServeMux, requireAuth Middleware, limiter *RateLimiter) {
	mux.Handle("GET /forms", requireAuth(h.owned(h.listForms)))
	mux.Handle("POST /forms", requireAuth(h.owned(h.createForm)))
	mux.Handle("PUT /forms/{id}", requireAuth(h.owned(h.updateForm)))
	mux.Handle("DELETE /forms/{id}", requireAuth(h.owned(h.deleteForm)))
	mux.Handle("GET /public/forms/{slug}", limiter.Limit(viewFormLimit)(http.HandlerFunc(h.viewForm)))
	mux.Handle("POST /public/forms/{slug}/submissions", limiter.Limit(submitFormLimit)(http.HandlerFunc(h.submitForm)))
}

func (h *FormHandler) listForms(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	pageSize, afterID, fetch, err := pageQuery(r)
	if err != nil {
		return err
	}
	forms, err := h.forms.List(r.Context(), ownerID, afterID, fetch)
	if err != nil {
		return err
	}
	page, next := NextPage(forms, pageSize, func(f domain.Form) int64 { return f.ID })
	out := &apiclientmodel.FormList{Data: make([]apiclientmodel.Form, len(page)), NextCursor: next}
	for i := range page {
		out.Data[i] = toClientForm(&page[i])
	}
	response.JSON(w, out, http.StatusOK)
	return nil
}

func (h *FormHandler) createForm(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	req, err := decodeForm(r)
	if err != nil {
		return err
	}
	form, err := h.forms.Create(r.Context(), ownerID, req)
	if err != nil {
		return err
	}
	out := toClientForm(form)
	response.JSON(w, data[*apiclientmodel.Form]{Data: &out}, http.StatusCreated)
	return nil
}

func (h *FormHandler) updateForm(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	req, err := decodeForm(r)
	if err != nil {
		return err
	}
	form, err := h.forms.Update(r.Context(), ownerID, id, req)
	if err != nil {
		return err
	}
	out := toClientForm(form)
	response.JSON(w, data[*apiclientmodel.Form]{Data: &out}, http.StatusOK)
	return nil
}

func (h *FormHandler) deleteForm(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := h.forms.Delete(r.Context(), ownerID, id); err != nil {
		return err
	}
	h.NoContent(w)
	return nil
}

func (h *FormHandler) viewForm(w http.ResponseWriter, r *http.Request) {
	form, err := h.forms.View(r.Context(), r.PathValue("slug"))
	if err != nil {
		h.Next(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, data[*apiclientmodel.PublicForm]{Data: &apiclientmodel.PublicForm{
		Headline:    form.Headline,
		Intro:       form.Intro,
		ButtonLabel: form.ButtonLabel,
		Thanks:      form.Thanks,
		AskCompany:  form.AskCompany,
		AskTitle:    form.AskTitle,
		AskPhone:    form.AskPhone,
		AskMessage:  form.AskMessage,
		Services:    form.Services,
	}}, http.StatusOK)
}

func (h *FormHandler) submitForm(w http.ResponseWriter, r *http.Request) {
	var body apiclientmodel.SubmitFormRequest
	if err := decode(r, &body, request.WithMaxBodySize(maxSubmissionSize)); err != nil {
		h.Next(w, r, err)
		return
	}
	// Only a bot fills in the hidden field. Answer as if it had worked, so it
	// does not learn to leave the field empty.
	if deref(body.Fax) != "" {
		h.NoContent(w)
		return
	}
	err := h.forms.Submit(r.Context(), r.PathValue("slug"), usecase.SubmitFormRequest{
		Name:     deref(body.Name),
		Email:    body.Email,
		Company:  deref(body.Company),
		Title:    deref(body.Title),
		Phone:    deref(body.Phone),
		Message:  deref(body.Message),
		Campaign: deref(body.Campaign),
		Service:  deref(body.Service),
	})
	if err != nil {
		h.Next(w, r, err)
		return
	}
	h.NoContent(w)
}

// saveFormRequest is apiclientmodel.SaveFormRequest with pointers for the
// flags, so that leaving one out is an error and does not switch it off.
type saveFormRequest struct {
	Name        string   `json:"name"`
	Headline    string   `json:"headline"`
	Intro       string   `json:"intro"`
	ButtonLabel string   `json:"button_label"`
	Thanks      string   `json:"thanks"`
	AskCompany  *bool    `json:"ask_company"`
	AskTitle    *bool    `json:"ask_title"`
	AskPhone    *bool    `json:"ask_phone"`
	AskMessage  *bool    `json:"ask_message"`
	Active      *bool    `json:"active"`
	Services    []string `json:"services"`
}

func decodeForm(r *http.Request) (usecase.SaveFormRequest, error) {
	var b saveFormRequest
	if err := decode(r, &b); err != nil {
		return usecase.SaveFormRequest{}, err
	}
	for _, flag := range []*bool{b.AskCompany, b.AskTitle, b.AskPhone, b.AskMessage, b.Active} {
		if flag == nil {
			return usecase.SaveFormRequest{}, ErrMissingField
		}
	}
	return usecase.SaveFormRequest{
		Name:        b.Name,
		Headline:    b.Headline,
		Intro:       b.Intro,
		ButtonLabel: b.ButtonLabel,
		Thanks:      b.Thanks,
		AskCompany:  *b.AskCompany,
		AskTitle:    *b.AskTitle,
		AskPhone:    *b.AskPhone,
		AskMessage:  *b.AskMessage,
		Active:      *b.Active,
		Services:    b.Services,
	}, nil
}

func toClientForm(f *domain.Form) apiclientmodel.Form {
	return apiclientmodel.Form{
		ID:          f.ID,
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
