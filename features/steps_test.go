package features

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"golang.org/x/net/html"

	"github.com/eric-s-s/friendly-neighborhood/internal/auth"
	"github.com/eric-s-s/friendly-neighborhood/internal/server"
)

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"."},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("feature tests failed")
	}
}

// world holds the state of a single scenario. A fresh one is built per scenario.
type world struct {
	users    *auth.MemoryUserStore
	sessions *auth.MemorySessionStore
	app      *httptest.Server
	client   *http.Client

	resp      *http.Response
	loginResp *http.Response // the last login attempt's response
	body      string
	doc       *html.Node
}

func initializeScenario(sc *godog.ScenarioContext) {
	w := &world{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		w.users = auth.NewMemoryUserStore()
		w.sessions = auth.NewMemorySessionStore()
		w.app = httptest.NewServer(server.New(w.users, w.sessions))
		return ctx, w.resetClient()
	})
	sc.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		w.app.Close()
		return ctx, nil
	})

	sc.Step(`^a registered neighbor "([^"]*)" with password "([^"]*)"$`, w.aRegisteredNeighbor)
	sc.Step(`^I am not logged in$`, w.resetClient)

	sc.Step(`^I visit the login page$`, w.iVisitTheLoginPage)
	sc.Step(`^I log in as "([^"]*)" with password "([^"]*)"$`, w.iLogInAs)

	sc.Step(`^I should see a login form$`, w.iShouldSeeALoginForm)
	sc.Step(`^I should see the login form again$`, w.iShouldSeeALoginForm)
	sc.Step(`^the form should have a "([^"]*)" field$`, w.theFormShouldHaveField)
	sc.Step(`^I should be redirected to the home page$`, w.iShouldBeRedirectedHome)
	sc.Step(`^I should see the error "([^"]*)"$`, w.iShouldSeeTheError)
	sc.Step(`^I should be logged in$`, w.iShouldBeLoggedIn)
	sc.Step(`^I should not be logged in$`, w.iShouldNotBeLoggedIn)
	sc.Step(`^my session should never be sent from other sites$`, w.sessionIsSameSiteStrict)
}

// resetClient gives the visitor a fresh browser: an empty cookie jar, and
// redirects are reported rather than followed so steps can assert on them.
func (w *world) resetClient() error {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}
	w.client = &http.Client{
		Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return nil
}

func (w *world) aRegisteredNeighbor(username, password string) error {
	return w.users.Add(username, password)
}

func (w *world) iVisitTheLoginPage() error {
	return w.record(w.client.Get(w.app.URL + "/login"))
}

func (w *world) iLogInAs(username, password string) error {
	form := url.Values{"username": {username}, "password": {password}}
	err := w.record(w.client.PostForm(w.app.URL+"/login", form))
	w.loginResp = w.resp
	return err
}

func (w *world) iShouldSeeALoginForm() error {
	form := find(w.doc, func(n *html.Node) bool {
		return n.Data == "form" && attr(n, "action") == "/login" && strings.EqualFold(attr(n, "method"), "post")
	})
	if form == nil {
		return fmt.Errorf("expected a POST form to /login, got status %d:\n%s", w.resp.StatusCode, w.body)
	}
	return nil
}

func (w *world) theFormShouldHaveField(name string) error {
	field := find(w.doc, func(n *html.Node) bool {
		return n.Data == "input" && attr(n, "name") == name
	})
	if field == nil {
		return fmt.Errorf("expected an input named %q in:\n%s", name, w.body)
	}
	return nil
}

// The test client doesn't enforce SameSite the way a browser does, so this
// checks the attribute the server asked the browser to apply. It reads
// loginResp because later steps replace w.resp with other requests.
func (w *world) sessionIsSameSiteStrict() error {
	for _, c := range w.loginResp.Cookies() {
		if c.Name != "session" {
			continue
		}
		if c.SameSite != http.SameSiteStrictMode {
			return fmt.Errorf("expected session cookie to be SameSite=Strict, got Set-Cookie: %s", c.String())
		}
		return nil
	}
	return errors.New("login set no session cookie")
}

func (w *world) iShouldBeRedirectedHome() error {
	if w.resp.StatusCode != http.StatusSeeOther {
		return fmt.Errorf("expected status %d, got %d", http.StatusSeeOther, w.resp.StatusCode)
	}
	if loc := w.resp.Header.Get("Location"); loc != "/" {
		return fmt.Errorf("expected redirect to /, got %q", loc)
	}
	return nil
}

func (w *world) iShouldSeeTheError(msg string) error {
	alert := find(w.doc, func(n *html.Node) bool { return attr(n, "role") == "alert" })
	if alert == nil {
		return fmt.Errorf("expected an error message, found none in:\n%s", w.body)
	}
	if got := strings.TrimSpace(text(alert)); got != msg {
		return fmt.Errorf("expected error %q, got %q", msg, got)
	}
	return nil
}

// Being logged in is observed the way a visitor would: the home page greets them.
func (w *world) iShouldBeLoggedIn() error {
	greeting, err := w.homeGreeting()
	if err != nil {
		return err
	}
	if !strings.Contains(greeting, "alice") {
		return fmt.Errorf("expected home page to greet alice, got %q", greeting)
	}
	return nil
}

func (w *world) iShouldNotBeLoggedIn() error {
	greeting, err := w.homeGreeting()
	if err != nil {
		return err
	}
	if greeting != "" {
		return fmt.Errorf("expected no logged-in greeting, got %q", greeting)
	}
	return nil
}

func (w *world) homeGreeting() (string, error) {
	if err := w.record(w.client.Get(w.app.URL + "/")); err != nil {
		return "", err
	}
	if w.resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("home page returned %d", w.resp.StatusCode)
	}
	n := find(w.doc, func(n *html.Node) bool { return attr(n, "id") == "greeting" })
	if n == nil {
		return "", nil
	}
	return strings.TrimSpace(text(n)), nil
}

func (w *world) record(resp *http.Response, err error) error {
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	w.resp, w.body = resp, string(b)
	w.doc, err = html.Parse(strings.NewReader(w.body))
	if err != nil {
		return errors.Join(errors.New("response was not parseable HTML"), err)
	}
	return nil
}

// --- tiny HTML helpers ---

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n == nil {
		return nil
	}
	if n.Type == html.ElementNode && match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := find(c, match); found != nil {
			return found
		}
	}
	return nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}
