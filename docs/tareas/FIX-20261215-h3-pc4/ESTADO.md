# Estado — Corrección H3 de PC-4 (`AUDITORIA-PC-4.md`, fila 3)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Sigue H15 (regresión de H1 en `TestRestaurarBackup_VolverAtrasYPCNueva`), después H4 |
| Rama | `corregir/pc-4-3` |
| Riesgo | medio (RN-21, dinero de fiado) |
| Requisitos | RN-21, RF-26 |

## Qué era
Un Cajero podía subir el límite de fiado de un cliente sin PIN ni auditoría y después vender fiado dentro del límite nuevo.

## Arreglo
`ActualizarCliente` y `CrearCliente` piden el PIN del Dueño (campo `pin`) cuando opera un Cajero y el límite cambia; queda `LIMITE_FIADO_CAMBIADO` (usuario = Cajero, autorizado_por = Dueño). El Dueño no pide PIN ni deja rastro nuevo.

## Evidencia
- `TestOperadorModulos_LimiteFiadoDelCajeroPidePIN` (sin PIN 409, PIN malo 403, sin cambio de límite sin PIN, PIN bueno 200 + auditoría). Mutación (quitar la condición de rol) la hace fallar.
- `make lint` verde. `make test`: verde salvo `TestRestaurarBackup_VolverAtrasYPCNueva`, que falla igual en `main` (regresión del arreglo de H1; anotada como H15).
