# Verificación — T-PC6-03 Agenda de proveedores

Commit base: `d49bb7152b8989ff35ca0d810c7c56e3462975c4` · Verificado sobre: `c7c6933` (árbol limpio) · Fecha: 2026-12-16 · Modo: backend

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 101 paquetes `ok`, 0 fallas · Vitest: 122 archivos, 3669 pruebas pasadas · kit de agentes (unittest): 71 pruebas OK |
| `make lint` | ✅ `go vet` (con y sin tag e2e), staticcheck, build CGO=0, eslint, svelte-check: 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` (entera, 3 partes) | ✅ 463 pasadas, 0 fallidas (parte 1: 179 · parte 2: 133 · parte 3: 151) |
| `guardarrailes.py --base d49bb71` | ✅ 37 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC6-03` | ✅ RF-43, RF-90, CP-71 cubiertos (3/3) |

Regresión de contrato: `POST /api/compras` y `POST /api/compras/boleta/confirmar` cambian aditivamente (`pedido_id` opcional) y las suites e2e de caja pasan completas.

## Contrato de la API vs. código
Las 16 rutas de `02-plan.md` → «Contrato de la API» existen en el código (`GET/POST /api/pagos-pendientes…`, `GET /api/pagos-pendientes/avisos`, `GET /api/pedidos/{id}/comparacion`, `POST /api/pedidos/{id}/recibido|anular`, `POST /api/compras` y `/boleta/confirmar`). Sin diferencias.

## Definición de terminado (`.agents/checklists/terminado.md`)
**Requisitos**
- [x] Descripción y *Acepta*: `TestAvisosPagos_VenceMananaRF43` (`backend/internal/catalogo/dominio/pago_pendiente_test.go`) y CP-71 (`comparacion_pedido_test.go`, `TestCompararPedido_FaltantesHU14_CP71`).
- [x] Gherkin de la etapa: N/A. No hay escenario Gherkin de pagos pendientes (`01-analisis.md`); la pantalla de HU-14 queda diferida (`FRONTEND-PENDIENTE.md`).
- [x] Cada RF/CP con prueba que lo cita: trazabilidad 3/3.

**Pruebas**
- [x] Dominio de tabla: `pago_pendiente_test.go`, `comparacion_pedido_test.go`.
- [x] Adaptador falso: N/A, la tarea no toca ARCA, MP, terminal, balanza, impresora, LLM ni Drive.
- [x] Riesgo alto, `revisor-pruebas`: 7/7 mutaciones muertas (`04-revision.md`).
- [x] `make test` en verde (ver arriba).
- [x] `make lint` en verde.
- [x] `make test-e2e` en verde (463/463).
- [x] Ninguna prueba usa ARCA producción, MP real ni la impresora real (las pruebas usan adaptadores falsos y temporales).

**Reglas**
- [x] Importes `int64` y formato solo en `FormatearPantalla` (revisión dinero: 0 bloqueantes).
- [x] Operaciones externas: N/A, la tarea no llama a sistemas externos.
- [x] Efectos por outbox: N/A, sin efectos posteriores (contrato: sin eventos WebSocket ni outbox).
- [x] Funciona sin internet: sí, no depende de red.
- [x] RN-21 y PIN: solo Dueño (403 al Cajero), sin PIN, según contrato; `revisor-seguridad` 0 bloqueantes.
- [x] Sin secretos: `guardarrailes.py` 0 errores.
- [x] Tablas de registro solo agregado: migración 0051 con triggers y sin `DELETE` (`agenda_proveedores_test.go`).
- [x] Backend en `127.0.0.1`: sin cambios en la configuración de red (N/A en el diff).
- [x] `guardarrailes.py` sin errores.

**Documentación**
- [x] Atajos y ayuda `H`: N/A, sin teclas nuevas (pantalla diferida).
- [x] `CHANGELOG.md`: entrada de T-PC6-03 (línea 7).
- [x] ADR: `docs/decisiones/0069-agenda-proveedores-pagos-pendientes.md` y propuesta `docs/propuestas/0044-pago-pendiente-proveedor-7-2.md`.
- [x] Ninguna skill ni rol contradice el ADR: sin cambios detectados en `.agents/`.
- [x] Documento maestro sin cambios: `git diff d49bb71 HEAD -- docs/analisis-funcional.md` vacío.
- [x] Registro `docs/tareas/T-PC6-03/`: 01 a 04 y 06 presentes; 05 es este archivo.

Observación menor (no bloquea): el plan nombra `TestMigracion0049_CompraPedidoYPagosPendientes`; en el código son dos pruebas (`TestMigracion0049_CompraPedido` y `TestMigracion0049_PagosPendientes`). La cobertura es la misma.

## Criterio *Acepta* — prueba manual (opcional, vía API)
Con `make dev` (sesión del Dueño): `POST /api/pagos-pendientes` con `vence` = mañana (fecha `AAAA-MM-DD` local), luego `GET /api/pagos-pendientes/avisos`.
Debería ver: un aviso `advertencia` «Vence mañana el pago a <Proveedor>: $ …». Con un Cajero, el mismo `GET` da `403 sin_permiso`.
La prueba automatizada ya lo cubre; no es requisito para cerrar.

## [Persona] pendiente
- (ninguno; `06-cierre.md` lo confirma)

## Veredicto
**LISTO PARA CERRAR**. Todo en verde: 0 fallas en `make test`, lint sin errores, e2e 463/463, guardarraíles 0 errores, trazabilidad 3/3.

## Verificación de la pantalla (modo frontend, 2026-12-18)
- `make test`: exit 0 — Vitest 5660 (242 archivos), Go 104 paquetes ok, kit de agentes en verde.
- `make lint`: eslint y svelte-check 0 errores, 0 avisos.
- `make test-e2e` (corrida completa de las 3 partes, antes de la corrección de diseño; una parte quedó con 265 pasadas y 17 salteadas): 2 fallas propias (estado enviado con botones; `pedido_id: null` en la boleta), corregidas en las specs.
- Tras la comparación de diseño (cambios de clases en `components/compras/`): `make test-e2e` de `compras-agenda`, `compras-reposicion`, `compras`, `compras-boleta`, `compras-alertas`, `operador-cajero` y `panel-control`: 72/72.
- `compras-agenda.spec.ts` 5/5 (HU-14, CP-71, RF-43, pagos, pedido) y caso del Cajero en `operador-cajero.spec.ts`.
- Comparación lado a lado: `diseno-comparacion.md` (27 pares; bugs corregidos; menores de piezas compartidas listados).
- Dueño delegado: corrió las 18 specs de `specs_afectadas.py` → 148 pasaron, 0 fallas. La suite entera queda para el CI al integrar.
Veredicto: LISTO PARA CERRAR.
