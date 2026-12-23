# QueueLab

Experiment with FIFO delivery, worker capacity, retries and dead letters in a deterministic TypeScript simulation.

[**Try the live demo**](https://yeshwanthrajselvaraj.github.io/mockdock/queuelab/) · [Download a release](https://github.com/YeshwanthRajSelvaraj/mockdock/releases/tag/queuelab-v0.1.0) · [Benchmarks](#benchmarks) · [MIT license](LICENSE)

Advance one tick during the outage. Turn the outage off and advance five ticks to drain the queue. Reset with the outage enabled to see exhausted attempts.

This project lives on its own independent branch in the public [project collection](https://yeshwanthrajselvaraj.github.io/mockdock/labs/). Use the branch-specific clone command below.

## Quick start

```sh
git clone --single-branch --branch queuelab https://github.com/YeshwanthRajSelvaraj/mockdock.git queuelab
cd queuelab
```

With Node 22 or newer, install and build the dependency-free runtime with the TypeScript development compiler.
```sh
npm ci
npm run build
```
Serve the prebuilt docs folder with `python -m http.server 8000 --bind 127.0.0.1 --directory docs` and open http://127.0.0.1:8000. Use [the simulation engine](src/queue.ts) directly for custom failure policies.

## Architecture

```mermaid
flowchart LR
    A[Producer] --> R[FIFO backlog]
    R --> W[Worker slots per tick]
    W -->|success| D[Delivered]
    W -->|retryable| B[Delayed buckets]
    B -->|due| R
    W -->|limit reached| X[Dead letters]
```

Retries join the tail when due. Delay is 2 raised to the number of earlier failed attempts, starting at one tick. The tests check that submitted messages always equal ready, delayed, delivered and dead messages combined.

## Tests

```sh
npm test
```

## Benchmarks

Run `npm run bench` after building. A warmup precedes five runs of 100,000 messages with 16 workers. Every fifth message fails once. The benchmark verifies 20,000 retries and 100,000 deliveries. No network or rendering.

[Raw measurements](bench.txt) from a local Windows x64 development machine. Timing varies with hardware and other workloads.

## Scope and limitations

This is an in-memory teaching model. One attempt occupies one worker for one tick. There is no real broker, persistence, jitter or wall-clock scheduling.

## Contributing

[Open an issue](https://github.com/YeshwanthRajSelvaraj/mockdock/issues) with a minimal example and expected behavior. Use synthetic data. For a pull request, add a regression test and run the checks above. Keep real credentials, local data and generated build directories out of commits.
