package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

type memoryAccounts struct {
	admin    *domain.Admin
	sessions map[string]time.Time
}

func (m *memoryAccounts) Admin(context.Context) (domain.Admin, error) {
	if m.admin == nil {
		return domain.Admin{}, domain.ErrNotFound
	}
	return *m.admin, nil
}
func (m *memoryAccounts) ReplaceAdmin(_ context.Context, a domain.Admin) error {
	m.admin, m.sessions = &a, map[string]time.Time{}
	return nil
}
func (m *memoryAccounts) SaveSession(_ context.Context, s domain.Session) error {
	m.sessions[s.TokenHash] = s.ExpiresAt
	return nil
}
func (m *memoryAccounts) SessionValid(_ context.Context, h string, now time.Time) (bool, error) {
	return m.sessions[h].After(now), nil
}
func (m *memoryAccounts) DeleteSession(_ context.Context, h string) error {
	delete(m.sessions, h)
	return nil
}

type plain struct{}

func (plain) Hash(p string) (string, error) { return "h:" + p, nil }
func (plain) Matches(h, p string) bool      { return h == "h:"+p }
func (plain) NewToken() (string, string)    { return "token", "#token" }
func (plain) HashToken(t string) string     { return "#" + t }
func (plain) NewID() string                 { return "id" }

func TestAuth(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	const code, email, password, ip = "the-setup-code", "me@example.com", "a long password", "1.1.1.1"
	auth, err := NewAuth(&memoryAccounts{}, plain{}, plain{}, code, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	is := func(what string, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Fatalf("%s: got %v, want %v", what, got, want)
		}
	}
	login := func(ip, email, password string) error { _, _, err := auth.Login(ctx, ip, email, password); return err }

	is("login before setup", login(ip, email, password), domain.ErrUnauthorized)
	is("login with the dummy password", login(ip, "", "no account has this password"), domain.ErrUnauthorized)
	is("setup with a wrong code", auth.SetPassword(ctx, ip, "wrong", email, password), domain.ErrUnauthorized)
	var v *domain.ValidationError
	if err := auth.SetPassword(ctx, ip, code, email, "short"); !errors.As(err, &v) {
		t.Fatalf("short password: %v", err)
	}
	is("setup", auth.SetPassword(ctx, ip, code, " Me@Example.com ", password), nil)
	is("wrong password", login(ip, email, "nope"), domain.ErrUnauthorized)
	is("right password", login(ip, email, password), nil)
	is("session", auth.Authenticate(ctx, "token"), nil)
	is("other token", auth.Authenticate(ctx, "x"), domain.ErrUnauthorized)

	is("password reset", auth.SetPassword(ctx, ip, code, email, "another password"), nil)
	is("session after reset", auth.Authenticate(ctx, "token"), domain.ErrUnauthorized)
	is("new password", login(ip, email, "another password"), nil)
	now = now.Add(SessionLifetime + time.Second)
	is("expired session", auth.Authenticate(ctx, "token"), domain.ErrUnauthorized)

	for range maxFailures {
		is("guess", login("2.2.2.2", email, "guess"), domain.ErrUnauthorized)
	}
	is("too many guesses", login("2.2.2.2", email, "another password"), domain.ErrTooManyAttempts)
	is("another visitor", login(ip, email, "another password"), nil)
	now = now.Add(failureWindow)
	is("after waiting", login("2.2.2.2", email, "another password"), nil)
}

func TestSlug(t *testing.T) {
	for title, want := range map[string]string{"NurseShift ระบบจัดเวร": "nurseshift-abcdef", "ระบบ": "project-abcdef", "A  B / C": "a-b-c-abcdef"} {
		if got := slugFor(title, "abcd-ef12-34"); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
}
