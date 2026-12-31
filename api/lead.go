package api

import (
	"context"
	"encoding/csv"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alextanhongpin/core/http/response"
	"github.com/alextanhongpin/errors/cause"
	"github.com/alextanhongpin/go-lead/api/gen/apiclientmodel"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// exportPageSize is how many leads an export reads per query.
const exportPageSize = 500

// LeadUsecase is what the lead handlers need; *usecase.LeadUsecase and
// *usecasemock.LeadUsecase both satisfy it.
type LeadUsecase interface {
	Create(ctx context.Context, ownerID int64, req usecase.CreateLeadRequest) (*domain.Lead, error)
	Import(ctx context.Context, ownerID int64, rows []usecase.CreateLeadRequest) (*usecase.ImportResult, error)
	Get(ctx context.Context, ownerID, id int64) (*domain.Lead, error)
	List(ctx context.Context, ownerID int64, filter domain.LeadFilter, after domain.LeadCursor, limit int32) ([]domain.Lead, error)
	Update(ctx context.Context, ownerID, id int64, req usecase.UpdateLeadRequest) (*domain.Lead, error)
	Delete(ctx context.Context, ownerID, id int64) error
	LogEvent(ctx context.Context, ownerID, id int64, kind domain.LeadEventKind, body string) (*domain.LeadEvent, error)
	ListEvents(ctx context.Context, ownerID, id, beforeID int64, limit int32) ([]domain.LeadEvent, error)
	Stats(ctx context.Context, ownerID int64, tz string) (*domain.LeadStats, error)
}

type LeadHandler struct {
	ownerHandler
	leads LeadUsecase
}

func NewLeadHandler(leads LeadUsecase, logger *slog.Logger) *LeadHandler {
	return &LeadHandler{ownerHandler: newOwnerHandler(logger), leads: leads}
}

// Register mounts the lead and stats routes. All of them need a token.
func (h *LeadHandler) Register(mux *http.ServeMux, requireAuth Middleware) {
	mux.Handle("GET /leads", requireAuth(h.owned(h.listLeads)))
	mux.Handle("POST /leads", requireAuth(h.owned(h.createLead)))
	mux.Handle("POST /leads/import", requireAuth(h.owned(h.importLeads)))
	mux.Handle("GET /leads/export", requireAuth(h.owned(h.exportLeads)))
	mux.Handle("GET /leads/{id}", requireAuth(h.owned(h.getLead)))
	mux.Handle("PATCH /leads/{id}", requireAuth(h.owned(h.updateLead)))
	mux.Handle("DELETE /leads/{id}", requireAuth(h.owned(h.deleteLead)))
	mux.Handle("GET /leads/{id}/events", requireAuth(h.owned(h.listEvents)))
	mux.Handle("POST /leads/{id}/events", requireAuth(h.owned(h.createEvent)))
	mux.Handle("GET /stats", requireAuth(h.owned(h.getStats)))
}

func (h *LeadHandler) listLeads(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	filter, err := leadFilter(r)
	if err != nil {
		return err
	}
	limit, err := queryInt(r, "limit", DefaultListLimit)
	if err != nil {
		return ErrInvalidQuery
	}
	pageSize, _, fetch, err := PageRequest(limit, "")
	if err != nil {
		return err
	}
	after, err := decodeLeadCursor(r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}

	leads, err := h.leads.List(r.Context(), ownerID, filter, after, fetch)
	if err != nil {
		return err
	}
	out := &apiclientmodel.LeadList{}
	if len(leads) > pageSize {
		leads = leads[:pageSize]
		last := leads[pageSize-1]
		out.NextCursor = encodeLeadCursor(domain.LeadCursor{Key: filter.Sort.Key(last), ID: last.ID})
	}
	out.Data = make([]apiclientmodel.Lead, len(leads))
	for i := range leads {
		out.Data[i] = toClientLead(&leads[i])
	}
	response.JSON(w, out, http.StatusOK)
	return nil
}

func (h *LeadHandler) createLead(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	var body apiclientmodel.CreateLeadRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	req, err := newCreateLeadRequest(body)
	if err != nil {
		return err
	}
	lead, err := h.leads.Create(r.Context(), ownerID, req)
	if err != nil {
		return err
	}
	writeLead(w, lead, http.StatusCreated)
	return nil
}

func (h *LeadHandler) importLeads(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	var body apiclientmodel.ImportLeadsRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	rows := make([]usecase.CreateLeadRequest, len(body.Leads))
	for i, l := range body.Leads {
		row, err := newCreateLeadRequest(l)
		if err != nil {
			return err
		}
		rows[i] = row
	}
	res, err := h.leads.Import(r.Context(), ownerID, rows)
	if err != nil {
		return err
	}

	out := &apiclientmodel.ImportResult{
		Created:    int64(res.Created),
		Duplicates: int64(res.Duplicates),
		Invalid:    make([]apiclientmodel.InvalidRow, len(res.Invalid)),
	}
	for i, inv := range res.Invalid {
		row := apiclientmodel.InvalidRow{Row: int64(inv.Row), Message: "Row is invalid"}
		if c := (*cause.Error)(nil); errors.As(inv.Err, &c) {
			row.Code, row.Message = c.Name, c.Message
		}
		out.Invalid[i] = row
	}
	response.JSON(w, data[*apiclientmodel.ImportResult]{Data: out}, http.StatusOK)
	return nil
}

var exportHeader = []string{
	"name", "email", "company", "title", "phone", "website", "status", "score", "value",
	"source", "campaign", "service", "follow_up_on", "last_contacted_at", "created_at", "message",
}

// exportLeads streams every lead that matches the filters.
func (h *LeadHandler) exportLeads(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	filter, err := leadFilter(r)
	if err != nil {
		return err
	}
	// Read the first page before writing anything, so that an error in the
	// filters is still a normal error response.
	leads, err := h.leads.List(r.Context(), ownerID, filter, domain.FirstLead, exportPageSize)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="leads.csv"`)
	out := csv.NewWriter(w)
	_ = out.Write(exportHeader)
	for {
		for i := range leads {
			_ = out.Write(exportRow(&leads[i]))
		}
		out.Flush()
		if out.Error() != nil || len(leads) < exportPageSize {
			return nil
		}
		last := leads[len(leads)-1]
		leads, err = h.leads.List(r.Context(), ownerID, filter, domain.LeadCursor{Key: filter.Sort.Key(last), ID: last.ID}, exportPageSize)
		if err != nil {
			// The status is already sent. Break the connection, so the client
			// does not take a truncated file for a complete one.
			slog.ErrorContext(r.Context(), "lead export aborted", "error", err, "request_id", RequestID(r.Context()))
			panic(http.ErrAbortHandler)
		}
	}
}

func (h *LeadHandler) getLead(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	lead, err := h.leads.Get(r.Context(), ownerID, id)
	if err != nil {
		return err
	}
	writeLead(w, lead, http.StatusOK)
	return nil
}

func (h *LeadHandler) updateLead(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var body apiclientmodel.UpdateLeadRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	req := usecase.UpdateLeadRequest{
		Name:     body.Name,
		Email:    body.Email,
		Company:  body.Company,
		Title:    body.Title,
		Phone:    body.Phone,
		Website:  body.Website,
		Source:   (*domain.LeadSource)(body.Source),
		Campaign: body.Campaign,
		Service:  body.Service,
		Message:  body.Message,
		Status:   (*domain.LeadStatus)(body.Status),
		Value:    body.Value,
	}
	if body.FollowUpOn != nil {
		date, err := parseDate(*body.FollowUpOn)
		if err != nil {
			return err
		}
		req.FollowUpOn = &date
	}
	lead, err := h.leads.Update(r.Context(), ownerID, id, req)
	if err != nil {
		return err
	}
	writeLead(w, lead, http.StatusOK)
	return nil
}

func (h *LeadHandler) deleteLead(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := h.leads.Delete(r.Context(), ownerID, id); err != nil {
		return err
	}
	h.NoContent(w)
	return nil
}

func (h *LeadHandler) listEvents(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	pageSize, beforeID, fetch, err := pageQuery(r)
	if err != nil {
		return err
	}
	events, err := h.leads.ListEvents(r.Context(), ownerID, id, beforeID, fetch)
	if err != nil {
		return err
	}
	page, next := NextPage(events, pageSize, func(e domain.LeadEvent) int64 { return e.ID })
	out := &apiclientmodel.LeadEventList{Data: make([]apiclientmodel.LeadEvent, len(page)), NextCursor: next}
	for i := range page {
		out.Data[i] = toClientLeadEvent(&page[i])
	}
	response.JSON(w, out, http.StatusOK)
	return nil
}

func (h *LeadHandler) createEvent(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var body apiclientmodel.CreateLeadEventRequest
	if err := decode(r, &body); err != nil {
		return err
	}
	event, err := h.leads.LogEvent(r.Context(), ownerID, id, domain.LeadEventKind(body.Kind), deref(body.Body))
	if err != nil {
		return err
	}
	out := toClientLeadEvent(event)
	response.JSON(w, data[*apiclientmodel.LeadEvent]{Data: &out}, http.StatusCreated)
	return nil
}

func (h *LeadHandler) getStats(w http.ResponseWriter, r *http.Request, ownerID int64) error {
	stats, err := h.leads.Stats(r.Context(), ownerID, r.URL.Query().Get("tz"))
	if err != nil {
		return err
	}
	out := &apiclientmodel.LeadStats{
		Statuses: make([]apiclientmodel.LeadStatusCount, len(stats.Statuses)),
		Sources:  make([]apiclientmodel.LeadSourceCount, len(stats.Sources)),
		Days:     make([]apiclientmodel.LeadDayCount, len(stats.Days)),
		Due:      stats.Due,
		Overdue:  stats.Overdue,
	}
	for i, s := range stats.Statuses {
		out.Statuses[i] = apiclientmodel.LeadStatusCount{Status: apiclientmodel.LeadStatusCount_Status(s.Status), Leads: s.Leads, Value: s.Value}
	}
	for i, s := range stats.Sources {
		out.Sources[i] = apiclientmodel.LeadSourceCount{Source: apiclientmodel.LeadSourceCount_Source(s.Source), Leads: s.Leads, Won: s.Won}
	}
	for i, d := range stats.Days {
		out.Days[i] = apiclientmodel.LeadDayCount{Day: d.Day.Format(time.DateOnly), Leads: d.Leads}
	}
	response.JSON(w, data[*apiclientmodel.LeadStats]{Data: out}, http.StatusOK)
	return nil
}

// leadFilter reads the query parameters that the list and the export share.
// The usecase validates the enums.
func leadFilter(r *http.Request) (domain.LeadFilter, error) {
	q := r.URL.Query()
	formID, err := strconv.ParseInt("0"+q.Get("form_id"), 10, 64)
	if err != nil {
		return domain.LeadFilter{}, ErrInvalidQuery
	}
	dueBy, err := parseDate(q.Get("due_by"))
	if err != nil {
		return domain.LeadFilter{}, err
	}
	return domain.LeadFilter{
		Query:  q.Get("q"),
		Status: domain.LeadStatus(q.Get("status")),
		Source: domain.LeadSource(q.Get("source")),
		FormID: formID,
		DueBy:  dueBy,
		Sort:   domain.LeadSort(q.Get("sort")),
	}, nil
}

func newCreateLeadRequest(l apiclientmodel.CreateLeadRequest) (usecase.CreateLeadRequest, error) {
	date, err := parseDate(deref(l.FollowUpOn))
	if err != nil {
		return usecase.CreateLeadRequest{}, err
	}
	return usecase.CreateLeadRequest{
		Name:       deref(l.Name),
		Email:      deref(l.Email),
		Company:    deref(l.Company),
		Title:      deref(l.Title),
		Phone:      deref(l.Phone),
		Website:    deref(l.Website),
		Source:     domain.LeadSource(deref(l.Source)),
		Campaign:   deref(l.Campaign),
		Service:    deref(l.Service),
		Message:    deref(l.Message),
		Status:     domain.LeadStatus(deref(l.Status)),
		Value:      deref(l.Value),
		FollowUpOn: date,
	}, nil
}

// writeLead writes a single lead, with the breakdown of its score.
func writeLead(w http.ResponseWriter, l *domain.Lead, status int) {
	out := toClientLead(l)
	for _, s := range domain.ScoreSignals(*l) {
		out.Signals = append(out.Signals, apiclientmodel.ScoreSignal{Label: s.Label, Points: s.Points, Met: s.Met})
	}
	response.JSON(w, data[*apiclientmodel.Lead]{Data: &out}, status)
}

func toClientLead(l *domain.Lead) apiclientmodel.Lead {
	return apiclientmodel.Lead{
		ID:              l.ID,
		FormID:          l.FormID,
		Name:            l.Name,
		Email:           l.Email,
		Company:         l.Company,
		Title:           l.Title,
		Phone:           l.Phone,
		Website:         l.Website,
		Source:          apiclientmodel.Lead_Source(l.Source),
		Campaign:        l.Campaign,
		Service:         l.Service,
		Message:         l.Message,
		Status:          apiclientmodel.Lead_Status(l.Status),
		Value:           l.Value,
		Score:           l.Score,
		FollowUpOn:      formatDate(l.FollowUpOn),
		LastContactedAt: l.LastContactedAt,
		CreatedAt:       l.CreatedAt,
		UpdatedAt:       l.UpdatedAt,
	}
}

func toClientLeadEvent(e *domain.LeadEvent) apiclientmodel.LeadEvent {
	return apiclientmodel.LeadEvent{
		ID:        e.ID,
		Kind:      apiclientmodel.LeadEvent_Kind(e.Kind),
		Body:      e.Body,
		CreatedAt: e.CreatedAt,
	}
}

func exportRow(l *domain.Lead) []string {
	var contacted string
	if l.LastContactedAt != nil {
		contacted = l.LastContactedAt.UTC().Format(time.RFC3339)
	}
	row := []string{
		l.Name, l.Email, l.Company, l.Title, l.Phone, l.Website, string(l.Status),
		strconv.Itoa(int(l.Score)), strconv.FormatInt(l.Value, 10), string(l.Source), l.Campaign, l.Service,
		formatDate(l.FollowUpOn), contacted, l.CreatedAt.UTC().Format(time.RFC3339), l.Message,
	}
	for i, cell := range row {
		row[i] = safeCell(cell)
	}
	return row
}

var phoneCell = regexp.MustCompile(`^\+[0-9 ().-]+$`)

// safeCell stops a spreadsheet from running a cell as a formula. The text comes
// from strangers who filled in a form. An international phone number starts
// with + but cannot do harm, so it is left alone.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) && !phoneCell.MatchString(s) {
		return "'" + s
	}
	return s
}
