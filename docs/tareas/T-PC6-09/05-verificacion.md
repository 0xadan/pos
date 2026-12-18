# Verificación — T-PC6-09 (Asistente IA: borradores)

Commit base: `56f8e61` · Verificado sobre: HEAD `7325965` (árbol limpio) · Fecha: 2026-12-16 · Modo backend

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` (2.ª corrida, con código de salida) | ✅ exit 0 · 101 paquetes Go «ok» · Vitest 122 archivos / 3669 pruebas OK · Python 71 OK · 5 min 40 s |
| `make lint` | ✅ exit 0 · go vet (+ tag e2e) · staticcheck · `go build` sin CGO · eslint · svelte-check 924 archivos, 0 errores, 0 avisos · 48 s |
| `make test-e2e` (completa, 3 partes) | ✅ exit 0 · parte 1/3: 179 OK (6.4 min) · parte 2/3: 133 OK (9.5 min) · parte 3/3: 151 OK (8.0 min) · **463 pasaron, 0 fallas** · 10 min 22 s (esperó el candado de otro carril) |
| `guardarrailes.py --base 56f8e61` | ✅ exit 0 · 59 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC6-09` | ✅ exit 0 · RF-83 (9 archivos), RN-24 (40), CP-54 (10), HU-23 (5) · «Cubiertos: 4/4» |

Cobertura de CP-53..57 (grep de IDs citados en pruebas): CP-53 en 5 archivos, CP-54 en 11, CP-55 en 3, CP-56 en 3, CP-57 en 2. El script de trazabilidad solo lista los IDs declarados en el plan (RF-83, RN-24, CP-54, HU-23).

Pruebas de mutación (riesgo alto, `04-revision.md`): 6 mutaciones, 0 sobrevivientes.

## Definición de terminado
- [x] Descripción y criterio *Acepta*: `02-plan.md` cubierto por las pruebas de la tanda 2 (borradores, HU-23, CP-54 a CP-57, HTTP); `make test` y e2e en verde.
- [x] Gherkin de PC-6 de esta tarea: trazabilidad 4/4 (ver arriba).
- [x] RF/CP citados en pruebas: `trazabilidad.py` 4/4.
- [x] Pruebas de dominio y adaptador falso del LLM (`POS_LLM=falso`/`httptest`): ver `04-revision.md` y los paquetes de `compras_ia`.
- [x] Riesgo alto: 6 mutaciones, 0 sobrevivientes (`04-revision.md`, `ESTADO.md`).
- [x] `make test` verde (101 paquetes Go, 3669 Vitest, 71 Python). `make lint` verde. `make test-e2e` verde (463).
- [x] Ninguna prueba usa ARCA producción, MP real, impresora real ni Gemini real (`02-plan.md` línea 93).
- [x] `guardarrailes.py` 0 errores.
- [x] Sin teclas nuevas: `config/atajos.json` y `frontend/src/teclado/` sin cambios desde la base. Ayuda `H` sin cambios.
- [x] `CHANGELOG.md`: entrada «T-PC6-09» en «Sin publicar».
- [x] ADR `docs/decisiones/0073-asistente-borradores.md` presente.
- [x] Propuesta `docs/propuestas/0048-asistente-borradores-7-2.md` presente (aprobación del Dueño pendiente; no bloquea).
- [x] `FRONTEND-PENDIENTE.md` (sección T-PC6-09): rutas y pantalla diferida anotadas.
- [x] Contrato de la API (`02-plan.md`) vs código: las 8 rutas existen (`/api/asistente/mensajes`, `/api/compras/boleta/lecturas/{id}`, `/api/compras/boleta/confirmar`, `/api/etiquetas/imprimir`, `/api/ofertas/{id}/activar`, `/api/ofertas/{id}/cartel.pdf`, `/api/pedidos/{id}/enviar`, `/api/asistente/estado`).
- [x] Maestro `docs/analisis-funcional.md` sin cambios (`git diff` vacío desde la base).
- [x] Árbol limpio, sin archivos fuera de `docs/tareas/T-PC6-09/`.
- [x] Registro `docs/tareas/T-PC6-09/` completo (01, 02, 04, 05, 06, ESTADO).

## Criterio *Acepta* — prueba manual para el Dueño
- N/A. La pantalla no está hecha (modo backend): se prueba por la API, no con pasos manuales. El Dueño no pide pruebas manuales de tareas cerradas.
- Cuando el Dueño pida la pantalla: se hace en el orden `modo: diseno` → `/pos:disenar` → `modo: frontend`.

## [Persona] pendiente
- (ninguno para esta tarea) · Decisión del Dueño, no bloquea: aprobar o rechazar la propuesta 0048 (06-cierre.md).

## Veredicto
**LISTO PARA CERRAR**. Falta solo la parada de cierre del Dueño delegado (Parada 2), según `ESTADO.md`.


## Pantalla (modo frontend, 2026-12-18)
- `make test-frontend` (Vitest 5675 en 240 archivos, eslint, svelte-check): verde.
- `make test`: 104 paquetes Go `ok` y 0 `FAIL`, Vitest 5674 (240 archivos), Python 77: verde. `make lint`: `go vet`, `go vet -tags e2e`, `staticcheck`, eslint y svelte-check sin errores ni avisos (0 errores, 0 avisos sobre 1314 archivos).
- `make test-e2e` de las specs afectadas (`asistente-borradores`, `asistente`, `asistente-diseno`, `compras-boleta`, `compras`, `productos-etiquetas`, `ofertas`, `caja-ofertas`, `gestion-revision`): 84 pasaron, 1 salteada. `asistente-borradores` + `asistente` repetidas después de las últimas correcciones: 10/10 (una corrida intermedia mostró 1 falla suelta de `asistente.spec.ts` que no se repitió en dos corridas siguientes).
- HU-23 @PC-6 de punta a punta (adjuntar, «Cargala», «A revisar», revisar, guardar, «✓ Cargada», «Ver compra»), CP-54 visual, marcas «La armó el asistente» y CP-56.
- Falla suelta: en la primera corrida de `asistente-borradores` + `asistente` (después de las correcciones de la revisión) falló una prueba y «1 did not run»; no quedó guardado el nombre. Repetida: `asistente-borradores` + `asistente` 10/10, y con `asistente-diseno` y `ofertas` 25/25 (1 salteada) tras los ajustes de la comparación; antes, 84/84 con las afectadas completas. No toca el foco de `volver()`: el modal sobre modal solo corre en «Ver imagen» y «Cartel», que ninguna spec abre.
- Comparación con el lienzo: la hizo `disenador` (trabajo C) con 14 capturas de la app contra los renders (`../pos-rediseno/T-PC6-09/app/`); ver `04-revision.md` → «Comparación con el lienzo».
