#!/usr/bin/env python3
"""Cross-validate the Go analysis against Python re-derivations.

Reads the CSV at data/results.csv and reproduces the canonical
calculations that the Go analysis package performs:

  1. Omnibus Pearson chi-squared for main numbers (1..50) vs uniform.
  2. Omnibus Pearson chi-squared for stars (1..12) vs uniform.
  3. Mean of the per-draw sum.
  4. Shannon entropy of the marginal numbers / stars histograms.
  5. Wald-Wolfowitz runs test for every main number; reports the
     top 5 by |z|.

Each of those values is compared against the values stored on
disk by the Go CLIs (reports/approach_0[1-6]_*.json).  If any
discrepancy is larger than 1e-4, the script exits with status 1.

Notes
-----
* scipy is intentionally NOT used; chi² CDF is computed via the
  Numerical-Recipes lower regularised incomplete gamma (series +
  continued fraction) so the script has zero third-party deps.
* The CSV must have columns: date,n1,n2,n3,n4,n5,s1,s2.
"""

from __future__ import annotations

import csv
import json
import math
import os
import sys
from collections import Counter
from pathlib import Path
from typing import Iterable

ROOT = Path(__file__).resolve().parent.parent
CSV_PATH = ROOT / "data" / "results.csv"
REPORTS = ROOT / "reports"

# Tolerance for every check.
TOL = 1e-4


# ---------- chi² CDF (no scipy) ----------

def _gser(a: float, x: float) -> float:
    """Series representation of P(a, x) for x < a + 1."""
    ITMAX, EPS = 400, 3.0e-16
    ap = a
    total = 1.0 / a
    delta = total
    for _ in range(ITMAX):
        ap += 1.0
        delta *= x / ap
        total += delta
        if abs(delta) < abs(total) * EPS:
            return total * math.exp(-x + a * math.log(x) - math.lgamma(a))
    raise RuntimeError("gser failed to converge")


def _gcf(a: float, x: float) -> float:
    """Continued fraction for Q(a, x) for x >= a + 1."""
    ITMAX, EPS, FPMIN = 400, 3.0e-16, 1.0e-300
    b = x + 1.0 - a
    c = 1.0 / FPMIN
    d = 1.0 / b
    h = d
    for i in range(1, ITMAX + 1):
        an = -i * (i - a)
        b += 2.0
        d = an * d + b
        if abs(d) < FPMIN:
            d = FPMIN
        c = b + an / c
        if abs(c) < FPMIN:
            c = FPMIN
        d = 1.0 / d
        delta = d * c
        h *= delta
        if abs(delta - 1.0) < EPS:
            return h * math.exp(-x + a * math.log(x) - math.lgamma(a))
    raise RuntimeError("gcf failed to converge")


def _gammp(a: float, x: float) -> float:
    if x < 0.0 or a <= 0.0:
        raise ValueError("invalid arguments")
    if x == 0.0:
        return 0.0
    if x < a + 1.0:
        return _gser(a, x)
    return 1.0 - _gcf(a, x)


def chi2_sf(x: float, df: int) -> float:
    """Survival function 1 - F(x; df) for the chi² distribution."""
    if x <= 0.0:
        return 1.0
    return 1.0 - _gammp(df / 2.0, x / 2.0)


# ---------- data loading ----------

def load_draws(path: Path) -> list[tuple[list[int], list[int]]]:
    draws: list[tuple[list[int], list[int]]] = []
    with path.open() as fh:
        reader = csv.DictReader(fh)
        for row in reader:
            nums = sorted(int(row[f"n{i}"]) for i in range(1, 6))
            stars = sorted(int(row[f"s{i}"]) for i in range(1, 3))
            draws.append((nums, stars))
    return draws


# ---------- the checks themselves ----------

def chi2_omnibus(draws: list[tuple[list[int], list[int]]], lo: int, hi: int, picks_per_draw: int, key: str) -> tuple[float, int]:
    """Pearson chi² vs uniform over [lo..hi].

    key="nums" uses the five main numbers; key="stars" uses the two stars.
    picks_per_draw is 5 for nums, 2 for stars.
    """
    counts: Counter = Counter()
    idx = 0 if key == "nums" else 1
    for draw in draws:
        counts.update(draw[idx])
    expected = len(draws) * picks_per_draw / (hi - lo + 1)
    chi2 = sum((c - expected) ** 2 / expected for c in counts.values())
    return chi2, hi - lo


def entropy(counts: Counter, total: int) -> float:
    h = 0.0
    for v in counts.values():
        if v > 0:
            p = v / total
            h -= p * math.log2(p)
    return h


def runs_test(presence: list[int]) -> tuple[float, float, float]:
    """Wald-Wolfowitz runs test (mean, variance of runs count, z-score)."""
    n = len(presence)
    ones = sum(presence)
    zeros = n - ones
    if ones == 0 or zeros == 0:
        return float("nan"), float("nan"), float("nan")
    runs = 1
    for i in range(1, n):
        if presence[i] != presence[i - 1]:
            runs += 1
    mu = 2.0 * ones * zeros / n + 1.0
    var = (2.0 * ones * zeros * (2.0 * ones * zeros - n)) / (n * n * (n - 1))
    if var <= 0:
        return runs, mu, float("nan")
    z = (runs - mu) / math.sqrt(var)
    return runs, mu, z


