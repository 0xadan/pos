# T-DIS-06 — API para gestión (decisión 1)

Rama `t-dis-06-api`. Sin migraciones, sin dependencias nuevas. Los cambios son aditivos: ningún campo existente cambia de nombre ni de tipo.

## 1. Productos — `GET /api/productos` y `GET /api/productos/total`

**Lo que había:** el filtro `tipo` ya existía (`NORMAL`, `PESABLE`, `PRECIO_LIBRE`; otro valor da 400 `datos_invalidos`). La lista es **paginada**: hasta 500 por pedido (`limite` 1–500, por defecto 500) y `desde_id` exclusivo, en orden de id. No daba total. Con más de 500 productos, la pantalla tiene que paginar con `desde_id`.

**Nuevo en cada fila de la lista** (solo en la lista; `GET /api/productos/{id}` no cambia):

```json
{ "id": 7, "nombre": "Yerba Playadito 1 kg", "tipo": "NORMAL", "plu": null, "...": "...", "codigo_principal": "7790387000013" }
```

`codigo_principal` (string o `null`): el menor código de unidad (`unidades_por_pack = 1`); si solo tiene packs, el menor código de pack; sin códigos, `null`. Los pesables muestran el `plu` y los genéricos el `codigo_generico`, que ya vienen. Una sola consulta extra por página (`row_number()` sobre `codigo_barra` con `IN`), sin N+1.

**Ruta nueva:** `GET /api/productos/total?tipo=&texto=&categoria_id=&rubro_id=&marca=&proveedor_id=&incluir_bajas=` → `200 {"total": 4012}`. Mismos filtros y validaciones que la lista (400 `datos_invalidos`); `desde_id` y `limite` se ignoran.

## 2. Cuenta del cliente — `GET /api/clientes/{id}/movimientos`

**Lo que había:** la lista viene **entera** (sin límite), de la más nueva a la más vieja (`fecha_hora DESC, id DESC`). El saldo del cliente es `SUM(monto_centavos)`.

**Nuevo en cada movimiento** (solo en esta ruta; la respuesta de `POST /api/clientes/{id}/pagos` no cambia):

```json
{ "id": 12, "tipo": "CARGO", "venta_id": 40, "monto_centavos": 620000, "...": "...",
  "venta_numero_ticket": 81, "saldo_despues_centavos": 2120000 }
```

- `venta_numero_ticket` (entero o `null`): `venta.numero_ticket` de la venta del movimiento; `null` si no viene de una venta (pago, saldo inicial, ajuste).
- `saldo_despues_centavos` (entero, centavos `int64`): saldo después de ese movimiento, calculado en el backend (`dominio.ConSaldoCorrido`) en el mismo orden de la lista. El del primer elemento es igual a `cliente.saldo_centavos`.

## 3. «Reintentar ahora» — `POST /api/fiscal/pendientes/{id}/reintentar`

`{id}` es el id del comprobante. Sin cuerpo y **sin PIN**.

| Situación | Respuesta |
| :--- | :--- |
| `PendienteCAE`, no vencido, con su `ComprobanteEmisionPedida` `PENDIENTE` esperando el reintento | `200 {"resultado":"ADELANTADO"}` |
| Ídem, pero el evento está `EN_PROCESO`, ya le toca (otro clic, el worker lo tomó) o el último intento fue hace menos de 30 s | `200 {"resultado":"EN_CURSO"}` (no toca nada) |
| `PendienteCAE` sin evento abierto (serie trabada, ADR 0045 §3) | `409 serie_trabada` «Esa factura no se vuelve a probar sola: destrabala con el PIN.» |
| `RechazadaARCA` | `409 rechazado` «ARCA rechazó esa factura: corregila y reenviala con el PIN.» |
| Vencido (más de 5 días, ADR 0045 §2) | `409 vencido` «Pasaron más de 5 días: hay que destrabarla con el PIN.» |
| `FacturadaCAE` o `Descartado` | `409 no_pendiente` «Esa factura ya no está pendiente.» |
| No existe o id inválido | `404 no_existe` |

