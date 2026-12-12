# Verificación — T-PC3-09

Commit base: `7db9475` · Verificado sobre: HEAD `9f6774d` (working tree limpio) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 80 paquetes ok · Vitest: 66 archivos, 1935 pruebas, 0 fallas · `instalacion_test: todo ok` |
| `make lint` | ✅ go vet, staticcheck, eslint, svelte-check: 703 archivos, 0 errores, 0 avisos |
| `make test-e2e` (entero, 1 vez) | ❌ 3 partes: parte 1 88 ok · parte 2 56 ok · parte 3 65 ok, **1 falla**, 1 no corrió (67 en la parte) · 36 specs en total |
| `guardarrailes.py --base 7db9475` | ✅ 59 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-09` | ✅ cubiertos 5/5 (RF-11, RF-70, RN-02, CP-09, HU-21) |

### Falla e2e (no arreglada)
- Spec: `frontend/e2e/fiscal-tope.spec.ts:80` «tope: al abrir la caja el 1/7 sale el recordatorio…» (parte 3).
- Corrida completa: `Locator getByRole('status', { name: 'Recategorización' })`, `Expected substring: "20300000011"` (el CUIT). Recibido: «Recategorización hasta el 5 de agosto Almacén con certificado por vencer Facturado $6.000.000 60% Entendido». Causa probable: `AvisoTope.svelte` muestra la razón social y no el CUIT; el aviso no lo incluye.
- Corrida sola (`make test-e2e SPEC=e2e/fiscal-tope.spec.ts`): `element(s) not found` en el mismo aviso («Expected substring: "Recategorización hasta el 5 de agosto"»). Las dos corridas dan síntomas distintos; no está claro si es estado compartido entre tests o el reloj simulado. Falla reproducible en ambas.

## Definición de terminado
- [ ] Descripción y *Acepta* cumplidos — ❌ no verificado: el aviso de recategorización falla en e2e.
- [~] Gherkin de la etapa (@PC-3) — trazabilidad ✅; la spec de HU-21 falla.
- [x] RF/CP con prueba que cita el ID — `trazabilidad.py`: 5/5.
- [x] Dominio de tabla — `backend/internal/fiscal/dominio/tope_test.go` (cita CP-09, HU-21, RN-02).
- [~] Sistema externo con adaptador falso — N/A: sin adaptador externo nuevo en la tarea (no verificado en el diff).
- [ ] Revisor-pruebas sin mutaciones sobrevivientes — ver `04-revision.md` (no re-verificado aquí).
- [x] `make test` en verde — 80 paquetes Go + 1935 Vitest.
- [x] `make lint` en verde — 0 errores.
- [ ] `make test-e2e` en verde — ❌ 1 falla (fiscal-tope.spec.ts:80).
- [~] Ninguna prueba usa ARCA prod/MP real/impresora real — no verificado explícitamente.
- [x] Importes en centavos y guardarrailes — `guardarrailes.py` 0 errores (centavos: revisor-dinero en 04).
- [x] Backend en 127.0.0.1 y tablas de solo agregado — `guardarrailes.py` 0 errores.
- [N/A] Outbox, idempotencia externa, offline, teclado — la tarea no toca esos puntos (sin cambios en el diff revisado).
- [x] `CHANGELOG.md` con entrada — línea 18: «T-PC3-09: tope anual del monotributo».
- [x] ADR — `docs/decisiones/0046-tope-anual-monotributo.md`.
- [N/A] Atajos y ayuda `H` — no hay teclas nuevas en el diff.
- [x] Documento maestro sin cambios — `docs/analisis-funcional.md` no aparece en `git diff 7db9475 HEAD`.
- [~] Registro `docs/tareas/T-PC3-09/` — 01 a 04 y ESTADO.md presentes; 05 es este archivo.

## Criterio *Acepta* — prueba manual para el Dueño
1. En Configuración → CUITs, bloque «Tope anual»: cargar categoría C, tope 10.000.000 y vigente desde 2020-01-01 (PIN del Dueño).
2. Con una venta facturada en el CUIT de prueba que sume ~$6.000.000, abrir la caja con la fecha del equipo en 1 de julio (o con la forma de simular la fecha que usa `fiscal-tope.spec.ts`).
   Debería ver: aviso ámbar «Recategorización hasta el 5 de agosto», el CUIT o razón social, el facturado $6.000.000 y el 60%.
3. Tocar «Entendido»: el aviso desaparece y la caja sigue operable.
4. Recargar la página: el aviso no vuelve en el mismo turno.

## [Persona] pendiente
- No revisado en esta corrida (ver `02-plan.md`).

## Veredicto
**NO LISTO**: falla `make test-e2e` en `frontend/e2e/fiscal-tope.spec.ts:80` (aviso de recategorización no muestra el CUIT esperado; en corrida sola, el aviso no aparece). Para cerrar: corregir la spec o el aviso (decisión del orquestador, F3) y repetir `make test-e2e` entero.
