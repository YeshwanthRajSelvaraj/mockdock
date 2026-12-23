package check

import (
	"fmt"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	x := Compare("A=\nB=\nC=", "A=hidden\nB=''\nA=hidden\ninvalid hidden\nX=hidden", true)
	if len(x) != 5 || strings.Contains(strings.Join(x, " "), "hidden") {
		t.Fatal(x)
	}
}
func TestParse(t *testing.T) {
	if len(Compare("# template\r\nK=", "export K=x=y\r\nOTHER=one", false)) > 0 {
		t.Fatal("unexpected finding")
	}
}
func TestMissing(t *testing.T) {
	if strings.Join(Compare("B=\nA=", "", false), ",") != "missing A,missing B" {
		t.Fatal("ordering")
	}
}
func BenchmarkCompare(b *testing.B) {
	var s strings.Builder
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&s, "KEY_%d=demo\n", i)
	}
	text := s.String()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(Compare(text, text, true)) > 0 {
			b.Fatal("unexpected")
		}
	}
}
