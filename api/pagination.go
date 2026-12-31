package api

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/alextanhongpin/errors/cause"
	"github.com/alextanhongpin/errors/codes"
	"github.com/alextanhongpin/go-lead/domain"
)

const (
	DefaultListLimit = 20
	MaxListLimit     = 100
)

var (
	ErrInvalidLimit  = cause.New(codes.BadRequest, "request/invalid_limit", "Limit must be between 1 and 100")
	ErrInvalidCursor = cause.New(codes.BadRequest, "request/invalid_cursor", "Cursor is invalid")
)

// EncodeCursor makes an opaque cursor from the last id of a page. Clients
// must treat it as opaque; it is base64url (unpadded) of the decimal id.
func EncodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString(strconv.AppendInt(nil, id, 10))
}

// DecodeCursor returns the id to list after; an empty cursor means 0.
func DecodeCursor(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, ErrInvalidCursor
	}
	id, err := strconv.ParseInt(string(b), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidCursor
	}
	return id, nil
}

// PageRequest validates limit and cursor for a list endpoint. The caller
// passes DefaultListLimit when the client sent no limit. The returned fetch is
// limit+1: list queries ask for one extra row to learn whether another page
// exists (see NextPage).
func PageRequest(limit int, cursor string) (pageSize int, afterID int64, fetch int32, err error) {
	if limit < 1 || limit > MaxListLimit {
		return 0, 0, 0, ErrInvalidLimit
	}
	afterID, err = DecodeCursor(cursor)
	if err != nil {
		return 0, 0, 0, err
	}
	return limit, afterID, int32(limit + 1), nil
}

// NextPage trims items, fetched with PageRequest's fetch size, to pageSize
// and returns the cursor for the following page, or "" when items was the
// last page. id returns an item's keyset id.
func NextPage[T any](items []T, pageSize int, id func(T) int64) ([]T, string) {
	if len(items) <= pageSize {
		return items, ""
	}
	items = items[:pageSize]
	return items, EncodeCursor(id(items[pageSize-1]))
}

// pageQuery is PageRequest on the limit and cursor query parameters.
func pageQuery(r *http.Request) (pageSize int, afterID int64, fetch int32, err error) {
	limit, err := queryInt(r, "limit", DefaultListLimit)
	if err != nil {
		return 0, 0, 0, ErrInvalidQuery
	}
	return PageRequest(limit, r.URL.Query().Get("cursor"))
}

// encodeLeadCursor is EncodeCursor for a list that is sorted by a key first.
func encodeLeadCursor(c domain.LeadCursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(int(c.Key)) + ":" + strconv.FormatInt(c.ID, 10)))
}

// decodeLeadCursor returns the first page's cursor for an empty string.
func decodeLeadCursor(cursor string) (domain.LeadCursor, error) {
	if cursor == "" {
		return domain.FirstLead, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return domain.LeadCursor{}, ErrInvalidCursor
	}
	k, i, ok := strings.Cut(string(b), ":")
	key, kerr := strconv.ParseInt(k, 10, 32)
	id, ierr := strconv.ParseInt(i, 10, 64)
	if !ok || kerr != nil || ierr != nil || id <= 0 {
		return domain.LeadCursor{}, ErrInvalidCursor
	}
	return domain.LeadCursor{Key: int32(key), ID: id}, nil
}
