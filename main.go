package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"sync"
	"time"
)

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
}

type Result struct {
	URL          string        `json:"url"`
	Status       int           `json:"status"`
	Title        string        `json:"title"`
	ResponseTime time.Duration `json:"response_time"`
}

func readUrls(filename string) ([]string, error) {
	file, err := os.Open(filename)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		urls = append(urls, scanner.Text())
	}

	return urls, scanner.Err()
}

func fetch(url string) Result {

	start := time.Now()

	resp, err := httpClient.Get(url)

	if err != nil {
		fmt.Println("Error fetching :", err)
		return Result{URL: url, Title: "Request failes"}
	}

	defer resp.Body.Close()

	duration := time.Since(start)

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return Result{URL: url, Status: resp.StatusCode, Title: "Read Failed"}
	}

	titleRegex := regexp.MustCompile(`<title>(.*?)</title>`)
	matches := titleRegex.FindStringSubmatch(string(body))

	title := "Not Found"

	if len(matches) > 1 {
		title = matches[1]
	}

	// fmt.Println(url, " -> ", resp.StatusCode, " Title ", title, " : ", duration)
	return Result{
		URL:          url,
		Status:       resp.StatusCode,
		Title:        title,
		ResponseTime: duration,
	}
}

func worker(jobs <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for url := range jobs {
		results <- fetch(url)
	}
}

func main() {

	if len(os.Args) < 3 {
		fmt.Println("Usage : go run main.go urls.txt results.json")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	urls, err := readUrls(inputFile)

	if err != nil {
		fmt.Println("Error reading file", err)
		return
	}

	var wg sync.WaitGroup

	jobs := make(chan string, len(urls))
	results := make(chan Result, len(urls))

	workersCount := 3
	for i := 0; i < workersCount; i++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	for _, url := range urls {
		jobs <- url
	}

	close(jobs)
	wg.Wait()

	close(results)

	var allResults []Result

	for r := range results {
		allResults = append(allResults, r)
	}

	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].ResponseTime < allResults[j].ResponseTime
	})

	file, err := os.Create(outputFile)

	if err != nil {
		fmt.Println("Error creating file", err)
		return
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	encoder.Encode(allResults)

	fmt.Println("Results saved to ", outputFile)
}
