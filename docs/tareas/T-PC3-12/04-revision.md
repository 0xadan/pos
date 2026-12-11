# Revisión F4 — T-PC3-12 (ronda 1)

Revisores: fiscal+dinero, datos+pagos, pruebas (mutación), seguridad, caja, alcance. **0 bloqueantes, 0 importantes.**

| # | Sev. | Origen | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| 1 | MEDIA | caja/fiscal | `ModalCobroCC`: si la consulta de aptitud falla, queda la respuesta vieja (bloque obligatorio/ausente con datos que ya no valen) | CORREGIDO |
| 2 | BAJA | caja/fiscal | `faltaReceptor` no se limpia al cambiar el monto | CORREGIDO |
| 3 | BAJA | caja | condiciones IVA no se reintentan si falla la primera carga | CORREGIDO |
| 4 | BAJA | caja | texto «Pedí DNI, CUIT o CUIL» duplicado | CORREGIDO |
| 5 | BAJA | seguridad | error no `*dominio.Error` de `validarReceptor` se devuelve como 400 con `err.Error()` | CORREGIDO |
| 6 | MENOR | fiscal | `slog.Warn` de «sin receptor» sale 2 veces por entrega | CORREGIDO |
| 7 | MENOR | datos | abono mayor a la deuda falla antes, en `facturableDe`, con el mismo mensaje | sin cambio |
| 8 | MENOR | pruebas | mutantes M2b y M2c vivos: equivalentes; la tabla de paridad no mata M4 sola (la mata `AbonosViejosRegularizados`) | aceptado |
| 9 | INFO | caja | `data-texto-libre` inofensivo; resumen tras cobro digital razonable | sin cambio |

Pruebas tocadas por dev-backend tras escritas (esquema 14 columnas, `cablearReceptorCC`, `intentos` según outbox): no debilitan nada (revisor-pruebas).
