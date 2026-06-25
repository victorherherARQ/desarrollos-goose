#!/usr/bin/env python3
"""Cross-validate the Go gap analysis (FASE G) against a pure
Python re-derivation.

This script is the companion to internal/analysis/gaps*.go and
cmd/approach_07_gaps. It reads the same CSV as the rest of the
project (data/results.csv) and reproduces in pure Python every
quantity that the Go approach_07_gaps stores in
reports/approach_07_gaps.json:

  1. Per-draw gaps (4 gaps per sorted 5-number draw).
  2. Seven-number summary of the gap distribution
     (mean, std, median, q25, q75, min, max).
  3. Pearson chi-squared omnibus of the binned gap distribution
     against a uniform null on [0, 50), dropping the open-ended
     last bin (so df = MaxNumber/binSize - 2 = 8 with binSize=5).
  4. Lag-1 Pearson autocorrelation pooled across draws.
  5. Pearson correlation between min_gap and sum.
  6. Pearson correlation between range and sum.

Each value is compared against the corresponding value stored by
the Go CLI (reports/approach_07_gaps.json). If any discrepancy is
larger than 1e-4 the script exits with status 1.

Notes
-----
* scipy is intentionally NOT used; chi² / Beta CDF, KS Smirnov,
  etc. are all reproduced from scratch.
* The CSV must have columns: date,n1,n2,n3,n4,n5,s1,s2.
* The Go reference values are read from
  reports/approach_07_gaps.json; the script fails fast if that
  file is missing.
"""

from __future__ import annotations

import csv
import json
import math
import os
import sys
from pathlib import Path
from typing import Iterable

ROOT = Path(__file__).resolve().parent.parent
CSV_PATH = ROOT / "data" / "results.csv"
REPORT = ROOT / "reports" / "approach_07_gaps.json"

# Tolerance for every check (matches cross_validate.py).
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


# ---------- KS Smirnov (asymptotic) ----------

def ks_sf(D: float, n: int) -> float:
    """Asymptotic Smirnov survival function:
       p(λ) = 2 Σ_{j=1}^∞ (-1)^(j-1) exp(-2 j² λ²)
       λ = (√N + 0.12 + 0.11/√N) · D
    """
    if n <= 0:
        return 1.0
    if D <= 0:
        return 1.0
    lam = (math.sqrt(n) + 0.12 + 0.11 / math.sqrt(n)) * D
    total = 0.0
    prev = math.inf
    for j in range(1, 1000):
        term = 2.0 * math.exp(-2.0 * j * j * lam * lam)
        if j % 2 == 0:
            term = -term
        total += term
        if abs(term) < 1e-12 or abs(term) > abs(prev):
            break
        prev = term
    if total < 0.0:
        total = 0.0
    if total > 1.0:
        total = 1.0
    return total


# ---------- data loading ----------

def load_draws(path: Path) -> list[tuple[list[int], list[int]]]:
    """Returns a list of (nums, stars) tuples with nums sorted."""
    draws: list[tuple[list[int], list[int]]] = []
    with path.open() as fh:
        reader = csv.DictReader(fh)
        for row in reader:
            nums = sorted(int(row[f"n{i}"]) for i in range(1, 6))
            stars = sorted(int(row[f"s{i}"]) for i in range(1, 3))
            draws.append((nums, stars))
    return draws


# ---------- the checks themselves ----------

def compute_gaps(nums: list[int]) -> list[int]:
    return [nums[i] - nums[i - 1] for i in range(1, len(nums))]


def all_gaps(draws: list[tuple[list[int], list[int]]]) -> list[int]:
    out: list[int] = []
    for nums, _ in draws:
        out.extend(compute_gaps(nums))
    return out


