# Implementación — T-AND2-01 Snapshot offline

## Backend
Cuatro rutas de solo lectura, una por módulo: `GET /api/celular/copia/{catalogo?desde=,ofertas,cuentas,clientes}`. Sin migración ni dependencias.

- El catálogo va por diferencias (`updated_at` del producto o de un código; lo dado de baja va en `borrados`). El cursor es la hora del servidor menos 5 minutos. Un cursor vacío, ilegible o futuro devuelve la copia entera.
- `control` (cantidad de productos, de códigos y suma de precios) deja que el celular compruebe que quedó igual; si no, baja todo.
- Quitar o mover un código marca `updated_at` del producto del que salió: si no, el celular no se enteraba.
- Permisos: costos solo Dueño; proveedores Dueño y Encargado; cuentas y clientes Dueño y Cajero.

## Celular
- `lib/copia.ts` (puro), `lib/copiaIDB.ts` (IndexedDB, una transacción por escritura), `stores/copia.svelte.ts` (cuándo se baja, de quién es), `lib/catalogoConCopia.ts` (sin conexión contesta la copia), `lib/textoCopia.ts` y `vistas/Datos.svelte`.
- Se actualiza al entrar, al volver a la app y cada 5 minutos con la app a la vista.
- Sin conexión y sin nadie adentro, la app abre en Productos con lo guardado.

## Desvíos del plan
- Ninguno en rutas ni datos. Los textos con más de 24 horas quedaron distintos con y sin conexión; la lámina 04g se corrigió.

## Pruebas
- Go: `cmd/server/celulares_copia_test.go` (9) y las listas exactas de rutas y permisos.
- Vitest: `copia.test.ts`, `textoCopia.test.ts`, `catalogoConCopia.test.ts`, `copia.svelte.test.ts`.
- Playwright: `e2e/celular-copia.spec.ts` (2). En `celular.spec.ts`, «Sin conexión con el local» se revisa antes de que entre alguien, porque con datos guardados ahora se consulta.
