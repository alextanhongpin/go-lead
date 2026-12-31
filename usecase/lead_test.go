package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
)

// memoryLeads is a repository holding one lead, which records timeline entries.
func memoryLeads(l *domain.Lead, events *[]string) *usecasemock.LeadRepository {
	find := func(_ context.Context, ownerID, id int64) (*domain.Lead, error) {
		if l == nil || l.OwnerID != ownerID || l.ID != id {
			return nil, domain.ErrLeadNotFound
		}
		c := *l
		return &c, nil
	}
	return &usecasemock.LeadRepository{
		GetLeadFunc:  find,
		LockLeadFunc: find,
		LockLeadByEmailFunc: func(ctx context.Context, ownerID int64, email string) (*domain.Lead, error) {
			if l == nil || l.Email != email {
				return nil, domain.ErrLeadNotFound
			}
			return find(ctx, ownerID, l.ID)
		},
		CreateLeadFunc: func(_ context.Context, lead domain.Lead) (*domain.Lead, error) {
			lead.ID = 1
			l = &lead
			return &lead, nil
		},
		UpdateLeadFunc: func(_ context.Context, lead domain.Lead) (*domain.Lead, error) {
			*l = lead
			return &lead, nil
		},
		CreateLeadEventFunc: func(_ context.Context, _, leadID int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
			*events = append(*events, string(kind)+": "+body)
			return &domain.LeadEvent{LeadID: leadID, Kind: kind, Body: body}, nil
		},
	}
}

func ada() *domain.Lead {
	return &domain.Lead{ID: 1, OwnerID: 5, Name: "Ada", Email: "ada@northwind.example", Source: domain.SourceForm, Status: domain.LeadNew}
}

func TestLeadCreateDefaults(t *testing.T) {
	is := assert.New(t)
	var events []string
	uc := usecase.NewLeadUsecase(memoryLeads(nil, &events))

	got, err := uc.Create(t.Context(), 5, usecase.CreateLeadRequest{Name: " Ada "})
	is.NoError(err)
	is.Equal(int64(5), got.OwnerID)
	is.Equal("Ada", got.Name)
	is.Equal(domain.LeadNew, got.Status)
	is.Equal(domain.SourceOther, got.Source)
	is.Equal([]string{"created: Added by hand"}, events)

	_, err = uc.Create(t.Context(), 5, usecase.CreateLeadRequest{})
	is.ErrorIs(err, domain.ErrInvalidLeadName)
}

func TestLeadUpdate(t *testing.T) {
	is := assert.New(t)
	stored, events := ada(), []string{}
	uc := usecase.NewLeadUsecase(memoryLeads(stored, &events))
	date := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	set, cleared := &date, (*time.Time)(nil)

	got, err := uc.Update(t.Context(), 5, 1, usecase.UpdateLeadRequest{Title: new("CEO"), Status: new(domain.LeadQualified), FollowUpOn: &set})
	is.NoError(err)
	is.Equal("Ada", got.Name, "fields left out do not change")
	is.Equal(int32(60), got.Score, "the score follows the edit")
	is.Equal(&date, got.FollowUpOn)
	is.Equal([]string{"status: new → qualified"}, events)

	got, err = uc.Update(t.Context(), 5, 1, usecase.UpdateLeadRequest{Status: new(domain.LeadQualified), FollowUpOn: &cleared})
	is.NoError(err)
	is.Nil(got.FollowUpOn)
	is.Len(events, 1, "the same stage again is not an event")

	_, err = uc.Update(t.Context(), 6, 1, usecase.UpdateLeadRequest{Name: new("x")})
	is.ErrorIs(err, domain.ErrLeadNotFound, "the owner reaches the repository")
	_, err = uc.Update(t.Context(), 5, 1, usecase.UpdateLeadRequest{Status: new(domain.LeadStatus("x"))})
	is.ErrorIs(err, domain.ErrInvalidLeadStatus)
}

