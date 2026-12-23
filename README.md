# FileTwin

A read-only Rust directory scanner that groups files by exact byte equality. No deletion command is provided.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/filetwin/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/filetwin-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

The browser demo implements byte comparison in JavaScript on selected files, independently of the CLI. Two sample files have equal length but different contents.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch filetwin https://github.com/YeshwanthRajSelvaraj/mockdock.git filetwin
cd filetwin
```

Use stable Rust or download filetwin.exe for Windows x64.
```sh
cargo run --release -- ./src
```
Replace ./src with a directory you own. Each group lists file paths and size. The last line totals duplicate bytes excluding one copy per group.

## Architecture

```mermaid
flowchart LR
    D[Directory walk] --> S[Group by length]
    S --> B[Compare chunks to representatives]
    B --> E[Equal content groups]
    E --> T[Logical byte totals]
```

Each comparison reads at most two 32 KiB chunks at a time. [Source and tests](src/main.rs) include a mismatch beyond the first chunk.

## Tests

```sh
cargo test
```

## Benchmarks

Run `cargo run --release -- --bench`. Five scans of 200 temporary files, organized as 100 duplicate pairs with distinct sizes. Setup and cleanup are excluded. The OS cache may be warm.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

Equal-size buckets with many different files can take quadratic comparisons. Scan a stable directory. Ordinary symlinks are skipped. Hard links and compressed files make logical totals different from recoverable storage. Stop on the first I/O error.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