def stats_summary(values: list[float]) -> dict[str, float]:
    """7-number summary matching GapStatistics in gaps.go."""
    if not values:
        return {"mean": 0.0, "std": 0.0, "median": 0.0, "q25": 0.0, "q75": 0.0,
                "min": 0.0, "max": 0.0}
    cp = sorted(values)
    n = len(cp)
    mean = sum(cp) / n
    var = sum((v - mean) ** 2 for v in cp) / n  # population std (matches Go)
    std = math.sqrt(var)
    return {
        "mean": mean,
        "std": std,
        "median": quantile(cp, 0.5),
        "q25": quantile(cp, 0.25),
        "q75": quantile(cp, 0.75),
        "min": cp[0],
        "max": cp[-1],
    }


def quantile(sorted_values: list[float], p: float) -> float:
    n = len(sorted_values)
    if n == 0:
        return 0.0
    if n == 1:
        return sorted_values[0]
    if p <= 0:
        return sorted_values[0]
    if p >= 1:
        return sorted_values[-1]
    pos = p * (n - 1)
    lo = int(math.floor(pos))
    hi = int(math.ceil(pos))
    if lo == hi:
        return sorted_values[lo]
    frac = pos - lo
    return sorted_values[lo] * (1 - frac) + sorted_values[hi] * frac


def histogram(values: Iterable[int], bin_size: int, universe: int = 50) -> list[int]:
    """Match GapHistogram: fixed (universe/bin_size) bins, last one
    is the catch-all open-ended bin."""
    n_bins = universe // bin_size
    counts = [0] * n_bins
    for v in values:
        idx = v // bin_size
        if idx < 0:
            idx = 0
        if idx >= n_bins:
            idx = n_bins - 1
        counts[idx] += 1
    return counts


def chi_squared_omnibus(values: list[int], bin_size: int) -> tuple[float, int, float]:
    """Match ChiSquaredGaps: drop the open-ended last bin, df = closed-1."""
    n_bins_full = 50 // bin_size
    counts = histogram(values, bin_size)
    closed = counts[: n_bins_full - 1]  # drop last (open-ended) bin
    total = sum(closed)
    if total == 0 or len(closed) < 2:
        return 0.0, 0, 1.0
    expected = total / len(closed)
    chi2 = sum((c - expected) ** 2 / expected for c in closed)
    df = len(closed) - 1
    p = chi2_sf(chi2, df)
    return chi2, df, p


def ks_exponential(values: list[float]) -> tuple[float, float]:
    """One-sample KS against Exp(rate=1/mean). Matches KSGapsExponential."""
    n = len(values)
    if n == 0:
        return 0.0, 1.0
    mean = sum(values) / n
    if mean <= 0:
        return 0.0, 1.0
    cp = sorted(values)

    def cdf(x: float) -> float:
        if x <= 0:
            return 0.0
        return 1.0 - math.exp(-x / mean)

    D = 0.0
    for i, x in enumerate(cp):
        d1 = abs((i + 1) / n - cdf(x))
        d2 = abs(cdf(x) - i / n)
        if d1 > D:
            D = d1
        if d2 > D:
            D = d2
    p = ks_sf(D, n)
    return D, p


def pearson(xs: list[float], ys: list[float]) -> float:
    if len(xs) != len(ys) or len(xs) < 2:
        return 0.0
    n = len(xs)
    mx = sum(xs) / n
    my = sum(ys) / n
    num = sum((xs[i] - mx) * (ys[i] - my) for i in range(n))
    dx2 = sum((xs[i] - mx) ** 2 for i in range(n))
    dy2 = sum((ys[i] - my) ** 2 for i in range(n))
    if dx2 == 0 or dy2 == 0:
        return 0.0
    return num / math.sqrt(dx2 * dy2)


