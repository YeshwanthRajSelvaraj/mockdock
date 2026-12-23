# DataClean

Clean CSV files with Python and DuckDB. Preserve text IDs, trim spaces, filter incomplete rows and deduplicate records without overwriting an existing file.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/dataclean/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/dataclean-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

The browser runs a small JavaScript preview for one-line CSV records. The CLI uses DuckDB and supports quoted multiline values. The preview sorts formatted lines, so order can differ.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch dataclean https://github.com/YeshwanthRajSelvaraj/mockdock.git dataclean
cd dataclean
```

Use Python 3.10+ in a virtual environment.
```sh
python -m pip install -r requirements.txt
python dataclean.py sample.csv cleaned.csv --require name
```
Expect two output rows, one invalid row and one duplicate. Repeat --require for more columns. Use a new output name for every run.

## Architecture

```mermaid
flowchart LR
    C[CSV] --> V[Header and row validation]
    V --> D[DuckDB text columns]
    D --> T[Trim spaces and require fields]
    T --> S[Distinct and sort]
    S --> F[New CSV and JSON counts]
```

The CLI reads the source twice. Use a stable file. Dynamic column names are quoted, and required fields must exist in the header.

## Tests

```sh
python -m unittest -v
```

## Benchmarks

Run `python dataclean.py --bench`. Each timed pass validates, loads, transforms and writes 100,000 rows to a temporary CSV. Fixture creation is excluded.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

Use UTF-8 comma-separated files with a unique header. Empty strings can be read as NULL. Results are sorted by all columns. This tool does not sanitize spreadsheet formulas. Inspect untrusted data as plain text.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
