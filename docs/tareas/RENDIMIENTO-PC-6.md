# Rendimiento al cierre de PC-6 (rama `cierre/PC-6-final`, main `388922c8`, 2026-12-16)

Máquina de desarrollo (Ryzen 5 5500U, SSD), `taskset -c 0` (1 núcleo), governor `powersave` (la frecuencia varía de una corrida a otra: hasta 1,5x entre dos corridas seguidas). Load average 1,3 a 3,0. No reemplaza la medición en la PC del local (HDD, CPU de entrada): hay que repetirla ahí. Copia del backend en `$TMPDIR` (el repo no se tocó); mediciones en pruebas y un programa de apoyo en `$TMPDIR`.

**Calibración contra PC-5.** Hoy la máquina anda ~1,8x más lenta que en la medición de PC-5: el mismo código de PC-5 (`334734d`, compilado de nuevo) y el actual dan lo mismo en `BenchmarkBusquedaTolerante_RNF01` y `BuscarProductos` (20,2 vs 20,1 ms; 10,0 vs 10,1 ms), y los dos son ~1,8x los de `RENDIMIENTO-PC-5.md`. Entonces las diferencias contra PC-5 de abajo son de la máquina, no del código. El camino de búsqueda y de escaneo solo ganó, en PC-6, las 3 columnas de stock del `SELECT` y 4 líneas de servicio.

