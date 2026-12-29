package storage_test

import (
	_ "github.com/lib/pq"

	"os"
	"testing"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	"github.com/alextanhongpin/go-lead/db"
	"github.com/alextanhongpin/go-lead/storage"
	"github.com/go-openapi/testify/assert"
)

func TestMain(m *testing.M) {
	stop := dbtest.Init(dbtest.Options{
		Image: "postgres:18.7-alpine3.24",
		Hook:  db.Migrate,
	})
	code := m.Run()
	_ = stop()
	os.Exit(code)
}

func TestSum(t *testing.T) {
	db := dbtest.DB(t)

	repo := storage.NewPostgres(db)
	sum, err := repo.Sum(t.Context())

	is := assert.New(t)
	is.Nil(err)
	is.Equal(int32(2), sum)
}
