# MockDock

Serve static JSON examples from an OpenAPI 3 document with one Go binary.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/latest) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

Change the order in the demo and send GET /orders/42. Switch to DELETE to trigger a 405. The demo executes the Go matcher locally without starting an HTTP server.

## Quick start

With Go 1.26 and your Go bin directory on PATH, install from the Go module proxy and download the [example specification](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/download/v0.1.0/example.json).

```sh
go install github.com/YeshwanthRajSelvaraj/mockdock@v0.1.0
mockdock -spec example.json
```

Open http://127.0.0.1:8080/orders/42 and stop the server with Ctrl+C.

## Build from source

```sh
git clone https://github.com/YeshwanthRajSelvaraj/mockdock.git
cd mockdock
```

Use Go 1.26 or download the Windows x64 executable and [example.json](example.json) into the same folder.

```sh
go run . -spec example.json
# In another terminal
curl http://127.0.0.1:8080/orders/42
```

Expect a flat white order. To use Docker, run `docker build -t mockdock .` then `docker run --rm -p 127.0.0.1:8080:8080 mockdock`. Replace the spec with a read-only bind mount at /example.json.

## Architecture

```mermaid
flowchart LR
    A[OpenAPI JSON] --> B[Compile sorted routes]
    H[HTTP request] --> R[Go matcher]
    B --> R
    W[Browser via WebAssembly] --> R
    R --> J[Status and example JSON]
```

[Matcher](mock/mock.go) checks routes with fewer placeholders first. Rebuild the browser module with GOOS=js and GOARCH=wasm using `go build -o docs/core.wasm ./browser`. Copy wasm_exec.js from the matching Go installation.

## Tests

```sh
go test ./...
go vet ./...
```

## Benchmarks

Run `go test ./mock -bench . -benchmem -count=3 -benchtime=300ms`. Each operation looks up GET /orders/42 in the two-route fixture after compilation. HTTP transport and startup are excluded.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

Supports GET, POST, PUT, PATCH and DELETE. Uses the lowest numeric 2xx response and its application/json example. 204 and 205 have no body. No YAML, schema synthesis, references, auth, CORS or persistence. Use trusted specs on loopback. The container recipe requires a running Docker engine.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.

## Other open-source tools

[Explore all the demos, source branches and releases](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). The main branch contains MockDock and the shared static demo site. Each additional tool has a standalone source tree on its own branch.

---

If you find this project useful, please consider giving it a ⭐ star!
