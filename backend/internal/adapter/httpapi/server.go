// Package httpapi turns HTTP requests into use case calls and back.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/nuttapong111/resume/backend/internal/domain"
	"github.com/nuttapong111/resume/backend/internal/usecase"
)

const cookieName = "session"

type Server struct {
	Projects     *usecase.Projects
	Images       *usecase.Images
	Auth         *usecase.Auth
	Ping         func(context.Context) error
	SecureCookie bool
	Log          *slog.Logger
}

type handler func(http.ResponseWriter, *http.Request) error

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	public := func(pattern string, h handler) { mux.Handle(pattern, s.wrap(h)) }
	admin := func(pattern string, h handler) {
		mux.Handle(pattern, s.wrap(func(w http.ResponseWriter, r *http.Request) error {
			if err := s.Auth.Authenticate(r.Context(), sessionToken(r)); err != nil {
				return err
			}
			return h(w, r)
		}))
	}
	public("GET /api/health", func(w http.ResponseWriter, r *http.Request) error {
		if err := s.Ping(r.Context()); err != nil {
			return err
		}
		return reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	public("GET /api/projects", s.listPublished)
	public("GET /api/projects/{slug}", s.published)
	public("GET /api/images/{id}", s.image)
	public("POST /api/auth/login", s.login)
	public("POST /api/auth/logout", s.logout)
	public("POST /api/auth/setup", s.setup)

	admin("GET /api/auth/session", func(w http.ResponseWriter, _ *http.Request) error { return noContent(w) })
	admin("GET /api/admin/projects", s.listAll)
	admin("POST /api/admin/projects", s.create)
	admin("PUT /api/admin/projects/order", s.reorder)
	admin("GET /api/admin/projects/{id}", s.get)
	admin("PUT /api/admin/projects/{id}", s.update)
	admin("PATCH /api/admin/projects/{id}/status", s.setStatus)
	admin("DELETE /api/admin/projects/{id}", s.remove)
	admin("POST /api/admin/images", s.upload)

	// Refuses writes that another website tries to send with the owner's cookie.
	return http.NewCrossOriginProtection().Handler(mux)
}

func (s *Server) wrap(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if err := h(w, r); err != nil {
			s.fail(w, r, err)
		}
	})
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *domain.ValidationError
	var tooBig *http.MaxBytesError
	status, body := http.StatusInternalServerError, map[string]any{"message": "ระบบขัดข้อง กรุณาลองใหม่อีกครั้ง"}
	switch {
	case errors.As(err, &invalid):
		status, body = http.StatusUnprocessableEntity, map[string]any{"message": "กรุณาตรวจข้อมูลที่กรอก", "fields": invalid.Fields}
	case errors.As(err, &tooBig):
		status, body = http.StatusRequestEntityTooLarge, map[string]any{"message": "ไฟล์หรือข้อมูลใหญ่เกินไป"}
	case errors.Is(err, errBadRequest):
		status, body = http.StatusBadRequest, map[string]any{"message": "ข้อมูลที่ส่งมาไม่ถูกต้อง"}
	case errors.Is(err, domain.ErrNotFound):
		status, body = http.StatusNotFound, map[string]any{"message": "ไม่พบข้อมูล"}
	case errors.Is(err, domain.ErrUnauthorized):
		status, body = http.StatusUnauthorized, map[string]any{"message": "กรุณาเข้าสู่ระบบ"}
	case errors.Is(err, domain.ErrTooManyAttempts):
		status, body = http.StatusTooManyRequests, map[string]any{"message": "ลองผิดหลายครั้งเกินไป กรุณารอ 15 นาที"}
	default:
		s.Log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	reply(w, status, body)
}

var errBadRequest = errors.New("bad request")

func reply(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body) // the status is sent: a broken connection has no other answer
	return nil
}

func noContent(w http.ResponseWriter) error { w.WriteHeader(http.StatusNoContent); return nil }

