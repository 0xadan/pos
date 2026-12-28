# Auditoría FRONTEND — Caja: estado, WebSocket, errores, teclado y lector (temas B, C y D)

Fecha: 2026-12-26. Solo lectura de código (no se levantó la aplicación ni se corrieron las suites). Skills usadas: `teclado-lector`, `frontend-svelte`. Rutas relativas a `/home/arod/Projects/pos`.

**Resumen:** 0 Crítico, 0 Alto, 1 Medio, 1 Bajo. En lo revisado no encontré forma de cobrar dos veces, mostrar cobrado lo que no se cobró ni perder un ticket.

## Hallazgos

### FCAJA-01 — El cobro muestra la tecla `C` en «Hacer factura por esta venta», pero `C` no hace nada ahí
- Gravedad: Medio
- Pantalla y archivos: ventana de cobro (efectivo). `frontend/src/components/cobro/FacturaCobro.svelte:25-26`, `frontend/src/components/ModalCobro.svelte:1026`, `frontend/src/views/CajaPC.svelte:353`, `frontend/src/teclado/caja.ts:462` (la acción solo sale en Escaneo), `frontend/src/app.css:209` (la insignia aparece con Alt o «Teclas»).
- Regla que rompe: lienzo «POS desde cero», lámina `K-Efectivo-con-Alt-1920`, que dibuja `C` en ese control («cada control muestra su tecla»); ADR 0028 (la tecla anunciada tiene que andar).
- Pasos para reproducir: 1. Armar un ticket. 2. `Espacio`, elegir efectivo. 3. Mantener `Alt`: la casilla muestra `C`. 4. Soltar y apretar `C`.
- Se esperaba: que la casilla se marque o se desmarque.
- Pasó: nada, sin sonido ni aviso. El cajero puede creer que marcó la factura y cobrar sin ella.
- Evidencia: prueba puntual en una copia temporal: `accionCaja(tecla('c'))` con `cobroAbierto` y paso efectivo devuelve `ninguna` (pasa). La ventana no tiene otro manejador de `C` (`ModalCobro.svelte:471` solo guarda ráfagas; `cobro/PanelEfectivo.svelte:48` solo punto y Retroceso). `teclado/facturaC.test.ts:59` fija como decisión «con el cobro abierto no alterna», así que choca esa decisión con el dibujo.
- Arreglo sugerido: elegir una de las dos. Según la regla «gana el lienzo», hacer que `C` alterne la casilla dentro del cobro (cuidando los campos de texto y las ráfagas); si se mantiene la decisión actual, no mostrar la insignia dentro del cobro.
- Esfuerzo: S

### FCAJA-02 — «Descartaste el ticket… Deshacer» sigue ofreciéndose cuando el backend ya lo rechaza
- Gravedad: Bajo
- Pantalla y archivos: caja. `frontend/src/views/CajaPC.svelte:815-822` (solo se va con el próximo producto), `frontend/src/stores/operacionesCaja.svelte.ts:412-422` (el Cierre Z no lo limpia), `frontend/src/stores/descarteEspera.svelte.ts:35-48`; backend `backend/internal/pos/servicio/recuperar.go:58,74` (rechaza otro turno o más de 10 minutos).
- Regla que rompe: estado que no se limpia al cambiar de turno.
- Pasos para reproducir: 1. Descartar un ticket en espera. 2. Sin escanear nada, hacer Cierre Z y abrir turno (o esperar 10 minutos). 3. Tocar «Deshacer».
- Se esperaba: que el aviso ya no esté.
- Pasó (por código): el aviso sigue y al tocar dice «Ese ticket ya no se puede recuperar.».
- Evidencia: cadena de llamadas citada arriba. No hay daño de datos: el backend rechaza.
- Arreglo sugerido: limpiar el aviso al cerrar el turno y al vencer el plazo.
- Esfuerzo: S

## Revisado y bien

