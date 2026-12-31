package api_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
)

var (
	_ api.LeadUsecase = (*usecase.LeadUsecase)(nil)
	_ api.LeadUsecase = (*usecasemock.LeadUsecase)(nil)
)

var (
	at       = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	followUp = time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)

	ownerID  = john.ID
	stranger = int64(2)

	// adaLead belongs to john.
	adaLead = domain.Lead{
		ID: 1, OwnerID: ownerID, Name: "Ada Park", Email: "ada@northwind.example", Company: "Northwind",
		Source: domain.SourceForm, Status: domain.LeadNew, Value: 1200, Score: 55, FollowUpOn: &followUp,
		CreatedAt: at, UpdatedAt: at,
	}
)

func leadMux(uc api.LeadUsecase) *http.ServeMux {
	mux := http.NewServeMux()
	api.NewLeadHandler(uc, nil).Register(mux, requireAuth())
	return mux
}

// leadUsecase reproduces what the SQL predicates enforce: only the owner finds
// the lead.
func leadUsecase() *usecasemock.LeadUsecase {
	find := func(userID, id int64) (*domain.Lead, error) {
		if userID != ownerID || id != adaLead.ID {
			return nil, domain.ErrLeadNotFound
		}
		l := adaLead
		return &l, nil
	}
	return &usecasemock.LeadUsecase{
		CreateFunc: func(_ context.Context, userID int64, req usecase.CreateLeadRequest) (*domain.Lead, error) {
			if userID == 99 {
				return nil, domain.ErrUserNotFound
			}
			if req.Email == adaLead.Email {
				return nil, domain.ErrLeadExists
			}
			return &domain.Lead{ID: 2, OwnerID: userID, Name: req.Name, Email: req.Email, Source: domain.SourceOther, Status: domain.LeadNew, FollowUpOn: req.FollowUpOn, CreatedAt: at, UpdatedAt: at}, nil
		},
		GetFunc: func(_ context.Context, userID, id int64) (*domain.Lead, error) { return find(userID, id) },
		UpdateFunc: func(_ context.Context, userID, id int64, req usecase.UpdateLeadRequest) (*domain.Lead, error) {
			l, err := find(userID, id)
			if err != nil {
				return nil, err
			}
			if req.Status != nil {
				l.Status = *req.Status
			}
			if req.FollowUpOn != nil {
				l.FollowUpOn = *req.FollowUpOn
			}
			return l, nil
		},
		DeleteFunc: func(_ context.Context, userID, id int64) error {
			_, err := find(userID, id)
			return err
		},
		ListFunc: func(_ context.Context, userID int64, f domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
			if f.Status != "" && !f.Status.Valid() {
				return nil, domain.ErrInvalidLeadStatus
			}
			if userID != ownerID || after != domain.FirstLead {
				return nil, nil
			}
			second := adaLead
			second.ID, second.Name, second.Phone, second.Message = 3, "=HYPERLINK(\"evil\")", "+65 5550 0142", "-1+1"
			return []domain.Lead{adaLead, second}, nil
		},
		LogEventFunc: func(_ context.Context, userID, id int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
			if _, err := find(userID, id); err != nil {
				return nil, err
			}
			return &domain.LeadEvent{ID: 9, LeadID: id, Kind: kind, Body: body, CreatedAt: at}, nil
		},
		ListEventsFunc: func(_ context.Context, userID, id, _ int64, _ int32) ([]domain.LeadEvent, error) {
			if _, err := find(userID, id); err != nil {
				return nil, err
			}
			return []domain.LeadEvent{{ID: 9, LeadID: id, Kind: domain.EventCall, Body: "Voicemail", CreatedAt: at}}, nil
		},
		ImportFunc: func(_ context.Context, _ int64, rows []usecase.CreateLeadRequest) (*usecase.ImportResult, error) {
			return &usecase.ImportResult{Created: len(rows) - 1, Invalid: []usecase.InvalidRow{{Row: 1, Err: domain.ErrInvalidLeadEmail}}}, nil
		},
		StatsFunc: func(_ context.Context, _ int64, tz string) (*domain.LeadStats, error) {
			if tz == "Mars/Base" {
				return nil, domain.ErrInvalidTimezone
			}
			return &domain.LeadStats{
				Statuses: []domain.LeadStatusCount{{Status: domain.LeadNew, Leads: 2, Value: 5}},
				Sources:  []domain.LeadSourceCount{{Source: domain.SourceForm, Leads: 2, Won: 1}},
				Days:     []domain.LeadDayCount{{Day: followUp, Leads: 2}},
				Due:      2, Overdue: 1,
			}, nil
		},
	}
}

