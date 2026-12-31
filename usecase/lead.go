package usecase

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/alextanhongpin/go-lead/domain"
)

// StatsDays is how many days, today included, LeadStats.Days covers.
const StatsDays = 30

type CreateLeadRequest struct {
	Name       string
	Email      string
	Company    string
	Title      string
	Phone      string
	Website    string
	Source     domain.LeadSource
	Campaign   string
	Service    string
	Message    string
	Status     domain.LeadStatus
	Value      int64
	FollowUpOn *time.Time
}

// UpdateLeadRequest changes the fields that are not nil. A FollowUpOn that
// points to nil clears the date.
type UpdateLeadRequest struct {
	Name       *string
	Email      *string
	Company    *string
	Title      *string
	Phone      *string
	Website    *string
	Source     *domain.LeadSource
	Campaign   *string
	Service    *string
	Message    *string
	Status     *domain.LeadStatus
	Value      *int64
	FollowUpOn **time.Time
}

// ImportResult reports what happened to each row of an import.
type ImportResult struct {
	Created int
	// Duplicates counts rows whose email the owner already had, or that
	// repeated an email of the same import.
	Duplicates int
	Invalid    []InvalidRow
}

// InvalidRow is a rejected row. Row is its zero-based index in the request.
type InvalidRow struct {
	Row int
	Err error
}

// Transactor runs fn in a transaction that repositories pick up from the
// context. An error rolls it back.
type Transactor interface {
	RunInTx(ctx context.Context, fn func(context.Context) error) error
}

// LeadRepository persists leads and their timelines. Ownership is enforced by
// the implementation's queries: a lead that is not ownerID's must be reported
// as domain.ErrLeadNotFound.
type LeadRepository interface {
	Transactor
	// CreateLead returns domain.ErrLeadExists if the owner already has the
	// email, and domain.ErrUserNotFound if the owner no longer exists.
	CreateLead(ctx context.Context, lead domain.Lead) (*domain.Lead, error)
	// ImportLeads inserts new leads in one statement, skips duplicate emails
	// and returns the ids of the created ones.
	ImportLeads(ctx context.Context, ownerID int64, leads []domain.Lead) ([]int64, error)
	GetLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	// LockLead is GetLead that also locks the row until the transaction ends.
	LockLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	// LockLeadByEmail is the same, matching the email case-insensitively.
	LockLeadByEmail(ctx context.Context, ownerID int64, email string) (*domain.Lead, error)
	// ListLeads returns up to limit leads after the cursor, in filter.Sort order.
	ListLeads(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error)
	// UpdateLead replaces every editable field of lead.ID, owned by lead.OwnerID.
	UpdateLead(ctx context.Context, lead domain.Lead) (*domain.Lead, error)
	DeleteLead(ctx context.Context, ownerID, id int64) error
	CreateLeadEvent(ctx context.Context, ownerID, leadID int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error)
	CreateLeadEvents(ctx context.Context, ownerID int64, leadIDs []int64, kind domain.LeadEventKind, body string) error
	// ListLeadEvents returns up to limit events with id less than beforeID,
	// newest first. A lead that is not ownerID's has none.
	ListLeadEvents(ctx context.Context, ownerID, leadID, beforeID int64, limit int32) ([]domain.LeadEvent, error)
	// LeadStats returns only the stages, sources and days that have leads.
	// Days are calendar days in tz.
	LeadStats(ctx context.Context, ownerID int64, tz string, today, since time.Time) (*domain.LeadStats, error)
}

type LeadUsecase struct {
	repo LeadRepository
	// Now is the clock; tests replace it.
	Now func() time.Time
}

func NewLeadUsecase(repo LeadRepository) *LeadUsecase {
	return &LeadUsecase{repo: repo, Now: time.Now}
}

