package loadtest

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// RequestResult representa o resultado de um request individual
type RequestResult struct {
	StatusCode int
	Duration   time.Duration
	Error      string
}

// Report representa o relatório final dos testes de carga
type Report struct {
	URL                string
	TotalRequests      int
	SuccessfulRequests int
	FailedRequests     int
	TotalDuration      time.Duration
	AverageDuration    time.Duration
	MinDuration        time.Duration
	MaxDuration        time.Duration
	StatusCodes        map[int]int
	Errors             []string
	StartTime          time.Time
	EndTime            time.Time
}

func (r *Report) Print() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("RELATÓRIO DO TESTE DE CARGA")
	fmt.Println(strings.Repeat("=", 60))

	fmt.Printf("URL testada: %s\n", r.URL)
	fmt.Printf("Tempo total de execução: %v\n", r.TotalDuration)
	fmt.Printf("Requests realizados: %d\n", r.TotalRequests)
	fmt.Printf("Requests com sucesso (HTTP 200): %d\n", r.SuccessfulRequests)
	fmt.Printf("Requests com falha: %d\n", r.FailedRequests)

	fmt.Printf("\nEstatísticas de duração:\n")
	fmt.Printf("  Média: %v\n", r.AverageDuration)
	fmt.Printf("  Mínima: %v\n", r.MinDuration)
	fmt.Printf("  Máxima: %v\n", r.MaxDuration)

	fmt.Printf("\nDistribuição de códigos de status HTTP:\n")

	// Ordenar códigos de status para exibição consistente
	var statusCodes []int
	for statusCode := range r.StatusCodes {
		statusCodes = append(statusCodes, statusCode)
	}
	sort.Ints(statusCodes)

	for _, statusCode := range statusCodes {
		count := r.StatusCodes[statusCode]
		fmt.Printf("  HTTP %d: %d requests\n", statusCode, count)
	}

	if len(r.Errors) > 0 {
		fmt.Printf("\nErros encontrados:\n")
		for _, err := range r.Errors {
			fmt.Printf("  - %s\n", err)
		}
	}

	fmt.Println(strings.Repeat("=", 60))
}

func (r *Runner) generateReport(results []*RequestResult, startTime, endTime time.Time) *Report {
	report := &Report{
		URL:           r.url,
		TotalRequests: len(results),
		TotalDuration: endTime.Sub(startTime),
		StartTime:     startTime,
		EndTime:       endTime,
		StatusCodes:   make(map[int]int),
		Errors:        make([]string, 0),
	}

	var totalDuration time.Duration
	var minDuration, maxDuration time.Duration
	first := true

	for _, result := range results {
		// Contar códigos de status
		if result.StatusCode == 200 {
			report.SuccessfulRequests++
		} else {
			report.FailedRequests++
		}

		report.StatusCodes[result.StatusCode]++

		// Coletar erros
		if result.Error != "" {
			report.Errors = append(report.Errors, result.Error)
		}

		// Calcular estatísticas de duração
		totalDuration += result.Duration

		if first {
			minDuration = result.Duration
			maxDuration = result.Duration
			first = false
		} else {
			if result.Duration < minDuration {
				minDuration = result.Duration
			}
			if result.Duration > maxDuration {
				maxDuration = result.Duration
			}
		}
	}

	if len(results) > 0 {
		report.AverageDuration = totalDuration / time.Duration(len(results))
	}
	report.MinDuration = minDuration
	report.MaxDuration = maxDuration

	return report
}
