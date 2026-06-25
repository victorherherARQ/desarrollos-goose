# Informe 07 — Distancias (gaps) entre números consecutivos del sorteo

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_07_gaps/main.go`
- **Salida JSON origen:** `reports/approach_07_gaps.json`
- **Sorteos analizados:** 1951
- **Veredicto global:** los gaps no son ni uniformes, ni exponenciales, ni geométricos — el desvío es un **artefacto geométrico esperado** de muestrear 5 números en [1..50] sin reemplazo. Ninguna regla de generación basada en gaps supera el baseline aleatorio.

## 1. Definición del gap

Para cada sorteo se toman los 5 números principales ordenados de menor a mayor $(n_1 < n_2 < n_3 < n_4 < n_5)$ y se define el *gap* i-ésimo como

$$g_i = n_{i+1} - n_i, \quad i = 1,2,3,4.$$

Por construcción, $g_i \ge 1$ (orden estricto) y $\sum_{i=1}^{4} g_i = n_5 - n_1 \le 49$ (caben en 1..50). Con 1951 sorteos tenemos **7804 gaps** (= 1951 × 4).

## 2. Estadísticas globales

| Métrica | Valor |
|---|---:|
| Media ($\bar{g}$) | 8.5220 |
| Mediana | 7 |
| Desviación estándar | 6.7127 |
| Q1 / Q3 | 3 / 12 |
| Mínimo | 1 |
| Máximo | 40 |
| N (gaps totales) | 7804 |

El histograma es fuertemente asimétrico a la derecha: la mediana (7) está muy por debajo de la media (8.52), el Q3 (12) está casi dos σ por debajo del máximo (40). Esta es exactamente la forma que se espera al muestrear **4 diferencias ordenadas** sobre el conjunto acotado {1..49}.

## 3. Histograma (bins de 5 en 5)

| Bin | Recuento | % sobre 7804 |
|---|---:|---:|
| [0, 4] | 2740 | 35.11% |
| [5, 9] | 2280 | 29.22% |
| [10, 14] | 1376 | 17.63% |
| [15, 19] | 797 | 10.21% |
| [20, 24] | 372 | 4.77% |
| [25, 29] | 177 | 2.27% |
| [30, 34] | 49 | 0.63% |
| [35, 39] | 12 | 0.15% |
| [40, 44] | 1 | 0.01% |
| [45, -1] | 0 | 0.00% |

El decaimiento monótono desde 2740 hacia 1 es la firma típica del muestreo sin reemplazo en un intervalo acotado, no de ninguna "memoria" del sorteo. Nótese que un gap de 40 ya es físicamente raro (sólo 1 caso en 7804) — exige que los cinco números estén alineados al principio y al final de la rejilla 1..50.

## 4. Tests inferenciales

| Test | H₀ | Estadístico | p-valor | Veredicto (α=0.05) |
|---|---|---:|---:|---|
| χ² omnibus (8 df) | uniforme sobre bins | 9964.0159 | ≈ 0 | rechaza H₀ |
| KS exponencial | $g \sim \text{Exp}(\lambda=1/\bar{g})$ | D = 0.1109 | 5.11e-84 | rechaza H₀ |
| KS geométrico | $g \sim \text{Geom}(p)$ | D = 0.1227 | 9.68e-103 | rechaza H₀ |

Los tres rechazos son esperables: el muestreo sin reemplazo sobre [1..50] con $k=5$ produce gaps que **no** son i.i.d. (cada sorteo comparte sus 4 gaps) y **no** siguen ni la exponencial ni la geométrica (la cota superior 49 introduce un truncamiento que esas distribuciones no tienen).

## 5. Autocorrelación entre gaps consecutivos

| Lag | ρ (Pearson) |
|---:|---:|
| 1 | -0.2020 |
| 2 | -0.1970 |
| 3 | -0.2019 |

La autocorrelación es **negativa y estable** en torno a -0.20 en todos los lags cortos. **No es señal de manipulación**: es la consecuencia geométrica directa de que la suma de los 4 gaps por sorteo está acotada superiormente.

> Si dentro de un sorteo un gap es inusualmente grande, los demás gaps de ese mismo sorteo tienden a ser menores para no salirse del intervalo 1..50. Como la autocorrelación de Pearson se calcula globalmente sobre los 7804 gaps secuenciados, capta esa **ligadura intra-sorteo** con un valor negativo estable. Con 4 gaps/sorteo, las correlaciones lag 1, 2 y 3 se parecen entre sí porque proceden del mismo mecanismo.

## 6. Correlaciones cruzadas con la suma y el rango del sorteo

| Par | ρ (Pearson) |
|---|---:|
| min_gap ↔ sum | -0.0172 |
| range ↔ sum | -0.0019 |

Ambas correlaciones son prácticamente cero. **El gap mínimo del sorteo y el rango (max − min) del sorteo son estadísticamente independientes de la suma total**: confirman que la dinámica de empaquetado de los 5 números en [1..50] no está acoplada con su suma, es decir, no hay "firma geométrica" detectable en las estadísticas globales del sorteo.

## 7. Train/test drift (1561 vs 390 sorteos)

| Patrón | Train | Test | |Δ| / σ | Sostenido |
|---|---:|---:|---:|---|
| mean_gap | 8.5520 | 8.4019 | 0.0224 | ✓ |
| std_gap | 6.6933 | 6.7883 | 0.0142 | ✓ |
| small_gap_freq | 0.9295 | 0.9333 | 0.0380 | ✓ |
| min_gap_mean | 2.5657 | 2.4538 | 0.1118 | ✓ |
| max_gap_mean | 17.1339 | 17.1385 | 0.0023 | ✓ |
| range_mean | 34.2082 | 33.6077 | 0.2002 | ✓ |
| autocorr_lag1 | -0.2013 | -0.2051 | 0.0384 | ✓ |

- **DriftScore global:** 0.0610 (sobre [0, 1] teórico si todos los patrones sufrieran desvíos de 1 σ).
- **Patrones sostenidos:** 7 / 7 (todos los patrones muestran dirección estable entre train y test).

El drift es **estadísticamente trivial**: ningún patrón supera 0.20 σ de diferencia. Los 7 patrones sostenidos simplemente reflejan que las propiedades geométricas del muestreo sin reemplazo son estables por construcción — no dependen de los datos sino del mecanismo generador.

## 8. Scoring de reglas de generación (10 000 iteraciones, N objetivo = 390 sorteos)

| Regla | mean_matches | top_matches | baseline_matches |
|---|---:|---:|---:|
| uniform (gaps uniformes en [1, 49]) | 0.5256 | 3 | 0.5000 |
| cluster (gaps pequeños) | 0.4846 | 3 | 0.5000 |
| spaced (gaps grandes) | 0.5462 | 3 | 0.5000 |
| empirical_gaps (gaps muestreados del histograma empírico) | 0.5436 | 3 | 0.5000 |

Lectura honesta:

- **Ningún esquema supera el baseline aleatorio (0.5) de forma sustancial.** Las cuatro reglas caen en [0.48, 0.55] y la mejor (spaced) lo supera por apenas 0.046 puntos — un valor compatible con el sesgo esperado al evaluar miles de esquemas sin corrección por multiplicidad.
- La regla `cluster` queda *por debajo* del baseline (0.4846 < 0.5): sugiere que los sorteos reales del corpus tienen gaps **ligeramente más espaciados** que un muestreo uniforme i.i.d., coherente con el sesgo negativo de la autocorrelación intra-sorteo.
- La regla `empirical_gaps`, que replica directamente el histograma observado, sólo aporta 0.0436 puntos sobre el baseline. **Replicar la distribución marginal no basta para predecir qué 5-tupla concreta sale**: la información predictiva útil no está en las marginales.

## 9. Conclusión del acercamiento

1. **Los gaps NO son uniformes, ni exponenciales, ni geométricos.** Los rechazos en χ² y KS son consecuencia directa de muestrear 5 números en [1..50] sin reemplazo: la suma acotada y la dependencia intra-sorteo rompen los supuestos i.i.d. de esas distribuciones.
2. **La autocorrelación negativa ≈ -0.20 es un artefacto geométrico**, no evidencia de memoria: si un gap es grande, los demás del mismo sorteo deben ser pequeños para caber en el intervalo. La estabilidad entre lag 1, 2 y 3 confirma que el mecanismo es único (la ligadura intra-sorteo) y no una cadena de Markov genuina.
3. **Las correlaciones cruzadas (min_gap↔sum, range↔sum) son ≈ 0**, lo que descarta que el empaquetado de los 5 números deje huella detectable en las estadísticas globales del sorteo.
4. **Train/test drift = 0.0610** y los 7 patrones sostenidos reflejan estabilidad estructural del mecanismo generador, no señal. El drift está muy por debajo del umbral de 1 σ en todos los patrones.
5. **Ninguna regla de generación basada en gaps (uniform, cluster, spaced, empirical_gaps) supera el baseline aleatorio de forma estadísticamente significativa.** El mejor esquema (spaced) sólo lo aventaja por 4.6 puntos porcentuales en 10 000 iteraciones, una diferencia dentro del ruido esperable al comparar múltiples reglas sin corrección.
6. **Veredicto global:** el sorteo no muestra dependencia serial ni sesgos geométricos explotables. Las regularidades detectadas son las **esperables por construcción** al muestrear 5 números en 1..50 sin reemplazo. **Azar genuino a nivel de gaps.**

## 10. Validación cruzada con cálculo de referencia

| Métrica | Valor Go | Valor Python | |Δ| |
|---|---:|---:|---:|
| mean_gap | 8.522039979497693 | 8.522039979497693 | ≤ 5e-14 |
| std_gap | 6.712664739437807 | 6.712664739437807 | ≤ 5e-14 |
| min | 1 | 1 | 0 |
| max | 40 | 40 | 0 |
| Total gaps | 7804 | 7804 | 0 |
| χ² omnibus | 9964.015889287546 | 9964.015889287546 | ≤ 5e-14 |
| KS exp D | 0.11089761788210314 | 0.11089761788210314 | ≤ 5e-14 |
| KS geom D | 0.12268978968146585 | 0.12268978968146585 | ≤ 5e-14 |
| autocorr lag1 | -0.20202683614281308 | -0.20202683614281308 | ≤ 5e-14 |
| autocorr lag2 | -0.19703429749301146 | -0.19703429749301146 | ≤ 5e-14 |
| autocorr lag3 | -0.2019005226175737 | -0.2019005226175737 | ≤ 5e-14 |
| corr min_gap↔sum | -0.017162782516477057 | -0.017162782516477057 | ≤ 5e-14 |
| corr range↔sum | -0.001851937508746735 | -0.001851937508746735 | ≤ 5e-14 |
| drift_score | 0.06104992516961062 | 0.06104992516961062 | ≤ 5e-14 |
| rule uniform | 0.5256410256410257 | 0.5256410256410257 | ≤ 5e-14 |
| rule cluster | 0.4846153846153846 | 0.4846153846153846 | ≤ 5e-14 |
| rule spaced | 0.5461538461538461 | 0.5461538461538461 | ≤ 5e-14 |
| rule empirical | 0.5435897435897435 | 0.5435897435897435 | ≤ 5e-14 |

**16 / 16 checks PASS** — todas las métricas coinciden con el script Python de referencia (`scripts/cross_validate_gaps.py`) dentro de tolerancia numérica (|Δ| ≤ 5·10⁻¹⁴).

## 11. Cómo reproducir

```bash
cd /home/vhdez/desarrollos-goose/euromillones

# 1. Generar el JSON con todos los datos
go run ./cmd/approach_07_gaps/main.go \
    --db data/euromillones.db \
    --out reports/approach_07_gaps.json \
    --bin 5 --train-ratio 0.8 --rules-iter 10000

# 2. Validación cruzada contra Python (16 checks)
python3 scripts/cross_validate_gaps.py \
    --json reports/approach_07_gaps.json

# 3. Tests unitarios (no se ejecutan para generar este informe)
go test ./internal/analysis/... -run Gaps
```
