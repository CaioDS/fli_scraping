package services

import (
	"fmt"

	"github.com/gocolly/colly"
)

type VersionScrapingService struct {
	collector *colly.Collector
}

func NewScrapingService() *VersionScrapingService {
	collector := colly.NewCollector(
        colly.AllowedDomains("docs.flutter.dev"),
    )

	instance := &VersionScrapingService{
		collector: collector,
	}

	instance.setup()
	return instance
}

func (s *VersionScrapingService) setup() {
	s.collector.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting: ", r.URL)
	})

	s.collector.OnError(func (_ *colly.Response, err error) {
		fmt.Println("Something went wrong: ", err)
	})

	s.collector.OnResponse(func(r *colly.Response) {
		fmt.Println("Page visited: ", r.Request.URL)
	})

	s.collector.OnHTML("a", func(e *colly.HTMLElement) {
		fmt.Printf("%v", e.Attr("href"))
	})

	s.collector.OnScraped(func (r *colly.Response) {
		fmt.Println(r.Request.URL, " scraped!")
	})
}

func (s *VersionScrapingService) Run() {
	err := s.collector.Visit("https://docs.flutter.dev/install/archive")
	if err != nil {
		fmt.Println("ERROR", err)
	}
}
