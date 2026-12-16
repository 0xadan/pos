# Verificación — T-PC6-06

Commit base: `5b4bf5e` · Verificado sobre: `HEAD 661f6f0` (working tree limpio) · Fecha: 2026-12-16

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 101 paquetes ok, 0 fallas · Vitest: 122 archivos, 3669 pruebas, 0 fallas · kit de agentes: 71 pruebas OK |
| `make lint` | ✅ exit 0: go vet (ambos), staticcheck (ambos), eslint, svelte-check 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no aplica (modo backend, sin cambios de contrato): el diff solo agrega rutas `GET /api/auditoria` y `GET /api/auditoria/filtros`, y suma 2 entradas a `permisos.Vedadas`; `git diff 5b4bf5e --numstat` sin borrados, así que ninguna ruta, respuesta ni permiso existente cambia |
| `guardarrailes.py --base 5b4bf5e` | ✅ 16 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC6-06` | ✅ RF-46 (21 archivos) y HU-15 (3 archivos): cubiertos 2/2 |

Contrato: las dos rutas de `02-plan.md` coinciden con `backend/internal/shared/auditoria/http.go:59` y `:87`.

## Definición de terminado
- [x] Descripción y *Acepta* de la tarea: backend y API de auditoría con filtros, paginación y redacción (`consulta_test.go`, `http_test.go`, `backend/cmd/server/auditoria_tablero_test.go`).
- [x] Escenarios Gherkin de PC-6 cumplidos solo en la parte auditoría: la mitad de pantalla («veo la anulación») queda en `FRONTEND-PENDIENTE.md` por modo backend.
- [x] RF-46 y HU-15 con pruebas que citan el ID (trazabilidad 2/2).
- [x] Pruebas de dominio/integración con SQLite temporal (`consulta_test.go`, paquete `auditoria` ok).
- [x] `make test` y `make lint` en verde (ver tabla).
- [N/A] Sistema externo: la tarea no toca ARCA, MP, terminal, balanza, impresora, LLM ni Drive.
- [N/A] `make test-e2e`: modo backend, sin cambio de contrato (ver tabla).
- [x] Ninguna prueba usa servicios reales (solo SQLite temporal y `httptest`).
- [N/A] Importes y redondeo: la API solo lee; los importes salen en `*_centavos` int64 (`02-plan.md`).
- [N/A] Idempotencia y outbox: consulta de solo lectura, sin eventos (`02-plan.md`, «No emiten eventos»).
- [x] RN-21: la tarea no agrega acciones auditadas; el tablero solo lee `LOG_AUDITORIA`.
- [x] Secretos: `TestConsultar_DetalleRedactado` y `TestHTTPAuditoria_Contrato` comprueban que no salen `pin`, `token` ni `clave`; `04-revision.md` revisó las 54 acciones auditadas.
- [x] Tablas de registro de solo agregado: sin `DELETE` ni `UPDATE` nuevos (diff sin borrados).
- [x] Backend en `127.0.0.1`: sin cambios en la configuración de escucha.
- [x] `guardarrailes.py` sin errores (ver tabla).
- [N/A] Atajos y ayuda `H`: sin teclas nuevas.
- [x] `CHANGELOG.md`: entrada T-PC6-06 (+6 líneas).
- [N/A] ADR: no hubo decisión técnica nueva (`01-analisis.md` y `02-plan.md`: sin ADR ni migración).
- [x] Documento maestro sin cambios: `git diff 5b4bf5e -- docs/analisis-funcional.md` vacío.
- [x] Registro `docs/tareas/T-PC6-06/` completo: 01, 02, 03, 04, 06 y ESTADO; este 05 es el de F5.
## Criterio *Acepta* — prueba manual para el Dueño
Con backend y sesión del Dueño (`make dev` o el binario con `POS_*=falso`, y un dispositivo ya emparejado con cookie `pos_sesion`):
1. Hacer una venta con `Alt+…` de anulación (o devolución) como Cajero y autorizarla con el PIN del Dueño.
2. Consultar: `curl -s -b pos_sesion=<cookie> "http://127.0.0.1:7070/api/auditoria?desde=<hoy>&hasta=<hoy>"`.
   Debería ver: una entrada reciente con `usuario` (el Cajero), `autorizante` («Dueño») y `detalle` con los importes en `*_centavos` y sin `pin`.
3. Consultar `GET /api/auditoria/filtros` con la misma cookie: debería ver la acción de esa anulación en `acciones` y el Cajero en `usuarios`.
4. Repetir el paso 2 con la cookie de un Cajero: debería recibir `403 sin_permiso` «Esto lo puede hacer solo el Dueño.».
La pantalla «Auditoría» del panel todavía no existe: queda en `docs/tareas/FRONTEND-PENDIENTE.md` (modo backend).

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR**: todos los comandos en verde, trazabilidad 2/2, sin cambios de contrato existentes y registro completo.
