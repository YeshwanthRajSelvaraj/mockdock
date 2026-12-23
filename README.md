# QueryScope

Inspect exported PostgreSQL EXPLAIN JSON in a React viewer or summarize it using a dependency-free Python CLI.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/queryscope/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/queryscope-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

The sample sequential scan produced 10.5 times its estimated rows. Sort by time and compare the inner index scan against its parent.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch queryscope https://github.com/YeshwanthRajSelvaraj/mockdock.git queryscope
cd queryscope
```

Use Python 3.10 or newer.
```sh
python queryscope.py sample.json
```
The synthetic sample includes a nested loop with 105 index lookups. Provide a single exported JSON plan. Plans without execution statistics still show estimated rows.

For the browser app, run `python -m http.server 8000 --bind 127.0.0.1 --directory docs` and open http://127.0.0.1:8000. To change the viewer, install Node 22+, run `npm ci` and `npm run build`.

## Architecture

```mermaid
flowchart LR
    J[Exported plan JSON] --> P[Python tree walk]
    J --> R[React tree walk]
    P --> L[Flat JSON report]
    R --> T[Operator timeline and row ratios]
```

The [Python CLI](queryscope.py) and [React viewer](viewer.jsx) both traverse children in plan order. Row ratios divide per-loop actual rows by estimates. Inclusive time multiplies per-loop milliseconds by loops. Missing stats or zero estimates produce unavailable ratios.

## Tests

```sh
python -m unittest -v
```

## Benchmarks

Run `python queryscope.py --bench`. Five runs each flatten 100 in-memory trees of 1,000 nodes. Parsing the source JSON and drawing the chart are excluded.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

No database connection or statement execution. Paste sanitized plans only. Timings are inclusive and can overlap. A large estimate error suggests where to investigate and does not prove a particular index will help. The browser accepts up to 2,000 nodes.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
