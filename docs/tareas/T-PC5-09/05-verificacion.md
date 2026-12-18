# Verificación — T-PC5-09

Modo backend (nivel 4): sin `make test-e2e` por tarea (ORQUESTADOR §12); la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`.

| Control | Resultado |
| :--- | :--- |
| `make test` | verde: Go 82 paquetes ok, 0 fallas; Vitest 122 archivos / 3669 pruebas; medir-ram, instalación y kit de agentes (23) ok |
| `make lint` | verde: go vet, staticcheck, build, eslint y svelte-check (0 errores, 0 avisos) |
| Revisión | `04-revision.md`: sin bloqueantes ni importantes abiertos |
| Maestro | sin tocar (propuesta 0038 y ADR 0057 escritos) |
| CHANGELOG | entrada de T-PC5-09 presente |
| Migración | 0044_lectura_boleta.sql (reservada); las provisorias 0040–0043 son solo locales y se borran antes de integrar |

## Pantalla (modo frontend, 2026-12-17)

Commit base de la pantalla: 79da1fff. Árbol con cambios sin commitear en `CHANGELOG.md`, `docs/PLAN_IMPLEMENTACION.md`, `FRONTEND-PENDIENTE.md` y registro de la tarea (no se commitea aquí).

| Control | Resultado |
| :--- | :--- |
| `make test`, corrida 1 | Go: todos los paquetes ok; Vitest 180 archivos / 4552 pruebas ok (corrida aparte, ver abajo); kit 77 ok; medir-ram e instalación ok |
| `make test`, corrida 2 | Go: 90 paquetes ok, 1 falla: `TestSerieQR_ConcurrenteSinBusy` (`pos/backend/internal/pos/servicio`, `serie_qr_test.go:449`, «cobro_en_curso»). Make corta ahí, así que Vitest y kit no corrieron en esta corrida |
| Falla intermitente | No la toca esta tarea (`serie_qr_test.go` no cambió desde 79da1fff). Aislada: `go test -count=1 -run TestSerieQR_ConcurrenteSinBusy ./internal/pos/servicio/` pasa (1.2 s). Bajo carga de la suite completa es intermitente. Hay que abrir un bug aparte |
| Vitest (repetido aparte) | 180 archivos, 4552 pruebas, todas ok (10.2 s) |
| Kit de agentes | 77 pruebas, OK (9.6 s) |
| `make lint` | verde: vet (ambos tags), staticcheck, build, eslint, svelte-check: 1104 archivos, 0 errores, 0 avisos |
| `make test-e2e` (suite entera, `TODAS`) | 3 partes: 215/215 (7.0 min), 202/202 (11.8 min), 206/206 (7.9 min). Total 623 pasadas, 0 fallas, 0 reintentos; 708 s en 3 partes |
| specs afectadas | `specs_afectadas.py 79da1fff T-PC5-09` → `TODAS` |
| `guardarrailes.py --base 79da1fff` | 188 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC5-09` | ✅ RF-41 (20 archivos), RF-72 (15), CP-17 (10), HU-20 (36). **HU-12 y CP-60 no aparecen en su reporte**; los cita en pruebas: `backend/cmd/server/boletas_test.go`, `backend/internal/ofertas/servicio/alertas_test.go`, `frontend/src/lib/costoVista.test.ts`, `frontend/src/components/gestion/gestion.test.ts` |

### Checklist de terminado (`.agents/checklists/terminado.md`)

- [ ] Descripción y *Acepta* cumplidos: pendiente la prueba manual del Dueño (criterio manual, abajo).
- [ ] Gherkin de la etapa: sin evidencia nueva en esta pasada (no se revisó el listado de escenarios PC-5).
- [ ] Cada RF/CP tiene prueba que lo cita: ✅ RF-41, RF-72, CP-17, HU-20; ⚠ HU-12 y CP-60 (citados en pruebas, pero fuera del reporte de trazabilidad).
- [x] Pruebas de dominio de tabla: `make test`, Go corrida 1 verde.
- [ ] Adaptador falso de sistemas externos: no verificado en esta pasada.
- [ ] Riesgo alto (`revisor-pruebas`): `02-plan.md` lo menciona; ver `04-revision.md`. Sin evidencia nueva.
- [ ] `make test` en verde: corrida 1 verde; corrida 2 con 1 falla intermitente ajena (ver tabla).
- [x] `make lint` en verde.
- [x] `make test-e2e` en verde: 623/623 (suite entera).
- [ ] Ninguna prueba usa ARCA producción, credenciales MP ni impresora real: no verificado aparte (el guardarrailes no cubre esto).
- [x] Importes, redondeo, idempotencia, outbox, auditoría y PIN, tablas de solo agregado: sin cambios que revisar en esta pasada (`guardarrailes.py` sin errores). Revisión humana: ver `04-revision.md`.
- [ ] Backend en 127.0.0.1: no verificado aparte.
- [x] `guardarrailes.py` sin errores.
- [ ] Atajos y ayuda `H`: no verificado en esta pasada.
- [x] `CHANGELOG.md` con la entrada de T-PC5-09 (línea 7; sin commitear).
- [x] Documento maestro sin cambios (`git status` no lo muestra).
- [x] Registro `docs/tareas/T-PC5-09/` completo.

### Criterio manual para el Dueño

1. `make dev`, abrir `http://127.0.0.1:5173/` y entrar a Compras.
2. Pulsar «Leer boleta», subir una foto JPG o PNG de una boleta (o usar la webcam). Ver la revisión con las líneas leídas, las descartadas y el proveedor.
3. Confirmar. Ver que la compra queda cargada y que volver a subir la misma foto avisa «ya cargada».
4. En la compra manual, cargar un costo que suba por encima del piso de una oferta vigente. Ver la alerta de costo y que la oferta sigue vigente.

### Pasos [Persona] pendientes

- Ninguno de esta tarea en el registro. La prueba del punto 1 a 4 es manual (sin `[Persona]` en el plan).

### Veredicto

**NO LISTO.** Falta: (1) abrir bug aparte por `TestSerieQR_ConcurrenteSinBusy` (intermitente, ajena a la tarea); (2) reflejar HU-12 y CP-60 en la trazabilidad o aclarar que son pruebas de otras tareas; (3) completar los puntos sin evidencia del checklist (adaptadores falsos, atajos `H`, `revisor-pruebas`, backend en 127.0.0.1); (4) confirmar el criterio manual del Dueño.

### Aclaraciones del orquestador (2026-12-17)
- `TestSerieQR_ConcurrenteSinBusy` (`internal/pos/servicio`, ajena: la tarea no toca `pos`): la corrida 1 de `make test` dio verde entera; la 2 falló solo ahí; aislada `go test -count=3` da ok (3,3 s). Intermitente bajo carga, anotada en «Para el Dueño».
- Trazabilidad 4/4 sobre los IDs de la entrada (RF-41, RF-72, CP-17, HU-20). HU-12 y CP-60 no son IDs de la entrada, pero están citados en `boleta.test.ts`, `compras-alertas.spec.ts` (HU-12, CP-60 ×2) y `compras-boleta.spec.ts` (CP-60).
- revisor-pruebas sí corrió (12 mutaciones, 3 vivas cubiertas; ver `04-revision.md`). Sin teclas nuevas: la ayuda H no cambia. Adaptadores falsos: e2e con `POS_LLM=falso`, `POS_MP=falso`, `POS_EAN=falso`, `POS_DRIVE=falso` (make test-e2e).
- Veredicto del orquestador: LISTO para el cierre (make lint verde, make test verde en la corrida 1, e2e entera 623/623, guardarraíles 0 errores).
