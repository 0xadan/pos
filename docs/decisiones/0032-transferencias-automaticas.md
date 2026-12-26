# 0032 — Transferencias automáticas al CVU: búsqueda por monto exacto, ventana fija y confirmación con un toque

> Nota (2026-12-25, ADR 0115): el envío entre cuentas de Mercado Pago se reconoce por `operation_type == "money_transfer"` y se ofrece también en la caja y en el cobro de cuenta. Cambia las filas «Filtros» y «Origen de MP→MP» y la consecuencia «Alcance de MP→MP».

- Estado: aceptada (2026-12-09). Aplica la opción A de ADR 0002 con los filtros que ahí se fijaron. Ajusta el punto 6 de ADR 0031 (el mismo poller ya atiende transferencias).
- Tarea: T-PC2-05
- Requisitos: RF-08 (parte transferencias), RF-07 (token ya cifrado, sin cambios), RF-77 (Manual como respaldo), RN-03, RN-12, RN-15, RN-21 (sin acciones nuevas), CU-01 Alt. B, CP-06, CP-21, 7.4 (sin estados nuevos)

## Contexto
ADR 0002 confirmó con dos transferencias reales al CVU que `GET /v1/payments/search` las devuelve en segundos, y fijó los filtros para detectarlas. Falta llevarlo a la caja: `Espacio` + `2` debe buscar la transferencia por monto exacto dentro de la ventana de RN-03 (3 min antes de abrir el cobro, 5 min después), no usar las que ya cubrieron otra venta (RN-12, CP-21), y, si hay dos iguales, dejar elegir (CP-06).

Hoy no existían: un puerto de búsqueda de pagos, un adaptador real o falso de `payments/search`, ni la lectura de `transferencia_ventana` en el cobro. El documento maestro no tiene escenarios Gherkin `@PC-2`; la verificación se hace con CP-06 y CP-21.

