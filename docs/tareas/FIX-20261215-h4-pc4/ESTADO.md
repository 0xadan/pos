# Estado — Corrección H4 de PC-4 (`AUDITORIA-PC-4.md`, fila 4)

| Campo | Valor |
| :--- | :--- |
| Fase actual | hecha en la rama; sin integrar (espera migraciones 0038 y 0039) |
| Próximo paso | Cuando 0038 (T-PC5-04) y 0039 (T-PC5-01) estén en main: `cola.py desbloquear CIERRE-PC-4`, `git merge main` en `corregir/pc-4-4`, `make test`, `carril.sh integrar corregir/pc-4-4 "Merge corregir PC-4 H4: turno de origen de las notas"` |
| Rama | `corregir/pc-4-4` |
| Riesgo | bajo (migración aditiva, columna nullable) |

## Qué era
`nota_turno` no guardaba el turno abierto al escribirla (maestro 7.2, `CAJA_TURNO ||--o{ NOTA_TURNO`).

## Arreglo
Migración **0040** (reservada; el runner no admite huecos): `turno_origen_id` NULL + disparador `nota_turno_inmutable` que también lo protege. `CrearNota` lo carga con el turno abierto. Los nombres de columnas distintos del maestro (`creada_por`, `hecha_por`, `dispositivo_id`) quedan para una propuesta junto con H11.

## Evidencia
`TestCrearNota_GuardaElTurnoDeOrigen`. Con el archivo renombrado a 0038 solo para probar: `go test ./internal/contabilidad/... ./migrations/...` verde. `gofmt` y `go vet` limpios. Falta `make test` y `make lint` completos en main tras la integración.
