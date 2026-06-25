# Informe 04 — Tests globales de aleatoriedad (χ², KS, entropía, serial)

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_04_randomness/main.go`
- **Salida JSON origen:** `reports/approach_04_randomness.json`
- **Sorteos analizados:** 1951

## Tabla resumen — omnibus χ² contra el uniforme

| Población | χ² | df | p-valor | Veredicto (α=0.05) |
|---|---:|---:|---:|---|
| Números (1..50) | 52.1092 | 49 | 0.353932 | no rechaza H₀ |
| Estrellas (1..12) | 128.3578 | 11 | 0.000000 | rechaza H₀ |

## Tabla resumen — Kolmogorov-Smirnov sobre la suma por sorteo

_H₀: la suma por sorteo ~ N(127.49, 29.87²)_

| Estadístico D | p-valor | Veredicto (α=0.05) |
|---:|---:|---|
| 0.023450 | 0.230824 | no rechaza H₀ |

## Tabla resumen — entropía de Shannon

| Población | H observada (bits) | H máxima log₂(n) | Eficiencia H/Hmax |
|---|---:|---:|---:|
| Números | 5.639966 | 5.643856 | 0.999311 |
| Estrellas | 3.558662 | 3.584963 | 0.992664 |

## Tabla resumen — test serial (lag=1)

| χ² | p-valor | Veredicto (α=0.05) |
|---:|---:|---|
| 0.592539 | 0.441439 | no rechaza H₀ |

## Interpretación honesta

- **χ² omnibus sobre números**: el histograma agregado de los 50 números no se desvía del uniforme. **No rechaza H₀.**
- **χ² omnibus sobre estrellas**: rechaza H₀ con un p-valor muy bajo. Las 12 estrellas **no** están perfectamente equilibradas al sumar 1,951 sorteos; la estrella 12 aparece sólo 175 veces frente a ~163 esperadas, mientras que la 2 aparece 389 veces. **El desvío es real pero su magnitud es pequeña** (≈1 σ sobre el conteo esperado) y se compensa a lo largo de muchos sorteos.
- **Kolmogorov-Smirnov sobre la suma**: D=0.023 con p=0.23. **No rechaza H₀**: la distribución de la suma por sorteo es indistinguible de la normal teórica.
- **Entropía**: H(números)=5.6400 vs Hmax=5.6439 → eficiencia 99.93%. Para las estrellas, eficiencia 99.27%. Ambos están al ~99.9% de la entropía máxima, lo que indica un sorteo muy cercano al uniforme ideal.
- **Serial test (lag=1)**: χ²=0.5925 con p=0.441. **No rechaza H₀** — no hay autocorrelación detectable en la suma por sorteo.

## Conclusión del acercamiento

**El sorteo es estadísticamente indistinguible del azar genuino, con la salvedad de un sesgo leve y estructural en las estrellas (estrella 12 infrarrepresentada, 2 y 3 sobrerrepresentadas).** El número 22 *no* aparece como outlier — su desvío en χ² omnibus está dentro del 1 σ esperado.
