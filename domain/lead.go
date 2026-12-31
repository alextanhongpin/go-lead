package domain

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// LeadStatus is a pipeline stage.
type LeadStatus string

const (
	LeadNew       LeadStatus = "new"
	LeadContacted LeadStatus = "contacted"
	LeadQualified LeadStatus = "qualified"
	LeadProposal  LeadStatus = "proposal"
	LeadWon       LeadStatus = "won"
	LeadLost      LeadStatus = "lost"
)

// LeadStatuses lists every stage in pipeline order.
var LeadStatuses = []LeadStatus{LeadNew, LeadContacted, LeadQualified, LeadProposal, LeadWon, LeadLost}

func (s LeadStatus) Valid() bool {
	switch s {
	case LeadNew, LeadContacted, LeadQualified, LeadProposal, LeadWon, LeadLost:
		return true
	}
	return false
}

// LeadSource says how a lead was found.
type LeadSource string

const (
	SourceForm     LeadSource = "form"
	SourceImport   LeadSource = "import"
	SourceReferral LeadSource = "referral"
	SourceEvent    LeadSource = "event"
	SourceOutbound LeadSource = "outbound"
	SourceOther    LeadSource = "other"
)

func (s LeadSource) Valid() bool {
	switch s {
	case SourceForm, SourceImport, SourceReferral, SourceEvent, SourceOutbound, SourceOther:
		return true
	}
	return false
}

// Lead is a person who may become a customer.
type Lead struct {
	ID      int64
	OwnerID int64
	// FormID is the capture form the lead came through, or 0.
	FormID   int64
	Name     string
	Email    string
	Company  string
	Title    string
	Phone    string
	Website  string
	Source   LeadSource
	Campaign string
	// Service is what the lead asked for.
	Service string
	Message string
	Status  LeadStatus
	// Value is the estimated deal value in whole currency units.
	Value int64
	// Score is set by Normalize; see ScoreLead.
	Score int32
	// FollowUpOn is a calendar date at midnight UTC, or nil.
	FollowUpOn      *time.Time
	LastContactedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

const (
	MaxLeadNameLength    = 200
	MaxLeadTextLength    = 200
	MaxLeadEmailLength   = 320
	MaxLeadPhoneLength   = 50
	MaxLeadWebsiteLength = 500
	MaxLeadMessageLength = 5000
	MaxLeadValue         = 1_000_000_000_000
	MaxLeadEventBody     = 5000
	MaxLeadImport        = 1000
)

// Normalize trims every text field, validates the lead and computes its score.
// A lead with no name takes its email address as the name.
func (l *Lead) Normalize() error {
	for _, f := range []*string{&l.Name, &l.Email, &l.Company, &l.Title, &l.Phone, &l.Website, &l.Campaign, &l.Service, &l.Message} {
		*f = CleanText(*f)
	}
	if l.Email != "" {
		email, err := ValidateEmail(l.Email)
		if err != nil || utf8.RuneCountInString(email) > MaxLeadEmailLength {
			return ErrInvalidLeadEmail
		}
		l.Email = email
	}
	if l.Name == "" {
		l.Name = l.Email
	}
	if l.Name == "" || tooLong(l.Name, MaxLeadNameLength) {
		return ErrInvalidLeadName
	}
	if tooLong(l.Company, MaxLeadTextLength) || tooLong(l.Title, MaxLeadTextLength) ||
		tooLong(l.Campaign, MaxLeadTextLength) || tooLong(l.Service, MaxServiceLength) || tooLong(l.Phone, MaxLeadPhoneLength) ||
		tooLong(l.Website, MaxLeadWebsiteLength) || tooLong(l.Message, MaxLeadMessageLength) {
		return ErrInvalidLeadText
	}
	if !l.Status.Valid() {
		return ErrInvalidLeadStatus
	}
	if !l.Source.Valid() {
		return ErrInvalidLeadSource
	}
	if l.Value < 0 || l.Value > MaxLeadValue {
		return ErrInvalidLeadValue
	}
	l.Score = ScoreLead(*l)
	return nil
}

// FillBlanks copies contact details from other into fields that l lacks. It
// never overwrites one, so an anonymous form submission cannot change what the
// owner already knows about a lead.
func (l *Lead) FillBlanks(other Lead) {
	fill := func(dst *string, src string) {
		if *dst == "" {
			*dst = src
		}
	}
	if l.Name == l.Email && other.Name != "" {
		l.Name = other.Name
	}
	fill(&l.Company, other.Company)
	fill(&l.Title, other.Title)
	fill(&l.Phone, other.Phone)
	fill(&l.Message, other.Message)
	fill(&l.Campaign, other.Campaign)
	fill(&l.Service, other.Service)
}

// CleanText trims s and drops what PostgreSQL cannot store as text: NUL and
// bytes that are not UTF-8.
func CleanText(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", ""))
}

func tooLong(s string, limit int) bool { return utf8.RuneCountInString(s) > limit }

// LeadSort orders a list of leads. The zero value is newest first.
type LeadSort string

const (
	SortRecent LeadSort = "recent"
	// SortScore puts the highest score first.
	SortScore LeadSort = "score"
	// SortDue puts the oldest follow-up date first.
	SortDue LeadSort = "due"
)

func (s LeadSort) Valid() bool { return s == SortRecent || s == SortScore || s == SortDue }

// dueEpoch turns the ascending follow-up order into a descending key.
var dueEpoch = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)

