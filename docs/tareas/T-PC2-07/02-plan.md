# Plan: T-PC2-07, aprobación manual y pagos mixtos digitales

Estado: **aprobado** (v3, Dueño delegado, 2026-12-11)
Riesgo: **alto**

## Resumen (lo que ve el Dueño)
La caja podrá cobrar ventas mixtas con hasta 5 medios. Se incluyen QR, Transferencia y Point integrados en tramos parciales, y se puede repetir un medio digital si va a otra cuenta de cobro. Cualquier cobro se puede aprobar a mano sin trabar la caja. Si después aparece el pago real en Mercado Pago (QR, Point o transferencia en `COBRO_RECIBIDO`), se vincula solo, sin duplicar `PAGO` ni `outbox`. Una venta con una parte ya cobrada no se puede cancelar: la caja explica cómo seguir.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pagos/dominio/cobro_recibido.go` | modif. | Criterio puro 1:1 `EmparejarTransferenciaManual` (ventana anclada, 1 vs 2+ candidatos en los dos sentidos). |
| `backend/internal/pagos/adaptadores/sqlite/intentos.go` | modif. | `VincularPagoManualQR` pasa a `VincularPagoManual` (con medio). `PagoExternoUsado` también mira los intentos `Aprobado` (`$.id_externo`). Suma `IntentosDeVenta` e `InicioCobroVenta` (`MIN(created_at)` de los intentos de la venta). |
| `backend/internal/pagos/adaptadores/sqlite/cobros_recibidos.go` | modif. | Busca candidatos en los dos sentidos. `VincularCobroRecibido`: `pago.id_externo` + `cobro_recibido.pago_id` + `Recibido → ARevisar`. `AnotarCobroRecibidoIntegrado`: solo `pago_id`, sin transición. Lista con el `numero_ticket` de la venta vinculada. |
| `backend/internal/pagos/adaptadores/http/cobros_recibidos.go` | modif. | Expone `venta_numero_ticket` junto a `pago_id`. |
| `backend/internal/pagos/servicio/{servicio,intentos,cobros_recibidos}.go` | modif. | Ventana RN-03 inyectada. Vínculo dentro de la transacción de `ConsultarCobrosCuenta`. `VincularTransferenciaManual(tx, pagoID)` para el orden invertido y `AnotarCobroRecibidoIntegrado(tx, pagoID)` para el `PAGO` de transferencia integrada. WS con `pago_id`. |
| `backend/internal/contabilidad/dominio/clientes.go` | modif. | `ValidarCobroVenta`: máx. 5 tramos; repetir digital si cambia `CuentaCobroID`; sin repetir `EFECTIVO`, `FIADO` ni `(medio, cuenta)`. |
| `backend/internal/contabilidad/{dominio/errores,servicio/cierres,adaptadores/sqlite/cierres}.go` | modif. | El Cierre Z distingue la venta `EsperandoPago` con un tramo `Aprobado` y responde con un mensaje propio. |
| `backend/internal/pos/dominio/{cobro,errores}.go` | modif. | `(medio, cuenta)` y máx. 5 en `ValidarCobroConCuentas`. `ValidarCobroRestante`. Errores `ErrCobroParcial` e `ErrIntentoSinResolver`. |
| `backend/internal/pos/servicio/{servicio,cobro,ticket,espera}.go` | modif. | `CobrarTicket` cierra una venta `EsperandoPago` con parciales. Vincula los `Timeout` pasados a mano y las transferencias (manuales e integradas) en la misma transacción. `ticketEditable` bloquea con mensaje si hay tramo `Aprobado` o pago D6 sin cerrar. |
| `backend/internal/pos/servicio/{cobro_qr,seguidor_qr,cobro_transferencia,cobro_point}.go` | modif. | Quita el tope por total. Tramos `Aprobado` parciales. `pasado_manual`. D6/D1 releyendo dentro de la transacción. Recargo Point atómico. |
| `backend/internal/pos/adaptadores/{pagos/qr,contabilidad/adaptador}.go` | modif. | Métodos nuevos de `PagosQR`. Varios integrados en `RegistrarCobroVenta` (quita `len(tramos)==1`). |
| `backend/internal/pos/adaptadores/http/{ticket,cobro_qr}.go` | modif. | `pagos_parciales`, `restante_centavos` y `cobro_abierto` en `GET /api/caja/ticket` y `GET .../cobro-qr`. |
| `backend/cmd/server/main.go` | modif. | Pasa la `transferencia_ventana` vigente a `svcPagos`. |
| `frontend/src/lib/{cobro,ticket,cobroQR,cobrosRecibidos}.ts` | modif. | Máx. 5 y `(medio, cuenta)`. Parseo de parciales/restante/`cobro_abierto`. Marca "vinculado a la venta N" y sin sonido si `pagoId != null`. |
| `frontend/src/components/{ModalCobro,EsperaQR,EsperaTransferencia,EsperaPoint,PanelCobrosRecibidos}.svelte` | modif. | Tramos dinámicos, resumen ya cobrado/restante, badge de vinculado. |
| `frontend/src/views/{CajaPC,CobrosRecibidos}.svelte` | modif. | Cobrar habilitado por el estado del backend (no por el WS), mensajes de bloqueo, badge. |
| `docs/decisiones/0035-pagos-mixtos-y-vinculo-manual.md`, `CHANGELOG.md` | nuevo / modif. | ADR y cambio visible. |

## Diseño
- **Módulos:** `pagos` (intentos, vínculo, `COBRO_RECIBIDO`), `contabilidad` (validación de tramos y Cierre Z), `pos` (orquestación, cierre y API) y `cmd/server` (cableado).
- **Puertos y adaptadores:** no hay puertos externos ni librerías nuevas. `POS_MP=falso` sigue con `OrdenesMP`, `PagosMP` y `TerminalPoint` falsos. Se amplían los puertos internos `pos/servicio.PagosQR` (métodos con ejecutor: corren en la transacción del llamador, sobre la única conexión de escritura) y `pagos/servicio.Repositorio`.
- **Datos y migraciones:** **sin migración nueva.**
  - `0015`: los índices `intento_abierto_venta` y `intento_abierto_cuenta` filtran `Creado`, `EsperandoPago` y `Timeout`, así que una venta puede tener varios intentos `Aprobado`.
  - `0007` `pago_inmutable`: deja anotar `id_externo` una vez sobre `aprobado_manual = 1`.
  - `0016`: `cobro_recibido_inmutable` deja anotar `pago_id` una vez y `cobro_recibido_transicion` admite `Recibido → ARevisar` en el mismo `UPDATE`.
  - `respuesta_json` suma `id_externo` y `pasado_manual` (campos JSON con `omitempty`).
- **Estados (7.4):** sin estados ni transiciones nuevas.
  - *Tramos secuenciales:* el 1.º tramo integrado lleva la venta `EnCurso → EsperandoPago`. Cada tramo aprobado deja su intento en `Aprobado`, con `id_externo`, `pago_id` y los datos de tarjeta en `respuesta_json`. Mientras `cubierto < total_final_centavos`, la venta **sigue en `EsperandoPago`**. Si falla un tramo, `volverATicket` solo vuelve a `EnCurso` cuando no hay intentos `Aprobado`. Con `cubierto == total`, una sola transacción guarda todos los `PAGO` (los integrados con `aprobado_manual=0`), hace `Venta → Confirmada` (`EvConfirmarIntegrado`) y publica **un solo `VentaConfirmada`** (`AbrirCajon` solo con `EFECTIVO`). Para que `IniciarCobro{QR,Transferencia,Point}` cree un tramo nuevo en `EsperandoPago`, el último intento no puede estar abierto. Validan `monto <= restante`. `volverATicket` es el único camino `EsperandoPago → EnCurso`: no hay recuperación al arrancar (`SeguirCobrosQR` solo retoma intentos abiertos), y con tramos `Aprobado` no hace nada.
  - *Cobrar con parciales (F5, reinicio, WS perdido):* `GET /api/caja/ticket` devuelve `pagos_parciales`, `restante_centavos` y `cobro_abierto`. Este último es `true` solo con un intento `Creado`/`EsperandoPago` o con un `Timeout` sin `pasado_manual`. Con parciales y `cobro_abierto=false`, la caja habilita Cobrar (botón y `Espacio`) por el restante, leyendo solo esa respuesta: sin depender del WS `parcial: true` ni del borrador en memoria. `CobrarTicket` acepta esa venta y valida con `ValidarCobroRestante`. Un recargo de tarjeta manual va con `AgregarRecargoCobro`, porque la venta está en `EsperandoPago`. `CobroQRActual` devuelve `nil` si el último intento es `Aprobado` o `Timeout` con `pasado_manual`.
  - *Bloqueos con tramo aprobado o pago sin cerrar:* edición, Supr, cliente, pausa y `F11` (todo lo que pasa por `ticketEditable`; `CobrarTicket` usa su propio lector) devuelven `ErrCobroParcial` si hay tramo `Aprobado`: "Ya se cobró una parte de esta venta. Cobrá el resto (efectivo, a mano u otro medio); si el cliente no sigue, cerrala y hacé la devolución desde Consultar ventas." Si un `Timeout` de la venta ya guardó `processed` (D6), aunque no haya tramos `Aprobado`, devuelven `ErrPagoSinCerrar`: "El cliente ya pagó $X por Mercado Pago. Cobrá esta venta con esa cuenta para cerrarla (el pago se vincula solo); no la canceles ni la cambies." Hoy `F11` se permite con un `Timeout` abierto. El Cierre Z responde: "Hay una venta con una parte ya cobrada. Cobrá el resto en la caja antes de cerrar; si corresponde, después hacé la devolución desde Consultar ventas." (RF-33).
  - *Recargo Point en mixto (RN-08, RN-04):* `IniciarCobroPoint` valida `monto_base <= restante` y crea el intento por `base + recargo`. `cobradoPoint` hace todo en **una sola transacción**: relee el intento, pasa `→ Aprobado` con `CambiarIntento` condicionado al estado (si no afecta una fila porque ya estaba `Aprobado`, no hace nada), inserta el ítem `AJUSTE` y actualiza `total_final_centavos`. Si cierra el total, confirma. Así, una doble entrega de `processed` (tick + `Consultar`) o un reinicio no duplican el `AJUSTE`.
  - *Unicidad:* `PagoExternoUsado` mira `pago.id_externo` y el `$.id_externo` de los intentos `Aprobado`. Un tramo parcial (también una transferencia) no se ofrece a otra venta ni entra como `COBRO_RECIBIDO` (RN-12). QR y Point ya quedan afuera por `PagoDeIntentoCaja`. Si el `mp:<id>` de una transferencia integrada ya estaba en `COBRO_RECIBIDO` (el cliente transfirió antes), mientras el intento está `Aprobado` y la venta abierta ese cobro queda fuera del sentido (b) y de las candidatas de otras ventas, y no vuelve a sonar porque ya existe. En la transacción que inserta ese `PAGO` (cierre mixto o `confirmarIntegrado` simple, RN-23.3 "nunca dos veces"), `AnotarCobroRecibidoIntegrado` le pone `pago_id` **sin cambiar el estado** (el que tenga: `Recibido`, `ARevisar` o `NoEsVenta`; decisión del Dueño delegado). Queda visible como "vinculado a la venta N", sin sonido ni pedido de revisión; el texto "A revisar · vinculado a la venta N" queda solo para el vínculo manual de RN-23.3. Hoy el simple lo deja `Recibido` sin `pago_id`.
  - *Pasar a Manual (QR y Point):* si `Consultar` (RN-14) no trae una orden cerrada, el intento queda `Timeout` con `pasado_manual: true`. Point deja de ir a `Cancelado` (decisión P5). Antes de crear otro intento integrado en esa venta o cuenta, `pos` lo valida y responde `ErrIntentoSinResolver`: "Esta venta (o la cuenta X, venta N) tiene un cobro pasado a mano que Mercado Pago todavía no cerró. Cobrá a mano o en efectivo." No es un error de SQL. Si ese `Timeout` ya tiene `processed` (D6), el texto es: "La venta N ya tiene un pago de Mercado Pago sin cerrar: cobrala con esa cuenta para terminarla."
  - *Cierre del `Timeout` de Point:* pasado `vence_en + margenVencida`, sin orden pasa a `Cancelado` (ya existe). Con orden, cancela y consulta, y queda `Cancelado` cuando MP lo confirma, igual que QR. Ahí el poller suelta la cuenta (ADR 0031) y la terminal queda libre para la venta siguiente.
  - *D6, vínculo y D1 sin carrera:* `cobrado`/`cobradoPoint` deciden **dentro de la transacción de escritura**, releyendo venta e intento:
    - si el intento ya no está en `Timeout`, no hacen nada;
    - venta abierta (`EnCurso`, `Pausada`, o `EsperandoPago` con `pasado_manual`) → D6 (`sin_cobrar`, guardan `status`, `pago_id` y monto, y el intento sigue en `Timeout`);
    - venta `Confirmada`, `DevueltaParcial` o `Anulada` → `VincularPagoManual` (venta, cuenta, medio, monto del intento; en Point es `base + recargo` y nunca inserta `AJUSTE`) lleva el intento `Timeout → Aprobado`; si el monto no coincide, D1;
    - venta `Cancelada`, o cualquier estado final sin `PAGO` que coincida → D1 sin intentar el vínculo;
    - D1 es lo mismo que QR hace hoy: auditado (`AccionPagoQRSinVenta`), aviso "devolvelo desde MP" hasta "Entendido" y `Timeout → Aprobado` sin `PAGO`; si el pago ya está en otra venta, `→ Cancelado`. Point hoy deja el intento `Timeout` para siempre y se corrige.
  - *Cierre con un pago ya llegado:* `CobrarTicket`, en su transacción y después de insertar los `PAGO`, lee siempre el `respuesta_json` de los `Timeout` de la venta. Si hay `processed` no usado que coincide con un tramo manual, vincula y pasa `→ Aprobado` en el acto. Con cualquier orden queda un solo `PAGO` con `id_externo`.
  - *Transferencia manual en `COBRO_RECIBIDO` (RN-23.3):* un mismo criterio 1:1 se aplica en los dos sentidos, siempre dentro de la transacción de escritura:
    - (a) en `ConsultarCobrosCuenta`, al llegar un ingreso `TRANSFERENCIA_CVU`/`ENVIO_MP` no usado;
    - (b) **orden invertido:** en la transacción de `CobrarTicket`, al insertar un `PAGO` `TRANSFERENCIA` con `aprobado_manual=1`, vía `PagosQR.VincularTransferenciaManual(tx, pagoID)`, contra los `COBRO_RECIBIDO` `Recibido` sin `pago_id` de esa cuenta y monto.
  - *Ventana:* `[inicio - antes, pago.created_at + despues]`. `inicio` es `MIN(intento_cobro.created_at)` de la venta (cuando se abrió el cobro), o `pago.created_at` si no hubo intentos: la venta no tiene otra marca de inicio de cobro. Con una venta abierta por horas la ventana se estira: no se acota (RN-03 no da otro límite) y la cubre la regla de 2+ → `ARevisar` sin vínculo, con prueba.
  - *Resultado del criterio:*
    - **1 candidato exacto** (y el cobro tampoco tiene otro `PAGO` candidato) → una sola transacción: `pago.id_externo = mp:<id>`, `cobro_recibido.pago_id` y estado `ARevisar` (`Recibido.Aplicar(EvCobroNoCumpleRN23)`). Sin `PAGO` ni `outbox` nuevos.
    - **2+ candidatos** → `ARevisar` sin vínculo: en (a), el cobro nuevo; en (b), **todos** los cobros candidatos.
    - Mismo criterio en los dos sentidos: solo se vinculan cobros `Recibido` sin `pago_id`, de tipo `TRANSFERENCIA_CVU`/`ENVIO_MP` y fuera de un intento `Aprobado`. Un cobro `ARevisar` sin `pago_id` del mismo monto y ventana no se vincula pero cuenta como competidor (da ambigüedad). Motivo: ya espera revisión por otra causa (RN-23), vincularlo la taparía, y el resultado de RN-23.3 sería `ARevisar` igual.
    - **0** → `Recibido`.
  - *Cobro vinculado visible:* **no se oculta**. Se muestra "A revisar · vinculado a la venta N" en el panel de caja y en Cobros recibidos, sin sonido de cobro sin venta. Como su `PAGO` ya tiene `id_externo`, no se ofrece ni se confirma en Transferencia de otra venta (CU-01 Alt. B). Hoy no existe ningún camino a `AFacturar` (llega con T-PC3-11): no hay exclusión que implementar.
- **API:** los mismos endpoints. WS `cobro_qr` con `parcial` y `restante_centavos` (`omitempty`, se preserva `testdata/ws/cobro_qr.json`). WS de cobros con `pago_id`. Importes en `*_centavos`.
- **Frontend:** `ModalCobro.svelte` usa una lista `tramosEditables` (máx. 5 menos `pagosParciales`). Con un solo tramo (`!enMixto`) los controles quedan intactos. `CajaPC.svelte` deriva la habilitación de Cobrar de `GET /api/caja/ticket` y reabre `ModalCobro` al llegar `parcial: true`.

## Decisiones
- ADR necesario: `docs/decisiones/0035-pagos-mixtos-y-vinculo-manual.md`. Documenta: mixtos secuenciales en `EsperandoPago`, repetición por `(medio, cuenta)`, `pasado_manual` en `Timeout` y su cierre, D6/D1 dentro de la transacción (D1 también con venta `Cancelada`), el criterio 1:1 en los dos sentidos con ventana anclada y `ARevisar` como competidor, RN-23.3 (1 candidato → `ARevisar` con `pago_id`) y el `pago_id` del cobro de una transferencia integrada (queda en su estado). Anota que T-PC3-11 excluye de la facturación automática y manual (`→ AFacturar`) todo cobro con `pago_id` y que `NoEsVenta` queda permitido. Anota también que el tope `pago.created_at + despues` es una lectura amplia de RN-03, aceptada porque el resultado queda siempre `ARevisar` y visible. Sin cambios en `CLAUDE.md`.
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Notas para F3 (última ronda adversarial; no cambian el diseño, cada una con su caso de prueba)
1. `ValidarCobroRestante` cuenta los intentos `Aprobado` para `(medio, cuenta)` y para el máximo de 5. Excepción: el tramo manual con la misma `(medio, cuenta)` que un `Timeout` con `pasado_manual` se acepta (es el camino del vínculo).
2. D6 cuyo monto ya no coincide con ningún tramo (ticket editado antes del `processed`, o cierre en Efectivo): `CobrarTicket` cierra igual y el `Timeout` se resuelve a D1 en esa transacción o por el poller, que lo sigue tomando con la venta `Confirmada`. Caso en `TestPasadoManual_CarreraD6Cierre`.
3. Retomar (`Q`) una venta `Pausada` con D6 no cae en `ErrPagoSinCerrar`. Con un tramo `Aprobado` se puede asignar cliente (para cerrar el resto con Fiado).
4. Candidatos del criterio 1:1: solo `PAGO` de venta (no cuenta corriente ni devoluciones).
5. Al vencer un `Timeout` con `pasado_manual` (cancelar y consultar), un `processed` devuelto por esa consulta entra por la misma rama D6 / vínculo / D1, no va directo a `Cancelado` (RN-14).

## Revisores previstos
revisor-alcance, revisor-pagos, revisor-dinero, revisor-datos, revisor-seguridad, revisor-caja, revisor-pruebas, verificador

## Fuera de alcance
- Facturación ARCA por cada `PAGO` digital en mixtos (`CP-07`, `CP-35`, `HU-08`) y facturación de `COBRO_RECIBIDO` (`RF-81`, incluido el rechazo de `AFacturar` con `pago_id`) → PC-3 (`T-PC3-04`, `T-PC3-11`).
- PIN del Cajero en `COBRO_DIGITAL_MANUAL` (`RN-21`) → PC-4 (`T-PC4-06`).
- Medición de 50 cobros QR y cierre de PC-2 → `T-PC2-08`.
- Distinguir `401/403` de "sin conexión" en la caja (anotado en ADR 0032).

## Riesgos
- **Venta con un tramo cobrado y cliente que se va:** no se puede cancelar. Se completa el resto (Efectivo o Manual) y después se devuelve con RF-33. El mensaje lo explica.
- **`Timeout` con orden conocida y sin conexión:** no se cierra a ciegas (RN-14). La cuenta queda sin integrado hasta que MP conteste; mientras, `ErrIntentoSinResolver` deriva a Manual o Efectivo.
- **Vínculo de transferencia manual:** depende de que la cuenta tenga `ver_cobros` activo (ADR 0033). Sin eso queda manual sin `id_externo`, como hoy.
- **Ingresos iguales simultáneos:** el criterio 1:1 en los dos sentidos manda la ambigüedad a `ARevisar`.
- **Regresión del cobro simple o del golden WS:** se mitiga con `omitempty` y conservando los botones y testids en `!enMixto`.

## Plan de pruebas
Sin red real (`POS_MP=falso`), sin `time.Sleep` (reloj falso), SQLite en `t.TempDir()`, montos en centavos.

**Tanda 1: dominio (Go de tabla + Vitest de lógica)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarCobroVenta_MixtoDigitalPorCuenta` | RF-06, RF-08, RN-04, RN-12 | 5 tramos OK y 6 error; repite digital si cambia la cuenta; rechaza repetir `EFECTIVO`, `FIADO` o `(medio, cuenta)` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestValidarCobroConCuentas_MixtoYRestante` | RF-06, RF-53, RN-04, RN-08 | `ValidarCobroRestante` con parciales previos y recargo en el 1.º o el último tramo | `backend/internal/pos/dominio/cobro_test.go` |
| `TestEmparejarTransferenciaManual` | RN-03, RN-23, CU-01, CP-06 | 1:1 en los dos sentidos; 2+ → `ARevisar` sin vínculo; un `ARevisar` previo cuenta como competidor y no se vincula; ventana anclada al 1.º intento (entra un ingreso anterior al cierre final y no entra uno anterior a `inicio - antes`) | `backend/internal/pagos/dominio/cobro_recibido_test.go` |
| `cobro.ts`: mixtos por cuenta y restante | RF-06, RF-08, RF-53, RN-04 | Máx. 5, `(medio, cuenta)` y restante tras `pagos_parciales` | `frontend/src/lib/cobro.test.ts` |
| `ticket.ts` y `cobrosRecibidos.ts` | RF-06, RF-80, RN-23 | Cobrar habilitado con parciales y `cobro_abierto=false`; `filtrarCobrosPanel` **no** excluye vinculados; dos etiquetas: "vinculado a la venta N" (`Recibido` con `pagoId`, transferencia integrada) y "A revisar · vinculado a la venta N" (manual); ninguna suena | `frontend/src/lib/{ticket,cobrosRecibidos}.test.ts` |

**Tanda 2: integración (Go con SQLite, HTTP y adaptadores falsos)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `TestVincularPagoManual_Y_PagoExternoUsado` | CU-01, RN-12, *Acepta 1* | Vínculo por medio; `PagoExternoUsado` incluye intentos `Aprobado` | `backend/internal/pagos/adaptadores/sqlite/intentos_test.go` |
| `TestConsultarCobrosCuenta_VinculoARevisar` | RF-80, RN-03, RN-23, CP-06, *Acepta 1* | 1 candidato → `pago.id_externo` + `pago_id` + `ARevisar` en una transacción, sin `PAGO` ni `outbox` nuevos; 2+ o colisión en el lote → `ARevisar` sin vínculo | `backend/internal/pagos/{adaptadores/sqlite,servicio}/cobros_recibidos_test.go` |
| `TestTransfManual_OrdenInvertido` | RF-80, RN-03, RN-23, CP-06, CP-39, *Acepta 1* | `COBRO_RECIBIDO` `Recibido` primero, `CobrarTicket` después (simple y mixto, con cierre final más tarde que `despues`) → vínculo en la misma transacción, 1 `PAGO`, 1 `outbox`, sin pulso de cajón; 2 cobros candidatos → **los dos** `ARevisar` sin vínculo, también con la venta abierta por horas | `backend/internal/pos/servicio/cobro_transferencia_test.go` |
| `TestCobroVinculado_NoElegibleEnCaja` | CU-01 Alt. B, RN-12 | Un cobro con `pago_id` no aparece como candidata en otra venta y `ConfirmarTransferencia` con ese id → `errTransfYaUsada` | `backend/internal/pos/servicio/cobro_transferencia_test.go` |
| `TestTransferenciaIntegradaParcial` | RN-12, RN-23, CP-21 | Transf. + Efectivo y Transf. + QR: el pago del tramo no se ofrece a otra venta ni entra en `COBRO_RECIBIDO`. Cobro recibido primero (`mp:9` `Recibido`): mientras el tramo está `Aprobado` no se ofrece ni es candidato de (b); al cerrar (mixto y simple) queda con `pago_id` y **sigue en `Recibido`**, con 1 `PAGO`; no es candidato de (b) ni de otra venta. Un cobro ya `ARevisar` elegido en caja (CP-06) solo recibe `pago_id`, sin transición, y la venta confirma | `backend/internal/pos/servicio/cobro_transferencia_test.go` |
| `TestCobroMixto_QREfectivo_CajonUnico` | RF-06, RF-08, RN-04, RN-22, *Acepta 2* | 2 `PAGO` (QR con `id_externo` + efectivo), 1 `outbox`, 1 pulso de cajón | `backend/internal/pos/servicio/cobro_qr_test.go` |
| `TestCobroMixto_DosDigitales_Y_PointRecargo` | RF-06, RF-53, RN-04, RN-08 | `QR A + QR B` y `QR + Point` (1.º o último) con `AJUSTE` y totales exactos | `backend/internal/pos/servicio/{cobro_qr,cobro_point}_test.go` |
| `TestPointRecargoMixto_Idempotente` | RN-08, RN-14, CP-22 | Doble `processed` (tick + `Consultar`) → 1 `AJUSTE`; reinicio (servicio nuevo sobre la misma base) y otra entrega → sin cambios, y la venta sigue `EsperandoPago` con su tramo `Aprobado` (no vuelve a `EnCurso`) | `backend/internal/pos/servicio/cobro_point_test.go` |
| `TestTimeoutPasadoManual_BloqueoYCierre` | RF-77, RN-14, ADR 0031 | Otro intento integrado en la misma venta o cuenta → `ErrIntentoSinResolver` (no SQL), con el texto de "cerrá la venta N" si el `Timeout` ya tiene D6; Point `Timeout` vence → `Cancelado`, el poller suelta la cuenta y la venta siguiente cobra Point en ella | `backend/internal/pos/servicio/{cobro_point,cobro_qr}_test.go` |
| `TestPasadoManual_CarreraD6Cierre` | CU-01 Alt. D, RN-12, RN-14, RN-21, CP-22 | `processed` antes de `CobrarTicket` (D6 → vínculo en el cierre) y después (vínculo por el poller): 1 `PAGO` con `id_externo`; cierre en Efectivo → D1 auditado; venta `Cancelada` antes del `processed` → D1 y `Timeout → Aprobado` con aviso (QR y Point); D6 y luego `F11` → `ErrPagoSinCerrar` | `backend/internal/pos/servicio/{seguidor_qr,cobro_point}_test.go` |
| `TestPointTardio_ManualBaseMasRecargo` | RN-08, RN-12, CU-01 Alt. D | Point pasado a Manual y cobrado a mano en tarjeta con cuotas: `processed` tardío de `base + recargo` vincula sin insertar `AJUSTE` (1 solo ítem de recargo, el del cierre manual); otro monto → D1 auditado | `backend/internal/pos/servicio/cobro_point_test.go` |
| `TestCobroParcial_BloqueosYMensajes` | RF-06, RF-33, 7.4 | Edición, Supr, pausa, `F11` y Cierre Z con tramo `Aprobado` → mensajes exactos de `ErrCobroParcial` y Cierre Z; edición, Supr, pausa y `F11` con `Timeout` D6 → `ErrPagoSinCerrar`; si falla el 2.º tramo, sigue `EsperandoPago` | `backend/internal/pos/servicio/cobro_test.go`, `backend/internal/contabilidad/servicio/cierres_test.go` |
| `TestHTTP_TicketParcialSinIntento` | RF-06, CP-05, CP-36 | `GET /ticket` con parcial y sin intento abierto → `pagos_parciales`, `restante_centavos`, `cobro_abierto=false`; `cobrar` por el restante confirma; golden `cobro_qr.json` intacto | `backend/internal/pos/adaptadores/http/{ticket,cobro_qr}_test.go` |

**Tanda 3: pantalla (Vitest + Playwright E2E)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `cobroQR.ts`: tramos, reapertura y manual | RF-06, RF-77, RN-15 | Tramos editables, reapertura con `parcial`, `Confirmar a mano` | `frontend/src/lib/cobroQR.test.ts` |
| E2E `QR + Efectivo` | RF-06, RF-08, RN-04, RN-22, *Acepta 2* | `EsperaQR` → reapertura por el restante → Efectivo → 2 pagos y 1 pulso | `frontend/e2e/cobro-mixto-digital.spec.ts` |
| E2E F5 con parcial aprobado | RF-06, RN-15 | Tras aprobar el QR parcial, recargar: Cobrar habilitado (botón y `Espacio`) por el restante y cierre en Efectivo | `frontend/e2e/cobro-mixto-digital.spec.ts` |
| E2E dos digitales + bloqueo | RF-06, RF-53, RN-15, CP-36 | `QR A + QR B`, `QR + Point`; lector ignorado; `F11` muestra el mensaje de cómo seguir | `frontend/e2e/cobro-mixto-digital.spec.ts` |
| E2E manual y vínculo visible | RF-77, RF-80, CU-01, RN-23, *Acepta 1* | Vinculado manual visible como "A revisar · vinculado a la venta N" y transferencia integrada como "vinculado a la venta N", en el panel de caja y en `CobrosRecibidos`, sin sonido | `frontend/e2e/cobros-recibidos.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC2-07`.
- Manual (`make dev`, `POS_MP=falso`): mixto `QR + Efectivo` y `QR + Point` con recargo; F5 con parcial; transferencia aprobada a mano en los dos órdenes → 1 `PAGO` con `id_externo` y cobro "A revisar" vinculado.
- `[Persona]`: fuera de `make test`, un mixto real y un vínculo posterior con credenciales reales de MP (sin secretos en el repositorio).