func read(w http.ResponseWriter, r *http.Request, into any) error {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(into)
	var tooBig *http.MaxBytesError
	if err != nil && !errors.As(err, &tooBig) {
		return errBadRequest
	}
	return err
}

func (s *Server) listPublished(w http.ResponseWriter, r *http.Request) error {
	ps, err := s.Projects.ListPublished(r.Context())
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, mapAll(ps, toPublic))
}

func (s *Server) published(w http.ResponseWriter, r *http.Request) error {
	p, err := s.Projects.PublishedBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, toPublic(p))
}

func (s *Server) image(w http.ResponseWriter, r *http.Request) error {
	img, err := s.Images.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	// An image never changes under its id, so browsers may keep it.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Type", img.ContentType)
	_, err = w.Write(img.Data)
	if err != nil {
		s.Log.DebugContext(r.Context(), "image not sent", "error", err)
	}
	return nil
}

func (s *Server) listAll(w http.ResponseWriter, r *http.Request) error {
	ps, err := s.Projects.ListAll(r.Context())
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, mapAll(ps, toAdmin))
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) error {
	p, err := s.Projects.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, toAdmin(p))
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) error {
	var d adminProjectDTO
	if err := read(w, r, &d); err != nil {
		return err
	}
	p, err := s.Projects.Create(r.Context(), d.toDomain())
	if err != nil {
		return err
	}
	return reply(w, http.StatusCreated, toAdmin(p))
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) error {
	var d adminProjectDTO
	if err := read(w, r, &d); err != nil {
		return err
	}
	p, err := s.Projects.Update(r.Context(), r.PathValue("id"), d.toDomain())
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, toAdmin(p))
}

func (s *Server) setStatus(w http.ResponseWriter, r *http.Request) error {
	var d struct{ Status domain.Status }
	if err := read(w, r, &d); err != nil {
		return err
	}
	if err := s.Projects.SetStatus(r.Context(), r.PathValue("id"), d.Status); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) reorder(w http.ResponseWriter, r *http.Request) error {
	var d struct {
		Section domain.Section
		IDs     []string
	}
	if err := read(w, r, &d); err != nil {
		return err
	}
	if err := s.Projects.Reorder(r.Context(), d.Section, d.IDs); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) error {
	if err := s.Projects.Delete(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) error {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, usecase.MaxImageBytes))
	if err != nil {
		return err
	}
	id, err := s.Images.Upload(r.Context(), data)
	if err != nil {
		return err
	}
	return reply(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var d struct{ Email, Password string }
	if err := read(w, r, &d); err != nil {
		return err
	}
	token, expires, err := s.Auth.Login(r.Context(), clientIP(r), d.Email, d.Password)
	if errors.Is(err, domain.ErrUnauthorized) {
		return reply(w, http.StatusUnauthorized, map[string]string{"message": "อีเมลหรือรหัสผ่านไม่ถูกต้อง"})
	}
	if err != nil {
		return err
	}
	s.setCookie(w, token, expires)
	return noContent(w)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.Auth.Logout(r.Context(), sessionToken(r)); err != nil {
		return err
	}
	s.setCookie(w, "", time.Unix(1, 0))
	return noContent(w)
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) error {
	var d struct{ Code, Email, Password string }
	if err := read(w, r, &d); err != nil {
		return err
	}
	err := s.Auth.SetPassword(r.Context(), clientIP(r), d.Code, d.Email, d.Password)
	if errors.Is(err, domain.ErrUnauthorized) {
		return reply(w, http.StatusUnauthorized, map[string]string{"message": "รหัสตั้งค่าไม่ถูกต้อง"})
	}
	if err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) setCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/api", Expires: expires,
		HttpOnly: true, Secure: s.SecureCookie, SameSite: http.SameSiteStrictMode})
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// clientIP trusts X-Real-IP because this server has no public address: only
// the web server in front of it, behind Railway's edge, can reach it.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
