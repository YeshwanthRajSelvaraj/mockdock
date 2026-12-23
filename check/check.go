package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var key = regexp.MustCompile("^[A-Za-z_][A-Za-z_0-9]*$")

func parse(text, label string) (map[string]bool, []string) {
	vars := map[string]bool{}
	issues := []string{}
	for i, s := range strings.Split(text, "\n") {
		s = strings.TrimSpace(s)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		s = strings.TrimSpace(strings.TrimPrefix(s, "export "))
		k, v, ok := strings.Cut(s, "=")
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if !ok || !key.MatchString(k) {
			issues = append(issues, fmt.Sprintf("%s line %d: invalid assignment", label, i+1))
			continue
		}
		if _, seen := vars[k]; seen {
			issues = append(issues, label+": duplicate "+k)
		}
		vars[k] = v != "" && v != "''" && v != "\"\""
	}
	return vars, issues
}
func Compare(expected, actual string, strict bool) []string {
	need, out := parse(expected, "template")
	have, err := parse(actual, "input")
	out = append(out, err...)
	for k := range need {
		v, ok := have[k]
		if !ok {
			out = append(out, "missing "+k)
		} else if !v {
			out = append(out, "empty "+k)
		}
	}
	if strict {
		for k := range have {
			if _, ok := need[k]; !ok {
				out = append(out, "unexpected "+k)
			}
		}
	}
	sort.Strings(out)
	return out
}
