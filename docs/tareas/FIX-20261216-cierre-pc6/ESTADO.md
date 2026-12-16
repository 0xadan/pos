# Estado — CIERRE-PC-6 (modo backend)

Fase actual: en curso — falta corregir H1 (IMPORTANTE), rendimiento, CI, CIERRE-PC-6.md, delegado y tag
Motor: claude · Carril: c1 · Rama: `cierre/PC-6` desde `c088693`

## Hecho (iteración 1, carril c1, 2026-12-16)
- Paso 2: las 10 tareas abiertas de PC-6 están `F7 — cerrada salvo [Frontend]` (T-PC6-18 además `[Persona]`); T-PC6-08 está en `fuera_de_backend`; T-PC6-07 fuera del alcance.
- Paso 3: `trazabilidad.py --etapa PC-6`: 35/35 cubiertos.
- Paso 4: `make lint` ✅ (1 min 45 s; svelte-check 924 archivos, 0/0). `make test` ✅ (5 min 52 s; Go 105 paquetes ok, 0 FAIL; Vitest 122 archivos / 3669; kit 71 OK; instalación ok). `make test-e2e` ✅ entera: 179 + 133 + 151 = 463, 0 fallas, 584 s (antes, una corrida cortada por el tope de 10 min y otra con la parte 2 sin arrancar por el puerto 7172 tomado por la anterior; partes 1 y 3 verdes las dos veces).
- Paso 5: `docs/tareas/AUDITORIA-PC-6.md`: 0 BLOQUEANTE, 2 IMPORTANTE (H1 pool de lectura anidado en `ProductosParaOferta`; H2 e2e intermitentes → bajado a MENOR con la e2e verde), 8 MENOR.

## Próximo paso
1. H1 con el flujo `corregir` en `corregir/pc-6-1` (registro `docs/tareas/FIX-20261216-h1-pc6/`): prueba de 5 `Activar`/`CartelesPartes` concurrentes con timeout que hoy se traba; arreglo: `catservicio.CategoriaEn(ctx, q, id)` usado por `ofertas/adaptadores/catalogo/adaptador.go:72`.
2. `revisor-rendimiento` (máquina sin carga) → `RENDIMIENTO-PC-6.md` (incluir H10: comparativa de listas y auditoría con años).
3. `ci-verde.sh`, `CIERRE-PC-6.md` con «En corto», Dueño delegado, tag `backend-pc-6`, `cola.py terminar CIERRE-PC-6`.
