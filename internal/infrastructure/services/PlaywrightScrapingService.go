package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/CaioDS/fli_scraping/internal/domain/models"
	"github.com/PuerkitoBio/goquery"
	"github.com/playwright-community/playwright-go"
)

type PlaywrightScrapingService struct {
	playwright *playwright.Playwright
}

func NewPlaywrightScrapingService() *PlaywrightScrapingService {
	if err := playwright.Install(); err != nil {
		log.Fatalf("Could not install playwright: %v\n", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("Could not run playwright: %v\n", err)
	}
	
	return &PlaywrightScrapingService{
		playwright: pw,
	}
}

func (s *PlaywrightScrapingService) Run(osVersion models.OsVersionType) (*[]models.SdkVersion, error) {
	browser, err := s.playwright.Chromium.Launch(
		playwright.BrowserTypeLaunchOptions{
			Headless: playwright.Bool(false),
		},
	)
	if err != nil {
		log.Fatalf("Could not launch browser: %v\n", err)
		return nil, err
	}
	defer browser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60+time.Second)
	defer cancel()

	context, err := browser.NewContext()
	if err != nil {
		log.Fatalf("context error: %v", err)
		return nil, err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		log.Fatalf("page error: %v", err)
		return nil, err
	}

	if _, err := page.Goto(
		"https://docs.flutter.dev/install/archive", 
		playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateNetworkidle,
		},
	); err != nil {
		log.Fatalf("page goto error: %v", err)
		return nil, err
	}

	// Scroll to version table
	_, err = s.scrollToElement(page, "div.tab-content")
	if err != nil {
		log.Fatalf("locate version table error: %v", err)
		return nil, err
	}

	// Select OS system
	err = s.selectOSVersion(page, osVersion)
	if err != nil {
		log.Fatalf("failed to select OS System: %v", err)
		return nil, err
	}
	
	// Scroll to table of version filtered by OS
	html, err := s.scrollToElement(page, "table#downloads-"+osVersion.String()+"-stable")
	if err != nil {
		log.Fatalf("failed to select OS System: %v", err)
		return nil, err
	}
	
	versions, err := s.parseRawVersionsHTML(*html)
	if err != nil {
		log.Fatalf("failed to parse version raw html: %v", err)
		return nil, err
	}

	time.Sleep(4 * time.Second)
	<-ctx.Done()
	
	return versions, nil
}

func (s *PlaywrightScrapingService) scrollToElement(
	page playwright.Page, 
	targetClass string,
) (*string, error) {
	var attemptsLimit = 20
	var scrollStepSize = 1200
	var found bool = false

	//"table#downloads-" + osVersionType.String() + "-stable"

	for attempt := 0; attempt < attemptsLimit; attempt++ {
		foundElements, err := page.Locator(targetClass).Count()
		if err != nil {
			log.Fatalf("locator count error: %v", err)
		}
		if foundElements > 0 {
			visible, err := page.Locator(targetClass).First().IsVisible()
			if err != nil {
				log.Fatalf("locator is visible error: %v", err)
			}
			if visible {
				found = true
				break
			}
		}

		_, err = page.Evaluate(fmt.Sprintf(`
			() => {
				window.scrollBy(0, %d);
				return { y: window.scrollY, h: document.body.scrollHeight };
			}
		`, scrollStepSize))
		if err != nil {
			log.Fatalf("evaluate error: %v", err)
		}

		time.Sleep(400 * time.Millisecond)
	}
	if !found {
		return nil, fmt.Errorf("target not found")
	}

	if err := page.Locator(targetClass).First().ScrollIntoViewIfNeeded(); err != nil {
		log.Fatalf("scroll into view if needed error: %v", err)
	}

	html, err := page.Locator(targetClass).First().InnerHTML()
	if err != nil {
		log.Fatalf("inner html error: %v", err)
	}

	return &html, nil
}

func (s *PlaywrightScrapingService) selectOSVersion(
	page playwright.Page, 
	osVersionType models.OsVersionType,
) error {
	var targetClass = "a.nav-link"
	var selectorClass = `[data-tab-save-id="`+osVersionType.String()+`"]`

	fmt.Println("Selecting OS version:", osVersionType.String())
	foundElement := page.Locator(targetClass+selectorClass).First()

	err := foundElement.Click()
	if err != nil {
		log.Fatalf("click error: %v", err)
		return err
	}
	
	return nil
}

func (s *PlaywrightScrapingService) parseRawVersionsHTML(
	html string,
) (*[]models.SdkVersion, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatalf("Error to convert HTML to String.Reader, error: %v", err)
		return nil, err
	}

	var versions []models.SdkVersion

	doc.Find("a").FilterFunction(func(i int, s *goquery.Selection) bool {
		content := s.Text()
		if content != "Attestation bundle" {
			return true
		}
		return false
	}).Each(func(i int, s *goquery.Selection) {
		link, exists := s.Attr("href")
		if exists == true {
			version := s.Text()
			
			sdkVersion := &models.SdkVersion{
				Version: version,
				Url: link,
			}
			versions = append(versions, *sdkVersion)
		}
	})

	return &versions, nil
}

//table id="downloads-linux-stable"
//table id="downloads-windows-stable"
//table id="downloads-macos-stable"