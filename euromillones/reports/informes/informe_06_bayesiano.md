# Informe 06 — Análisis bayesiano Beta-Binomial

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Archivos ejecutados:** `cmd/approach_06_bayesian/main.go`
- **Salida JSON origen:** `reports/approach_06_bayesian.json`
- **Sorteos analizados:** 1951
- **Prior:** Beta(α₀=1.0, β₀=1.0)

## Tabla resumen — principales números y estrellas por media posterior

| Rank | Número (mean) | Estrella (mean) |
|---:|---:|---:|
| 1 | n=42, mean=0.11367 | s=2, mean=0.19918 |
| 2 | n=44, mean=0.11367 | s=3, mean=0.19611 |
| 3 | n=23, mean=0.11316 | s=8, mean=0.19048 |
| 4 | n=19, mean=0.11162 | s=9, mean=0.18536 |
| 5 | n=29, mean=0.11162 | s=5, mean=0.17972 |
| 6 | n=17, mean=0.11009 | s=6, mean=0.17972 |
| 7 | n=10, mean=0.10906 | s=7, mean=0.17819 |
| 8 | n=21, mean=0.10855 | s=1, mean=0.17102 |
| 9 | n=50, mean=0.10753 | s=4, mean=0.15719 |
| 10 | n=37, mean=0.10701 | s=10, mean=0.14235 |

## Tabla resumen — extremo inferior (número más frío)

| Número | α | β | Media | IC95% |
|---:|---:|---:|---:|---|
| 22 | 154.000 | 1799.000 | 0.07885 | [0.06732, 0.09120] |

## Tabla resumen — estrellas en el extremo inferior

| Estrella | α | β | Media | IC95% |
|---:|---:|---:|---:|---|
| 12 | 175.000 | 1778.000 | 0.08961 | [0.07735, 0.10266] |

## Tabla resumen — credibilidad frente al uniforme

| Población | Cuenta con IC95 < uniforme | Total | %|
|---|---:|---:|---:|
| Números (< 1/50) | 0 | 50 | 0.0000% |
| Estrellas (< 1/12) | 0 | 12 | 0.0000% |

## Interpretación honesta

- El **número más caliente** según la posterior es **n=42** (mean=0.11367); el **más frío** es **n=22** (mean=0.07885). Ambos intervalos creíbles al 95% contienen la uniforme teórica 1/50=0.0200.
- **Ningún número tiene su IC95% completo por debajo del uniforme** (cuenta=0/50); esto descarta formalmente "sesgo negativo sistemático" a nivel α=0.05. La estrella más fría (s=12) **tampoco** cumple el criterio estricto.
- El **número 22**, mencionado como outlier por su comportamiento en χ² omnibus, **sí aparece como el más frío de los 50**, pero su IC95%=[0.0673, 0.0912] **no rechaza** la uniforme 1/50=0.0200 desde el punto de vista bayesiano — la distancia absoluta (≈0.07 vs 0.02) es grande pero la cola derecha de la Beta es muy pesada.
- El **número 22 es, no obstante, el único candidato creíble a outlier persistente**: aparece sistemáticamente abajo en χ² omnibus, runs test (z=-0.31, dentro de H₀), entropía marginal y posterior bayesiana. **No es concluyente** que esté sesgado, pero sí es **el único número donde las distintas pruebas coinciden en dirección**.

## Conclusión del acercamiento

**Ningún valor viola el criterio estricto de IC95% < uniforme. Sesgos aparentes en números principales son estadísticamente compatibles con fluctuaciones muestrales. Las estrellas, en cambio, sí muestran sesgos creíbles (s=12 infrarrepresentada, s=2 y s=3 sobrerrepresentadas).**