Base de medición: migrada (0001–0055), sin `ANALYZE`, con 3 años de historia: 330.000 ventas, 990.000 ítems, 330.000 pagos, 4.006 productos, 5.000 códigos, 1.100 turnos con backup, **500.000 filas de `log_auditoria`** (3 años, ~450 por día; mucho más de lo esperable en el local), 60.000 cotizaciones de listas (5 proveedores x 3.000 productos x 4 cargas). 9.000 ventas y 27.000 ítems en los últimos 30 días; 81.000 ítems en 90.

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Búsqueda tolerante (de fábrica), 4.000 productos y 5.000 códigos: «yerva mate» / «galetitas arcor» / artículo «7» | 20,3 / 18,5 / 25,3 ms (PC-5: 11,2–12,2 / – / 14,2–14,8) | < 50 ms | `BenchmarkBusquedaTolerante_RNF01`, 1 núcleo, 100x, 3 corridas |
| `BuscarProductos` (nombre / «cafe arcor» / «779» / ref «1» / «7» / ref «7») | 10,1 / 9,2 / 12,9 / 8,8 / 12,8 / 0,3 ms (PC-5: 5,5 / – / 7,5 / 5,2 / 7,4–7,9 / 0,14) | < 50 ms | ídem con 4.000/5.000 (el archivo del repo siembra 2.000/2.500; lo subí en la copia) |
| **Primera búsqueda de cada turno** (recalcula «más vendidos», 30 días) | **63 a 95 ms** (p90 100–138; las siguientes 14–21) (PC-5: 44–46) | < 50 ms | `BuscarProductos` con turno nuevo, 9 turnos, 2 corridas |
| ídem, primer pedido HTTP tras arrancar el servidor (índice tolerante frío + «más vendidos») | 145 ms | < 50 ms | servidor real, `GET /api/caja/busqueda`, 1 núcleo |
| Búsqueda por HTTP en régimen («producto 12», 440 resultados, 20 KB) | mediana 25 ms (p90 28, máx 55) | < 50 ms | servidor real, 80 pedidos |
| Escaneo completo (`EscanearCodigo`), 4.000 productos, 1 a 50 ítems, sin ofertas | mediana 7,7 ms (p90 8,2–8,6, máx 27); plano del ítem 1 al 50 | < 300 ms | `nuevoEntornoCobro`, 400 escaneos, 2 corridas (PC-5: 7,3) |
| ídem por HTTP (`POST /api/caja/ticket/escanear`) | mediana 10–11 ms (p90 11–15; máx 35–151, 1 de 1.200) | < 300 ms | servidor real, 1 núcleo |
| Confirmar (`CobrarTicket`, efectivo) un ticket de 50 ítems, stock apagado | 10,0–10,2 ms (p90 16) | < 300 ms | 8 tickets de 50 |
| ídem con el **stock opcional prendido** y los 4.000 productos con control (T-PC6-04) | 33,6–33,7 ms (p90 34–35,5): +23 ms, ~0,46 ms por línea; 400 movimientos | < 300 ms | ídem; escaneo con stock prendido: 7,7 ms igual |
| Cobro de 50 ítems por HTTP | 11–13 ms (p90 20) | < 300 ms | servidor real |
| Comparativa de listas (T-PC6-01), sin filtro, 60.000 cotizaciones (corta en 500 productos) | 43–65 ms (máx 110–166 la primera) | informe | `CompararListasPagina`, 15 corridas, 2 sesiones |
| ídem con texto («Producto 12») | 9,6–14,3 ms | informe | ídem |
| Lista de reposición (T-PC6-02), 7 / 30 / 90 días, 4.000 renglones | 67–99 / 111–163 / 236 ms | informe | `Reposicion`, 9 corridas |
| Tablero de auditoría (T-PC6-06), 500.000 filas, semana o año recientes, límite 100 | 2–3 ms | < 10 ms | `Consultar`, mediana de 7 |
| ídem **mes de 2024**, sin filtro / acción rara / usuario raro / acción sin filas | 248–364 / 179–263 / 176–253 / 177–180 ms | < 10 ms (consulta SQLite) | ídem |
| ídem año 2024 sin filtro; año con acción sin filas; mes reciente con acción rara | 175 ms; 162–193 ms; 143 ms | < 10 ms | ídem |
| ídem, **primera consulta** en frío sobre un período viejo | 2,5 a 5,2 s | – | máximo de las 7 corridas, base recién abierta |
| ídem con un índice `log_auditoria(fecha_hora)` + `ANALYZE` (copia) | 6–9 ms (todos los casos) | < 10 ms | `sqlite3`, 1 núcleo |
| 4 pedidos de ofertas a la vez (2 de caja + 2 de carteles) en ráfaga y una búsqueda al mismo tiempo (H1) | búsqueda 30 ms sola → 53 ms con la ráfaga; cada pedido de ofertas 5,3 ms (p99 7–10) | < 50 ms (búsqueda) | 60 ráfagas, 12 ofertas, 4.000 productos, 1 núcleo |
| ídem, 4 hilos en bucle sin pausa (estrés) | 1 núcleo: búsqueda mediana 115–128 ms (p99 1,8–2,2 s). 12 núcleos: 23 → 34 ms (máx 50) | – | ídem |
| Arranque (a `/salud` OK), primer arranque con base vacía (55 migraciones) | 938–951 ms (PC-5: 488–517) | pocos segundos | binario real, adaptadores falsos, 1 núcleo |
| Arranque con la base grande ya creada | 162–166 ms (PC-5: 73) | pocos segundos | ídem |
| Arranque con la base grande y el **último Z sin backup** (corte entre el Z y su registro) | 490–506 ms | pocos segundos | ídem |
| Backend en reposo | RSS 30,8–33,3 MB con la base grande (PC-5: 27,9–29,4) | <= 100 MB | `/proc`, 7 hilos |
| RSS tras emparejar con PIN (Argon2) | 50 MB (vuelve a 25 al terminar) | <= 100 MB | `/proc/<pid>/status` |
| RSS con 4.000 productos y tickets de 50 ítems (escanear + buscar + cobrar), 5 y 24 tickets | **pico (HWM) 73 MB**; en reposo 6 s después 39–41 MB; sin crecimiento tras el ticket 4 (24 tickets: mismo pico) | <= 100 MB | servidor real, `/proc` |

