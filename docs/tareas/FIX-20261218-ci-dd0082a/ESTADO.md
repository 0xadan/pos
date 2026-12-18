# Estado — CI en rojo en main dd0082a (run 50217913631)

Fase actual: cerrada — rama `corregir/ci-dd0082a` · carril c3 · motor claude. Solo pruebas e2e (sin cambios en `src/` ni backend).

## Qué era (4 fallas, todas de estado compartido del CI en serie)
1. `caja-apertura.spec.ts:95` (falla en las tres últimas corridas): una spec anterior (`asistente.spec.ts`) deja el turno abierto y la spec asume caja sin turno. Reproducido en local con `ajustes-devoluciones + asistente + caja-apertura`. Arreglo: `beforeAll` que cierra el turno por API.
2. `caja-pesables-foto.spec.ts:184`: PLU 370–376 ya usados por otra spec (409 `plu_repetido`). Arreglo: toma 7 PLU libres del rango 100–399.
3. `conciliacion.spec.ts:36`: con varios CUIT la tarjeta viene plegada y `cuit-cobrado` no existe. Arreglo: abrir la tarjeta si está plegada.
4. `configuracion-backup-drive.spec.ts:241`: `getByRole('alert')` ambiguo desde que la sección de frase (T-PC6-14) suma otra alerta. Arreglo: `#backup-datos-error`.

## Verificación
Cada spec corrida sola y la 1 en el orden del CI: verde. eslint y svelte-check sin avisos. Falta la prueba real: `ci-verde.sh` sobre el main nuevo.
