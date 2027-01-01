package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/db"
	"golang.org/x/crypto/bcrypt"
)

// TestEndToEnd drives the server's real handler over HTTP against PostgreSQL,
// so it covers the wiring in newHandler that the per-layer tests replace with
// mocks.
func TestEndToEnd(t *testing.T) {
	pg := dbtest.New(t, dbtest.Options{
		Image: "postgres:18.7-alpine3.24",
		Hook:  db.Migrate,
	})
	secret := []byte("end-to-end-test-secret-of-32-bytes-or-more")
	issuer, err := adapter.NewJWTIssuer(secret, adapter.DefaultTokenTTL)
	if err != nil {
		t.Fatal(err)
	}
	hasher, err := adapter.NewPasswordHasher(bcrypt.MinCost, adapter.DefaultHashConcurrency)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := newHandler(pg.DB(t), secret, issuer, hasher, api.NewRateLimiter(0), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	// call sends a request, checks the status and decodes a JSON body into out.
	call := func(method, path, token, body string, wantStatus int, out any) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s: got status %d, want %d: %s", method, path, resp.StatusCode, wantStatus, b)
		}
		if resp.Header.Get("X-Request-Id") == "" {
			t.Errorf("%s %s: no X-Request-Id header", method, path)
		}
		if out != nil {
			if err := json.Unmarshal(b, out); err != nil {
				t.Fatalf("%s %s: %v: %s", method, path, err, b)
			}
		}
	}

	type (
		user struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Email    string `json:"email"`
		}
		token struct {
			AccessToken string `json:"access_token"`
		}
		lead struct {
			ID         int64  `json:"id"`
			FormID     int64  `json:"form_id"`
			Name       string `json:"name"`
			Company    string `json:"company"`
			Status     string `json:"status"`
			Score      int    `json:"score"`
			FollowUpOn string `json:"follow_up_on"`
		}
		form struct {
			ID          int64  `json:"id"`
			Slug        string `json:"slug"`
			Views       int    `json:"views"`
			Submissions int    `json:"submissions"`
		}
	)
	var signup struct {
		Data struct {
			User  user  `json:"user"`
			Token token `json:"token"`
		} `json:"data"`
	}
	var login struct {
		Data token `json:"data"`
	}
	var me struct {
		Data user `json:"data"`
	}
	var created struct {
		Data form `json:"data"`
	}
	var got struct {
		Data lead `json:"data"`
	}
	var leads struct {
		Data []lead `json:"data"`
	}
	var forms struct {
		Data []form `json:"data"`
	}
	var events struct {
		Data []struct {
			Kind string `json:"kind"`
		} `json:"data"`
	}

	call("GET", "/healthz", "", "", http.StatusOK, nil)
	call("GET", "/docs/openapi.json", "", "", http.StatusOK, nil)

	// Sign up as the owner, then log in with the email in another case.
	call("POST", "/api/auth/signup", "", `{"username":"Owner","email":"Owner@example.com","password":"owner-password"}`, http.StatusCreated, &signup)
	call("POST", "/api/auth/login", "", `{"email":"owner@EXAMPLE.com","password":"owner-password"}`, http.StatusOK, &login)
	call("POST", "/api/auth/login", "", `{"email":"owner@example.com","password":"wrong-password"}`, http.StatusUnauthorized, nil)
	ownerID, owner := signup.Data.User.ID, login.Data.AccessToken

	call("GET", "/api/me", "", "", http.StatusUnauthorized, nil)
	call("GET", "/api/me", owner, "", http.StatusOK, &me)
	if want := (user{ID: ownerID, Username: "Owner", Email: "owner@example.com"}); me.Data != want {
		t.Errorf("GET /me: got %+v, want %+v", me.Data, want)
	}

	call("POST", "/api/auth/signup", "", `{"username":"other","email":"other@example.com","password":"other-password"}`, http.StatusCreated, &signup)
	other := signup.Data.Token.AccessToken

	// Only the owner manages a form; anyone can submit it.
	const newForm = `{"name":"Contact","headline":"Hello","ask_company":true,"ask_title":false,"ask_phone":false,"ask_message":true,"active":true,"services":["Design"]}`
	call("POST", "/api/forms", "", newForm, http.StatusUnauthorized, nil)
	call("POST", "/api/forms", owner, newForm, http.StatusCreated, &created)
	public := "/api/public/forms/" + created.Data.Slug
	call("GET", public, "", "", http.StatusOK, nil)
	call("POST", public+"/submissions", "", `{"name":"Ada","email":"ada@northwind.example","title":"ignored","service":"Design"}`, http.StatusNoContent, nil)
	// The same person again is the same lead, with a gap filled in.
	call("POST", public+"/submissions", "", `{"name":"Mallory","email":"ADA@northwind.example","company":"Northwind","service":"Design"}`, http.StatusNoContent, nil)
	call("POST", public+"/submissions", "", `{"email":"bo@northwind.example","service":"Plumbing"}`, http.StatusBadRequest, nil)
	call("GET", "/api/leads?q=design", owner, "", http.StatusOK, &leads)
	if len(leads.Data) != 1 {
		t.Errorf("search by service: got %+v, want one lead", leads.Data)
	}

	call("GET", "/api/leads", owner, "", http.StatusOK, &leads)
	if len(leads.Data) != 1 {
		t.Fatalf("GET /leads: got %+v, want one lead", leads.Data)
	}
	want := lead{ID: leads.Data[0].ID, FormID: created.Data.ID, Name: "Ada", Company: "Northwind", Status: "new", Score: 55}
	if leads.Data[0] != want {
		t.Errorf("GET /leads: got %+v, want %+v", leads.Data[0], want)
	}
	call("GET", "/api/forms", owner, "", http.StatusOK, &forms)
	if f := forms.Data[0]; f.Views != 1 || f.Submissions != 2 {
		t.Errorf("GET /forms: got %+v, want 1 view and 2 submissions", f)
	}

	// Work the lead. Another user gets 404 throughout.
	path := fmt.Sprintf("/api/leads/%d", want.ID)
	call("GET", path, other, "", http.StatusNotFound, nil)
	call("PATCH", path, other, `{"status":"lost"}`, http.StatusNotFound, nil)
	call("POST", path+"/events", other, `{"kind":"call"}`, http.StatusNotFound, nil)
	call("POST", path+"/events", owner, `{"kind":"call","body":"Voicemail"}`, http.StatusCreated, nil)
	call("PATCH", path, owner, `{"follow_up_on":"2026-01-05"}`, http.StatusOK, &got)
	if got.Data.Status != "contacted" || got.Data.FollowUpOn != "2026-01-05" {
		t.Errorf("PATCH %s: got %+v, want contacted with a follow-up", path, got.Data)
	}
	call("GET", path+"/events", owner, "", http.StatusOK, &events)
	if len(events.Data) != 4 || events.Data[0].Kind != "status" {
		t.Errorf("GET %s/events: got %+v, want status, call and two submissions", path, events.Data)
	}
	call("GET", "/api/leads?due_by=2026-01-05&sort=due", owner, "", http.StatusOK, &leads)
	if len(leads.Data) != 1 {
		t.Errorf("due leads: got %+v, want one", leads.Data)
	}
	call("POST", "/api/leads", owner, `{"email":"ada@northwind.example"}`, http.StatusConflict, nil)
	call("POST", "/api/leads/import", owner, `{"leads":[{"name":"Bo"},{"email":"ada@northwind.example"},{"email":"bad"}]}`, http.StatusOK, nil)
	call("GET", "/api/leads/export", owner, "", http.StatusOK, nil)
	call("GET", "/api/stats?tz=Asia/Singapore", owner, "", http.StatusOK, nil)
	call("GET", "/api/leads", other, "", http.StatusOK, &leads)
	if len(leads.Data) != 0 {
		t.Errorf("GET /leads as another user: got %+v", leads.Data)
	}

	// A visitor who keeps sending is stopped, whatever they send; the owner is not.
	spam := 0
	for spam < 20 {
		resp, err := srv.Client().Post(srv.URL+public+"/submissions", "application/json", strings.NewReader(`{"email":"bad"}`))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			if resp.Header.Get("Retry-After") == "" {
				t.Error("429 without Retry-After")
			}
			break
		}
		spam++
	}
	if spam == 20 {
		t.Error("20 submissions in a row were not limited")
	}
	call("GET", public, "", "", http.StatusOK, nil)
	call("GET", "/api/leads", owner, "", http.StatusOK, nil)

	// Deleting the account deletes its data, and its token stops working.
	call("DELETE", "/api/me", owner, "", http.StatusNoContent, nil)
	call("GET", public, "", "", http.StatusNotFound, nil)
	call("GET", "/api/me", owner, "", http.StatusUnauthorized, nil)
}
