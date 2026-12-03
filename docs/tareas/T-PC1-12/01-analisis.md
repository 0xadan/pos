# Análisis — T-PC1-12 Caja III: genéricos, panel lateral y pesables

> Producido por `analista-requisitos` (solo lectura) y guardado por el orquestador.

## Tarea (del plan)
> Genéricos `01`–`09` con importe (`RF-28`, `RF-29`, `RF-59`); panel lateral con Más usados y pestañas por categoría; recuadro gramos ↔ importe; `Alt+1`…`Alt+5` (`RF-63`).
> *Acepta:* escenarios `@PC-1` de `HU-02` y `CP-40`.

Marcas en `docs/PLAN_IMPLEMENTACION.md`: ninguna (`[Persona]` ni `[Bloquea]`).
Notas relacionadas:
- Sección 10.6 pendiente 6 (*"Lista de fiambres, panes y verduras por kilo con su precio para cargar el panel lateral (RF-63)"*) y pendiente 12 (*"Qué es 'Oferta' en el genérico `06` hoy"*): **no bloquean** la construcción del código (el panel lee el catálogo dinámico y `06 Oferta` ya existe en `0002_catalogo.sql`), pero pendiente 6 sigue abierto para la carga real antes del piloto (`T-PC1-28`).
- Heredado de `T-PC1-11` (`docs/decisiones/0013-atajos-modos-lector.md`): mantener la integridad del multiplicador `N*` en lecturas/acciones encoladas y conservar el foco en el campo de código tras interactuar con el panel o el ticket.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| **RF-28** | Genéricos de precio libre accesibles con su código (`01`–`09` + `Enter`) y como botones en el panel lateral; la pestaña **Más usados** es la de `RF-63`. Atajos configurables. | **Botones en panel lateral + mejora de flujo:** el acceso por `01`–`09` + `Enter` ya funciona (`T-PC1-10`). Aquí se suman los botones rápidos de genéricos en el panel lateral (abriendo `ModalGenericoImporte` con nombre y código, respetando `N*` si corresponde) y la conexión de `Alt+1`…`Alt+5`. |
| **RF-29** | Venta por importe directo para genéricos y pesables. | **Completar para pesables y trazar:** genéricos ya operan por importe directo; se implementa la venta por importe directo en pesables (`Recuadro de pesable` y `pos`) manteniendo exacto el importe pedido (`CP-40`), y se suman pruebas que citen `RF-29` (hoy sin cobertura en `trazabilidad.py`). |
| **RF-59** | Genéricos `01`–`09` con rubro y margen estimado (`01` Fiambres, `02` Pan, `03` Facturas, `04` Verdulería, `05` Huevos, `06` Oferta, `07`–`09` libres) conviven con los pesables por PLU (`RF-63`). | **Convivencia en panel y caja:** mostrar los genéricos activos (`01`–`09`) junto con los pesables por PLU (`100`–`399`) en el panel lateral y en las vías de entrada de caja. La edición de genéricos desde Configuración es de `T-PC1-24`. |
| **RF-63** | Panel lateral derecho con pestañas: **Más usados** (16 productos de los últimos 7 días, fijo al abrir; relleno con genéricos y pesables por PLU) y pestañas por categoría (Fiambrería, Panadería, Verdulería, Otros). Cada botón muestra nombre, precio/kg (y por 100 g en fiambres), PLU y foto opcional. Al elegir un pesable (toque o PLU + `Enter`) se abre recuadro con **gramos** (foco) e **importe** bidireccionales. `Alt+1`…`Alt+5` cambian de pestaña. | **Parte visual, interacción y venta de pesables:** el cálculo y snapshot al abrir ya están en `contabilidad` (`T-PC1-09`/`T-PC1-10`). Aquí se implementan: 1) API con los datos necesarios para el panel (incluyendo precios y rubro/categoría); 2) panel lateral derecho en `CajaPC.svelte` con las 5 pestañas y `Alt+1`…`Alt+5` habilitados en `ACCIONES_IMPLEMENTADAS` y ayuda `H`; 3) búsqueda/apertura por PLU `100`–`399` + `Enter` o toque en botón; 4) `Recuadro de pesable` gramos ↔ importe; 5) agregado de `ITEM_VENTA` tipo `PESABLE` en `pos`. |
| **RF-01** | Registrar ventas por lector, búsqueda por nombre/código y panel de botones rápidos. | **Solo vía "panel de botones rápidos":** agregar ítems al ticket desde los botones del panel lateral (y `PLU` + `Enter`). Búsqueda `A`/`M`/`B` es de `T-PC1-13`. |
| **RF-05** | Operar sin internet; el ticket en curso se guarda en SQLite en cada cambio. | Persistencia inmediata en `item_venta` y `venta` (`EnCurso`) para líneas `PESABLE` y botones del panel; funciona 100% offline (`RNF-03`). |
| **RF-20** | No se puede vender sin turno abierto. | El panel lateral, la consulta de PLU y el agregado de pesables exigen turno `ABIERTO` (`ExigirTurnoAbierto`). |
| **RF-27** | Atajos de teclado compatibles con StarPOS y tres modos (Escaneo, Búsqueda, Modal); mapa configurable. | Habilitar `panel_pestana_1`…`panel_pestana_5` (`Alt+1`…`Alt+5`) en `ModoEscaneo` usando `config/atajos.json` y actualizar la ayuda `H` (dejan de mostrarse "Próximamente"). |
| **RF-31** | Sonidos diferenciados (código inexistente / error). | Reproducir `audio.error()` si se busca un PLU inexistente, se intenta vender un pesable sin precio o si el lector dispara con el Recuadro de pesable abierto (`RN-15`). |
| **RF-60** | No se agrupan genéricos, pesables ni líneas con descuento propio. | Asegurar que `AgregarPesable` en `pos` **nunca agrupe** líneas `PESABLE` entre sí, aunque coincida el producto o importe. |
| **RF-68** | Contador de unidades del ticket y último ítem destacado en grande. | Cada línea `PESABLE` cuenta `1` unidad en el contador (`Venta.Unidades()` ya lo hace en Go) y se destaca en grande al agregarse; ajustar el formato visual en `CajaPC.svelte` para no mostrar `"x0,250 kg"`. |
| **RN-05** | Stock opcional apagado hasta `PC-6`. | No validar ni descontar stock en pesables. |
| **RN-06** | Pesables por gramos: `Subtotal = Precio_por_Kg × Peso_en_gramos / 1000` (enteros, mitad lejos de cero). Por importe: el subtotal es el importe pedido **sin recalcular**; la cantidad `importe × 1000 / precio_por_kg` redondeada al gramo es informativa. | Implementación completa en el `Recuadro de pesable` (TS en enteros `BigInt`, sin `float`) y en `pos` (`AgregarPesable` en modo gramos e importe, usando `shared/dinero`). La parte de etiquetas EAN-13 de balanza es de `PC-4` (`T-PC4-01`). |
| **RN-15** | Modos de teclado y lector. Recuadro de pesable y demás modales (genérico, fondo fijo, ayuda): lectura del lector se ignora con sonido de error y aviso `"Cerrá esta ventana antes de escanear."` (propuesta 0004). | Conectar `tipoModal = 'pesable'` en `CajaPC.svelte` cuando el Recuadro de pesable está abierto (modo visible `MODAL`, letras no son comandos, lector ignorado con sonido y aviso sin alterar el ticket ni los campos). |
| **RN-17** | Margen estimado; distinguir costo real de estimado. | Congelar `costo_unitario_centavos` (por kg en `PESABLE`) y `costo_estimado = !producto.CostoReal` al insertar la línea `PESABLE`. |
| **RN-20** | Orden de búsqueda de códigos: lector solo `CODIGO_BARRA` (en PC-1); tecleado + `Enter`: `01`–`09` genérico, `100`–`399` PLU de pesable, resto `CODIGO_BARRA` y `PRODUCTO.referencia`. | Reemplazar el `409 no_disponible` de `BuscarPLUReservado` por la resolución real de `PESABLE` activo por PLU (`100`–`399`) cuando viene de teclado; si llega por lector, sigue buscando en `CODIGO_BARRA`. |
| **RN-21** | Borrar un ítem del ticket en curso (`Supr`) queda en `LOG_AUDITORIA` sin PIN. | Asegurar que `Supr` sobre un `PESABLE` (aun > 1000 g) borre la línea completa (`cantidad_milesimas = 0`, `importe_centavos = 0`) y registre `ITEM_BORRADO`. |
| **Sección 5** | Atajos: `01`, `02`… + `Enter`, `Esc`/`Alt+V`, `Alt+1`…`Alt+5`, `Tab` (en `HU-02`). | `Alt+1`…`Alt+5` en Escaneo con turno; `Tab` navegando gramos ↔ importe dentro del Recuadro de pesable; `Enter` confirma, `Esc`/`Alt+V` cancelan. |
| **Sección 7.2** | `PRODUCTO` (`tipo`, `codigo_generico`, `plu`, `precio_kg_centavos`), `RUBRO`, `CATEGORIA`, `ITEM_VENTA` (`tipo = 'PESABLE'`, `rubro_id`, `cantidad_milesimas` donde `1 g = 1`, `precio_unitario_centavos`, `importe_centavos`), `CAJA_TURNO_MAS_USADO`. | Lectura y persistencia usando el esquema ya existente (`0002`, `0005`, `0006`), sin requerir nuevas columnas salvo que una decisión de diseño disponga otra cosa (ver Huecos). |
| **Sección 10.4 / 10.5 / 10.6** | Numeración PLU orientativa (`100`–`199` fiambrería, `200`–`299` panadería, `300`–`399` verdulería); `mas_usados` (`16`, `7`); pendientes 6 y 12. | Respetar validación `100`–`399` de `0002_catalogo.sql` (sin restringir el código numérico por rubro) y `mas_usados` ya persistido al abrir; contemplar estado sin pesables cargados mientras pendiente 6 sigue abierto. |
| **Sección 11** | Pantallas `Caja` (panel lateral Más usados + categorías) y `Recuadro de pesable` (gramos ↔ importe, precio por kg). | Diseño de ambos componentes en `CajaPC.svelte` y `components/`. |
| **RNF-01, RNF-03, RNF-07, RNF-08, RNF-09, RNF-10, RNF-12, RNF-15, RNF-16** | Latencia `< 300 ms` / `< 10 ms` SQLite, offline, 10 módulos sin cruzar fronteras (`modulos_test.go`), hexagonal, componente compartible (`PanelGenericos`), dinero en centavos/milésimas sin `float`, UTC/Buenos Aires, captura de `Alt+1`…`Alt+5`. | Aplican a todo el cálculo de pesables (Go y TS con enteros/`BigInt`), API del panel, componente Svelte y atajos. |

