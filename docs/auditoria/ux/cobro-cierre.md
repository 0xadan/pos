# UX — Cobrar, facturar, devolver y cerrar la caja

Evaluación de la aplicación andando (no del lienzo), con el Dueño operando. La recorrí con teclado y con mouse en 1920×1080 y repetí las pantallas clave en 1366×768. Todo con adaptadores falsos, en una copia propia fuera del repositorio (puerto 7411). Las capturas están en `capturas/cobro-cierre/`. Criterios: `CRITERIOS_UX.md` (10 heurísticas, gravedad 0–4), más la crítica de `impeccable` (carga mental) y las `web-design-guidelines`.

## Veredicto

- **¿Tosca? No en lo que se hace cien veces por día.** Efectivo justo son 2 teclas, con vuelto 3, y la venta siguiente arranca en el acto. Lo tosco está en los bordes: el cobro mixto con `Enter`, la devolución de una parte (solo con mouse) y el `Esc` que cancela sin preguntar.
- **¿Redundante? Sí, con los importes.** En las esperas el mismo monto sale 3 veces; en el cobro de una deuda, 7; en el mixto llegan a verse dos «Falta» distintos a la vez. No sobran pasos: sobran números repetidos.
- **¿Estorba a la vista? En tres lugares:** la ventana de cobro cambia de alto, de ancho y de lugar según el medio (el título y la ✕ saltan); los avisos amarillos se apilan arriba, lejos del campo que falla; y después de cobrar con un medio digital el resumen muestra cuatro datos donde alcanza con uno.
- **Lo más serio no es visual:** después de un cobro mixto o de un fiado, la caja dice «Vuelto $0» o «Venta cobrada» sin nombrar los otros medios ni al cliente. El cajero no tiene cómo comprobar de un vistazo qué acaba de registrar.
- **Los mensajes de falla son lo mejor del área** (QR vencido, Point que rechaza, Mercado Pago que no responde, impresora caída): dicen qué pasó, que no se cobró nada y qué hacer. Eso no hay que tocarlo.

## Recorrido por tarea

Cuento teclas desde el ticket ya cargado. «Ventana» = cambio de ventana o de contenido entero.

### 1. Efectivo, justo y con vuelto

```mermaid
flowchart LR
  A[Ticket] -- Espacio --> B[Cobrar el ticket · Efectivo]
  B -- Enter --> C[Caja: Venta N cobrada · Vuelto]
  B -- importe o billetes + Enter --> C
  C -- escanear --> A
```

- Justo: 2 teclas, 1 ventana. Con vuelto: 2 teclas + el importe. La ventana abre y cierra en unos 40 ms; el foco vuelve solo al código.
- Problemas (menores): al lado de «Recibió» hay un «Agregar» y un «Borrar» que en una venta de un solo medio no se usan (`01-cobro-efectivo-vacio.png`); pagando justo, el resumen muestra un «Vuelto $0» enorme, el número más grande de la pantalla para decir «nada» (`03-despues-de-cobrar-vuelto.png` muestra el caso bueno).

### 2. QR

```mermaid
flowchart LR
  A[Cobro] -- Alt+3 --> B[QR elegido]
  B -- Enter --> C[Esperando el pago]
  C -- paga --> D[Caja: venta cobrada]
  C -- vence --> E[Venció sin pago · Cobrar de nuevo / otro medio]
  C -- no responde --> F[No sabemos si pagó · Ya pagó: cargar a mano]
  C -- Esc o Cancelar --> G[Ticket, sin cobro]
```

- 3 teclas y esperar. Aprobó sola en 5 a 10 s y la ventana se cerró.
- **Redundante:** en la espera el importe está 3 veces (franja, «Le aparece $6.700 en el celular», pie «Esperando $6.700») y «QR» 4 veces (título, franja, cuenta, frase). `06-qr-esperando.png`.
- **Tosco:** `Esc` en la espera cancela el cobro y cierra toda la ventana con una sola tecla, sin preguntar (`09-qr-tras-esc.png`). Si el cliente ya estaba pagando, el pago entra sin venta.
- Vencido y sin respuesta: bien resueltos (`07-qr-vencido.png`, `08-qr-sin-respuesta.png`).
- A mano (integración apagada): un `Enter` y queda anotado (`04-qr-a-mano.png`).
- El QR falso no tiene estado «rechazado»: no lo pude ver.

