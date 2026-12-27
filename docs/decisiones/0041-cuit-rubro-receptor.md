# 0041 — Rubros por CUIT, receptor de la venta y validaciones al abrir el cobro

- Estado: aceptada (2026-12-11) por el Dueño delegado (3.ª consulta del plan). Pendiente de revisión del Dueño real en dos puntos: `Alt+W` (sección «Fuera de alcance») y la regla de identificación de condiciones 1, 4 y 6. Propuesta 0030 aprobada y aplicada al maestro (v3.5, 2026-12-11). `Alt+W` pasa a la tarea T-PC3-12.
- Tarea: T-PC3-05
- Requisitos: RF-54, RN-09, RN-11, RN-16, RN-21, RN-15, RN-04, HU-08 (`@PC-3` «Rubro no habilitado se detecta al abrir el cobro» e «Identificación»), CP-08, CP-28. Se apoya en el ADR 0040 (un comprobante por pago digital; la `C` por venta) y no lo cambia.

## Contexto
RN-16 pide que el CUIT emisor sea el dueño de la cuenta que cobró y que el modal avise antes de cobrar si el CUIT no puede facturar los rubros de la venta. RN-09 pide DNI, CUIT o CUIL cuando un comprobante llega al tope ($10.000.000, igual o superior), al abrir el cobro. RN-11 pide que la condición IVA del receptor se elija entre los valores vigentes de ARCA, con 5 por defecto.

Hasta T-PC3-04 la caja no tenía ni rubros por CUIT ni datos del receptor: todo salía como Consumidor Final (99/"0"/5). T-PC3-05 agrega ambas cosas en la apertura del cobro, con el cliente presente, y no en el worker fiscal (CLAUDE.md, «Validaciones fiscales al abrir el cobro»).

El análisis (`01-analisis.md`, huecos 1 a 11) y el plan (`02-plan.md`, decisiones 1 a 19) fijaron el criterio. Las revisiones de la ronda 1 y 2 (`04-revision.md`) cambiaron dos cosas: la confirmación de rubro pasó de global a por cuenta o CUIT, y la `C` quedó sin preselección. Este ADR registra el estado final.

## Decisión

### Rubros por CUIT
1. **Qué se compara.** Los rubros de los ítems de la venta que tienen `rubro_id` contra `cuit_rubro` del CUIT que cobra (el de la cuenta del tramo, o el CUIT elegido para la `C`). Los ítems sin rubro (genéricos 01 a 09, seña, envase, ajuste) no cuentan. La cuenta de cobro no lleva rubro: `cuenta_cobro.rubro_id` es del cobro recibido (T-PC3-11).
2. **CUIT sin filas = factura todos los rubros.** Es provisorio, hasta que el Dueño cargue los suyos. Configuración avisa «Sin rubros cargados: factura todos». Un `PUT` con lista vacía se rechaza (`rubros_vacios`, «Marcá al menos un rubro»): un CUIT ya configurado no vuelve a «todos» por accidente. Los rubros dados de baja no cuentan; si todos los del CUIT están de baja, vuelve a «factura todos» (corrección D1 de la ronda 1).
3. **Preselección.** Al abrir el cobro, el modal preselecciona la primera cuenta apta en el orden actual. Es el «CUIT sugerido» hasta T-PC3-09 (que suma margen de tope). Si no hay ninguna apta, no preselecciona nada.
4. **Elegir una cuenta no apta.** El modal muestra el aviso «El CUIT X no puede facturar <rubro>» con los botones «Cobrar igual» y «Elegir otra cuenta». Sin confirmación, el backend responde `rubro_no_habilitado` (409).
5. **Confirmación por cuenta, no global.** Los pedidos llevan `rubros_confirmados: [cuenta_id…]` (cobro Manual, mixto, QR, Point y Transferencia) y `rubros_confirmados_c: ["<cuit>"…]` (la `C`). `confirmo_rubro` sigue aceptado por compatibilidad, pero solo confirma las cuentas de los tramos y **nunca** la `C` (F2/C5/P2 de la ronda 1).
6. **Rastro sin PIN.** Cada confirmación usada audita `RUBRO_CONFIRMADO` en `LOG_AUDITORIA` (entidad `venta`; detalle `{venta_id, cuentas:[ids], cuits_c:[cuit]}`, nunca el documento del cliente). No pide PIN: RN-21 no lista esta acción y no es una barrera, es rastro. No va en el payload de `VentaConfirmada`, porque la venta puede confirmarse mucho después de abrir el cobro y no hay columna donde guardarlo sin migración. Se repite si el cobro se reabre (M1: rastro de más, aceptado).
7. **La `C` no tiene preselección por rubro (M2).** El CUIT se elige a mano, o es el único facturable. El aviso aparece cuando el backend responde `rubro_no_habilitado_c` (409, «Ese CUIT no puede facturar…»). «Elegir otro CUIT» solo se muestra si hay más de un CUIT facturable. Sin preselección, la `C` puede llegar al backend con un CUIT sin el rubro: el aviso sale recién en ese momento. Es un desvío aceptado de RN-16, que pide un CUIT sugerido también para el efectivo a pedido.

