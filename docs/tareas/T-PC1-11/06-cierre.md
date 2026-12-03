# Cierre — T-PC1-11 Caja II: modos de teclado y lector

Fase F6 (documentación) hecha por `documentador`. Cierre aprobado por el Dueño en la Parada 2 (2026-12-03).

## Qué se hizo
- **Pantalla:** indicador de modo (ESCANEO, BÚSQUEDA, MODAL) siempre visible; pie con «H Ayuda».
- **Mapa de teclas:** `config/atajos.json` (sección 5 más `Alt+1…5`), validado al arrancar. Falta → teclas de fábrica con aviso en el registro; inválido → el programa no arranca y nombra la acción.
- **Ayuda `H`:** generada desde el mapa, con teclas fijas, eliminadas y reservadas. Lo que no existe aparece «Próximamente» o «Desde PC-x».
- **Búsqueda `A`, `M`, `B`:** recuadro vacío (CP-25). Las letras escriben y no disparan comandos; `Esc` o `Alt+V` vuelven.
- **Lector por velocidad:** destino según RN-15 (ticket, campo Código de «Crear producto ahora», o ignorado con sonido y aviso). Sin turno, aviso propio.
- **Protección para letras:** una letra a menos del umbral de la anterior no es comando (CP-38 y revisión).
- **API:** `GET /api/caja/teclado` (sesión y origen, solo lectura).
- **Documentación:** ADR 0013 (y fila en el índice), propuesta 0004 (índice en el README de propuestas), entrada de CHANGELOG, `testdata/README.md` con `teclado/`.
- **Verificación (05):** `make test` (Go 2635, Vitest 848), `make lint` y `make test-e2e` (41/41) en verde. Trazabilidad 5/5 (RN-15, RF-27, CP-25, CP-37, CP-38). Guardarraíles sin errores.

## Qué quedó fuera
- Resultados de `A`, `M`, `B` y consulta de precio `V` (T-PC1-13).
- Panel lateral, pestañas `Alt+1…5` y pesables (T-PC1-12).
- `Q` y `F3` (T-PC1-14); `W` y `Alt+W` (T-PC1-15).
- Cobro real, billetes y E2E de CP-37 con cobro (T-PC1-16); `P` (T-PC1-17).
- `R`, `Y`, `Alt+I`, `F2`, `X`, `Z`, `F6` (T-PC1-18); `E`, `D`, `G`, `F11` (T-PC1-19).
- Edición del mapa desde la pantalla (T-PC1-24).
- `C`, `U`, `Alt+S`, `K` (etapas posteriores).
- Lectores con un sufijo distinto de `Enter`.
- Prueba del lector real en Mint con Tauri (precisión de `timeStamp` en WebKitGTK sin medir).

## Entrada de CHANGELOG
Ya está escrita en `CHANGELOG.md`, en «Sin publicar → Agregado», encima de T-PC1-10.

