package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/alextanhongpin/errors/cause"
	"github.com/alextanhongpin/errors/codes"
)

var (
	ErrInvalidJSON     = cause.New(codes.BadRequest, "request/invalid_json", "Request body must be valid JSON")
	ErrMissingField    = cause.New(codes.BadRequest, "request/missing_field", "Request body is missing a required field")
	ErrInvalidID       = cause.New(codes.BadRequest, "request/invalid_id", "Path parameter id must be an integer")
	ErrInvalidDate     = cause.New(codes.BadRequest, "request/invalid_date", "Date must be formatted as YYYY-MM-DD")
	ErrTooManyRequests = cause.New(codes.TooManyRequests, "request/too_many", "Too many attempts. Wait a few minutes and try again.")
	ErrInvalidQuery    = cause.New(codes.BadRequest, "request/invalid_query", "Query parameter is invalid")
)

// data is the single-resource response envelope: {"data": ...}.
type data[T any] struct {
	Data T `json:"data"`
}

// pathID parses the {id} path value as a base-10 int64.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, ErrInvalidID
	}
	return id, nil
}

// queryInt returns fallback when the parameter is absent or empty.
func queryInt(r *http.Request, name string, fallback int) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

// parseDate reads a YYYY-MM-DD date as midnight UTC. Empty is nil.
func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil, ErrInvalidDate
	}
	return &t, nil
}

// formatDate is the reverse of parseDate.
func formatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.DateOnly)
}