### Tope y receptor (RN-09, RN-11)
8. **Tope por comprobante.** Se compara el monto de cada comprobante (tramo digital con su recargo, o la parte `C` = efectivo neto de vuelto + fiado acumulados de la venta) contra `arca_tope_consumidor_final_centavos` (1.000.000.000 en `config/features.json`). Es `>=` con tope mayor que 0. Tope 0 = sin tope: nunca exige, y si llega un receptor se aplica.
9. **Tope congelado.** La primera apertura que genera comprobante guarda el tope vigente en `venta.receptor_tope_centavos` (inmutable una vez puesto). Las aperturas siguientes y los eventos `VentaConfirmada` y `VentaFacturacionPedida` (campo `tope_centavos`, `omitempty`) usan ese valor. Ausente = evento anterior a T-PC3-05 (se factura 99/"0"/5 como antes); 0 = tope apagado. Así el worker verifica contra el mismo tope que validó la caja.
10. **Cuándo se pide el documento.** Solo si algún comprobante del cobro alcanza el tope. Efectivo o fiado sin `C` no genera comprobante: no pide documento, y si llega un `receptor`, el backend lo ignora (no lo valida ni lo guarda).
11. **Formato del receptor.** DocTipo 96 DNI (7 u 8 dígitos); 80 CUIT o 86 CUIL (11 dígitos, dígito verificador con `shared/cuit`). Condición IVA de la caché persistida o, si falta, del respaldo `{1 RI, 4 Exento, 5 CF, 6 Monotributo}`. Un Id que llegue de ARCA fuera del respaldo se acepta sin restricción de tipo de documento.
12. **Regla 1, 4 y 6 exigen CUIT (80).** Es la regla que el plan propuso para las condiciones que no son Consumidor Final. Queda registrada acá **a confirmar en homologación** (T-PC3-10). Si ARCA indica otra cosa, se cambia esta sección con un ADR nuevo.
13. **Guardado.** El receptor se guarda en la venta (columnas `receptor_doc_tipo`, `receptor_doc_nro`, `receptor_condicion_iva`, migración 0021) en la misma transacción que abre el cobro, antes de cualquier paso de estado. Al crear cada `comprobante_fiscal`, el manejador copia el receptor a sus columnas `doc_tipo`, `doc_nro` y `condicion_iva_receptor`. Los reintentos leen del comprobante.
14. *(Cambiado por el ADR 0137, 2026-12-26: el receptor que llega se valida y se guarda siempre, también bajo el tope.)* **En `EnCurso` se guarda solo si hace falta.** Si el tramo queda bajo el tope, el receptor se ignora y no se valida (P1 de la ronda 1). Con tope 0 se guarda si viene (opcional).
15. **Reabrir el cobro.** En `EnCurso` (sin tramo aprobado) el receptor nuevo pisa el anterior. En `EsperandoPago` (ya hay un tramo aprobado): NULL → valor se permite siempre; el mismo valor se reutiliza; un valor distinto se rechaza con `receptor_fijado` («Ya se identificó al cliente con otro documento»). El receptor fijado vale para todos los comprobantes de la venta.
16. **Revalidación.** Al abrir se valida contra la caché solo el receptor **nuevo**. El ya guardado no se revalida, aunque su condición haya salido de la caché (T2 de la ronda 1).
17. **Precarga.** Desde `cliente.doc_nro`, solo si valida como DNI o CUIT/CUIL. Si no, no se precarga nada y el cobro no se frena (dec. 10). Riesgo menor (F4 de la revisión fiscal): un CUIL de 11 dígitos se precarga como tipo 80, no 86. Queda para corregir antes de homologación.
18. **Condiciones IVA, sin ARCA al abrir.** La caché vive en `arca_condicion_iva` (migración 0021) con respaldo fijo si está vacía. Se refresca con `FEParamGetCondicionIvaReceptor` (clase C) con estas reglas: en gorutina propia, fuera de la cola por CUIT + PV; como máximo una vez cada 24 h; disparada sin bloquear después de guardar un CAE (ventana «al facturar», ADR 0038); timeout de 10 s. Si falla, queda lo persistido y se reintenta en la próxima emisión. Abrir el modal **nunca** consulta ARCA (offline primero). Es una llamada nueva a WSFE y figura en la línea de Red de `CLAUDE.md`.

