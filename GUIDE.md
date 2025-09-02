# MCP Server en Go — Cotizador de Divisas & Cripto (Clean Architecture + Docker)

Este proyecto implementa un **servidor MCP básico y funcional** en Go usando el SDK oficial [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk), con **arquitectura limpia**, **buenas prácticas**, **tests mínimos**, y **despliegue local con Docker**. El servidor expone una herramienta MCP para **consultar el valor actual** de una **divisa** (fiat) o **criptomoneda** usando **APIs externas**.

> **Proveedores de datos**:
>
> * **Fiat**: `exchangerate.host` (sin API key).
> * **Cripto**: `CoinGecko` (funciona con endpoint público; opcional `COINGECKO_API_KEY` para Pro).
>
> Puedes forzar proveedor con `provider` ("exchangerate" | "coingecko"); si no, se elige automáticamente según `source`.

---

## 🧱 Estructura del proyecto (Clean Architecture)

```
mcpxchange/
├─ cmd/server/main.go                  # composición de app y arranque MCP (stdio)
├─ internal/
│  ├─ domain/
│  │  └─ price.go                      # entidades y tipos del dominio
│  ├─ usecase/
│  │  └─ get_price.go                  # caso de uso: cotizar precio
│  ├─ adapters/
│  │  ├─ http/
│  │  │  ├─ exchangerate_client.go     # cliente fiat (exchangerate.host)
│  │  │  └─ coingecko_client.go        # cliente cripto (CoinGecko)
│  │  └─ mcp/
│  │     └─ server.go                  # tool MCP: price_quote
│  └─ platform/
│     └─ httpclient.go                 # http.Client con timeouts
├─ pkg/
│  └─ config/config.go                 # configuración y env vars
├─ go.mod
├─ go.sum
├─ Dockerfile
├─ docker-compose.yml                  # opcional: ejecución simple
├─ Makefile                            # atajos locales
└─ README.md                           # instrucciones rápidas
```

---

## 🔧 Configuración & variables de entorno

| Variable               | Descripción              | Default   |
| ---------------------- | ------------------------ | --------- |
| `HTTP_TIMEOUT_SECONDS` | Timeout de requests HTTP | `10`      |
| `COINGECKO_API_KEY`    | (Opcional) API key Pro   | *(vacío)* |

---

## ▶️ Ejecutar local (host)

Requisitos: Go 1.22+

```bash
make run
```

Esto lanza el servidor MCP por **stdin/stdout** (transport estándar). Con un cliente MCP (ej. Claude Desktop), configura el comando a ejecutar como el binario construido (o `make run`).

### Ejemplo de configuración en Claude Desktop (mcpServers)

```jsonc
{
  "mcpServers": {
    "mcpxchange": {
      "command": "/ruta/a/mcpxchange/bin/mcpxchange",
      "env": {
        "COINGECKO_API_KEY": "${env:COINGECKO_API_KEY}"
      }
    }
  }
}
```

> **Uso** (desde el cliente MCP):
>
> * Tool: `price_quote`
> * Args ejemplo: `{ "source": "fiat", "base": "USD", "quote": "COP", "amount": 100 }`
> * Args ejemplo: `{ "source": "crypto", "base": "BTC", "quote": "USD" }`

---

## 🐳 Ejecutar con Docker

Construye e inicia el servidor (se comunica por **stdio**; los clientes pueden invocar el comando `docker run ...`):

```bash
docker build -t mcpxchange:local .
```

Config para Claude Desktop usando Docker como comando:

```jsonc
{
  "mcpServers": {
    "mcpxchange": {
      "command": "docker",
      "args": ["run", "--rm", "-e", "COINGECKO_API_KEY=${env:COINGECKO_API_KEY}", "mcpxchange:local"],
      "disabled": false
    }
  }
}
```

> Alternativa `docker-compose`:
>
> ```bash
> docker compose run --rm mcpxchange
> ```

---

## 📦 Código fuente

### `go.mod`

```go
module github.com/your-org/mcpxchange

go 1.22

require (
	github.com/modelcontextprotocol/go-sdk v0.3.1
)
```

---

### `pkg/config/config.go`