`GET /api/fiscal/pendientes` suma `"reintentable": true|false` en cada comprobante (true = `PendienteCAE` no vencido con evento abierto). `acciones` no cambia.

**Por qué es seguro.** Solo adelanta `proximo_intento` del evento que ya estaba abierto (`outbox.Adelantar`: `UPDATE … WHERE estado = 'PENDIENTE' AND proximo_intento > ahora`; no toca estado, intentos ni `ultimo_error`). No publica eventos, no toca el comprobante ni libera números. El worker corre el mismo `Emitir`, con el candado de la serie, un número en vuelo por serie (índice de 0019) y la consulta `FECompConsultar` antes de reenviar un número guardado (ADR 0039 §4, ADR 0043). Un vencido no se adelanta. Una serie trabada o un rechazado siguen pidiendo Destrabar o Reenviar con PIN. Los eventos en `ERROR` no se tocan: siguen sin reintento manual (limitación de ADR 0045).

**Último intento reciente (revisión F4).** No se adelanta si el último intento fue hace menos de 30 s (`servicio.EsperaMinimaReintento`): `200 EN_CURSO` sin tocar `proximo_intento`. El outbox no guarda la hora del último intento; se deduce de `proximo_intento` menos la espera que puso el outbox: `outbox.Espera(intentos)` si hay `ultimo_error` (falló) o `EsperaSerieOcupada` (30 s) si no lo hay (pase con `SeguirEn` por serie ocupada). Sin migración. Así muchos clics no gastan los intentos del outbox ni golpean a ARCA. El aviso del frontend no promete «ahora»: «Listo: se vuelve a mandar a ARCA apenas se pueda.» (`ADELANTADO`) o «Se está probando o se probó hace un momento. Sigue probando sola.» (`EN_CURSO`).

**PIN y auditoría: no.** No hay cambio de estado (7.4) ni de datos: cambia cuándo corre el reintento automático, no qué hace. RN-21 no lo lista y ADR 0045 §6 dice que sin cambio de estado no se audita. Queda una línea `slog.Info` con `comprobante_id` y `evento_id`. Muchos clics seguidos no producen más de un intento a la vez: con el evento ya vencido o en proceso, responde `EN_CURSO`.

## Tipos del frontend (solo `lib/*Api.ts`, campos opcionales)
- `productosApi.ts`: `Producto.codigoPrincipal?`, `FiltroProductos.tipo?`, `ClienteProductos.contar?(f)`.
- `clientesApi.ts`: `MovimientoCC.ventaNumeroTicket?`, `MovimientoCC.saldoDespuesCentavos?`.
- `pendientesApi.ts`: `ComprobantePendiente.reintentable?`, `ClientePendientes.reintentar?(id)` y `ResultadoReintento`.

## Pruebas
`lista_gestion_test.go` (catálogo HTTP), `saldo_corrido_test.go` (tabla), `cuenta_cliente_test.go` (contabilidad HTTP), `adelantar_test.go` (outbox), `reintentar_test.go` (fiscal servicio y HTTP; incluye «consulta y adopta el CAE sin reenviar», «reenvía el mismo número» y, desde la revisión F4, la tabla `TestReintentarAhora_UltimoIntentoReciente`: 10 s, 29 s, 30 s, quinta falla, tercera falla y serie ocupada). Con `go vet`, `staticcheck` y `make lint` limpios, y `make test` en verde.

## Desvíos
- El total va en una ruta aparte (`/api/productos/total`) y no en la respuesta de la lista: cambiar el arreglo por un objeto rompía a los clientes de hoy.
- El filtro `tipo` ya existía: no hubo que agregarlo.
- CHANGELOG sin cambios: la API sola no es visible. Lo anotan los carriles que usen estas rutas.
