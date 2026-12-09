# Revisión — T-PC2-05

Revisores: alcance, pagos, datos, dinero, seguridad, caja. Ronda 1 (2026-12-09). Ningún BLOQUEANTE.

| # | Revisor | Sev. | Hallazgo | Resolución |
| :-- | :-- | :-- | :-- | :-- |
| 1 | dinero | IMPORTANTE | `mercadopago/pagos.go:134` parsea con `ParsearCentavos` (redondea >2 decimales): `12999.995` coincidiría con $13.000 | Usar `dinero.ParsearPuntoExacto`; descartar ese pago; casos `13000.005`, `1.3E+4`, negativo |
| 2 | pagos | IMPORTANTE | `limit=30` sin paginar: más de 30 aprobados en la ventana pueden dejar afuera la transferencia | Paginar mientras `paging.total` > leídos (tope 5 páginas) + prueba httptest |
| 3 | pagos | IMPORTANTE | Cancelar/Pasar a Manual con candidata visible deja el pago real sin `mp:<id>` (riesgo CP-21) | Aceptado (plan; T-PC2-07). Aviso en pantalla al pasar a Manual si hay candidatas; anotar en ADR 0032, CHANGELOG y T-PC2-07 (F6) |
| 4 | caja | IMPORTANTE | Aviso de candidata suena con `audio.error()` | `audio.ok()`; ajustar conteo de tonos del e2e |
| 5 | caja | IMPORTANTE | Con 1 tarjeta Enter no hace nada hasta ↓ | Con exactamente 1 candidata queda preseleccionada (no cierra sola; confirma Enter/botón). Con 2+ sigue sin elegida. Prueba nueva |
| 6 | caja | IMPORTANTE | `listbox/option` con botones adentro (ARIA inválido) | `ul/li` con `aria-current`; ajustar e2e |
| 7 | caja | MENOR | Lógica de teclas en el componente; botones «Confirmar» sin nombre distinto | Extraer `teclaEspera` pura a `cobroQR.ts` + Vitest; `aria-label` con monto y hora |
| 8 | datos | MENOR | `cerrarTransferencia` deja candidatas viejas en `respuesta_json` | `Candidatas = nil` al cerrar |
| 9 | seguridad/pagos | MENOR | Comentario de `configQR` quedó sobre `pagosMPDe` (`main.go`) | Reubicar |
| 10 | alcance | ALTO (docs) | Faltan ADR 0032, CLAUDE.md/AGENTS.md (Red, stack), CHANGELOG, nota en ADR 0002; CollectorID=0 no descarta | F6 (documentador) |
| 11 | pagos | MENOR | 401/403 se ve como "sin conexión" y el poller sigue | Se deja (igual que QR hoy); anotar |
| 12 | caja | MENOR | F5 vuelve a sonar por candidatas ya guardadas | Se deja; anotar |
| 13 | seguridad/datos | info | `E2EFin` (6 caracteres) persistido y en WS; intento sin vencimiento tras la ventana | Decisión consciente / ya decidido por el Dueño |
| 14 | dinero | MEDIO | Paginación por offset repite un pago entre páginas; `Candidatas` no deduplica y daba falsa ambigüedad (CP-06, RN-12) | Resuelto: dedupe por id en `BuscarPagos` y `Candidatas` |

## Ronda 1 — cierre
Re-revisión: dinero (#1 OK; #14 dedupe por id, resuelto), pagos (#2, #3, #8 OK; BAJO `paging.total` ausente: corte en página 1 → ahora sigue si la página viene llena, sin prueba propia), caja (#3–#7 y #12 OK; #12 quedó resuelto, no "se deja").
Menores que quedan: sin aserción e2e de que el aviso de candidata no sube `tonosError`; confirmar que `CajaPC` ignora Enter durante la espera (el e2e de Enter pasa). #11 (401/403 se ve como "sin conexión") sin cambios.
Pendiente de F6: fila #10 (ADR 0032, CLAUDE.md/AGENTS.md, CHANGELOG, nota en ADR 0002, aviso para T-PC2-07).
Resultado: 0 bloqueantes, 0 importantes abiertos. Una sola ronda.