func TestLeadLogEvent(t *testing.T) {
	is := assert.New(t)
	stored, events := ada(), []string{}
	uc := usecase.NewLeadUsecase(memoryLeads(stored, &events))
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	uc.Now = func() time.Time { return now }

	_, err := uc.LogEvent(t.Context(), 5, 1, domain.EventNote, "Met at a fair")
	is.NoError(err)
	is.Nil(stored.LastContactedAt, "a note is not contact")
	is.Equal(domain.LeadNew, stored.Status)

	_, err = uc.LogEvent(t.Context(), 5, 1, domain.EventCall, "")
	is.NoError(err)
	is.Equal(&now, stored.LastContactedAt)
	is.Equal(domain.LeadContacted, stored.Status)
	is.Equal([]string{"note: Met at a fair", "call: ", "status: new → contacted"}, events)

	_, err = uc.LogEvent(t.Context(), 5, 1, domain.EventNote, " ")
	is.ErrorIs(err, domain.ErrInvalidLeadEventBody)
	_, err = uc.LogEvent(t.Context(), 5, 1, domain.EventStatus, "forged")
	is.ErrorIs(err, domain.ErrInvalidLeadEventKind)
}

func TestLeadImport(t *testing.T) {
	is := assert.New(t)
	repo := &usecasemock.LeadRepository{
		ImportLeadsFunc: func(_ context.Context, _ int64, leads []domain.Lead) ([]int64, error) {
			is.Len(leads, 2, "only valid rows reach the database")
			is.Equal(domain.LeadNew, leads[0].Status)
			is.Equal(domain.SourceImport, leads[0].Source)
			return []int64{10}, nil
		},
		CreateLeadEventsFunc: func(_ context.Context, _ int64, ids []int64, _ domain.LeadEventKind, _ string) error {
			is.Equal([]int64{10}, ids)
			return nil
		},
	}
	uc := usecase.NewLeadUsecase(repo)

	res, err := uc.Import(t.Context(), 5, []usecase.CreateLeadRequest{{Name: "A", Status: domain.LeadWon}, {Email: "bad"}, {Name: "B"}})
	is.NoError(err)
	is.Equal(1, res.Created)
	is.Equal(1, res.Duplicates)
	is.Equal([]usecase.InvalidRow{{Row: 1, Err: domain.ErrInvalidLeadEmail}}, res.Invalid)

	_, err = uc.Import(t.Context(), 5, nil)
	is.ErrorIs(err, domain.ErrInvalidLeadImport)
	_, err = uc.Import(t.Context(), 5, make([]usecase.CreateLeadRequest, domain.MaxLeadImport+1))
	is.ErrorIs(err, domain.ErrInvalidLeadImport)
}

func TestLeadStats(t *testing.T) {
	is := assert.New(t)
	repo := &usecasemock.LeadRepository{
		LeadStatsFunc: func(_ context.Context, _ int64, tz string, today, since time.Time) (*domain.LeadStats, error) {
			is.Equal("Asia/Singapore", tz)
			// 20:00 UTC on the 1st is already the 2nd in Singapore.
			is.Equal("2026-03-02", today.Format(time.DateOnly))
			is.Equal("2026-01-31T16:00:00Z", since.UTC().Format(time.RFC3339))
			return &domain.LeadStats{
				Statuses: []domain.LeadStatusCount{{Status: domain.LeadWon, Leads: 2, Value: 9}},
				Days:     []domain.LeadDayCount{{Day: today, Leads: 4}},
			}, nil
		},
	}
	uc := usecase.NewLeadUsecase(repo)
	uc.Now = func() time.Time { return time.Date(2026, 3, 1, 20, 0, 0, 0, time.UTC) }

	got, err := uc.Stats(t.Context(), 5, "Asia/Singapore")
	is.NoError(err)
	is.Len(got.Statuses, 6, "empty stages are present")
	is.Equal(domain.LeadStatusCount{Status: domain.LeadNew}, got.Statuses[0])
	is.Equal(int64(2), got.Statuses[4].Leads)
	is.Len(got.Days, 30)
	is.Equal(int64(4), got.Days[29].Leads)
	is.Equal("2026-02-01", got.Days[0].Day.Format(time.DateOnly))

	for _, tz := range []string{"Mars/Base", "Local", "../etc/passwd"} {
		_, err = uc.Stats(t.Context(), 5, tz)
		is.ErrorIs(err, domain.ErrInvalidTimezone, tz)
	}
}

type slug string

func (s slug) NewSlug() string { return string(s) }

