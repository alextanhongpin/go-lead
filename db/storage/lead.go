package storage

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/alextanhongpin/dbtx"
	"github.com/alextanhongpin/go-lead/db/postgres"
	"github.com/alextanhongpin/go-lead/domain"
)

// LeadRepository stores leads and their timelines. Construct it with the
// *dbtx.DB of the Postgres adapter so that it joins the transactions of the
// other repositories.
type LeadRepository struct {
	*dbtx.DB
}

func NewLeadRepository(db *dbtx.DB) *LeadRepository {
	return &LeadRepository{DB: db}
}

func (r *LeadRepository) db(ctx context.Context) postgres.Querier {
	return postgres.New(r.DBTx(ctx))
}

// RunInTx narrows dbtx's variadic method to the usecase.Transactor port.
func (r *LeadRepository) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	return r.DB.RunInTx(ctx, fn)
}

func (r *LeadRepository) CreateLead(ctx context.Context, l domain.Lead) (*domain.Lead, error) {
	row, err := r.db(ctx).CreateLead(ctx, postgres.CreateLeadParams{
		OwnerID:    l.OwnerID,
		FormID:     sql.NullInt64{Int64: l.FormID, Valid: l.FormID > 0},
		Name:       l.Name,
		Email:      l.Email,
		Company:    l.Company,
		Title:      l.Title,
		Phone:      l.Phone,
		Website:    l.Website,
		Source:     string(l.Source),
		Campaign:   l.Campaign,
		Service:    l.Service,
		Message:    l.Message,
		Status:     string(l.Status),
		Value:      l.Value,
		Score:      l.Score,
		FollowUpOn: nullTime(l.FollowUpOn),
	})
	return leadResult(row, err)
}

func (r *LeadRepository) ImportLeads(ctx context.Context, ownerID int64, leads []domain.Lead) ([]int64, error) {
	p := postgres.ImportLeadsParams{OwnerID: ownerID}
	for _, l := range leads {
		p.Names = append(p.Names, l.Name)
		p.Emails = append(p.Emails, l.Email)
		p.Companies = append(p.Companies, l.Company)
		p.Titles = append(p.Titles, l.Title)
		p.Phones = append(p.Phones, l.Phone)
		p.Websites = append(p.Websites, l.Website)
		p.Sources = append(p.Sources, string(l.Source))
		p.Campaigns = append(p.Campaigns, l.Campaign)
		p.Services = append(p.Services, l.Service)
		p.Messages = append(p.Messages, l.Message)
		p.LeadValues = append(p.LeadValues, l.Value)
		p.Scores = append(p.Scores, l.Score)
	}
	ids, err := r.db(ctx).ImportLeads(ctx, p)
	if err != nil {
		return nil, mapLeadError(err)
	}
	return ids, nil
}

func (r *LeadRepository) GetLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	return leadResult(r.db(ctx).GetLead(ctx, postgres.GetLeadParams{ID: id, OwnerID: ownerID}))
}

func (r *LeadRepository) LockLead(ctx context.Context, ownerID, id int64) (*domain.Lead, error) {
	return leadResult(r.db(ctx).LockLead(ctx, postgres.LockLeadParams{ID: id, OwnerID: ownerID}))
}

func (r *LeadRepository) LockLeadByEmail(ctx context.Context, ownerID int64, email string) (*domain.Lead, error) {
	return leadResult(r.db(ctx).LockLeadByEmail(ctx, postgres.LockLeadByEmailParams{OwnerID: ownerID, Email: email}))
}

// likeEscaper makes a search term match literally inside a LIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *LeadRepository) ListLeads(ctx context.Context, ownerID int64, f domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error) {
	var pattern string
	if f.Query != "" {
		pattern = "%" + likeEscaper.Replace(f.Query) + "%"
	}
	rows, err := r.db(ctx).ListLeads(ctx, postgres.ListLeadsParams{
		OwnerID:  ownerID,
		Status:   string(f.Status),
		Source:   string(f.Source),
		FormID:   f.FormID,
		DueBy:    nullTime(f.DueBy),
		Pattern:  pattern,
		Sort:     string(f.Sort),
		AfterKey: after.Key,
		AfterID:  after.ID,
		PageSize: limit,
	})
	if err != nil {
		return nil, err
	}
	leads := make([]domain.Lead, len(rows))
	for i, row := range rows {
		leads[i] = *toLead(row)
	}
	return leads, nil
}

func (r *LeadRepository) UpdateLead(ctx context.Context, l domain.Lead) (*domain.Lead, error) {
	row, err := r.db(ctx).UpdateLead(ctx, postgres.UpdateLeadParams{
		ID:              l.ID,
		OwnerID:         l.OwnerID,
		Name:            l.Name,
		Email:           l.Email,
		Company:         l.Company,
		Title:           l.Title,
		Phone:           l.Phone,
		Website:         l.Website,
		Source:          string(l.Source),
		Campaign:        l.Campaign,
		Service:         l.Service,
		Message:         l.Message,
		Status:          string(l.Status),
		Value:           l.Value,
		Score:           l.Score,
		FollowUpOn:      nullTime(l.FollowUpOn),
		LastContactedAt: nullTime(l.LastContactedAt),
	})
	return leadResult(row, err)
}

func (r *LeadRepository) DeleteLead(ctx context.Context, ownerID, id int64) error {
	n, err := r.db(ctx).DeleteLead(ctx, postgres.DeleteLeadParams{ID: id, OwnerID: ownerID})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrLeadNotFound
	}
	return nil
}

