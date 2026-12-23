package mock

import (
	"os"
	"testing"
)

func TestRouting(t *testing.T) {
	b, _ := os.ReadFile("../example.json")
	r, e := Compile(string(b))
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		m, p string
		want int
	}{{"GET", "/orders/42?q=x", 200}, {"POST", "/orders", 201}, {"DELETE", "/orders", 405}, {"GET", "/orders/", 404}, {"GET", "/other", 404}} {
		if got, _ := r.Reply(c.m, c.p); got != c.want {
			t.Error(c, got)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{"{}", `{"openapi":"3.1.0","paths":{"/":{"get":{"responses":{"200":{}}}}}}`} {
		if _, e := Compile(s); e == nil {
			t.Error(s)
		}
	}
}
func TestLiteral(t *testing.T) {
	r, e := Compile(`{"openapi":"3.0.0","paths":{"/{id}":{"get":{"responses":{"204":{}}}},"/me":{"get":{"responses":{"205":{}}}}}}`)
	if e != nil {
		t.Fatal(e)
	}
	if code, b := r.Reply("GET", "/me"); code != 205 || b != "" {
		t.Fatal(code, b)
	}
}
func BenchmarkReply(b *testing.B) {
	s, _ := os.ReadFile("../example.json")
	r, e := Compile(string(s))
	if e != nil {
		b.Fatal(e)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Reply("GET", "/orders/42")
	}
}
