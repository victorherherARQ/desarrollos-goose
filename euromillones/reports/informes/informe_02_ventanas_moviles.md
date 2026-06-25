# Informe 02 — Ventanas móviles y detección de cambio de régimen

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_02_rolling/main.go`
- **Salida JSON origen:** `reports/approach_02_rolling.json`
- **Sorteos analizados:** 1951
- **Tamaño de ventana:** 100 sorteos
- **Posiciones evaluadas:** 1852

## Tabla resumen — trayectoria de la media móvil

| Métrica | Valor |
|---|---:|
| Media del primer tramo | 122.9300 |
| Media del último tramo | 127.1500 |
| Media mínima observada | 121.0100 |
| Media máxima observada | 135.1400 |
| Rango (max − min) | 14.1300 |
| Ventanas flagged (Welch t-test, p<0.01) | ninguno |

## Interpretación honesta

- La media del primer tramo y del último tramo difieren en apenas 4.22 puntos sobre una desviación estándar histórica de ≈29.87; es una fluctuación dentro del 15% del ancho de banda natural.
- **Ningún cambio de régimen es estadísticamente significativo** (Welch t-test, p<0.01) en todo el corpus: la lotería no muestra puntos de inflexión en la suma de los cinco números principales.
- El rango completo entre la media mínima y la máxima (≈14.13) es pequeño comparado con el σ histórico de cada ventana individual, lo que refuerza la impresión de **estabilidad**: las modas aparentes (números "calientes" en una ventana) son pasajeros, no señales.

## Conclusión del acercamiento

**No hay evidencia de cambio de régimen.** La trayectoria de la media móvil es compatible con un proceso estacionario de varianza estable. **Azar genuino.**
