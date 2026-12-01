# orbyte-go

Official zero-allocation Go SDK for **[Orbyte]( https://github.com/orbytefounder/orbyte-api )** — the ultra-low-latency (`~30–45µs`, `<1.1MB RAM`) Pure Go AI & Database/API Orchestration Gateway.

## Features
- **Zero-Dependency Standard Library Core:** Built purely on Go's `net/http` and `sync.Pool` with zero external packages.
- **Pooled Buffer Reuse (`0 B/op`):** Eliminates hot-path request buffer heap allocations.
- **Built-In Connection Pooling:** Pre-configured keep-alive transport for high-concurrency AI & API routing.
- **Typed Error Handling:** Clean handling for rate limiting (`ErrRateLimited`) and security blocks (`ErrBadRequest`).

## Installation
```bash
go get github.com/orbytefounder/orbyte-go
```

## Quick Start
```go
package main

import (
 "context"
 "fmt"
 "log"

 orbyte "github.com/orbytefounder/orbyte-go"
)

func main() {
 client := orbyte.NewClient("your-api-key")
 ctx := context.Background()

 resp, err := client.Route(ctx, "llm-primary", []byte(`{"prompt":"Hello Orbyte"}`))
 if err != nil {
  log.Fatal(err)
 }
 fmt.Println(string(resp))
}
```
