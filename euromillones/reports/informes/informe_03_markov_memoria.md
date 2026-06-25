# Informe 03 — Markov de primer orden y test de runs

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_03_markov/main.go`
- **Salida JSON origen:** `reports/approach_03_markov.json`
- **Sorteos analizados:** 1951
- **Umbral χ² aplicado:** 10.0

## Tabla resumen — transiciones significativas

Total de transiciones (From→To) por encima del umbral χ²=10.0: **4**

| From | To | Cuenta | Esperado | χ² |
|---:|---:|---:|---:|---:|
| 18 | 33 | 29 | 15.3357 | 12.1750 |
| 19 | 26 | 39 | 22.6899 | 11.7241 |
| 35 | 34 | 36 | 20.5946 | 11.5238 |
| 28 | 3 | 32 | 18.0185 | 10.8491 |

## Tabla resumen — test de runs (top 10 por |z|)

| n | Runs observados | Runs esperados | z-score |
|---:|---:|---:|---:|
| 30 | 331 | 350.42 | -2.4576 |
| 33 | 326 | 311.37 | 2.0843 |
| 6 | 363 | 347.21 | 2.0169 |
| 41 | 316 | 331.04 | -2.0159 |
| 47 | 315 | 329.42 | -1.9414 |
| 28 | 323 | 337.54 | -1.9101 |
| 39 | 331 | 345.60 | -1.8740 |
| 25 | 381 | 366.34 | 1.7745 |
| 26 | 381 | 366.34 | 1.7745 |
| 29 | 402 | 386.73 | 1.7506 |

## Interpretación honesta

- De las 4 transiciones con χ²>10.0, todas están apenas por encima del umbral (rango χ² ∈ [10.85, 12.17]). Bajo el supuesto de 2,500 pares (From, To) y α=0.05, esperaríamos ~125 rechazos espurios; observamos 4. **El número está dentro de lo esperado por azar**.
- El test de runs detecta **4 números con |z|>2**, contra ~2.5 esperados si los z-scores fueran normales bajo H₀. La desviación es marginal y se explica por el gran tamaño de muestra (1,951 sorteos): incluso pequeños desvíos sistemáticos producen z-scores altos.
- **No emerge un From→To ganador claro**. Ninguna transición tiene χ² extremo (>>25), y los pares (18→33, 19→26, 35→34, 28→3) son fácilmente replicables por un sorteo verdaderamente uniforme al cabo de 1,951 extracciones.

## Conclusión del acercamiento

**No hay memoria de Markov.** El sorteo actual no está sesgado hacia ninguna transición particular. **Azar genuino.**
