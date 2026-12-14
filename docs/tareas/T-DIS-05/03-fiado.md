# T-DIS-05 — Tanda 6, parte fiado (CobroFiado)

Rama `t-dis-05-fiado` (worktree aparte). Relevamiento sección 15; lado a lado en
`pos-rediseno/t-dis-05/t6f/lado-CobroFiado.png` (1366×768, cliente con deuda $12.500 y límite $50.000).

## Hecho
- 15.1: rótulo «Cliente» (13 px, mayúsculas) en lugar del título «Fiado»; en mixto sigue «Quitar» a la derecha.
- 15.3: «Límite $50.000» (o «Sin tope»), sin «de fiado:».
- 15.2: botón «Cambiar» de 48 px (decisión 1). Abre «Asignar cliente», el mismo modal de W, sin backend nuevo:
  `CajaPC` cierra el cobro, abre el modal y, al asignar o al salir con Esc, vuelve a abrir el cobro y elige
  Fiado (`modalCobroRef.elegirFiado()`). La acción llega a `PanelFiado` por contexto
  (`components/cobro/contextoFiado.ts`), así **ModalCobro.svelte no se tocó**. Sin contexto no se muestra.
- Panel con `line-height: normal` como el lienzo; bandas de 15 px (padding 12/16, separación 10).
- `cifrasFiado` sin cambios: el lienzo muestra las mismas cifras.

## Desvíos
- «Cambiar» no aparece en mixto: reabrir el cobro perdería los montos tipeados de los otros medios.
- Si quitan el cliente en el modal, vuelve al cobro y `elegirFiado` avisa «Asigná un cliente (W)…» como hoy.

## Fuera de esta parte (otros agentes)
- 15.5 notas en la lista («Sin cuenta», nombre del cliente), alto de los medios y fondo del velo: CobroSelector/MarcoCobro.
- 15.6/15.7 pie: CobroPie.
- `e2e/cobro-diseno.spec.ts` (tanda 4) exige `Cambiar` con count 0: hay que quitar esa línea (no la edité, es del árbol principal).

## Pruebas
- `e2e/cobro-fiado-diseno.spec.ts` (nueva, ayudas en `e2e/ayudas-fiado.ts`): medidas del lienzo y «Cambiar» ida y vuelta.
- Vitest 3220, `make lint` verde.
