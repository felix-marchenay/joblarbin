package scraper

import "github.com/google/uuid"

type JobPosting struct {
	ID         uuid.UUID
	ExternalID string
	Source     string
	URL        string
	Title      string
	Company    string
	Location   string
	RawContent string
	SalaryMin  *int
	SalaryMax  *int
}

type JobSearcher interface {
	Search(what, where string) ([]JobPosting, error)
}
