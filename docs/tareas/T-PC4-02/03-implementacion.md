# T-PC4-02 — Implementación

Tres tandas (commits 82a153f, 23dd7ce, 452a5f3) más la ronda 1 de F4.

## Desvíos del plan
- `CambiarPINDueno` usa `SiemprePIN`: la prueba de tanda 3 mostró que un Dueño verificado en el dispositivo podía cambiar su propio PIN sin escribirlo.
- Tres pruebas viejas se ajustaron porque cambiaron contratos (`servicio_test` x2, `esquema_test`).
- Pruebas de tanda 3 en `cmd/server/operador_modulos_test.go` (además de `operador_test.go` previsto).

## Ronda 1 de revisión (F4)
Ver `04-revision.md`.
