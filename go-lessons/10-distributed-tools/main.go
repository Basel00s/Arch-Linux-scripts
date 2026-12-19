package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type CheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      error
}

func check(ctx context.Context, client *http.Client, url string) CheckResult {
	start := time.Now()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return CheckResult{URL: url, Duration: time.Since(start), Error: err}
	}

	response, err := client.Do(request)
	if err != nil {
		return CheckResult{URL: url, Duration: time.Since(start), Error: err}
	}
	defer response.Body.Close()

	return CheckResult{
		URL:        url,
		StatusCode: response.StatusCode,
		Duration:   time.Since(start),
	}
}

func main() {
	urls := []string{
		"https://example.com",
		"https://go.dev",
		"https://httpstat.us/503",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 3 * time.Second}
	results := make(chan CheckResult, len(urls))

	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			results <- check(ctx, client, target)
		}(url)
	}

	wg.Wait()
	close(results)

	for result := range results {
		if result.Error != nil {
			fmt.Printf("%s: error: %v\n", result.URL, result.Error)
			continue
		}

		output, err := json.Marshal(struct {
			URL        string        `json:"url"`
			StatusCode int           `json:"status_code"`
			Duration   time.Duration `json:"duration_ns"`
		}{
			URL:        result.URL,
			StatusCode: result.StatusCode,
			Duration:   result.Duration,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(string(output))
	}
}
