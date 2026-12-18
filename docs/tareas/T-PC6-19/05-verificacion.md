# Verificación — T-PC6-19

- `go test ./...` completo del backend (carril c1, antes de ajustar las pruebas viejas): solo fallaban las pruebas que daban por hecho que el alta no encola. Ajustadas, se volvieron a correr `./internal/catalogo/...`, `./internal/compras_ia/servicio` y `./migrations`: todo `ok` (catalogo/servicio 229 s, migraciones 247 s). Después se agregaron las comprobaciones de triggers por nombre y `foreign_key_check` en la prueba de migración: `ok`.
- `make lint`: exit 0 (go vet, staticcheck, eslint, svelte-check 0 errores 0 avisos).
- `make test-frontend` (Vitest, eslint, svelte-check): exit 0, incluida la prueba nueva de `etiquetasApi`.
- Guardarraíles: 0 errores, 0 avisos.
- `make test-e2e` no aplica: no cambia un contrato que la caja use (el motivo nuevo solo aparece en `GET /api/etiquetas`).
- Pruebas nuevas: `TestAlta_EncolaEtiquetaProductoNuevo`, `TestAltaRapida_EncolaEtiquetaProductoNuevo`, `TestImportacion_NoEncolaEtiquetas`, `TestMigracionEtiquetaProductoNuevo_SobreBaseConDatos` y la de Vitest (RF-13, CP-74).
