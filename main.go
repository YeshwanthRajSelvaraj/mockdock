package main

import (
	"flag"
	"github.com/YeshwanthRajSelvaraj/mockdock/mock"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := flag.String("listen", "127.0.0.1:8080", "listen address")
	file := flag.String("spec", "example.json", "path to OpenAPI JSON")
	flag.Parse()
	b, e := os.ReadFile(*file)
	if e != nil {
		log.Fatal(e)
	}
	r, e := mock.Compile(string(b))
	if e != nil {
		log.Fatal(e)
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		code, body := r.Reply(q.Method, q.URL.EscapedPath())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if body != "" {
			w.Write([]byte(body))
		}
	})
	log.Println("Serving", *addr)
	log.Fatal((&http.Server{Addr: *addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
