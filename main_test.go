package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func database(t testing.TB) *sql.DB {
	db, e := sql.Open("sqlite3", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	db.SetMaxOpenConns(1)
	if _, e = db.Exec(schema); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestRetention(t *testing.T) {
	d := database(t)
	for i := 0; i < 101; i++ {
		if e := record(d, "a", i != 0 && i != 100, 2); e != nil {
			t.Fatal(e)
		}
	}
	x, e := summary(d, "a")
	if e != nil || x.Count != 100 || x.Percent != 99 || x.Last != "Down" {
		t.Fatal(x, e)
	}
}
func TestPage(t *testing.T) {
	d := database(t)
	h := dashboard(d, []Service{{"<a>", "http://localhost/private"}})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if strings.Contains(w.Body.String(), "private") || !strings.Contains(w.Body.String(), "&lt;a&gt;") {
		t.Fatal("unsafe rendering")
	}
}
func TestConfig(t *testing.T) {
	if _, e := load([]byte(`[{"name":"demo","url":"file:///"}]`)); e == nil {
		t.Fatal("bad scheme")
	}
}
func TestFailure(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	if ok, _ := probe(s.Client(), s.URL); ok {
		t.Fatal("expected failure")
	}
}
func BenchmarkSummary(b *testing.B) {
	d := database(b)
	for i := 0; i < 100; i++ {
		if e := record(d, "demo", true, 2); e != nil {
			b.Fatal(e)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, e := summary(d, "demo"); e != nil {
			b.Fatal(e)
		}
	}
}