### 3. Tarjeta: Point con cuotas y a mano

```mermaid
flowchart LR
  A[Cobro] -- Alt+4 --> B[Tarjeta: Con el Point / A mano]
  B -- cuotas, recargo, Enter --> C[Pasá la tarjeta por el Point]
  C -- aprueba --> D[Caja]
  C -- rechaza --> E[Rechazó · Cobrar de nuevo / otro medio]
  B -- A mano: marca, últimos 4, Enter --> D
```

- Point: 3 teclas + cuotas. A mano: 2 teclas + marca.
- **Redundante:** las cuotas tienen un campo y además los botones 1/3/6 al lado, para el mismo dato (`10-tarjeta-cuotas-recargo.png`). Con recargo, la franja dice «Ticket $6.700 + recargo $670 → $7.370», el Monto sigue en 6.700 y abajo se repite «Recargo $670 · Total tarjeta $7.370»: tres números para una cuenta.
- **Estorba:** `Enter` sin marca pone «Ingresá la marca de la tarjeta.» en una franja amarilla arriba de todo, lejos del campo, y la ventana se corre (`14-tarjeta-a-mano-falta-marca.png`).
- **Confunde:** en «A mano» la cuenta que viene elegida es «Point Mercado Pago», no el posnet a mano (`61-1366-tarjeta-a-mano.png`); y la lista de terminales de «Con el Point» ofrece también «Posnet Payway (a mano)» (`13-elegir-terminal.png`). El texto «Se factura sola, a nombre del negocio dueño de esa terminal» es jerga.
- Rechazo del Point: muy bien (`12-point-rechazado.png`).

### 4. Transferencia

```mermaid
flowchart LR
  A[Cobro] -- Alt+2 --> B[Transferencia: alias]
  B -- Enter --> C[Todavía no llegó · Buscamos hasta las HH:MM]
  C -- aparece --> D[Encontramos 1 transferencia · Confirmar]
  D -- Enter --> E[Caja]
  C -- Ya pagó: cargar a mano --> E
  C -- F3 --> F[Ticket en espera, se atiende a otro]
```

- 4 teclas (la última confirma que la transferencia es de ese cliente: está bien que se pida).
- **Redundante:** el alias sale 3 veces antes y durante la espera (`16-transferencia-elegida.png`, `17-transferencia-esperando.png`); al encontrarla, el importe 3 veces (`18-transferencia-encontrada.png`).
- Bien: «Buscamos hasta las 16:24», «Atender a otro mientras llega (F3)».

### 5. Fiado

- Con cliente: `Espacio`, `Alt+5`, `Enter`. Sin cliente: `W`, buscar, `Enter` y vuelve sola al cobro (no apila ventanas).
- **Redundante:** sin cliente, lo mismo se dice 3 veces: «¿A la cuenta de quién va?», el botón «Falta el cliente» y, al apretar `Enter`, una franja «Elegí un cliente para fiar (W).» (`19-fiado-sin-cliente.png`).
- **Serio:** después de fiar, la caja dice «Venta 12 cobrada · $6.700». No se cobró: se anotó. No dice a quién (`21-despues-de-fiar.png`).
- Bien: «Debe hoy / Esta compra / Queda en la cuenta» y el límite (`20-fiado-con-cliente.png`).

### 6. Mixto de dos y de tres medios

```mermaid
flowchart LR
  A[Efectivo: escribe 2.000] -- Enter --> B[Aviso amarillo: Faltan $4.700, tocá otro medio]
  A -- Agregar o tocar otro medio --> C[Falta cobrar $4.700 · Efectivo $2.000 anotado]
  C -- medio 2, monto, Agregar --> D[Falta cobrar $2.700]
  D -- medio 3, Enter --> E[Espera o caja]
```

