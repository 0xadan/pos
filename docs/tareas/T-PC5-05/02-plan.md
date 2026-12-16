# Plan — T-PC5-05 Visor del cliente (contrato)

Estado: **reconstruido** en T-PC6-13 (PC-5 H8b). La tarea se cerró sin plan escrito; este contrato se tomó del código (`pos/servicio/visor.go`, `pos/servicio/seguidor_qr.go`, `pos/adaptadores/http/visor.go`, `permisos/rutas.go`). Si algo no coincide con el código, manda el código.

## Qué hace
Con `visor_cliente_enabled` encendido (apagado por defecto, `config/features.json`), la caja manda a la segunda pantalla los ítems, el total y el cobro QR abierto (para el aviso «Escaneá el QR de la caja»). No muestra costos, cliente, cuenta de cobro ni operador. Sin internet. No tiene migración ni dispositivo propio: usa la sesión de «Caja PC» (ADR 0010 y `docs/tareas/T-PC5-05/ESTADO.md`).

## Contrato

| Canal | Ruta o mensaje | Pide | Devuelve | Errores | Permiso |
| :--- | :--- | :--- | :--- | :--- | :--- |
| HTTP | `GET /api/visor/ticket` | — | `200` `VisorTicket` (ver abajo) | `404 visor_apagado` «El visor del cliente está apagado.» | Cajero y Dueño (`Permitidas`) |
| WebSocket | `ticket_visor` | — | Mismo `VisorTicket` | — | Solo con el flag encendido |

**`VisorTicket`:** `estado` (`vacio` | `en_curso` | `esperando_pago`), `items` (lista; vacía si no hay ticket), `total_centavos`, `cobro_qr` (`null` o `{venta_id, monto_centavos, estado, vence_en}`).

**`VisorItem`:** `descripcion`, `cantidad_milesimas`, `precio_unitario_centavos`, `importe_centavos`. Sin ids, costos ni marcas internas.

## Cuándo sale el mensaje
- Tras cada `POST`, `PUT` o `DELETE` con respuesta 2xx bajo `/api/caja/` (middleware `AvisarVisor`).
- Al confirmar el poller un pago QR, manda el estado vacío.
- Si se corta la conexión, la pantalla pide el estado actual con `GET /api/visor/ticket`.

## Pantalla
Diferida: `/visor-cliente` en `docs/tareas/FRONTEND-PENDIENTE.md`. Un dispositivo VISOR con token propio queda anotado allí como pendiente (no se hizo).

## Pruebas
`pos/servicio/visor_test.go` y `pos/adaptadores/http/visor_test.go` (T-PC5-05).
