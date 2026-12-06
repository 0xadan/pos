# Revisión — T-PC1-18 Caja: movimientos y cierres

## Ronda 1 (2026-12-06)

### Resumen de veredictos
| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 1 |
| `revisor-dinero` | APROBADO | 0 | 0 | 1 |
| `revisor-datos` | APROBADO | 0 | 0 | 1 |
| `revisor-pagos` | APROBADO | 0 | 0 | 1 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-caja` | CAMBIOS REQUERIDOS | 1 | 1 | 2 |

### Hallazgos a corregir (vuelta a F3)
1. **[BLOQUEANTE] (`revisor-caja`)** `backend/internal/shared/atajos/catalogo.go:51` y `testdata/teclado/catalogo.json:120` — La descripción de `cierre_z` (`Z`) en la ayuda `H` dice `"Cierre Z (cierre + backup)"`, prometiendo backup cuando el backup recién se implementa en T-PC1-25 (`02-plan.md`: "Ningún texto promete backup").
   - **Acción:** cambiar a `"Cierre Z"` en `catalogo.go` y `testdata/teclado/catalogo.json` (y ajustar pruebas si alguna fija la cadena anterior).
2. **[IMPORTANTE] (`revisor-caja`)** `frontend/src/components/ModalCierreX.svelte:49` y `frontend/src/components/ModalReimprimirCierre.svelte:62` — No mueven el foco adentro del diálogo en `onMount`, por lo que teclear dígitos o `*` en modo Modal modifica `#campo-codigo` detrás del modal (RN-15).
   - **Acción:** agregar `tabindex="-1"` al `<div role="dialog">`, enfocarlo en `onMount`, restaurar el foco previo al desmontar (como `ModalAyuda.svelte`), y sumar verificación en `frontend/e2e/caja-cierre.spec.ts`.
3. **[MENOR] (`revisor-caja`)** `frontend/src/views/CajaPC.svelte:996` — `alCerrarZ` no limpia `entradaCodigo` ni `ultimaVentaAviso`.
   - **Acción:** limpiar ambos en `alCerrarZ`.
4. **[MENOR] (`revisor-caja`)** `frontend/src/components/ModalPagoProveedor.svelte:182` — Si `cargar()` falló al abrir y `proveedores` quedó vacío, `Enter` pisa el error previo con `"No hay proveedores..."` en lugar de reintentar `cargar()`.
   - **Acción:** si `proveedores.length === 0` y hubo error de carga, reintentar `cargar()` al confirmar.

### Hallazgos menores anotados (no bloquean)
- `revisor-alcance`: desvíos visibles en `03-implementacion.md` marcados con `Aprobado: —` → se confirman explícitamente con el Dueño en la parada de F7.
- `revisor-dinero`: `frontend/src/lib/cajaApi.ts` no valida los argumentos de entrada (`montoCentavos`, `contadoCentavos`, `esperadoVistoCentavos`) antes de enviar el `POST` (los modales y el backend ya validan).
- `revisor-datos`: `backend/migrations/movimiento_caja_test.go` no tiene caso explícito de `INSERT OR IGNORE` (el trigger ya lo cubre).
- `revisor-pagos`: `TestRepositorio_ResumenTurno_SumaPorPagoTurnoID` solo inserta pagos `APROBADO` (las consultas filtran correctamente `APROBADO` y `venta_id IS NOT NULL`).

## Ronda 2 (2026-12-06)
- `revisor-caja`: **APROBADO** sin hallazgos.
  - Verificados: `"Cierre Z"` en `catalogo.go` y `catalogo.json`; foco y aislamiento de teclado en `ModalCierreX.svelte` y `ModalReimprimirCierre.svelte` (+ E2E); limpieza en `alCerrarZ` (`CajaPC.svelte`); reintento en `ModalPagoProveedor.svelte` (+ E2E).

**Resultado F4:** APROBADO por los 6 revisores (`alcance`, `dinero`, `datos`, `pagos`, `seguridad`, `caja`). Pasa a F5.