- Dos medios: unas 6 acciones. Tres: unas 10.
- **Tosco:** con efectivo parcial, `Enter` no anota la parte: muestra un aviso con cara de error y no pasa nada más (`22-mixto-enter-efectivo-parcial.png`). La parte se anota al tocar otro medio o «Agregar».
- **Redundante y confuso (el peor estado de la ventana):** franja «Falta cobrar $4.700», recuadro grande «Falta $2.700» y botón apagado «Falta $2.700». Dos «falta» con dos importes distintos (`23-mixto-dos-falta.png`). El segundo es «lo que faltaría si anoto este».
- **Error de rótulo:** con tres medios, mirando el panel de Tarjeta, el botón principal dice «Cobrar $2.000 con QR» (`24-mixto-tres-medios-boton.png`).
- **Serio:** el resumen final de una venta Efectivo + QR + Tarjeta dice «Vuelto $0 · Total $6.700 · pagó $2.000 en efectivo», sin QR, tarjeta ni factura (`26-despues-de-cobrar-mixto.png`).
- **Serio:** `Esc` con una parte ya anotada la descarta sin avisar.
- Bien: los pagos anotados como fichas con ✕, y «Efectivo $2.000 y Tarjeta $2.700 ya anotados» en la espera (`25-mixto-espera-qr.png`).

### 7. Factura con DNI o CUIT, venta grande, factura en efectivo

- `C` en la caja marca «Con factura»; en el cobro, «Identificar cliente» cambia el contenido por DNI / CUIT / CUIL (1 ventana más, 3 campos).
- **Redundante:** con factura pedida se lee «Con factura: Factura C por $6.700», la casilla «Hacer factura por esta venta» tildada y atrás «Con factura» (`27-factura-pedida.png`).
- **Confunde:** cargado el DNI dice «Cliente: DNI 28…» pero el botón sigue diciendo «Identificar cliente», y la nota avisa que «una vez cargado no se cambia» (`29-cobro-con-dni.png`). El mismo botón es un botón con borde en unos estados y un enlace en otros (`24-…`).
- Venta grande: al elegir un medio digital salta sola a los datos del cliente con «Esta venta pasa el tope…». `Enter` vacío suma una segunda franja que dice lo mismo (`30-venta-grande-sin-doc.png`).
- Documento mal: mensaje claro al lado del campo (`28-receptor-dni-mal.png`).

### 8. Después de cobrar

- Efectivo: «Venta N cobrada · Vuelto · Total · pagó · hora», dos botones. Se puede escanear en el acto. Bien.
- Digital: «Pago anotado a mano · $6.700 · cuenta · hora · no hay vuelto» y debajo tres renglones «Pago / Factura C / Ticket» (`15-despues-de-cobrar-digital.png`, `32-despues-factura-saliendo.png`). **Redundante:** «anotado a mano» 2 veces; «Ticket: No se imprime» junto al botón «Reimprimir el ticket». **Inconsistente:** el número grande es el vuelto en efectivo y el total en digital.
- **Falta:** efectivo con factura y DNI muestra solo «Vuelto $0»: ni una palabra de la factura (`31-despues-efectivo-con-factura.png`). El renglón «Factura C · Saliendo…» existe solo en el resumen digital.

### 9. Reimprimir, ventas del día, comprobantes

- `Alt+P`: 1 tecla, aviso «Reimprimiendo ticket Nº 14». `Alt+T`: lista con filtros y detalle al lado (`33-ventas-detalle.png`, `66-1366-ventas.png`). Bien.
- Menor: «Ver ventas» y «Devolver una venta» del menú «Más» abren exactamente lo mismo (`40-menu-mas.png`).

### 10. Devoluciones, seña y envase

```mermaid
flowchart LR
  A[Alt+T Ventas] -- elegir venta --> B[Deshacer esta venta…]
  B --> C{¿Qué pasó?}
  C -- devuelve productos --> D[Cantidades + motivo] --> F[Ventas: Devolución registrada]
  C -- anular toda --> E[Motivo] --> F
  C -- corregir factura --> G[Nota de crédito: todo o una parte] --> F
```

