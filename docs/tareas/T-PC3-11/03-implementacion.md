# Implementación — T-PC3-11 (desvíos del plan)

El plan aprobado está en `02-plan.md`. Acá solo los desvíos y lo que quedó abierto.

## Desvíos
1. **Falso `pagos.go`** (`backend/internal/pagos/adaptadores/falso/pagos.go`): los cobros simulados se pegan al final de la ventana («recién llegados»), para que la facturación automática (RN-23.2, compara con `facturar_desde`) los tome. Antes quedaban repartidos en la ventana.
2. **Baja y QuitarMP apagan la facturación** (F7): `CambiarEstadoCuenta` (baja) y `QuitarMP` ponen `facturar_automatico = 0`. No estaba en el plan. Evita que una cuenta reactivada facture con el `facturar_desde` viejo.
3. **Nombre del test Vitest**: el plan decía `CobrosRecibidos.test.ts` en `frontend/src/views/`. La prueba es `frontend/src/lib/cobrosFacturacion.test.ts` (la lógica sale de la vista).
4. **Tope RN-09**: el backend lo lee de `features` al arrancar y lo congela en el evento (`cmd/server/main.go`). La pantalla lo muestra desde `GET /api/configuracion`. Se documenta en ADR 0047.
5. **Índice en 0032**: el índice de lectura por `cobro_recibido_id` (revisión D1) va en `0032_indice_cobro_comprobante.sql`, no en `0031`: las migraciones aplicadas no se editan (checksum).
6. **Motivo de «A revisar»**: se recalcula con la configuración de hoy, no se guarda. Consecuencia en ADR 0047.

## Abierto (no bloquea el cierre, se registra)
- Doble clic en «Facturar» (D5): el choque del índice único devuelve `ErrSerieOcupada`; falta prueba que confirme que el segundo evento cierra sin emitir.
- Auditoría de PIN fallido de `ConfigurarFacturacionCobros` (S2): sigue con `AccionConfiguracionCambiada` en `pagos/servicio/servicio.go`.
- CUIT emisor leído al emitir (F8) y marca de falta de PV o certificado (F9).
- Rubro dado de baja (`rubro.deleted_at`) no lo mira el worker (P6).
- NC parcial solo por API (sin botón en pantalla).