### B. Estado y carreras
- Respuestas tardías: `ticket.cargar` (contador `lectura`), turno, operador, espera, panel, búsqueda (`secuencia`), lista de clientes, cobros recibidos, esperas de cuenta, cobros de cuenta, salud, consultor (`consultaVigente`) y cobro QR (`version` y `atrasado`) descartan lo viejo.
- Doble envío: `ticket.*` mira `estado.enviando`; `accionCaja` devuelve `ninguna` mientras un modal envía; cobro, apertura del cobro (`abriendoCobro`), QR (`operandoQR`), operaciones de espera, apertura de turno, Cierre X y Z, reimpresión de cierres, ajuste, devolución, seña/envase, pago a proveedor y nota del ticket tienen guarda.
- `clave_solicitud`: cobro de cuenta (se guarda antes de enviar y se reusa), espera e integrado de cuenta (`clave ??=`), retiro/ingreso/pago (`movimientoPendiente`, persistido) y devoluciones (`conClave`, sobrevive a reabrir el modal).
- Limpieza: al quedar el ticket en null se cierra el cobro (`CajaPC.svelte:688-694`); al cortarse el WebSocket se olvida la verificación del Dueño. Única fuga vista: FCAJA-02.
- `$effect`: no vi ninguno en bucle en `CajaPC.svelte`.

### C. WebSocket y errores
- Al reconectar se recargan turno, ticket, panel, operador, llaves, cuentas, cobros recibidos, esperas, cobros de cuenta, cobro QR, tickets en espera, notas y visor (`CajaPC.svelte:646-661`).
- Los errores de API se traducen: `sin_conexion` con mensaje propio, el resto con el texto del backend o un genérico (`stores/ticket.svelte.ts`).

### D. Teclado y lector
- Las teclas de `config/atajos.json` vistas están en `ACCIONES_IMPLEMENTADAS`; la ayuda deshabilita lo no disponible y `P` en ayuda reimprime.
- `F6` y `P` cambian por modo correctamente; `Esc` en caja lo maneja solo `CajaPC` (`Ventana` desactiva el suyo).
- Lector: la lectura se intercepta en captura, restaura el campo tocado; cobro, pesable y otros modales la ignoran con error; campo de código y consultor la reciben; con el menú abierto se ignora; con el turno cargando o enviando se encola en orden (tope 20).
- En Escaneo, una letra dentro de una ráfaga no es comando. La primera letra de un código que empiece con letra sí lo es: límite aceptado en ADR 0013. Ojo: con el Dueño verificado, un código que empiece con `G` abriría el cajón (poco probable, los EAN son numéricos).
- Tickets en espera: `1`-`9` con demora contra la ráfaga; los botones `sinFoco` no le roban el `Enter` a la espera de transferencia.
- Los botones de la caja que no toman foco impiden que `Enter` repita una acción.

## Sospechas sin comprobar
1. `ticket.cobrar` con respuesta perdida después de confirmar y el WebSocket arriba: queda el ticket viejo en pantalla (`stores/ticket.svelte.ts` rama de error, `stores/cobroCaja.svelte.ts` `alConfirmarCobro`); el pedido no lleva id de venta. En la práctica el corte reconecta y recarga. Además `lib/api.ts:148` no pone plazo al `fetch`: un pedido colgado deja `enviando` en true y la caja sin responder.
2. `ModalCancelarTicket.svelte:80`: una lectura que empiece con `1`, `2` o `3` elige un motivo con el primer dígito y la restauración solo cubre el campo «Otro». No cancela nada solo (el `Enter` se intercepta).
3. `CajaPC.svelte:757-799` (`agregarCruzada`): puede abrir el recuadro de pesable después de dos pedidos sin mirar si mientras tanto se abrió otro modal.
4. `ModalAsignarCliente.svelte:204-211`: `Esc` mientras espera `promesaVuelo` podría asignar igual.
5. Un aviso `cobro_qr` que llegue antes que la respuesta del alta se descarta (`stores/cobroQR.svelte.ts:34`); «Verificar» lo recupera. Los avisos de impresora perdidos sin conexión no vi que se vuelvan a pedir.

## Para otros
- Cobro/cuenta corriente: `ModalAnularCobro`, `ModalCorregirDeuda` y Nota de Crédito renuevan `clave` tras algunos resultados; conviene confirmar que nunca ante un resultado incierto.

## No revisado
- Sin app levantada ni Playwright: nada de foco visual, tamaños ni fidelidad general.
- `stores/ventanaPin` al salir de la caja con un PIN pedido; atajos de `MenuCaja` y `VentanaCobrosRecibidos`.
- `ModalCobroCC`, `ModalInformeVentas`, `ModalOperador`, `ModalDevolucionesPartes`, `ModalFondoFijo` y `ModalConsultarVentas`: solo por encima.
- `backend/internal/shared/atajos` (tiene cambios sin commitear): leído en parte, sin correr sus pruebas.
