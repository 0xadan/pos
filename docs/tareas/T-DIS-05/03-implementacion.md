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
