# Revisión — T-PC1-23 Cuentas de cobro y medios en modo Manual

## Ronda 1 (2026-12-07)
| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 0 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-dinero` | APROBADO | 0 | 0 | 1 |
| `revisor-pagos` | APROBADO | 0 | 0 | 1 |
| `revisor-caja` | APROBADO | 0 | 0 | 1 |
| `revisor-datos` | CAMBIOS REQUERIDOS | 1 | 1 | 1 |

### Hallazgos a corregir (dev-backend → re-revisa `revisor-datos`)
- **[BLOQUEANTE]** (`revisor-datos`) `0013_cuentas_cobro_manual.sql` y `pagos/adaptadores/sqlite/repositorio.go`: faltan `deleted_at` y `CHECK ((activo = 1) = (deleted_at IS NULL))` en los maestros `cuit_monotributo` y `cuenta_cobro` (doc §7.2).
- **[IMPORTANTE]** (`revisor-datos`) `pagos/adaptadores/sqlite/repositorio.go`: `CambiarEstadoCuit` y `CambiarEstadoCuenta` deben filtrar `AND activo = ?` en el `WHERE` y validar `RowsAffected() == 1` para evitar doble baja/reactivación concurrente.
- **[MENOR]** (`revisor-datos`) `pagos/adaptadores/sqlite/repositorio.go`: truncar `ahora` a milisegundos (o releer) en `InsertarCuit` e inicializar slices vacíos `[]T{}` en `ListarCuits`/`ListarCuentas`.

### Hallazgos menores anotados (no bloquean)
- `revisor-dinero`: acotar `pb <= 1_000_000` en Go para simetría estricta con TS y ajustar JSDoc `> 9999,99%` en `dinero.ts`.
- `revisor-pagos`: propagar `TerminalID` en `pos/dominio.CuentaCobro` y `CobrarTicket` al encarar PC-2 (MP Point).
- `revisor-caja`: distinguir aviso `"No hay cuentas habilitadas..."` cuando se pulsa `2`/`3`/`4` por teclado sin cuentas cargadas.

## Ronda 2 (re-revisión `revisor-datos`, 2026-12-07)
- `revisor-datos`: **APROBADO** sin hallazgos (`deleted_at` + `CHECK`, `AND activo = ?` + `RowsAffected() == 1`, truncado a ms y slices no nulos verificados con `migrar_test.go` y `repositorio_test.go`).
- **Resultado F4:** 6/6 revisores **APROBADO**. Listo para F5.
