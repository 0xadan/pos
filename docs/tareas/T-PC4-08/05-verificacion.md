# Verificación — T-PC4-08 parte (b) pantalla

Rama `tarea/T-PC4-08` (base main `3d5dfe6f`), 2026-12-17, carril c1, commit `8e08a368` + ajuste de `caja-diseno-estados.spec.ts`:

- `make test`: verde (salida 0): 105 paquetes Go `ok`, Vitest 146 archivos / 3994 pruebas, kit de agentes 71 pruebas OK.
- `make lint`: verde (salida 0): go vet, staticcheck, eslint y svelte-check (987 archivos, 0 errores, 0 advertencias).
- `make test-e2e` completo (3 partes, 621 s): parte 1 195 ok y 1 falla, partes 2 (153) y 3 (167) ok. La falla era `caja-diseno-estados.spec.ts:359`, que compara la lista exacta del menú «Caja y cierres» y no tenía «Notas» (orden igual al dibujo `CajaCierresNotas`: después de «Cierre Z»). Se agregó «Notas» a la lista esperada y la spec repetida dio 10/10. Total: 516/516.
- Specs nuevas: `notas-turno.spec.ts` 14/14 (HU-06, CP-72, RF-91, `@PC-4`), `notas-diseno.spec.ts` 5/5 (16 capturas).
- `guardarrailes.py --base 3d5dfe6f`: 35 archivos, 0 errores, 0 avisos. `trazabilidad.py --tarea T-PC4-08`: 3/3 (RF-91, HU-06, CP-72).
- Revisión: `04-revision.md` (alcance, caja, comparación de diseño), sin abiertos bloqueantes ni importantes. Comparación en `04b-comparacion.md`: 3 diferencias corregidas en la ronda 1.
- Sin cambios en Go, `config/atajos.json` ni el documento maestro. Funciona sin internet (solo API local).

# Verificación — T-PC4-08

Con `main` (c394017, incluye la migración 0036 de T-PC4-07) mergeado en la rama, 2026-12-15, carril c1:

- `make lint`: verde (go vet, staticcheck, eslint, svelte-check: 924 archivos, 0 errores, 0 advertencias).
- `make test`: verde (salida 0): 91 paquetes Go `ok`, Vitest 122 archivos / 3669 pruebas, kit de agentes 20 pruebas OK.
- `make test-e2e`: no corresponde (modo backend, sin pantalla).
- Pruebas nuevas: 7 de servicio/dominio y 3 de API citan RF-91 y CP-72; se ajustó la prueba de la apertura (`notas_pendientes`) y la lista de tablas STRICT. `trazabilidad.py --tarea T-PC4-08`: 3/3.
- Revisión: `04-revision.md` (alcance y datos), sin abiertos bloqueantes ni importantes.
