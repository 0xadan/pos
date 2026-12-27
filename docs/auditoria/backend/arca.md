# D. ARCA y facturación — auditoría 2026-12-26

Solo lectura, sobre `frontend/desde-cero` (`ecad1889` más los cambios sin commitear). Rutas relativas a `backend/` salvo que se diga otra cosa. No se habló con ARCA ni se corrió `pos-server homologacion`.

## ¿Está bien y se puede pasar a producción?

**Sí, salvo lo siguiente.** No encontré ningún camino comprobado que duplique una factura, pierda un CAE o use un CUIT equivocado. Los cortes de red y los apagones a mitad de emisión están resueltos y probados con adaptadores falsos, y la corrida real en homologación del 2026-12-12 dio OK (110 comprobantes, sin duplicados).

Antes de facturar en serio falta:

1. **Decidir y corregir ARCA-01.** Si el cajero carga el CUIT o DNI del cliente en una venta de menos de $10.000.000, la pantalla lo muestra como identificado, pero la factura sale a Consumidor Final. Si nunca facturás a nombre de un cliente no frena; si alguien te pide factura con su CUIT, sí.
2. **La prueba de la caja contra homologación** (paso 6 de `docs/tareas/T-PC3-10/persona.md`), que nunca se hizo. Por ARCA-01, con el tope normal esa prueba da un resultado engañoso (ver ARCA-02).
3. **La primera conexión con el servidor de facturación de producción**, que nunca se probó (Sospecha 1). «Probar conexión» no la cubre.
4. **Lo que solo podés hacer vos**: la lista del final.

## Hallazgos

### ARCA-01 — El cliente identificado en una venta bajo el tope se descarta sin avisar
- **Gravedad:** Alto
- **Módulo y archivos:** `pos` y pantalla de cobro. `internal/pos/servicio/validacion_fiscal.go`, `evaluarApertura` (caso `a.Receptor != nil && (exige || tope == 0)`); `frontend/src/components/ModalCobro.svelte:1164`, `:1126`, `:1513` y `:1529`; `frontend/src/lib/fiscalCobro.ts:131`; `config/features.json:6`.
- **Regla que rompe:** RN-11: «si el operador identifica al receptor al abrir el cobro, elige su condición». El plan de T-PC3-05 (`docs/tareas/T-PC3-05/02-plan.md:6`) decía que bajo el tope identificar es opcional y que la factura sale con ese receptor.
- **Qué pasa:** venta de $50.000 por transferencia; el cliente es Responsable Inscripto y pide factura con su CUIT. El cajero toca «Identificar cliente», carga CUIT y condición, y ve «Cliente: CUIT 30…». El backend recibe el dato, no lo valida ni lo guarda, y no devuelve error. La factura sale 99 / 0 / Consumidor Final. Con el tope en $10.000.000, eso alcanza a casi cualquier venta del local. Arreglarlo después pide Nota de Crédito y «Facturar de nuevo», con PIN.
- **Cómo se comprobó:** cadena completa. El botón aparece siempre que hay comprobante (`ModalCobro.svelte:1164`), el dato viaja en el pedido (`:795`) y `evaluarApertura` lo descarta. `TestAperturaCobro_Ronda1_P1_ReceptorSoloSiHaceFalta` lo fija (manda un DNI en un QR de $1.000.000 y espera la venta sin receptor); la corrí y pasa. No recorrí la pantalla en vivo.
- **Por qué podría ser falso:** el backend lo hace a propósito (ADR 0041, punto 14; ADR 0104 lo mantiene para el mostrador). La decisión existe, pero la pantalla promete lo contrario y nadie avisa. En el cobro de cuenta ya se cambió: ahí el receptor bajo el tope sí se guarda.
- **Arreglo sugerido:** en ventas, validar y guardar el receptor que se manda bajo el tope, como en ADR 0104. Pensar el cobro mixto: la regla nació para que el segundo tramo no choque con «ya se identificó con otro documento». Necesita ADR. Alternativa mínima: no mostrar el botón bajo el tope.
- **Esfuerzo:** M

### ARCA-02 — La prueba manual que falta puede aprobar algo que no se probó
- **Gravedad:** Medio
- **Módulo y archivos:** documentación. `docs/tareas/T-PC3-10/persona.md` (paso 6), `docs/tareas/PARA-EL-DUENO.md` (paso 1), `docs/runbooks/produccion-arca.md:10`.
- **Regla que rompe:** RN-11 y ADR 0041, punto 12 (la regla de condiciones 1, 4 y 6 está «a confirmar en homologación»).
- **Qué pasa:** la guía pide una venta por cada condición (1, 4, 6) y una con CUIL, sin decir el monto. Con una venta chica el receptor se descarta (ARCA-01), ARCA acepta un Consumidor Final y se anota «acepta» sin haber probado la condición. Además:
  - dice «CUIL (tipo 80)», pero la caja usa 86 para CUIL y 80 para CUIT;
  - el runbook pide como requisito solo la corrida del paso 5, no este paso 6.