### Escenarios de la etapa en curso
- **`@PC-1` HU-02 "Fiambre desde el panel lateral por gramos"** — Completo: con `"101 Jamón cocido"` pesable a `$12.000/kg`, tocarlo en la pestaña `"Fiambrería"` o escribir `"101"` + `Enter` abre el recuadro con foco en gramos; ingresar `"250"` muestra `$3.000` y `Enter` agrega `"Jamón cocido 0,250 kg $3.000"` con `rubro_id` de `"Fiambrería"`.
- **`@PC-1` HU-02 "Fiambre por importe"** — Completo: elegir `"101"`, pasar con `Tab` al campo importe y escribir `"3000"` muestra `250 g` y agrega la línea de `0,250 kg` por `$3.000`.
- **`@PC-1` HU-02 "Fiambre por importe que no da gramos exactos"** — Completo: escribir `"1000"` en importe para `"101"` (`$12.000/kg`) muestra `83 g` y agrega la línea por **`$1.000` con `0,083 kg`** (el importe no se recalcula a `$996`).
- **`@PC-1` HU-18 "Contador de unidades"** — Cierra E2E completo (en `T-PC1-10` quedó parcial solo con dominio): ticket con `"Coca-Cola 2.25L x3"` + `"Jamón cocido 0,250 kg"` muestra contador `4` unidades y la última línea destacada en grande.
- **`@PC-1` HU-01 "Multiplicador, genérico de precio libre y agrupación no consecutiva"** — Regresión y cobertura adicional mediante toque de genérico en el panel lateral.
- **`@PC-1` HU-01 / RN-15 (modal de pesable)** — Verificar con Playwright y Vitest que una ráfaga del lector con el Recuadro de pesable abierto se ignora con sonido y `"Cerrá esta ventana antes de escanear."`, sin modificar el ticket ni el recuadro.