- Anular: 6 acciones, 3 ventanas. Una parte: 8 o más.
- **Tosco:** en la devolución de una parte, los botones − y + solo andan con el mouse (flechas y `+` no hacen nada) (`36-devolucion-parcial.png`).
- **Redundante:** «Se devuelve $2.500», «Devolvele en efectivo $2.500» y «Devolver $2.500».
- **Inconsistente:** el motivo es texto libre al anular y tres opciones al devolver una parte (`35-anular-venta.png`).
- **Estorba:** con factura, al terminar se apilan dos franjas verdes que empujan la lista; el detalle usa «Remanente $0» y «Entregada: —» (`37-anulada-con-nota-credito.png`).
- Seña o envase: 2 pestañas, 3 campos, `Enter` (`38-envase-devolver.png`). El «Envase devuelto: $500.» sale en amarillo de advertencia con «Cerrar»: un éxito con cara de problema (`39-envase-devuelto-aviso.png`).
- Con un Cajero, «Anular una venta pide el PIN del Dueño» sale dicho antes, en la misma ventana (`55-cajero-anular-pide-pin.png`). Bien.

### 11. Cobrar una deuda

- `Alt+W`, escribir el nombre, `Enter`, importe, `Enter`, `Enter` («Listo»): 5 teclas más el nombre, 2 ventanas.
- **Redundante:** cobrando todo, el importe aparece 7 veces: «Cuánto paga», «Todo: $13.500», Debía, Se paga, Debe ahora, Paga y el botón (`41-deuda-cobrar.png`, `65-1366-deuda.png`). Con un solo cargo, la tabla y el resumen dicen lo mismo.
- **Inconsistente con el cobro del ticket:** medios sin ícono, cuenta en un desplegable, «Imprimir el comprobante» tildado (en el ticket viene sin tildar), «Vuelto $0» antes de escribir nada.
- **Paso de más:** ventana «Cobro registrado» que hay que cerrar (`42-deuda-cobro-registrado.png`). `Enter` la cierra, pero la venta común no la tiene.
- La lista de deudores no se recorre con flechas: hay que escribir o usar el mouse.
- Bien: «Debe $7.600; al entrar el pago va a deber $0» en la espera (`43-deuda-qr-esperando.png`) y «Queda a favor $6.500» (`44-deuda-paga-de-mas.png`).

### 12. Cierre X y Cierre Z

```mermaid
flowchart LR
  A[Z] --> B[Paso 1: contar billetes o solo el total]
  B -- Enter --> C[Paso 2: ventas, efectivo, Faltan/Sobran, para revisar, nota]
  C -- clic Cerrar el turno --> D[Turno cerrado · Listo]
  C -- Ver los tickets --> E[Tickets en espera] -- Esc --> F[Caja: el cierre se perdió]
```

- Con «Escribir solo el total»: `Z`, importe, `Enter`, clic, `Enter`. Billete por billete, `Enter` baja de fila (5 `Enter` de más si se cuentan solo los billetes grandes; el botón «Seguir» lo evita).
- **Tosco:** «Ver los tickets» cierra el Z; al salir de los tickets se vuelve a la caja y hay que contar de nuevo (`50-cierre-z-ver-tickets.png`).
- **Estorba:** la franja roja de avisos del sistema ocupa tres renglones con un texto mal armado: «…el certificado de ARCA de Almacén con certificado por vencer vence en 29 días. Y 1 aviso más.» (`49-cierre-z-resumen.png`).
- Cierre X: no muestra cuánto efectivo debería haber, y los nombres de cuenta se cortan con «…» (`46-cierre-x.png`); en el Z también (`49-…`).
- Bien: arqueo ciego explicado en una línea, «Faltan $900» en rojo y con palabra, «Enter no cierra», nota opcional, pantalla final con lo que se imprimió y lo que falta (`52-turno-cerrado.png`). Los cobros recibidos no aparecieron en el resumen porque no había ninguno: no lo pude ver.

