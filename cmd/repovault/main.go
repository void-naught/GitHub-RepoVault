package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type app struct{ db *sql.DB }
type repo struct {
	FullName    string `json:"full_name"`
	URL         string `json:"url"`
	Description string `json:"description"`
	AddedAt     string `json:"added_at"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(0)
	}
	dir := env("REPOVAULT_DATA_DIR", "./data")
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "repovault.db"))
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; CREATE TABLE IF NOT EXISTS local_favourites(full_name TEXT PRIMARY KEY, url TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', added_at TEXT NOT NULL);`); err != nil {
		log.Fatal(err)
	}
	a := &app{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "service": "repovault"})
	})
	mux.HandleFunc("GET /api/v1/local-favourites", a.list)
	mux.HandleFunc("POST /api/v1/local-favourites", a.add)
	mux.HandleFunc("DELETE /api/v1/local-favourites/{fullName...}", a.remove)
	mux.Handle("/", http.FileServer(http.Dir(env("REPOVAULT_WEB_DIR", "./web"))))
	addr := env("REPOVAULT_LISTEN", ":8080")
	srv := &http.Server{Addr: addr, Handler: securityHeaders(mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("RepoVault listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
func (a *app) list(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(`SELECT full_name,url,description,added_at FROM local_favourites ORDER BY full_name`)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	out := []repo{}
	for rows.Next() {
		var x repo
		if rows.Scan(&x.FullName, &x.URL, &x.Description, &x.AddedAt) != nil {
			http.Error(w, "database error", 500)
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}
func (a *app) add(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var x repo
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&x) != nil || !validFullName(x.FullName) {
		http.Error(w, "invalid repository", 400)
		return
	}
	if x.URL == "" {
		x.URL = "https://github.com/" + x.FullName
	}
	if !strings.HasPrefix(x.URL, "https://github.com/") {
		http.Error(w, "only canonical GitHub URLs are accepted", 400)
		return
	}
	x.AddedAt = time.Now().UTC().Format(time.RFC3339)
	_, err := a.db.Exec(`INSERT INTO local_favourites(full_name,url,description,added_at) VALUES(?,?,?,?) ON CONFLICT(full_name) DO UPDATE SET url=excluded.url,description=excluded.description`, x.FullName, x.URL, x.Description, x.AddedAt)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	writeJSON(w, 201, x)
}
func (a *app) remove(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.PathValue("fullName"), "/")
	if !validFullName(name) {
		http.Error(w, "invalid repository", 400)
		return
	}
	res, err := a.db.Exec(`DELETE FROM local_favourites WHERE full_name=?`, name)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, "not found", 404)
		return
	}
	w.WriteHeader(204)
}
func validFullName(s string) bool {
	p := strings.Split(s, "/")
	if len(p) != 2 {
		return false
	}
	for _, v := range p {
		if v == "" || v == "." || v == ".." || strings.ContainsAny(v, " \t\\") {
			return false
		}
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
