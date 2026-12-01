# Estado — T-PC1-06 Importador StarPOS (CSV)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | (ninguno — tarea cerrada; siguiente en el plan: `T-PC1-07`) |
| Plan aprobado | sí |
| Commit base | `46c6d701e21b7b64ae7fb92cb6705c4899112e1a` |
| Etapa | PC-1 |
| Marcas | `[Bloquea: pendiente 10]` — CSV reales de StarPOS ya presentes en `testdata/starpos/` (`ARTICULOS1.csv`, `ARTICULOS.csv` y 4 `VENTAS_*.csv`, sin trackear en git todavía) |
| Revisores previstos | `revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-seguridad`, `verificador` |

## Preguntas abiertas
- (ninguna — todas respondidas en F1; tope máximo de importes `$100.000.000` / `10.000 u/pack` se confirmará junto con el plan en Parada 1)

## Decisiones tomadas en la tarea
- Pendiente 10 desbloqueado: los CSV de StarPOS están presentes en `testdata/starpos/`.
- **Barra inválida/reservada:** se descarta la `barra` inválida/reservada y se asegura `referencia` libre (el producto queda ubicable por su referencia).
- **Equivalencias de genéricos:** tabla configurable con `Ver*`→`04`, `HU*`→`05`, y exactos `01`→`01`, `02`/`000000002`→`02` (cuando el tipo es `PRECIO-LIBRE`).
- **`PRECIO-LIBRE` y `BALANZA-PRECIO` no genéricos:** se importan como `NORMAL` con su precio de lista y advertencia en el resumen para revisarlos.
- **Filas inactivas (`activo = 'N'`):** se omiten por defecto, con opción configurable para incluirlas.
- **Columna `costo`:** opción configurable `sumar_iva_al_costo` (por defecto `true` para CSVs de StarPOS, multiplicando `costo × (1 + iva/100)` con redondeo mitad lejos de cero en `shared/dinero`, porque StarPOS exportaba costo neto con 21% IVA aunque el comercio es Monotributo).
- **Idempotencia vs duplicados:** repetido en el mismo CSV (o `barra` de otro producto) = duplicado sin pisar; ya existente en la base (por referencia o barra) = se omite sin duplicar por defecto, y con flag opcional `actualizar_existentes` actualiza precio/costo dejando historial `IMPORTACION`.

- **Topes máximos (pendiente T-PC1-05):** `$100.000.000` (`10_000_000_000` centavos) en importes y `10.000` unidades/pack aprobados en Parada 1.
- **Migración `0003_importador_mapeo.sql`:** aprobada en Parada 1 junto con ADR `0008` para idempotencia 100% de renumerados sin barra válida.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-11-30 | Antigravity / orquestador | F0 | Inicio de T-PC1-06; T-PC1-01..05 tildadas; `testdata/starpos/` presente; commit base `46c6d701e21b7b64ae7fb92cb6705c4899112e1a` |
| 2026-11-30 | Antigravity / analista-requisitos | F1 | Análisis completo en `01-analisis.md` contra los CSV reales; parada motivo A por 6 definiciones bloqueantes |
| 2026-11-30 | Dueño / orquestador | F1→F2 | Definiciones 1–6 aprobadas; arranca diseño técnico con `arquitecto` |
| 2026-11-30 | Antigravity / arquitecto + qa-pruebas | F2 | Plan técnico y de pruebas completo en `02-plan.md`; Parada 1 esperando aprobación del Dueño |
| 2026-12-01 | Dueño / orquestador | F2→F3 | Plan aprobado en Parada 1 (incluyendo topes y `0003_importador_mapeo.sql`); arranca `qa-pruebas` (pruebas primero) |
| 2026-12-01 | Antigravity / qa-pruebas | F3 | 21 pruebas escritas en rojo (ver `03-implementacion.md`); arranca `dev-backend` |
| 2026-12-01 | Antigravity / dev-backend | F3→F4 | Implementación completa en verde (`make test`, `make lint`, guardarraíles 0 errores); arranca F4 en paralelo |
| 2026-12-01 | Antigravity / revisores F4 | F4 | Ronda 1: `alcance` APROBADO; `dinero`, `seguridad` y `datos` CAMBIOS REQUERIDOS (3 IMPORTANTE + 6 MENOR). Enviado a `dev-backend` |
| 2026-12-01 | Antigravity / dev-backend + revisores F4 | F4→F5 | Ronda 2: `dinero`, `seguridad` y `datos` APROBADOS sin hallazgos; arranca F5 (`verificador`) |
| 2026-12-01 | Antigravity / verificador | F5→F6 | Verificación APROBADA (`make test`, `make lint`, guardarraíles 0 errores, trazabilidad 2/2); arranca F6 (`documentador`) |
| 2026-12-01 | Antigravity / documentador | F6→F7 | `CHANGELOG.md`, ADR `0008` y `06-cierre.md` completos; Parada 2 esperando aprobación de cierre |
| 2026-12-01 | Dueño / orquestador | F7 | Aprobado el cierre: `T-PC1-06` tildada en `docs/PLAN_IMPLEMENTACION.md` y commit realizado |