- **Cómo se comprobó:** lectura de los tres documentos contra la regla de ARCA-01 y los tipos de `ModalCobro` y ADR 0041, punto 11.
- **Por qué podría ser falso:** `PARA-EL-DUENO.md` sí ordena hacer el paso 6 antes del runbook, así que no se saltea si se sigue esa lista.
- **Arreglo sugerido:** corregir ARCA-01 primero o indicar en la guía que la base de prueba use un tope bajo. Pedir que se controle en ARCA el documento y la condición de cada comprobante. Corregir el tipo de CUIL y sumar el paso 6 a «Antes de empezar».
- **Esfuerzo:** S

### ARCA-03 — Un cobro recibido con factura pedida y trabada no aparece en «Facturación pendiente»
- **Gravedad:** Medio
- **Módulo y archivos:** `internal/fiscal/adaptadores/sqlite/contingencia.go:233` (`EventosFacturacion`), `internal/fiscal/servicio/contingencia.go:214`, `internal/fiscal/servicio/facturacion_cobro.go:177`, `internal/pagos/servicio/facturacion_cobros.go:227`.
- **Regla que rompe:** ADR 0045 y RF-81: lo que no se pudo facturar tiene que quedar a la vista.
- **Qué pasa:** a un CUIT le falta el punto de venta. El Dueño toca «Facturar» en un cobro recibido, con PIN. El pedido se acepta y el worker lo posterga cada vez, con un aviso solo en el registro. La lista de pendientes lee los pedidos de ventas y de cobros de cuenta, no este tercero. El pedido manual espera sin límite; el automático pasa a «A revisar» a los 5 días.
- **Cómo se comprobó:** la consulta filtra solo `VentaFacturacionPedida` y `CobroCCFacturacionPedida`; `FacturarCobroAMano` no controla el punto de venta; el manejador responde `SeguirEn` sin crear comprobante. No hice una prueba propia.
- **Por qué podría ser falso:** la ficha del CUIT avisa que falta el punto de venta, el cobro sigue en su lista sin factura y, al cargar el punto de venta, `facturas_atrasadas` sí lo cuenta. No se pierde ni se duplica nada: es falta de aviso.
- **Arreglo sugerido:** sumar el tercer evento a la lista con su motivo, o rechazar «Facturar» si falta el punto de venta.
- **Esfuerzo:** S

### ARCA-04 — El control de «base limpia» del runbook no mira todo lo que mira el sistema
- **Gravedad:** Bajo
- **Módulo y archivos:** `docs/runbooks/produccion-arca.md:45` y `:47`; `internal/fiscal/adaptadores/sqlite/entorno.go` (`leerEntorno`).
- **Regla que rompe:** ADR 0066 y ADR 0128.
- **Qué pasa:** el tercer chequeo no cuenta `intento_cobro_cc` (cobro de deuda con QR abierto o tardío). Puede dar 0 y el sistema igual negarse a arrancar en producción. El texto afirma que es la misma cuenta.
- **Cómo se comprobó:** comparación de las dos consultas.
- **Por qué podría ser falso:** el freno real está bien; solo confunde.
- **Arreglo sugerido:** agregar esa tabla al chequeo, o usar `pos-server revisar-modo-arca`.
- **Esfuerzo:** S

### ARCA-05 — `Omitidos` no descuenta lo ya facturado por adelantado
- **Gravedad:** Bajo
- **Módulo y archivos:** `internal/fiscal/dominio/politica.go:116` contra `:166`.
- **Regla que rompe:** ADR 0097 y ADR 0045.
- **Qué pasa:** con tope $100, fiado de $120 y $50 ya facturados, `Decidir` crea la factura por $70 y `Omitidos` informa además que faltó.
- **Cómo se comprobó:** prueba propia con `-overlay`, fuera del repo: falla («se factura y ademas se informa omitido»).
- **Por qué podría ser falso:** en uso normal no se llega. Al abrir el cobro se compara el monto sin descontar, así que ya se exigió el documento. Es una inconsistencia latente.
- **Arreglo sugerido:** que las dos funciones usen el mismo cálculo.
- **Esfuerzo:** S

