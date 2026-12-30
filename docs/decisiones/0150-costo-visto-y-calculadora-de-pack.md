# 0150 — Calculadora de pack: la cuenta en el celular y el costo visto como cotización

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND2-02
- Requisitos: RF-42, RF-24, RF-17, RN-17, RN-30, HU-10

## Contexto

En el mayorista casi nunca hay conexión con el local. La calculadora tiene que decir ahí cuánto sale cada uno, si conviene
y qué precio de venta daría. Lo que se guarda no puede cambiar el costo del producto.

## Decisión

1. **La cuenta se hace siempre en el celular**, con conexión o sin ella: `precioDesdeCosto` y `costoUnitarioDePack`
   (`frontend/src/lib/dinero.ts`), con los mismos vectores que Go (`testdata/dinero/`). Un solo camino da un solo resultado.
2. **La ganancia de cada categoría y el redondeo viajan en la copia**, solo al Dueño. Se borran con los costos cuando entra
   otra persona. Al Cajero y al Encargado la PC no se los manda.
3. **El costo visto usa las tablas de las listas** (`lista_proveedor_carga` y `lista_proveedor_item`): es una carga de un
   producto con `costo_visto = 1`. La comparación de RF-17 lo toma sin cambios y «Listas cargadas» no lo cuenta.
4. **Se guarda como precio final**, con impuestos: es lo que se compara con el último costo, y la pantalla lo dice.
5. **Una clave por guardado.** La fecha la pone la PC y no entra en la huella, así repetirlo pasada la medianoche devuelve el
   primero. Sin conexión no se guarda: la cola es de T-AND2-05.
6. **Sin librería nueva.** La cámara ya usa `zxing-wasm` (ADR 0145).

## Alternativas

- Pedirle el precio sugerido a la PC cuando hay conexión: dos caminos que podrían no coincidir.
- Una tabla propia: la comparación leería de dos lugares.

## Consecuencias

- Si cambia `PrecioDesdeCosto` en Go, cambia también en `dinero.ts`; los vectores lo controlan.
- Para corregir un costo visto mal cargado se guarda otro del mismo proveedor: vale el último.
