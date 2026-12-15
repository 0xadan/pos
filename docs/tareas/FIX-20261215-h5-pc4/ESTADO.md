# Estado — Corrección H5 de PC-4 (`AUDITORIA-PC-4.md`, fila 5)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Integrar H4 (`corregir/pc-4-4`, migración 0040) cuando lleguen 0038 y 0039 a main; después H6–H14 (menores) uno por iteración |
| Rama | `corregir/pc-4-5` |
| Riesgo | bajo |

## Arreglo
El sondeo automático de Drive corría sin que el apagado lo parara. Ahora `Servicio.Detener()` cancela la conexión en curso y espera la goroutine (WaitGroup); `pararSubidorDrive` lo llama antes de cerrar la base.

## Evidencia
`TestDetener_EsperaAlSondeoAutomatico`; `go test ./internal/backups/...` y `./cmd/server` verdes; `make lint` verde.
