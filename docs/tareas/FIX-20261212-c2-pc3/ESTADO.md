# Estado — Corrección C2 de PC-3 (`CAJERO-PC-3.md`, tabla en `AUDITORIA-PC-3.md`)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Mergeada a `main`. Sigue: H3 (`corregir/pc-3-3`) |
| Rama | `corregir/pc-3-2` |
| Commit base | `75038c3` |
| Riesgo | bajo (solo interfaz: botones que llaman a funciones existentes; sin backend, datos ni estados) |
| Requisitos | ADR 0028 (interfaz gráfica), RF-21, RF-44 (cliente y cobro de cuenta), RF-33 (consultar ventas) |
| Tarea de origen | T-PC3-04 / T-PC3-06 (entradas nuevas de PC-3 sin control gráfico) |

## Qué era
Solo con mouse o táctil no se podía consultar ventas (`Alt+T`: reimprimir factura, NC, devoluciones), cobrar una cuenta corriente (`Alt+W`) ni asignar un cliente (`W`) a un ticket sin cliente: el botón «Cambiar (W)» aparece recién cuando ya hay uno.

## Plan (corto; lo fijó el Dueño delegado en el triage de `AUDITORIA-PC-3.md`, fila 2)
Solo esas tres entradas visibles, sin rediseño ni los menores de 44 px. Toca 1 archivo de código (`CajaPC.svelte`) + 1 e2e.

## Arreglo
- `frontend/src/views/CajaPC.svelte`: fila de tres botones (`min-h-11`, `tabindex="-1"`) debajo de Seña/Envase: «Asignar cliente (W)» (solo sin cliente y con fiado habilitado), «Cobro de cuenta (Alt+W)» (con fiado habilitado) y «Consultar ventas (Alt+T)». La tecla de cada etiqueta sale de `config/atajos.json`. Llaman a las mismas funciones que los atajos.
- Ronda 1 (revisor de caja, importante): `abrirModalCliente` y `abrirModalCobroCC` ahora cortan con `if (modalAbierto) return`, igual que `abrirModalConsultarVentas`, para que un toque no abra un modal encima de otro. Por teclado no cambia nada (con un modal abierto `caja.ts` nunca devuelve esas acciones).

## Pruebas
- e2e táctil `clientes: C2 de PC-3 — botones táctiles para asignar cliente, cobro de cuenta y consultar ventas` (`frontend/e2e/caja-clientes.spec.ts`, `hasTouch`): mide ≥ 44 px, abre y usa cada modal con `tap()`. Rojo antes del arreglo (4 passed, 1 failed: `boton-asignar-cliente` no visible); verde después.
- Tras la guarda: `make test-e2e SPEC="e2e/caja-clientes.spec.ts e2e/caja-cobro.spec.ts"` 14/14.
- `make test` exit 0 (Go sin FAIL, Vitest 1978/1978). `make lint` ok (eslint, svelte-check 0/0, go vet, staticcheck).
- La suite e2e entera se corre una vez en el paso 6 del cierre de PC-3, después de las 4 correcciones.

## Revisión (ronda 1)
- `revisor-caja`: 0 bloqueantes. 1 importante (guarda `modalAbierto`) → corregido. Menores: sin turno `Alt+T` no tiene botón (fuera de «solo esas tres entradas»; anotado en `docs/ideas.md`); e2e sin el caso fiado apagado (anotado).
- `revisor-alcance`: 0 bloqueantes. Importantes: CHANGELOG, este registro y la fila 2 de `AUDITORIA-PC-3.md` → hechos. Paridad con fiado: confirmada (`W` y `Alt+W` dan `no_disponible` con fiado apagado; los botones se ocultan).

## Cierre
- Veredicto del Dueño delegado (cierre): **APROBADO**. Comprobó por su cuenta la guarda `modalAbierto` en las tres funciones, la paridad con fiado apagado y corrió svelte-check y eslint. Menor anotado en `docs/ideas.md` (doble toque mientras carga las cuentas en `abrirModalCobroCC`).
- Mensaje de commit: `T-PC3-04: corrige la caja sin botones para asignar cliente, cobro de cuenta y consultar ventas`.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | autónomo | reproducir | e2e táctil en rojo (botón ausente). |
| 2026-12-12 | autónomo | arreglar | Fila de 3 botones; e2e verde. |
| 2026-12-12 | revisores | revisar | caja (1 importante, corregido) y alcance (docs, hechos). |
| 2026-12-12 | Dueño delegado | cierre | APROBADO. Commit y merge `--no-ff` a `main`. |