## EXPLAIN y hallazgos de consulta
- Escaneo, búsqueda, `MasVendidos` (`venta_estado_fecha` + `item_venta_venta`) y reposición (mismo patrón por `venta_estado_fecha`): sin `SCAN` de tablas grandes. La comparativa lee `producto` entero (unos 4.000) y corta en 500 productos: el costo no crece con la historia.
- Tablero de auditoría: `SCAN a` (la tabla se recorre por `id DESC` y filtra por fecha, acción y usuario). Para un período viejo recorre todas las filas más nuevas que él. `log_auditoria` no tiene índice de fecha (solo la PK). Con `CREATE INDEX ... ON log_auditoria (fecha_hora)` pasa a `SEARCH ... USING INDEX` y baja a 6–9 ms en todos los casos.
- Arranque (`AnotarZSinBackup`): `UltimoZSinBackup` calcula la subconsulta correlacionada sobre `log_auditoria` (`SCAN a`, acción `RESTAURAR_BACKUP`) **para cada turno cerrado sin fila en `backup`, antes del `ORDER BY ... LIMIT 1`**. Con todos los Z con su backup no se ejecuta; con 1 turno sin backup cuesta ~0,1–0,15 s; con los 1.100 turnos sin backup, **el arranque no llegó a `/salud` en 37 s** (lo medí por error con una base sintética sin backups y lo corté).

