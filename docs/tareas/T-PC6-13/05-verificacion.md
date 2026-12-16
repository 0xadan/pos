# Verificación — T-PC6-13

Rama `tarea/T-PC6-13` con main adentro (`0efa0f4`, T-PC6-01), migración renumerada a `0050_pendientes_menores` por `migraciones.py renumerar`.

| Comprobación | Resultado |
| :--- | :--- |
| `make test` (2026-12-16, con main adentro) | ✅ exit 0: Go 101 paquetes `ok`, 0 `FAIL`; Vitest 122 archivos / 3669 pruebas; `medir-ram` ok; `instalacion_test` ok; kit de agentes 71 pruebas ok |
| `make lint` | ✅ exit 0: `go vet`, `staticcheck` (también `-tags e2e`), build sin CGO, eslint, svelte-check 924 archivos 0 errores 0 avisos |
| `make test-e2e` | No aplica: modo backend (ORQUESTADOR §12.2, sin e2e por tarea); `frontend/` no cambia |
| `guardarrailes.py --base 0efa0f4` | ✅ 153 archivos · 0 errores · 1 aviso (falso positivo: `gemini/enviar_test.go:80` es el mensaje de la prueba que verifica que la clave NO está en el log) |
| `trazabilidad.py --tarea T-PC6-13` | 0/0 (la tarea no trae RF/CP nuevos del maestro; las pruebas citan RF-56, RF-26, RNF-06, RN-17, RN-25, RN-19 y los IDs de hallazgo) |
| Condición 2 del Dueño delegado (CP-66, CP-67, CP-58, CP-61) | ✅ ningún valor esperado cambió |
| Mutación del borde de 24 h (`>` → `>=`, `fiscal/dominio/conciliacion.go:263`) | ✅ muere con `TestConciliacion_PendienteBordeDe24Horas` (`fiscal/servicio`) |
| «Acepta» del plan: 403 al Cajero y tope diario | ✅ `TestFondo_Cajero403`, `TestFondo_TopeDiarioDelDueno429` (`cmd/server`), `TestQuitarFondo_Tope*` y carrera con tope 1 (`compras_ia/servicio`) |
| «Acepta»: cada hallazgo corregido o descartado con motivo | ✅ anotados en `AUDITORIA-PC-2/3/4/5.md` |

## Definición de terminado (modo backend)
- Centavos: `CostoEstimado`/`MargenRequerido` en `shared/dinero`, `int64`, redondeo documentado (ADR 0055 Precisión, CLAUDE.md, CHANGELOG).
- Idempotencia: sin cambios en claves externas; PC-2 H8 con guarda que falla cerrado; ARCA igual (revisor-fiscal).
- Secretos: clave de Gemini solo en cabecera (prueba de los 4 usos); logs sin error crudo.
- Auditoría/PIN: sin acciones RN-21 nuevas; `CambiarEstado` no deja `OFERTA_BAJO_PISO` sin activación.
- Offline: sin cambios.
- Documento maestro: no tocado; propuesta 0041 para 7.2.
- Pantalla: `FRONTEND-PENDIENTE.md` (T-PC5-04 y T-PC5-08) actualizado.
