# Verificación — T-PC5-03 (Carteles A4/PDF)

Commit base: `7924eadaa4e2bfceac8fb6d39bca8a4002e78836` · Verificado sobre: `8763312` (working tree limpio) · Fecha: 2026-12-15
Modo backend: sin `make test-e2e` (no toca `frontend/` ni la caja; sin cambios de contrato existente).

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0; Go: 99 paquetes ok, 0 FAIL; Vitest: 122 archivos, 3669 tests ok; pruebas de agentes: 26 ok; instalación/medir-ram ok |
| `make lint` | ✅ exit 0; `go build`, eslint, svelte-check: 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no aplica (modo backend, sin toca caja ni frontend) |
| `guardarrailes.py --base 7924ead` | ✅ 380 archivos, 0 errores, 3 avisos; ninguno en archivos de T-PC5-03 (preexistentes: `inicio.go:188`, `boleta_test.go`, `ofertas_carrera_test.go`) |
| `trazabilidad.py --tarea T-PC5-03` | ✅ RF-16 cubierto (9 archivos); 1/1 |
| Pruebas puntuales (`shared/pdf`, `ofertas/dominio`, `ofertas/servicio`, `cartel`) | ✅ PASS: Documento (estructura, determinista, varias páginas), Winansi, Métricas, Cartel golden (5 PDF), TextoLargo, ArmarCartel (vigencia, tipo, pesable), servicio Cartel y CartelSinComercio |

## Definición de terminado (`.agents/checklists/terminado.md`)
- [x] Plan aprobado y pruebas primero: commits `e1e2247` (plan), `14336aa` (pruebas antes de código).
- [x] Requisito citado en pruebas: RF-16 (`// RF-16` en `cartel_test.go`, `permisos/ofertas_test.go`).
- [x] Ruta y permiso: `GET /api/ofertas/{id}/cartel.pdf` en `ofertas/adaptadores/http/rutas.go:44` y `shared/permisos/rutas.go:58`; coincide con `02-plan.md` («Contrato de la API»).
- [x] `CHANGELOG.md`: entrada T-PC5-03 (solo por dentro; pantalla diferida).
- [x] ADR 0061 `docs/decisiones/0061-escritor-pdf-propio.md` (estado aceptada, índice `README.md` actualizado).
- [x] `docs/tareas/FRONTEND-PENDIENTE.md:135`: entrada «T-PC5-03 — Carteles A4/PDF».
- [x] Maestro `docs/analisis-funcional.md` sin cambios (`git diff` vacío desde `e1e2247^`).
- [x] `CLAUDE.md` y `AGENTS.md`: 1 línea cada uno en Stack (ADR 0061); el propio CLAUDE.md pide actualizarlo al tomar una decisión. Revisar al cierre.
- [x] Centavos: sin `float` en `shared/pdf`, `ofertas/dominio/cartel.go` ni `servicio/cartel.go`; porcentajes con `PuntosBasicos` (`dominio/porcentaje.go`).
- [x] Offline: sin `net/http` ni clientes externos en `servicio/cartel.go` ni `adaptadores/cartel/pdf.go`; sin foto ni logo.
- [x] Auditoría/PIN: no aplica (solo lectura; ADR 0061 y ESTADO).
- [ ] `docs/tareas/T-PC5-03/ESTADO.md` sigue en «F3 — implementación»: actualizar al cerrar (no bloquea el código).

## Criterio manual (para el Dueño)
No hace falta prueba manual para cerrar: pantalla diferida y `[Persona]: no aplica` (`02-plan.md:71`). Si quiere mirarlo igual: `make dev`, crear una oferta por API, y abrir `http://127.0.0.1:7070/api/ofertas/<id>/cartel.pdf` con la sesión del Dueño. Debería ver una hoja A4 con producto, precio o regla, vigencia y acentos/ñ bien escritos.

## Pasos [Persona] pendientes
Ninguno para esta tarea.

## Veredicto
**LISTO PARA CERRAR.** Sin fallas en `make test`, `make lint`, guardarrailes ni trazabilidad. Pendiente menor de cierre: actualizar `ESTADO.md` (F3 → cierre).

## Pantalla (frontend) — 2026-12-17
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0 (Go, Vitest 4824 en 199 archivos, agentes, medir-ram) |
| `make lint` | ✅ exit 0; svelte-check 1169 archivos, 0 errores, 0 avisos |
| `make test-frontend` (tras la última corrección) | ✅ 4824 tests, eslint y svelte-check limpios |
| e2e `carteles.spec.ts` + `carteles-raster.spec.ts` | ✅ 14/14 |
| e2e `ofertas.spec.ts` + `caja-ofertas` + 6 specs de gestión (componentes compartidos) | ✅ 29 + 47 |
| `guardarrailes.py --base 6eedd0a` | ✅ 315 archivos, 0 errores, 3 avisos (2 son escalas de geometría en `dibujoA4.ts`, no dinero) |
| Suite e2e entera | no corrida aquí (supera los 10 min del tope de la herramienta); la corre el CI y el cierre de etapa |
