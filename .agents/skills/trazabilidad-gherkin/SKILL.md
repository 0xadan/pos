---
name: trazabilidad-gherkin
description: Cómo trazar requisitos a pruebas en el POS — IDs RF/RN/RNF/CP/HU del documento maestro citados en las pruebas, escenarios Gherkin etiquetados por etapa (@PC-1…), qué escenarios cumple cada tarea, informe de cobertura con scripts/agentes/trazabilidad.py y definición de terminado. Usala al analizar una tarea, planificar pruebas, revisar alcance o verificar.
---

# Trazabilidad y escenarios

Fuentes: `CLAUDE.md` (Definición de terminado), `.claude/rules/pruebas.md`, documento maestro 6, 8, 12.

## IDs
| Prefijo | Qué es | Dónde |
| :--- | :--- | :--- |
| `RF-xx` | requisito funcional (columna Etapa) | sección 2 |
| `RNF-xx` | no funcional | sección 3 |
| `RN-xx` | regla de negocio | sección 4 |
| `HU-xx` | historia con escenarios Gherkin | sección 6 A |
| `CU-xx` | caso de uso | sección 6 B |
| `CP-xx` | caso de prueba | sección 8.1 |
| `T-XXX-NN` | tarea del plan | `docs/PLAN_IMPLEMENTACION.md` |

## Cómo se cita en una prueba
```go
// RF-63 RN-06 CP-40 @PC-1 HU-02 "Fiambre por importe que no da gramos exactos"
func TestPesablePorImporte_NoRecalculaImporte(t *testing.T) { … }
```
```ts
// RN-15 CP-37 @PC-1 HU-01 "El lector no cambia el total durante el cobro"
test('lectura ignorada con el modal de cobro abierto', …)
```
- Al menos un ID por archivo de prueba; idealmente por prueba.
- `scripts/agentes/trazabilidad.py` busca estos IDs en `*_test.go`, `*.test.ts`, `*.spec.ts`, `*.feature`.

## Escenarios por etapa
- Cada escenario tiene etiqueta `@PC-1`, `@PC-4`, `@AND-1`… Una tarea cumple **solo** los de la etapa en curso.
- Un mismo HU puede tener escenarios de varias etapas (HU-02: `@PC-1` panel y gramos; `@PC-4` etiqueta de balanza). Los otros van a "fuera de alcance" en el análisis.
- Las teclas de etapas posteriores se muestran deshabilitadas en la ayuda `H`.

## Qué cubre cada tarea
El criterio *Acepta* del plan manda (por ejemplo, T-PC1-16 → CP-04, CP-29, CP-31, CP-34, CP-43 y "Billetes rápidos acumulados" de HU-18). El análisis agrega los RF/RN que la descripción cita entre paréntesis.

```bash
python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16   # IDs de la tarea y si tienen pruebas
python3 scripts/agentes/trazabilidad.py --etapa PC-1       # RF y CP de la etapa
python3 scripts/agentes/trazabilidad.py --id RF-63         # dónde se prueba un ID
```

## Definición de terminado (sección 12 + CLAUDE.md)
1. Escenarios Gherkin de la etapa en curso cumplidos y pruebas en verde.
2. Pruebas del dominio y, si hay sistema externo, con su adaptador falso.
3. Centavos e idempotencia respetados.
4. Funciona sin internet si el requisito no depende de la red.
5. Acciones de RN-21 en `LOG_AUDITORIA` (y PIN donde corresponde).
6. Atajos y ayuda `H` actualizados si hay teclas.
7. `CHANGELOG` actualizado; cambios al documento maestro solo aprobados.
Checklist operativa: `.agents/checklists/terminado.md`.
