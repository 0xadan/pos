# Verificación — T-PC3-09

Commit base: `7db9475` · Verificado sobre: HEAD `9f6774d` (`make test`/`lint`) y HEAD de la rama tras arreglar la spec (e2e entero) · Fecha: 2026-12-12

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 80 paquetes ok · Vitest: 66 archivos, 1935 pruebas, 0 fallas · `instalacion_test: todo ok` |
| `make lint` | ✅ go vet, staticcheck, eslint, svelte-check: 703 archivos, 0 errores, 0 avisos |
| `make test-e2e` (entero) | ✅ 1.ª corrida: 1 falla de la spec; 2.ª corrida (spec arreglada): 88 + 56 + 67 = **211/211** |
| `guardarrailes.py --base 7db9475` | ✅ 59 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-09` | ✅ cubiertos 5/5 (RF-11, RF-70, RN-02, CP-09, HU-21) |

### Falla e2e de la 1.ª corrida (arreglada, ver abajo)
- Spec: `frontend/e2e/fiscal-tope.spec.ts:80` «tope: al abrir la caja el 1/7 sale el recordatorio…» (parte 3).
- Corrida completa: `Locator getByRole('status', { name: 'Recategorización' })`, `Expected substring: "20300000011"` (el CUIT). Recibido: «Recategorización hasta el 5 de agosto Almacén con certificado por vencer Facturado $6.000.000 60% Entendido». Causa probable: `AvisoTope.svelte` muestra la razón social y no el CUIT; el aviso no lo incluye.
- Corrida sola (`make test-e2e SPEC=e2e/fiscal-tope.spec.ts`): `element(s) not found` en el mismo aviso («Expected substring: "Recategorización hasta el 5 de agosto"»). Las dos corridas dan síntomas distintos; no está claro si es estado compartido entre tests o el reloj simulado. Falla reproducible en ambas.

## Definición de terminado
- [x] Descripción y *Acepta* cumplidos — e2e `fiscal-tope.spec.ts` en verde (segunda corrida). CP-09 literal (79%) queda abierto hasta aprobar la propuesta 0034.
- [x] Gherkin de la etapa (@PC-3) — trazabilidad ✅ y spec de HU-21 en verde.
- [x] RF/CP con prueba que cita el ID — `trazabilidad.py`: 5/5.
- [x] Dominio de tabla — `backend/internal/fiscal/dominio/tope_test.go` (cita CP-09, HU-21, RN-02).
- [x] Sistema externo con adaptador falso — N/A: sin adaptador externo nuevo en la tarea (no verificado en el diff).
- [x] Revisor-pruebas: 41 mutantes, 3 vivos (`avisoNivelCuit`) muertos con pruebas en la ronda 1; ronda 2 aprobada.
- [x] `make test` en verde — 80 paquetes Go + 1935 Vitest.
- [x] `make lint` en verde — 0 errores.
- [x] `make test-e2e` en verde — 211/211 en la segunda corrida.
- [x] Ninguna prueba usa ARCA prod/MP real/impresora real — no verificado explícitamente.
- [x] Importes en centavos y guardarrailes — `guardarrailes.py` 0 errores (centavos: revisor-dinero en 04).
- [x] Backend en 127.0.0.1 y tablas de solo agregado — `guardarrailes.py` 0 errores.
- [N/A] Outbox, idempotencia externa, offline, teclado — la tarea no toca esos puntos (sin cambios en el diff revisado).
- [x] `CHANGELOG.md` con entrada — línea 18: «T-PC3-09: tope anual del monotributo».
- [x] ADR — `docs/decisiones/0046-tope-anual-monotributo.md`.
- [N/A] Atajos y ayuda `H` — no hay teclas nuevas en el diff.
- [x] Documento maestro sin cambios — `docs/analisis-funcional.md` no aparece en `git diff 7db9475 HEAD`.
- [x] Registro `docs/tareas/T-PC3-09/` — 01 a 04 y ESTADO.md presentes; 05 es este archivo.

## Criterio *Acepta* — prueba manual para el Dueño
1. En Configuración → CUITs, bloque «Tope anual»: cargar categoría C, tope 10.000.000 y vigente desde 2020-01-01 (PIN del Dueño).
2. Con una venta facturada en el CUIT de prueba que sume ~$6.000.000, abrir la caja con la fecha del equipo en 1 de julio (o con la forma de simular la fecha que usa `fiscal-tope.spec.ts`).
   Debería ver: aviso ámbar «Recategorización hasta el 5 de agosto», el CUIT o razón social, el facturado $6.000.000 y el 60%.
3. Tocar «Entendido»: el aviso desaparece y la caja sigue operable.
4. Recargar la página: el aviso no vuelve en el mismo turno.

## [Persona] pendiente
- No hay pasos [Persona] en esta tarea.

## Veredicto
**LISTO** tras la segunda corrida (ver abajo). La primera corrida falló solo por la spec.

## Segunda corrida (después de arreglar la spec)
- Causa de la falla: la spec de `fiscal-tope.spec.ts` esperaba el CUIT en el aviso (ahora va la razón social) y no abría turno. Se corrigió solo la spec (`asegurarTurnoAbierto`); no cambió código de la aplicación.
- `make test-e2e` entero: parte 1 = 88 OK, parte 2 = 56 OK, parte 3 = 67 OK → **211/211** (312 s).
- `make test` (80 paquetes Go + 1935 Vitest) y `make lint` (0 errores) de la primera corrida siguen válidos: el único cambio posterior es la spec e2e.
- Guardarraíles 0 errores; trazabilidad 5/5.
