package main

import "html/template"

type page struct {
	Source string
	Target string
}

type architectureStep struct {
	Number      string
	Name        string
	Description string
}

type evidenceItem struct {
	Name        string
	Description string
}

type boundaryItem struct {
	Text string
}

type pilotStep struct {
	Number      string
	Name        string
	Description string
}

type technologyPage struct {
	Slug        string
	Name        string
	Tagline     string
	Description string
	Overview    string
	Layer       string
	Status      string
	Image       string

	MetaTitle       string
	MetaDescription string
	CanonicalPath   string
	SiteURL         string

	Complete bool

	ArchitectureTitle string
	ArchitectureIntro string
	Architecture      []architectureStep

	WorkflowTitle string
	WorkflowIntro string
	Workflow      []architectureStep

	EvidenceTitle string
	EvidenceIntro string
	Evidence      []evidenceItem

	BoundaryTitle string
	BoundaryIntro string
	Boundaries    []boundaryItem

	PilotTitle string
	PilotIntro string
	Pilot      []pilotStep
	PilotCTA   string
}

type contentLink struct {
	Label string
	URL   string
}

type articleSection struct {
	Title      string
	Paragraphs []string
	Points     []string
	HTML       template.HTML
	Links      []contentLink
}

type articleLink struct {
	Title string
	Slug  string
}

type articleContributor struct {
	Name        string
	Affiliation string
}

type study struct {
	ID               string
	Position         int
	Slug             string
	Title            string
	Subtitle         string
	Summary          string
	Category         string
	Status           string
	StatusNote       string
	Version          string
	Baseline         string
	Published        string
	PublishedDisplay string
	Revised          string
	RevisedDisplay   string
	Contribution     string
	Attribution      string
	Organisations    []string
	Contributors     []string
	ArticleURL       string
	CTALabel         string
	PDFURL           string
	DOI              string
	RepositoryURL    string
	PublicVisibility bool

	MetaTitle       string
	MetaDescription string
	CanonicalPath   string
	SiteURL         string
	Sections        []articleSection
}

type studiesPage struct {
	MetaTitle       string
	MetaDescription string
	CanonicalPath   string
	SiteURL         string
	Studies         []study
}

type articlePage struct {
	Slug            string
	Cluster         string
	Position        int
	Title           string
	Subtitle        string
	MetaTitle       string
	MetaDescription string
	Description     string
	Category        string
	Version         string
	Collaboration   string
	Contributors    []articleContributor
	Published       string
	Modified        string
	ReadingTime     string
	CanonicalPath   string
	SiteURL         string
	Related         []articleLink
	Sections        []articleSection

	CollectionTitle string
	CollectionURL   string
}
