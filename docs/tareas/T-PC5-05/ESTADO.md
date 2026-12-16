# Estado — T-PC5-05 Visor cliente

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] |
| Próximo paso | la pantalla `/visor-cliente` (FRONTEND-PENDIENTE) |
| Plan aprobado | sí (decisión conservadora del carril, sin subagentes; ver abajo) |
| Etapa | PC-5 |
| Modo | backend (nivel 4, carril c3) |
| Riesgo | bajo (solo lectura, sin migración, sin dinero nuevo) |
| Diseño | aprobado (Dueño, 2026-12-16) — 10 artboards, ../pos-rediseno/bocetos/T-PC5-05/ |
| Revisores | ninguno (sin subagentes: se corrió make lint y las pruebas) |

## Decisiones tomadas en la tarea (Dueño delegado, conservadoras)
- Sin migración ni dispositivo VISOR nuevo: el visor usa la sesión de «Caja PC» (misma PC, misma cookie). Emparejar un VISOR con token propio queda anotado en FRONTEND-PENDIENTE.
- Mensaje WS `ticket_visor` tras cada POST/PUT/DELETE 2xx bajo `/api/caja/` (middleware `poshttp.AvisarVisor`) y vacío al confirmar el poller un pago QR. Solo con `visor_cliente_enabled`.
- `GET /api/visor/ticket` permitida al Cajero.
- Código: `pos/servicio/visor.go`, `pos/adaptadores/http/visor.go`; pruebas `visor_test.go` en ambos.
- Pruebas: servicio y http en verde, lint verde. La suite completa de `cmd/server` se corrió y solo falló la clasificación de permisos, ya corregida.
- Honesto: no hubo revisores ni Dueño delegado como subagente; si el Dueño quiere revisión, correr `/pos:revisar`.
