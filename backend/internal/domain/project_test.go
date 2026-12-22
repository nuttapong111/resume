package domain

import (
	"errors"
	"testing"
)

func valid() Project {
	return Project{Title: "งาน", Section: SectionCompany, Status: StatusDraft}
}

func TestValidate(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatalf("valid project refused: %v", err)
	}
	cases := map[string]func(*Project){
		"title":      func(p *Project) { p.Title = "" },
		"section":    func(p *Project) { p.Section = "other" },
		"status":     func(p *Project) { p.Status = "" },
		"websiteUrl": func(p *Project) { p.WebsiteURL = "javascript:alert(1)" },
		"githubUrl":  func(p *Project) { p.GithubURL = "github.com/x" },
	}
	for field, breakIt := range cases {
		p := valid()
		breakIt(&p)
		var v *ValidationError
		if err := p.Validate(); !errors.As(err, &v) || v.Fields[field] == "" {
			t.Errorf("%s: got %v", field, err)
		}
	}
}

func TestNormalizeDropsEmptyAndRepeated(t *testing.T) {
	p := Project{Title: " x ", Tags: []string{"Go", " ", "go", "Vue"}, Highlights: []Highlight{{}, {Title: " a "}}}
	p.Normalize()
	if p.Title != "x" || len(p.Tags) != 2 || len(p.Highlights) != 1 || p.Highlights[0].Title != "a" {
		t.Fatalf("got %+v", p)
	}
}

func TestHiddenClientIsNotPublic(t *testing.T) {
	p := Project{ClientName: "ลูกค้า", HideClient: true}
	if p.PublicClientName() != "" {
		t.Fatal("hidden client name is visible")
	}
	p.HideClient = false
	if p.PublicClientName() != "ลูกค้า" {
		t.Fatal("client name is missing")
	}
}
