"""Normalize UTF-8 CSV values and enforce required fields."""
import argparse
import csv
import json
from pathlib import Path
import sys
from time import perf_counter
import duckdb


def quote(name):
    return '"' + name.replace('"', '""') + '"'


def clean(source, destination, required=()):
    with source.open(encoding="utf-8-sig", newline="") as stream:
        rows = csv.reader(stream, strict=True)
        headers = next(rows, [])
        if not headers or any(not h.strip() for h in headers):
            raise ValueError("expected a nonempty header")
        if len({x.casefold() for x in headers}) != len(headers):
            raise ValueError("duplicate column names")
        if set(required).difference(headers):
            raise ValueError("required column not present")
        for row in rows:
            if len(row) != len(headers):
                raise ValueError(f"wrong column count at line {rows.line_num}")
    with duckdb.connect(":memory:", config={"threads": 2}) as db:
        # Read one literal file rather than expanding a glob.
        if any(ch in str(source.resolve()) for ch in "*?["):
            raise ValueError("glob characters in path")
        fields = ", ".join("trim(" + quote(h) + ") AS " + quote(h) for h in headers)
        db.execute(f"""CREATE TEMP TABLE normalized AS SELECT {fields}
                    FROM read_csv(?, header=true, all_varchar=true, delim=',',
                    quote='"', escape='"', auto_detect=false, columns=?,
                    hive_partitioning=false)""",
                   [str(source.resolve()), {h: "VARCHAR" for h in headers}])
        where = " AND ".join(f"coalesce({quote(h)}, '') <> ''" for h in required) or "true"
        total, valid = db.execute(
            f"SELECT count(*),count(*) FILTER (WHERE {where}) FROM normalized"
        ).fetchone()
        result = db.execute(f"SELECT DISTINCT * FROM normalized WHERE {where} ORDER BY ALL")
        count = 0
        with destination.open("x", encoding="utf-8", newline="") as output:
            writer = csv.writer(output)
            writer.writerow(headers)
            while batch := result.fetchmany(2048):
                writer.writerows(batch)
                count += len(batch)
        return {"input": total, "invalid": total-valid, "duplicates": valid-count, "output": count}


def benchmark():
    from tempfile import TemporaryDirectory
    with TemporaryDirectory() as folder:
        src = Path(folder, "input.csv")
        with src.open("w", encoding="utf8") as f:
            f.write("id,name\n")
            for i in range(100000):
                f.write(f"{i%50000}, value {i%10} \n")
        print("DuckDB", duckdb.__version__)
        for i in range(5):
            start = perf_counter()
            stats = clean(src, Path(folder, f"{i}.csv"), ["name"])
            elapsed = (perf_counter()-start)*1000
            assert stats["output"] == 50000
            print(f"100000 rows -> 50000 in {elapsed:.1f} ms")


if __name__ == "__main__":
    if sys.argv[1:] == ["--bench"]:
        benchmark()
    else:
        parser = argparse.ArgumentParser(description=__doc__)
        parser.add_argument("input", type=Path)
        parser.add_argument("output", type=Path)
        parser.add_argument("--require", action="append", default=[])
        args = parser.parse_args()
        try:
            print(json.dumps(clean(args.input, args.output, args.require)))
        except (ValueError, OSError, csv.Error, duckdb.Error) as err:
            parser.error(str(err))