### Casos de prueba del criterio *Acepta*
- **`CP-40` — Pesable por importe:** Jamón a `$12.000/kg`, el cliente pide `$1.000` → línea de `$1.000` con `0,083 kg`; el importe no se recalcula (`100_000` centavos y `83` milésimas en `item_venta`). Cubierto en dominio Go (`pos`), lógica entera TS (`frontend/src/lib/dinero.ts`), API HTTP de `pos` y E2E Playwright.
- **Relacionados cubiertos/verificados:**
  - `CP-01` (regresión de genérico `02` y uso vía panel).
  - `CP-37` / `RN-15` (lectura ignorada en `Recuadro de pesable`, `tipoModal: 'pesable'`).
  - `CP-46` (`Alt+1`…`Alt+5` capturados en caja sin disparar menú/cambio de pestaña del navegador).

### Reglas de `CLAUDE.md` que aplican
- **Dinero en centavos `int64` y cantidades en milésimas (1 g = 1):** prohibido `float` en backend (`dinero.Centavos`, `dinero.Milesimas`, `ImporteLinea`, `GramosPorImporte`) y en frontend (`BigInt` / aritmética entera en `frontend/src/lib/dinero.ts`, sin `parseFloat`, `toFixed` ni `Math.round`).
- **Arquitectura hexagonal (`RNF-07`, `RNF-08`, `modulos_test.go`):** `pos/dominio` y `pos/servicio` no importan `catalogo`, `contabilidad` ni infraestructura; `contabilidad` no importa `catalogo` ni `pos`; `cmd/server` cablea adaptadores.
- **API completa (HTTP + JSON):** toda función de lectura del panel y venta de pesables expuesta por API bajo `ProtegerOrigen` y `sesion.Exigir` (reutilizable en `AND-1`).
- **Solo agregado e inmutabilidad:** `item_venta` sigue sin `DELETE` físico; `Supr` marca `cantidad_milesimas = 0` e `importe_centavos = 0` y audita `ITEM_BORRADO` (`RN-21`).
- **Offline primero (`RNF-03`):** panel lateral, pesables y genéricos operan 100% sin red.
- **Teclado (`RN-15`, `RNF-16`):** mapa en `config/atajos.json`; detección por velocidad y destino en `frontend/src/teclado/`; ayuda `H` actualizada.
- **Pruebas y trazabilidad:** Go tabla + integración con SQLite temporal, Vitest y Playwright (toca la caja), citando `RF-28`, `RF-29`, `RF-59`, `RF-63`, `RN-06`, `RN-15`, `RN-20`, `HU-02`, `HU-18`, `CP-40`; `CHANGELOG.md` actualizado; no editar `docs/analisis-funcional.md`.

