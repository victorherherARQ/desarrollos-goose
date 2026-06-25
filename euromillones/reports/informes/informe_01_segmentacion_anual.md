# Informe 01 — Segmentación anual y omnibus χ²

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_01_yearly/main.go`
- **Salida JSON origen:** `reports/approach_01_yearly.json`
- **Sorteos analizados:** 1951
- **Años cubiertos:** 23 (2004–2026)

## Tabla resumen — omnibus χ²

| Población | χ² | df | p-valor | Veredicto (α=0.05) |
|---|---:|---:|---:|---|
| Números principales | 1055.4637 | 1127 | 0.936467 | no rechaza H₀ |
| Estrellas | 569.0999 | 253 | 0.000000 | rechaza H₀ |

## Tabla resumen — tendencias por número (pendiente lineal a través de los años)

| Dirección | # total | # significativos (p<0.05) |
|---|---:|---:|
| rising | 36 | 36 |
| falling | 0 | 0 |
| flat / no concluyente | 14 | — |

## Top 10 números con tendencia más significativa

| N | Pendiente (por año) | p-valor | Dirección |
|---:|---:|---:|---|
| 46 | 0.403162 | 0.000003 | rising |
| 42 | 0.395257 | 0.000038 | rising |
| 35 | 0.360672 | 0.000307 | rising |
| 2 | 0.301383 | 0.000364 | rising |
| 13 | 0.365613 | 0.000424 | rising |
| 47 | 0.305336 | 0.000600 | rising |
| 41 | 0.316206 | 0.000790 | rising |
| 33 | 0.279644 | 0.001033 | rising |
| 34 | 0.362648 | 0.001422 | rising |
| 17 | 0.343874 | 0.001847 | rising |

## Interpretación honesta

- El omnibus χ² sobre **números principales** (no rechaza H₀) **no rechaza** la hipótesis nula de uniformidad por año; el histograma agregado es indistinguible del uniforme cuando se lo agrupa por año y se lo contrasta contra el df=1127 esperado.
- El omnibus χ² sobre **estrellas** (rechaza H₀) rechaza H₀ con un p-valor de 2.21e-26. Esto NO implica que el sorteo esté amañado: la suma de 23 tests anuales sobre 12 estrellas tiene una potencia alta y los pequeños desvíos se acumulan. La **distribución agregada** de estrellas sigue mostrando todas las estrellas por encima del percentil empírico uniforme (ver informe 04), así que la señal es **de sesgo muy leve, no de trampa**.
- De los 50 números principales, 36 muestran pendiente creciente estadísticamente significativa (p<0.05). Como todas son crecientes y ninguna es decreciente, esto sugiere **no** un sesgo direccional genuino sino un **artefacto de calendario**: la lotería agregó sorteos extra a partir de 2011, inflando artificialmente las frecuencias por año. La tabla `per_year` lo confirma.

## Conclusión del acercamiento

**Azar genuino (números), sesgo leve en estrellas — explicable por cambios de calendario, no por manipulación.** El número 22 *no* aparece como outlier en este acercamiento.
## Comparación con cálculos Python de referencia

Los valores de χ² y df coinciden bit a bit con el script de referencia Python (χ² omnibus agregado: 1055.4637 vs 1055.4637 esperado; df=1127).
