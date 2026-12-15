# Verificación — T-PC5-04 (sobre HEAD con main adentro, 583bd45)

- `make lint`: go vet, `go vet -tags e2e`, staticcheck (ambos), build sin CGO, eslint y svelte-check (924 archivos, 0 errores, 0 avisos) verdes; guardarraíles 0 errores.
- Go (`go test ./...`): **78 paquetes ok, 1 en rojo** (`cmd/server`): `TestRestaurarBackup_VolverAtrasYPCNueva/volver-atras…` (`disk I/O error (8714)`). **Falla igual en main** (583bd45, `/home/arod/Projects/pos`), no es de la tarea; anotada en «Para el Dueño» para que la corrija la cola. Las pruebas de la tarea pasan: `TestRun_FotosDeProductos`, `TestRunNoCreaCarpetas`, `TestCatalogo_Columnas` (con `foto_path`), fotos del catálogo y de compras_ia (dominio, disco, servicio, HTTP, Gemini con `httptest`, falso, permisos).
- Vitest: 122 archivos, 3669 pruebas ok. `medir-ram_test.sh`, `instalacion_test.sh`: ok. Kit de agentes: 23 pruebas ok. (`make test` corta en el primer rojo de Go; los demás pasos se corrieron a mano.)
- `make test-e2e`: no corrido (modo backend §12; solo se agregan campos JSON).
- Gemini real: no probado (solo `httptest`).
