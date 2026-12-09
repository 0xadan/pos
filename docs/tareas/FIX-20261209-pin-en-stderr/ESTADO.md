# Estado — FIX-20261209-pin-en-stderr (PIN de prueba en el stderr del servidor)

| Campo | Valor |
| :--- | :--- |
| Fase actual | F0 — pendiente de arrancar (usar /pos:corregir) |
| Origen | Verificación de T-PC2-03 (05-verificacion.md) |
| Commit base | el de cierre de T-PC2-03 |

## Problema
`TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` (backend/cmd/server) falla de forma intermitente (≈1 de 100) porque detecta el PIN `7391` en el stderr del servidor.
Ocurre también en el commit anterior a T-PC2-03 (2867d53): preexistente. Rompe la regla "secretos nunca en logs".
Otro intermitente preexistente: `TestActualizarGuardia_RollbackMigracionFallida_CP33` (2 de 20, también en la base).

## Próximo paso
Reproducir con `go test -count=100 -run OutboxReinicio ./cmd/server`, encontrar quién escribe el PIN en stderr (¿`semilla_test.go` con `POS_E2E_PIN`, o el servidor?), cortarlo, y revisar CP33.
