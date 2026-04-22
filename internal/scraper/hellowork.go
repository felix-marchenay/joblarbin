package scraper

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/google/uuid"
)

const helloworkBase = "https://www.hellowork.com"

type HelloWorkJobSearcher struct {
	client *http.Client
}

func NewHelloWorkJobSearcher() *HelloWorkJobSearcher {
	return &HelloWorkJobSearcher{client: &http.Client{}}
}

func (h *HelloWorkJobSearcher) Search(what, where string) ([]JobPosting, error) {
	searchURL := fmt.Sprintf(
		"%s/fr-fr/emploi/recherche.html?k=%s&k_autocomplete=&l=%s&l_autocomplete=&st=relevance&msa=0&ray=20&d=all",
		helloworkBase,
		url.QueryEscape(what),
		url.QueryEscape(where),
	)

	req, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hellowork: unexpected status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var postings []JobPosting
	doc.Find(`a[data-cy="offerTitle"]`).Each(func(_ int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		title, _ := s.Attr("title")
		ariaLabel, _ := s.Attr("aria-label")

		externalID := strings.TrimSuffix(path.Base(href), ".html")
		jobTitle, company := splitTitleCompany(title)
		location := extractLocation(ariaLabel)

		postings = append(postings, JobPosting{
			ID:         uuid.New(),
			ExternalID: externalID,
			Source:     "hellowork",
			URL:        helloworkBase + href,
			Title:      jobTitle,
			Company:    company,
			Location:   location,
		})
	})

	return postings, nil
}

// splitTitleCompany splits "Job Title - Company Name" on the last " - ".
func splitTitleCompany(s string) (title, company string) {
	i := strings.LastIndex(s, " - ")
	if i == -1 {
		return s, ""
	}
	return s[:i], s[i+3:]
}

// extractLocation parses the aria-label to find the location after "à " and before ", chez".
func extractLocation(ariaLabel string) string {
	const afterA = " à "
	const beforeChez = ", chez"

	start := strings.Index(ariaLabel, afterA)
	if start == -1 {
		return ""
	}
	start += len(afterA)

	end := strings.Index(ariaLabel[start:], beforeChez)
	if end == -1 {
		return ariaLabel[start:]
	}
	return ariaLabel[start : start+end]
}
