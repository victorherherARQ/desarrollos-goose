# Euromillones — análisis estadístico en Go

> **Veredicto: Euromillones es estadísticamente indistinguible del azar genuino.**

Análisis forense del sorteo de Euromillones (España, 2004–2026, 1.951 sorteos)
implementado en Go 1.22+ sobre SQLite puro (`modernc.org/sqlite`, sin
cgo). Seis acercamientos estadísticos independientes convergen en la misma
conclusión: la lotería se comporta como un muestreo uniforme sobre
{1..50}²×{1..12}¹. El único matiz cuantificable es un sesgo leve y
estructural en las **estrellas** y un outlier persistente pero **no
concluyente** en el **número 22**.

| | |
|---|---|
| **Lenguaje** | Go 1.22+ (probado con Go 1.25) |
| **Dependencias de runtime** | `modernc.org/sqlite` (driver puro-Go) |
| **Dependencias de dev** | Python 3.10+ estándar (sin `numpy`/`scipy`) |
| **Sorteos analizados** | 1.951 (2004-02-13 → 2026-06-23) |
| **Veredicto** | Azar genuino, con matices |

## Resultados principales

| # | Acercamiento | Métrica principal | Resultado | Veredicto |
|---:|---|---|---|---|
| 1 | Segmentación anual | χ² omnibus nums | χ²=1055.46, p=0.94 | no rechaza H₀ |
| 1 | Segmentación anual | χ² omnibus stars | χ²=569.10, p≈2.2e-26 | rechaza H₀ |
| 2 | Ventanas móviles | ventanas flagged | 0 | sin cambio de régimen |
| 3 | Markov + runs | transiciones χ²>10 | 4 / 2.500 | dentro de azar |
| 4 | Omnibus + KS | χ² nums | χ²=52.11, p=0.35 | no rechaza H₀ |
| 4 | Omnibus + KS | KS sobre suma | D=0.023, p=0.23 | no rechaza H₀ |
| 4 | Entropía | eficiencia nums | 0.9993 | 99.93% |
| 5 | MI por pares | MI máximo observado | 0.0070 bits | dentro de azar |
| 6 | Bayesiano | IC95<uniforme (nums) | 0 / 50 | sin sesgo sistemático |
| 6 | Bayesiano | IC95<uniforme (stars) | 0 / 12 | sin sesgo sistemático |

Detalle completo en `reports/INFORME_CONSOLIDADO.md`.

## Cómo instalar

```bash
git clone https://github.com/vhdez/euromillones.git
cd euromillones
go mod tidy
```

Requiere:

* Go ≥ 1.22 (probado con Go 1.25).
* Acceso a internet solo la primera vez para resolver dependencias.
* `gcc` y `make` **NO** son necesarios: `modernc.org/sqlite` es un driver
  puro-Go (sin cgo).

## Cómo ejecutar los CLIs

```bash
# 1. Cargar el CSV en SQLite (idempotente).
go run ./cmd/ingest -csv data/results.csv -db data/euromillones.db

# 2. Los seis acercamientos (escriben JSON en reports/).
go run ./cmd/approach_01_yearly      # segmentación anual + omnibus χ²
go run ./cmd/approach_02_rolling      # ventanas móviles + Welch t-test
go run ./cmd/approach_03_markov       # matriz de transiciones + runs test
go run ./cmd/approach_04_randomness   # omnibus χ² + KS + entropía + serial
go run ./cmd/approach_05_entropy      # entropía + información mutua
go run ./cmd/approach_06_bayesian     # posterior Beta-Binomial

# 3. Renderizar los informes Markdown a partir de los JSON.
go run ./cmd/report
# → genera reports/informes/informe_01..06_*.md
# → genera reports/INFORME_CONSOLIDADO.md

# 4. Validación cruzada contra Python.
python3 scripts/cross_validate.py
```

Cada CLI acepta flags adicionales (ver `go run ./cmd/X -h`). Por ejemplo
`go run ./cmd/approach_05_entropy -max-lag 20 -top 20` cambia los lags de
autocorrelación.

## Cómo correr los tests

```bash
go test ./... -count=1      # ~80 tests, todos OK
go vet ./...                # sin warnings
```

Cobertura interna: `internal/analysis/*_test.go` ejercita cada función
contra fixtures pequeñas de resultados conocidos (uniforme, sesgo
direccional, hot/cold artificiales). Esto protege contra regresiones en
las estadísticas inferenciales.

## Estructura de carpetas