// TestLeads snapshots each route for the owner, and checks that another user
// gets 404 (never 403) and a missing token 401.
func TestLeads(t *testing.T) {
	const id, foreign, all = "/leads/1", http.StatusNotFound, http.StatusOK
	tests := map[string]struct {
		method, target, body string
		user                 int64
		want                 int
	}{
		"get":                      {"GET", id, "", ownerID, 200},
		"get, other user":          {"GET", id, "", stranger, foreign},
		"get, invalid id":          {"GET", "/leads/abc", "", ownerID, 400},
		"create":                   {"POST", "/leads", `{"name":"Bo","follow_up_on":"2026-03-14"}`, ownerID, 201},
		"create, duplicate":        {"POST", "/leads", `{"email":"ada@northwind.example"}`, ownerID, 409},
		"create, invalid date":     {"POST", "/leads", `{"name":"Bo","follow_up_on":"14/03"}`, ownerID, 400},
		"create, invalid json":     {"POST", "/leads", `{"name":`, ownerID, 400},
		"create, deleted user":     {"POST", "/leads", `{"name":"Bo"}`, 99, 401},
		"update":                   {"PATCH", id, `{"status":"won"}`, ownerID, 200},
		"update, clears follow up": {"PATCH", id, `{"follow_up_on":""}`, ownerID, 200},
		"update, other user":       {"PATCH", id, `{"status":"won"}`, stranger, foreign},
		"delete":                   {"DELETE", id, "", ownerID, 204},
		"delete, other user":       {"DELETE", id, "", stranger, foreign},
		"events":                   {"GET", id + "/events", "", ownerID, 200},
		"events, other user":       {"GET", id + "/events", "", stranger, foreign},
		"log event":                {"POST", id + "/events", `{"kind":"call"}`, ownerID, 201},
		"log event, other user":    {"POST", id + "/events", `{"kind":"call"}`, stranger, foreign},
		"import":                   {"POST", "/leads/import", `{"leads":[{"name":"A"},{"email":"bad"}]}`, ownerID, 200},
		"export":                   {"GET", "/leads/export", "", ownerID, all},
		"list, other user":         {"GET", "/leads", "", stranger, all},
		"list, invalid status":     {"GET", "/leads?status=x", "", ownerID, 400},
		"list, invalid cursor":     {"GET", "/leads?cursor=MQ", "", ownerID, 400},
		"list, invalid limit":      {"GET", "/leads?limit=101", "", ownerID, 400},
		"list, invalid date":       {"GET", "/leads?due_by=tomorrow", "", ownerID, 400},
		"stats":                    {"GET", "/stats?tz=Asia/Singapore", "", ownerID, 200},
		"stats, invalid timezone":  {"GET", "/stats?tz=Mars/Base", "", ownerID, 400},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := do(t, leadMux(leadUsecase()), tc.method, tc.target, tc.body, bearer(t, tc.user))
			assert.Equal(t, tc.want, rec.Code, rec.Body.String())
		})
	}

	for _, route := range []string{"GET /leads", "POST /leads", "POST /leads/import", "GET /leads/export", "GET /leads/1", "PATCH /leads/1", "DELETE /leads/1", "GET /leads/1/events", "POST /leads/1/events", "GET /stats"} {
		t.Run("missing token "+route, func(t *testing.T) {
			var method, target string
			for i, c := range route {
				if c == ' ' {
					method, target = route[:i], route[i+1:]
				}
			}
			rec := do(t, leadMux(leadUsecase()), method, target, "", nil)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

func TestListLeadsPagination(t *testing.T) {
	is := assert.New(t)
	uc := leadUsecase()
	var got domain.LeadCursor
	list := uc.ListFunc
	uc.ListFunc = func(ctx context.Context, userID int64, f domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
		got = after
		return list(ctx, userID, f, after, limit)
	}

	t.Run("first page", func(t *testing.T) {
		rec := do(t, leadMux(uc), "GET", "/leads?limit=1&sort=score", "", bearer(t, ownerID))
		is.Equal(200, rec.Code)
		is.Contains(rec.Body.String(), `"next_cursor":"NTU6MQ"`) // 55:1
	})
	t.Run("next page", func(t *testing.T) {
		rec := do(t, leadMux(uc), "GET", "/leads?limit=1&sort=score&cursor=NTU6MQ", "", bearer(t, ownerID))
		is.Equal(200, rec.Code)
		is.Equal(domain.LeadCursor{Key: 55, ID: 1}, got)
	})
}

// A failure after the first page must not look like a complete file.
func TestExportLeadsAbortsOnLateError(t *testing.T) {
	uc := leadUsecase()
	uc.ListFunc = func(_ context.Context, _ int64, _ domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
		if after != domain.FirstLead {
			return nil, errors.New("connection lost")
		}
		return make([]domain.Lead, limit), nil
	}
	assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
		do(t, leadMux(uc), "GET", "/leads/export", "", bearer(t, ownerID))
	})
}