### ARCA-06 — SQL dentro de `fiscal/servicio` (B12 de la auditoría anterior, sigue)
- **Gravedad:** Bajo
- **Módulo y archivos:** `internal/fiscal/servicio/` (`facturacion.go`, `facturacion_cobro.go`, `condiciones.go`, `rubros.go`, `nota_credito.go`, `homologacion.go`).
- **Regla que rompe:** arquitectura hexagonal de `CLAUDE.md`.
- **Qué pasa:** no afecta facturas. `pasarCobro` cambia el estado de una tabla de `pagos` desde `fiscal`, así que un cambio en ese módulo puede romper este.
- **Cómo se comprobó:** búsqueda en el código; `internal/modulos_test.go:416` lo reconoce como deuda conocida.
- **Arreglo sugerido:** pasar esas consultas a los adaptadores y la transición a un puerto de `pagos`.
- **Esfuerzo:** M

## Los 16 puntos

1. **Entorno: bien.** Un valor desconocido corta el arranque; se compara con el entorno guardado; el permiso (TA) lleva entorno y huella del certificado y no se usa en otro. Al restaurar se pausa la facturación automática y se detienen los comprobantes sin número.
2. **WSAA: bien.** Firma aceptada por ARCA real, un pedido por CUIT a la vez, renovación 10 minutos antes, contextos de cifrado correctos y aviso de vencimiento del certificado a los 30 días.
3. **Numeración: bien.** Número y fecha guardados antes de enviar, índices únicos por serie y un solo número en vuelo. Con número guardado siempre consulta antes de reenviar.
4. **Incierto por defecto: bien.** Corte, 5xx, XML inválido o respuesta rara quedan inciertos; `R` es rechazo. Plazos de 8 y 9 segundos.
5. **Contenido: bien.** Tipos 11 y 13, total igual a neto, condición IVA siempre, importes sin `float`, fecha de Buenos Aires y factura asociada en toda Nota de Crédito.
6. **Qué se factura: bien, con ARCA-03.** Una por pago digital, con el CUIT de la cuenta que cobró; las dudas de duplicado frenan. Límite conocido del runbook: un fiado ya facturado que se paga en partes o redondeado no se reconoce.
7. **Receptor y tope: hallazgo ARCA-01.** El tope en sí está bien: igual o superior, congelado, dígito verificador y sin consultar ARCA al cobrar.
8. **Rubros: bien.** Se validan al abrir; la confirmación vale por cuenta o CUIT y queda auditada.
9. **Nota de Crédito: bien.** Saldo controlado en la base; mismo CUIT, punto de venta y receptor; la factura cambia solo con el CAE de la nota.
10. **Contingencia: bien, con ARCA-03.** PIN y auditoría en las tres acciones; el número de ARCA se adopta solo si coincide el contenido.
11. **Tope del Monotributo: bien.** Ventana de 12 meses, notas de crédito, lo facturado afuera y alertas de 80 y 95 %. Nunca cambia de CUIT solo.
12. **Estados: bien.** Los triggers de la base permiten las mismas transiciones que el código. Un pago cuya factura se descartó no se refactura: es a propósito (ADR 0045, punto 5).
13. **Outbox: bien.** Carril fiscal propio, fuera de la transacción de la venta. Si se apaga entre el número y el CAE, al volver consulta y adopta.
14. **Factura impresa y QR: bien en el código.** Dirección y contenido según el formato; fuera de producción sale «PRUEBA - SIN VALIDEZ FISCAL». **No se pudo comprobar** el QR en papel.
15. **Secretos: bien.** Token y firma tachados en lo que se guarda, sin certificados en la API y documentos enmascarados.
16. **Listo para producción: falta lo manual.** Ver la respuesta y la lista final.

**Pruebas corridas, todas en verde salvo la propia de ARCA-05:**
- `internal/fiscal/...`: selección de cortes, emisión, destrabe, TA, facturación, notas de crédito y conciliación; y el paquete `wsfe` completo.
- `cmd/server`: apagones, entorno y restauración.
- `internal/pagos/servicio`: cierre, fiados y transferencias a elegir.
- `internal/pos/servicio`: solo la prueba citada en ARCA-01.
- `internal`: límites de módulos.

## Seguimiento de la auditoría del 2026-12-22

El archivo `docs/auditorias/detalle.md` que cita el prompt no existe; usé `docs/auditorias/2026-12-22-backend.md`.