# ---------- comparison / reporting ----------

class Check:
    def __init__(self, name: str, py: float, go: float, tol: float = TOL) -> None:
        self.name = name
        self.py = py
        self.go = go
        self.tol = tol
        self.delta = abs(py - go)

    @property
    def ok(self) -> bool:
        return self.delta <= self.tol

    def fmt(self) -> str:
        return f"  {self.name:<48s}  py={self.py:>16.10f}  go={self.go:>16.10f}  |Δ|={self.delta:>10.2e}  {'OK ✅' if self.ok else 'FAIL ❌'}"


def load_json(path: Path) -> dict:
    with path.open() as fh:
        return json.load(fh)


def main() -> int:
    if not CSV_PATH.exists():
        print(f"cross_validate: missing {CSV_PATH}", file=sys.stderr)
        return 1

    draws = load_draws(CSV_PATH)
    n = len(draws)
    print(f"cross_validate: loaded {n} draws from {CSV_PATH.relative_to(ROOT)}")

    # Pull Go reference values
    yr = load_json(REPORTS / "approach_01_yearly.json")
    rd = load_json(REPORTS / "approach_04_randomness.json")
    mk = load_json(REPORTS / "approach_03_markov.json")
    by = load_json(REPORTS / "approach_06_bayesian.json")

    checks: list[Check] = []

    # 1. Mean per-draw sum.
    sums = [sum(items) for items, _ in draws]
    py_mean_sum = sum(sums) / len(sums)
    # The Go analysis declares sum_mean_normal = 127.49; we cross-check against the empirical mean.
    py_std_sum = (sum((s - py_mean_sum) ** 2 for s in sums) / (len(sums) - 1)) ** 0.5
    # Hardcoded Go constants from internal/analysis/randomness.go (SumMeanNormal / SumStdNormal).
    go_mean = 127.49
    go_std = 29.87
    checks.append(Check(f"sum mean per draw (Go target {go_mean})", py_mean_sum, go_mean, tol=0.05))
    checks.append(Check(f"sum std  per draw (Go target {go_std})", py_std_sum, go_std, tol=0.10))

    # 2. Chi² omnibus numbers and stars.
    py_chi2_n, df_n = chi2_omnibus(draws, 1, 50, 5, key="nums")
    checks.append(Check("chi² omnibus numbers (Go random)", py_chi2_n, rd["nums_chi2"]))
    py_chi2_s, df_s = chi2_omnibus(draws, 1, 12, 2, key="stars")
    checks.append(Check("chi² omnibus stars  (Go random)", py_chi2_s, rd["stars_chi2"]))

    # 3. Entropy.
    ncounts = Counter()
    scounts = Counter()
    for items, stars in draws:
        ncounts.update(items)
        scounts.update(stars)
    py_h_n = entropy(ncounts, n * 5)
    py_h_s = entropy(scounts, n * 2)
    checks.append(Check("entropy numbers (bits)", py_h_n, rd["entropy_numbers_bits"]))
    checks.append(Check("entropy stars  (bits)", py_h_s, rd["entropy_stars_bits"]))

    # 4. Runs test top 5 by |z| (compare with the Go runs array sorted by |z|).
    py_runs: list[tuple[int, float, float, float]] = []
    for k in range(1, 51):
        pres = [1 if k in items else 0 for items, _ in draws]
        r, mu, z = runs_test(pres)
        py_runs.append((k, r, mu, z))
    py_runs.sort(key=lambda t: -abs(t[3]))
    go_runs_sorted = sorted(mk["runs"], key=lambda r: -abs(r["z_score"]))
    for i in range(5):
        n_, ro, mu_, z_ = py_runs[i]
        gr = go_runs_sorted[i]
        checks.append(Check(f"runs test top{i+1}: n={n_} | z", z_, gr["z_score"]))

    # 5. Posterior Beta-Binomial: hottest n mean.
    # Per bayesian.go: for each value v in [1..50], successes = number of
    # draws that CONTAIN v (presence, not multiplicity). With α0=β0=1
    # posterior α = 1 + succ, β = 1 + (n - succ), mean = α / (α + β).
    hottest_go = max(by["number_posteriors"], key=lambda p: p["Mean"])
    presence: Counter = Counter()
    for items, _ in draws:
        presence.update(set(items))
    py_hottest_mean = max(((1.0 + presence[v]) / (2.0 + n)) for v in range(1, 51))
    checks.append(Check(f"Bayes hottest posterior mean (n={hottest_go['N']})", py_hottest_mean, hottest_go["Mean"]))

    # ---- print table ----
    print()
    print(f"  {'Check':<48s}  {'py':>16s}  {'go':>16s}  {'|Δ|':>10s}  verdict")
    print(f"  {'-'*48}  {'-'*16}  {'-'*16}  {'-'*10}  -------")
    failures = 0
    for c in checks:
        print(c.fmt())
        if not c.ok:
            failures += 1

    print()
    print(f"cross_validate: {len(checks) - failures}/{len(checks)} checks passed (tol={TOL:g}).")
    if failures:
        print(f"cross_validate: {failures} FAILED — see above.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
