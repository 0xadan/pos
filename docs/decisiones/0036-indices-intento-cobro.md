# 0036 — Índices sobre intento_cobro para el vínculo manual y los cobros recibidos

- Estado: aceptada (2026-12-11). Cierra la deuda de índices de ADR 0035.
- Tarea: T-PC2-08
- Requisitos: RF-80, RN-12, RN-23

## Contexto
ADR 0035 dejó medir tres consultas que recorrían `intento_cobro` por `json_extract(respuesta_json, '$.id_externo')`: `cobrosSinVinculo`, `pagosPendientes` y `PagoExternoUsado`. Medición (`POS_MEDIR=1`, `TestMedicionIndices_ADR0035`, mediana de 20 corridas, PC de desarrollo, no el HDD del local):

| Consulta (10.000 filas) | Antes | Después |
|---|---|---|
| cobrosSinVinculo | ~108 s (SCAN por cobro) | ~65 ms (devuelve ~5.000 filas) |
| pagosPendientes | ~82 ms | ~83 ms (devuelve las 10.000 filas) |
| PagoExternoUsado (id inexistente) | 14 ms (SCAN) | ~0,06 ms (SEARCH) |

Con 50 filas todas quedan por debajo de 1,1 ms.

## Decisión
Migración `0017_indices_intento_cobro.sql` (solo hacia adelante, sin tocar tablas ni triggers de solo agregado):
- `intento_cobro_id_externo` sobre `CAST(json_extract(respuesta_json, '$.id_externo') AS TEXT) WHERE estado = 'Aprobado'`. El `CAST` es necesario: sin él SQLite comparaba contra `cobro_recibido.id_externo` (afinidad TEXT) y no usaba el índice (SCAN del índice). Las consultas de `cobros_recibidos.go` e `intentos.go` usan la misma expresión. El `CAST` también corrige la comparación cuando el `id_externo` se guardó como número JSON (sin él, número contra texto nunca coincidía). Las mediciones salen de `POS_MEDIR=1`.
- No se crea índice para el primer intento de la venta (`MIN(created_at)`): `EXPLAIN` muestra `SEARCH ... USING INDEX sqlite_autoindex_intento_cobro` (el `UNIQUE (venta_id, numero)` de 0015) y una venta tiene pocos intentos, así que un `(venta_id, created_at)` no aportaba. Se sacó de 0017 antes de aplicarla en producción.
No hace falta índice nuevo en `pago` (`pago_id_externo`, `pago_cuenta_cobro`) ni en `cobro_recibido` (`cobro_recibido_cuenta_fecha`).

## Consecuencias
Los tiempos que quedan en `cobrosSinVinculo` y `pagosPendientes` con 10.000 filas son costo de devolver y leer miles de filas (escenario sintético donde todas están pendientes); en uso real hay pocas. La búsqueda por ID ya no depende del tamaño de la tabla. Los 50 ms se midieron en la PC de desarrollo; en el HDD del local pueden variar.
