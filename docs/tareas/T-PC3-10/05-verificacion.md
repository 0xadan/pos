# Verificación — T-PC3-10

Commit base: `0f4edc8` · Verificado sobre: `de103ce` (árbol limpio) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 81 paquetes ok, 0 FAIL · Vitest: 1978/1978 |
| `make lint` | ✅ vet, staticcheck (con y sin tag e2e), build CGO=0, eslint, svelte-check: 706 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no aplica (la tarea no toca caja ni frontend) |
| `guardarrailes.py --base 0f4edc8` | ✅ 29 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-10` | ⚠️ 0/0: la línea del plan no lista IDs (hallazgo 15 de 04-revision). Verificado con `--id` |
| `trazabilidad.py --id` (RF-10, RN-10, RN-16, RN-19, RF-38, CP-23, CP-24) | ✅ todos citados: 19, 28, 39, 17, 26, 15 y 12 archivos de prueba |

Re-corrida de `go test ./internal/fiscal/servicio -v`: 12 PASS, 0 FAIL, incluye `TestCien_CortesOutboxCeroDuplicados` (criterio PC-3), `TestCondicionInvalida_*` (4), `TestCorrida_*` (3) y `TestVerificarSeries_*` (2).

## Definición de terminado
- [x] Criterio *Acepta*: prueba de 100 comprobantes con cortes; la corrida real queda [Persona].
- [x] Gherkin: N/A (backend, sin cambios en `frontend/`).
- [x] Cada RF/CP/RN citado tiene prueba (`trazabilidad --id`).
- [x] Pruebas de tabla y adaptador falso (`adaptadores/falso/wsfe_test.go`, RN-10/CP-24).
- [x] Riesgo alto: revisor-pruebas ronda 2, 9 mutantes, 0 vivos.
- [x] `make test` y `make lint` en verde.
- [N/A] `make test-e2e`: no toca la caja.
- [x] Ninguna prueba toca ARCA real: sin `wswhomo`/`servicios1` en `*_test.go`; `POS_ARCA=produccion` en ninguna prueba; `cmd/server/sin_arca_real_test.go` impide llamar `wsaaDe`/`wsfeDe` fuera de `main.go` y `arca.go`; transporte solo loopback (ADR 0049).
- [x] Centavos, redondeo y secretos: sin importes nuevos (guardarraíles 0 errores); la clave del subcomando exige 0600.
- [x] Consultar antes de reintentar: `TestVerificarSecuencia_DetectaReintentoACiegas`, `TestWSFEFalso_RespuestaPerdida_RN10`.
- [x] Tablas de registro: la siembra es solo sobre base de homologación; `--conservar` conserva la base (ronda 1).
- [N/A] Atajos `H`, PIN y `LOG_AUDITORIA`: sin teclas nuevas ni acciones RN-21 (el subcomando no toca la base del local).
- [x] `CHANGELOG.md` con 2 entradas de T-PC3-10.
- [x] ADR 0049 escrito; `CLAUDE.md` y `AGENTS.md` cambian la misma línea (Red y Pruebas).
- [x] Maestro sin cambios: `git diff 0f4edc8..HEAD -- docs/analisis-funcional.md` vacío.
- [x] Registro `docs/tareas/T-PC3-10/` completo (este 05 es el último).

## Criterio *Acepta* — prueba manual para el Dueño
1. Seguir `docs/tareas/T-PC3-10/persona.md`: certificado de homologación exclusivo, PV de prueba, carpeta 0700 fuera de `/tmp` y `/var/lib/pos`.
2. Correr una sola invocación: `POS_ARCA=homologacion ./dist/pos-server homologacion --dir ... --cert ... --clave ...` (incluye `--condicion-invalida`).
   Debería ver: 100 comprobantes sin duplicados de número ni CAE, el paso 10245 cumplido y ningún secreto en pantalla.
3. Devolver el resultado en la sección «Resultado» de `persona.md`, sin certificados ni tokens.

## [Persona] pendiente
- Corrida real en homologación ARCA (`persona.md`).
- Certificados de producción, PV exclusivo, base limpia (`COUNT(*) = 0` en `comprobante_fiscal`) y `POS_ARCA=produccion` con una semana sin incidentes (`docs/runbooks/produccion-arca.md`).

## Veredicto
**LISTO PARA CERRAR**, como `cerrada salvo [Persona]` (decisión del Dueño, 2026-12-12). PC-3 queda completa cuando el Dueño corra la homologación real.