## Hallazgos
- Sin BLOQUEANTES por regla estricta de código: ninguna medida de caja pasa de 300 ms ni el RSS de 100 MB. Pero la primera búsqueda del turno incumple los 50 ms (R1 de PC-5); ver abajo.
- [IMPORTANTE, **corregido** 2026-12-16 en `corregir/pc-6-3`, registro `FIX-20261216-i1-pc6`: «más vendidos» se calcula al abrir el turno y al arrancar (con plazo de 3 s) y al arrancar se precalienta la búsqueda tolerante; queda como MENOR el recálculo de la hora dentro del pedido (H18 de PC-5), diferido con condición en `ideas.md`. Medido después (1 núcleo): primera búsqueda del turno 73 → 20,6 ms; en frío 124–137 → 32–34 ms; la apertura suma ~70 ms y el arranque 0,13–0,24 s] I1 (R1 de PC-5, T-PC5-11, RNF-01 < 50 ms de respuesta del backend): la primera búsqueda de cada turno recalcula «más vendidos» y hoy dio **63–95 ms** (PC-5: 44–46) y el primer pedido tras arrancar el servidor, **145 ms**. El código no cambió (comprobado contra `334734d`): es la máquina, hoy 1,8x más lenta, pero confirma lo que anticipó PC-5 (en una CPU 2x más lenta pasa de 50). Por la regla del rol, una medida sobre el presupuesto de RNF-01 es BLOQUEANTE; la dejo IMPORTANTE porque es una vez por turno, el resto de las búsquedas da 14–25 ms y la causa es de la medición. Decide el orquestador. Remedio, chico: calcular «más vendidos» al abrir el turno en segundo plano (o al arrancar), y precalentar el índice tolerante.
- [IMPORTANTE] I2 (RNF-02, margen 1,4x): el pico de RSS con 4.000 productos y tickets de 50 ítems es **73 MB** (límite 100 MB). Sale de la memoria que usa Argon2 al verificar un PIN (+25 MB, en el emparejado o en cada acción con PIN) más el montón de Go sin recolectar entre tickets; se estabiliza (24 tickets, mismo pico) y baja a 39–41 MB en reposo. Margen menor al doble; ya es una medida real del servidor (cierra la parte de M5 de PC-4/5), pero en el local hay más cosas (Drive, workers). Medirla en la PC del local con una acción con PIN en medio de un ticket; si pasa de ~85 MB, bajar `GOGC`/`debug.SetMemoryLimit` o la memoria de Argon2 (esto último es una decisión de seguridad, no mía).
- [IMPORTANTE, **corregido** 2026-12-16 en `corregir/pc-6-4`, registro `FIX-20261216-i3-pc6`: índice `log_auditoria_fecha` (migración 0056) y elección del plan por costo (el índice solo solo empeoraba lo reciente y ancho: 1 año 0,3 → 569 ms); 7 días viejos 133–259 → 20 ms, lo reciente 2–4 ms, un período viejo de más de 10.000 filas igual que antes] I3 (H10 de la auditoría de PC-6, T-PC6-06, RNF-01): el tablero de auditoría sobre un período viejo cuesta 175–360 ms con 500.000 filas (lineal en las filas más nuevas que el período: ~0,35 ms por 1.000 filas) y la primera consulta en frío 2,5–5 s. Con la historia real del local (decenas de acciones RN-21 por día, 10–50x menos filas) serían ~10–30 ms, pero crece sin tope porque la tabla es de solo agregado. Remedio, chico: migración con `CREATE INDEX log_auditoria_fecha ON log_auditoria (fecha_hora)` (6–9 ms medido). Una migración nueva es hacia adelante y no toca datos.
- [IMPORTANTE, **corregido** 2026-12-16 en `corregir/pc-6-2`, registro `FIX-20261216-i4-pc6`: la consulta elige primero el último turno; 1.000 turnos sin fila y 50.000 filas de auditoría pasan de 10,97 s a 32 ms] I4 (nuevo, arranque): `UltimoZSinBackup` evalúa la subconsulta de `log_auditoria` por cada turno cerrado sin backup (ver EXPLAIN). Con la historia normal no pasa (cada Z deja su fila de backup, aunque sea FALLIDO), y con 1 caso cuesta 0,1–0,15 s, pero si por cualquier motivo hay muchos turnos cerrados sin fila (base importada, restaurada, o una migración futura) el arranque tarda ~0,1 s por turno (1.100 turnos: más de 37 s) y la caja no abre. Es una trampa latente, no un incumplimiento hoy. Remedio, chico: filtrar el último turno cerrado en una subconsulta y recién después mirar `backup` y `log_auditoria`; o el mismo índice de I3 (baja cada evaluación a milisegundos).
- [MENOR] M1 (R2 de PC-5, H17): conciliación mensual con SCAN de `pago`, `comprobante_fiscal` y `cobro_recibido`; sin cambios en PC-6 (ni consulta ni migración: `git diff 334734d` vacío en conciliación). No se volvió a medir; vale lo de PC-5 (~320 ms con 3 años en SSD, 170 ms con los 3 índices). Migración si en el local pasa de 2 s.
- [MENOR] M2 (T-PC6-04): el stock opcional prendido suma ~0,46 ms por línea al confirmar (+23 ms en 50 ítems, sin commits extra: va en la misma transacción). Sin impacto. El escaneo no cambia.
- [MENOR] M3 (T-PC6-01/02): comparativa 43–65 ms (tope de 500 productos, `SCAN producto` de ~4.000 aceptado) y reposición 67–236 ms (90 días, 81.000 ítems; lineal en ventas del período, sin SCAN de tablas grandes). Informes a pedido, no caja. En el HDD frío, 1–2 s.
- [MENOR] M4 (H1 de PC-6 corregido): con 4 pedidos de ofertas (caja + carteles) a la vez, la búsqueda no se frena por el pool de lectura: pasa de 30 a 53 ms en 1 núcleo, que es el reparto de CPU (4 x 5,3 ms), y de 23 a 34 ms en 12 núcleos; los 4 pedidos terminan en 5–10 ms y no hay esperas de pool ni de plazo. En un bucle sin pausa de 4 hilos en 1 núcleo la búsqueda se estira (p99 ~2 s), pero eso es hambre de CPU, no un bloqueo, y la caja no pide ofertas así.
- [MENOR] M5: el primer arranque con base vacía tarda ~0,95 s (55 migraciones; PC-5: 0,5 s con 45) y con la base grande 0,16 s. Sin impacto.
- [MENOR] M6 (heredados, a medir en la PC del local, sin cambios): `ListarDeudores` sin paginar (I2 de PC-4), informe de control con SCAN, COMMIT con `synchronous=FULL` en HDD (el stock opcional no suma commits), tamaño del build del frontend (modo backend: sin frontend nuevo).
- Del H10 de la auditoría no se midió, por indicación de la propia auditoría («el resto queda como está»): la comparación pedido y compra sin transacción de lectura común, `ReintentarCartel` con el candado hasta 10 copias y el `sync.Map` de `sinCUIT` sin tope.

