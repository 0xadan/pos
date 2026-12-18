# Verificación — T-PC5-04 (sobre HEAD con main adentro, 583bd45)

- `make lint`: go vet, `go vet -tags e2e`, staticcheck (ambos), build sin CGO, eslint y svelte-check (924 archivos, 0 errores, 0 avisos) verdes; guardarraíles 0 errores.
- Go (`go test ./...`): **78 paquetes ok, 1 en rojo** (`cmd/server`): `TestRestaurarBackup_VolverAtrasYPCNueva/volver-atras…` (`disk I/O error (8714)`). **Falla igual en main** (583bd45, `/home/arod/Projects/pos`), no es de la tarea; anotada en «Para el Dueño» para que la corrija la cola. Las pruebas de la tarea pasan: `TestRun_FotosDeProductos`, `TestRunNoCreaCarpetas`, `TestCatalogo_Columnas` (con `foto_path`), fotos del catálogo y de compras_ia (dominio, disco, servicio, HTTP, Gemini con `httptest`, falso, permisos).
- Vitest: 122 archivos, 3669 pruebas ok. `medir-ram_test.sh`, `instalacion_test.sh`: ok. Kit de agentes: 23 pruebas ok. (`make test` corta en el primer rojo de Go; los demás pasos se corrieron a mano.)
- `make test-e2e`: no corrido (modo backend §12; solo se agregan campos JSON).
- Gemini real: no probado (solo `httptest`).

## Pantalla (modo frontend, 2026-12-17, sobre 02844dbf con main 71728e75 adentro)
- `make test`: verde — Go 105 paquetes ok, Vitest 164+ archivos, **4304 pruebas ok**, kit y scripts ok.
- `make lint`: verde — go vet, staticcheck, eslint, svelte-check (1061 archivos, 0 errores, 0 avisos).
- `guardarrailes.py --base main --estricto`: 38 archivos, 0 errores, 0 avisos.
- `specs_afectadas.py 6eedd0a1 T-PC5-04` → `TODAS`: **e2e entera 583/583** (partes 214 + 180 + 189, sobre 5cd83910, tras la ronda 1).
- Ronda 2 (solo `PanelGenericos.svelte` y su spec): `make test-e2e SPEC=…` con `caja-pesables-foto`, `caja-pesables`, `productos-foto`, `productos-foto-webcam` y las 6 `caja-diseno*`: **74/74**.
- Comparación lado a lado: ficha 2 rondas OK (tanda 1); caja 2 rondas, OK (pares en `../pos-rediseno/T-PC5-04/pares/`, capturas en `../pos-rediseno/T-PC5-04/app/`, incluida `CajaPesablesFoto10.png`).
- No probado: webcam en Tauri (WebKitGTK) con cámara real; Gemini real (solo `POS_LLM=falso`).
