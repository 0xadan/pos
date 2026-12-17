# Plan — T-PC5-05 Visor del cliente (contrato)

Estado: **reconstruido** en T-PC6-13 (PC-5 H8b). La tarea se cerró sin plan escrito; este contrato se tomó del código (`pos/servicio/visor.go`, `pos/servicio/seguidor_qr.go`, `pos/adaptadores/http/visor.go`, `permisos/rutas.go`). Si algo no coincide con el código, manda el código.

## Qué hace
Con `visor_cliente_enabled` encendido (apagado por defecto, `config/features.json`), la caja manda a la segunda pantalla los ítems, el total y el cobro QR abierto (para el aviso «Escaneá el QR de la caja»). No muestra costos, cliente, cuenta de cobro ni operador. Sin internet. No tiene migración ni dispositivo propio: usa la sesión de «Caja PC» (ADR 0010 y `docs/tareas/T-PC5-05/ESTADO.md`).

## Contrato

| Canal | Ruta o mensaje | Pide | Devuelve | Errores | Permiso |
| :--- | :--- | :--- | :--- | :--- | :--- |
| HTTP | `GET /api/visor/ticket` | — | `200` `VisorTicket` (ver abajo) | `404 visor_apagado` «El visor del cliente está apagado.» | Cajero y Dueño (`Permitidas`) |
| WebSocket | `ticket_visor` | — | Mismo `VisorTicket` | — | Solo con el flag encendido |

**`VisorTicket`:** `estado` (`vacio` | `en_curso` | `esperando_pago`), `items` (lista; vacía si no hay ticket), `total_centavos`, `descuento_centavos` (≤ 0) y `recargo_centavos` (≥ 0) (T-PC5-05 pantalla: suma de las líneas `AJUSTE` activas —descuentos, ofertas, recargos y el recargo de cuotas— sin descripción; Σ `items.importe_centavos` + descuento + recargo = `total_centavos`), `cobro_qr` (`null` o `{venta_id, monto_centavos, estado, vence_en}`).

`items` no trae las líneas `AJUSTE` ni las suprimidas (cantidad 0); `SENA` y `ENVASE` van como filas con su descripción.

**`VisorItem`:** `descripcion`, `cantidad_milesimas`, `precio_unitario_centavos`, `importe_centavos`. Sin ids, costos ni marcas internas.

## Cuándo sale el mensaje
- Tras cada `POST`, `PUT` o `DELETE` con respuesta 2xx bajo `/api/caja/` (middleware `AvisarVisor`).
- Al confirmar el poller un pago QR, manda el estado vacío.
- Si se corta la conexión, la pantalla pide el estado actual con `GET /api/visor/ticket`.

## Pantalla
Diferida: `/visor-cliente` en `docs/tareas/FRONTEND-PENDIENTE.md`. Un dispositivo VISOR con token propio queda anotado allí como pendiente (no se hizo).

## Pruebas
`pos/servicio/visor_test.go` y `pos/adaptadores/http/visor_test.go` (T-PC5-05).

---

# Plan de pantalla (modo frontend, 2026-12-17)

## Tanda 0 — Corrección de backend (pedida por el Dueño en el diseño)
- `pos/servicio/visor.go`: `VisorTicket` suma `descuento_centavos` y `recargo_centavos` (`dinero.Centavos`, siempre presentes, 0 sin ajustes). `items` excluye `Tipo == AJUSTE` y `CantidadMilesimas <= 0`. Los ajustes se suman con la suma con control de desborde que ya existe (o `int64` con chequeo); sin `float`.
- Pruebas (`pos/servicio/visor_test.go`, RF-52): ticket con 2 productos + descuento manual + recargo → `items` con 2 filas sin la línea de ajuste, `descuento_centavos` < 0 y `recargo_centavos` > 0 exactos, invariante Σ = total; una línea suprimida no aparece; claves del JSON actualizadas (`cobro_qr, descuento_centavos, estado, items, recargo_centavos, total_centavos`); oferta automática cuenta como descuento. Prueba http si fija las claves.
- `02-plan.md` (contrato de arriba) y `FRONTEND-PENDIENTE.md` se actualizan con los campos nuevos.