## Qué existe hoy y decisiones previas que sirven de base
1. **Base de datos y catálogo (`0002_catalogo.sql`, ADR 0007):**
   - Ya existen 4 rubros (`Almacén`, `Fiambrería`, `Panadería`, `Verdulería`), 5 categorías (`General`, `Almacén`, `Fiambrería`, `Panadería`, `Verdulería`) y genéricos `01`–`06` sembrados (`07`–`09` libres).
   - `producto` soporta `PESABLE` (`plu` `100`–`399` único entre activos, `precio_kg_centavos >= 0`, `rubro` vía `categoria_id`). `foto_path` está diferido a `PC-5` (ADR 0007).
2. **Más usados al abrir turno (`0005_caja_turno.sql`, ADR 0011, propuesta 0003):**
   - `caja_turno_mas_usado` guarda `(turno_id, posicion, producto_id)` al abrir turno usando `VentasRecientes` real (`contabilidad/adaptadores/sqlite/ventas.go`, conectado en `T-PC1-10`).
   - **Brecha detectada en `GET /api/caja/turno/mas-usados` (`contabilidad/adaptadores/http/turno.go`, `turno_test.go`):** hoy solo devuelve `{posicion, producto_id, nombre, tipo, codigo_generico, plu, activo}` y `TestGetMasUsados_Forma` compara el JSON exacto. Para pintar botones del panel (`RF-63`) faltan `precio_kg_centavos`, `precio_venta_centavos` (para `NORMAL` sin código) y `rubro_id` / `rubro_nombre` (para saber si aplica precio por `100 g` en Fiambrería). Además, `TestContabilidad_NoImportaCatalogo` prohíbe acoplar `contabilidad` a `catalogo`.
