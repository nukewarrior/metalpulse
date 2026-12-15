#!/usr/bin/env python3
"""Compute per-run statistics from an independent measured frame-interval CSV."""
import argparse
import csv
import json
import math
from pathlib import Path


def summarize(path):
    with path.open(newline="", encoding="utf-8-sig") as data:
        rows = csv.DictReader(data)
        if "frame_ms" not in (rows.fieldnames or []):
            raise ValueError("expected a frame_ms column")
        frames = [float(row["frame_ms"]) for row in rows]
    if len(frames) < 100 or any(ms <= 0 or not math.isfinite(ms) for ms in frames):
        raise ValueError("expected at least 100 finite positive frame intervals")
    descending = sorted(frames, reverse=True)
    slow_count = math.ceil(len(frames) / 100)
    slowest = descending[:slow_count]
    return {
        "run": str(path),
        "frames": len(frames),
        "avg_fps": 1000 * len(frames) / math.fsum(frames),
        "low1_fps": 1000 * slow_count / math.fsum(slowest),
        "p99_ms": descending[len(frames) - math.ceil(len(frames) * 0.99)],
    }


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("runs", type=Path, nargs="+")
    try:
        print(json.dumps([summarize(run) for run in cli.parse_args().runs], indent=2))
    except (ValueError, OSError) as error:
        cli.error(str(error))
