package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"stress_test/internal/loadtest"
)

var (
	url         string
	requests    int
	concurrency int
)

var rootCmd = &cobra.Command{
	Use:   "stress_test",
	Short: "Sistema CLI para testes de carga em serviços web",
	Long: `Sistema CLI para realizar testes de carga em serviços web.
	
Permite especificar a URL do serviço, número total de requests e quantidade de chamadas simultâneas.
Gera um relatório detalhado com estatísticas dos testes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if url == "" {
			return fmt.Errorf("URL é obrigatória")
		}
		if requests <= 0 {
			return fmt.Errorf("número de requests deve ser maior que 0")
		}
		if concurrency <= 0 {
			return fmt.Errorf("concorrência deve ser maior que 0")
		}
		if concurrency > requests {
			return fmt.Errorf("concorrência não pode ser maior que o número total de requests")
		}

		// Executar o teste de carga
		runner := loadtest.NewRunner(url, requests, concurrency)
		report, err := runner.Run()
		if err != nil {
			return fmt.Errorf("erro ao executar teste de carga: %w", err)
		}

		// Exibir relatório
		report.Print()
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVarP(&url, "url", "u", "", "URL do serviço a ser testado (obrigatório)")
	rootCmd.Flags().IntVarP(&requests, "requests", "r", 0, "Número total de requests (obrigatório)")
	rootCmd.Flags().IntVarP(&concurrency, "concurrency", "c", 0, "Número de chamadas simultâneas (obrigatório)")

	rootCmd.MarkFlagRequired("url")
	rootCmd.MarkFlagRequired("requests")
	rootCmd.MarkFlagRequired("concurrency")
}
