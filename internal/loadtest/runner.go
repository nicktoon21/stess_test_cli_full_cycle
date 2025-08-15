package loadtest

import (
	"net/http"
	"sync"
	"time"
)

// Runner gerencia a execução dos testes de carga
type Runner struct {
	url           string
	totalRequests int
	concurrency   int
	client        *http.Client
}

func NewRunner(url string, totalRequests, concurrency int) *Runner {
	return &Runner{
		url:           url,
		totalRequests: totalRequests,
		concurrency:   concurrency,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (r *Runner) Run() (*Report, error) {
	startTime := time.Now()

	resultChan := make(chan *RequestResult, r.totalRequests)
	semaphore := make(chan struct{}, r.concurrency)
	var wg sync.WaitGroup

	for i := 0; i < r.totalRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			//Controle de concorrência
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			result := r.executeRequest()
			resultChan <- result
		}()
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var results []*RequestResult
	for result := range resultChan {
		results = append(results, result)
	}

	endTime := time.Now()

	report := r.generateReport(results, startTime, endTime)
	return report, nil
}

func (r *Runner) executeRequest() *RequestResult {
	startTime := time.Now()

	req, err := http.NewRequest("GET", r.url, nil)
	if err != nil {
		return &RequestResult{
			StatusCode: 0,
			Duration:   time.Since(startTime),
			Error:      err.Error(),
		}
	}

	// Adicionar apenas o header básico
	req.Header.Set("User-Agent", "StressTest/1.0")
	resp, err := r.client.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		return &RequestResult{
			StatusCode: 0,
			Duration:   duration,
			Error:      err.Error(),
		}
	}
	defer resp.Body.Close()

	return &RequestResult{
		StatusCode: resp.StatusCode,
		Duration:   duration,
		Error:      "",
	}
}
