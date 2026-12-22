package httpapi

import "github.com/nuttapong111/resume/backend/internal/domain"

type highlightDTO struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// projectDTO is what a visitor gets.
type projectDTO struct {
	Slug         string         `json:"slug"`
	Section      string         `json:"section"`
	Title        string         `json:"title"`
	Summary      string         `json:"summary"`
	Organization string         `json:"organization"`
	Period       string         `json:"period"`
	Role         string         `json:"role"`
	Overview     string         `json:"overview"`
	Highlights   []highlightDTO `json:"highlights"`
	Tags         []string       `json:"tags"`
	ClientName   string         `json:"clientName"`
	WebsiteURL   string         `json:"websiteUrl"`
	GithubURL    string         `json:"githubUrl"`
	CoverImageID string         `json:"coverImageId"`
}

// adminProjectDTO adds what only the owner may see.
type adminProjectDTO struct {
	projectDTO
	ID         string `json:"id"`
	Status     string `json:"status"`
	HideClient bool   `json:"hideClient"`
}

func toPublic(p domain.Project) projectDTO {
	d := projectDTO{Slug: p.Slug, Section: string(p.Section), Title: p.Title, Summary: p.Summary, Organization: p.Organization, Period: p.Period,
		Role: p.Role, Overview: p.Overview, Highlights: []highlightDTO{}, Tags: append([]string{}, p.Tags...), ClientName: p.PublicClientName(),
		WebsiteURL: p.WebsiteURL, GithubURL: p.GithubURL, CoverImageID: p.CoverImageID}
	for _, h := range p.Highlights {
		d.Highlights = append(d.Highlights, highlightDTO(h))
	}
	return d
}

func toAdmin(p domain.Project) adminProjectDTO {
	d := adminProjectDTO{projectDTO: toPublic(p), ID: p.ID, Status: string(p.Status), HideClient: p.HideClient}
	d.ClientName = p.ClientName
	return d
}

func (d adminProjectDTO) toDomain() domain.Project {
	p := domain.Project{Section: domain.Section(d.Section), Status: domain.Status(d.Status), Title: d.Title, Summary: d.Summary,
		Organization: d.Organization, Period: d.Period, Role: d.Role, Overview: d.Overview, Tags: d.Tags, ClientName: d.ClientName,
		HideClient: d.HideClient, WebsiteURL: d.WebsiteURL, GithubURL: d.GithubURL, CoverImageID: d.CoverImageID}
	for _, h := range d.Highlights {
		p.Highlights = append(p.Highlights, domain.Highlight(h))
	}
	return p
}

func mapAll[A, B any](in []A, f func(A) B) []B {
	out := make([]B, 0, len(in))
	for _, a := range in {
		out = append(out, f(a))
	}
	return out
}
