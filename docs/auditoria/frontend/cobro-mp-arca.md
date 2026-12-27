# Auditoría frontend: cobro, Mercado Pago, ARCA y dinero en pantalla

Árbol: `frontend/desde-cero` con cambios sin commitear (base `ecad1889`). Solo lectura del código: no se levantó la app ni se corrieron suites ni pruebas puntuales. Rutas relativas a `frontend/src/` salvo aviso.

Resultado: 0 críticos, 0 altos, 3 medios, 3 bajos. Todo lo de abajo se comprobó siguiendo la cadena de llamadas, no ejecutando.

## Hallazgos

### FCOB-01 — «Cobrar de nuevo» pierde la confirmación de rubro y el backend rechaza el reintento
- Gravedad: Medio
- Pantalla y archivos: `stores/cobroCaja.svelte.ts:352-376`; backend `backend/internal/pos/adaptadores/http/cobro_qr.go:132,152,190`, `backend/internal/pos/servicio/cobro_qr.go:619`, `backend/internal/pos/servicio/validacion_fiscal.go:104-134,289-293`
- Regla que rompe: ADR 0041 (rubros y confirmación al abrir el cobro)
- Pasos para reproducir:
  1. Cuenta MP cuyo CUIT no tiene un rubro del ticket. Elegir QR o Point y tocar «Cobrar igual».
  2. Dejar vencer la orden (o que el Point la rechace).
  3. En la espera, tocar el botón de cobrar de nuevo.
- Se esperaba / Pasó: que salga la orden nueva. El pedido va sin `rubrosConfirmados` (tampoco sin `receptor`), y `evaluarApertura` solo mira lo que llega en el pedido: responde «Esa cuenta no puede facturar algún rubro del ticket.», sin cómo confirmar desde esa ventana. Hay que volver al ticket y abrir el cobro otra vez.
- El receptor obligatorio no se pierde (queda guardado en la venta). Con el tope de RN-09 apagado (0), un receptor opcional sí se borraría en el reintento y la factura saldría a consumidor final (`validacion_fiscal.go:157-182`).
- Evidencia: cadena de llamadas citada.
- Arreglo sugerido: guardar en el store el receptor y los rubros del último pedido y repetirlos en «otro».
- Esfuerzo: S

### FARCA-01 — Facturas dice «Todas las facturas salieron.» con ventas sin factura
- Gravedad: Medio
- Pantalla y archivos: `views/FacturacionPendiente.svelte:370-378`
- Regla que rompe: punto 4 de la sección 5 (no decir «todo bien» con algo trabado)
- Pasos para reproducir:
  1. Tener un evento en ERROR, un negocio sin punto de venta o una venta omitida por falta de receptor, y ningún comprobante pendiente.
  2. Abrir Facturas (pestaña «Pendientes», la inicial).
- Se esperaba / Pasó: que avise que hay cobros sin factura. El título grande dice «Todas las facturas salieron.» y abajo, en la misma pantalla, «Ventas sin factura · N».
- Evidencia: la rama `comprobantes.length === 0` no mira `sinFactura`; la línea 378 dibuja el panel debajo.
- Arreglo sugerido: con `sinFactura` no vacío, otro texto (o sin ese bloque). Las descartadas a propósito no deberían contar como trabadas.
- Esfuerzo: S

### FARCA-02 — «Conectado con ARCA» aunque nunca se probó la conexión
- Gravedad: Medio
- Pantalla y archivos: `components/configuracion/CuitFicha.svelte:108,305-310`
- Regla que rompe: punto 9 de la sección 5 (claridad del estado de ARCA)
- Pasos para reproducir:
  1. Configuración › Facturación, CUIT con certificado vigente y punto de venta, sin tocar «Probar».
  2. Leer el panel «Conexión con ARCA».
- Se esperaba / Pasó: «Certificado cargado, sin probar». Dice «Conectado con ARCA, en Producción.» y debajo «Todavía no se probó · …». En Modo prueba dice «Conectado con ARCA en Modo prueba.» igual. La rama solo mira certificado y PV.
- Evidencia: `textoPrueba` (línea 108) se muestra dentro del aviso «Conectado» (línea 310).
- Arreglo sugerido: decir «Conectado» solo si hay prueba exitosa (`probado` o `probadoEn`).
- Esfuerzo: S

### FARCA-03 — En «Facturado afuera» el punto es decimal; en el resto de la pantalla son miles
- Gravedad: Bajo
- Pantalla y archivos: `components/configuracion/FacturadoAfuera.svelte:41,108`
- Regla que rompe: tema A (coma y punto al tipear); `lib/montoEntrada.ts` (puntos = miles)
- Pasos para reproducir:
  1. Cargar facturado afuera de un mes y tipear `1.50`; después `150.000`.
- Se esperaba / Pasó: igual criterio que en el cobro. `1.50` entra como $1,50; `150.000` se rechaza pidiendo sin puntos.
- Evidencia: usa `parsearCentavos` directo, que toma `.` como decimal.
- Arreglo sugerido: usar `entradaDesdeTexto` como los demás campos de importe.
- Esfuerzo: S

### FARCA-04 — Homologación o producción no se ve en varios estados de la ficha del CUIT
- Gravedad: Bajo
- Pantalla y archivos: `components/configuracion/CuitFicha.svelte:267,285-304`
- Regla que rompe: punto 9 de la sección 5
- Pasos para reproducir:
  1. CUIT sin certificado, con certificado vencido o por vencer, o sin punto de venta y sin probar.
- Se esperaba / Pasó: ver el entorno. Solo está en un `sr-only` (línea 267).
- Evidencia: esas ramas no usan `produccion` en texto visible. `etiquetaEntorno` (`lib/fiscalVista.ts:44`) no se usa.
- Arreglo sugerido: etiqueta de entorno siempre visible en el panel.
- Esfuerzo: S

