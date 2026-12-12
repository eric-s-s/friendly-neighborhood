// Package server wires the site's HTTP routes.
package server

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"strings"
)

const sessionCookie = "session"

//go:embed templates/*.html
var templateFS embed.FS

var pages = map[string]*template.Template{
	"home":  parsePage("home.html"),
	"login": parsePage("login.html"),
}

func parsePage(name string) *template.Template {
	return template.Must(template.ParseFS(templateFS, "templates/layout.html", "templates/"+name))
}

// Authenticator checks a username and password.
type Authenticator interface {
	Authenticate(username, password string) bool
}

// Sessions creates and resolves login sessions.
type Sessions interface {
	Create(username string) (token string, err error)
	Lookup(token string) (username string, ok bool)
}

type server struct {
	users    Authenticator
	sessions Sessions
}

// New returns the site's HTTP handler.
func New(users Authenticator, sessions Sessions) http.Handler {
	s := &server{users: users, sessions: sessions}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.login)
	return mux
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "home", map[string]any{"Username": s.currentUser(r)})
}

func (s *server) loginPage(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "login", loginForm{})
}

type loginForm struct {
	Username string
	Error    string
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")

	if username == "" || password == "" {
		render(w, http.StatusBadRequest, "login", loginForm{Username: username, Error: "Username and password are required"})
		return
	}
	if !s.users.Authenticate(username, password) {
		render(w, http.StatusUnauthorized, "login", loginForm{Username: username, Error: "Invalid username or password"})
		return
	}

	token, err := s.sessions.Create(username)
	if err != nil {
		log.Printf("creating session: %v", err)
		http.Error(w, "Something went wrong, please try again.", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// currentUser returns the logged-in username, or "" for a visitor.
func (s *server) currentUser(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	username, _ := s.sessions.Lookup(c.Value)
	return username
}

func render(w http.ResponseWriter, status int, page string, data any) {
	var buf strings.Builder
	if err := pages[page].ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("rendering %s: %v", page, err)
		http.Error(w, "Something went wrong, please try again.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write([]byte(buf.String()))
}
