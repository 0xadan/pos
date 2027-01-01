# Verificación — T-NUE-158

Commit base: `3c650074` · Verificado sobre: working tree (sin commitear) · Fecha: 2026-12-31

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` (orquestador) | ✅ 138 paquetes Go, 549 archivos / 8.643 Vitest, 0 FAIL · `/tmp/pos-suites-1000/20261231-230149-make-test-a1cvgjxz.log` (la de 22:58 falló por carga en `TestAplicarOfertas_GrupoEnormeEsRapido`, no se repitió) |
| `make lint` (orquestador) | ✅ vet, staticcheck, build, pnpm lint; «Documentación al día» · `/tmp/pos-suites-1000/20261231-230801-make-lint-1_dlxxv2.log` |
| `make test-e2e` SPEC `oferta-escalera.spec.ts` | ✅ 2 de 2 (RF-14, CP-133) · `/tmp/pos-suites-1000/20261231-230727-make-test-e2e-SPEC-e2e-oferta-escalera.spec.ts-atke3os6.log` |
| e2e entera | pendiente: la completa el orquestador |
| `guardarrailes.py --base 3c650074` | ✅ 515 archivos, 0 errores, 0 avisos |
| `generar.py --check` | ✅ «Documentación al día» |
| `trazabilidad.py --tarea T-NUE-158` | No aplica: «No existe la tarea» (igual que T-NUE-157). Hecho con `--id` |
| `docs/analisis-funcional.md`, `config/atajos.json`, `go.mod`, `frontend/package.json` | ✅ sin cambios en el diff |

## Trazabilidad (`--id`, pruebas nuevas que lo citan)
- RF-14, RN-31, RN-18, RN-25, RN-30: `escalera_test.go` (dominio y compras_ia), `ofertas_escalera_test.go` (cmd/server), `ofertasEscalera.test.ts`, `oferta-escalera.spec.ts`.
- CP-133 y CP-143: `backend/cmd/server/ofertas_escalera_test.go`, `frontend/e2e/oferta-escalera.spec.ts` (2 de 2), `frontend/src/lib/ofertasEscalera.test.ts`.

## Checks del diff
- Migraciones: solo nueva `0148_oferta_escalera.sql`; ninguna anterior editada.
- `float` en plata: ninguno. Los `Math.round` de `frontend/src/lib/publicar/piezaFotos.ts` y `piezaVarias.ts` son tamaños de letra del cartel, no importes.
- Secretos y claves en líneas agregadas: ninguno. Sin dependencias nuevas.
- Contrato del plan: las rutas existen en código (`rutas.go` de ofertas, pos y celular).
- RN-21: `OFERTA_BAJO_PISO` en `ofertas/servicio/ofertas.go` (`auditarPiso`, en la transacción); escalón bajo piso pide PIN (CP-133).
- Fuera de alcance: `SIM-*`, `~/pos-prueba`, `propuestas-2026-12-29` y `render/` no están en el diff; su mtime es anterior a la tarea.
- Mtime después de las 23:01:49 (inicio de `make test`): solo `FichaOferta.svelte` (23:06:30) y `Simulador.svelte` (23:06:37). Ambos son anteriores a la spec (23:07:27) y a `make lint` (23:08:01): cubiertos.

## Definición de terminado (CLAUDE.md)
- [x] RF-14, RN-31, RN-18, RN-25, RN-30, CP-133, CP-143 con pruebas.
- [x] Centavos `int64`; offline: el celular muestra solo título y vigencia sin sistema (`sinSistema` tests).
- [x] RN-21 en `LOG_AUDITORIA`; PIN en escalón bajo piso.
- [x] Sin teclas nuevas: atajos y ayuda `H` sin cambios.
- [x] `CHANGELOG.md` con la entrada; `docs/sistema/` al día (8 archivos, `generado/` regenerado).
- [x] ADR 0154 en `docs/decisiones/README.md` (fila 141). Maestro sin cambios.
- [ ] e2e entera: la completa el orquestador.

## Acepta — prueba manual (opcional; el Dueño prefiere no hacerla)
1. Ofertas → Nueva → «Escalera» con un producto: 2 unidades a $1.750 y 3 a $1.650. Guardar. Cada escalón muestra «cuánto te deja»; uno bajo el margen pide PIN.
2. En la caja: 2 unidades cobran $1.750 c/u; 3 cobran $1.650 c/u.

## Veredicto
**LISTO PARA CERRAR**, condicionado a que el orquestador anote la e2e entera en verde. Sin hallazgos bloqueantes. [Persona] pendiente: aprobar o rechazar la propuesta 0194 (no bloquea).

## Agregado del orquestador (2026-12-31)
- e2e entera, 1.ª corrida (`/tmp/pos-suites-1000/20261231-230946-make-test-e2e-q8bxuby7.log`): 1 falla en 1.210, `caracterizacion-dedupe-qr.spec.ts:188` (transferencias de Mercado Pago, zona sin cambios en la tarea), con tres agentes usando la máquina; sola pasa 4 de 4.
- e2e entera, 2.ª corrida, máquina libre: **OK, 1.209 pasaron** (381 + 157 + 409 + 262; `/tmp/pos-suites-1000/20261231-232739-make-test-e2e-i4jzibhz.log`, 924 s).
- `make test-frontend` después de las últimas correcciones visuales (S7, S8): OK, 8.643 (`20261231-232557-make-test-frontend-w__lkl_k.log`).
