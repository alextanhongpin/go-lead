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

func TestSortDueKeyPutsOldestFirst(t *testing.T) {
	day := func(d int) *time.Time { t := time.Date(2026, 3, d, 0, 0, 0, 0, time.UTC); return &t }
	older := domain.SortDue.Key(domain.Lead{FollowUpOn: day(1)})
	newer := domain.SortDue.Key(domain.Lead{FollowUpOn: day(2)})
	assert.Equal(t, newer+1, older)
}
