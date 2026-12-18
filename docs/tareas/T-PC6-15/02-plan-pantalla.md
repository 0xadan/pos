# Plan de pantalla — T-PC6-15 (modo frontend, carril c1)

Diseño aprobado por el Dueño (2026-12-16): `diseno.md`, 8 artboards en `../pos-rediseno/bocetos/T-PC6-15/render/` y su versión Almacén en `../pos-rediseno/almacen/project/CobroCuenta*.dc.html` (se compara contra esta). Contrato: `02-plan.md` → «Contrato de la API». **Sin cambios de backend.** Riesgo: alto (cobro; la clave evita el pago doble).

## Alcance
Los dos modales que llaman a `POST /api/clientes/{id}/pagos`: `ModalCobroCC.svelte` (caja, `Alt+W`, todos los medios) y `ModalCobroCuenta.svelte` (ficha del cliente, efectivo). Los dos mandan `clave_solicitud` y comparten la lógica y el panel de estados. Si no se hicieran los dos, el que quedara sin clave seguiría expuesto al pago doble (condición de cierre).

## Tanda 1 — lógica pura (Vitest primero)
1. `lib/cobroCuentaPendiente.ts` (sin DOM salvo `localStorage` inyectable):
   - `claveNueva()` (`crypto.randomUUID()`), `guardar/leer/borrar(clienteId)` en `localStorage` bajo `pos.cobro_cc_pendiente.<clienteId>`: `{clave, pedido (monto, recibido, nota, medio, cuenta, tarjeta, receptor), nombre, nombreMedio}`. **Nunca se guarda el PIN.** Valor ilegible o inválido → se ignora y se borra.
   - `clasificarError(e)`: `incierto` (sin conexión, timeout, 5xx, respuesta cortada), `clave_repetida` (409), `pin` (`esErrorDePin`/429: no es incierto, no se guarda nada nuevo), `rechazo` (resto de 4xx: el servidor no guardó la clave; se corrige y se reenvía con la misma clave, sin guardarla como pendiente).
   - Máquina de estados de la pantalla (`formulario → cobrando → registrado | yaRegistrado | incierto | otrosDatos`, y `revisando` al reabrir) como función pura con tabla de transiciones.
2. `lib/clientesApi.ts`: `PedidoCobroCC.claveSolicitud?: string` → `clave_solicitud` en el cuerpo (validación local 1–100 ASCII visibles sin espacios); el resultado suma `yaRegistrado: boolean` (status 200). `api.pedir` hoy no devuelve el status: se agrega la variante mínima en `lib/api.ts` (sin romper llamadas existentes) para distinguir 200 de 201.

## Tanda 2 — pantalla (zona `pantalla-caja` y `pantalla-clientes`)
3. `components/cobrocc/PanelCobroCC.svelte`: panel de los 6 estados del lienzo (círculo «…» azul / «!» ámbar / «✓» verde, título, subtítulo, tarjeta blanca «Cliente · monto · medio»), recuadros «Debía / Pagó / Debe ahora» (201) y «Pagó / Debe ahora» (200, saldo de la ficha vigente; «Vuelto» solo si hay), pie con botones según estado. Textos tal cual `diseno.md`. Reemplaza el cuerpo del modal (sin campo de monto, chips ni teclado).
4. `ModalCobroCC.svelte` y `ModalCobroCuenta.svelte`: al tocar «Cobrar» se genera la clave (o se reutiliza la del pendiente), se guarda el pendiente **antes** de enviar y pasa a «Cobrando…» (todo apagado, un segundo toque no hace nada; ✕ y Esc deshabilitados). Un 200/201 borra el pendiente y muestra el hecho; un incierto lo conserva y muestra «No sabemos si se registró» con «Reintentar» (mismos datos, misma clave; con medio digital y Cajero, «Reintentar · PIN», el PIN va en el reintento y nunca se guarda); `clave_repetida` → «Ese cobro ya se registró con otros datos.» / «Revisá la cuenta del cliente.» con «Ver cuenta» (abre la ficha, deja el ticket abierto, borra el pendiente solo después de ver la cuenta) y sin «Reintentar»; error de PIN en un reintento → modal de PIN de siempre con «Reintentar cobro de $…», al cerrarlo vuelve a «incierto», nunca al formulario. Cerrar con ✕ en incierto/revisando deja el pendiente.
5. Al abrir `Alt+W` (o «Cobrar» en la ficha), si ese cliente tiene pendiente: el modal arranca en «Revisando el cobro anterior» y reenvía solo lo guardado con su clave; el cajero no puede cobrar otro a ese cliente hasta que se resuelva (200/201, o 409 + «Ver cuenta»). Con pendientes de otros clientes no pasa nada. Otro cobro después de un hecho: modal nuevo, clave nueva.
6. Pie del hecho: «Enviar comprobante por WhatsApp» secundario, «Cerrar» primario (Enter y Esc cierran). RN-15: en estos paneles una lectura del lector se ignora con sonido de error (el guardián de ráfaga ya existe en ModalCobroCC).
7. Condición de cierre: con la pantalla mandando la clave, la API la exige. **Retirar el camino «sin clave» del backend queda fuera** (cambia Go de riesgo alto): se anota en `FRONTEND-PENDIENTE.md` y en el cierre como corrección pendiente aparte, igual que `frase_backup` en T-PC6-14. La pantalla manda siempre la clave.

## Pruebas
- Vitest: `cobroCuentaPendiente` (guardar/leer/borrar, ilegible, sin PIN en el JSON guardado, clasificación de errores, transiciones), `clientesApi` (cuerpo con `clave_solicitud`, 200 vs 201, clave inválida), paneles.
- e2e (`cobro-cuenta-clave.spec.ts`, backend falso de `make test-e2e`): CP-29 y CP-47 con **doble toque en «Cobrar»** → un solo `POST`/un solo pago; respuesta cortada → cerrar → reabrir → «Revisando» → un solo pago; igual **recargando la pantalla**; 200 «ya estaba registrado»; 409 con «Ver cuenta» sin «Reintentar»; PIN malo en reintento (Cajero + medio digital) vuelve a incierto; el PIN no queda en `localStorage`; ficha y caja ambos. Actualizar las specs que hoy cobran (`caja-clientes.spec.ts`, `cobro-fiado-diseno.spec.ts`, etc.) si cambian textos del resumen.
- Comparación lado a lado (rol disenador) de los 8 estados contra los dibujos de `almacen/`.
- `make test-frontend` por tanda; `make test`, `make lint` y e2e de `specs_afectadas.py` al cierre.

## Revisores
alcance, caja, pagos, seguridad (clave y datos en `localStorage`), pruebas (mutaciones: no guardar antes de enviar, reenviar con otra clave, borrar en incierto), disenador. Dinero si toca importes en pantalla.

## Fuera de alcance
QR/Point en vivo para `Alt+W`; clave en otras rutas; teclas nuevas (no hay); retirar el «sin clave» del backend.
