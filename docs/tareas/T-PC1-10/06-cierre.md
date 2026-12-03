# Cierre — T-PC1-10 Caja I: ticket y escaneo

## Qué se hizo
- **CHANGELOG.md:** entrada de `T-PC1-10` en «Sin publicar» → «Agregado», en español rioplatense claro para el Dueño.
- **ADR 0012** (`docs/decisiones/0012-ventas-ticket-escaneo.md`, aceptada 2026-12-03) y su fila en `docs/decisiones/README.md`. Documenta: tabla `venta` e `item_venta` (`0006_ventas.sql`), columna `item_venta.unidades_por_pack` para packs/`RF-68`, persistencia de `Supr` sin `DELETE` físico mediante `cantidad_milesimas = 0` solo en `EnCurso` + auditoría `ITEM_BORRADO`, unicidad de un ticket `EnCurso` por `dispositivo_id` + `numero_ticket`, alta mínima atómica `CrearProductoConCodigoTx`, conexión real de `VentasRecientes` en `contabilidad` reemplazando `SinVentas{}` y audio local Web Audio API compatible con CSP `'self'`.
- **CLAUDE.md:** sin cambios (sin dependencias nuevas ni cambios de stack; no hace falta regenerar adaptadores).
- **`config/atajos.json` y ayuda `H`:** sin cambios (`T-PC1-11`).
- **Documento maestro (`docs/analisis-funcional.md`) y plan (`docs/PLAN_IMPLEMENTACION.md`):** sin cambios en esta fase. Queda anotado como posible propuesta futura sumar `int unidades_por_pack` a `ITEM_VENTA` en 7.2 si el Dueño desea reflejarlo en el maestro.

## Qué quedó fuera
- Modos formales Escaneo / Búsqueda / Modal con indicador, `config/atajos.json`, ayuda `H` y detección por velocidad del lector (`RN-15` completo) → `T-PC1-11`.
- Panel lateral derecho (Más usados + categorías), `Alt+1`…`Alt+5`, botones de genéricos `01`–`09` y pesables `100`–`399` → `T-PC1-12`.
- Búsqueda `A`/`M`/`B` y consultor `V` → `T-PC1-13`.
- Tickets en espera `F3`/`Q` (`Pausada`) → `T-PC1-14`.
- Clientes y cuenta corriente → `T-PC1-15`.
- Cobro (`Espacio`), `Confirmada` + outbox e impresora TM-T20 → `T-PC1-16` / `T-PC1-17`.
- Movimientos/cierres (`T-PC1-18`) y ajustes/devoluciones (`T-PC1-19`).

## Evidencia resumida (`05-verificacion.md`)
- `make test`: Go 36 paquetes / 2.548 `PASS` (0 fallas, 0 omitidas), Vitest 15 archivos / 649/649 en verde, `medir-ram_test.sh` 9/9 `ok`.
- `make lint`: `go vet`, `staticcheck`, `CGO_ENABLED=0 go build ./...`, `eslint` y `svelte-check` con 0 errores y 0 advertencias.
- `make test-e2e`: Playwright 24/24 en verde (`caja-ticket.spec.ts` 4/4, `caja-apertura.spec.ts` 10/10, `offline.spec.ts` 1/1, resto 9/9).
- `guardarrailes.py --base d04b6561aab6a9769a665bf8cc7bf5c1e64c7d54`: 0 errores (1 aviso preexistente en `backend/cmd/server/inicio.go:169`).
- `trazabilidad.py --tarea T-PC1-10 --estricto`: 10/10 (`RN-20`, `RF-60`, `RF-68`, `RF-05`, `RF-31`, `RF-01`, `RF-20`, `RF-63`, `CP-01`, `CP-02`).
- Revisión F4 (Ronda 2): todos los revisores (`alcance`, `caja`, `seguridad`, `dinero`, `datos`) en **APROBADO** sin hallazgos pendientes.

