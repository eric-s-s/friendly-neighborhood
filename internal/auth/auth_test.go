package auth

import "testing"

func TestAuthenticate(t *testing.T) {
	users := NewMemoryUserStore()
	if err := users.Add("alice", "secret"); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name, user, pass string
		want             bool
	}{
		{"correct password", "alice", "secret", true},
		{"wrong password", "alice", "nope", false},
		{"unknown user", "bob", "secret", false},
		{"empty", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := users.Authenticate(tc.user, tc.pass); got != tc.want {
				t.Errorf("Authenticate(%q, %q) = %v, want %v", tc.user, tc.pass, got, tc.want)
			}
		})
	}
}

func TestAddRejectsDuplicate(t *testing.T) {
	users := NewMemoryUserStore()
	if err := users.Add("alice", "a"); err != nil {
		t.Fatal(err)
	}
	if err := users.Add("alice", "b"); err != ErrUserExists {
		t.Fatalf("got %v, want ErrUserExists", err)
	}
	if !users.Authenticate("alice", "a") {
		t.Error("duplicate Add overwrote the original password")
	}
}

func TestSessions(t *testing.T) {
	sessions := NewMemorySessionStore()
	a, err := sessions.Create("alice")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := sessions.Create("alice")
	if a == b {
		t.Error("two sessions got the same token")
	}
	if got, ok := sessions.Lookup(a); !ok || got != "alice" {
		t.Errorf("Lookup(a) = %q, %v", got, ok)
	}
	if _, ok := sessions.Lookup("made-up"); ok {
		t.Error("Lookup of unknown token succeeded")
	}
}
