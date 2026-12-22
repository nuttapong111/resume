package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nuttapong111/resume/backend/internal/adapter/httpapi"
	"github.com/nuttapong111/resume/backend/internal/adapter/postgres"
	"github.com/nuttapong111/resume/backend/internal/adapter/security"
	"github.com/nuttapong111/resume/backend/internal/usecase"
)

const setupCode = "test-setup-code-of-32-characters"

type client struct {
	t    *testing.T
	http *http.Client
	base string
}

// call sends body and decodes the answer into out, and fails on another status.
func (c client) call(method, path string, body any, want int, out any) {
	c.t.Helper()
	var buf bytes.Buffer
	if raw, ok := body.([]byte); ok {
		buf.Write(raw)
	} else if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, c.base+path, &buf)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var answer bytes.Buffer
	answer.ReadFrom(res.Body)
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: got %d %s, want %d", method, path, res.StatusCode, answer.String(), want)
	}
	if out != nil {
		if err := json.Unmarshal(answer.Bytes(), out); err != nil {
			c.t.Fatal(err)
		}
	}
}

// start runs the whole server on an empty schema of TEST_DATABASE_URL.
func start(t *testing.T) client {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "api_test"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS api_test CASCADE; CREATE SCHEMA api_test`); err != nil {
		t.Fatal(err)
	}
	tokens := security.Tokens{}
	for range 2 { // the second start must change nothing
		if err := postgres.Migrate(ctx, pool, tokens.NewID); err != nil {
			t.Fatal(err)
		}
	}
	images := postgres.Images{Pool: pool}
	auth, err := usecase.NewAuth(postgres.Accounts{Pool: pool}, security.Bcrypt{}, tokens, setupCode, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	s := &httpapi.Server{Projects: usecase.NewProjects(postgres.Projects{Pool: pool}, images, tokens), Images: usecase.NewImages(images, security.Images{}, tokens),
		Auth: auth, Ping: pool.Ping, Log: slog.New(slog.NewTextHandler(os.Stderr, nil))}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return client{t, &http.Client{Jar: jar}, srv.URL}
}

type obj = map[string]any

func TestOwnerManagesProjects(t *testing.T) {
	c := start(t)
	var list []obj
	c.call("GET", "/api/health", nil, 200, nil)
	c.call("GET", "/api/projects", nil, 200, &list)
	if len(list) != 6 {
		t.Fatalf("seeded projects: %d", len(list))
	}

	// Every admin address is closed to visitors.
	for _, a := range [][2]string{{"GET", "/api/auth/session"}, {"GET", "/api/admin/projects"}, {"POST", "/api/admin/projects"}, {"PUT", "/api/admin/projects/order"},
		{"GET", "/api/admin/projects/x"}, {"PUT", "/api/admin/projects/x"}, {"PATCH", "/api/admin/projects/x/status"}, {"DELETE", "/api/admin/projects/x"}, {"POST", "/api/admin/images"}} {
		c.call(a[0], a[1], obj{}, 401, nil)
	}

	account := obj{"email": "me@example.com", "password": "a long password"}
	c.call("POST", "/api/auth/setup", obj{"code": "wrong", "email": "me@example.com", "password": "a long password"}, 401, nil)
	c.call("POST", "/api/auth/setup", obj{"code": setupCode, "email": "me@example.com", "password": "a long password"}, 204, nil)
	c.call("POST", "/api/auth/login", account, 204, nil)
	c.call("GET", "/api/auth/session", nil, 204, nil)

	var buf bytes.Buffer
	png.Encode(&buf, image.NewGray(image.Rect(0, 0, 4, 4)))
	var img obj
	c.call("POST", "/api/admin/images", []byte("<svg onload=alert(1)>"), 422, nil)
	c.call("POST", "/api/admin/images", make([]byte, usecase.MaxImageBytes+1), 413, nil)
	c.call("POST", "/api/admin/images", buf.Bytes(), 201, &img)

	p := obj{"title": "งานใหม่ New", "section": "company", "status": "draft", "clientName": "ชื่อลับ", "hideClient": true, "coverImageId": img["id"],
		"tags": []string{"Go"}, "highlights": []obj{{"title": "a", "detail": "b"}}}
	var made obj
	c.call("POST", "/api/admin/projects", obj{"title": "", "section": "company", "status": "draft"}, 422, nil)
	c.call("POST", "/api/admin/projects", p, 201, &made)
	id, slug := made["id"].(string), made["slug"].(string)
	c.call("GET", "/api/images/"+img["id"].(string), nil, 200, nil)

	c.call("GET", "/api/projects/"+slug, nil, 404, nil) // a draft is not public
	c.call("PATCH", "/api/admin/projects/"+id+"/status", obj{"status": "published"}, 204, nil)
	var seen obj
	c.call("GET", "/api/projects/"+slug, nil, 200, &seen)
	raw, _ := json.Marshal(seen)
	if strings.Contains(string(raw), "ชื่อลับ") || seen["id"] != nil {
		t.Fatalf("private data is public: %s", raw)
	}
	p["hideClient"], p["status"], p["section"] = false, "published", "personal"
	c.call("PUT", "/api/admin/projects/"+id, p, 200, nil)
	c.call("GET", "/api/projects/"+slug, nil, 200, &seen)
	if seen["clientName"] != "ชื่อลับ" || seen["section"] != "personal" {
		t.Fatalf("after update: %v", seen)
	}

	order := func() (slugs, ids []string) {
		var all []obj
		c.call("GET", "/api/admin/projects", nil, 200, &all)
		for _, x := range all {
			if x["section"] == "personal" {
				slugs, ids = append(slugs, x["slug"].(string)), append(ids, x["id"].(string))
			}
		}
		return
	}
	before, ids := order()
	if before[len(before)-1] != slug {
		t.Fatalf("a moved project is not last: %v", before)
	}
	ids[0], ids[len(ids)-1] = ids[len(ids)-1], ids[0]
	c.call("PUT", "/api/admin/projects/order", obj{"section": "personal", "ids": ids}, 204, nil)
	if after, _ := order(); after[0] != slug {
		t.Fatalf("order not changed: %v", after)
	}

	c.call("DELETE", "/api/admin/projects/"+id, nil, 204, nil)
	c.call("DELETE", "/api/admin/projects/"+id, nil, 404, nil)
	c.call("GET", "/api/admin/projects/not-a-uuid", nil, 404, nil)
	c.call("POST", "/api/auth/logout", nil, 204, nil)
	c.call("GET", "/api/admin/projects", nil, 401, nil)
}

func TestRefusesWritesFromOtherSites(t *testing.T) {
	c := start(t)
	req, _ := http.NewRequest("POST", c.base+"/api/auth/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("got %d", res.StatusCode)
	}
}