## Mensaje de commit propuesto
```text
T-PC1-11: modos de teclado, ayuda H y lector por velocidad

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Archivos a incluir en el commit
Todo lo siguiente está en el árbol de trabajo, sin commitear.

Modificados:
- `backend/cmd/server/main.go`
- `frontend/e2e/ayudas.ts`
- `frontend/e2e/caja-apertura.spec.ts`
- `frontend/e2e/caja-ticket.spec.ts`
- `frontend/src/components/ModalProductoRapido.svelte`
- `frontend/src/stores/ticket.svelte.ts`
- `frontend/src/stores/ticket.svelte.test.ts`
- `frontend/src/teclado/caja.ts`
- `frontend/src/teclado/caja.test.ts`
- `frontend/src/teclado/teclasVerificar.ts`
- `frontend/src/teclado/teclasVerificar.test.ts`
- `frontend/src/views/CajaPC.svelte`
- `testdata/README.md`
- `CHANGELOG.md`
- `docs/decisiones/README.md`
- `docs/propuestas/README.md`

Sin seguimiento (nuevos):
- `backend/cmd/server/teclado_test.go`
- `backend/internal/shared/atajos/` (completo: `atajos.go`, `atajos_test.go`, `catalogo.go`, `catalogo_test.go`, `http.go`, `http_test.go`)
- `config/atajos.json`
- `testdata/teclado/` (`catalogo.json`)
- `frontend/e2e/caja-modos.spec.ts`
- `frontend/src/components/AvisoLector.svelte`, `IndicadorModo.svelte`, `ModalAyuda.svelte`, `PanelBusqueda.svelte`
- `frontend/src/lib/colaSerial.ts`, `colaSerial.test.ts`, `teclado.ts`, `teclado.test.ts`
- `frontend/src/stores/teclado.svelte.ts`, `teclado.svelte.test.ts`
- `frontend/src/teclado/acciones.ts`, `lector.ts`, `lector.test.ts`, `lectorDom.ts`, `mapa.ts`, `mapa.test.ts`, `modos.ts`, `modos.test.ts`
- `docs/decisiones/0013-atajos-modos-lector.md`
- `docs/propuestas/0004-aviso-lector-fuera-del-cobro.md`
- `docs/tareas/T-PC1-11/` (archivos 00 a 06 y `ESTADO.md`)

**Excluir:**
- `backend/server` (binario sin seguimiento, preexistente).
- `testdata/starpos/VENTAS_CABECERA_2026-11-27-135454.csv`, `VENTAS_DETALLE_2026-11-27-135454.csv`, `VENTAS_DETALLE_CABECERA_2026-11-27-135454.csv`, `VENTAS_PIE_2026-11-27-135454.csv` (preexistentes, sin seguimiento).
- `docs/PLAN_IMPLEMENTACION.md`: **todavía no**. La tilde de T-PC1-11 va después de la aprobación del Dueño (F7).
- `docs/analisis-funcional.md`: no se toca.
- `CLAUDE.md` y `AGENTS.md`: sin cambios en esta tarea.

## Desvíos visibles pendientes de aprobación (Parada 2)
| # | Desvío | Dónde se ve | Decisión |
| :--- | :--- | :--- | :--- |
| 1 | «Todavía no está disponible.» usa el aviso ámbar de caja (el de «La caja ya está abierta.»), que se cierra con `Esc`. | Pantalla, al tocar una tecla de etapa posterior | Aprobar o pedir otro aviso |
| 2 | «Esperá un momento y volvé a escanear.» (texto no fijado en el plan) para una lectura que llega mientras se confirma «Crear producto ahora», o con la cola llena (20 lecturas), con sonido de error. | Pantalla, solo en esos casos | Aprobar el texto |
| 3 | Una lectura que empieza con `A`, `M`, `B`, `H` o `F` ejecuta el comando de la primera letra (límite de ADR 0013 y CHANGELOG). El código no se carga. | Pantalla y CHANGELOG | Aprobar el límite, o pedir una corrección |
| 4 | Propuesta 0004: textos de los avisos fuera del cobro y aviso sin turno | Pantalla | Aprobar la propuesta; si se aprueba, se aplica en un commit aparte con `POS_DOC_APROBADO=1` |

Desvíos no visibles, para registro (la lista completa está en `03-implementacion.md`):
- `F5` no figura en `Bloqueadas()` porque es el billete de $1.000 (RF-67). La recarga del navegador sigue bloqueada (`teclado/bloqueo.ts`), así que se cumple la sección 5; solo no aparece en esa lista de la ayuda.
- `caja.test.ts`: `V` pasa de `ninguna` a `no_disponible` con turno abierto (el resultado anterior cambia porque `V` ya es una tecla del mapa sin implementar).
- Pruebas de proceso en `cmd/server/teclado_test.go` en vez de `main_test.go`.
- `ValidarUmbral` y las constantes de rango se agregaron a `shared/atajos` (fuera del contrato del plan).
- Con el mapa sin cargar, el umbral es 50 ms.
- Un E2E con `H` deja una pausa de 120 ms entre dos `H` (las dos teclas de letra a menos de 50 ms son una ráfaga).
- Ayudas de datos de caja movidas de `caja-ticket.spec.ts` a `e2e/ayudas.ts` (sin cambio de aserciones).

## Notas para tareas siguientes
- **T-PC1-12 (genéricos, panel lateral, pesables):**
  - Encolar `{codigo, multiplicador}` en la cola de lecturas y consumir el `N*` solo si la cola acepta la lectura (hallazgo 9 de la revisión, ronda 2).
  - Las zonas del ticket que no son filas (ítem destacado, total, encabezados) dejan el foco fuera del campo. Devolver el foco al campo al tocarlas (ronda 2).
  - Agregar cada acción nueva a `ACCIONES_IMPLEMENTADAS` (`teclado/acciones.ts`), o la ayuda seguirá diciendo «Todavía no está disponible.».
  - `Alt+1…5` ya están en el mapa (`panel_pestana_1…5`). Van a cambiar de pestaña cuando llegue el panel, en esta tarea.
- **T-PC1-13 (búsqueda y consultor):**
  - Reemplazar el texto «Los resultados llegan en una próxima versión.» de `PanelBusqueda.svelte` por los resultados.
  - `V` (consultor) pasa de «Todavía no está disponible.» a su acción; actualizar el caso de `caja.test.ts` que hoy espera `no_disponible`.
  - CP-25 queda parcial hasta que lleguen los resultados.
- **T-PC1-16 (cobro):**
  - El E2E de CP-37 con cobro real va en esta tarea. El aviso de cobro «Terminá el cobro antes de escanear» ya existe y se cubre en Vitest (`modos.test.ts`).
  - Los billetes `F5`…`F8` y `J` ya están en el mapa como acciones `billete_*` y `justo` del modo cobro. Hoy no hacen nada.
  - El rechazo en el backend de agregar ítems con un cobro abierto (RN-15) no está hecho.
- **T-PC1-19 (ajustes, devoluciones y anulaciones):**
  - Hallazgo 13 de la revisión (seguridad): al sumar campos de contraseña o PIN, el detector de lector tiene que excluir `type="password"`.
  - `E`, `D`, `G` y `F11` ya están en el mapa; implementarlas las pasa a `ACCIONES_IMPLEMENTADAS`.

## Pasos manuales (no son [Persona] del plan)
La tarea no tiene pasos [Persona]. Antes del commit, conviene que el Dueño haga la prueba del *Acepta* de `05-verificacion.md`:
1. `make dev-pin` (si no hay PIN cargado), después `make dev`. Abrir `http://127.0.0.1:5173/` y emparejar.
2. Sin turno, escanear: error y «Abrí la caja con F antes de escanear.».
3. `F`, `20000`, `Enter`: turno abierto, indicador ESCANEO.
4. CP-38: `999999` + `Enter`, «Crear producto ahora», escribir en Nombre y escanear: Código toma la lectura, Nombre intacto, no confirma. Completar precio y `Enter`.
5. CP-01: `3*`, escanear, `02` + `Enter` + importe + `Enter`, escanear de nuevo: una línea ×4 de Pan.
6. CP-25: `M`, escribir `Rexona`: queda en Buscar, sin comandos. Escanear: suma y la búsqueda sigue. `Esc`. Repetir con `A` y `B`.
7. CP-37: `02` + `Enter` y escanear: error, «Cerrá esta ventana antes de escanear.», importe vacío, total igual.
8. `H`: ayuda completa; escanear con ella abierta se ignora; cerrar con `H` o `Esc`.
9. `V`: «Todavía no está disponible.»; `Esc`.

Opcional: repetir los pasos 4 a 7 con el lector real en Mint con Tauri (precisión de `timeStamp` sin medir).

Después de la aprobación, el orquestador (F7) tilda T-PC1-11 en `docs/PLAN_IMPLEMENTACION.md` y agrega la tilde de la tarea.

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó (2026-12-03): cierre, desvíos visibles y propuesta 0004. Commit: `T-PC1-11: modos de teclado, ayuda H y lector por velocidad`.