3. **Dinero (`shared/dinero/dinero.go` y `dinero_test.go`):**
   - `ImporteLinea` y `GramosPorImporte` ya implementan `RN-06` y `CP-40` en Go con aritmética a 128 bits.
   - En `frontend/src/lib/dinero.ts` faltan los espejos enteros (`BigInt`) para el cálculo vivo gramos ↔ importe, precio cada 100 g y parseo entero de gramos.
4. **Ticket y `Supr` (`0006_ventas.sql`, `pos/`, ADR 0012):**
   - `item_venta` ya admite `tipo = 'PESABLE'` y guarda `rubro_id`, `cantidad_milesimas`, `precio_unitario_centavos`, `importe_centavos`, `costo_unitario_centavos`, `costo_estimado`.
   - `Venta.Unidades()` ya suma `1` por cada línea `PESABLE` o `GENERICO`.
   - **Brecha detectada en `pos/dominio/ticket.go` (`SuprimirItem`):** hoy resta `1000` si `CantidadMilesimas > 1000` y recalcula con `ImporteLinea` sin distinguir `Tipo`. Sobre un pesable `> 1 kg` (ej. `1,500 kg`) o vendido por importe, restaría `1 kg` y recalcularía el importe en lugar de quitar la línea completa.
   - **Brecha detectada en `pos/servicio/ticket.go`:** `BuscarPLUReservado` devuelve `ErrNoDisponible`; no hay caso de uso para consultar o agregar `PESABLE` (ni para agregar un `NORMAL` sin código por `producto_id` desde `Más usados`).
   - **Pruebas transitorias de `T-PC1-10` a actualizar:** `ticket_test.go` (líneas 388–391) y `caja-ticket.spec.ts` (líneas 171–193) esperan hoy `409 no_disponible` / `"próxima versión"` al ingresar `101 + Enter`.
