package scraper

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/kfurfles/hfa/config"
	env "github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/helpers"
	"github.com/shopspring/decimal"
	"golang.org/x/net/html"
)

type (
	FetchPropertyInput struct {
		Url string
	}
	FetchPropertyOutput struct {
		TextContent string
		HTML        string
		Data        config.Property
	}
)

func (a *Activity) FetchProperty(ctx context.Context, input FetchPropertyInput) (*FetchPropertyOutput, error) {
	doc, err := getDocPage(input.Url)
	if err != nil {
		return nil, fmt.Errorf(
			"scraper: failed to request page. %s: %w", input.Url, err)
	}

	ID := generatePropertyID(input.Url)
	meta := getMeta(input.Url)
	text := getText(doc)
	raw := getRawPage(doc)
	propertyType := getType()
	auctionType := getAuctionType(doc)
	biddingStatus := getBiddingStatus(doc)
	area := getArea(doc)
	startingPrice := getStartingPrice(doc)
	bids := getBid(doc)
	occupancy := getOccupancyStatus(doc)
	location := getLocation(doc)
	images := getImages(doc)

	return &FetchPropertyOutput{
		TextContent: text,
		HTML:        raw,
		Data: config.Property{
			ID:              ID,
			Meta:            meta,
			Type:            propertyType,
			Auction:         auctionType,
			BiddingStatus:   biddingStatus,
			Area:            area,
			StartingPrice:   startingPrice,
			Bids:            bids,
			OccupancyStatus: occupancy,
			Location:        location,
			Images:          images,
		},
	}, nil
}

func getDocPage(url string) (*goquery.Document, error) {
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

	return doc, nil
}

func generatePropertyID(url string) string {
	meta := getMeta(url)
	newUUID := helpers.GenerateUUIDbyText(meta.SourceURL)
	return newUUID.String()
}

func getText(doc *goquery.Document) string {
	element := doc.Find(".page").First()
	if element == nil {
		return "Page content not available"
	}

	content := strings.TrimSpace(element.Text())
	content = strings.ReplaceAll(content, "\t", "")

	re := regexp.MustCompile(`\n+`)
	content = re.ReplaceAllString(content, "\n")

	return content
}

func getRawPage(doc *goquery.Document) string {
	element := doc.Find(".page").First()
	if element == nil {
		return "HTML content not available"
	}

	node := element.Get(0)

	var content string
	buf := &strings.Builder{}
	err := html.Render(buf, node)
	if err != nil {
		return ""
	}

	content = buf.String()
	content = strings.ReplaceAll(content, "\t", "")
	content = strings.ReplaceAll(content, "\n", "")

	return content
}

func getMeta(url string) config.ScraperMeta {
	newUrl := strings.Split(url, "?")[0]
	sourceHash := strings.ReplaceAll(newUrl, env.SITE_SOURCE_BASE_URL, "")
	parts := strings.Split(sourceHash, "/")
	sourceHash = parts[len(parts)-1]

	return config.ScraperMeta{
		Source:     GetScraperSource(),
		SourceURL:  newUrl,
		SourceHash: sourceHash,
		ScrapedAt:  time.Now(),
	}
}

func getType() config.PropertyType {
	return config.PropertyHouse
}

func getAuctionType(doc *goquery.Document) config.AuctionType {
	element := doc.Find(".batch-type").First()
	if element == nil {
		return config.AuctionUnknown
	}

	text := strings.ToLower(element.Text())

	if text == "extrajudicial" {
		return config.AuctionExtrajudicial
	}

	if text == "judicial" {
		return config.AuctionJudicial
	}

	return config.AuctionUnknown
}

func getBiddingStatus(doc *goquery.Document) config.BiddingStatus {
	element := doc.Find(".page-detail").First()

	if element == nil {
		return config.BiddingUnknown
	}

	if element.HasClass("open") {
		return config.BiddingOpen
	}
	if element.HasClass("waiting") {
		return config.BiddingWaiting
	}
	if element.HasClass("closed") {
		return config.BiddingClosed
	}

	return config.BiddingUnknown
}

