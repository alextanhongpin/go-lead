package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/go-openapi/testify/assert"
)

func lead(edit func(*domain.Lead)) domain.Lead {
	l := domain.Lead{Name: "Ada", Source: domain.SourceOther, Status: domain.LeadNew}
	if edit != nil {
		edit(&l)
	}
	return l
}

func TestScoreSignalsAddUpTo100(t *testing.T) {
	var total int32
	for _, s := range domain.ScoreSignals(domain.Lead{}) {
		assert.False(t, s.Met, s.Label)
		total += s.Points
	}
	assert.Equal(t, int32(100), total)
}

func TestScoreLead(t *testing.T) {
	tests := map[string]struct {
		edit func(*domain.Lead)
		want int32
	}{
		"nothing known":           {nil, 0},
		"work email":              {func(l *domain.Lead) { l.Email = "ada@northwind.example" }, 25},
		"free email":              {func(l *domain.Lead) { l.Email = "ada@gmail.com" }, 0},
		"decision maker":          {func(l *domain.Lead) { l.Title = "Co-Founder & CTO" }, 20},
		"whole words only":        {func(l *domain.Lead) { l.Title = "Headhunter" }, 0},
		"inbound":                 {func(l *domain.Lead) { l.Source = domain.SourceForm }, 15},
		"short message":           {func(l *domain.Lead) { l.Message = "hi" }, 0},
		"message counts in runes": {func(l *domain.Lead) { l.Message = strings.Repeat("é", 20) }, 10},
		"everything": {func(l *domain.Lead) {
			l.Email, l.Title, l.Company, l.Phone, l.Website = "a@b.example", "VP Sales", "B", "1", "b.example"
			l.Source, l.Message = domain.SourceReferral, "We need this before March"
		}, 100},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, domain.ScoreLead(lead(tc.edit)))
		})
	}
}

func TestLeadNormalize(t *testing.T) {
	is := assert.New(t)

	l := lead(func(l *domain.Lead) { l.Name, l.Email, l.Company = " ", " Ada@Northwind.example ", " North\x00wind " })
	is.NoError(l.Normalize())
	is.Equal("ada@northwind.example", l.Email)
	is.Equal("ada@northwind.example", l.Name, "the email stands in for a missing name")
	is.Equal("Northwind", l.Company, "NUL cannot be stored")
	is.Equal(int32(40), l.Score)

	invalid := map[error]func(*domain.Lead){
		domain.ErrInvalidLeadName:   func(l *domain.Lead) { l.Name = "" },
		domain.ErrInvalidLeadEmail:  func(l *domain.Lead) { l.Email = "nope" },
		domain.ErrInvalidLeadText:   func(l *domain.Lead) { l.Phone = strings.Repeat("1", 51) },
		domain.ErrInvalidLeadStatus: func(l *domain.Lead) { l.Status = "maybe" },
		domain.ErrInvalidLeadSource: func(l *domain.Lead) { l.Source = "" },
		domain.ErrInvalidLeadValue:  func(l *domain.Lead) { l.Value = -1 },
	}
	for want, edit := range invalid {
		l := lead(edit)
		is.ErrorIs(l.Normalize(), want)
	}
}

func TestFillBlanksNeverOverwrites(t *testing.T) {
	is := assert.New(t)
	l := lead(func(l *domain.Lead) { l.Company = "Northwind" })
	l.FillBlanks(domain.Lead{Name: "Mallory", Company: "Evil Corp", Phone: "123"})
	is.Equal("Ada", l.Name)
	is.Equal("Northwind", l.Company)
	is.Equal("123", l.Phone)
}

func TestFormAcceptIgnoresFieldsItDoesNotAsk(t *testing.T) {
	is := assert.New(t)
	form := domain.Form{ID: 7, OwnerID: 3, AskCompany: true}
	got, err := form.Accept(domain.Lead{
		OwnerID: 99, Status: domain.LeadWon, Value: 1e6,
		Name: "Ada", Email: "ada@northwind.example", Company: "Northwind", Phone: "123", Message: "hello",
	})
	is.NoError(err)
	is.Equal(int64(3), got.OwnerID)
	is.Equal(int64(7), got.FormID)
	is.Equal(domain.LeadNew, got.Status)
	is.Zero(got.Value)
	is.Equal("Northwind", got.Company)
	is.Empty(got.Phone)
	is.Empty(got.Message)

	_, err = form.Accept(domain.Lead{Name: "No email"})
	is.ErrorIs(err, domain.ErrInvalidLeadEmail)
}

func TestFormAcceptService(t *testing.T) {
	is := assert.New(t)
	form := domain.Form{OwnerID: 3, Services: []string{"Design", "Hosting"}}
	got, err := form.Accept(domain.Lead{Email: "ada@northwind.example", Service: " Design "})
	is.NoError(err)
	is.Equal("Design", got.Service)
	for _, service := range []string{"", "Plumbing"} {
		_, err = form.Accept(domain.Lead{Email: "ada@northwind.example", Service: service})
		is.ErrorIs(err, domain.ErrInvalidLeadService)
	}

	// A form without services does not ask.
	form.Services = nil
	got, err = form.Accept(domain.Lead{Email: "ada@northwind.example", Service: "Plumbing"})
	is.NoError(err)
	is.Empty(got.Service)
}

func TestFormNormalizeServices(t *testing.T) {
	is := assert.New(t)
	form := domain.Form{Name: "n", Headline: "h", Services: []string{" Design ", "", "design", "Hosting"}}
	is.NoError(form.Normalize())
	is.Equal([]string{"Design", "Hosting"}, form.Services)

	form.Services = nil
	is.NoError(form.Normalize())
	is.NotNil(form.Services, "the column is NOT NULL")

	form.Services = []string{strings.Repeat("a", 101)}
	is.ErrorIs(form.Normalize(), domain.ErrInvalidFormServices)
	form.Services = nil
	for i := range 21 {
		form.Services = append(form.Services, strings.Repeat("a", i+1))
	}
	is.ErrorIs(form.Normalize(), domain.ErrInvalidFormServices)
}

func TestSortDueKeyPutsOldestFirst(t *testing.T) {
	day := func(d int) *time.Time { t := time.Date(2026, 3, d, 0, 0, 0, 0, time.UTC); return &t }
	older := domain.SortDue.Key(domain.Lead{FollowUpOn: day(1)})
	newer := domain.SortDue.Key(domain.Lead{FollowUpOn: day(2)})
	assert.Equal(t, newer+1, older)
}
