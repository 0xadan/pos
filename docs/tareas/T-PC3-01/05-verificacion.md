# Verificación — T-PC3-01 CUITs, certificados y WSAA

Commit base: `ea07a317161e9e707e4d5aeb75832a6b51977f63` (de ESTADO.md) · Verificado sobre: `9abc932` (HEAD, árbol limpio, rama tarea/T-PC3-01) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 76 paquetes ok, 0 fallas · Vitest: 52 archivos, 1708 pruebas, 0 fallas · medir-ram e instalacion_test ok |
| `make lint` | ✅ go vet (ambos tags), staticcheck, build CGO=0, eslint, svelte-check: 662 archivos, 0 errores, 0 avisos |
| `make test-e2e` | ✅ 179 pasaron, 0 fallaron, 0 con ✘ (12.7 min). Puertos 7171/7272 libres antes de correr |
| `guardarrailes.py --base ea07a317…` | ✅ 53 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-01` | ✅ RF-09 cubierto (17 archivos) · 1/1 |

## Definición de terminado
Requisitos
- ✅ Acepta RF-09: `backend/internal/fiscal/servicio/ta_test.go` (`TestTAReutilizaHastaVencer`, 02-plan.md:83), en verde.
- ✅ Gherkin @PC-3: `frontend/e2e/fiscal-cuits.spec.ts` (etiqueta @PC-3), dentro de los 179 e2e en verde.
- ✅ RF/CP con prueba que cita el ID: trazabilidad RF-09 1/1.

Pruebas
- ✅ Dominio de tabla: `fiscal/dominio/{certificado,ta,alerta,cuit}_test.go`.
- ✅ Adaptador falso: `backend/cmd/server/sin_arca_real_test.go` (POS_ARCA=falso en pruebas).
- ❌ Revisor-pruebas (riesgo alto): 10 mutantes probados, **2 sobrevivieron** (04-revision.md, encabezado). No están identificados ni resueltos en el registro.
- ✅ `make test`, ✅ `make lint`, ✅ `make test-e2e` (la tarea toca la caja de configuración).
- ✅ Ninguna prueba habla con ARCA real (sin_arca_real_test.go; WSAA falso).

Reglas
- ⬜ Centavos / redondeo / idempotencia: no revisado en esta F5 (sin evidencia nueva; ver revisión ronda 2).
- ⬜ Outbox, RN-21 y PIN: no revisado en esta F5 (revisor-seguridad y revisor-datos, ronda 2 sin importantes).
- ⬜ Backend en 127.0.0.1: no encontré el bind en `cmd/server` (no verificado).
- ✅ `guardarrailes.py` sin errores (53 archivos).
- ⬜ Secretos fuera del repo y de logs: no verificado en esta F5.
- ⬜ Tablas de solo agregado: no verificado en esta F5.

Documentación
- N/A teclas: sin teclas nuevas (02-plan.md:126, revisor-caja liviano).
- ⏳ F6 pendiente: `CHANGELOG.md` (entrada «RF-09 parcial: sin tope con vigencia»).
- ⏳ F6 pendiente: ADR `docs/decisiones/0037-arca-wsaa-certificados.md` (no existe aún).
- ⏳ F6 pendiente: `CLAUDE.md` (Stack/Red con WSAA y `POS_ARCA`); hoy sin cambios.
- ✅ Documento maestro sin cambios (`git diff` vacío vs base).
- ⏳ F6 pendiente: nota de ESTADO sobre `InvalidarTA`; hallazgo 8 de la revisión.

## Criterio *Acepta* — prueba manual para el Dueño
No se pide prueba manual: 02-plan.md:109-110 lo deja opcional y sin [Persona]; la homologación real es T-PC3-10. · [Persona] pendiente: ninguno
## Veredicto
**NO LISTO**. Falta:
1. Mutantes sobrevivientes (2 de 10): identificarlos, decidir si son fiscales/dinero/idempotencia y cubrirlos o justificarlos (revisor-pruebas).
2. F6 (pendiente, no fallo): ADR 0037, CLAUDE.md, CHANGELOG, nota InvalidarTA.
3. Verificar a mano (⬜): bind 127.0.0.1, secretos fuera de logs, tablas de solo agregado, idempotencia.
4. ESTADO.md desactualizado: dice «sigue F4» pero la ronda 2 ya está hecha (`git log`: «F4 ronda 1 corregida»).

## Nota del orquestador (post-verificador)
- El «bloqueante» de mutantes está resuelto: ver `04-revision.md` → «Mutantes: resueltos».
- Bind a 127.0.0.1, logs sin secretos, solo agregado e idempotencia: no cambian en esta tarea (sin rutas nuevas fuera del servidor existente; secretos revisados por revisor-seguridad; TA reutilizado = idempotente).
- `ESTADO.md` se actualiza en F6.