## Tanda 1 — Pantalla
Archivos nuevos: `frontend/src/views/VisorCliente.svelte`, `frontend/src/components/visor/*` (si hace falta partir), `frontend/src/lib/visor.ts` (lógica pura: detalle de fila, artículos, aviso QR, filas visibles), `frontend/src/lib/visorApi.ts` (GET), `frontend/src/stores/visor.svelte.ts` (estado: ticket, pagado, sin conexión, apagado), con sus `*.test.ts`.
Cableado (mínimo): `stores/ruta.svelte.ts` suma `'visor-cliente'`; `App.svelte` la muestra a pantalla completa (sin `main` de la caja ni marco de gestión); `stores/conexion.svelte.ts` reenvía los mensajes a `visor.alMensajeWS`.

Comportamiento:
- Ruta `#/visor-cliente` (con sesión emparejada; sin sesión, la pantalla de emparejar de siempre).
- Al montar, al reconectar el WebSocket y al llegar `configuracion_cambiada`: `GET /api/visor/ticket`. `404 visor_apagado` → estado «apagado».
- `ticket_visor` reemplaza el ticket. `cobro_visor` con `Aprobado` → «¡Gracias!» + «Pagaste $<monto>» durante 5 s o hasta un `ticket_visor` con ítems; después, el estado que corresponda (vacío). `Vencido`, `Cancelado`, `Rechazado` → se quita el aviso del QR. `Creado`/`Timeout`/en espera → aviso.
- Estados: `vacio` → «¡Bienvenido!»; `en_curso` (o `esperando_pago` sin QR) → lista + total; `esperando_pago` con `cobro_qr` en espera → aviso «Escaneá el QR de la caja» (+ monto solo si ≠ total). Sin WebSocket 5 s seguidos → «Sin conexión / Reconectando…» tapa todo (no quedan importes viejos); al volver, GET.
- Fila: cantidad entera (`cantidad_milesimas % 1000 == 0`) → número a la izquierda y, si > 1, «$X c/u»; con fracción → «1» y «0,250 kg × $12.000/kg». Cabecera «N artículos» (unidades enteras suman su cantidad; pesables, 1; «1 artículo» en singular). Última fila destacada.
- Lista: llena de arriba hacia abajo; si no entran, solo las últimas filas enteras (9 en 1366×768, 11 en 1920×1080), sin barra.
- Descuento/recargo: renglones arriba del total, en el panel «Total».
- Escala `em`: 16 px base, 20 px desde 1600 px de ancho. Colores y letra de `docs/diseno/GUIA-ALMACEN.md` / dibujos `almacen/`. Sin teclas, sin botones, sin sonidos; no captura el teclado.
- Importes con el formateador de pesos existente (`$1.250,50`; sin decimales si son ,00 como en la caja).

## Pruebas
- Vitest: `lib/visor.test.ts` (detalle de fila, artículos, aviso QR por estado, monto del aviso, filas visibles), `stores/visor.svelte.test.ts` (ticket_visor, cobro_visor Aprobado 5 s con reloj falso, «gracias» sobrevive al `ticket_visor` vacío, corte 5 s → sin conexión, reconexión pide GET, 404 → apagado, `configuracion_cambiada` repide).
- Playwright `e2e/visor-cliente.spec.ts` (**HU-13 @PC-5, CP-16**): dos páginas con la misma sesión, flag encendido; la caja escanea, el visor muestra ítems y total en vivo; la caja cobra con `3` QR → el visor muestra «Escaneá el QR de la caja»; aprobado (adaptador falso) → «¡Gracias!». Más: descuento visible arriba del total; flag apagado → mensaje.
- Comparación lado a lado (`disenador`) de los 10 estados contra `almacen/project/Visor*.dc.html` (+ el de descuento y apagado como diferencias listadas).

## Zonas
`pantalla-visor-cliente` (tomada). No toca la zona `caja` (`CajaPC.svelte`, `components/caja/`, `teclado/`) ni `cobro` (el backend que cambia es `pos/servicio/visor.go`, solo lectura). `App.svelte`, `ruta.svelte.ts` y `conexion.svelte.ts` son cableado aditivo.

## Riesgo
Bajo-medio: solo lectura, sin migración, sin cobros. Revisores: alcance, caja (visible), pruebas, dinero (formato e invariante), disenador (comparación).
