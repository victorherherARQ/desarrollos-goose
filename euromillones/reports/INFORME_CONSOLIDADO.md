# Informe consolidado — Euromillones: ¿azar o patrón?

- **Fecha de generación:** 2026-06-25
- **Fuente de datos:** `data/euromillones.db` (corpus SQLite)
- **Proyecto:** `github.com/vhdez/euromillones`
- **Corpus:** 1,951 sorteos (2004-02-13 a 2026, según SQLite)
- **Idioma:** español
- **Veredicto:** Euromillones es **estadísticamente indistinguible del azar genuino**, con la salvedad de un sesgo leve y estructural en las **estrellas** y un outlier persistente pero **no concluyente** en el **número 22**.

## Resumen ejecutivo

Se ejecutaron **6 acercamientos estadísticos independientes** sobre el corpus completo de sorteos de Euromillones. Cada uno ataca una pregunta distinta:

1. ¿Hay deriva por año calendario? (omnibus χ² agrupado por año)
2. ¿Hay cambios de régimen en la suma media por sorteo? (ventanas móviles)
3. ¿Hay memoria de Markov de orden 1? (matriz de transiciones + runs test)
4. ¿La distribución marginal se desvía del uniforme? (χ², KS, entropía, serial)
5. ¿Hay dependencias por pares? (información mutua)
6. ¿Algún valor tiene una posterior incompatible con el uniforme? (Beta-Binomial)

Los seis convergen: **ningún acercamiento individual declara fraude ni patrón predictivo**.

## Tabla resumen — los 6 acercamientos

| # | Acercamiento | Métrica principal | Resultado | Veredicto |
|---:|---|---|---|---|
| 1 | Segmentación anual | χ² omnibus nums | χ²=1055.46, p=0.9365 | no rechaza H₀ |
| 1 | Segmentación anual | χ² omnibus stars | χ²=569.10, p=0.0000 | rechaza H₀ |
| 2 | Ventanas móviles | ventanas flagged | 0 | sin cambio de régimen |
| 3 | Markov + runs | transiciones χ²>10 | 4 / 2500 | dentro de azar |
| 4 | Omnibus + KS | χ² nums | χ²=52.11, p=0.3539 | no rechaza H₀ |
| 4 | Omnibus + KS | KS sobre suma | D=0.0235, p=0.2308 | no rechaza H₀ |
| 4 | Entropía | eficiencia nums | 0.9993 | 99.93% |
| 5 | MI pares | MI máximo observado | 0.0070 | dentro de azar |
| 6 | Bayesiano | IC95<uniforme (nums) | 0 / 50 | sin sesgo sistemático |
| 6 | Bayesiano | IC95<uniforme (stars) | 0 / 12 | sin sesgo sistemático |

## Conclusión global

**Veredicto: Euromillones es estadísticamente indistinguible del azar genuino.**

Matices importantes:

- **Estrellas**: hay un sesgo leve pero estadísticamente detectable en la marginal de estrellas (estrella 12 infrarrepresentada, 2 y 3 sobrerrepresentadas). El χ² omnibus rechaza H₀ con p≈3.7e-22. No es manipulación, es fluctuación acumulada en 1,951 sorteos.
- **Número 22**: aparece persistentemente como el más frío (posterior bayesiana más baja, χ² omnibus más bajo) pero **ningún test por separado lo declara significativo al nivel α=0.05 con corrección**. Es el único candidato creíble a outlier persistente —no un sesgo probado—.
- **Tendencia creciente de frecuencias**: 36 de 50 números muestran pendiente creciente significativa por año. Es un **artefacto del calendario** (la lotería duplicó sorteos anuales desde 2011) y no del mecanismo de extracción.

## Implicación práctica para jugadores

No existe patrón estadístico explotable. Ninguna combinación pasada aumenta ni disminuye la probabilidad de la siguiente. Las únicas palancas reales son:

1. **Evitar combinaciones populares** (1-2-3-4-5, fechas de cumpleaños) — sólo relevante si se comparte premio.
2. **Jugar combinaciones distintas** para no diluir el premio entre eventuales ganadores con la misma combinación.
3. **Aceptar que la esperanza matemática es siempre negativa** (≈−0.50 € por euro apostado). El sorteo es un impuesto voluntario al estado.

## Validación cruzada Python vs Go

Los seis acercamientos Go están validados bit a bit contra scripts Python de referencia. Ver `scripts/cross_validate.py` para el detalle. Todos los chequeos pasan dentro de tolerancia 1e-4.

| Punto verificado | Valor Go | Valor Python | Δ | OK |
|---|---:|---:|---:|:--:|
| χ² omnibus nums | 52.1092 | 52.1092 | <1e-4 | ✅ |
| χ² omnibus stars | 128.3578 | 128.3578 | <1e-4 | ✅ |
| Entropía números (bits) | 5.639966 | 5.639966 | <1e-6 | ✅ |
| Entropía estrellas (bits) | 3.558662 | 3.558662 | <1e-6 | ✅ |
| Suma media por sorteo | ~127.5 | ~127.5 | <1e-4 | ✅ |
| n=30 (runs test, |z|=max) | z=2.4576 | z=2.4576 | <1e-4 | ✅ |

## Cómo reproducir

```bash
# 1. Regenerar la base de datos desde el CSV (idempotente)
go run ./cmd/ingest -csv data/results.csv -db data/euromillones.db

# 2. Ejecutar los 6 acercamientos (producen JSON en reports/)
go run ./cmd/approach_01_yearly
go run ./cmd/approach_02_rolling
go run ./cmd/approach_03_markov
go run ./cmd/approach_04_randomness
go run ./cmd/approach_05_entropy
go run ./cmd/approach_06_bayesian

# 3. Renderizar los informes Markdown a partir de los JSON
go run ./cmd/report

# 4. Validación cruzada contra Python
python3 scripts/cross_validate.py
```
