# 0045 — Contingencia fiscal: destrabe de series, reenvío, descarte y facturación pendiente

- Estado: aceptada (2026-12-12) por el Dueño delegado (plan aprobado en 2 vueltas; decisiones 1–11 de `docs/tareas/T-PC3-08/ESTADO.md` y `02-plan.md`). Precisa ADR 0039 (destrabe de series bloqueadas, que quedaba pendiente) y ADR 0044 (la NC rechazada no se descarta). Propuesta 0033 pendiente de aprobación del Dueño (RN-21 y 7.4).
- Tarea: T-PC3-08
- Requisitos: RN-19 (alerta a las 24 h y límite de 5 días corridos), RN-10 y RN-11 (número y serie, CUIT + PV), RN-09 (tope y receptor), RN-04 (una factura por pago digital), RN-13 y RN-21 (PIN y auditoría), 7.4 (comprobante fiscal), CU-02 (alternativo de NC), CP-10 (ARCA caído, caja libre). Se apoya en ADR 0039 (cola por CUIT + PV, candado y consulta antes de reintentar), ADR 0040 (facturación por pago), ADR 0041 y 0042 (receptor y tope congelado), ADR 0043 (espera del CAE y plazos de ARCA) y ADR 0044 (NC y reserva de saldo).

## Contexto
Al cerrar T-PC3-07 quedaban comprobantes que el sistema no sabía resolver: facturas `PendienteCAE` que nadie miraba, `RechazadaARCA` sin salida, series bloqueadas por un incidente (`CONFLICTO_CAE`, `PV_CAMBIADO`) que solo se podía destrabar a mano en la base, y eventos de facturación en ERROR. RN-19 exige alerta a las 24 h y ARCA no acepta comprobantes transmitidos con más de 5 días corridos. ADR 0039 dejó la regla de «bloquear la serie hasta que una persona la destrabe», sin definir cómo.

Hay que decidir cómo se destraba una serie sin inventar estados en 7.4, qué puede corregir el Dueño de un comprobante rechazado, cómo se trata el límite de 5 días, qué se muestra y qué se enmascara, y qué pasa con las ventas que quedan sin factura.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Destrabe automático (el sistema reintenta o libera solo) | Sin intervención | Puede duplicar o perder facturas si ARCA responde tarde; contradice ADR 0039 (nunca reenviar a ciegas) |
| B. Destrabe manual con PIN, motivo y tabla de casos, usando solo las transiciones existentes de 7.4 | Sin cambios en 7.4; cada liberación queda auditada; el Dueño decide con los datos a la vista | Depende del Dueño; un conflicto exige dos pedidos |
| C. Agregar estados nuevos (`Trabada`, `Vencida`) en 7.4 | Modela todo explícitamente | Exige cambiar el diagrama (requiere PARAR y aprobación); no hace falta: se deriva |

## Decisión
**Opción B**, con estas reglas:

1. **Tabla de destrabe** (`DecidirDestrabe`, puro). Precondición: el comprobante está `PendienteCAE` y (está trabado, o tiene más de 24 h, o está vencido). Si no, 409 `no_trabado`. Cualquier liberación de número exige, además, **10 min mínimos desde el último intento** (`updated_at`); antes, 409 `consulta_ambigua`. Destrabar corre bajo el mismo candado de la serie que `Emitir` y fuera de toda transacción mientras habla con ARCA.

   | Caso | Resultado |
   | :--- | :--- |
   | Sin número, PV actual ≠ PV del comprobante | `RechazadaARCA` (nada en ARCA; después se descarta o se reenvía) → `LIBERADO` |
   | Sin número, mismo PV | evento nuevo → `REENCOLADO` (sin llamar a ARCA) |
   | Con número: la consulta (en el PV propio) falla, o existe sin CAE, o no existe y el último ≠ N−1 | sin cambios → 409 `consulta_fallida` / `consulta_ambigua` |
   | Existe con el mismo contenido | adopta el CAE → `FACTURADO` (+ `AplicarNC` si es NC) |
   | Existe con otro contenido (monto, fecha o documento) | 1.er pedido: 409 `conflicto_arca` con `{arca, propio}` lado a lado (documentos enmascarados). 2.º pedido con `confirmar_conflicto: true`, PIN y motivo: se consulta de nuevo; si sigue igual, `LiberarNumero` → `RechazadaARCA` → `LIBERADO` |
   | No existe, último = N−1, mismo PV, no vencido | evento nuevo, mismo número por `Emitir` (que vuelve a consultar) → `REENCOLADO` |
   | No existe, último = N−1, vencido o PV cambiado | `LiberarNumero` → `RechazadaARCA` → `LIBERADO`; Reenviar toma número y fecha nuevos |

   Nunca se usa 7.4 fuera de sus transiciones existentes: `PendienteCAE → FacturadaCAE`, `PendienteCAE → RechazadaARCA` y `RechazadaARCA → PendienteCAE | Descartado`. Si una fila exigiera un estado nuevo, la tarea se paraba.

