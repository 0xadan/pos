# Revisión — T-PC6-03 Agenda de proveedores

Revisores: alcance, datos, dinero, seguridad, pruebas, rendimiento, caja, disenador

Commit revisado: rama `tarea/T-PC6-03` sobre base `d49bb71`. Ronda 1.

## Resumen
| Revisor | Bloqueantes | Importantes | Menores |
| :--- | :---: | :---: | :---: |
| revisor-alcance | 0 | 1 | 4 |
| revisor-datos | 0 | 0 | 4 |
| revisor-dinero | 0 | 0 | 1 |
| revisor-seguridad | 0 | 0 | 2 |
| revisor-pruebas | 0 | 0 | 3 (7/7 mutaciones muertas) |
| revisor-rendimiento | 0 | 0 | 3 |

## Hallazgos
- **IMPORTANTE (alcance) — corregido.** El cambio de formato del importe del aviso («$ 150.000,00» del plan → `FormatearPantalla`, «$150.000») no estaba anotado como desvío. Anotado en `03-implementacion.md` → «Desvío (F4, ronda 1)». Es el formato de pantalla vigente del POS; no cambia el contrato JSON.
- MENOR (alcance, pruebas): las pruebas de servicio del plan se cubren por HTTP (desvío anotado). Queda así.
- MENOR (alcance): un `agenda.go` por capa en vez de archivos separados (desvío anotado). Queda así.
- MENOR (alcance): F6 pendiente (CHANGELOG, ADR 0069, propuesta 0044, FRONTEND-PENDIENTE, idea en `docs/ideas.md`). Se hace en F6.
- MENOR (alcance): `make test-e2e` entera en F5 porque cambia la entrada de `POST /api/compras` y `/boleta/confirmar`. Se hace en F5.
- MENOR (datos): `Comparacion` lee pedido, compras y renglones sin una transacción de lectura común; una compra cargada en el medio puede desalinear `compras` y `renglones` en una respuesta. Solo informativo (una nueva consulta lo corrige); anotado.
- MENOR (datos): el trigger `pago_pendiente_proveedor_sin_reemplazo` hace inalcanzable el error `UNIQUE` de `clave_solicitud`; el servicio busca la clave antes, con una sola conexión de escritura. Anotado en el ADR.
- MENOR (datos, rendimiento): `ListarPagos` de estados finales ordena por `cerrado_en` sin índice; despreciable con el volumen del local (corrección futura: migración nueva con índice).
- MENOR (datos): `aceptar_repetido` no entra en la comparación de «mismos datos» por clave (correcto: solo afecta la validación). Al ADR.
- MENOR (dinero): suma de milésimas sin cota explícita; las cantidades ya vienen acotadas por la validación de compras.
- MENOR (seguridad): `clave_solicitud` sin tope de largo propio (la acota `MaxCuerpo`); igual que las otras claves del POS. Anotado.
- MENOR (seguridad): `recortarClave` refleja el nombre del campo sobrante (ya topado a 40). Sin cambio.
- MENOR (rendimiento): `AvisosPagos` y el chequeo de repetidos cargan los PENDIENTE (conjunto chico). Sin cambio.
- MENOR (pruebas): M3 (anular con compras) muere en HTTP, no en `cmd/server`; esperable.

## Mutaciones (revisor-pruebas)
M1 otro `pedido_id` misma clave · M2 validar antes de la clave · M3 anular con compras · M4 no sumar compras · M5 `DiaLocal` en UTC · M6 ignorar `pago_repetido` · M7 aviso de mañana con `d == 2`: las 7 mueren.

## Decisión
Sin bloqueantes ni importantes abiertos tras la ronda 1. Pasa a F5.

## Ronda de pantalla (modo frontend)
Revisores: alcance, caja, pruebas, diseñador (ver `diseno-comparacion.md`).
| Revisor | Hallazgo | Severidad | Resolución |
| :--- | :--- | :--- | :--- |
| alcance | Falta anotar la pantalla en `03-implementacion.md`; sin e2e del aviso en Control | MENOR | anotado; sin e2e propio (sin artboard) |
| caja | Clave reutilizada tras error de red con datos corregidos: el 409 sale como aviso con el mensaje del backend | MENOR | sin cambio |
| caja | `PedidoNuevo` crea el pedido con un solo escaneo (decisión del Dueño delegado); lectura durante el POST se ignora sin sonido | MENOR | sin cambio |
| pruebas | 6 mutaciones, 2 sobrevivieron (`.trim()` de `textoAviso`; `?? createdAt` en `armarAgenda`) | IMPORTANTE | tests agregados en `agendaVista.test.ts` |