5. **Teclado, modos y UI (`config/atajos.json`, `frontend/src/`, ADR 0013, propuesta 0004):**
   - `panel_pestana_1`…`panel_pestana_5` (`Alt+1`…`Alt+5`) ya están en `config/atajos.json` y `shared/atajos/catalogo.go`, pero faltan en `ACCIONES_IMPLEMENTADAS` y `caja.ts`.
   - `modos.ts` ya define `TipoModal = 'pesable'` devolviendo `{ tipo: 'ignorar', aviso: 'Cerrá esta ventana antes de escanear.' }`.
   - `ModalGenericoImporte.svelte` hoy muestra `"Genérico 02"` (sin el nombre del genérico).
   - **Brecha visual detectada en `CajaPC.svelte` (líneas 568 y 611):** hoy antepone `"x"` a `formatearCantidadEntera(cantidadMilesimas)`, lo que mostraría `"x0,250 kg"` en un pesable en lugar de `"0,250 kg"`.

## Fuera de alcance (y quién lo hace)
- Lectura de etiquetas EAN-13 de balanza (`@PC-4` `HU-02` *"Etiqueta de balanza con importe embebido"*) y exportación de archivo PLU (`RF-03`, `10.4`) → **`T-PC4-01`**.
- Balanza por puerto serie (tecla `K`, `balanza_serie_enabled`) → **fuera de la fase PC**.
- Búsqueda `A`/`M`/`B` con resultados y consultor de precios `V` (`RF-30`) → **`T-PC1-13`**.
- Tickets en espera (`F3`, `Q`, `CP-30`) → **`T-PC1-14`**.
- Clientes y cuenta corriente (`W`, `Alt+W`) → **`T-PC1-15`**.
- Modal de cobro (`Espacio`, `1`–`5`, `F11`, confirmación + outbox) → **`T-PC1-16`**.
- Impresora TM-T20, cajón (`G`) y reimpresión (`P`) → **`T-PC1-17`**.
- Movimientos/cierres (`T-PC1-18`), ajustes `E`/`D` y devoluciones (`T-PC1-19`).
- Pantalla completa de Productos (ABM de pesables/PLU y etiquetas, `T-PC1-20`), edición de genéricos desde Configuración (`T-PC1-24`), migración StarPOS desde PostgreSQL (`T-PC1-27`).
- Fotos de productos (`foto_path`, subir/sacar foto, `RF-56`) → **`T-PC5-04`** (`PC-5`) y **`T-AND3-01`**.
- Entidad Ofertas reemplazando al genérico `06` (`RF-14`) → **`T-PC5-01`** (`PC-5`).

## Dependencias
- **Tareas previas usadas:** `T-PC1-02` (`shared/dinero`), `T-PC1-03` (`auditoria`), `T-PC1-05` (`0002_catalogo.sql`, `catalogo`), `T-PC1-08` (`sesion`, `frontend/`), `T-PC1-09` (`0005_caja_turno.sql`, `contabilidad`, `CajaPC.svelte`), `T-PC1-10` (`0006_ventas.sql`, `pos`, `ModalGenericoImporte`, `ticket.svelte.ts`), `T-PC1-11` (`config/atajos.json`, `shared/atajos`, `teclado/{modos,mapa,acciones,caja,lectorDom}.ts`).
- **Lo que deja preparado para:**
  - `T-PC1-13` (Búsqueda `A`/`M`/`B` y `V`): convivirá con el panel lateral y con pesables/genéricos en la búsqueda.
  - `T-PC1-16` (Cobro): cobrará tickets que ya contienen líneas `PESABLE`, `GENERICO` y `PRODUCTO` (`rubro_id` congelado en `item_venta` listo para `CUIT_RUBRO` en `PC-3`).
  - `T-PC1-20` (Productos): los pesables y genéricos editados/creados allí aparecerán automáticamente en el panel lateral.
  - `T-PC4-01` (Balanza EAN-13): reutilizará `AgregarPesable` por importe (`RN-06`) en `pos`.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **Criterio de las 4 pestañas de categorías del panel (`RF-63` vs `0002_catalogo.sql`):** `RF-63` dice *"una pestaña por categoría de pesables/genéricos (Fiambrería, Panadería, Verdulería, Otros)"* con `Alt+1`…`Alt+5`, pero la base separa `RUBRO` (4 iniciales) y `CATEGORIA` (el importador o la IA pueden crear muchas categorías). Además, `NORMAL` sin código de barras entra en `Más usados` (ADR 0011). | **a)** 5 pestañas fijas para `Alt+1`…`Alt+5`: `Más usados` (`Alt+1`), `Fiambrería` (`Alt+2`), `Panadería` (`Alt+3`), `Verdulería` (`Alt+4`), `Otros` (`Alt+5`, para `Almacén` y cualquier otro rubro), filtrando por **Rubro** y mostrando solo **genéricos (`PRECIO_LIBRE`) + pesables (`PESABLE`)** (`NORMAL` sin código solo aparece en `Más usados` si tuvo ventas).<br>**b)** Incluir también `NORMAL` sin código de barras en las pestañas 2–5.<br>**c)** Crear pestañas dinámicas por cada `CATEGORIA` (puede superar 5 y dejar categorías fuera de `Alt+1`…`Alt+5`). | **a)** | **sí** |
