package scraper

import (
	"fmt"
	"net/http"

	"github.com/PuerkitoBio/goquery"
	env "github.com/kfurfles/hfa/config"
)

type (
	FetchLinksOutput struct {
		Links []string
	}
)

type pageInfo struct {
	items    []string
	hasNext  bool
	nextPage string
}

func (a *Activity) FetchLinks() (*FetchLinksOutput, error) {
	urls, err := getAllPropertyPageLinks()

	if err != nil {
		return nil, err
	}
	return &FetchLinksOutput{
		Links: urls,
	}, nil
}

func getAllPropertyPageLinks() ([]string, error) {
	currentUrl := env.SITE_SOURCE_BASE_URL
	isEnd := false
	output := make([]string, 0)

	for {
		resp, err := getPageInfo(currentUrl)

		if err != nil {
			return output, fmt.Errorf("scraper: failed to populate lista: %w", err)
		}

		output = append(output, resp.items...)

		currentUrl = resp.nextPage
		isEnd = resp.hasNext

		if !isEnd {
			break
		}
	}

	return output, nil
}

func getPageInfo(url string) (*pageInfo, error) {
	response := pageInfo{
		items:    make([]string, 0),
		hasNext:  false,
		nextPage: "",
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("scraper: failed to create request client: %v", err)
	}
	req.Header.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Expires", "0")

	client := &http.Client{}
	res, err := client.Do(req)

	if err != nil {
		return nil, fmt.Errorf(
			"scraper: failed to request page %s: %w", url, err)
	}

	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("scraper: status code error %d %s", res.StatusCode, res.Status)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)

	if err != nil {
		return nil, fmt.Errorf("scraper: failed to parse page %s DOM: %w", url, err)
	}

	doc.Find(".cards.with-sorter [data-key] a.card-image").Each(func(i int, s *goquery.Selection) {
		url, exist := s.Attr("href")
		if exist {
			response.items = append(response.items, url)
		}
	})

	next := doc.Find(".pagination .next a").First()

	if next != nil {
		url, exist := next.Attr("href")

		if exist {
			response.nextPage = url
			response.hasNext = true

			return &response, nil
		}
	}

	return &response, nil
}
