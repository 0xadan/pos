# Verificación — T-NUE-157

Commit base: `9fb176c1` · Verificado sobre: working tree (sin commitear) · Fecha: 2026-12-31

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` (orquestador) | ✅ 138 paquetes Go, 544 archivos y 8580 pruebas Vitest, OK · `/tmp/pos-suites-1000/20261231-212619-make-test-49z3jswe.log` |
| `make lint` (orquestador) | ✅ svelte-check 2189 archivos, 0 errores, 0 avisos · `/tmp/pos-suites-1000/20261231-213009-make-lint-5c16z5ub.log` |
| `make test-e2e` entera (orquestador) | 1.159 pasaron, 4 fallaron, 44 no corrieron, 2 salteadas · `/tmp/pos-suites-1000/20261231-202713-make-test-e2e-48qv649i.log` |
| Repetición de las 4 specs con fallas (`caracterizacion-atajos`, `cierre-cobros`, `cobro-point`, `transferencia-repetida`) | ✅ 65 de 65, 0 fallas · `/tmp/pos-suites-1000/20261231-212301-make-test-e2e-SPEC-e2e-caracterizacion-atajos.spec-r5gh9lu0.log` |
| Salteadas | Intencionales: `caracterizacion-latencia` (`POS_LATENCIA`) y `rentabilidad` (sin `CAPTURAS_DIR`) |
| Código cambiado después de las 20:27 (inicio de la e2e) | 0 archivos de código (no `_test`) en `backend/` ni `frontend/src/` |
| `guardarrailes.py --base 9fb176c1` | ✅ 478 archivos, 0 errores, 0 avisos |
| `generar.py --check` | ✅ «Documentación al día» |
| `trazabilidad.py --tarea T-NUE-157` | No aplica: dice «No existe la tarea T-NUE-157». Hecho a mano: RN-25 y CP-150 tienen pruebas Go (dominio, servicio, pos, cmd/server), Vitest y e2e (`frontend/e2e/oferta-apagada.spec.ts`, 131 «CP-150») |
| `git diff 9fb176c1 -- docs/analisis-funcional.md` | ✅ vacío (maestro sin cambios) |
| Diff: `float` para plata y secretos | ✅ sin coincidencias en líneas agregadas (no `_test`) |
| Migraciones | ✅ única nueva `0147_oferta_apagada.sql`; ninguna vieja modificada (`esquema_test.go` es prueba) |
| Contrato de la API (plan) | ✅ sin rutas nuevas; las rutas del plan existen en `rutas.go`; `apagada`, `bajo_costo` en `salida.go` |

## Definición de terminado (maestro §12 y checklist)
- [x] §12.1 Descripción y CP-150 cumplidos; `oferta-apagada.spec.ts` CP-150 ✅ (en la corrida entera).
- [x] §12.2 Pruebas de dominio y adaptadores falsos (no hay sistema externo nuevo).
- [x] §12.3 Centavos `int64`; sin `float`. Apagado en la misma transacción, con `updated_at` y auditoría.
- [N/A] §12.4 Sin internet: no depende de la red (el apagado va en la base local).
- [x] §12.5 RN-21: `OFERTA_BAJO_PISO` y la forzada con PIN quedan en `LOG_AUDITORIA` (revisión ronda 2).
- [x] §12.6 Sin teclas nuevas (`config/atajos.json` no cambió).
- [x] §12.7 `CHANGELOG.md` +1 línea (entrada de T-NUE-157); maestro sin cambios.
- [x] `docs/sistema/` al día: 10 archivos, 64+/13-; `generar.py --check` OK.
- [x] ADR 0153 escrito (untracked, hay que commitearlo).
- [x] `CLAUDE.md` 141 líneas / 11.874 bytes (límites 200 y 12 KB); `docs/sistema/README.md` 74 líneas.
- [x] Registro `docs/tareas/T-NUE-157/`: 01 a 04 y 06 presentes; este 05.
- [ ] MENOR: `docs/decisiones/README.md` no tiene la fila 0153 (el índice llega a 0152). Agregar antes del commit.
- [N/A] `revisor-pruebas` de mutaciones: hecho en la revisión (13 mutaciones, 5 sobrevivientes, cubiertas).

## Acepta — prueba manual para el Dueño (opcional; el Dueño pidió no hacer pruebas a mano)
1. Ficha de un producto con una oferta de precio $1.650 y costo $1.380. Cambiar el costo a $1.700 y guardar.
   Debería ver: la oferta figura «Apagada sola: bajo el costo» en Ofertas, y en Hoy el aviso «Sacá el cartel de …».
2. En la caja, agregar el producto en oferta: debe cobrarse a precio normal.

## [Persona] pendiente
- Ninguno obligatorio. Opcional: aprobar o cambiar la propuesta 0193 (pendiente de aprobación, no aplicada al maestro).

## Pendiente antes del commit
- Commitear solo lo de T-NUE-157. No incluir las carpetas sin seguimiento que el Dueño excluyó (`propuestas-2026-12-29`, `render/`).
- Aceptados de la revisión (MENORES 12 a 16): fuera de alcance, anotados en 04-revision.md.

## Veredicto
**LISTO PARA CERRAR**, con un ajuste previo al commit: agregar la fila 0153 en `docs/decisiones/README.md`.

## Agregado del orquestador (2026-12-31, después del informe)
- Segunda corrida de la suite e2e entera con la máquina libre (`/tmp/pos-suites-1000/20261231-213328-make-test-e2e-3rgknmv9.log`, 906 s): una sola falla, otra vez `cierre-cobros.spec.ts:117` (`Z` no abría el cierre).
- Diagnóstico (qa-pruebas, con la traza): carrera de la prueba, anterior a esta tarea. La caja descarta `Z` mientras lee el turno y la spec la apretaba unos 10 ms antes de que llegara la lectura. `turno.svelte.ts` y `CajaPC.svelte` no tienen cambios contra el commit base.
- Corrección solo en la prueba: `abrirResumenZ` espera a que `resumen-turno` esté en pantalla. La spec sola: 3 de 3. La mejora de la app quedó anotada en `docs/ideas.md`.
- Tercera corrida entera: ver `ESTADO.md` (última fila de la bitácora).
