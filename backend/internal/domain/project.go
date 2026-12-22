// Package domain holds the business entities and the rules that are always
// true about them. It imports nothing from the other layers.
package domain

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Section is the part of the public page a project appears in.
type Section string

const (
	SectionCompany  Section = "company"
	SectionPersonal Section = "personal"
)

func (s Section) Valid() bool { return s == SectionCompany || s == SectionPersonal }

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
)

func (s Status) Valid() bool { return s == StatusDraft || s == StatusPublished }

// Highlight is one thing that was done, or one feature, on the detail page.
type Highlight struct {
	Title  string
	Detail string
}

type Project struct {
	ID           string
	Slug         string
	Section      Section
	Status       Status
	Position     int
	Title        string
	Summary      string
	Organization string
	Period       string
	Role         string
	Overview     string
	Highlights   []Highlight
	Tags         []string
	ClientName   string
	HideClient   bool
	WebsiteURL   string
	GithubURL    string
	CoverImageID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// PublicClientName is the client name visitors may see: empty while hidden.
func (p Project) PublicClientName() string {
	if p.HideClient {
		return ""
	}
	return p.ClientName
}

const (
	maxHighlights = 20
	maxTags       = 20
)

// Normalize trims text and drops empty tags and highlights.
func (p *Project) Normalize() {
	for _, s := range []*string{&p.Title, &p.Summary, &p.Organization, &p.Period, &p.Role, &p.Overview, &p.ClientName, &p.WebsiteURL, &p.GithubURL} {
		*s = strings.TrimSpace(*s)
	}
	tags := make([]string, 0, len(p.Tags))
	seen := map[string]bool{}
	for _, t := range p.Tags {
		t = strings.TrimSpace(t)
		if t != "" && !seen[strings.ToLower(t)] {
			seen[strings.ToLower(t)] = true
			tags = append(tags, t)
		}
	}
	p.Tags = tags
	hs := make([]Highlight, 0, len(p.Highlights))
	for _, h := range p.Highlights {
		h.Title, h.Detail = strings.TrimSpace(h.Title), strings.TrimSpace(h.Detail)
		if h.Title != "" || h.Detail != "" {
			hs = append(hs, h)
		}
	}
	p.Highlights = hs
}

// Validate reports every broken rule at once, keyed by field name.
func (p Project) Validate() error {
	f := map[string]string{}
	if p.Title == "" {
		f["title"] = "กรุณาใส่ชื่อโปรเจกต์"
	}
	limit := func(field, v string, max int) {
		if utf8.RuneCountInString(v) > max {
			f[field] = "ข้อความยาวเกินไป"
		}
	}
	limit("title", p.Title, 150)
	limit("summary", p.Summary, 300)
	limit("organization", p.Organization, 120)
	limit("period", p.Period, 60)
	limit("role", p.Role, 120)
	limit("overview", p.Overview, 5000)
	limit("clientName", p.ClientName, 150)
	if !p.Section.Valid() {
		f["section"] = "กรุณาเลือกส่วนที่จะแสดง"
	}
	if !p.Status.Valid() {
		f["status"] = "สถานะไม่ถูกต้อง"
	}
	if len(p.Tags) > maxTags {
		f["tags"] = "ใส่เทคโนโลยีได้ไม่เกิน 20 รายการ"
	}
	for _, t := range p.Tags {
		limit("tags", t, 40)
	}
	if len(p.Highlights) > maxHighlights {
		f["highlights"] = "ใส่ได้ไม่เกิน 20 ข้อ"
	}
	for _, h := range p.Highlights {
		limit("highlights", h.Title, 120)
		limit("highlights", h.Detail, 600)
	}
	if !webURL(p.WebsiteURL) {
		f["websiteUrl"] = "ลิงก์ต้องขึ้นต้นด้วย https:// หรือ http://"
	}
	if !webURL(p.GithubURL) {
		f["githubUrl"] = "ลิงก์ต้องขึ้นต้นด้วย https:// หรือ http://"
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

// webURL accepts an empty value or an absolute http(s) address, so that a
// link such as "javascript:..." never reaches the page.
func webURL(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && len(s) <= 500
}
