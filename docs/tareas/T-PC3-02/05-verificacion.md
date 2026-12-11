# Verificación — T-PC3-02
Commit base: `378b59d` · Verificado sobre: working tree (HEAD `6dfe771` + cambios sin commit) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 65 paquetes ok, 0 fallas (fiscal ok) · Vitest: 1708 pruebas, 52 archivos, 0 fallas · medición e instalación ok |
| `make lint` | ✅ go vet, staticcheck, build CGO=0, eslint, svelte-check: 0 errores, 0 avisos |
| `make test-e2e` | no aplica (la tarea no toca la caja ni el frontend) |
| `guardarrailes.py --base 378b59d` | ✅ 26 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-02` | ✅ 2/2 cubiertos: RN-11, CP-23 |
| Maestro `docs/analisis-funcional.md` | ✅ sin cambios desde 378b59d (diff vacío, 0 commits) |
Pruebas de la tarea: 27 funciones `Test` (dominio 4, adaptador wsfe 10, falso 5, servicio 8). CP-23 real queda para T-PC3-10.

## Definición de terminado
Requisitos
- [x] Descripción y criterio *Acepta*: cliente WSFEv1 con falso y CP-23 en verde (`06-cierre.md`, `02-plan.md`).
- [x] Gherkin de la etapa: la tarea no tiene pantalla; CP-23 cubierto por pruebas Go (N/A UI).
- [x] Cada RF/CP con prueba que cita su ID: trazabilidad 2/2.
Pruebas
- [x] Dominio de tabla: `fiscal/dominio/wsfe_test.go`.
- [x] Adaptador externo con falso: `falso/wsfe_test.go` y `wsfe/cliente_test.go` (httptest).
- [x] Riesgo alto (fiscal): `04-revision.md` ronda 2, revisor-fiscal y revisor-pruebas aprobados.
- [x] `make test` verde. [x] `make lint` verde. `make test-e2e`: N/A.
- [x] Ninguna prueba contra ARCA producción: 0 URLs `afip.gov.ar` en tests; WSAA falso.
Reglas
- [N/A] Centavos: la tarea no maneja importes.
- [N/A] Idempotencia y outbox: la cola y `FECompConsultar` antes de reintentar van a T-PC3-03 (CP-24).
- [N/A] Sin internet, RN-21 y PIN: la tarea no tiene operación de caja ni acción de operador.
- [x] Secretos: no hay certificados ni tokens reales en el diff de pruebas.
- [N/A] Tablas de solo agregado: la tarea no persiste datos.
- [x] Backend en `127.0.0.1`: `ConWSFE` no está cableado en `main.go` (desvío aceptado en `04-revision.md`).
- [x] `guardarrailes.py` sin errores.
Documentación
- [N/A] Atajos y ayuda `H`: no hay teclas nuevas.
- [x] `CHANGELOG.md` con la entrada T-PC3-02.
- [x] ADR `0038-arca-wsfev1-cliente.md`; `CLAUDE.md` y `AGENTS.md` con la misma línea WSFEv1.
- [ ] Skills y roles no contradicen el ADR: `.agents/skills/arca-wsfev1/SKILL.md` no está en mi lista de lectura. Revisar antes de cerrar.
- [x] Maestro sin cambios.
- [x] Registro `docs/tareas/T-PC3-02/`: 01, 02, 03, 04, 06 y este 05.

## Criterio *Acepta* — prueba manual para el Dueño
1. Sin paso manual: ejecutar `cd backend && go test ./internal/fiscal/adaptadores/wsfe/ -v` (CP-23 con httptest, sin ARCA real).
Debería ver: `ok` y ninguna falla.

## [Persona] pendiente
- CP-23 real contra homologación, en T-PC3-10. El Dueño usa sus certificados de homologación, que no entran al repositorio. Confirma los ids 5 y 6 de `FEParamGetCondicionIvaReceptor`, el código 10245, el riesgo `alreadyAuthenticated` y el orden del XML (ADR 0038).

## Veredicto
**LISTO PARA CERRAR**, con dos condiciones para el orquestador: confirmar la skill `arca-wsfev1` contra el ADR, y commitear los cambios sin commit (`wsfe.go`, `CLAUDE.md`, `AGENTS.md`, `CHANGELOG.md`, ADR 0038, registro).
