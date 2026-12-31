package storage_test

import (
	_ "github.com/lib/pq"

	"os"
	"testing"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	"github.com/alextanhongpin/go-lead/db"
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
