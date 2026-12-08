# Cierre — T-PC1-25

## Qué quedó
- Backup local cifrado al Cierre Z con `VACUUM INTO`, clave envuelta y frase.
- Restauración técnica con PIN, frase, integridad SQLite y rollback global.
- Ruta configurable `POS_DIR_BACKUPS` y aviso mensual.
- Modal del Z pide la frase del Dueño.

## Fuera
- Restauración física en otra PC y prueba con hardware real.
- Google Drive (T-PC4-03).

## Verificación
- `make test`: verde.
- `make lint`: verde.
- Trazabilidad: 4/4.

## Paso manual
- Validación final: restaurar en otra PC con el subcomando y verificar las ventas.

## Commit propuesto
`T-PC1-25: agrega backup local y restauración cifrada`
