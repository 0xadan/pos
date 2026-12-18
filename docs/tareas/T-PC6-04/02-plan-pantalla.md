# Plan de pantalla — T-PC6-04 «Stock opcional» (modo frontend)

Rama `tarea/T-PC6-04-pantalla`. Zona `pantalla-stock`. Contrato de la API: `02-plan.md` («Contrato de la API»); no cambia (sin backend nuevo). Diseño aprobado (Dueño, 2026-12-16): 24 artboards en `../pos-rediseno/bocetos/T-PC6-04/` (tabla y decisiones en `diseno.md`); se comparan contra el dibujo del mismo nombre en `../pos-rediseno/almacen/project/` si existe (ADR 0076) y, si no, contra el boceto con `docs/diseno/GUIA-ALMACEN.md`.

## Alcance (siete puntos)
1. **Caja, búsqueda:** `Alt+S` / botón «Stock» (44 px) en el pie de resultados, solo si el elegido tiene `controla_stock_efectivo`; al apretarlo, insignia neutra «Stock 12 unidades» / «Stock 3,250 kg» (negativo con «−», sin alarma roja) en el elegido hasta cerrar la búsqueda. Sin control: igual que hoy. El consultor (`V`) no muestra stock. Con el control global apagado el backend no manda `controla_stock_efectivo`: no aparece nada.
2. **Ayuda `H` y teclado:** `stock_articulo` pasa a habilitada («Stock»), sin «PC-6»/«Desde PC-6»; se ajustan las pruebas que hoy la esperan deshabilitada (`ayudaColumnas`, `teclado/mapa`, `teclado/caja`, `facturaC`, `teclado.test`). `config/atajos.json` ya la trae.
3. **Ficha de producto (`FormProducto`):** una fila antes de «Códigos»: casilla «Controlar stock» (solo Dueño verificado; se guarda con «Guardar» como `controla_stock` en `POST`/`PUT`), «Stock 12 unidades» y botón «Ajustar stock» (solo Dueño verificado). Si controla por categoría: casilla sin marcar + «Lo controla la categoría.». Cajero y Dueño sin verificar: solo el stock, sin casilla ni botón; sin control, nada. Precio libre nunca muestra la fila. Control global apagado: no se ve.
4. **Modal «Ajustar stock»** (860×600, teclado numérico; pesable en gramos como `MermaBajaPesable`): «Stock actual», «Stock nuevo» (≥ 0), «Motivo» (tope 200); principal «Ajustar a 24 unidades», apagada hasta escribir el stock. `POST /api/productos/{id}/stock/ajuste` con `clave_solicitud` UUID y `stock_anterior_milesimas`; errores de stock y motivo bajo su campo; el resto (`padre_inactivo`, `stock_no_controlado`, `solicitud_repetida`, `no_existe`, 403) en aviso rojo; `stock_cambio` (409) relee el producto, muestra el stock nuevo, no reintenta solo y usa clave nueva al apretar de nuevo. Doble clic = un solo pedido. Sin aviso de éxito: cierra y la ficha muestra el nuevo.
5. **Categorías:** columna «Stock» (Sí/No) y casilla «Controlar stock» (solo Dueño verificado) en alta y edición; botones del pie en una segunda línea.
6. **Configuración:** `stock_control_global` pasa de «Solo lectura» a «Se pueden cambiar» (casilla; «Guardar · PIN», PIN, «Guardado.»), aplica al instante (se refresca el estado que consume la caja sin reiniciar).
7. **Mapa de productos (Informes):** columna «Capital parado» solo en Inmovilizado y solo si alguna fila trae importe; «≈» si `capital_estimado`; «—» si `null`; importes en centavos enteros con el formateador existente; sin total.

## Cambios de la Parada 1 (Dueño delegado: CAMBIOS, 2026-12-18)
1. **Origen del estado global:** la pantalla lo lee de `stock_control_global` en `GET /api/configuracion` (ruta permitida al Cajero, ya existe; sin tocar el backend) y lo relee al guardar en Configuración. Lo usan ficha, categorías y mapa para esconder todo lo de stock. La caja no lo necesita: `controla_stock_efectivo` ya viene `false`. Si esa ruta no alcanzara, se bloquea con pregunta al Dueño, no se inventa una ruta.
2. **Global apagado con Dueño verificado:** prueba de que la ficha no tiene fila, Categorías no tiene columna «Stock» ni casilla y el mapa no tiene columna.
3. **Ajuste sin envíos dobles:** pruebas de doble clic = un solo `POST`; tras `stock_cambio`, clave nueva y `stock_anterior_milesimas` releído; `solicitud_repetida` en aviso rojo sin reintento.
4. **RN-15:** en el modal «Ajustar stock» una lectura del lector se ignora con sonido de error (caso de prueba).
5. **Permisos:** el Cajero y el Dueño sin verificar no ven la casilla en Categorías (caso de prueba) y sus `POST`/`PUT` de producto y categoría no mandan `controla_stock` (así no cae un 403 por un valor viejo).
6. **Alta de producto:** antes del primer «Guardar» no hay stock ni «Ajustar stock»; el stock aparece recién guardado.
7. Título del alcance corregido (siete puntos).

## Archivos (orientativo; el dev los ajusta a lo que ya existe)
`lib/stock.ts` (+test: formato de unidades/kg/gramos con negativos, milésimas enteras, validación del ajuste), `lib/stockApi.ts` (+test; cliente estricto del ajuste y errores por código), campos de stock en `lib/cajaApi.ts`, `lib/productosApi*`, `lib/categorias*`, `lib/rentabilidad*`; `stores/busqueda*` (estado «Stock» de la búsqueda), `components/productos/FilaStock.svelte`, `ModalAjustarStock.svelte`, cambios en `FormProducto`, `RubrosCategorias`, `components/configuracion/Flags.svelte`, `components/rentabilidad/CuerpoMapa.svelte`, panel de búsqueda de caja; `teclado/` y `lib/ayudaColumnas.ts` (habilitar `stock_articulo`); e2e `frontend/e2e/stock.spec.ts`; `CHANGELOG.md`; tilde y salida de `FRONTEND-PENDIENTE.md` al cerrar.

## Pruebas
Vitest por módulo de `lib`/store/componente, citando RF-19, RN-05, RF-22, RN-15, RN-17. Playwright (`make dev`, adaptadores falsos): activar el control global desde Configuración sin reiniciar; marcar un producto, ajustar y ver el stock; venta que lo descuenta y `Alt+S` en la búsqueda (incluye negativo y pesable en kg); Cajero sin casilla ni botón; 409 `stock_cambio` sin reintento automático; mapa con «—» y «≈». Con el control global apagado nada de stock visible. Comparación lado a lado contra los dibujos (skill `diseno-mostrador`): diferencias corregidas o listadas.

## Tandas y cierre
T1 `lib` + cliente + ayuda/teclado (Vitest); T2 caja (búsqueda) ; T3 ficha, modal de ajuste y categorías; T4 Configuración y mapa; T5 e2e y comparación visual. Entre tandas `make test-frontend`; al cierre `make test`, `make lint` y las specs de `specs_afectadas.py`. Revisores F4: alcance, caja, rendimiento, seguridad (permisos de Cajero en pantalla), pruebas. Sin migraciones ni ADR nuevo.

## Fuera de alcance
Bloqueo por falta de stock, historial de movimientos, ajuste a negativo, stock en el consultor, cambios de backend, otras teclas.
