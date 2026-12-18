# Verificación (2026-12-17, carril c2)
- `make test`: verde (Go, Vitest 4909→5047 tras traer main, scripts, instalación).
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores 0 avisos).
- `make test-frontend` tras traer main: 215 archivos, 5047 pruebas.
- e2e: suite entera (specs afectadas = TODAS): 3 partes, 7 fallas por carga (corrían `make test` a la vez); repetidas solas: 76/77 (publicar) y, tras traer main, `publicar` 6/6. `sinonimos` + `gestion-diseno-a` 12/12.
- RF-87, CP-64, CP-65 y HU-01 `@PC-5` con prueba (e2e `sinonimos.spec.ts`).
