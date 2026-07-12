package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/mhetem/DHEncounters/internal/database"
)

var (
	testHandler http.Handler
	testQueries *database.Queries
	ipCounter   atomic.Int32
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()
	container, pool, err := startPostgres(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration setup failed: %v\n", err)
		os.Exit(1)
	}

	pages, err := parsePages()
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse templates: %v\n", err)
		os.Exit(1)
	}

	testQueries = database.New(pool)
	srv := &Server{db: pool, queries: testQueries, pages: pages}
	testHandler = srv.routes()

	code := m.Run()

	pool.Close()
	_ = container.Terminate(ctx)
	os.Exit(code)
}

func startPostgres(ctx context.Context) (*postgres.PostgresContainer, *pgxpool.Pool, error) {
	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("start container: %w", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return container, nil, fmt.Errorf("connection string: %w", err)
	}

	if err := runMigrations(dsn); err != nil {
		return container, nil, fmt.Errorf("migrate: %w", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return container, nil, fmt.Errorf("pool: %w", err)
	}
	return container, pool, nil
}

// runMigrations applies sql/schema via goose, exactly as the app does at boot.
func runMigrations(dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, "sql/schema")
}

func requireDB(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
}

func do(t *testing.T, method, target, ip string, form url.Values, cookies []*http.Cookie) *http.Response {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, target, body)
	req.RemoteAddr = ip + ":40000"
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	testHandler.ServeHTTP(rec, req)
	return rec.Result()
}

func uniqueIP() string {
	n := ipCounter.Add(1)
	return fmt.Sprintf("10.0.%d.%d", n/256, n%256)
}

func newUser(t *testing.T) (cookies []*http.Cookie, ip string) {
	t.Helper()
	ip = uniqueIP()
	username := fmt.Sprintf("user_%d_%d", time.Now().UnixNano(), ipCounter.Load())
	resp := do(t, http.MethodPost, "/signup", ip, url.Values{
		"username": {username},
		"password": {"correct-horse-battery"},
	}, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("signup status = %d, want 303", resp.StatusCode)
	}
	cookies = resp.Cookies()
	if len(cookies) == 0 {
		t.Fatal("signup set no session cookie")
	}
	return cookies, ip
}

func bodyString(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}

func TestHealthz(t *testing.T) {
	requireDB(t)
	resp := do(t, http.MethodGet, "/healthz", uniqueIP(), nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := bodyString(t, resp); got != "ok" {
		t.Fatalf("body = %q, want %q", got, "ok")
	}
}

func TestAuthGuardRedirectsGuests(t *testing.T) {
	requireDB(t)
	resp := do(t, http.MethodGet, "/encounters", uniqueIP(), nil, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/login" {
		t.Fatalf("Location = %q, want /login", loc)
	}
}

func TestSignupLoginLogout(t *testing.T) {
	requireDB(t)
	cookies, ip := newUser(t)

	// Authenticated access works.
	resp := do(t, http.MethodGet, "/encounters", ip, nil, cookies)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authed /encounters = %d, want 200", resp.StatusCode)
	}

	// Logout clears the session.
	resp = do(t, http.MethodPost, "/logout", ip, url.Values{}, cookies)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("logout = %d, want 303", resp.StatusCode)
	}

	// The old cookie is now dead: guarded routes redirect to login.
	resp = do(t, http.MethodGet, "/encounters", ip, nil, cookies)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("post-logout /encounters = %d, want 303", resp.StatusCode)
	}
}

func TestDuplicateUsernameRejected(t *testing.T) {
	requireDB(t)
	ip := uniqueIP()
	username := fmt.Sprintf("dupe_%d", time.Now().UnixNano())
	form := url.Values{"username": {username}, "password": {"correct-horse-battery"}}

	if resp := do(t, http.MethodPost, "/signup", ip, form, nil); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("first signup = %d, want 303", resp.StatusCode)
	}
	resp := do(t, http.MethodPost, "/signup", ip, form, nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("duplicate signup = %d, want 422", resp.StatusCode)
	}
}

func TestPartyCRUD(t *testing.T) {
	requireDB(t)
	cookies, ip := newUser(t)

	resp := do(t, http.MethodPost, "/parties", ip, url.Values{
		"name": {"The Brave Party"},
		"size": {"4"},
		"tier": {"2"},
	}, cookies)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create party = %d, want 303", resp.StatusCode)
	}

	resp = do(t, http.MethodGet, "/parties", ip, nil, cookies)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list parties = %d, want 200", resp.StatusCode)
	}
	if body := bodyString(t, resp); !strings.Contains(body, "The Brave Party") {
		t.Fatal("party list does not contain created party")
	}
}

func TestCustomAdversaryCRUD(t *testing.T) {
	requireDB(t)
	cookies, ip := newUser(t)

	resp := do(t, http.MethodPost, "/custom-adversaries", ip, url.Values{
		"name":       {"Test Goblin"},
		"tier":       {"1"},
		"type":       {"Minion"},
		"difficulty": {"10"},
		"hp":         {"3"},
		"stress":     {"2"},
	}, cookies)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create custom adversary = %d, want 303", resp.StatusCode)
	}

	resp = do(t, http.MethodGet, "/custom-adversaries", ip, nil, cookies)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list custom adversaries = %d, want 200", resp.StatusCode)
	}
	if body := bodyString(t, resp); !strings.Contains(body, "Test Goblin") {
		t.Fatal("custom adversary list does not contain created adversary")
	}
}

func TestCreateEncounterAndExportPDF(t *testing.T) {
	requireDB(t)
	cookies, ip := newUser(t)
	ctx := context.Background()

	slug := fmt.Sprintf("test-brute-%d", time.Now().UnixNano())
	if err := testQueries.UpsertAdversary(ctx, database.UpsertAdversaryParams{
		Slug: slug, Name: "Test Brute", Tier: 1, Type: "Bruiser",
		Difficulty: "13", ThresholdMinor: "7", ThresholdMajor: "14", Hp: "6", Stress: "3",
	}); err != nil {
		t.Fatalf("seed adversary: %v", err)
	}
	adv, err := testQueries.GetBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("get adversary: %v", err)
	}

	party, err := testQueries.CreateParty(ctx, database.CreatePartyParams{
		UserID: currentUserID(t, cookies), Name: "Encounter Party", Size: 4, Tier: 1,
	})
	if err != nil {
		t.Fatalf("create party: %v", err)
	}

	resp := do(t, http.MethodPost, "/encounters", ip, url.Values{
		"encounter_name":                       {"Ambush"},
		"party_id":                             {fmt.Sprint(party.ID)},
		fmt.Sprintf("qty_official_%d", adv.ID): {"2"},
	}, cookies)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create encounter = %d, want 303", resp.StatusCode)
	}

	resp = do(t, http.MethodGet, "/encounters", ip, nil, cookies)
	if body := bodyString(t, resp); !strings.Contains(body, "Ambush") {
		t.Fatal("encounter list does not contain created encounter")
	}

	resp = do(t, http.MethodGet, "/encounters/export", ip, nil, cookies)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("export Content-Type = %q, want application/pdf", ct)
	}
}

func currentUserID(t *testing.T, cookies []*http.Cookie) int32 {
	t.Helper()
	var token string
	for _, c := range cookies {
		if c.Name == sessionCookieName {
			token = c.Value
		}
	}
	if token == "" {
		t.Fatal("no session cookie")
	}
	sess, err := testQueries.GetSession(context.Background(), token)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	return sess.UserID
}