| 2 | **Multiplicador `N*` en pesables y botones del panel (`RF-28`, `RF-63`, `HU-02`):** ¿qué ocurre si hay un `N*` activo (ej. `3*`) al ingresar `101 + Enter` o tocar un botón del panel? | **a)** En **pesables**, no aplica `N*` (si teclea `3*101` avisa que el pesable lleva gramos o importe directo; si toca un botón pesable con `N*` activo, avisa o limpia `N*`). En **genéricos `01`–`09`** y **`NORMAL`** tocados en el panel sí respeta `N*`.<br>**b)** Multiplicar también la línea del pesable por `N`. | **a)** | no (confirmar en Parada 1) |
| 3 | **Código `07`–`09` o PLU `100`–`399` sin producto cargado al teclearlo + `Enter` (`RN-20`):** hoy `07` ofrece *"Crear producto ahora"* (que falla porque `01`–`09` es rango reservado de códigos de barras) y `101` avisa *"próxima versión"*. | **a)** Sonar alerta (`audio.error()`) y avisar claro sin ofrecer alta rápida (p. ej. *"No hay un genérico cargado con el código 07."* / *"No hay un pesable cargado con el PLU 199."*), conservando el ticket intacto.<br>**b)** Ofrecer crear un pesable/genérico rápido desde caja (amplía alcance respecto de `T-PC1-20`). | **a)** | no (confirmar en Parada 1) |
| 4 | **`Supr` sobre un `PESABLE` que pesa más de `1,000 kg` o vendido por importe (`RN-21`, `RF-60`, `HU-18`):** hoy `SuprimirItem` resta `1000` si `CantidadMilesimas > 1000` y recalcula con `ImporteLinea`. | **a)** `Supr` sobre `PESABLE` o `GENERICO` (líneas individuales que no se agrupan) borra la línea completa (`cantidad_milesimas = 0`, `importe_centavos = 0`) cualquiera sea su peso.<br>**b)** Restar `1 kg` si pesa `> 1 kg`. | **a)** | no (confirmar en Parada 1) |
| 5 | **Formato del campo gramos y borde `0 g` por importe (`RF-63`, `RN-06`, `CP-40`):** | **a)** Campo **gramos** acepta solo enteros positivos (`1`…`1.000.000` g, mostrando `0,250 kg` como referencia). Al vender por **importe**, exigir que `importe > $0` y que los gramos redondeados sean `>= 1 g` (si da `0 g`, ej. `$1` en `$12.000/kg`, rechazar con aviso claro en vez de insertar una línea invisible con `0 g`). Usar siempre el último campo editado (`gramos` vs `importe`) para no perder el importe exacto de `CP-40`.<br>**b)** Permitir escribir `0,250` en kg o forzar mínimo `1 g`. | **a)** | no (confirmar en Parada 1) |
| 6 | **Foto opcional en los botones (`RF-63` vs ADR 0007 / `PC-5`):** en `0002_catalogo.sql` no existe `foto_path` (se difirió a `PC-5`). | **a)** En `PC-1` los botones del panel se renderizan sin foto (componente preparado con prop opcional para `PC-5`, sin agregar `foto_path` a la base todavía).<br>**b)** Agregar `foto_path` ahora en una nueva migración sin pantalla de carga. | **a)** | no (confirmar en Parada 1) |
| 7 | **Precio por `100 g` en fiambres y formato de línea en ticket (`RF-63`, `HU-02`):** | **a)** Mostrar precio cada `100 g` (`PrecioKg / 10`, redondeo mitad lejos de cero) en todos los `PESABLE` cuyo rubro sea `Fiambrería`; en la tabla del ticket e ítem destacado mostrar `0,250 kg` (sin `"x"` delante) y `$12.000/kg`; en `ModalGenericoImporte` mostrar código y nombre (ej. `"02 — Pan"`).<br>**b)** Calcular por `100 g` en todos los pesables sin distinguir rubro. | **a)** | no (confirmar en Parada 1) |
| 8 | **Comportamiento en `Más usados` ante ítems inactivos (`activo: false`) o `NORMAL` sin código (`ADR 0011`):** | **a)** Si un ítem de `Más usados` se dio de baja tras abrir el turno (`activo: false`), mostrar el botón deshabilitado (sin permitir venderlo). Si es un `NORMAL` activo sin código de barras, mostrar su precio unitario y al tocarlo agregarlo directo al ticket (por `producto_id`, respetando `N*` y `RF-60`).<br>**b)** Ocultar los inactivos al mostrar la pestaña. | **a)** | no (confirmar en Parada 1) |
| 9 | **Base sin pesables precargados (Pendiente 6 de `10.6`):** aún no está la lista real de fiambres, panes y verduras del local. | **a)** No sembrar pesables ficticios en migración; las pestañas sin pesables muestran sus genéricos (si hay) y un aviso corto de catálogo vacío (en `e2e` se siembran por API como Coca-Cola). Pendiente 6 queda para carga real del Dueño.<br>**b)** Sembrar pesables de ejemplo en producción. | **a)** | no (confirmar en Parada 1) |