def autocorr_lag_k(per_draw_gaps: list[list[int]], lag: int) -> float:
    """Pooled Pearson autocorrelation between gap[i] and gap[i+lag]
    across the corpus. Matches AutocorrGaps."""
    if lag < 0 or lag >= 4:
        return 0.0
    if lag == 0:
        return 1.0
    xs: list[float] = []
    ys: list[float] = []
    for g in per_draw_gaps:
        if len(g) <= lag:
            continue
        for i in range(len(g) - lag):
            xs.append(float(g[i]))
            ys.append(float(g[i + lag]))
    return pearson(xs, ys)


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


def main() -> int:
    if not CSV_PATH.exists():
        print(f"cross_validate_gaps: missing {CSV_PATH}", file=sys.stderr)
        return 1
    if not REPORT.exists():
        print(f"cross_validate_gaps: missing {REPORT} (run cmd/approach_07_gaps first)", file=sys.stderr)
        return 1

    draws = load_draws(CSV_PATH)
    n = len(draws)
    print(f"cross_validate_gaps: loaded {n} draws from {CSV_PATH.relative_to(ROOT)}")

    with REPORT.open() as fh:
        go = json.load(fh)

    checks: list[Check] = []

    # 1. Gap statistics.
    per_draw = [compute_gaps(nums) for nums, _ in draws]
    gaps = all_gaps(draws)
    st = stats_summary([float(g) for g in gaps])
    gs = go["gap_statistics"]
    checks.append(Check("gap mean", st["mean"], gs["Mean"]))
    checks.append(Check("gap std (population)", st["std"], gs["Std"]))
    checks.append(Check("gap median", st["median"], float(gs["Median"])))
    checks.append(Check("gap q25", st["q25"], float(gs["Q25"])))
    checks.append(Check("gap q75", st["q75"], float(gs["Q75"])))
    checks.append(Check("gap min", st["min"], float(gs["Min"])))
    checks.append(Check("gap max", st["max"], float(gs["Max"])))

    # 2. Chi-squared omnibus gaps vs uniform.
    bin_size = go["bin_size"]
    chi2, df, p = chi_squared_omnibus(gaps, bin_size)
    checks.append(Check("chi² gaps omnibus", chi2, go["chi_squared"]["chi2"]))
    checks.append(Check("chi² gaps df", float(df), float(go["chi_squared"]["df"])))
    # p-values can be 0 in JSON; tolerate exact 0 within machine eps.
    if p > 0 or go["chi_squared"]["p_value"] > 0:
        checks.append(Check("chi² gaps p-value", p, go["chi_squared"]["p_value"]))

    # 3. KS exponential.
    D_exp, p_exp = ks_exponential([float(g) for g in gaps])
    checks.append(Check("KS gaps vs Exp D", D_exp, go["ks_exponential"]["D"]))
    if p_exp > 0 or go["ks_exponential"]["p_value"] > 0:
        checks.append(Check("KS gaps vs Exp p", p_exp, go["ks_exponential"]["p_value"]))

    # 4. Autocorrelation.
    go_autocorr = {a["lag"]: a["rho"] for a in go["autocorrs"]}
    for lag in sorted(go_autocorr.keys()):
        rho = autocorr_lag_k(per_draw, lag)
        checks.append(Check(f"autocorr lag={lag}", rho, go_autocorr[lag]))

    # 5. Correlations: min_gap vs sum and range vs sum.
    mins = [min(g) for g in per_draw]
    rngs = [max(nums) - min(nums) for nums, _ in draws]
    sums = [sum(nums) for nums, _ in draws]
    corr_gs = pearson([float(v) for v in mins], [float(s) for s in sums])
    corr_rs = pearson([float(v) for v in rngs], [float(s) for s in sums])
    checks.append(Check("corr min_gap vs sum", corr_gs, go["corr_min_gap_vs_sum"]))
    checks.append(Check("corr range vs sum", corr_rs, go["corr_range_vs_sum"]))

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
    print(f"cross_validate_gaps: {len(checks) - failures}/{len(checks)} checks passed (tol={TOL:g}).")
    if failures:
        print(f"cross_validate_gaps: {failures} FAILED — see above.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
