# Estado — CIERRE-PC-4 (modo backend)

Fase actual: auditoría corregida salvo R1 y R2 (rendimiento); sin CIERRE-PC-4.md ni tag todavía

## Hecho
- H1–H5, H9, H15 corregidos e integrados; H4 (0040) integrado en 6ff3e01.
- `make test` verde (Go 81 paquetes ok, Vitest 3669/3669, instalación y kit de agentes); `make lint` verde (svelte-check 924 archivos, 0 errores).
- `make test-e2e`: partes 1 (179) y 2 (133) verdes en una corrida, parte 3 (151) verde en otra. Fallas intermitentes por carga (load 15 de otros carriles): `consultar-ventas-factura` (carrera real: cobraba por API antes de que el escaneo agregara el ítem; arreglada esperando la fila) y `caja-modos:298` (pasa sola 18/18).
- `RENDIMIENTO-PC-4.md`: 0 bloqueantes; I1 y I2 → filas R1 y R2 de la auditoría.

## Falta (uno por iteración)
1. R1 (búsqueda con prefijo corto) y R2 (`ListarDeudores` sin paginar): flujo `corregir`, o diferirlos con condición como el Dueño delegado hizo en PC-3.
2. Escribir `docs/tareas/CIERRE-PC-4.md` (modelo: CIERRE-PC-3.md), confirmación del Dueño delegado, tag `backend-pc-4` (`git -C <principal> tag -a`), `cola.py terminar CIERRE-PC-4`.
3. H6–H8, H10–H14 son menores: van a la tarea «menores PC-3+PC-4» (el Dueño la suma al plan).