Restricciones que pesan: `payments/search` es un endpoint legacy que Mercado Pago puede cambiar; la PC tiene que cobrar a mano si no hay internet (RF-77); el cajero no puede perder la venta por una consulta lenta.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Ventana de búsqueda | Fija por intento: `desde = abrió − antes_min`, `hasta = abrió + despues_min` | Deslizante: la parte "después" avanza hasta ahora mientras dura el cobro | RN-03 dice de `antes_min` antes de abrir el cobro a `despues_min` después. Deslizar contradice la regla |
| Pasada la ventana | El intento sigue `EsperandoPago`; botón **Revisar ahora** repite la búsqueda con la misma ventana; el cajero cancela o pasa a Manual | `Vencido` (o `Timeout`) a los `despues_min` | Decisión del Dueño (2026-12-09). No hay `expiration_time` en transferencia; un pago tardío dentro de la ventana no se pierde |
| Búsqueda después de la ventana | Hasta `hasta + 30 s` (demora de indexado de MP); después, cero llamadas a la red aunque el cobro siga abierto | Seguir buscando mientras el cobro esté abierto | Cumple "salida de red acotada" (CLAUDE.md, Red) |
| Un pago tardío | Cancelar y volver a `2`: abre una ventana nueva que cubre los 3 min anteriores | Ampliar la ventana del intento abierto | Mantiene la ventana fija de RN-03 |
| Filtros | ADR 0002: `approved` + `accredited`, `bank_transfer`, `cvu` (`EqualFold`), `account_fund`; `collector_id` igual a `mp_user_id` si viene; monto exacto; fecha dentro de la ventana | Sumar `payer` o `money_transfer` | `collector_id` descarta salidas de la propia cuenta. `CollectorID` 0 (ausente) no descarta |
| Origen de MP→MP | Fuera de esta tarea: solo `account_fund` (CVU) | Incluir `money_transfer` ahora | Decisión del Dueño. Ver ADR 0002, punto 7. Pasa a T-PC2-09 |
| Nombre del pagador | Nunca se muestra `payer` (es la cuenta receptora en `account_fund`). `bank_info.payer` no se muestra: nunca llegó con datos | Mostrar `bank_info.payer` si no está vacío | RN-03 dice "solo si MP lo informa"; en la PoC no lo informó. Desempate: monto, hora al segundo, últimos 6 del COELSA y n.º de operación |
| Monto | Igualdad exacta en centavos (`dinero.ParsearPuntoExacto`): `13000.005`, `1.3E+4` y negativos descartan ese pago, no la respuesta | `ParsearCentavos` (redondea) | Con `ParsearCentavos`, `12999.995` coincidiría con $13.000. Los centavos aleatorios de RN-03 (opcional) no se implementan |
| Paginación | Por offset de 30, hasta 5 páginas mientras `paging.total` supere lo leído; dedupe por `id`; si quedan páginas, aviso en el log | `limit=30` sin paginar | Con más de 30 pagos en la ventana se perdía la transferencia. Un error o 429 en una página posterior devuelve error y ningún pago (no se confirma con lectura parcial) |
| Confirmación | El cajero toca **Confirmar** (o Enter con la tarjeta elegida). Con exactamente 1 candidata queda preseleccionada, pero no cierra sola | Cerrar sola con una coincidencia | Decisión del Dueño (2026-12-09). CP-06 pide no cerrar solo con 2 o más; con 1 se ofrece |
| Persistencia de candidatas | En `intento_cobro.respuesta_json` (`candidatas: [{id, monto_centavos, creado, e2e_fin}]`, `e2e_fin` = últimos 6 del COELSA) y `ventana_desde`. Sin nombre ni datos personales | Solo en memoria | Sobreviven a recargas y reinicios; permiten confirmar sin red (RF-77) |
| Datos | Sin migración. `medio = TRANSFERENCIA` (0015), `pago.id_externo = mp:<id>` (UNIQUE, 0007), `idempotency_key` y `external_reference` internos (no se envían), `mp_order_id` NULL | Migración nueva | Las tablas ya admiten el caso |
| Confirmar | Con el lock del intento, en una transacción: `PAGO` `TRANSFERENCIA`, venta `Confirmada`, intento `Aprobado`, `VentaConfirmada` en outbox. No abre el cajón | Confirmar en dos pasos | Idempotencia y un solo `UNIQUE` como defensa. Repetir sobre `Aprobado` devuelve la vista sin efectos |
| Carrera por el mismo pago | El `UNIQUE` gana; la otra caja recibe "Esa transferencia ya se usó en otra venta. Elegí otra." y el pago sale de sus candidatas | Reservar el pago al elegir | Una sola defensa, sin estado extra |
| Cuenta sin caja | La transferencia no la necesita (solo token y `mp_user_id`) | Exigir caja | El CVU no depende de la caja |
| Convivencia con QR | Un intento abierto por cuenta (índice de 0015): QR y transferencia de la misma cuenta no conviven | Migración para permitir las dos | Una venta por vez en la caja |
| Consulta de un pago al confirmar | No (`GET /v1/payments/{id}`) | Consultar antes de confirmar | Necesita red y no agrega campos (ADR 0002). Confirmar usa lo guardado |
| Salida de red | `GET /v1/payments/search` solo mientras hay una transferencia abierta, desde el poller por cuenta (ADR 0031). Token solo en `Authorization`, sin redirecciones, timeout 5 s | Consulta global | Cumple la regla Red. Un 429 espera por cuenta |
| Errores de MP | 429 → `LimiteMP` con `Retry-After`. 401/403 → `ErrMPTokenRechazado`. Red, 5xx, timeout, JSON inválido u otro 4xx (incluido el código 2001) → `ErrMPSinConexion`. Tres búsquedas sin respuesta → `sin_conexion` | Clasificar cada código por separado | Igual que QR hoy. Ver consecuencias sobre el 401/403 |
| Pasar a Manual | Siempre habilitado en transferencia (no hay orden que resolver). Intento `Cancelado`, sin llamar a la API | Pedir confirmación de cancelar la orden | Transferencia no tiene orden en MP |
| Cajón | No se abre en transferencia (el dinero no es efectivo) | Abrir como en efectivo | Solo efectivo y `G`/`R`/`Alt+I`/`Y` abren cajón (propuesta 0009, ADR 0019) |
| Teclado y ayuda | `config/atajos.json` no cambia. `↑`/`↓`/`Enter` en la espera son locales a la pantalla y no entran al mapa de la ayuda `H` | Nueva tecla global | RN-15: el lector se ignora con sonido de error en el modal de cobro |
| Ventana en configuración | `config/features.json` → `transferencia_ventana` (0–60 min; si falta o está fuera de rango, 3/5). No es editable desde Configuración | Editable en la pantalla | El plan lo deja fuera de alcance (T-PC2-05). La e2e de la ventana usa `e2e/servidor.sh` con 0/1 |

## Decisión
Elegimos la **opción A** de cada fila. Resumen de lo que se implementa:

- **Puerto `PagosMP`** (`pagos/dominio`) con adaptador real (`GET /v1/payments/search`, `pagos/adaptadores/mercadopago`) y falso (`pagos/adaptadores/falso`, por prefijo de token: `TEST-` simula una transferencia a los 10 s, `TEST-transf-doble-` dos, `TEST-transf-nada-` ninguna). Mismo puerto para T-PC2-09.
- **Funciones puras** en `pagos/dominio/transferencias.go`: `EsTransferenciaCVU`, `Candidatas` (bordes inclusivos, desc, sin repetidos), `SinUsadas`, `IDExternoMP(id)` → `mp:<id>`, `FinE2E(e2e, 6)`.
- **Intento `TRANSFERENCIA`** sin orden en MP. Estados 7.4 sin cambios: `Creado → EsperandoPago` al abrir; `EsperandoPago → Aprobado` al confirmar; `EsperandoPago → Cancelado` al cancelar o pasar a Manual. No se usan `Vencido`, `Rechazado` ni `Timeout`.
- **Ventana fija** por intento (RN-03), `vence_en = hasta`. `ventana_desde` se guarda al abrir, así un cambio de config no mueve una ventana ya abierta.
- **Confirmación** con un toque, en una transacción con outbox (`VentaConfirmada`). Sin eventos nuevos.
- **Contrato**: `POST /api/caja/ticket/cobro-transferencia` (solo por el total), `POST .../cobro-transferencia/confirmar` (`{pago_id}`). Las rutas `GET /cobro-qr` y `verificar|cancelar|manual` sirven a los dos medios. WS `cobro_qr` suma `medio`, `candidatas` y `ventana_hasta`; `cobro_visor` no cambia.
- **Errores nuevos (409)**: `transferencia_no_ofrecida` (id fuera de las candidatas) y `transferencia_usada` (ya la tomó otra venta).
- **Nota para el documento maestro**: ninguna propuesta nueva.

## Consecuencias
- **Alcance de MP→MP**: el filtro solo acepta `account_fund`. Una transferencia desde otra cuenta de MP (`money_transfer`) no se ofrece en la caja; se confirma a mano (Manual). Queda para **T-PC2-09**, que ya tendrá el puerto y deberá verificar el tipo con una transferencia real antes de incluirlo (ADR 0002, punto 7).
- **Riesgo conocido (aviso para T-PC2-07)**: si el cajero toca **Pasar a Manual** o **Cancelar** con una candidata visible, el pago real de Mercado Pago queda sin `mp:<id>` en la base. Si después se cobra a mano el mismo pago, no hay vínculo que lo evite. La pantalla avisa al pasar a Manual con candidatas visibles (revisión #3, aceptado). **T-PC2-07 tiene que vincular ese pago real al `PAGO` manual sin duplicar** (trigger de 0007).
- **Formato del id**: QR guarda `mp:PAY…` (orden de Orders) y transferencia `mp:<int>` (`payments/search`). T-PC2-07 y T-PC2-09 tienen que compatibilizarlos al vincular.
- **401/403 se ve como "sin conexión"** en la caja, y el poller sigue consultando. El adaptador sí devuelve `ErrMPTokenRechazado`, pero el servicio no lo distingue en la pantalla (revisión #11, aceptado; igual que en QR hoy). Un token revocado se ve como caída de red hasta que se revisa la cuenta. Queda anotado para T-PC2-07 o una tarea de salud de cuentas.
- **Código 2001 de Mercado Pago**: el ADR no lo verificó con cuenta real. Hoy un 400 de cualquier código cae en `ErrMPSinConexion`. Si MP responde 400 por fecha o parámetros, el cajero ve "sin conexión" y puede pasar a Manual; no se confirma nada.
- **Lectura parcial**: si `paging.total` supera 5 páginas (150 pagos en la ventana), el aviso queda en el log y la búsqueda no llega a todo. Ventanas de 8 min hacen muy improbable ese caso; se anota como supuesto.
- **Red**: `payments/search` sale solo con una transferencia abierta, desde el poller por cuenta. Sin cobros abiertos, cero llamadas. Se actualiza CLAUDE.md (stack y regla Red).
- **Límite de pagos sin id externo**: un pago cobrado a mano (sin `mp:<id>`) puede ofrecerse en otra venta del mismo monto dentro de su ventana. Lo cierra el vínculo de T-PC2-07.
- **Reloj de la PC**: si la hora está desfasada, la ventana se corre. La instalación configura NTP (T-PC1-26).
- **Endpoint legacy**: si `payments/search` cambia, se apaga `mp_integracion_enabled` y la caja cobra en Manual.
- Cambios en `CLAUDE.md`: stack (MP: `payments/search` para transferencias) y regla **Red** (la consulta sale solo mientras hay una transferencia abierta, desde el poller por cuenta). Se regenera AGENTS.md con `python3 scripts/agentes/generar.py`.
- Nota en ADR 0002: el pendiente de MP→MP pasa a T-PC2-09.
- Sin migración. Sin dependencias nuevas.

## Cómo se revierte
- Apagar `mp_integracion_enabled` en `config/features.json` (o en Configuración → Opciones, al reiniciar): la caja vuelve a cobrar transferencias en modo Manual (RF-77). No se borra ningún dato.
- Para quitar el código: revertir el commit de T-PC2-05. No hay migración que deshacer, pero los intentos `TRANSFERENCIA` y los pagos con `mp:<id>` ya guardados quedan como registros (las tablas de registro no se borran). Hacerlo con la caja sin cobros abiertos, para no dejar un intento `EsperandoPago` que el código anterior no sabe seguir.
