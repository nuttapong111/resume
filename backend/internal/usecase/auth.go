package usecase

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/mail"
	"strings"
	"sync"
	"time"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

const (
	SessionLifetime = 14 * 24 * time.Hour
	minPassword     = 10
	maxPassword     = 72 // bcrypt reads no further
	maxFailures     = 8
	failureWindow   = 15 * time.Minute
)

type Auth struct {
	repo      AccountRepository
	hasher    PasswordHasher
	tokens    TokenSource
	setupCode string
	now       func() time.Time
	dummyHash string
	failures  failureLog
}

func NewAuth(r AccountRepository, h PasswordHasher, t TokenSource, setupCode string, now func() time.Time) (*Auth, error) {
	dummy, err := h.Hash("no account has this password")
	if err != nil {
		return nil, err
	}
	return &Auth{repo: r, hasher: h, tokens: t, setupCode: setupCode, now: now, dummyHash: dummy, failures: failureLog{at: map[string][]time.Time{}}}, nil
}

// SetPassword creates the owner's account, or resets it. Only somebody who
// can read the server's settings knows the setup code.
func (u *Auth) SetPassword(ctx context.Context, clientIP, code, email, password string) error {
	if u.failures.blocked(clientIP, u.now()) {
		return domain.ErrTooManyAttempts
	}
	given, want := sha256.Sum256([]byte(code)), sha256.Sum256([]byte(u.setupCode))
	if u.setupCode == "" || subtle.ConstantTimeCompare(given[:], want[:]) != 1 {
		u.failures.add(clientIP, u.now())
		return domain.ErrUnauthorized
	}
	email = normalizeEmail(email)
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return domain.Invalid("email", "รูปแบบอีเมลไม่ถูกต้อง")
	}
	if len([]rune(password)) < minPassword {
		return domain.Invalid("password", "รหัสผ่านต้องยาวอย่างน้อย 10 ตัวอักษร")
	}
	if len(password) > maxPassword {
		return domain.Invalid("password", "รหัสผ่านยาวเกินไป")
	}
	hash, err := u.hasher.Hash(password)
	if err != nil {
		return err
	}
	return u.repo.ReplaceAdmin(ctx, domain.Admin{Email: email, PasswordHash: hash})
}

func (u *Auth) Login(ctx context.Context, clientIP, email, password string) (token string, expires time.Time, err error) {
	now := u.now()
	if u.failures.blocked(clientIP, now) {
		return "", time.Time{}, domain.ErrTooManyAttempts
	}
	admin, err := u.repo.Admin(ctx)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return "", time.Time{}, err
	}
	hash := admin.PasswordHash
	known := err == nil && admin.Email == normalizeEmail(email)
	if !known {
		hash = u.dummyHash // so that a wrong email takes as long as a wrong password
	}
	if !u.hasher.Matches(hash, password) || !known {
		u.failures.add(clientIP, now)
		return "", time.Time{}, domain.ErrUnauthorized
	}
	u.failures.clear(clientIP)
	token, tokenHash := u.tokens.NewToken()
	expires = now.Add(SessionLifetime)
	return token, expires, u.repo.SaveSession(ctx, domain.Session{TokenHash: tokenHash, ExpiresAt: expires})
}

func (u *Auth) Authenticate(ctx context.Context, token string) error {
	if token == "" {
		return domain.ErrUnauthorized
	}
	ok, err := u.repo.SessionValid(ctx, u.tokens.HashToken(token), u.now())
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrUnauthorized
	}
	return nil
}

func (u *Auth) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return u.repo.DeleteSession(ctx, u.tokens.HashToken(token))
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// failureLog slows down password guessing, per client address.
type failureLog struct {
	mu sync.Mutex
	at map[string][]time.Time
}

func (l *failureLog) recent(ip string, now time.Time) []time.Time {
	kept := l.at[ip][:0]
	for _, t := range l.at[ip] {
		if now.Sub(t) < failureWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.at, ip)
		return nil
	}
	l.at[ip] = kept
	return kept
}

func (l *failureLog) blocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(ip, now)) >= maxFailures
}

func (l *failureLog) add(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.at) > 10_000 {
		for k := range l.at {
			l.recent(k, now)
		}
	}
	l.at[ip] = append(l.recent(ip, now), now)
}

func (l *failureLog) clear(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.at, ip)
}