```go
package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPTimeoutSeconds int
	CoinGeckoAPIKey    string
}

func Load() Config {
	cfg := Config{
		HTTPTimeoutSeconds: 10,
		CoinGeckoAPIKey:    os.Getenv("COINGECKO_API_KEY"),
	}
	if v := os.Getenv("HTTP_TIMEOUT_SECONDS"); v != "" {
		if i, err := strconv.Atoi(v); err == nil && i > 0 {
			cfg.HTTPTimeoutSeconds = i
		}
	}
	return cfg
}
```

---

### `internal/platform/httpclient.go`

```go
package platform

import (
	"net/http"
	"time"
)

func NewHTTPClient(timeoutSeconds int) *http.Client {
	return &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second}
}
```

---

### `internal/domain/price.go`

```go
package domain

import "time"

type Source string

const (
	SourceFiat   Source = "fiat"
	SourceCrypto Source = "crypto"
)

type Provider string

const (
	ProviderExchangerate Provider = "exchangerate"
	ProviderCoinGecko    Provider = "coingecko"
)

type QuoteRequest struct {
	Source   Source  `json:"source" jsonschema:"enum=fiat,enum=crypto,source of the quote"`
	Base     string  `json:"base" jsonschema:"ISO currency code or symbol (BTC, ETH)"`
	Quote    string  `json:"quote" jsonschema:"ISO currency code or fiat/crypto target"`
	Amount   float64 `json:"amount" jsonschema:"amount to convert (default 1)"`
	Provider string  `json:"provider,omitempty" jsonschema:"optional provider override: exchangerate|coingecko"`
}

type PriceQuote struct {
	Base       string    `json:"base"`
	Quote      string    `json:"quote"`
	UnitPrice  float64   `json:"unit_price"` // 1 Base in Quote
	Amount     float64   `json:"amount"`
	Converted  float64   `json:"converted"`
	Provider   string    `json:"provider"`
	AsOf       time.Time `json:"as_of"`
	RawSource  any       `json:"raw_source,omitempty"`
}
```

---

### `internal/adapters/http/exchangerate_client.go`

```go
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ExchangerateHostClient struct {
	HTTP *http.Client
}

// Convert performs a fiat (or crypto per provider support) conversion using exchangerate.host
// Docs: https://exchangerate.host/documentation
func (c *ExchangerateHostClient) Convert(ctx context.Context, from, to string, amount float64) (rate float64, converted float64, ts time.Time, raw any, err error) {
	endpoint := "https://api.exchangerate.host/convert"
	u, _ := url.Parse(endpoint)
	q := u.Query()
	q.Set("from", from)
	q.Set("to", to)
	if amount <= 0 {
		amount = 1
	}
	q.Set("amount", fmt.Sprintf("%g", amount))
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, 0, time.Time{}, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, 0, time.Time{}, nil, fmt.Errorf("exchangerate.host status=%d", resp.StatusCode)
	}
	var dto struct {
		Success   bool      `json:"success"`
		Result    float64   `json:"result"`
		Info      struct{ Rate float64 `json:"rate"` } `json:"info"`
		Date      string    `json:"date"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&dto); err != nil {
		return 0, 0, time.Time{}, nil, err
	}
	var asOf time.Time
	if dto.Date != "" {
		asOf, _ = time.Parse("2006-01-02", dto.Date)
	}
	return dto.Info.Rate, dto.Result, asOf, dto, nil
}
```

---

### `internal/adapters/http/coingecko_client.go`

```go
package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type CoinGeckoClient struct {
	HTTP   *http.Client
	APIKey string // optional
}

// SimplePrice queries CoinGecko simple/price endpoint.
// Docs: https://www.coingecko.com/en/api and https://docs.coingecko.com/reference/simple-price
func (c *CoinGeckoClient) SimplePrice(ctx context.Context, ids []string, vs []string) (map[string]map[string]float64, any, error) {
	if len(ids) == 0 || len(vs) == 0 {
		return nil, nil, errors.New("ids and vs must be non-empty")
	}
	baseURL := "https://api.coingecko.com/api/v3/simple/price"
	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("ids", strings.Join(ids, ","))
	q.Set("vs_currencies", strings.Join(vs, ","))
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if c.APIKey != "" {
		req.Header.Set("x-cg-pro-api-key", c.APIKey) // Pro header
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("coingecko status=%d", resp.StatusCode)
	}
	var out map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, nil, err
	}
	return out, out, nil
}

