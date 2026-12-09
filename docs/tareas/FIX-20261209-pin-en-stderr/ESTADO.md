# Estado — FIX-20261209-pin-en-stderr (PIN de prueba en el stderr del servidor)

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Origen | Verificación de T-PC2-03 (05-verificacion.md) |
| Commit base | el de cierre de T-PC2-03 |

## Problema
`TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` (backend/cmd/server) falla de forma intermitente (≈1 de 100) porque detecta el PIN `7391` en el stderr del servidor.
Ocurre también en el commit anterior a T-PC2-03 (2867d53): preexistente. Rompe la regla "secretos nunca en logs".
Otro intermitente preexistente: `TestActualizarGuardia_RollbackMigracionFallida_CP33` (2 de 20, también en la base).

## Próximo paso
Reproducir con `go test -count=100 -run OutboxReinicio ./cmd/server`, encontrar quién escribe el PIN en stderr (¿`semilla_test.go` con `POS_E2E_PIN`, o el servidor?), cortarlo, y revisar CP33.

## Resultado
- Causa: **falso positivo**, no filtración. El detector `strings.Contains(stderr, "7391")` coincidía con los nanosegundos de la hora del log (`...:37.547391814Z`). Probabilidad ~1–2 %.
- Arreglo (solo pruebas): `registro.PINEnSalida` en `backend/internal/shared/registro/pinensalida.go` (no cuenta el PIN si está pegado a otros dígitos), usado en `cobro_test.go`, `semilla_e2e_test.go`, `pruebaimpresora_test.go`, `sesion/http_test.go` y `configuracion/http_test.go`. Prueba de tabla `TestPINEnSalida_NoConfundeMarcasDeTiempo` (roja antes, verde después).
- Evidencia: 300 corridas de `TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` en verde (antes 2/100 y 2/150 rojas). `make lint` y `go test ./cmd/server ./internal/shared/...` en verde.
- CP33 (`TestActualizarGuardia_RollbackMigracionFallida_CP33`): no se reprodujo en 40 corridas aisladas; probablemente solo bajo carga. Sin tocar.
