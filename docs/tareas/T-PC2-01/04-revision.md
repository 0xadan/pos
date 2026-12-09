# Revisión — T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas

## Revisores ejecutados (ronda 1)
| Revisor | Veredicto | Bloqueantes | Importantes | Sugerencias |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 1 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-pagos` | CAMBIOS REQUERIDOS | 0 | 2 | 2 |

## Resolución de hallazgos
- **[IMPORTANTE — `revisor-pagos`] MP→MP no validada en la PoC (`0002-deteccion-transferencias.md`):** aclarado explícitamente en ADR `0002` que lo validado son transferencias externas al CVU (`account_fund` / `bank_transfer` / `cvu`) y dejado como paso previo a fijar los filtros en `T-PC2-05` verificar 1 transferencia MP→MP con el mismo script saneado.
- **[IMPORTANTE — `revisor-pagos`] Sucursal/caja previa incompatible en Paso 3 (`persona.md`):** actualizado Paso 3.4/3.5 para exigir `config.qr.operating_mode == "pdv"` y `external_id` alfanumérico, y usar el `external_id` real de la sucursal (o `store_id` si no tiene `external_id`).
- **[SUGERENCIA — `revisor-pagos`] Precisiones para `T-PC2-05` (`0002-deteccion-transferencias.md`):** incorporadas: `id` como `int64` con prefijo `mp:<id>` en `pago.id_externo`, igualdad exacta con `dinero.ParsearCentavos` (sin `float64`) y comparación de `date_created` en UTC.
- **[SUGERENCIA — `revisor-pagos`] Placeholders de `location` y `alias`/`cvu` (`persona.md`):** incorporados en Paso 3.3 y lista de datos privados.
- **[SUGERENCIA — `revisor-alcance`] Nota de aplazamiento del Paso 3 en `docs/PLAN_IMPLEMENTACION.md`:** se incluye al tildar `T-PC2-01` en F7.

## Estado tras correcciones
Todos los hallazgos importantes y sugerencias de documentación fueron resueltos sin introducir código ni secretos. Lista para F5 (`verificador`).
