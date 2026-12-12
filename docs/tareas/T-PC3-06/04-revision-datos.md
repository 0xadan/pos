# T-PC3-06 - Revisión de datos (F3, `git diff 023d059..HEAD`)

Sin BLOQUEANTES. Migración 0023 nueva, ninguna existente modificada (`git diff --name-status`: solo `A`).

## BLOQUEANTE
Ninguno.

## IMPORTANTE
1. `backend/internal/hardware/adaptadores/fiscal/fuente.go:41-62`: la lista de comprobantes (`ComprobantesDeVenta`, línea 42) se lee antes y en otra lectura que el estado del evento (`EstaProcesado`, línea 52). Si el evento de facturación pasa a PROCESADO entre las dos lecturas, `Resuelta=true` con la lista vieja (sin la factura nueva). El ticket sale sin factura y se da por resuelto, sin reintento. Arreglo: leer el estado del evento primero y la lista después, o las dos en un mismo `EnLectura` (mismo snapshot). Si el evento ya estaba PROCESADO antes de listar, la lista seguro lo incluye.
2. `backend/internal/fiscal/adaptadores/sqlite/comprobantes.go:~151` (`ListarComprobantesVenta`, `WHERE c.venta_id = ?`): no hay índice por `venta_id` sobre `comprobante_fiscal`. Los únicos son los de 0019 y el parcial de 0020 (`comprobante_fiscal_c_venta`, solo tipo 11 sin pago ni cobro), que SQLite no usa para esta consulta. Hace un recorrido completo en cada apertura de Alt+T y en cada impresión de ticket. Con miles de comprobantes en HDD se nota. Agregar migración 0024 con `CREATE INDEX comprobante_fiscal_venta ON comprobante_fiscal (venta_id) WHERE venta_id IS NOT NULL` (nunca editar 0023 si ya está aplicada).

## MENOR
1. `backend/migrations/0023_entrega_comprobante.sql:5`: el trigger usa `BEFORE UPDATE OF entrega`, así que solo dispara si la columna figura en el `SET`. Es lo buscado y no se puede saltear en la práctica (el `UPDATE ... SET entrega` siempre la nombra). `INSERT` con `entrega` y sin CAE no está cubierto, pero 0019 obliga `estado='PendienteCAE'` en el alta y ese estado no puede tener CAE; falta solo la prueba. Sugerencia: agregar a `entrega_comprobante_test.go` un `INSERT` con `entrega` y comprobar que falla por el CHECK de 0019 o por un trigger. Hoy el INSERT con `entrega='IMPRESO'` y sin CAE pasa (el alta no lo valida). Si se quiere cerrar, es otra migración hacia adelante: `BEFORE INSERT ... WHEN NEW.entrega IS NOT NULL`.
2. `comprobantes.go` `FijarEntrega`: el `UPDATE` no verifica filas afectadas. Es intencional en `MarcarImpresos` (saltea ids sin CAE) pero en `RegistrarEntrega` (`entrega.go:70`) la validación previa corre en la misma transacción de escritura, así que no hay carrera. Documentado, sin acción.
3. `IMPRESO` con `sobrescribir=true` pisa DIGITAL/RECHAZADO sin dejar historial (`updated_at` cambia pero no queda el valor anterior). Es la regla del plan ("acción deliberada"); confirmar que no requiere `LOG_AUDITORIA` (RN-21).

## Verificado sin hallazgos
- Trigger 0023 y 0019: `comprobante_fiscal_inmutable` no menciona `entrega` ni `updated_at`, así que no se pisan. El trigger nuevo cubre "solo con CAE" y "nunca vuelve a NULL"; sobrescribir entre valores no nulos queda permitido. No toca `DELETE` ni las demás tablas de solo agregado; `comprobante_fiscal_sin_delete` sigue.
- `updated_at` se escribe en `FijarEntrega` con `db.Fecha(ahora)` (UTC, formato único, pasa el CHECK GLOB). El reloj viene de `s.reloj`.
- `MarcarImpresos` corre en el `Aplicar` del cierre del outbox, misma transacción que PROCESADO (`outbox.go:286-287`, `manejadores.go:334`); sin red ni impresora dentro; idempotente (`AND entrega IS NULL` en el modo no sobrescribe).
- `outbox.EstaProcesado`: lectura por clave primaria, `ErrNoRows` da `false`, sin cambiar el contrato del outbox.
- Las nuevas consultas son de solo lectura (salvo `FijarEntrega`) y usan el `Ejecutor` recibido; los `JOIN cuit_monotributo` son por FK, nunca pierden filas.
- `fecha_cbte` se lee como `YYYY-MM-DD` y se corre a mediodía UTC: ok para mostrar en Buenos Aires.
