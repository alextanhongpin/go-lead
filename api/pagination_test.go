package api_test

import (
	"testing"

	"github.com/alextanhongpin/go-lead/api"
	"github.com/go-openapi/testify/assert"
)

func TestPaginationPageRequest(t *testing.T) {
	is := assert.New(t)

	pageSize, afterID, fetch, err := api.PageRequest(api.DefaultListLimit, "")
	is.NoError(err)
	is.Equal(api.DefaultListLimit, pageSize)
	is.Equal(int64(0), afterID)
	is.Equal(int32(api.DefaultListLimit+1), fetch)

	pageSize, afterID, fetch, err = api.PageRequest(10, "")
	is.NoError(err)
	is.Equal(10, pageSize)
	is.Equal(int64(0), afterID)
	is.Equal(int32(11), fetch)

	_, _, _, err = api.PageRequest(0, "")
	is.ErrorIs(err, api.ErrInvalidLimit)
	_, _, _, err = api.PageRequest(-1, "")
	is.ErrorIs(err, api.ErrInvalidLimit)
	_, _, _, err = api.PageRequest(101, "")
	is.ErrorIs(err, api.ErrInvalidLimit)

	_, _, _, err = api.PageRequest(10, "not-base64!")
	is.ErrorIs(err, api.ErrInvalidCursor)
}

func TestPaginationCursor(t *testing.T) {
	is := assert.New(t)

	cursor := api.EncodeCursor(42)
	id, err := api.DecodeCursor(cursor)
	is.NoError(err)
	is.Equal(int64(42), id)

	id, err = api.DecodeCursor("")
	is.NoError(err)
	is.Equal(int64(0), id)

	_, err = api.DecodeCursor("invalid-base64")
	is.ErrorIs(err, api.ErrInvalidCursor)
}

func TestPaginationNextPage(t *testing.T) {
	is := assert.New(t)

	items := []int64{1, 2, 3}
	page, next := api.NextPage(items, 2, func(v int64) int64 { return v })
	is.Equal([]int64{1, 2}, page)
	is.NotEmpty(next)

	page, next = api.NextPage(items, 3, func(v int64) int64 { return v })
	is.Equal([]int64{1, 2, 3}, page)
	is.Empty(next)
}
