package storage_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	"github.com/alextanhongpin/go-lead/db/storage"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/go-openapi/testify/assert"
)

type repos struct {
	users *storage.Postgres
	leads *storage.LeadRepository
	forms *storage.FormRepository
}

func newRepos(t *testing.T) repos {
	t.Helper()
	pg := storage.NewPostgres(dbtest.DB(t))
	return repos{pg, storage.NewLeadRepository(pg.DB), storage.NewFormRepository(pg.DB)}
}

// newUser creates a user that is deleted, with everything they own, on cleanup.
func (r repos) newUser(t *testing.T, name string) int64 {
	t.Helper()
	u, err := r.users.CreateUser(t.Context(), name, name+"@mail.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	// t.Context() is already canceled when cleanups run.
	t.Cleanup(func() { _ = r.users.DeleteUser(context.WithoutCancel(t.Context()), u.ID) })
	return u.ID
}

func (r repos) newLead(t *testing.T, owner int64, name string, edit func(*domain.Lead)) *domain.Lead {
	t.Helper()
	l := domain.Lead{OwnerID: owner, Name: name, Source: domain.SourceOther, Status: domain.LeadNew}
	if edit != nil {
		edit(&l)
	}
	out, err := r.leads.CreateLead(t.Context(), l)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func date(d int) *time.Time {
	t := time.Date(2026, 3, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestLeadRepositoryCRUD(t *testing.T) {
	r := newRepos(t)
	ctx, is := t.Context(), assert.New(t)
	owner, other := r.newUser(t, "lead.owner"), r.newUser(t, "lead.other")

	l := r.newLead(t, owner, "Ada", func(l *domain.Lead) { l.Email, l.FollowUpOn = "ada@x.example", date(5) })
	got, err := r.leads.GetLead(ctx, owner, l.ID)
	is.NoError(err)
	is.Equal(l, got)
	is.Equal("2026-03-05", got.FollowUpOn.Format(time.DateOnly))

	got.Status, got.FollowUpOn = domain.LeadWon, nil
	updated, err := r.leads.UpdateLead(ctx, *got)
	is.NoError(err)
	is.Equal(domain.LeadWon, updated.Status)
	is.Nil(updated.FollowUpOn)

	// Another user sees and changes nothing.
	_, err = r.leads.GetLead(ctx, other, l.ID)
	is.ErrorIs(err, domain.ErrLeadNotFound)
	_, err = r.leads.LockLeadByEmail(ctx, other, "ada@x.example")
	is.ErrorIs(err, domain.ErrLeadNotFound)
	stolen := *got
	stolen.OwnerID = other
	_, err = r.leads.UpdateLead(ctx, stolen)
	is.ErrorIs(err, domain.ErrLeadNotFound)
	is.ErrorIs(r.leads.DeleteLead(ctx, other, l.ID), domain.ErrLeadNotFound)
	_, err = r.leads.CreateLeadEvent(ctx, other, l.ID, domain.EventNote, "x")
	is.ErrorIs(err, domain.ErrLeadNotFound)

	_, err = r.leads.CreateLeadEvent(ctx, owner, l.ID, domain.EventNote, "first")
	is.NoError(err)
	last, err := r.leads.CreateLeadEvent(ctx, owner, l.ID, domain.EventCall, "second")
	is.NoError(err)
	events, err := r.leads.ListLeadEvents(ctx, owner, l.ID, last.ID+1, 10)
	is.NoError(err)
	if is.Len(events, 2) {
		is.Equal("second", events[0].Body, "newest first")
	}
	events, err = r.leads.ListLeadEvents(ctx, other, l.ID, last.ID+1, 10)
	is.NoError(err)
	is.Empty(events)

	is.NoError(r.leads.DeleteLead(ctx, owner, l.ID))
	is.ErrorIs(r.leads.DeleteLead(ctx, owner, l.ID), domain.ErrLeadNotFound)
}

func TestLeadRepositoryEmailIsUniquePerOwner(t *testing.T) {
	r := newRepos(t)
	owner, other := r.newUser(t, "dup.owner"), r.newUser(t, "dup.other")
	withEmail := func(l *domain.Lead) { l.Email = "ada@x.example" }

	r.newLead(t, owner, "Ada", withEmail)
	r.newLead(t, other, "Ada", withEmail)
	r.newLead(t, owner, "No email", nil)
	r.newLead(t, owner, "No email either", nil)

	_, err := r.leads.CreateLead(t.Context(), domain.Lead{OwnerID: owner, Name: "A", Email: "ADA@x.example", Source: "other", Status: "new"})
	assert.ErrorIs(t, err, domain.ErrLeadExists)
}

func TestLeadRepositoryConstraints(t *testing.T) {
	r := newRepos(t)
	owner := r.newUser(t, "check.owner")
	valid := domain.Lead{OwnerID: owner, Name: "Ada", Source: "other", Status: "new"}
	for want, edit := range map[error]func(*domain.Lead){
		domain.ErrInvalidLeadName:   func(l *domain.Lead) { l.Name = "" },
		domain.ErrInvalidLeadText:   func(l *domain.Lead) { l.Message = strings.Repeat("a", 5001) },
		domain.ErrInvalidLeadStatus: func(l *domain.Lead) { l.Status = "x" },
		domain.ErrInvalidLeadSource: func(l *domain.Lead) { l.Source = "x" },
		domain.ErrInvalidLeadValue:  func(l *domain.Lead) { l.Value = -1 },
		domain.ErrUserNotFound:      func(l *domain.Lead) { l.OwnerID = 1 << 40 },
	} {
		l := valid
		edit(&l)
		_, err := r.leads.CreateLead(t.Context(), l)
		assert.ErrorIs(t, err, want)
	}
}

func TestLeadRepositoryImport(t *testing.T) {
	r := newRepos(t)
	ctx, is := t.Context(), assert.New(t)
	owner := r.newUser(t, "import.owner")
	r.newLead(t, owner, "Ada", func(l *domain.Lead) { l.Email = "ada@x.example" })

	row := func(name, email string) domain.Lead {
		return domain.Lead{Name: name, Email: email, Source: domain.SourceImport, Status: domain.LeadNew, Service: "Design", Value: 5, Score: 25}
	}
	ids, err := r.leads.ImportLeads(ctx, owner, []domain.Lead{
		row("Ada again", "Ada@x.example"), row("Bo", "bo@x.example"), row("Bo twice", "bo@x.example"), row("No email", ""), row("No email 2", ""),
	})
	is.NoError(err)
	is.Len(ids, 3)
	is.NoError(r.leads.CreateLeadEvents(ctx, owner, ids, domain.EventCreated, "Imported"))

	got, err := r.leads.LockLeadByEmail(ctx, owner, "BO@x.example")
	is.NoError(err)
	is.Equal("Bo", got.Name, "columns line up")
	is.Equal("Design", got.Service)
	is.Equal(int64(5), got.Value)
	is.Equal(int32(25), got.Score)
	events, err := r.leads.ListLeadEvents(ctx, owner, got.ID, 1<<60, 5)
	is.NoError(err)
	is.Len(events, 1)
}

func TestLeadRepositoryList(t *testing.T) {
	r := newRepos(t)
	ctx, is := t.Context(), assert.New(t)
	owner, other := r.newUser(t, "list.owner"), r.newUser(t, "list.other")
	r.newLead(t, other, "Not mine", nil)

	r.newLead(t, owner, "a", func(l *domain.Lead) { l.Score, l.FollowUpOn = 50, date(3) })
	r.newLead(t, owner, "b", func(l *domain.Lead) { l.Score, l.FollowUpOn, l.Company = 90, date(1), "100% Pure" })
	r.newLead(t, owner, "c", func(l *domain.Lead) { l.Score, l.FollowUpOn, l.Source = 50, date(9), "event" })
	r.newLead(t, owner, "d", func(l *domain.Lead) { l.Score, l.FollowUpOn, l.Status = 10, date(1), "won" })

	// walk reads every page, two leads at a time.
	walk := func(f domain.LeadFilter) string {
		var names string
		after := domain.FirstLead
		for range 10 {
			page, err := r.leads.ListLeads(ctx, owner, f, after, 2)
			if !is.NoError(err) || len(page) == 0 {
				break
			}
			for _, l := range page {
				names += l.Name
				after = domain.LeadCursor{Key: f.Sort.Key(l), ID: l.ID}
			}
		}
		return names
	}

	is.Equal("dcba", walk(domain.LeadFilter{Sort: domain.SortRecent}))
	is.Equal("bcad", walk(domain.LeadFilter{Sort: domain.SortScore}), "ties are newest first")
	is.Equal("dbac", walk(domain.LeadFilter{Sort: domain.SortDue}))
	is.Equal("ba", walk(domain.LeadFilter{Sort: domain.SortDue, DueBy: date(3)}), "closed and later leads are not due")
	is.Equal("d", walk(domain.LeadFilter{Status: domain.LeadWon}))
	is.Equal("c", walk(domain.LeadFilter{Source: domain.SourceEvent}))
	is.Equal("b", walk(domain.LeadFilter{Query: "100% p"}))
	is.Equal("b", walk(domain.LeadFilter{Query: "%"}), "wildcards are literal")
	is.Equal("", walk(domain.LeadFilter{Query: "_"}))
}

func TestLeadRepositoryStats(t *testing.T) {
	r := newRepos(t)
	is := assert.New(t)
	owner := r.newUser(t, "stats.owner")
	r.newLead(t, owner, "a", func(l *domain.Lead) { l.Value, l.FollowUpOn = 100, date(1) })
	r.newLead(t, owner, "b", func(l *domain.Lead) { l.Value, l.FollowUpOn = 50, date(2) })
	r.newLead(t, owner, "c", func(l *domain.Lead) { l.Status, l.Source, l.FollowUpOn = "won", "form", date(1) })

	s, err := r.leads.LeadStats(t.Context(), owner, "Asia/Singapore", *date(2), time.Now().Add(-time.Hour))
	is.NoError(err)
	is.ElementsMatch([]domain.LeadStatusCount{{Status: "new", Leads: 2, Value: 150}, {Status: "won", Leads: 1}}, s.Statuses)
	is.Equal([]domain.LeadSourceCount{{Source: "other", Leads: 2}, {Source: "form", Leads: 1, Won: 1}}, s.Sources)
	is.Equal(int64(2), s.Due)
	is.Equal(int64(1), s.Overdue)
	var total int64
	for _, d := range s.Days {
		total += d.Leads
	}
	is.Equal(int64(3), total)
}

func TestFormRepository(t *testing.T) {
	r := newRepos(t)
	ctx, is := t.Context(), assert.New(t)
	owner, other := r.newUser(t, "form.owner"), r.newUser(t, "form.other")
	form := domain.Form{OwnerID: owner, Slug: "slug-1", Name: "Contact", Headline: "Hi", ButtonLabel: "Go", Thanks: "Ta", AskPhone: true, Active: true, Services: []string{"Design", `a,"b"`}}

	f, err := r.forms.CreateForm(ctx, form)
	if !is.NoError(err) {
		return
	}
	is.True(f.AskPhone)
	is.False(f.AskCompany)

	_, err = r.forms.ViewActiveForm(ctx, "slug-1")
	is.NoError(err)
	_, err = r.forms.ViewActiveForm(ctx, "slug-1")
	is.NoError(err)
	counted, err := r.forms.SubmitActiveForm(ctx, "slug-1")
	is.NoError(err)
	is.Equal(int64(2), counted.Views)
	is.Equal(form.Services, counted.Services)
	is.Equal(int64(1), counted.Submissions)
	is.Equal(f.UpdatedAt, counted.UpdatedAt, "counting is not an edit")

	edit := *f
	edit.OwnerID = other
	_, err = r.forms.UpdateForm(ctx, edit)
	is.ErrorIs(err, domain.ErrFormNotFound)
	is.ErrorIs(r.forms.DeleteForm(ctx, other, f.ID), domain.ErrFormNotFound)
	theirs, err := r.forms.ListForms(ctx, other, 0, 10)
	is.NoError(err)
	is.Empty(theirs)

	edit.OwnerID, edit.Active = owner, false
	_, err = r.forms.UpdateForm(ctx, edit)
	is.NoError(err)
	_, err = r.forms.ViewActiveForm(ctx, "slug-1")
	is.ErrorIs(err, domain.ErrFormNotFound, "an inactive form is hidden")
	_, err = r.forms.SubmitActiveForm(ctx, "slug-1")
	is.ErrorIs(err, domain.ErrFormNotFound)

	l := r.newLead(t, owner, "Ada", func(l *domain.Lead) { l.FormID = f.ID })
	is.NoError(r.forms.DeleteForm(ctx, owner, f.ID))
	kept, err := r.leads.GetLead(ctx, owner, l.ID)
	is.NoError(err, "leads outlive their form")
	is.Zero(kept.FormID)
}

func TestLeadRepositoryTransactionCoversForms(t *testing.T) {
	r := newRepos(t)
	ctx, is := t.Context(), assert.New(t)
	owner := r.newUser(t, "tx.owner")
	_, err := r.forms.CreateForm(ctx, domain.Form{OwnerID: owner, Slug: "tx", Name: "n", Headline: "h", ButtonLabel: "b", Thanks: "t", Active: true, Services: []string{}})
	is.NoError(err)

	rollback := fmt.Errorf("rollback")
	err = r.leads.RunInTx(ctx, func(ctx context.Context) error {
		_, err := r.forms.SubmitActiveForm(ctx, "tx")
		is.NoError(err)
		return rollback
	})
	is.ErrorIs(err, rollback)
	forms, err := r.forms.ListForms(ctx, owner, 0, 10)
	is.NoError(err)
	is.Zero(forms[0].Submissions)
}
