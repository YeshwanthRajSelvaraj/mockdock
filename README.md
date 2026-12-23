# StatusLite

Run a small HTTP uptime monitor with SQLite history and a read-only status page. The sample monitors its own loopback health endpoint.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/statuslite/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/statuslite-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

GitHub Pages simulates the 100-sample window. The Go server performs the real checks and stores results in status.db.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch statuslite https://github.com/YeshwanthRajSelvaraj/mockdock.git statuslite
cd statuslite
```

Use Go 1.26 or download statuslite.exe and services.json together on Windows x64.
```sh
go run . -interval 30s
```
Open http://127.0.0.1:8077. The status page refreshes every minute. Stop with Ctrl+C. To monitor your own services, make a private copy of [services.json](services.json), set unique names and URLs, then start with `-config your-file.json`. Use a reverse proxy with TLS and access controls for external access. The health endpoint reports on this process only.

## Architecture

```mermaid
flowchart LR
    C[Operator configuration] --> H[Sequential GET probes]
    H --> S[SQLite rolling history]
    S --> R[Read-only HTML dashboard]
    B[Browser visitors] --> R
```

A probe succeeds on a 2xx response within the client timeout. Each round waits for all probes before the next interval. SQLite keeps the latest 100 records per service.

## Tests

```sh
go test ./...
go vet ./...
```

## Benchmarks

Run `go test -bench . -benchmem -benchtime=300ms -count=3`. Each operation summarizes 100 rows from an in-memory SQLite database. Network and persistent writes are outside the measurement.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

Use only trusted config and endpoints you own or have permission to monitor. Up to 20 targets. No redirect following, notifications or high availability. URLs are omitted from the dashboard. History is keyed by service name. Probe success percentage is sample-based, not duration-based.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