### 13. Fallas en medio del cobro

| Falla | Qué se ve | Juicio |
|---|---|---|
| Error del servidor | «Algo salió mal. Probá de nuevo.» dentro del cobro; nada se pierde; `Enter` reintenta (`53-error-servidor.png`) | Bien. No dice si se cobró o no. |
| Servidor caído | Con el cobro abierto no se entera hasta apretar `Enter`: «Sin conexión con el sistema.» (`57-sin-conexion-en-cobro.png`) | Aceptable. |
| Vuelve la conexión | El indicador de arriba se limpia, pero la franja roja «Sin conexión con el sistema.» queda en la caja hasta la próxima acción (`58-sin-conexion-aviso-viejo.png`: es de un instante antes de volver; el texto del recorrido lo confirma después) | Aviso viejo: gravedad 2. |
| Impresora caída | La venta se confirma igual; dos franjas «No se pudo imprimir el ticket Nº 18. Reintentando…» y «No se pudo abrir el cajón. Reintentando…» que quedan durante la venta siguiente (`56-impresora-caida.png`) | Bien el mensaje; son dos franjas por una sola causa. |
| PIN mal | «PIN incorrecto.» bajo el campo, el campo se vacía y sigue el foco (`54-pin-incorrecto.png`) | Bien. `Esc` vuelve al cobro sin perder nada. |

## Evaluación heurística

Gravedad: 0 no es problema · 1 cosmético · 2 menor · 3 mayor · 4 crítico.

| Ventana | Heurística | Problema | Grav. | Captura | Qué haría |
|---|---|---|---|---|---|
| Después de cobrar | 1 Estado visible | Mixto: solo nombra el efectivo; no dice QR, tarjeta ni factura | 3 | 26 | Un renglón por medio cobrado |
| Después de cobrar | 2 Lenguaje real | Fiado: «Venta cobrada», sin cliente | 3 | 21 | «Anotado en la cuenta de María Gómez» |
| Después de cobrar | 1 Estado visible | Efectivo con factura: no se ve la factura | 2 | 31 | El mismo renglón «Factura C» del resumen digital |
| Después de cobrar | 8 Minimalismo / 4 Consistencia | Digital: «anotado a mano» 2 veces, «No se imprime» + «Reimprimir»; el número grande cambia de sentido | 2 | 15 | Sacar los renglones Pago y Ticket |
| Cobro mixto | 8 Minimalismo | Dos «Falta» con importes distintos y el mismo tres veces | 3 | 23 | Dejar solo el de la franja |
| Cobro mixto | 5 Prevención / 3 Control | `Esc` descarta una parte anotada sin avisar | 3 | — | Preguntar solo si hay partes anotadas |
| Cobro mixto | 7 Eficiencia | `Enter` con efectivo parcial no anota: avisa | 2 | 22 | Que `Enter` anote la parte |
| Cobro mixto | 4 Consistencia | Botón «Cobrar $2.000 con QR» mirando Tarjeta | 2 | 24 | Rótulo según lo que va a pasar ahora |
| Esperas | 5 Prevención | `Esc` cancela el cobro con una tecla | 3 | 09 | Primer `Esc` avisa; segundo cancela |
| Esperas | 8 Minimalismo | Importe 3 veces, «QR» 4 | 2 | 06 | Sacar «Esperando $…» del pie y el subtítulo |
| Cobro (todos los medios) | 4 Consistencia | La ventana cambia de alto, ancho y lugar; el foco cae en un lugar distinto por medio | 2 | 01, 10, 13, 28 | Alto fijo y arriba fijo |
| Cobro (todos) | 9 Recuperarse de errores | Avisos amarillos arriba, lejos del campo; se apilan dos iguales | 2 | 14, 19, 30 | Error al lado del campo; uno solo |
| Tarjeta | 8 Minimalismo | Cuotas: campo + botones; recargo en tres números | 2 | 10 | Solo los botones cuando hay tabla |
| Tarjeta a mano | 5 Prevención | Viene elegida la cuenta del Point | 2 | 61 | Proponer la última terminal a mano usada |
| Factura | 4 Consistencia | «Identificar cliente» con cliente cargado; botón o enlace según el estado | 1 | 29, 24 | «Cliente: DNI …» sin botón |
| Factura | 8 Minimalismo | «Con factura» + casilla tildada | 1 | 27 | Dejar la casilla |
| Deuda | 8 Minimalismo | El importe 7 veces | 2 | 41 | Sacar «Paga» y «Debe ahora» cuando hay un solo cargo |
| Deuda | 4 Consistencia | Distinta del cobro del ticket (imprimir tildado, medios, cuenta) | 2 | 41 | Igualar el valor de «Imprimir» |
| Deuda | 7 Eficiencia | Lista de deudores sin flechas; ventana final de más | 2 | 42 | Flechas en la lista |
| Devolución | 7 Eficiencia | − y + solo con mouse | 2 | 36 | `+` y `−` del teclado en la fila elegida |
| Devolución | 8 Minimalismo / 2 Lenguaje | Importe 3 veces; «Remanente», «Entregada: —» | 2 | 36, 37 | Sacar «Se devuelve»; «Queda por devolver» |
| Seña / envase | 1 Estado visible | Éxito pintado de advertencia | 1 | 39 | Aviso verde que se va solo |
| Cierre Z | 3 Control | «Ver los tickets» pierde el conteo | 3 | 50 | Volver al paso 2 al cerrar los tickets |
| Cierre Z | 8 Minimalismo | Franja de avisos larga y mal redactada | 2 | 49 | «3 avisos del sistema · Ver» |
| Cierre X y Z | 1 Estado visible | Cuentas cortadas con «…»; el X no dice el efectivo esperado | 2 | 46, 49 | Achicar la columna «N ventas» |
| Caja | 1 Estado visible | «Sin conexión» queda cuando ya volvió | 2 | 58 | Borrarla al reconectar |
| Caja | 8 Minimalismo | Impresora caída: dos franjas por una causa | 1 | 56 | Una sola: «No se pudo imprimir ni abrir el cajón» |