## Entrada de CHANGELOG
```markdown
- T-PC1-10: con la caja abierta, ya podés armar el ticket escaneando o escribiendo códigos (y todavía no se cobra, no se imprime ni se ve el panel lateral: eso llega en las próximas tareas).
  - **Escaneo y multiplicador `N*`:** escribís un código de barras o una referencia y `Enter` lo agrega al ticket. Podés anteponer un multiplicador entero de `1` a `1000` (por ejemplo `3*` y luego el código, o `3*779...` junto). `Esc` limpia lo escrito y el multiplicador.
  - **Agrupación y packs:** si cargás el mismo producto más de una vez en el ticket, aunque haya otros artículos en el medio, se suma en una sola línea (salvo si cambia el precio o es un pack con precio propio). Los códigos de pack sin precio propio suman sus unidades al precio unitario; los packs con precio propio entran como una línea de pack exacta y suman todas sus unidades al contador.
  - **Genéricos `01` a `09`:** al escribir `01`–`09` + `Enter` se abre un recuadro para cargar el importe (mayor a `$0`) y `Enter` lo suma al ticket (`Esc` o `Alt+V` cancelan). Los códigos `100` a `399` avisan que los pesables llegan en una próxima versión, sin tocar el ticket.
  - **Vista del ticket y `Supr`:** arriba ves destacado en grande el último ítem tocado, abajo el contador total de unidades y el total a cobrar. Con `↑` y `↓` elegís una línea y con `Supr` restás de a 1 unidad (si quedaba 1, sale del ticket); cada `Supr` queda anotado en la auditoría sin pedir PIN.
  - **Código inexistente y alta rápida:** si un código no existe, suena una alerta, el ticket queda intacto y aparece «Ese código no existe.» con el botón **Crear producto ahora**. Ahí cargás nombre, precio de venta, categoría (viene «General» elegida) y, si querés, marca y costo; al confirmar con `Enter`, crea el producto y lo agrega al ticket (respetando `N*` si había).
  - **Persistencia sin internet y Más usados:** el ticket en curso se guarda en la base en cada cambio (sin conexión), así que sobrevive si recargás la pantalla o reiniciás el programa. Además, al abrir la caja la lista de «Más usados» ya se calcula con las ventas reales registradas.
```

## Mensaje de commit propuesto
```text
T-PC1-10: ticket en curso, escaneo y alta rápida
```
(48 caracteres.)

Archivos del commit: los de `T-PC1-10` (migración `0006_ventas.sql` y pruebas, `catalogo/`, `contabilidad/adaptadores/sqlite/ventas*`, `pos/`, `modulos_test.go`, `cmd/server/`, `frontend/` de ticket/audio/teclado/modales, `docs/tareas/T-PC1-10/`, `docs/decisiones/0012-ventas-ticket-escaneo.md`, `docs/decisiones/README.md`, `CHANGELOG.md` y la tilde en `docs/PLAN_IMPLEMENTACION.md` tras la aprobación del Dueño). **No** incluir los archivos preexistentes sin seguimiento (`backend/server` y `testdata/starpos/VENTAS_*.csv`).

## Notas para tareas siguientes
- **`T-PC1-11` (modos de teclado y lector):** en `ModalProductoRapido.svelte`, `Enter` sobre `<select>` de categoría hoy confirma el modal (`"General"` ya viene preseleccionada); evaluar comportamiento junto con la detección por ráfaga del lector dentro del modal (`CP-38`) y trasladar los atajos escritos a mano en `teclado/caja.ts` hacia `config/atajos.json` + ayuda `H`.
- **`T-PC1-12` (panel lateral y pesables):** el dominio `pos` ya contempla `PESABLE` en el contador `Unidades()` (`HU-18`, 1 unidad por línea) y `01`–`09` ya funcionan por teclado; falta el panel lateral derecho, botones rápidos y recuadro de pesables `100`–`399`.
- **`T-PC1-15` y `PC-5`:** en `0006_ventas.sql`, `venta.cliente_id` y `item_venta.oferta_id` quedaron sin `REFERENCES` por orden de migraciones; agregar control o migración correspondiente cuando existan `cliente` y `oferta`.

## Pasos [Persona]
El plan no marca pasos `[Persona]` para `T-PC1-10`. Verificación manual sugerida para el Dueño (`05-verificacion.md`):
1. Levantá el entorno local con `make dev` (si nunca configuraste el PIN del Dueño en la base de desarrollo, corré antes `make dev-pin`) y abrí `http://127.0.0.1:5173/`.
2. Emparejá la pantalla si lo pide y abrí la caja tocando `F` (por ejemplo, fondo fijo `20000` + `Enter`).
3. **Probar `CP-01`:** escribí `3*<codigo>` + `Enter`, luego `02` + `Enter` + `1500` + `Enter`, luego `<codigo>` + `Enter` → una sola línea agrupada `x4`, línea `Pan $1.500`, último ítem destacado en grande, contador en `5` unidades y total actualizado al instante (`< 300 ms`).
4. **Probar `CP-02`:** escribí un código inexistente (ej. `7799999000088`) + `Enter` → alerta sonora, mensaje «Ese código no existe.» + botón **Crear producto ahora** sin borrar el ticket; creá el producto y confirmá con `Enter` → se agrega al ticket.
5. **Probar `↑`/`↓` y `Supr`:** mové la selección y tocá `Supr` → resta de a 1 unidad (o desaparece si era `x1`) y queda auditado.
6. **Probar recuperación (`RF-05`):** recargá la página o reiniciá `make dev` con el ticket `EnCurso` → al volver, el ticket sigue intacto.

## Aprobación
- Pendiente de aprobación del Dueño (Parada 2).
