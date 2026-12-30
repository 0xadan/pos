# 0084 — Correcciones de la auditoría: cobros sin confirmar y devoluciones

- Estado: aceptada (2026-12-23; el Dueño aprobó las tandas y decidió D2, D3 y D4)
- Origen: `docs/auditorias/2026-12-22-backend.md`; sigue al ADR 0083
- Requisitos: RN-03, RN-08, RN-12, RF-07, RF-08, RF-24, RF-33, RF-35, RF-53, RF-77; completa los ADR 0030, 0031, 0034 y 0062

## 1. Cobros QR y con terminal que no se pueden confirmar
- **Terminal sin respuesta** (`Timeout`) y sin orden conocida: pasados `vence_en` + margen se cierra `Cancelado` con la auditoría y el aviso de «cobro sin confirmar», igual que el QR. Antes decía «El cobro venció.» y nadie avisaba que podía estar cobrado.
- **Creado y sin orden** (la PC se apagó al mandarla): igual que el anterior. Si Mercado Pago la rechazó con 429 no hay orden que revisar y sale «El cobro venció.».
- **Token rechazado (401/403)**: la cuenta no se consulta más, pero cada cobro vencido con orden se pregunta una última vez; si Mercado Pago sigue sin aceptar el token, se cierra con ese mismo aviso; si no se le pudo preguntar (corte, espera), sigue abierto y se vuelve a probar. Antes quedaban abiertos y no dejaban cerrar el turno.
- **Token ilegible** (la clave de datos cambió): se avisa antes de abrir el cobro (`ErrTokenIlegible`), no después.
- Abrir un cobro QR o Point durante la espera ante 429 da `mp_limite`, como ya hacía la transferencia (ADR 0031).

## 2. De qué cuenta sale una devolución
Una venta puede tener el mismo medio en dos cuentas. Cada tramo digital de la devolución se descuenta así:
1. de la cuenta del pago cuya factura se eligió;
2. si no se eligió factura, de los pagos con ese medio en el orden en que se cobraron, hasta lo que le queda a cada cuenta (un tramo «sin nota de crédito» empieza por los pagos sin factura).

Puede quedar más de un `PAGO` negativo por tramo; la suma es siempre el monto del tramo. Las devoluciones ya guardadas no se tocan.

## 3. Venta con todos los productos a $0
El recargo o ajuste global no tiene con qué repartirse: va entero al primer producto. `dinero.Prorratear` sigue rechazando pesos en cero.

## 4. Una devolución repetida no devuelve dos veces
Mismo criterio que el cobro de cuenta (ADR 0062), para la devolución de una venta y la de una seña o envase sin ticket:
- `devolucion.clave_solicitud` (migración 0067): de 1 a 100 caracteres ASCII visibles, única, sin cambios después del alta. NULL en las anteriores.
- **Obligatoria en la API**: sin ella, 400 «Falta la clave de la solicitud.». El servicio acepta `nil` para sus pruebas.
- Mismos datos: `200` con la primera devolución, `repetida: true` y `abrir_cajon: false`; no escribe nada. Se comparan venta, motivo, total o parcial, ítems y, si se eligieron, los montos por medio. La factura elegida para la Nota de Crédito no se compara.
- Otros datos: `409 clave_repetida`. Un pedido rechazado no gasta la clave. El PIN se pide también al repetir.
- La pantalla guarda una clave por venta (y una para señas y envases) hasta tener respuesta, aunque se cierre la ventana. Si la respuesta es «repetida», lo dice y la próxima lleva otra clave. Al reiniciar la aplicación se pierde.
- Texto del documento maestro: propuesta 0070.

## 5. Dos transferencias iguales ya facturadas
Un pago por transferencia confirmado a mano (venta o cobro de cuenta) puede coincidir en cuenta, monto y horario con varios cobros recibidos. Si no se pudo emparejar y **alguno está `AFacturar`**, facturar el pago puede facturar dos veces la misma plata (RN-23.3):
- En la misma transacción del pago se anota en `transferencia_a_elegir` (migración 0068). Si ningún candidato se facturó no se retiene nada: quedan `ARevisar`, como antes.
- El evento de facturación factura los demás pagos y sigue `PENDIENTE`, mirando cada minuto. No es un estado nuevo del comprobante: todavía no existe ninguno.
- Se resuelve al vincular un cobro (`pago.id_externo`), que no emite otra factura si ya la tenía, o con «Ninguna de estas» (`ninguna_en`), que factura el pago aparte y no deja que el emparejamiento automático lo vuelva a unir a un cobro ya facturado. Si otro pago se lleva el último candidato facturado, el pago se suelta solo. Un cobro con «Facturar» ya pedido cuenta como facturado, y los pagos que esperan compiten por los cobros con los nuevos.
- Elegir un cobro cuya factura se descartó o se anuló deja esa venta sin factura (ADR 0045 y 0047): la pantalla lo dice en cada opción.
- `GET /api/transferencias-a-elegir` y `POST /api/transferencias-a-elegir/{pago}` con `{"cobro_id": n}` o `{"ninguna": true}`. Sin PIN, como facturar un cobro a mano; se audita `TRANSFERENCIA_ELEGIDA`. **Cambió el 2026-12-27: ver la enmienda al final.**
- Mientras espera, Facturas pendientes avisa (`ELEGIR_TRANSFERENCIA`, con alerta) y la devolución de esa venta da `409 elegir_transferencia`: si no, saldría sin Nota de Crédito.
- El outbox no cuenta como intento una espera (`SeguirEn`), y por eso Facturas pendientes nunca mostraba «Falta el punto de venta». Ahora también lista los eventos que esperan.
- **Límites:** al restaurar un backup con un pago esperando no se sabe si ya se facturó después; el comando avisa que hay que mirar ARCA antes de elegir (se suma a los límites del ADR 0083). Los candidatos se calculan con la ventana de RN-03 vigente: achicarla puede soltar un pago que esperaba.
- Texto del documento maestro: propuesta 0071.

