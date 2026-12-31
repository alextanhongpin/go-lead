package db

import (
	"database/sql"
	"net/url"
	"os/exec"
	"strings"
	"testing"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	_ "github.com/lib/pq"
)

// TestSchemaMatchesMigrations fails when scripts/schema.sql is out of date. It
// loads the snapshot into one database and the migrations into another, and
// compares pg_dump's output for both, so the version of pg_dump that wrote the
// snapshot does not matter.
func TestSchemaMatchesMigrations(t *testing.T) {
	pg := dbtest.New(t, dbtest.Options{
		Image: "postgres:18.7-alpine3.24",
		Hook:  Migrate,
	})
	migrated, err := url.Parse(pg.DSN())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pg.DB(t).ExecContext(t.Context(), "CREATE DATABASE snapshot"); err != nil {
		t.Fatal(err)
	}
	snapshot := *migrated
	snapshot.Path = "/snapshot"
	loadSnapshot(t, snapshot.String())

	want, got := dump(t, migrated), dump(t, &snapshot)
	if want == got {
		return
	}
	t.Error("db/scripts/schema.sql does not match db/migrations: run `make migrate schema` and commit the result")
	report(t, "only in the migrations", want, got)
	report(t, "only in schema.sql", got, want)
}

func loadSnapshot(t *testing.T, dsn string) {
	t.Helper()
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	// \restrict and \unrestrict are psql commands, not SQL.
	var b strings.Builder
	for line := range strings.Lines(Schema) {
		if !strings.HasPrefix(line, `\`) {
			b.WriteString(line)
		}
	}
	if _, err := conn.ExecContext(t.Context(), b.String()); err != nil {
		t.Fatalf("load scripts/schema.sql: %v", err)
	}
}

// dump returns the schema and the applied migration versions of the database
// at dsn. It runs pg_dump in the server's own container, so the host needs no
// PostgreSQL client.
func dump(t *testing.T, dsn *url.URL) string {
	t.Helper()
	docker := func(args ...string) string {
		t.Helper()
		var stderr strings.Builder
		cmd := exec.CommandContext(t.Context(), "docker", args...)
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("docker %s: %v: %s", args[0], err, stderr.String())
		}
		return string(out)
	}
	container := strings.TrimSpace(docker("ps", "--quiet", "--filter", "publish="+dsn.Port()))
	if container == "" {
		t.Fatalf("no container publishes port %s", dsn.Port())
	}
	name, user := strings.TrimPrefix(dsn.Path, "/"), dsn.User.Username()
	return docker("exec", container, "pg_dump", "--username", user, "--schema-only",
		"--no-owner", "--no-privileges", "--restrict-key=test", name) +
		docker("exec", container, "psql", "--username", user, "--dbname", name, "--no-align", "--tuples-only",
			"--command", "SELECT 'migration ' || version FROM public.schema_migrations ORDER BY version")
}

// report logs the lines of a that are not in b.
func report(t *testing.T, title, a, b string) {
	t.Helper()
	in := map[string]bool{}
	for line := range strings.Lines(b) {
		in[line] = true
	}
	for line := range strings.Lines(a) {
		if !in[line] {
			t.Logf("%s: %s", title, strings.TrimSpace(line))
		}
	}
}