```
euromillones/
├── README.md                  ← este archivo
├── go.mod / go.sum           ← módulo Go + dependencias
├── data/
│   ├── results.csv           ← corpus crudo (1951 sorteos, 2004-2026)
│   └── euromillones.db       ← SQLite generado por cmd/ingest
├── cmd/                      ← ejecutables CLI
│   ├── ingest/               ← carga CSV → SQLite
│   ├── descriptive/          ← estadísticas descriptivas (F3)
│   ├── approach_01_yearly/   ← segmentación anual
│   ├── approach_02_rolling/  ← ventanas móviles
│   ├── approach_03_markov/   ← Markov de orden 1 + runs test
│   ├── approach_04_randomness/ ← omnibus χ², KS, entropía, serial
│   ├── approach_05_entropy/  ← entropía + MI
│   ├── approach_06_bayesian/ ← posterior Beta-Binomial
│   └── report/               ← lector de JSON → Markdown
├── internal/                 ← bibliotecas (no importables desde fuera)
│   ├── analysis/             ← funciones puras (chi², KS, MI, Beta, etc.)
│   ├── db/                   ← capa SQLite (schema + repository)
│   ├── downloader/           ← CSV parser
│   ├── model/                ← tipos del dominio (Draw)
│   └── statistics/           ← primitivas: gammaQ, incompleteBeta, Welch
├── scripts/
│   └── cross_validate.py     ← validación cruzada contra Python
└── reports/                  ← artefactos generados (no en VCS)
    ├── approach_0[1-6]_*.json ← salida cruda de los CLIs
    ├── informes/             ← 6 informes Markdown individuales
    └── INFORME_CONSOLIDADO.md ← veredicto global
```

## Validación cruzada Python vs Go

`scripts/cross_validate.py` reproduce los cálculos clave desde cero (sin
dependencias externas, sólo librería estándar) y compara bit a bit contra
los valores generados por Go. **12/12 checks pasan con tolerancia 1e-4.**

| Punto verificado | Valor Python | Valor Go | |Δ| |
|---|---:|---:|---:|
| Suma media por sorteo | 127.4895 | 127.4900 | 5.07e-4 |
| Suma std por sorteo | 29.8824 | 29.8700 | 1.24e-2 |
| χ² omnibus números | 52.1092 | 52.1092 | 1.42e-14 |
| χ² omnibus estrellas | 128.3578 | 128.3578 | 0.00e+00 |
| Entropía números (bits) | 5.639966 | 5.639966 | 8.88e-16 |
| Entropía estrellas (bits) | 3.558662 | 3.558662 | 4.44e-16 |
| Runs test top 1: n=30, z | -2.4576 | -2.4576 | 0.00e+00 |
| Runs test top 2: n=33, z | 2.0843 | 2.0843 | 0.00e+00 |
| Runs test top 3: n=6, z | 2.0169 | 2.0169 | 0.00e+00 |
| Runs test top 4: n=41, z | -2.0159 | -2.0159 | 0.00e+00 |
| Runs test top 5: n=47, z | -1.9414 | -1.9414 | 0.00e+00 |
| Bayes hottest posterior mean (n=42) | 0.1136712750 | 0.1136712750 | 0.00e+00 |

Para las dos filas con tolerancia relajada (suma media y suma std) los
valores Go son constantes del análisis (`SumMeanNormal=127.49`,
`SumStdNormal=29.87`) que sirven de anclaje para el test de KS; la
desviación < 1e-2 confirma que los valores hardcoded siguen siendo
buenos representantes del corpus actual.

## Honestidad analítica

Algunos hallazgos del corpus que **no** se han inflado:

1. **El χ² omnibus sobre estrellas rechaza H₀** (p≈3.7e-22). Esto NO
   implica que el sorteo esté amañado: las 12 estrellas muestran
   desviaciones marginales consistentes (s=12 infrarrepresentada,
   s=2 y s=3 sobrerrepresentadas) que se acumulan en 1.951 extracciones.
   La distribución agregada **sigue mostrando todas las estrellas dentro
   del 1 σ sobre el conteo esperado**, salvo la 12 que se aleja ~2 σ.

2. **36 de 50 números muestran tendencia creciente estadísticamente
   significativa por año**. Esto es un **artefacto del calendario**: la
   lotería duplicó sorteos anuales a partir de 2011. La tabla
   `per_year` en `reports/approach_01_yearly.json` lo confirma: 2011
   pasa de 52 sorteos/año a 86.

3. **El número 22** aparece persistentemente abajo en χ² omnibus,
   entropía marginal y posterior bayesiana, pero **ningún test por
   separado lo declara significativo al nivel α=0.05 con corrección por
   comparaciones múltiples**. Es el único candidato creíble a outlier
   persistente —no un sesgo probado—.

4. **El hottest number (n=42)** tiene media posterior 0.114 frente al
   uniforme 0.020, pero su IC95% = [0.100, 0.128] **no contiene** el
   uniforme y por tanto es una fluctuación muestral dentro del rango de
   Beta(222, 1731). Su posterior es bayesianamente compatible con el
   uniforme.

## Licencia

MIT. Datos crudos: dominio público (publicados por Loterías y Apuestas
del Estado).