## Riesgos
- **Recálculo accidental del importe en `CP-40`:** si al confirmar por importe el frontend o el backend toman los gramos redondeados (`83 g`) para calcular el importe (`$996`) en vez de preservar `$1.000`, se rompe `RN-06` y `CP-40`.
- **Aritmética de punto flotante en TS:** usar `/` o `Math.round` para gramos ↔ importe o `/100g` violaría `RNF-12`; debe resolverse con `BigInt` en `frontend/src/lib/dinero.ts` y verificarse contra `shared/dinero`.
- **Fronteras hexagonales (`modulos_test.go`):** ampliar `GET /api/caja/turno/mas-usados` o crear un endpoint de panel sin respetar que `contabilidad` no importa `catalogo` (ni `pos` importa `catalogo` directamente) haría fallar `TestContabilidad_NoImportaCatalogo` o `TestPos_DominioSinInfraestructura`.
- **`Supr` sobre pesable > 1 kg:** no ajustar `SuprimirItem` dejaría un bug silencioso restando `1 kg` o recalculando importes de pesables vendidos por monto.
- **Pruebas de `T-PC1-10` que esperaban `"próxima versión"` en `101`:** `caja-ticket.spec.ts` y `ticket_test.go` deben actualizarse para reflejar el nuevo comportamiento de PLU `100`–`399`.
- **Foco y lector con el panel lateral:** si tocar una pestaña o botón roba el foco del campo de código o dispara `Escaneo` en el recuadro de pesable, se degradaría la velocidad en mostrador o fallaría `RN-15`.