func contactForm() *usecasemock.FormRepository {
	return &usecasemock.FormRepository{
		SubmitActiveFormFunc: func(context.Context, string) (*domain.Form, error) {
			return &domain.Form{ID: 7, OwnerID: 5, Name: "Contact", AskMessage: true, AskCompany: true}, nil
		},
	}
}

func TestFormSubmit(t *testing.T) {
	t.Run("new lead", func(t *testing.T) {
		is := assert.New(t)
		var events []string
		leads := memoryLeads(nil, &events)
		uc := usecase.NewFormUsecase(contactForm(), leads, slug("s"))
		is.NoError(uc.Submit(t.Context(), "s", usecase.SubmitFormRequest{Email: "Ada@Northwind.example", Message: "Call me"}))
		got, err := leads.GetLead(t.Context(), 5, 1)
		is.NoError(err)
		is.Equal("ada@northwind.example", got.Email)
		is.Equal([]string{"submitted: Sent “Contact”\nCall me"}, events)
	})

	t.Run("service", func(t *testing.T) {
		is := assert.New(t)
		var events []string
		leads := memoryLeads(nil, &events)
		forms := contactForm()
		forms.SubmitActiveFormFunc = func(context.Context, string) (*domain.Form, error) {
			return &domain.Form{ID: 7, OwnerID: 5, Name: "Requests", Services: []string{"Design"}}, nil
		}
		uc := usecase.NewFormUsecase(forms, leads, slug("s"))
		is.NoError(uc.Submit(t.Context(), "s", usecase.SubmitFormRequest{Email: "ada@northwind.example", Service: "Design"}))
		is.Equal([]string{"submitted: Sent “Requests”\nService: Design"}, events)
		is.ErrorIs(uc.Submit(t.Context(), "s", usecase.SubmitFormRequest{Email: "ada@northwind.example"}), domain.ErrInvalidLeadService)
	})

	t.Run("known email", func(t *testing.T) {
		is := assert.New(t)
		stored, events := ada(), []string{}
		stored.Status = domain.LeadWon
		uc := usecase.NewFormUsecase(contactForm(), memoryLeads(stored, &events), slug("s"))
		is.NoError(uc.Submit(t.Context(), "s", usecase.SubmitFormRequest{Name: "Mallory", Email: "ada@northwind.example", Company: "Northwind"}))
		is.Equal("Ada", stored.Name)
		is.Equal("Northwind", stored.Company)
		is.Equal(domain.LeadWon, stored.Status)
		is.Len(events, 1)
	})

	t.Run("lost race is retried", func(t *testing.T) {
		is := assert.New(t)
		stored, events := ada(), []string{}
		leads := memoryLeads(stored, &events)
		find := leads.LockLeadByEmailFunc
		calls := 0
		leads.LockLeadByEmailFunc = func(ctx context.Context, ownerID int64, email string) (*domain.Lead, error) {
			if calls++; calls == 1 {
				return nil, domain.ErrLeadNotFound
			}
			return find(ctx, ownerID, email)
		}
		leads.CreateLeadFunc = func(context.Context, domain.Lead) (*domain.Lead, error) { return nil, domain.ErrLeadExists }
		uc := usecase.NewFormUsecase(contactForm(), leads, slug("s"))
		is.NoError(uc.Submit(t.Context(), "s", usecase.SubmitFormRequest{Email: "ada@northwind.example"}))
		is.Len(events, 1)
	})
}

func TestFormCreateDefaults(t *testing.T) {
	is := assert.New(t)
	repo := &usecasemock.FormRepository{CreateFormFunc: func(_ context.Context, f domain.Form) (*domain.Form, error) { return &f, nil }}
	uc := usecase.NewFormUsecase(repo, nil, slug("random"))
	got, err := uc.Create(t.Context(), 5, usecase.SaveFormRequest{Name: "Contact", Headline: "Hello"})
	is.NoError(err)
	is.Equal("random", got.Slug)
	is.Equal("Send", got.ButtonLabel)
	is.NotEmpty(got.Thanks)
	_, err = uc.Create(t.Context(), 5, usecase.SaveFormRequest{Name: "Contact"})
	is.ErrorIs(err, domain.ErrInvalidFormText)
}
