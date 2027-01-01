package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
)

var (
	_ api.FormUsecase = (*usecase.FormUsecase)(nil)
	_ api.FormUsecase = (*usecasemock.FormUsecase)(nil)
)

// contact is john's active form.
var contact = domain.Form{
	ID: 1, OwnerID: ownerID, Slug: "slug", Name: "Internal name", Headline: "Hello", ButtonLabel: "Send", Thanks: "Thanks",
	Services: []string{"Design"}, AskCompany: true, Active: true, Views: 10, Submissions: 2, CreatedAt: at, UpdatedAt: at,
}

func formUsecase() *usecasemock.FormUsecase {
	public := func(slug string) (*domain.Form, error) {
		if slug != contact.Slug {
			return nil, domain.ErrFormNotFound
		}
		f := contact
		return &f, nil
	}
	return &usecasemock.FormUsecase{
		CreateFunc: func(_ context.Context, userID int64, req usecase.SaveFormRequest) (*domain.Form, error) {
			f := contact
			f.OwnerID, f.Name, f.Active = userID, req.Name, req.Active
			return &f, nil
		},
		ListFunc: func(_ context.Context, userID, _ int64, _ int32) ([]domain.Form, error) {
			if userID != ownerID {
				return nil, nil
			}
			return []domain.Form{contact}, nil
		},
		UpdateFunc: func(_ context.Context, userID, id int64, req usecase.SaveFormRequest) (*domain.Form, error) {
			if userID != ownerID || id != contact.ID {
				return nil, domain.ErrFormNotFound
			}
			f := contact
			f.Name = req.Name
			return &f, nil
		},
		DeleteFunc: func(_ context.Context, userID, id int64) error {
			if userID != ownerID || id != contact.ID {
				return domain.ErrFormNotFound
			}
			return nil
		},
		ViewFunc: func(_ context.Context, slug string) (*domain.Form, error) { return public(slug) },
		SubmitFunc: func(_ context.Context, slug string, req usecase.SubmitFormRequest) error {
			if _, err := public(slug); err != nil {
				return err
			}
			if req.Email == "" {
				return domain.ErrInvalidLeadEmail
			}
			return nil
		},
	}
}

func formMux(uc api.FormUsecase) *http.ServeMux {
	mux := http.NewServeMux()
	api.NewFormHandler(uc, nil).Register(mux, requireAuth(), api.NewRateLimiter(0))
	return mux
}

func TestForms(t *testing.T) {
	const save = `{"name":"New","headline":"Hi","ask_company":true,"ask_title":false,"ask_phone":false,"ask_message":true,"active":true}`
	const partial = `{"name":"New","headline":"Hi"}`
	tests := map[string]struct {
		method, target, body string
		user                 int64 // 0 is no token
		want                 int
	}{
		"list":                  {"GET", "/forms", "", ownerID, 200},
		"list, other user":      {"GET", "/forms", "", stranger, 200},
		"list, no token":        {"GET", "/forms", "", 0, 401},
		"create":                {"POST", "/forms", save, ownerID, 201},
		"create, missing flags": {"POST", "/forms", partial, ownerID, 400},
		"create, no token":      {"POST", "/forms", save, 0, 401},
		"update":                {"PUT", "/forms/1", save, ownerID, 200},
		"update, other user":    {"PUT", "/forms/1", save, stranger, 404},
		"update, no token":      {"PUT", "/forms/1", save, 0, 401},
		"delete":                {"DELETE", "/forms/1", "", ownerID, 204},
		"delete, other user":    {"DELETE", "/forms/1", "", stranger, 404},
		"delete, no token":      {"DELETE", "/forms/1", "", 0, 401},
		"view":                  {"GET", "/public/forms/slug", "", 0, 200},
		"view, unknown":         {"GET", "/public/forms/nope", "", 0, 404},
		"submit":                {"POST", "/public/forms/slug/submissions", `{"email":"a@b.example"}`, 0, 204},
		"submit, no email":      {"POST", "/public/forms/slug/submissions", `{"name":"A"}`, 0, 400},
		"submit, unknown":       {"POST", "/public/forms/nope/submissions", `{"email":"a@b.example"}`, 0, 404},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var header map[string]string
			if tc.user > 0 {
				header = bearer(t, tc.user)
			}
			rec := do(t, formMux(formUsecase()), tc.method, tc.target, tc.body, header)
			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
			if strings.HasPrefix(tc.target, "/public") {
				assert.NotContains(t, rec.Body.String(), "Internal name")
			}
		})
	}
}

func TestSubmitFormHoneypot(t *testing.T) {
	uc := formUsecase()
	uc.SubmitFunc = func(context.Context, string, usecase.SubmitFormRequest) error {
		t.Error("a bot's submission reached the usecase")
		return nil
	}
	rec := do(t, formMux(uc), "POST", "/public/forms/slug/submissions", `{"email":"a@b.example","fax":"1"}`, nil)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestSubmitFormBodyLimit(t *testing.T) {
	uc := formUsecase()
	mux := formMux(uc)
	body := `{"email":"a@b.example","message":"` + strings.Repeat("a", 65<<10) + `"}`
	req := newRequest("POST", "/public/forms/slug/submissions", body)
	assert.NotEqual(t, http.StatusNoContent, record(mux, req).Code)
}