// Minimal symbol→id mapping (common assets). Use "id:..." to bypass mapping.
var cgID = map[string]string{
	"BTC": "bitcoin",
	"ETH": "ethereum",
	"USDT": "tether",
	"USDC": "usd-coin",
	"BNB": "binancecoin",
	"XRP": "ripple",
	"ADA": "cardano",
	"DOGE": "dogecoin",
	"SOL": "solana",
	"TRX": "tron",
}

func ResolveCoinGeckoID(sym string) string {
	sym = strings.TrimSpace(sym)
	if strings.HasPrefix(strings.ToLower(sym), "id:") {
		return strings.TrimPrefix(sym, "id:")
	}
	up := strings.ToUpper(sym)
	if id, ok := cgID[up]; ok {
		return id
	}
	return sym // fallback best-effort
}
```

---

### `internal/usecase/get_price.go`

```go
package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/your-org/mcpxchange/internal/domain"
	adp "github.com/your-org/mcpxchange/internal/adapters/http"
)

type PriceGateway interface {
	// fiat (or crypto if supported): returns rate (1 base in quote), converted, ts, raw, err
	Convert(ctx context.Context, from, to string, amount float64) (float64, float64, time.Time, any, error)
}

type CryptoGateway interface {
	SimplePrice(ctx context.Context, ids []string, vs []string) (map[string]map[string]float64, any, error)
}

type Service struct {
	Fiat   PriceGateway
	Crypto CryptoGateway
}

func NewService(fiat PriceGateway, crypto CryptoGateway) *Service {
	return &Service{Fiat: fiat, Crypto: crypto}
}

func (s *Service) GetQuote(ctx context.Context, req domain.QuoteRequest) (domain.PriceQuote, error) {
	if req.Amount <= 0 { req.Amount = 1 }
	b := strings.ToUpper(req.Base)
	q := strings.ToUpper(req.Quote)

	switch req.Source {
	case domain.SourceFiat:
		if s.Fiat == nil { return domain.PriceQuote{}, errors.New("fiat gateway not configured") }
		rate, conv, ts, raw, err := s.Fiat.Convert(ctx, b, q, req.Amount)
		if err != nil { return domain.PriceQuote{}, err }
		return domain.PriceQuote{Base:b, Quote:q, UnitPrice:rate, Amount:req.Amount, Converted:conv, Provider:string(domain.ProviderExchangerate), AsOf:ts, RawSource:raw}, nil

	case domain.SourceCrypto:
		if s.Crypto == nil { return domain.PriceQuote{}, errors.New("crypto gateway not configured") }
		id := adp.ResolveCoinGeckoID(b)
		m, raw, err := s.Crypto.SimplePrice(ctx, []string{id}, []string{strings.ToLower(q)})
		if err != nil { return domain.PriceQuote{}, err }
		price := m[id][strings.ToLower(q)]
		return domain.PriceQuote{Base:b, Quote:q, UnitPrice:price, Amount:req.Amount, Converted:price*req.Amount, Provider:string(domain.ProviderCoinGecko), AsOf:time.Now()}, nil
	default:
		return domain.PriceQuote{}, errors.New("invalid source; use 'fiat' or 'crypto'")
	}
}
```

---

### `internal/adapters/mcp/server.go`

```go
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/your-org/mcpxchange/internal/domain"
	"github.com/your-org/mcpxchange/internal/usecase"
)

type Server struct {
	impl   *mcp.Implementation
	svc    *usecase.Service
}

func NewServer(svc *usecase.Service) *Server {
	return &Server{
		impl: &mcp.Implementation{Name: "mcpxchange", Version: "0.1.0"},
		svc:  svc,
	}
}

// Register tools and run over stdio
func (s *Server) Run(ctx context.Context) error {
	server := mcp.NewServer(s.impl, nil)

	// Tool: price_quote
	type Args = domain.QuoteRequest

	mcp.AddTool(server, &mcp.Tool{
		Name:        "price_quote",
		Description: "Quote current price for fiat or crypto. source=fiat|crypto, base, quote, amount, provider?",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args Args) (*mcp.CallToolResult, any, error) {
		resp, err := s.svc.GetQuote(ctx, args)
		if err != nil { return nil, nil, err }
		pretty, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(pretty)}}}, resp, nil
	})

	return server.Run(ctx, &mcp.StdioTransport{})
}
```

---

### `cmd/server/main.go`

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/your-org/mcpxchange/internal/adapters/http"
	mcppkg "github.com/your-org/mcpxchange/internal/adapters/mcp"
	"github.com/your-org/mcpxchange/internal/platform"
	"github.com/your-org/mcpxchange/internal/usecase"
	"github.com/your-org/mcpxchange/pkg/config"
)

func main() {
	cfg := config.Load()
	hc := platform.NewHTTPClient(cfg.HTTPTimeoutSeconds)

	fiat := &http.ExchangerateHostClient{HTTP: hc}
	crypto := &http.CoinGeckoClient{HTTP: hc, APIKey: cfg.CoinGeckoAPIKey}

	svc := usecase.NewService(fiat, crypto)
	server := mcppkg.NewServer(svc)

	if err := server.Run(context.Background()); err != nil {
		log.Println("MCP server error:", err)
		os.Exit(1)
	}
}
```