### Pagos asíncronos
19. `confirmarIntegrado` y `resolverPago` no revalidan rubros, tope ni caché. Un pago ya aprobado siempre confirma, aunque después cambien `cuit_rubro`, el tope o la caché. La validación vive solo al abrir el cobro, y en `CobrarTicket` para la `C` (dec. 18 del plan).

### Pantalla
20. **No hay teclas nuevas.** Los campos (tipo de documento, número, condición IVA) están dentro del `ModalCobro`, y se llega con Tab o clic. El aviso de rubro tiene botones visibles (ADR 0028). Enter activa el botón con foco (ayuda `H`). El lector en un campo del cobro se ignora con sonido de error (RN-15; el campo de documento es `data-texto-libre`, C1).

### Fuera de alcance
21. **`Alt+W` (cobro de cuenta, `CobroCCFacturacionPedida`).** No valida rubros ni pide DNI desde el tope. Sigue facturando a 99/"0"/5, como en T-PC3-04. No tiene ticket, así que el chequeo de rubros no aplica tal cual; el problema es el tope: un cobro de cuenta igual o superior al tope saldría sin identificar. Sin tarea asignada. Anotado en `docs/tareas/AUTONOMO.md` → «Para revisar» (decisión del Dueño: tarea nueva o aceptar el riesgo).
22. **Worker (solo verifica).** Un comprobante que llega al tope sin receptor no se crea (solo en el caso de defecto, con el tope congelado). Los demás comprobantes del evento sí se crean. Queda un `Warn` en log con `venta_id` y `pago_id`, nunca el documento. **No hay estado ni alerta**: el comprobante no existe, así que no aparece en «A revisar». Lo resuelve T-PC3-08 (F3 de la ronda 1).

## Consecuencias
- **Migración 0021** (solo hacia adelante): `cuit_rubro`, `arca_condicion_iva` y las columnas `receptor_*` y `receptor_tope_centavos` en `venta`, con triggers (receptor todo o nada; `doc_tipo` en 80, 86 o 96 con largo y dígitos; el receptor cambia en `EnCurso` y en `EsperandoPago` solo de NULL a valor; el tope congelado solo pasa de NULL a un valor ≥ 0).
- **Estados (7.4):** sin transiciones nuevas. Un rechazo deja la venta como estaba (`EnCurso` o `EsperandoPago`). El comprobante nace en `PendienteCAE`.
- **Outbox:** `VentaConfirmada` y `VentaFacturacionPedida` suman `tope_centavos`. El receptor no viaja en el payload: el manejador lo lee de la venta, en la misma transacción que crea el comprobante.
- **API nueva** (JSON, reutilizable por Android):
  - `GET /api/caja/ticket/aptitud-cobro`
  - `GET` y `PUT /api/fiscal/cuits/{cuit}/rubros` (`{rubro_ids, pin}`)
  - `GET /api/fiscal/condiciones-iva`
  - En los `POST` de cobro: `receptor`, `rubros_confirmados`, `rubros_confirmados_c` y `confirmo_rubro` (compatibilidad).
- **Códigos de error:** `rubro_no_habilitado` y `rubro_no_habilitado_c` (409), `falta_receptor`, `receptor_fijado`, `rubros_vacios` (400), `datos_invalidos` (400). El PIN de rubros sigue la convención de las rutas fiscales: `pin_requerido` (409) y `pin_incorrecto` (403).
- **Auditoría:** acción nueva `RUBRO_CONFIRMADO` (sin PIN). La propuesta 0030 la lleva al maestro para que conste en RN-21.
- **Tope:** el documento del cliente es dato personal. Nunca va a logs, auditoría ni payload (verificado en la revisión de seguridad).
- **CLAUDE.md:** se agrega una regla en «Reglas que no se rompen» y se amplía la línea de Red con el refresco de condiciones IVA (ADR 0041). Después, `python3 scripts/agentes/generar.py`.

## Cómo se revierte
- Código: la migración 0021 no se edita ni se borra. Revertir el comportamiento se hace con una migración nueva (0022) o con la vuelta atrás de la actualización (restaura el backup previo, RF-74).
- Tope: poner `arca_tope_consumidor_final_centavos` en 0 apaga la exigencia para los comprobantes nuevos. Las ventas ya congeladas conservan el tope guardado (dec. 9).
- Rubros: el `PUT` no permite vaciar un CUIT. Volver a «factura todos» exige borrar sus filas con una migración o un script aprobado por el Dueño.
- Confirmación: quitar la validación de `validacion_fiscal.go` deja el comportamiento de T-PC3-04 (cobro sin validar).