| Punto | Estado | Dónde |
| :--- | :--- | :--- |
| C1, dos facturas por un cobro de deuda | Corregido | `planCC` y búsqueda de vínculos (ADR 0083) |
| A1, restaurar volvía a facturar | Corregido | `cmd/server/restaurarbackup_fiscal.go` |
| M13, reenviar un cobro recibido rechazado | Corregido | `TopeDeComprobante` |
| M14, conciliación «sin comprobante» falsa | Corregido | `sqlite/conciliacion.go` |
| M18, dos transferencias iguales | Corregido | retención y elección (ADR 0084) |
| B3, punto de venta cambiado en el medio | Corregido | `servicio/wsfe.go` |
| B4, permiso renovado al apagar | Corregido | `ProveedorTA.Esperar` |
| B12, SQL en `fiscal/servicio` | Sigue | ARCA-06 |
| B14, límites de módulos sin controlar | Corregido, menos el SQL de B12 | `internal/modulos_test.go:415` |

## Lo que tenés que hacer vos, en orden

1. **Caja contra homologación** (paso 6 de `persona.md`), en una base de prueba: condiciones 1, 4 y 6, un CUIL, una devolución con Nota de Crédito. Hasta corregir ARCA-01, usá en esa base un tope bajo y mirá en ARCA qué documento salió.
2. **Copia de seguridad** y **base limpia**: ningún comprobante ni cobro de prueba (pasos 0 y 1 del runbook).
3. **Pasar a producción con el instalador** (`sudo POS_ARCA=produccion scripts/instalar.sh`), reiniciar el servicio y ver `modo=produccion` en el registro.
4. **Por cada CUIT que cobra:** certificado de producción, delegación del servicio `wsfe` y un punto de venta nuevo y exclusivo, tipo «Factura Electrónica - Monotributo - Web Services». Cargarlos y tocar «Probar conexión». Guardar la clave fuera de la PC.
5. **Datos del emisor** completos (razón social, domicilio, inicio de actividades): un dato faltante no se imprime y no avisa en el papel.
6. **Topes y lo facturado afuera:** la categoría vigente de cada CUIT y lo que ya facturaste a mano en la web de ARCA en los últimos 12 meses. Sin eso el aviso del tope llega tarde.
7. **Rubros de cada CUIT.** Sin cargar, factura todos.
8. **Primera factura real, chica, una por CUIT.** Buscarla en ARCA (monto, fecha, CUIT) y escanear el QR del papel.
9. **Dejar «Facturarlos solos» apagado** al principio. Si lo prendés, anotá los pagos de fiados en su cuenta antes del Cierre Z.
10. **Una semana mirando «Facturación pendiente»** todos los días, con 0 incidentes. No sigas facturando con el mismo punto de venta desde la web.

## Sospechas sin comprobar

1. **Conexión con `servicios1.afip.gov.ar`.** Solo se probó el servidor de homologación. El de producción es otro y tuvo problemas conocidos de cifrado viejo con clientes modernos; no pude confirmar si hoy afecta a Go 1.27. «Probar conexión» llega solo a WSAA (`servicio/cuits.go:222`), así que el primer contacto sería la primera factura real. Si falla, no se emite nada y queda pendiente: no duplica. Conviene que esa prueba consulte también el último comprobante autorizado, que no emite.
2. **CUIL guardado en la ficha del cliente.** Un documento de 11 cifras se toma siempre como CUIT, tipo 80 (`internal/pos/servicio/aptitud_cobro.go`, `precargarReceptor`; ADR 0104 para el cobro de cuenta). ADR 0041, punto 17, lo dejó «para corregir antes de homologación». Si es un CUIL, ARCA podría rechazarlo; no hay evidencia. Probarlo en el paso 6.
3. **`FEParamGetCondicionIvaReceptor` y las condiciones 1, 4 y 6 con CUIT real:** ARCA las lista, pero no se emitió ninguna factura con ellas.

## Para otros

- **Frontend:** «Identificar cliente» en `ModalCobro.svelte:1529` promete algo que el backend descarta (ARCA-01).
- **Pagos:** `FacturarCobroAMano` no mira si ya hay un pedido abierto. Dos toques generan dos pedidos; el segundo se cierra sin facturar, no duplica.

## No revisado

- El manual vigente de WSFEv1 en la web de ARCA: comparé con la documentación del repositorio.
- La pantalla en vivo, la impresión real y el QR escaneado.
- `cmd/server/homologacion.go` hasta la siembra; el resto, solo por sus pruebas y la evidencia de la corrida.
- La cuenta completa de imputaciones de cuenta corriente (migraciones 0103, 0110 y 0119): miré lo que entra en la factura.
- Conciliación y exportación mensual para el contador: solo la consulta que corrige M14.
