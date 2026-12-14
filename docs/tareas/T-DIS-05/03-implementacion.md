# T-DIS-05 — Implementación

## Tanda 0 — `POST /api/caja/ticket/items/{id}/sumar` (1.2)

Hecho según la decisión 10 del Dueño (cambia el plan): el «+» es igual que escanear de nuevo.

- `dominio/ticket.go`: `Venta.ItemSumable(itemID)` valida (venta EnCurso, línea existente y > 0, solo `PRODUCTO`; pesable, genérico, ajuste, seña y envase se rechazan con `DatosInvalidos` rioplatense). No suma: la suma la hace `AgregarProducto` con multiplicador 1, así que el agrupado no se duplica.
- `servicio/ticket.go`: `SumarItem` (mismas guardas que `SuprimirItem`: turno, `ticketEditable` → `cobro_en_curso`, dispositivo), vuelve a leer el producto del catálogo y llama a `AgregarProducto(prod, 1, agruparEscaneos)`. Sin auditoría.
- HTTP: `sumarItem` + ruta `POST /api/caja/ticket/items/{id}/sumar` (respuesta `respuestaVenta`).
- Frontend: `sumarItem(itemId)` en `lib/ticket.ts` + test Vitest.

Desvíos del plan:
- Ya no hay `SumarUnidad` ni suma «al precio de la línea»: se suma al precio de hoy; si cambió o hay oferta/ajuste, nace una línea nueva (como un re-escaneo). Una línea con oferta o ajuste ya no se rechaza.
- Nuevo método de puerto `BuscarActivoPackPorID(id, unidadesPorPack)` (pos `Catalogo`, catálogo `servicio`/repo sqlite, falso): para re-escanear un pack hace falta su precio de pack, y `BuscarActivoPorID` solo da la forma suelta. Sin tablas ni migraciones: toma el primer código de pack del producto con esas unidades y precio de pack. Un «pack sin precio» se guarda como unidades sueltas, así que su «+» suma 1 unidad.
- Producto dado de baja o ya no NORMAL: «Ese producto ya no se puede sumar: escanealo de nuevo.»
- Las pruebas se escribieron junto con el código (no antes).

Pruebas: `dominio/sumar_item_test.go`, `servicio/sumar_item_test.go` (común, pack, precio cambiado, pesable, sin turno, inexistente, cobro abierto, sin auditoría), `adaptadores/http/ticket_test.go` (contrato, códigos, método, sesión), `frontend/src/lib/ticket.test.ts`.

## Tanda 1 — ayudas de specs (sin cambio visible)
- `frontend/e2e/ayudas.ts`: `TITULO_COBRO` («Cobrar venta»), `elegirMedio(page, medio)` (tecla 1–5 de hoy), `elegirCuenta(panel, id)` (`selectOption` de «Cuenta de cobro») y `elegirClienteCC(modal, id)` (`selectOption` de «Cliente»).
- 31 specs pasan a usarlas, sin cambiar lo que verifican (reemplazo mecánico; `Alt+1` de `caja-diseno` no se toca porque no elige medio).
- No se hicieron (quedan para la tanda que cambie el texto, con cambio puntual): `TXT_CODIGO_INEXISTENTE`, `BOTON_CREAR_PRODUCTO`, `BOTON_BUSCAR`, `cantidadLinea`, botones de espera. Hoy se repiten poco o con textos distintos por spec; en la tanda 3 y 5 se centralizan junto con el cambio.
- `selectOption` de `cc-medio`/`cc-cuenta`, `caracterizacion-cobro-errores` (campos por tramo) y el selector de terminal quedan como están (la tanda 5/6 los toca con su propio cambio).
- Verificación: `make lint` verde; `make test-e2e` con las 31 specs: 262 pruebas en verde (15,7 min).

## Tanda 2 — caja: ticket (2026-12-13)