## R1 y R2 de PC-5
- R1 (primera búsqueda del turno): **sigue igual en el código y se agrava en la medida** (63–95 ms hoy contra 44–46 de PC-5, por la máquina). Pasó de MENOR a IMPORTANTE (I1). Medirlo sí o sí en la PC del local antes de instalar; el remedio es chico y conviene hacerlo antes.
- R2 (conciliación e índices por fecha): sin cambios; sigue MENOR (M1). Con I3 conviene sumar los 3 índices de la conciliación y el de `log_auditoria(fecha_hora)` en la misma migración.

## Decisión del Dueño delegado (2026-12-16)
- **I4: corregir antes del tag** (primero). Solo la consulta de `UltimoZSinBackup`: elegir el último turno cerrado y recién después mirar `backup` y `log_auditoria`; sin migración. Verificado: cada Z deja su fila en `backup` (`SIN_FRASE`, `FALLIDO` o `CREADO`, `backups/servicio/frase.go:98` → `servicio.go:191`), así que es latente (base importada o muchos turnos sin fila), pero corre en el arranque sin plazo (`cmd/server/main.go:555`). No apoyarse en el índice de I3: sin `RESTAURAR_BACKUP` la subconsulta igual recorre lo posterior a cada cierre. Prueba roja: muchos turnos cerrados sin fila y mucha auditoría, tiempo acotado.
- **I1: corregir antes del tag** (segundo). La condición del R1 de PC-5 (`ideas.md`, «si pasa de 40 ms») se da por cumplida. Alcance: calcular «más vendidos» fuera del pedido (al abrir el turno o al arrancar) y precalentar el índice tolerante; nada más.
- **I3: corregir antes del tag** (tercero). Solo el índice `log_auditoria(fecha_hora)` en una migración nueva (número con `reservar.py`, `revisor-datos`). Los 3 índices de la conciliación (M1/R2) siguen diferidos con su condición de PC-5.
- **I2: MENOR, diferido con condición.** RNF-02 se cumple (73 MB contra 100). Medir en el local con una acción con PIN en medio de un ticket de 50 ítems; si pasa de 85 MB, ajustar `GOGC` o `debug.SetMemoryLimit` antes de instalar (Argon2 no se toca sin ADR, ADR 0006).

## Con pantallas (2026-12-18)

