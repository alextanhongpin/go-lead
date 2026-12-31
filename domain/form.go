package domain

import (
	"slices"
	"strings"
	"time"
)

// Form is a public capture form. Anyone who knows the slug can read an active
// form and submit it; each submission becomes a lead of the form's owner.
type Form struct {
	ID          int64
	OwnerID     int64
	Slug        string
	Name        string
	Headline    string
	Intro       string
	ButtonLabel string
	Thanks      string
	// Services are what a visitor must choose one from. Empty: the form does not
	// ask.
	Services []string
	// Name and email are always asked.
	AskCompany  bool
	AskTitle    bool
	AskPhone    bool
	AskMessage  bool
	Active      bool
	Views       int64
	Submissions int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const (
	MaxFormNameLength     = 100
	MaxFormHeadlineLength = 200
	MaxFormIntroLength    = 1000
	MaxFormButtonLength   = 40
	MaxFormThanksLength   = 500
	MaxFormServices       = 20
	MaxServiceLength      = 100
)

// Normalize trims the form's texts, fills in the default button and thank-you
// message, drops blank and repeated services, and validates the lengths.
func (f *Form) Normalize() error {
	for _, s := range []*string{&f.Name, &f.Headline, &f.Intro, &f.ButtonLabel, &f.Thanks} {
		*s = CleanText(*s)
	}
	if f.ButtonLabel == "" {
		f.ButtonLabel = "Send"
	}
	if f.Thanks == "" {
		f.Thanks = "Thanks. We'll be in touch shortly."
	}
	if f.Name == "" || tooLong(f.Name, MaxFormNameLength) {
		return ErrInvalidFormName
	}
	if f.Headline == "" || tooLong(f.Headline, MaxFormHeadlineLength) || tooLong(f.Intro, MaxFormIntroLength) ||
		tooLong(f.ButtonLabel, MaxFormButtonLength) || tooLong(f.Thanks, MaxFormThanksLength) {
		return ErrInvalidFormText
	}

	services := []string{}
	for _, s := range f.Services {
		s = CleanText(s)
		same := func(other string) bool { return strings.EqualFold(s, other) }
		if s == "" || slices.ContainsFunc(services, same) {
			continue
		}
		if tooLong(s, MaxServiceLength) {
			return ErrInvalidFormServices
		}
		services = append(services, s)
	}
	if len(services) > MaxFormServices {
		return ErrInvalidFormServices
	}
	f.Services = services
	return nil
}

// Accept keeps only the fields that the form asks for, so a crafted request
// cannot set anything else, and returns the lead to store.
func (f *Form) Accept(l Lead) (Lead, error) {
	lead := Lead{
		OwnerID:  f.OwnerID,
		FormID:   f.ID,
		Name:     l.Name,
		Email:    l.Email,
		Campaign: l.Campaign,
		Source:   SourceForm,
		Status:   LeadNew,
	}
	if f.AskCompany {
		lead.Company = l.Company
	}
	if f.AskTitle {
		lead.Title = l.Title
	}
	if f.AskPhone {
		lead.Phone = l.Phone
	}
	if f.AskMessage {
		lead.Message = l.Message
	}
	if len(f.Services) > 0 {
		lead.Service = CleanText(l.Service)
		if !slices.Contains(f.Services, lead.Service) {
			return Lead{}, ErrInvalidLeadService
		}
	}
	if CleanText(lead.Email) == "" {
		return Lead{}, ErrInvalidLeadEmail
	}
	return lead, lead.Normalize()
}