## 6. Costos e impuestos de compra
- Al anular una compra se reconstruye la historia del costo (`catalogo/dominio/historia_costo.go`; completa el ADR 0081): el último valor que puso una compra sin anular o un cambio a mano. Un producto que entró a un grupo sigue desde ahí la historia del grupo: lo que costaba antes no vuelve. También se repone a los hermanos si el comprado ya salió del grupo. Los ingresos y salidas salen de la auditoría. Si el costo de hoy no se explica con esa historia, no se toca.
- Cambiar el porcentaje de un impuesto (decisión del Dueño, D3): los productos conservan su costo y pierden el desglose, igual que al borrar el impuesto. Cambiar solo el nombre no toca productos.

## 7. Orden interno
- La factura se numera, se consulta y se manda con el punto de venta del comprobante, aunque alguien cambie el del CUIT en ese segundo (completa el ADR 0039).
- Al apagar se espera la renovación del permiso de ARCA en marcha (como mucho 35 s) antes de cerrar la base.
- Al reconectar Drive después de desconectarlo, o cuando Google pidió autorizar de nuevo, se olvidan los identificadores de las subidas pendientes: puede ser otra cuenta de Google (completa el ADR 0051). La carpeta se conserva; si no se puede usar, se crea otra.
- `internal/modulos_test.go` controla también los límites de `fiscal`, `ofertas`, `hardware` y `backups`.

## Enmienda del 2026-12-27: elegir a qué cobro corresponde un pago es solo del Dueño
Decisión del Dueño (auditoría 2026-12-26, B-024 y F-018). Cambia el punto 5: la elección decide si un pago anotado a mano se factura o no, y la podía hacer un Cajero sin PIN.

- `POST /api/transferencias-a-elegir/{pago}` queda vedada al Cajero: 403 `sin_permiso` antes de leer el cuerpo. `GET /api/transferencias-a-elegir` sigue abierta: el Cajero ve qué espera.
- Pide el PIN del Dueño en el mismo pedido (`"pin"`), igual que «Facturar» a mano un cobro (ADR 0111). Con el Dueño verificado va vacío (ADR 0133). Sin PIN, `pin_requerido`; con uno malo no se vincula ni se audita nada.
- `TRANSFERENCIA_ELEGIDA` guarda quién lo autorizó (`autorizado_por`).
- En la pantalla, al Dueño sin verificar le aparece el campo del PIN en la misma tarjeta al marcar una opción. Operando un Cajero las opciones quedan apagadas, no hay «Confirmar» y se lee «Elegir cuál es lo hace el Dueño.».
- No hay migración ni estado nuevo. La venta sigue sin poder devolverse mientras espera, como antes.
- **Límite (N-37, sin decidir):** marcar «No es venta» un cobro recibido sigue sin PIN y, si ese cobro hacía esperar a un pago, lo suelta como «Ninguna de estas». No duplica facturas.
- Texto del documento maestro: propuesta 0158 (fila nueva en RN-21).

## Enmienda del 2026-12-27 (2): «No es venta» sobre un candidato, y N-42
Decisión del Dueño (auditoría 2026-12-26, N-37; y N-42 hallado por el revisor de pagos). Reemplaza el «Límite (N-37, sin decidir)» de la enmienda anterior.
- **«No es venta» pide PIN del Dueño** cuando el cobro es candidato de un pago que espera elección (`MarcarNoEsVenta` con `haceEsperar`; con el Dueño verificado no se retipea, ADR 0133). Queda auditado con `autorizado_por`. Sin esa condición sigue sin PIN. La pantalla abre la ventana de PIN ante `pin_requerido`. Se vuelve a mirar al escribir: si el pago apareció mientras tanto, también pide el PIN.
- **N-42:** un cobro recibido que es candidato de un pago que espera elección, de cualquier cuenta, no se une solo a otro pago: ni al anotar otro pago igual (`Vincular`) ni en la vuelta del poller (`AplicarVinculos`). El pago nuevo queda esperando la elección del Dueño. Antes, el pago de una cuenta podía llevarse el cobro de otra y soltar al que esperaba sin su PIN.
- Texto del documento maestro: propuesta 0164 (fila de RN-21).

## Enmienda del 2026-12-30: usar en otra venta un candidato pide el PIN
Confirmar en la espera de otra venta un cobro que es candidato de un pago que espera elección pide el PIN del Dueño y audita (ADR 0146). Antes un Cajero podía hacerlo, y la vuelta siguiente del poller soltaba la factura que esperaba.