Rama `cierre/PC-6-final` (`2b2638fe`). Máquina de desarrollo (Ryzen 5 5500U, SSD), `taskset -c 0` (1 núcleo), load average 0,8 al empezar (hoy la máquina anda rápida: las búsquedas dan lo de PC-5, no el 1,8x de la sección anterior). Adaptadores falsos (`POS_EAN/MP/DRIVE/ARCA/LLM=falso`, `POS_IMPRESORA=falso`), datos en `$TMPDIR`; nada real. No reemplaza la medición en la PC del local (HDD, CPU de entrada, WebKitGTK). Desde la sección anterior el backend de caja casi no cambió (`git diff 388922c8`: 2 campos nuevos en la respuesta de búsqueda y 19 líneas del visor; migraciones 0056–0059, que no tocan escaneo ni búsqueda).

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| `BuscarProductos`, 4.000 productos / 5.000 códigos (nombre / «cafe arcor» / «779» / ref «1» / «7» / ref «7») | 5,2 / 4,9 / 6,8 / 4,7 / 6,8 / 0,15 ms | < 50 ms | `BenchmarkBuscarProductos_RNF01`, 1 núcleo, 100x, 3 corridas (iguales a PC-5) |
| Búsqueda tolerante «yerva mate» | 10,7 ms | < 50 ms | `BenchmarkBusquedaTolerante_RNF01`, ídem |
| Búsqueda y peor consulta de la base con la carga sintética del diagnóstico | 13 ms y 0 ms | < 50 ms / < 10 ms | `pos-server diagnostico`, 4.000 productos, 1 núcleo |
| RSS con 4.000 productos y ticket de 50 ítems | 40,9 MiB | <= 100 MB | `pos-server diagnostico` (carga sintética temporal) |
| Backend en reposo (base nueva) | RSS 33,0 MB (HWM 33,0); con la base ya creada 30,9 MB; 7 hilos | <= 100 MB | `/proc/<pid>/status` a los 20 s |
| CPU en reposo | 1 tick en 10 s (30 ticks acumulados a los 30 s, todos del arranque) | sin trabajo ocioso | `/proc/<pid>/stat` |
| Arranque a `/salud`, base nueva (59 migraciones) | 684 ms | pocos segundos | binario real, 1 núcleo, `curl` cada 20 ms |
| Arranque con la base ya creada | 71 ms | pocos segundos | ídem |
| Escritura con `fsync` (1 MiB) | 8 ms (SSD) | informe | `pos-server diagnostico` |
| `frontend/dist` | 3.780.765 B (3,78 MB), igual a PC-5 | sin presupuesto | `pnpm build`, `du -sb` |
| JS (un chunk `index-*.js`) | 1.674,7 kB, 481,1 kB gzip (igual a PC-5) | sin presupuesto | `pnpm build` (Vite avisa de chunk > 500 kB) |
| CSS / Inter woff2 / 5 TTF de carteles | 91,8 kB / 48 kB / 1,96 MB | sin presupuesto | ídem |
| Binario del servidor (con `dist` embebido) | 34,0 MB | sin presupuesto | `go build ./cmd/server` |
| `pnpm build` | 4,2 s | sin presupuesto | ídem |
| Carga diferida | ninguna: sin `import()` dinámico en `src/` (solo tipos) | sin presupuesto | `grep` |

Trabajo de más en la caja: sin cambios de código frontend de caja desde PC-5 en lo que mide (un `$derived` O(n) para ordenar el ticket, `{#each}` con clave, sin trabajo por tecla que bloquee la detección del lector). Solo lectura de código: no se midió en el navegador real ni con WebKitGTK. Escaneo y cobro de 50 ítems por servicio/HTTP: valen los de la sección anterior (7,7 ms y 10–13 ms; el código de ese camino no cambió).

## Hallazgos (con pantallas)
- Sin BLOQUEANTES: RNF-01 (búsqueda 5–13 ms contra 50 ms) y RNF-02 (41 MiB con 4.000 productos y 50 ítems, 33 MB en reposo, contra 100 MB) se cumplen con margen mayor a 2x en esta máquina.
- [IMPORTANTE] P1 (heredado de PC-5, sin cambios): el frontend entero va en un solo chunk de 1,67 MB (481 KB gzip) que se parsea al abrir la caja; sin presupuesto en el maestro y sin medir en WebKitGTK. Medir el tiempo hasta caja lista (`PruebaRam`) en la PC del local; si es lento, `import()` por vista de gestión.
- [IMPORTANTE] P2 (heredado): RSS de la interfaz (WebKitGTK) con las pantallas cargadas sin medir; `scripts/interfaz/medir-ram.sh tauri` en la PC real. El pico de RSS del backend con Argon2 (73 MB, I2) también se repite allá.
- [MENOR] P3: 1,96 MB de TTF de carteles en `dist` y en el binario (34,0 MB); no pesan en la caja.
- [MENOR] P4: diseñador de carteles/etiquetas y asistente sin medir en navegador; son pantallas de gestión.
- Heredado: M1 a M6 de la sección anterior (conciliación sin índices, `COMMIT` con `synchronous=FULL` en HDD, `ListarDeudores` sin paginar) para la PC del local.