func (r *LeadRepository) CreateLeadEvent(ctx context.Context, ownerID, leadID int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error) {
	e, err := r.db(ctx).CreateLeadEvent(ctx, postgres.CreateLeadEventParams{
		LeadID:  leadID,
		OwnerID: ownerID,
		Kind:    string(kind),
		Body:    body,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrLeadNotFound
	}
	if err != nil {
		return nil, mapLeadError(err)
	}
	return toLeadEvent(e), nil
}

func (r *LeadRepository) CreateLeadEvents(ctx context.Context, ownerID int64, leadIDs []int64, kind domain.LeadEventKind, body string) error {
	return mapLeadError(r.db(ctx).CreateLeadEvents(ctx, postgres.CreateLeadEventsParams{
		OwnerID: ownerID,
		LeadIds: leadIDs,
		Kind:    string(kind),
		Body:    body,
	}))
}

func (r *LeadRepository) ListLeadEvents(ctx context.Context, ownerID, leadID, beforeID int64, limit int32) ([]domain.LeadEvent, error) {
	rows, err := r.db(ctx).ListLeadEvents(ctx, postgres.ListLeadEventsParams{
		OwnerID:  ownerID,
		LeadID:   leadID,
		BeforeID: beforeID,
		PageSize: limit,
	})
	if err != nil {
		return nil, err
	}
	events := make([]domain.LeadEvent, len(rows))
	for i, e := range rows {
		events[i] = *toLeadEvent(e)
	}
	return events, nil
}

func (r *LeadRepository) LeadStats(ctx context.Context, ownerID int64, tz string, today, since time.Time) (*domain.LeadStats, error) {
	q := r.db(ctx)
	statuses, err := q.LeadStatusStats(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	sources, err := q.LeadSourceStats(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	days, err := q.LeadDailyStats(ctx, postgres.LeadDailyStatsParams{OwnerID: ownerID, Tz: tz, Since: since})
	if err != nil {
		return nil, err
	}
	queue, err := q.LeadQueueStats(ctx, postgres.LeadQueueStatsParams{OwnerID: ownerID, Today: today})
	if err != nil {
		return nil, err
	}

	stats := &domain.LeadStats{Due: queue.Due, Overdue: queue.Overdue}
	for _, s := range statuses {
		stats.Statuses = append(stats.Statuses, domain.LeadStatusCount{Status: domain.LeadStatus(s.Status), Leads: s.Leads, Value: s.Value})
	}
	for _, s := range sources {
		stats.Sources = append(stats.Sources, domain.LeadSourceCount{Source: domain.LeadSource(s.Source), Leads: s.Leads, Won: s.Won})
	}
	for _, d := range days {
		stats.Days = append(stats.Days, domain.LeadDayCount{Day: d.Day, Leads: d.Leads})
	}
	return stats, nil
}

func leadResult(row *postgres.AppLead, err error) (*domain.Lead, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrLeadNotFound
	}
	if err != nil {
		return nil, mapLeadError(err)
	}
	return toLead(row), nil
}

// mapLeadError translates constraint violations into domain errors. The domain
// validates first, so the check violations are only a backstop. The only
// foreign key a caller can violate is the owner's, when the user was deleted
// after their token was issued.
func mapLeadError(err error) error {
	switch {
	case IsUniqueViolation(err):
		// leads_owner_id_lower_email_key
		return domain.ErrLeadExists
	case IsForeignKeyViolation(err):
		if ConstraintName(err) == "leads_owner_id_fkey" {
			return domain.ErrUserNotFound
		}
	case IsCheckViolation(err):
		switch ConstraintName(err) {
		case "leads_name_length_check":
			return domain.ErrInvalidLeadName
		case "leads_text_length_check", "leads_service_length_check":
			return domain.ErrInvalidLeadText
		case "leads_status_check":
			return domain.ErrInvalidLeadStatus
		case "leads_source_check":
			return domain.ErrInvalidLeadSource
		case "leads_value_range_check":
			return domain.ErrInvalidLeadValue
		case "lead_events_kind_check":
			return domain.ErrInvalidLeadEventKind
		case "lead_events_body_length_check":
			return domain.ErrInvalidLeadEventBody
		}
	}
	return err
}

func toLead(l *postgres.AppLead) *domain.Lead {
	return &domain.Lead{
		ID:              l.ID,
		OwnerID:         l.OwnerID,
		FormID:          l.FormID.Int64,
		Name:            l.Name,
		Email:           l.Email,
		Company:         l.Company,
		Title:           l.Title,
		Phone:           l.Phone,
		Website:         l.Website,
		Source:          domain.LeadSource(l.Source),
		Campaign:        l.Campaign,
		Service:         l.Service,
		Message:         l.Message,
		Status:          domain.LeadStatus(l.Status),
		Value:           l.Value,
		Score:           l.Score,
		FollowUpOn:      timePtr(l.FollowUpOn),
		LastContactedAt: timePtr(l.LastContactedAt),
		CreatedAt:       l.CreatedAt,
		UpdatedAt:       l.UpdatedAt,
	}
}

func toLeadEvent(e *postgres.AppLeadEvent) *domain.LeadEvent {
	return &domain.LeadEvent{
		ID:        e.ID,
		LeadID:    e.LeadID,
		Kind:      domain.LeadEventKind(e.Kind),
		Body:      e.Body,
		CreatedAt: e.CreatedAt,
	}
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func timePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