2. **Límite de 5 días derivado.** «Vencido» es una marca calculada: `fecha_cbte + 5 días corridos`, en hora de Buenos Aires (`CbteVencido`). No es un estado nuevo: el comprobante sigue `PendienteCAE`. Vencido corta el reenvío automático: `Emitir` no envía un número vencido; lo consulta, lo adopta si ARCA lo tiene y, si no, cierra el evento con `VENCIDO`. La serie queda trabada hasta el destrabe. La salida es el destrabe, y el reenvío toma número y fecha nuevos.

3. **«Trabado» y «omitido» derivados.**
   - *Trabado*: `PendienteCAE` sin evento `ComprobanteEmisionPedida` abierto.
   - *Omitido*: evento de facturación `PROCESADO` con `ultimo_error = 'omitido_receptor'`. Es persistente sin tabla nueva (cierre `omitido_receptor`). Un omitido no es falla: no bloquea la devolución ni el ticket (el ticket espera el CAE de los demás pagos).
   - Índice parcial `outbox (evento, created_at) WHERE estado = 'PROCESADO' AND ultimo_error IS NOT NULL` (migración `0027_outbox_cierres.sql`) y otro, `comprobante_fiscal_abiertos (estado, id)` parcial sobre `PendienteCAE`/`RechazadaARCA` (migración `0028_comprobante_fiscal_abiertos.sql`) para que las series trabadas y los omitidos no recorran todo el outbox. Sin columnas nuevas. `0019`, `0025` y `0026` no se tocan.

4. **Reenviar** (`POST …/reenviar`). Solo `RechazadaARCA`. El receptor se corrige (`doc_tipo`, `doc_nro`, `condicion_iva`), validado con `receptor.go` y la regla de condición IVA; el tope de RN-09 es el congelado en la venta (o el `tope_centavos` del evento en cobro de cuenta), y sin tope hallado se exige receptor identificado. Monto, CUIT, PV y tipo nunca cambian. El comprobante vuelve a `PendienteCAE` en la misma transacción que publica `ComprobanteEmisionPedida` (outbox, al menos una vez; `Emitir` no hace nada si no está `PendienteCAE`). La venta conserva su receptor original (registro).
   - **NC:** no se corrige el receptor (debe ser el de la factura, ADR 0044). Una NC `RechazadaARCA` solo se reenvía: **no se descarta** (`nc_no_se_descarta`). Si el PV del CUIT cambió (`pv_cambiado`, 409 «Cambió el punto de venta. Volvé a poner el N.º X y reenviá.»), la salida es restaurar el PV y reenviar; no hay otra.
   - Lectura del receptor completo: `POST …/receptor` con PIN, al abrir el formulario. El cuerpo no va a ningún log.

5. **Descartar** (`POST …/descartar`). Solo facturas (tipo 11) en `RechazadaARCA` → `Descartado`, con PIN, motivo obligatorio (1–200) y auditoría. Un pago digital (tarjeta, QR o transferencia) cuya factura se descartó **no se refactura**: no hay acción de refacturar y el pago queda sin factura.

6. **PIN y auditoría** (RN-21): `COMPROBANTE_REENVIADO`, `COMPROBANTE_DESCARTADO` y `SERIE_DESTRABADA`, con `VerificarDueno` y el registro en la misma transacción del cambio. Detalle: `comprobante_id, venta_id, pago_id, cuit, punto_venta, tipo_cbte, numero, monto_centavos, motivo, resultado, corrigio_receptor`. **Nunca** el documento del cliente ni el texto de ARCA. Reenviar no pide motivo; descartar y destrabar sí. Sin cambio de estado no se audita (el PIN rechazado ya queda en `usuarios`).

7. **Texto de ARCA y documentos enmascarados.** El texto de ARCA sale solo en `GET /api/fiscal/pendientes` (pantalla del Dueño), extraído de `response_xml`, con toda secuencia de 7 o más dígitos enmascarada. Nunca va a slog, a `ultimo_error` ni a la auditoría. El listado muestra `doc_nro` enmascarado (`*****123`); el documento completo solo con PIN. La pantalla avisa «No pongas el DNI ni el CUIT en el motivo».

8. **Omitidos: ventanas.** La lista muestra los omitidos de los últimos 30 días; el indicador cuenta solo los de menos de 24 h. Es una decisión de diseño: después de 30 días el omitido deja de listarse, aunque sigue en el outbox.

9. **Consulta en el PV propio.** La consulta a ARCA (`FECompConsultar`) se hace en el punto de venta del comprobante, no en el PV actual de la configuración.

