# Estado — ARCA lento frena el cajón y el ticket

Fase actual: cerrada (Dueño, 2026-12-16) · rama `corregir/outbox-carriles` (worktree `pos-corregir`) · flujo corregir

## Qué era
El outbox tenía un solo worker: una emisión en ARCA (hasta 9 s, y varias en fila si volvía internet) demoraba el cajón y el ticket de la venta siguiente (RN-13). Estaba anotado en el ADR 0018 para revisar al armar la cola fiscal.

## Pruebas (rojas primero)
- `shared/outbox/carriles_test.go`: 5 pruebas (no compilaban sin carriles). El caso que las motivó se midió antes con una prueba temporal: cajón a los 5,0 s con 5 emisiones de 1 s delante.
- `hardware/adaptadores/fiscal/fuente_test.go` → `TestFuente_EmisionEnCursoNoEsFalla`: roja, «EN_PROCESO con 1 intentos: ConError = true».

## Arreglo
ADR 0074. Sin migración ni cambios de estados.

## Verificación
- `go test` de outbox, hardware, fiscal, pos y cmd/server: en verde.
- `go test -race` de los workers y carriles: en verde.