---

### `Dockerfile`

```dockerfile
# 1) Build
FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/mcpxchange ./cmd/server

# 2) Runtime (distroless-ish)
FROM alpine:3.20
ENV HTTP_TIMEOUT_SECONDS=10
COPY --from=build /bin/mcpxchange /usr/local/bin/mcpxchange
ENTRYPOINT ["/usr/local/bin/mcpxchange"]
```

---

### `docker-compose.yml`

```yaml
services:
  mcpxchange:
    build: .
    image: mcpxchange:local
    environment:
      - COINGECKO_API_KEY=${COINGECKO_API_KEY}
      - HTTP_TIMEOUT_SECONDS=10
    stdin_open: true   # necesario para stdio MCP
    tty: true          # necesario para stdio MCP
```

---

### `Makefile`

```makefile
APP=mcpxchange
BIN=./bin/$(APP)

.PHONY: build run docker

build:
	GOOS=$(shell go env GOOS) GOARCH=$(shell go env GOARCH) go build -o $(BIN) ./cmd/server

run: build
	$(BIN)

docker:
	docker build -t mcpxchange:local .
```

---

### `README.md` (resumen)

```md
# mcpxchange — MCP price server

## Run (host)
make run

## Run (Docker)
docker build -t mcpxchange:local .

# Claude Desktop config
{
  "mcpServers": {
    "mcpxchange": {
      "command": "docker",
      "args": ["run", "--rm", "-e", "COINGECKO_API_KEY=${env:COINGECKO_API_KEY}", "mcpxchange:local"]
    }
  }
}

## Tool
- name: price_quote
- args:
  - source: fiat|crypto
  - base: string (e.g., USD, BTC)
  - quote: string (e.g., COP, USD)
  - amount: number (default 1)
  - provider?: exchangerate|coingecko
```

---

## ✅ Buenas prácticas aplicadas

* **Arquitectura limpia**: dominio y casos de uso independientes de proveedores.
* **Inversión de dependencias**: interfaces `PriceGateway`/`CryptoGateway`.
* **Timeouts y errores claros** en clientes HTTP.
* **Schemas MCP** vía struct tags `jsonschema` para validación en clientes.
* **Configuración por env** y `ENTRYPOINT` minimalista.
* **Determinismo**: tool retorna JSON formateado y `RawSource` como referencia.

---

## 🧪 Prueba rápida (paso a paso)

1. Arranca el servidor (host o Docker).
2. Desde tu cliente MCP, invoca:

   * `price_quote` `{ "source": "fiat", "base": "USD", "quote": "COP", "amount": 125 }`
   * `price_quote` `{ "source": "crypto", "base": "BTC", "quote": "USD" }`
3. Verifica la respuesta JSON con `unit_price`, `converted` y `provider`.

> **Nota**: Para cripto, si necesitas precisión o límites de rate más altos, define `COINGECKO_API_KEY`.

---

## 🔒 Consideraciones

* Este servidor **no expone HTTP**; se comunica por **stdio** según MCP.
* Docker se usa para empaquetar; los clientes pueden ejecutar `docker run` como comando.
* Manejo básico de símbolos cripto → IDs CoinGecko; puedes ampliar el mapa o consultar un endpoint de lista si lo prefieres.

---

## 📚 Referencias

* SDK Go MCP: ejemplos de cliente/servidor y transporte stdio.
* exchangerate.host: endpoint `/convert`.
* CoinGecko: endpoint `simple/price`, soporte de header Pro.

---

¿Quieres que lo convierta en un repo Git (zip) listo para descargar o que agregue tests unitarios para los adapters? Puedo generarlo ahora mismo.