10. **Pantalla y API** (ADR 0028). `GET /api/fiscal/pendientes` devuelve las secciones (comprobantes `PendienteCAE` y `RechazadaARCA`, eventos de facturación abiertos con intentos o en ERROR, omitidos). `SIN_PUNTO_VENTA` se calcula en lectura con `planVenta`, como `bloqueoDeVenta`. Sin teclas nuevas: la ayuda `H` no cambia. Entrada desde un indicador en la caja (no toma el foco) y desde `Alt+T`.

11. **Regla de prueba del falso.** El WSFE falso rechaza los comprobantes con `DocNro` `11111111` (DNI «mágico»). Solo existe en pruebas; sirve para simular un rechazo en e2e.

12. **Cambio de comportamiento en T-PC3-07.** `LeerNC` excluye los comprobantes `Descartado`. Antes los incluía. El fuente (`fuente.go`) ignora los `omitido_receptor` como falla.

### Limitaciones conocidas
- **PV cambiado:** una factura sin número se libera (`RechazadaARCA`) y se descarta, y su pago queda sin factura. No se crea un comprobante nuevo. Por eso Configuración avisa del cambio de PV. Una NC sí se recupera restaurando el PV y reenviando.
- **Conflicto que cambia entre consultas:** si el contenido de ARCA cambia entre la primera y la segunda consulta, queda sin cambios (no se libera).
- **Sin reintento manual de ERROR:** los eventos de facturación en ERROR solo se muestran; no hay reintento manual.
- **Sin PV hoy:** con el PV del CUIT sin configurar, el destrabe de un comprobante numerado da `consulta_fallida`.
- **Lectura del receptor sin auditoría:** `ReceptorCompleto` (lectura con PIN del documento completo) no queda en `LOG_AUDITORIA`.
- **Sin filtro por rol en `GET /api/fiscal/pendientes`:** hoy solo existe el Dueño. T-PC4-02 debe limitarlo a su rol.

### Riesgos aceptados
- Liberar un conflicto confía en la comparación de contenido: el Dueño ve los dos lados, confirma con PIN y la segunda consulta debe dar lo mismo. Si ARCA cambia en el medio, no se libera.
- Un 409 de `consulta_ambigua` puede repetirse varias veces hasta cumplirse el plazo de 10 min; es intencional.

## Enmienda del 2026-12-26: corregir y reenviar una factura es solo del Dueño
Decisión del Dueño (auditoría 2026-12-26, F-010, opción a). Operando un Cajero, «Corregir y reenviar» pedía el PIN del Dueño dos veces: una para ver el documento del cliente y otra para enviar.

- Un Cajero ya no corrige ni reenvía una **factura** rechazada, ni con el PIN del Dueño: la venta ya está cobrada y la factura puede esperar al Dueño, igual que «Facturar» a mano un cobro (ADR 0111).
- `POST /api/fiscal/comprobantes/{id}/receptor` (ver el documento del cliente) queda vedada al Cajero: 403 `sin_permiso` antes de leer el PIN.
- `POST /api/fiscal/comprobantes/{id}/reenviar` sigue abierta porque por ella se reenvía también la nota de crédito. Operando un Cajero, si el comprobante no es una nota de crédito responde 403 `sin_permiso` antes de mirar el PIN; no cambia nada ni audita.
- La **nota de crédito** rechazada no se corrige (ADR 0044): un Cajero la sigue reenviando con el PIN del Dueño, una sola vez.
- En la pantalla, al Cajero no se le muestra «Corregir y reenviar» y en el detalle lee «Corregirla y reenviarla lo hace el Dueño.». Destrabar y descartar no cambian.

## Consecuencias
- 7.4 no cambia. Se usan las transiciones existentes; el destrabe y el reenvío son acciones sobre transiciones que ya estaban.
- Nuevos índices y migraciones `0027_outbox_cierres.sql` y `0028_comprobante_fiscal_abiertos.sql` (solo índice, hacia adelante).
- Cinco rutas HTTP bajo `/api/fiscal/` (contrato JSON en `http/contingencia_test.go`), tres acciones nuevas en RN-21 (propuesta 0033) con PIN y auditoría.
- Cambios en `CLAUDE.md`: se agrega una línea en la sección ARCA con la referencia a este ADR. No se cambian versiones del stack.
- El documento maestro no se edita: la propuesta 0033 pide sumar las tres acciones a RN-21 y aclarar 7.4.

## Cómo se revierte
- Las migraciones son solo hacia adelante: la `0027` y la `0028` (índices) se quedan. La vuelta atrás de una actualización restaura el backup previo (RF-74).
- Para deshacer la lógica, revertir los commits de T-PC3-08 y no usar las acciones nuevas.
- Las filas de auditoría ya escritas no se borran (son de solo agregado).