func getArea(doc *goquery.Document) config.Area {
	sel := doc.Find("h1").First()
	if sel.Length() == 0 {
		return config.Area{SquareMeters: -1}
	}

	text := strings.TrimSpace(sel.Text())
	regex := regexp.MustCompile(`(\d{1,3}(?:\.\d{3})*|\d+)\s*m[²2]`)

	var matches []string

	matches = regex.FindStringSubmatch(text)

	if len(matches) < 2 {
		fullText := doc.Text()
		matches = regex.FindStringSubmatch(fullText)
		if len(matches) < 2 {
			return config.Area{SquareMeters: -1}
		}
	}

	raw := matches[1]

	cleaned := strings.ReplaceAll(raw, ".", "")

	if cleaned == "" {
		return config.Area{SquareMeters: -1}
	}

	parsed, err := strconv.Atoi(cleaned)
	if err != nil {
		return config.Area{SquareMeters: -1}
	}

	return config.Area{SquareMeters: parsed}
}

func getStartingPrice(doc *goquery.Document) config.Money {
	element := doc.Find(".price .value").First()

	if element == nil {
		value, _ := decimal.NewFromString("-1")
		return config.Money{
			Currency: config.UnknownCurrency,
			Amount:   value,
		}
	}

	value := helpers.NormalizeBRLCurrency(element.Text())
	parsedValue, err := decimal.NewFromString(value)

	if err != nil {
		value, _ := decimal.NewFromString("-1")
		return config.Money{
			Currency: config.UnknownCurrency,
			Amount:   value,
		}
	}

	return config.Money{
		Currency: config.UnknownCurrency,
		Amount:   parsedValue,
	}
}

func getBid(doc *goquery.Document) []config.BidRecord {
	elements := doc.Find(".summary-info .instance")

	if elements == nil {
		return []config.BidRecord{}
	}

	bids := make([]config.BidRecord, 0)

	elements.Each(func(i int, s *goquery.Selection) {
		dateEl := s.Find("[class*=\"instance-date\"]").Last()
		valueEl := s.Find(".card-instance-value").First()

		if dateEl == nil || valueEl == nil {
			return
		}

		re := regexp.MustCompile(`(\d{2}/\d{2}/\d{4}\s+às\s+\d{2}:\d{2})`)
		match := re.FindStringSubmatch(dateEl.Text())
		dateStr := ""
		if len(match) > 1 {
			dateStr = match[1]
		}

		dateStr = strings.ReplaceAll(dateStr, "às", "")
		dateStr = strings.TrimSpace(dateStr)

		layout := "02/01/2006 15:04"

		date, err := time.Parse(layout, dateStr)
		if err != nil {
			return
		}

		valueStr := helpers.NormalizeBRLCurrency(valueEl.Text())
		value, err := decimal.NewFromString(valueStr)

		bid := config.BidRecord{
			Date: date,
			Value: config.Money{
				Currency: config.BRL,
				Amount:   value,
			},
		}

		bids = append(bids, bid)
	})

	sort.Slice(bids, func(i, j int) bool {
		return bids[i].Date.Before(bids[j].Date)
	})

	return bids
}

func getOccupancyStatus(doc *goquery.Document) config.OccupancyStatus {
	element := doc.Find(".page .main-info > .row .item").First()

	if element == nil {
		return config.OccupancyUnknown
	}
	text := strings.ToLower(strings.TrimSpace(element.Text()))

	re := regexp.MustCompile(`desocupado`)

	if re.MatchString(text) {
		return config.OccupancyVacant
	}

	element = doc.Find("#tab-description .content").First()
	text = strings.ToLower(strings.TrimSpace(element.Text()))

	re = regexp.MustCompile(`ocupado`)

	if re.MatchString(text) {
		return config.OccupancyOccupied
	}

	return config.OccupancyUnknown
}

func getLocation(doc *goquery.Document) string {
	element := doc.Find(".locality.item .value")
	if element == nil {
		return "UNKNOWN LOCATION"
	}
	text := strings.TrimSpace(element.Text())
	if text == "" {
		return "UNKNOWN LOCATION"
	}

	return text
}

func getImages(doc *goquery.Document) []string {
	mapImages := make(map[string]string)
	doc.Find(".owl-carousel img").Each(func(i int, s *goquery.Selection) {
		if src, exist := s.Attr("src"); exist {
			mapImages[src] = src
		}
	})

	images := make([]string, 0)
	for k := range mapImages {
		images = append(images, k)
	}

	return images
}
