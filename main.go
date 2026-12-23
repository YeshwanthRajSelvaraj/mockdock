package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Service struct {
	Name string
	URL  string
}
type Summary struct {
	Name    string
	Last    string
	Count   int
	Percent float64
	Millis  int64
	At      string
}

const schema = `CREATE TABLE IF NOT EXISTS samples(
 id INTEGER PRIMARY KEY, name TEXT NOT NULL, checked INTEGER NOT NULL, ok INTEGER NOT NULL, ms INTEGER NOT NULL);
 CREATE INDEX IF NOT EXISTS by_name ON samples(name,id DESC)`

func load(data []byte) ([]Service, error) {
	var services []Service
	if json.Unmarshal(data, &services) != nil || len(services) == 0 || len(services) > 20 {
		return nil, errors.New("supply 1 to 20 services")
	}
	names := map[string]bool{}
	for _, s := range services {
		u, e := url.Parse(s.URL)
		if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || s.Name == "" || names[s.Name] {
			return nil, errors.New("check service name and URL")
		}
		names[s.Name] = true
	}
	return services, nil
}
func probe(client *http.Client, target string) (bool, int64) {
	start := time.Now()
	res, e := client.Get(target)
	if e != nil {
		return false, time.Since(start).Milliseconds()
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	return res.StatusCode >= 200 && res.StatusCode < 300, time.Since(start).Milliseconds()
}
func record(db *sql.DB, name string, ok bool, ms int64) error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.Exec("INSERT INTO samples(name,checked,ok,ms) VALUES(?,?,?,?)", name, time.Now().Unix(), ok, ms); e != nil {
		return e
	}
	if _, e = tx.Exec("DELETE FROM samples WHERE name=? AND id NOT IN (SELECT id FROM samples WHERE name=? ORDER BY id DESC LIMIT 100)", name, name); e != nil {
		return e
	}
	return tx.Commit()
}
func summary(db *sql.DB, name string) (Summary, error) {
	out := Summary{Name: name, Last: "Pending"}
	rows, e := db.Query("SELECT checked,ok,ms FROM samples WHERE name=? ORDER BY id DESC LIMIT 100", name)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var ok int
		var ts, ms int64
		if e = rows.Scan(&ts, &ok, &ms); e != nil {
			return out, e
		}
		if out.Count == 0 {
			out.Millis = ms
			out.Last = "Down"
			if ok == 1 {
				out.Last = "Up"
			}
			out.At = time.Unix(ts, 0).UTC().Format(time.RFC3339)
		}
		out.Count++
		out.Percent += float64(ok)
	}
	if out.Count > 0 {
		out.Percent = 100 * out.Percent / float64(out.Count)
	}
	return out, rows.Err()
}

var view = template.Must(template.New("status").Parse(`<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><meta http-equiv="refresh" content="60"><title>Service status</title><style>body{font:17px system-ui;max-width:760px;margin:5% auto;padding:16px;background:#f3f7f9;color:#152a39}article{background:white;border:1px solid #dfe8eb;border-radius:14px;margin:14px 0;padding:20px}small{color:#466}</style><h1>Service status</h1>Last 100 checks per service{{range .}}<article><b>{{.Name}} · {{.Last}}</b><p>{{printf "%.1f" .Percent}}% successful across {{.Count}} checks</p><small>{{.At}} · Latest probe {{.Millis}} ms</small></article>{{end}}`))

func dashboard(db *sql.DB, services []Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var list []Summary
		for _, s := range services {
			x, e := summary(db, s.Name)
			if e != nil {
				http.Error(w, "unavailable", 503)
				return
			}
			list = append(list, x)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		view.Execute(w, list)
	})
	return mux
}
func main() {
	config := flag.String("config", "services.json", "operator-controlled service list")
	addr := flag.String("listen", "127.0.0.1:8077", "address")
	interval := flag.Duration("interval", time.Minute, "time between rounds")
	flag.Parse()
	if *interval < 10*time.Second {
		log.Fatal("minimum interval 10s")
	}
	raw, e := os.ReadFile(*config)
	if e != nil {
		log.Fatal(e)
	}
	services, e := load(raw)
	if e != nil {
		log.Fatal(e)
	}
	db, e := sql.Open("sqlite3", "status.db")
	if e != nil {
		log.Fatal(e)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, e = db.Exec(schema); e != nil {
		log.Fatal(e)
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	server := &http.Server{Addr: *addr, Handler: dashboard(db, services), ReadHeaderTimeout: 5 * time.Second}
	listener, e := net.Listen("tcp", *addr)
	if e != nil {
		log.Fatal(e)
	}
	go func() {
		for {
			for _, s := range services {
				ok, ms := probe(client, s.URL)
				if e := record(db, s.Name, ok, ms); e != nil {
					log.Print(e)
				}
			}
			time.Sleep(*interval)
		}
	}()
	log.Println("Serving", *addr)
	log.Fatal(server.Serve(listener))
}
