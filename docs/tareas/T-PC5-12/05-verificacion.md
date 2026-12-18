# Verificación — T-PC5-12 (backend y pantalla)
- Backend (2026-12-15): `make test` y `make lint` verdes.
- Pantalla (2026-12-17, carril c3): `make test-frontend` verde (212 archivos, 5001 pruebas); `make lint` verde (eslint, svelte-check 0 errores).
- e2e de las specs afectadas (`specs_afectadas.py main T-PC5-12`): `combos.spec.ts`, `ofertas.spec.ts`, `caja-ofertas.spec.ts`: 30/30. La suite entera la corre el CI (decisión del Dueño, 2026-12-17).
- Trazabilidad: HU-11, CP-61, RF-85 a y b, RN-15, RN-21, CP-60 con pruebas que los citan.
- Revisión: alcance, dinero, pruebas, disenador; sin bloqueantes (ver 04).