### FARCA-05 — El detalle de la venta no muestra qué CUIT emitió cada factura
- Gravedad: Bajo
- Pantalla y archivos: `components/ComprobantesVenta.svelte:108-121`
- Regla que rompe: RN-16 / punto 2 de la sección 5. El artboard C-Ventas tampoco lo dibuja.
- Pasos para reproducir:
  1. Venta mixta cobrada con dos cuentas de distinto CUIT. Alt+T y abrir la venta.
- Se esperaba / Pasó: cada factura con su emisor. Se ven número, monto, medio y estado; `razonSocial` solo se usa en el mensaje de WhatsApp.
- Evidencia: plantilla citada.
- Arreglo sugerido: razón social en la segunda línea cuando hay más de un CUIT.
- Esfuerzo: S

## Revisado y bien

Sección 4 (Mercado Pago):
- Cobro abierto bloquea ítems: con la espera abierta el teclado solo deja cancelar, volver o atender a otro (`teclado/caja.ts:297-300`).
- Cancelar espera al backend: botones y cierre deshabilitados con `enviando`/`operandoQR`; las respuestas viejas no pisan las nuevas (`atrasado()`, contador de lecturas).
- Pago que llega al cancelar: el backend consulta después de cancelar, con `context.WithoutCancel`; la pantalla toma ese resultado. «Cargar a mano» solo abre si no quedó Aprobado.
- Token MP: campo password, se limpia; la API devuelve solo `tieneToken`.
- Nombre del pagador: solo en candidatos de transferencia y en la lista de cobros recibidos (ADR 0100).
- 429 y demora: «Mercado Pago pide esperar un momento» y «Mercado Pago no responde», con qué hacer (`lib/estadoVisualEspera.ts`).
- Cobro de cuenta: clave guardada antes de enviar y reutilizada ante respuesta incierta; el PIN no se guarda; el doble toque no cobra dos veces; a favor con doble confirmación y `aFavor` en el pedido.

Sección 5 (ARCA), punto por punto:
1. Tope `>=`, DNI/CUIT/CUIL obligatorio, DV del CUIT, condición IVA y rubro con confirmación: bien (salvo FCOB-01 en el reintento). Los tres montos borde se revisaron por lectura, sin ejecutar.
2. Se listan todas las facturas de la venta: bien, salvo FARCA-05.
3. `C`: `alternarFactura` no admite dos pedidos en vuelo (`stores/ticket.svelte.ts:564-583`); dos toques seguidos prenden y apagan. La vigencia única la garantiza el backend.
4. Estados con texto y acción por motivo, «Después de cobrar» avisa rechazada o sin salir, el chip «N sin facturar» cuenta alertas: bien, salvo FARCA-01.
5. Reenviar, descartar y destrabar piden PIN; la NC no ofrece «descartar». «Reintentar ahora» va sin PIN (es por diseño).
6. NC de venta: tope contra lo que queda, motivo obligatorio, clave nueva si cambian los datos, avisa si no se podrá rehacer. «Facturar de nuevo» permite corregir receptor. La NC de cobro recibido pide PIN. No se revisó la NC dentro de la devolución.
7. «Facturar» a mano pide PIN; el 409 `pago_anotado` muestra motivos y candidatos; «Facturar igual» vuelve a pedir PIN.
8. Avisos de tope en el cobro y carga de facturado afuera con PIN (oculta sin permiso): bien, salvo FARCA-03.
9. Certificado y clave no vuelven a la pantalla y se limpian tras el intento: bien, salvo FARCA-02 y FARCA-04.
10. Reimpresión y entrega (impreso, digital, rechazado) con guardas; WhatsApp anota entregada solo si abrió.
11. Sin internet: el cobro sigue, `SinInternet` dice «Las facturas esperan» y el ticket/«Después de cobrar» muestran el estado. El chip de la caja no cuenta lo que está en trámite normal (hasta 24 h); es coherente con «alertas».

Tema A (dinero): importes en centavos enteros, redondeos con BigInt mitad lejos de cero (`lib/dinero.ts`), vuelto, mixto, recargo y pesable sin float que decida montos; formato `$1.250,50`; el punto del teclado numérico escribe coma. Validación del tope de la NC y del PIN del fiado sobre enteros.

## Sospechas sin comprobar
- En los campos con `entradaDesdeTexto`, tipear `1250.50` con el punto del teclado principal queda `$125.050`. Es la regla escrita (puntos = miles) y el campo lo muestra formateado, pero `AvisoPuntoDecimal` solo salta con coma y tres dígitos. Vale probarlo con el Dueño.
- Si `/ws cobro_qr` con el estado final llega antes que la respuesta del POST que inicia, se ignora (`cobro` todavía null) y la espera podría quedar en «Esperando» hasta la próxima lectura. Muy improbable.
- `EsperaTransferencia` escucha Enter en `window`: ver que con otra ventana encima (PIN, ayuda) no confirme la transferencia preseleccionada.
- `FilaCobroRecibido` explica solo tres motivos de «Para revisar»; los demás aparecen recién al tocar «Facturar».

## Para otros
- Facturas pendientes rotula «Venta N» con `venta_id` (`lib/pendientes.ts:143,189-190`). Hoy coincide con `numero_ticket` (ambos correlativos y sin borrados), pero es frágil.

## No revisado
- App en ejecución, capturas y comparación visual con el lienzo (salvo C-Ventas por texto).
- Nota de Crédito dentro del flujo de devolución, ventana de la NC de cobros recibidos en detalle, `CuentasCobro`/`CuentaFicha` completas, conciliación y exportación.
- No se corrieron pruebas.
