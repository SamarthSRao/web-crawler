package crawler

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gocolly/colly/v2"
	"github.com/gorilla/mux"
)

type Engine struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Price    string `json:"price"`
	Shipping string `json:"shipping"`
	Img      string `json:"img"`
	Grade    string `json:"grade"`
}

var engines []Engine

func CrawlForEngines(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	vin := vars["vin"]
	log.Printf("Starting crawl for VIN: %s", vin)

	c := colly.NewCollector(
		colly.AllowURLRevisit(),
		colly.MaxDepth(100),
	)

	// Set up the callbacks before making requests
	c.OnHTML("div[class=searchColOne]", func(h *colly.HTMLElement) {
		log.Println("Found searchColOne div:", h.Text)
		// Process the HTML element here
	})

	c.OnRequest(func(r *colly.Request) {
		log.Println("Visiting", r.URL.String())
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Something went wrong at %s: %v", r.Request.URL.String(), err)
	})

	c.OnResponse(func(r *colly.Response) {
		log.Printf("Visited %s with status code %d", r.Request.URL.String(), r.StatusCode)
	})

	c.OnScraped(func(r *colly.Response) {
		log.Println("Finished scraping", r.Request.URL)
	})

	// Use c.PostMultipart because the website's form likely requires this format
	targetURL := "https://www.hollanderparts.com/Home"

	// Make the POST request with form data
	err := c.PostMultipart(targetURL, map[string][]byte{
		"hdnVIN": []byte(vin),
	})

	if err != nil {
		log.Printf("Error making POST request: %v", err)
		http.Error(w, "Failed to crawl website", http.StatusInternalServerError)
		return
	}

	// Wait for all requests to complete
	c.Wait()

	fmt.Fprintf(w, "Crawling completed for VIN: %s. Check logs for results.", vin)
}