Archivos: `components/caja/CajaTicket.svelte`, `lib/lineaTicket.ts` (+ Vitest), `stores/ticket.svelte.ts` (`seleccionManual`, `sumarItem`), `views/CajaPC.svelte`, `components/PanelGenericos.svelte`. `config/atajos.json` y backend sin cambios. Capturas lado a lado en `pos-rediseno/t-dis-05/t2/` (`lado-Main.png`, `lado-Caja1920.png`).

Resueltas: 1.1 (✕ solo en la seleccionada, con `Supr` visible con Alt), 1.2 (botón `+`, `item-sumar`, ≥ 44 px, `tabindex=-1` y sin robar foco; solo en productos y packs), 1.3 (arriba→abajo, scroll al último), 1.4 («3×» solo si > 1), 1.5 (columna de 2,25 em), 1.6 y 1.7 («$1.100 c/u», «0,250 kg × $12.000/kg», «Importe libre», «Pack de 6»), 1.8 (sin «Último»; amarillo #FFF1C2 y negrita), 1.9 (sin selección a la vista hasta tocar o ↑/↓; Supr sin selección actúa sobre el último, como antes), 1.10 (una sola fila de encabezado), 1.13 (ya sin doble borde en el ticket), 1.19 (código «101» y una línea «$12.000/kg · $1.200/100 g»), 2.2/2.3 (panel de 24,5 em / 30 em: sin superposición a 1366; a 1920 «Fiambres»… ya no pisa el código).

Quedan:
- La columna de la ✕ es de 6 em (no 2,75 em) para que quepan `+` y ✕: el importe queda ~3 em más a la izquierda que en el lienzo.
- 1.12 (placeholder), 1.11 («Total»), 1.14–1.17, 1.13 del campo Código, avisos, menús, «Cobrar»: tandas 3+. En la captura se ven distintos por eso.
- 2.1 (escala): ya era 16/20 px; sin cambios.
- Pesables: se deja sin efecto la decisión 2 de T-DIS-02 (nombre y kg a 30 px) porque el lienzo los dibuja como filas normales con el detalle «0,250 kg × $/kg» (relevamiento 1.5). **El Dueño debería confirmarlo.**
- «Pack de 6» no se vio en la captura (el escaneo del EAN de pack no entró en el ejemplo); está cubierto por Vitest.

Specs ajustadas por el cambio de texto/estructura: `caja-diseno-ticket` (nuevos casos y reemplazo del de 30 px), `caja-ticket` («4×», sin «x1», último no seleccionado), `caja-pesables` («2×», «101» sin «PLU», «$/100 g» sin espacios, Supr sobre el último), `caja-busqueda` y `caja-modos` («3×»/«4×»; en `caja-modos` el toque en la fila se despacha con `dispatchEvent` porque la primera fila queda bajo el desplegable de búsqueda hasta la tanda 3).

### Tanda 2, segunda pasada (pedido del coordinador)
- Barra verde con «Total» visible; el nombre accesible sigue siendo «Cobrar $X» (`aria-label`).
- Columna de acciones de 2,75 em: en las filas no seleccionadas el importe queda donde lo pone el lienzo; solo en la fila seleccionada con `+` la última columna pasa a `auto` y el importe se corre.
- Encabezado como el lienzo (misma grilla de columnas; «CANT.» y «N ARTÍCULOS · kg» seguidos). El lienzo los pisa («CANT9»); acá quedan juntos sin pisarse.
- Panel: tarjeta del pesable con código «101» a la derecha y una línea «$12.000/kg · $1.200/100 g». Capturas nuevas en `pos-rediseno/t-dis-05/t2/`.
- Quedan: a 1920 el nombre «Verdulería» queda justo contra su código «04» (el panel de la app es un poco más angosto por el padding); y el nombre de pesables en dos renglones a 1920 («Jamón cocido»). Pesables a 30 px: se dejan como están a pedido del coordinador, pendiente de consulta al Dueño (el kg se ve en el detalle y el nombre sigue normal; ver arriba).
