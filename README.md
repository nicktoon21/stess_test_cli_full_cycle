# Stress Test - Sistema CLI para Testes de Carga

Sistema CLI desenvolvido em Go para realizar testes de carga em serviços web. Permite especificar a URL do serviço, número total de requests e quantidade de chamadas simultâneas.

## Funcionalidades

- ✅ Execução de testes de carga com controle de concorrência
- ✅ Relatório detalhado com estatísticas de performance
- ✅ Suporte a HTTPS
- ✅ Headers HTTP realistas
- ✅ Controle de timeout para requests
- ✅ Distribuição automática de carga

## Requisitos

- Go 1.21 ou superior
- Docker (opcional, para execução via container)

## Instalação e Uso

### Execução Local

1. Clone o repositório:

```bash
git clone <url-do-repositorio>
cd stress_test
```

2. Instale as dependências:

```bash
go mod tidy
```

3. Execute o teste de carga:

```bash
go run . --url=http://exemplo.com --requests=1000 --concurrency=10
```

### Execução via Docker

1. Construa a imagem:

```bash
docker build -t stress_test .
```

2. Execute o teste:

```bash
docker run stress_test --url=http://exemplo.com --requests=1000 --concurrency=10
```

### Comandos Make

O projeto inclui um Makefile com comandos úteis:

```bash
make build          # Compila a aplicação
make clean          # Remove arquivos de build
make test           # Executa teste de exemplo local
make test-docker    # Executa teste de exemplo via Docker
make docker-build   # Constrói a imagem Docker
```

## Parâmetros

- `--url` ou `-u`: URL do serviço a ser testado (obrigatório)
- `--requests` ou `-r`: Número total de requests (obrigatório)
- `--concurrency` ou `-c`: Número de chamadas simultâneas (obrigatório)

## Exemplos de Uso

### Teste básico

```bash
go run . --url=https://httpbin.org/get --requests=100 --concurrency=5
```

### Teste com alta concorrência

```bash
go run . --url=https://api.exemplo.com --requests=10000 --concurrency=100
```

### Teste via Docker

```bash
docker run stress_test --url=http://google.com --requests=1000 --concurrency=10
```

### Usando Makefile

```bash
make test           # Teste local com httpbin.org
make test-docker    # Teste via Docker com httpbin.org
```

## Relatório Gerado

O sistema gera um relatório detalhado contendo:

- **Tempo total de execução**
- **Quantidade total de requests realizados**
- **Quantidade de requests com sucesso (HTTP 200)**
- **Quantidade de requests com falha**
- **Estatísticas de duração** (média, mínima, máxima)
- **Distribuição de códigos de status HTTP**
- **Lista de erros encontrados**

## Exemplo de Saída

```
============================================================
RELATÓRIO DO TESTE DE CARGA
============================================================
URL testada: https://httpbin.org/get
Tempo total de execução: 2.5s
Requests realizados: 100
Requests com sucesso (HTTP 200): 95
Requests com falha: 5

Estatísticas de duração:
  Média: 25ms
  Mínima: 15ms
  Máxima: 150ms

Distribuição de códigos de status HTTP:
  HTTP 200: 95 requests
  HTTP 500: 3 requests
  HTTP 0: 2 requests

Erros encontrados:
  - connection refused
  - timeout
============================================================
```

## Arquitetura

O sistema é composto por:

- **`cmd/root.go`**: Comando CLI principal usando Cobra
- **`internal/loadtest/runner.go`**: Executor dos testes de carga
- **`internal/loadtest/types.go`**: Estruturas de dados e relatórios
- **`main.go`**: Ponto de entrada da aplicação

## Características Técnicas

- **Concorrência controlada**: Usa semáforos para limitar requests simultâneos
- **Workers assíncronos**: Cada request é executado em uma goroutine separada
- **Timeout configurável**: 30 segundos por request
- **Headers realistas**: Simula um navegador real
- **Tratamento de erros**: Captura e reporta erros de conexão e timeout

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.
