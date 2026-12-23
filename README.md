# EnvCheck

Compare two dotenv-style files. Catch missing, empty, duplicated and malformed assignments with an optional check for unknown keys.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/envcheck/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/envcheck-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

Toggle strict mode to see why OWNER is flagged, then load the valid example. The browser runs the same Go comparison code.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch envcheck https://github.com/YeshwanthRajSelvaraj/mockdock.git envcheck
cd envcheck
```

Use Go 1.26 or download envcheck.exe for Windows x64 and the two sample files.
```sh
go build -o envcheck .
./envcheck -strict -json template.env sample.env
```
Expect an empty JSON list. To try a failure, remove MODE from a copy of sample.env. Exit codes are 0 for clean, 1 for findings and 2 for input errors. Run the compiled binary to preserve those codes.

## Architecture

```mermaid
flowchart LR
    T[Required keys] --> P[Line parser]
    F[Input file] --> P
    P --> C[Compare key sets]
    C --> R[Sorted findings]
    R --> J[CLI text or JSON]
    R --> W[WebAssembly preview]
```

[Parser and comparison](check/check.go) retain only key names and whether each assigned value is nonempty after parsing. The browser build uses GOOS=js and GOARCH=wasm with `go build -o docs/core.wasm ./browser`.

## Tests

```sh
go test ./...
go vet ./...
```

## Benchmarks

Run `go test ./check -bench . -benchmem -benchtime=300ms -count=3`. Each iteration parses and compares two matching 1,000-key strings in strict mode, excluding file reads.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

One KEY=value assignment per line. Blank lines, full-line comments and an optional export prefix are accepted. No shell expansion, inline comments, multiline values or type validation. Reports include key names and line numbers. Use the local binary for real configuration.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
