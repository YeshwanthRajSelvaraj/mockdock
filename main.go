package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/YeshwanthRajSelvaraj/envcheck/check"
	"os"
)

func main() {
	strict := flag.Bool("strict", false, "flag unknown keys")
	machine := flag.Bool("json", false, "JSON output")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: envcheck [-strict] [-json] TEMPLATE INPUT")
		os.Exit(2)
	}
	a, e := os.ReadFile(flag.Arg(0))
	b, f := os.ReadFile(flag.Arg(1))
	if e != nil || f != nil {
		fmt.Fprintln(os.Stderr, "cannot read template or input")
		os.Exit(2)
	}
	issues := check.Compare(string(a), string(b), *strict)
	if *machine {
		json.NewEncoder(os.Stdout).Encode(issues)
	} else {
		for _, s := range issues {
			fmt.Println(s)
		}
		fmt.Printf("%d issue(s)\n", len(issues))
	}
	if len(issues) > 0 {
		os.Exit(1)
	}
}