// Create adds a lead by hand. Status defaults to new and source to other.
func (uc *LeadUsecase) Create(ctx context.Context, ownerID int64, req CreateLeadRequest) (*domain.Lead, error) {
	lead := newLead(ownerID, req)
	if lead.Source == "" {
		lead.Source = domain.SourceOther
	}
	if err := lead.Normalize(); err != nil {
		return nil, err
	}

	var created *domain.Lead
	err := uc.repo.RunInTx(ctx, func(ctx context.Context) error {
		var err error
		created, err = uc.repo.CreateLead(ctx, lead)
		if err != nil {
			return err
		}
		_, err = uc.repo.CreateLeadEvent(ctx, ownerID, created.ID, domain.EventCreated, "Added by hand")
		return err
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// Import adds many leads at once. Bad rows are reported and do not stop the
// others. Every lead starts as new.
func (uc *LeadUsecase) Import(ctx context.Context, ownerID int64, rows []CreateLeadRequest) (*ImportResult, error) {
	if len(rows) == 0 || len(rows) > domain.MaxLeadImport {
		return nil, domain.ErrInvalidLeadImport
	}

	res := &ImportResult{}
	leads := make([]domain.Lead, 0, len(rows))
	for i, row := range rows {
		lead := newLead(ownerID, row)
		lead.Status = domain.LeadNew
		if lead.Source == "" {
			lead.Source = domain.SourceImport
		}
		if err := lead.Normalize(); err != nil {
			res.Invalid = append(res.Invalid, InvalidRow{Row: i, Err: err})
			continue
		}
		leads = append(leads, lead)
	}
	if len(leads) == 0 {
		return res, nil
	}

	err := uc.repo.RunInTx(ctx, func(ctx context.Context) error {
		ids, err := uc.repo.ImportLeads(ctx, ownerID, leads)
		if err != nil {
			return err
		}
		res.Created = len(ids)
		res.Duplicates = len(leads) - len(ids)
		if len(ids) == 0 {
			return nil
		}
		return uc.repo.CreateLeadEvents(ctx, ownerID, ids, domain.EventCreated, "Imported from a file")
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (uc *LeadUsecase) Get(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	if id <= 0 {
		return nil, domain.ErrLeadNotFound
	}
	return uc.repo.GetLead(ctx, ownerID, id)
}

// List returns ownerID's leads. An empty sort means newest first.
func (uc *LeadUsecase) List(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
	if filter.Sort == "" {
		filter.Sort = domain.SortRecent
	}
	switch {
	case !filter.Sort.Valid():
		return nil, domain.ErrInvalidLeadSort
	case filter.Status != "" && !filter.Status.Valid():
		return nil, domain.ErrInvalidLeadStatus
	case filter.Source != "" && !filter.Source.Valid():
		return nil, domain.ErrInvalidLeadSource
	}
	filter.Query = domain.CleanText(filter.Query)
	return uc.repo.ListLeads(ctx, ownerID, filter, after, limit)
}

// Update applies the given fields, scores the lead again and records a change
// of stage on its timeline.
func (uc *LeadUsecase) Update(ctx context.Context, ownerID, id int64, req UpdateLeadRequest) (*domain.Lead, error) {
	if id <= 0 {
		return nil, domain.ErrLeadNotFound
	}

	var updated *domain.Lead
	err := uc.repo.RunInTx(ctx, func(ctx context.Context) error {
		lead, err := uc.repo.LockLead(ctx, ownerID, id)
		if err != nil {
			return err
		}
		from := lead.Status
		req.apply(lead)
		if err := lead.Normalize(); err != nil {
			return err
		}
		updated, err = uc.repo.UpdateLead(ctx, *lead)
		if err != nil {
			return err
		}
		return uc.recordStatus(ctx, ownerID, id, from, updated.Status)
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (uc *LeadUsecase) Delete(ctx context.Context, ownerID, id int64) error {
	if id <= 0 {
		return domain.ErrLeadNotFound
	}
	return uc.repo.DeleteLead(ctx, ownerID, id)
}

// LogEvent adds a note, call, email or meeting to the timeline. A call, email
// or meeting also stamps the last contact and moves a new lead to contacted.
func (uc *LeadUsecase) LogEvent(ctx context.Context, ownerID, id int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
	body, err := domain.ValidateLeadEvent(kind, body)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, domain.ErrLeadNotFound
	}

	var event *domain.LeadEvent
	err = uc.repo.RunInTx(ctx, func(ctx context.Context) error {
		lead, err := uc.repo.LockLead(ctx, ownerID, id)
		if err != nil {
			return err
		}
		event, err = uc.repo.CreateLeadEvent(ctx, ownerID, id, kind, body)
		if err != nil || !kind.IsContact() {
			return err
		}

		from, now := lead.Status, uc.Now()
		lead.LastContactedAt = &now
		if from == domain.LeadNew {
			lead.Status = domain.LeadContacted
		}
		if _, err := uc.repo.UpdateLead(ctx, *lead); err != nil {
			return err
		}
		return uc.recordStatus(ctx, ownerID, id, from, lead.Status)
	})
	if err != nil {
		return nil, err
	}
	return event, nil
}

// ListEvents returns the timeline, newest first. A beforeID of 0 starts at the
// newest event.
func (uc *LeadUsecase) ListEvents(ctx context.Context, ownerID, id, beforeID int64, limit int32) ([]domain.LeadEvent, error) {
	if _, err := uc.Get(ctx, ownerID, id); err != nil {
		return nil, err
	}
	if beforeID <= 0 {
		beforeID = math.MaxInt64
	}
	return uc.repo.ListLeadEvents(ctx, ownerID, id, beforeID, limit)
}

// Stats summarises ownerID's leads. tz is the IANA timezone that decides what
// "today" is; empty means UTC.
func (uc *LeadUsecase) Stats(ctx context.Context, ownerID int64, tz string) (*domain.LeadStats, error) {
	if tz == "" {
		tz = "UTC"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "Local" {
		return nil, domain.ErrInvalidTimezone
	}
	y, m, d := uc.Now().In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	since := time.Date(y, m, d-StatsDays+1, 0, 0, 0, 0, loc)

	stats, err := uc.repo.LeadStats(ctx, ownerID, tz, today, since)
	if err != nil {
		return nil, err
	}

	byStatus := map[domain.LeadStatus]domain.LeadStatusCount{}
	for _, s := range stats.Statuses {
		byStatus[s.Status] = s
	}
	stats.Statuses = make([]domain.LeadStatusCount, len(domain.LeadStatuses))
	for i, s := range domain.LeadStatuses {
		stats.Statuses[i] = byStatus[s]
		stats.Statuses[i].Status = s
	}

	byDay := map[string]int64{}
	for _, c := range stats.Days {
		byDay[c.Day.Format(time.DateOnly)] = c.Leads
	}
	stats.Days = make([]domain.LeadDayCount, StatsDays)
	for i := range stats.Days {
		day := today.AddDate(0, 0, i-StatsDays+1)
		stats.Days[i] = domain.LeadDayCount{Day: day, Leads: byDay[day.Format(time.DateOnly)]}
	}
	return stats, nil
}

func (uc *LeadUsecase) recordStatus(ctx context.Context, ownerID, id int64, from, to domain.LeadStatus) error {
	if from == to {
		return nil
	}
	_, err := uc.repo.CreateLeadEvent(ctx, ownerID, id, domain.EventStatus, fmt.Sprintf("%s → %s", from, to))
	return err
}

func newLead(ownerID int64, req CreateLeadRequest) domain.Lead {
	lead := domain.Lead{
		OwnerID:    ownerID,
		Name:       req.Name,
		Email:      req.Email,
		Company:    req.Company,
		Title:      req.Title,
		Phone:      req.Phone,
		Website:    req.Website,
		Source:     req.Source,
		Campaign:   req.Campaign,
		Service:    req.Service,
		Message:    req.Message,
		Status:     req.Status,
		Value:      req.Value,
		FollowUpOn: req.FollowUpOn,
	}
	if lead.Status == "" {
		lead.Status = domain.LeadNew
	}
	return lead
}

func (req UpdateLeadRequest) apply(l *domain.Lead) {
	set(&l.Name, req.Name)
	set(&l.Email, req.Email)
	set(&l.Company, req.Company)
	set(&l.Title, req.Title)
	set(&l.Phone, req.Phone)
	set(&l.Website, req.Website)
	set(&l.Source, req.Source)
	set(&l.Campaign, req.Campaign)
	set(&l.Service, req.Service)
	set(&l.Message, req.Message)
	set(&l.Status, req.Status)
	set(&l.Value, req.Value)
	set(&l.FollowUpOn, req.FollowUpOn)
}

func set[T any](dst, src *T) {
	if src != nil {
		*dst = *src
	}
}

// captureLead stores a submission: a new lead, or a new timeline entry on the
// lead that already has the email. It must run in a transaction.
func captureLead(ctx context.Context, repo LeadRepository, lead domain.Lead, body string) error {
	existing, err := repo.LockLeadByEmail(ctx, lead.OwnerID, lead.Email)
	switch {
	case err == nil:
		existing.FillBlanks(lead)
		if err := existing.Normalize(); err != nil {
			return err
		}
		if _, err := repo.UpdateLead(ctx, *existing); err != nil {
			return err
		}
	case errors.Is(err, domain.ErrLeadNotFound):
		existing, err = repo.CreateLead(ctx, lead)
		if err != nil {
			return err
		}
	default:
		return err
	}
	_, err = repo.CreateLeadEvent(ctx, lead.OwnerID, existing.ID, domain.EventSubmitted, body)
	return err
}
