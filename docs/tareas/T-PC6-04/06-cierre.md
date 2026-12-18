# Cierre — T-PC6-04 Stock opcional

Estado: **cerrada salvo [Frontend]** (modo backend). Revisión en `04-revision.md`, verificación en `05-verificacion.md`.

## Qué se hizo
- Backend del stock opcional (RF-19, RN-05), en modo `backend`: la pantalla queda diferida en `docs/tareas/FRONTEND-PENDIENTE.md`.
- Migración `0054_stock_opcional` (provisoria; la renumera `carril.sh integrar`): columnas de control y de saldo en producto y categoría, tabla `movimiento_stock` de solo agregado, saldo que solo mueve un movimiento (triggers).
- Con el control apagado (por defecto) nada cambia. Con el control prendido, la venta, la devolución (repone lo que descontó) y la compra (suma) mueven stock en la misma transacción. Nunca bloquean.
- Ajuste manual de stock (`POST /api/productos/{id}/stock/ajuste`): solo Dueño verificado, con motivo y clave de solicitud, sin PIN ni `LOG_AUDITORIA`.
- `controla_stock` de producto y categoría: solo el Dueño verificado puede cambiarlo, sin PIN.
- `stock_control_global` pasa a editable al instante (amplía el §4 del ADR 0025).
- Búsqueda de caja (`Alt+S`) y mapa de productos con stock y capital parado en Inmovilizado.
- Pruebas en Go: dominio, migración, servicio, HTTP, permisos y servidor (tabla, SQLite temporal y HTTP). `make test` y `make lint` en verde; e2e en verde al repetir las specs intermitentes (`05-verificacion.md`).
- Documentación: ADR `0071-stock-opcional-movimientos`, propuesta `0046-movimiento-stock-7-2` (pendiente del Dueño), dos ideas en `docs/ideas.md`, entrada en CHANGELOG, entrada en `FRONTEND-PENDIENTE.md` y filas en los índices de ADR y propuestas.
- CLAUDE.md: sin cambios (la regla de registros de solo agregado ya cubre `movimiento_stock`; el stock no es parte del stack).

## Qué quedó fuera
- Pantalla (`Alt+S` en la búsqueda, casilla y ajuste en producto y categoría, interruptor en Configuración, columna en el mapa): en `FRONTEND-PENDIENTE.md`, después de `modo: diseno` y la aprobación.
- Bloqueo por falta de stock (RN-05 lo veda).
- Mínimos y máximos (ADR 0064); lotes y vencimientos (T-PC6-05).
- `AJUSTE_STOCK` con PIN y auditoría en RN-21: `docs/ideas.md`.
- Consulta del historial de movimientos: `docs/ideas.md`.
- Stock por el asistente (RN-24 lo veda) y explotar combos en componentes (el maestro no lo pide).
- Aprobación de la propuesta 0046 (`MOVIMIENTO_STOCK` en 7.2): pendiente del Dueño, sin aplicar al maestro.

## Entrada de CHANGELOG
```markdown
- T-PC6-04: **control de stock opcional, con historial de movimientos** (solo por dentro; la pantalla llega después). Con el control apagado, que es como viene, nada cambia: la venta no descuenta ni bloquea.
```
(La entrada completa, en rioplatense, ya está en `CHANGELOG.md`, en «Sin publicar → Agregado».)

## Mensaje de commit propuesto
```text
T-PC6-04: stock opcional con historial de movimientos
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño delegado: APROBADO (2026-12-16, Parada 2; riesgo alto) · Commit: el de este cierre en `tarea/T-PC6-04`

## Pantalla (modo frontend, 2026-12-18)
Estado: **cerrada** (backend y pantalla). Ficha con casilla «Controlar stock», stock y «Ajustar stock»; modal de ajuste; categorías; interruptor «Control de stock» en Configuración (con PIN); `Alt+S`/botón «Stock» en la búsqueda; ayuda `H` con `Alt+S` habilitada; «Capital parado» en el mapa. e2e `stock.spec.ts`. Diferencias con el dibujo en `03-implementacion.md`.