// Key is l's keyset sort key. It must match the ORDER BY of the ListLeads query.
func (s LeadSort) Key(l Lead) int32 {
	switch s {
	case SortScore:
		return l.Score
	case SortDue:
		if l.FollowUpOn != nil {
			return int32(dueEpoch.Sub(*l.FollowUpOn) / (24 * time.Hour))
		}
	}
	return 0
}

// LeadCursor is the position after which a page of leads starts.
type LeadCursor struct {
	Key int32
	ID  int64
}

// FirstLead is the cursor of the first page.
var FirstLead = LeadCursor{Key: math.MaxInt32, ID: math.MaxInt64}

// LeadFilter narrows a list of leads. Zero fields do not filter.
type LeadFilter struct {
	// Query matches part of the name, email or company, ignoring case.
	Query  string
	Status LeadStatus
	Source LeadSource
	FormID int64
	// DueBy keeps open leads whose follow-up date is on or before it.
	DueBy *time.Time
	Sort  LeadSort
}

// LeadEventKind is the type of a timeline entry.
type LeadEventKind string

const (
	EventCreated   LeadEventKind = "created"
	EventSubmitted LeadEventKind = "submitted"
	EventStatus    LeadEventKind = "status"
	EventNote      LeadEventKind = "note"
	EventCall      LeadEventKind = "call"
	EventEmail     LeadEventKind = "email"
	EventMeeting   LeadEventKind = "meeting"
)

// IsContact reports whether the event means that someone spoke to the lead.
func (k LeadEventKind) IsContact() bool {
	return k == EventCall || k == EventEmail || k == EventMeeting
}

// Loggable reports whether a user may add the event by hand. The other kinds
// are written by the system.
func (k LeadEventKind) Loggable() bool { return k == EventNote || k.IsContact() }

// LeadEvent is one entry of a lead's timeline.
type LeadEvent struct {
	ID        int64
	LeadID    int64
	Kind      LeadEventKind
	Body      string
	CreatedAt time.Time
}

// ValidateLeadEvent returns the trimmed body. A note needs a body; logging a
// call, email or meeting does not.
func ValidateLeadEvent(kind LeadEventKind, body string) (string, error) {
	body = CleanText(body)
	if !kind.Loggable() {
		return "", ErrInvalidLeadEventKind
	}
	if tooLong(body, MaxLeadEventBody) || (kind == EventNote && body == "") {
		return "", ErrInvalidLeadEventBody
	}
	return body, nil
}

// LeadStats summarises one owner's leads.
type LeadStats struct {
	// Statuses has one entry per stage, in pipeline order, including empty ones.
	Statuses []LeadStatusCount
	Sources  []LeadSourceCount
	// Days has one entry per calendar day, oldest first, including empty ones.
	Days    []LeadDayCount
	Due     int64
	Overdue int64
}

type LeadStatusCount struct {
	Status LeadStatus
	Leads  int64
	Value  int64
}

type LeadSourceCount struct {
	Source LeadSource
	Leads  int64
	Won    int64
}

type LeadDayCount struct {
	Day   time.Time
	Leads int64
}
