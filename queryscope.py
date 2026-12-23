"""Summarize a PostgreSQL JSON execution plan without connecting to a database."""
import json
import sys
from pathlib import Path
from time import perf_counter


def analyze(document):
    if isinstance(document, list) and len(document) == 1:
        document = document[0]
    if not isinstance(document, dict) or "Plan" not in document:
        raise ValueError("expected one EXPLAIN JSON document")
    result = []
    stack = [(document["Plan"], 0)]
    while stack:
        node, depth = stack.pop()
        if not isinstance(node, dict) or not isinstance(node.get("Node Type"), str):
            raise ValueError("missing node type")
        actual, estimate = node.get("Actual Rows"), node.get("Plan Rows")
        loops = node.get("Actual Loops", 1)
        elapsed = node.get("Actual Total Time")
        result.append(dict(depth=depth, node=node["Node Type"],
                           estimated=estimate, actual=actual,
                           ratio=actual / estimate if actual is not None and estimate and loops else None,
                           inclusive_ms=elapsed * loops if elapsed is not None else None))
        children = node.get("Plans", [])
        if not isinstance(children, list):
            raise ValueError("expected Plans array")
        stack.extend((child, depth + 1) for child in reversed(children))
    return result


def benchmark():
    leaf = {"Node Type": "Index Scan", "Plan Rows": 2, "Actual Rows": 20, "Actual Total Time": 0.3}
    fixture = {"Plan": {"Node Type": "Append", "Plans": [leaf] * 999}}
    for _ in range(5):
        start = perf_counter()
        for _ in range(100):
            assert len(analyze(fixture)) == 1000
        print(f"100 x 1000 nodes in {(perf_counter()-start)*1000:.2f} ms")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: python queryscope.py FILE.json | --bench")
    if sys.argv[1] == "--bench":
        benchmark()
    else:
        try:
            print(json.dumps(analyze(json.loads(Path(sys.argv[1]).read_text(encoding="utf8"))), indent=2))
        except (ValueError, OSError, TypeError) as error:
            sys.exit(str(error))