Carga mental (lista de 8 puntos de `impeccable`): el cobro simple falla 0–1 (baja); el cobro mixto falla 3 (foco único, jerarquía, una cosa por vez: moderada); el cobro de deuda falla 2.

`web-design-guidelines`, lo que se nota usando la pantalla: errores lejos del campo y sin llevar el foco (tarjeta a mano, fiado); acciones que cancelan sin confirmación ni deshacer (`Esc` en espera y con partes anotadas); controles sin alternativa de teclado (− y + de la devolución, lista de deudores). Los puntos suspensivos, los números tabulares y los rótulos específicos de los botones («Anotar en su cuenta», «Cobrar con QR») cumplen.

## Qué sacaría, qué juntaría, qué movería

Ordenado por lo que más alivia con el cambio más chico. Ninguno es un rediseño.

| # | Dónde | Antes → después | Esf. | Riesgo |
|---|---|---|---|---|
| 1 | `frontend/src/lib/ultimaVenta.ts:33-49` y `components/caja/CajaTicket.svelte:168-178` | Mixto dice «Vuelto $0 · pagó $2.000 en efectivo» → agrega «+ QR $2.000 + Tarjeta $2.700»; fiado dice «cobrada» → «Anotado en la cuenta de <cliente>» | S | Bajo (solo texto; hay pruebas del texto) |
| 2 | `components/cobro/MarcoEspera.svelte:93-95` | Pie «Cancelar el cobro · Esperando $6.700» → solo «Cancelar el cobro» | S | Bajo |
| 3 | `components/ModalCobro.svelte:1218-1219` y el recuadro «Falta» del medio | Franja «Falta cobrar $4.700» + recuadro «Falta $2.700» + botón «Falta $2.700» → queda la franja; el botón dice «Agregar $2.000 con QR» | S | Bajo |
| 4 | `components/EsperaQR.svelte:73` (y las otras dos esperas) | `Esc` cancela el cobro → el primer `Esc` muestra «¿Cancelar el cobro? Esc otra vez»; el botón rojo sigue cancelando directo | S | Medio (teclado de caja, e2e) |
| 5 | `components/ModalCobro.svelte` (cierre con partes anotadas) | `Esc` descarta «Efectivo $2.000» en silencio → pregunta solo si hay partes anotadas | S | Medio |
| 6 | `components/ModalCobro.svelte:988-992` | `Enter` con efectivo parcial muestra «Faltan $4.700: tocá otro medio» → anota la parte y deja «Elegí con qué paga los $4.700 que faltan» (lo que hoy hace «Agregar») | S | Medio |
| 7 | `components/ModalCobro.svelte:1223-1226` | Botón «Cobrar $2.000 con QR» mirando Tarjeta → rótulo del medio que se pide primero, o «Cobrar» a secas | S | Bajo |
| 8 | `components/caja/DespuesDeCobrarDigital.svelte:95-96, 103-105` | Renglones «Pago: Anotado a mano» y «Ticket: No se imprime» → queda solo «Factura C», que es lo único que cambia | S | Bajo |
| 9 | `components/caja/CajaTicket.svelte:168-178` | Efectivo con factura no la muestra → mismo renglón «Factura C · Saliendo… / lista» | M | Bajo |
| 10 | `components/ModalDeclaracion.svelte:633` | «Ver los tickets» cierra el Z → al cerrar los tickets vuelve al paso 2 con lo contado | M | Medio |
| 11 | `lib/cobro.ts:366` y `components/cobro/PanelTarjeta.svelte` | «Ingresá la marca» en franja arriba → debajo del campo Marca, con el foco ahí | S | Bajo |
| 12 | `lib/cobro.ts:634` y `components/ModalCobro.svelte:1220` | Fiado sin cliente dicho 3 veces → queda la pregunta con su botón; `Enter` abre el buscador | S | Bajo |
| 13 | `components/cobro/PanelTarjeta.svelte:134` | Cuotas: campo + botones 1/3/6 → con tabla de recargos, solo los botones | S | Bajo |
| 14 | `components/ModalCobroCC.svelte:115` | «Imprimir el comprobante» tildado → igual que el cobro del ticket (o al revés, pero iguales) | S | Bajo: decidir cuál |
| 15 | `components/cobrocc/TablaQueSePaga.svelte:62` | Con un solo cargo, tabla + «Debe ahora / Paga / Va a deber» → solo la tabla con «Queda» | S | Bajo |
| 16 | `components/ModalDevolucion.svelte:394-396` | − y + solo mouse → `+` y `−` del teclado sobre la fila elegida, flechas para cambiar de fila | M | Bajo |
| 17 | `components/ModalDevolucion.svelte:541` | «Se devuelve $2.500» + «Devolvele en efectivo $2.500» + botón → sacar el primero | S | Bajo |
| 18 | `views/CajaPC.svelte:755` | «Sin conexión con el sistema.» queda al volver → se borra cuando el indicador pasa a conectado | S | Bajo |
| 19 | `components/cobro/CobroReceptor.svelte:32` y `lib/fiscalCobro.ts:146` | Dos franjas («pasa el tope» + «Pedí DNI…») → la segunda va debajo del campo Número | S | Bajo |
| 20 | `components/ModalCobro.svelte:1529` | Con cliente cargado, botón «Identificar cliente» → solo «Cliente: DNI 28…» | S | Bajo |
| 21 | `components/caja/CajaAccionesTicket.svelte:98` | «Ver ventas» y «Devolver una venta» → una sola entrada: «Ventas y devoluciones» | S | Bajo |
| 22 | `components/ModalCobro.svelte` (contenedor) | La ventana salta de alto y de lugar → alto mínimo fijo y borde de arriba fijo en todos los estados | M | Medio (1366×768 tiene poco alto) |
| 23 | `components/ModalDeclaracion.svelte` (tabla de medios) | «Transferencia · Banco Nación (a …» → la columna «N ventas» más angosta; el nombre entero | S | Bajo |

## Qué está bien y no tocaría

- Efectivo: `Espacio` + `Enter`, billetes con un clic, vuelto en grande, foco de vuelta en el código. Está al mínimo.
- Los textos de falla de las esperas: «El QR venció sin pago. No se cobró nada…», «El Point rechazó la tarjeta…», «Mercado Pago no responde. No sabemos si pagó. Miralo en el celular del cliente antes de seguir.»
- La transferencia: «Buscamos hasta las HH:MM», «Atender a otro mientras llega (F3)», y que confirmar la encontrada sea un paso aparte.
- `W` dentro del cobro: cambia el contenido y vuelve, sin apilar ventanas.
- Fiado con cliente: «Debe hoy / Esta compra / Queda en la cuenta» y el límite.
- Los pagos anotados como fichas con ✕ en el mixto.
- Cierre Z: arqueo ciego, diferencia con palabra y color, «Enter no cierra», pantalla final.
- PIN: una vez por sesión del Dueño; al Cajero se le avisa antes; «PIN incorrecto» no pierde nada.
- Ventas (`Alt+T`): lista y detalle juntos, entra bien en 1366×768.
- Todas las ventanas del área entran en 1366×768 sin cortar botones (`60-…` a `67-…`).

## Sobre las auditorías de código

De `docs/auditoria/frontend/redundancia-interfaz.md` y `consistencia-interfaz.md`:

- **Confirmo viendo la pantalla:** FUX-18 (importe 3 veces en las esperas), FUX-19 («Ver ventas» y «Devolver una venta» iguales), FUX-23 (importe 3 veces en la devolución), FUX-12 (pedir factura en dos lugares con dos textos), «Marca» y «Últimos 4» siempre visibles en tarjeta a mano, los nombres del cierre («Cerrar el turno», «Cierre Z»). Del recorrido anterior (`recorrido-flujos.md`) confirmo también la lista de deudores sin flechas, el `Esc` que cancela la espera y el resumen del mixto y del fiado.
- **No molesta en la práctica:** que haya «Contar la caja», «Cómo va el turno» y «Cerrar el turno» en el menú (FUX-15: son tres momentos distintos y se entienden); «Volver» / «Cerrar» / «Cancelar» en los pies (en esta área no confunden); el PIN armado a mano en la devolución (se ve igual que los demás).
- **No coincido:** el resumen dice que en el cobro «el total se ve una vez». Con un solo medio, sí. En el mixto, con recargo de tarjeta y en la deuda, no (ver tareas 3, 6 y 11).
- **Nuevo, que el código solo no muestra:** el resumen después de un mixto y de un fiado; los dos «Falta»; el botón con el medio equivocado; `Esc` que descarta partes; «Ver los tickets» que pierde el conteo; el aviso de conexión que queda viejo; la ventana que salta.

## Qué no pude recorrer

- QR «rechazado»: el falso solo aprueba, vence o no responde.
- Cobros recibidos dentro del Cierre Z y lotes de tarjeta a mano: no había ninguno cargado.
- Cobrar una deuda con saldo a favor ya existente (vi cómo se genera el saldo, no cómo se usa después) y con tarjeta.
- Pagar de más una deuda: el código pide confirmar otra vez (`ModalCobroCC.svelte:976`); en pantalla vi «Queda a favor $6.500» pero no comprobé si el segundo `Enter` es obligatorio. Sospecha sin comprobar.
- Si `Enter` reintenta en «El QR venció»: sin comprobar.
- Impresión real, cajón real y ARCA real: nunca. Tras reiniciar mi servidor, el ARCA falso perdió la memoria y dejó facturas «En trámite» y una nota de crédito «Rechazada»: es de la prueba, no del producto.
- La captura `58` es del instante anterior a que volviera la conexión; que la franja queda después lo leí en el texto de la pantalla, no en una imagen.
- Rol Cajero: solo el pedido de PIN (el encargo es con el Dueño). Android: afuera.
