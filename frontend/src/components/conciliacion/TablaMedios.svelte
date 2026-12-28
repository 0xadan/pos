<script lang="ts">
  // «<Mes> por medio de pago» (N10, RF-89): lo que da el backend y «Sin facturar» = cobrado − facturado, en centavos
  // enteros. Puede dar negativo (factura de este mes de un cobro anterior, o devolución sin Nota de Crédito): se muestra
  // tal cual. El efectivo y el fiado no entran.
  import type { MedioMes } from '../../lib/conciliacionApi'
  import { nombreMedio } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Estado from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas }: { filas: readonly MedioMes[] } = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5rem_7.5rem_7.5rem_6.875rem]'
  const total = $derived(
    filas.reduce(
      (t, m) => ({ cobros: t.cobros + m.cobros, cobrado: t.cobrado + m.cobradoCentavos, facturado: t.facturado + m.facturadoCentavos }),
      { cobros: 0, cobrado: 0, facturado: 0 },
    ),
  )
</script>

<Rejilla
  etiqueta="Por medio de pago"
  columnas={COLUMNAS}
  encabezados={[
    { texto: 'Medio' },
    { texto: 'Cobros', derecha: true },
    { texto: 'Cobrado', derecha: true },
    { texto: 'Facturado', derecha: true },
    { texto: 'Sin facturar', derecha: true },
  ]}
  testid="tabla-medios"
>
  {#each filas as m (m.medio)}
    {@const sin = m.cobradoCentavos - m.facturadoCentavos}
    <div role="row" class="grid h-10 items-center gap-2.5 border-b border-linea-renglon px-3 {COLUMNAS}" data-testid="fila-medio" data-medio={m.medio}>
      <span role="cell" class="truncate">{nombreMedio(m.medio)}</span>
      <span role="cell" class="text-right">{m.cobros}</span>
      <span role="cell" class="text-right font-bold">{formatearPantalla(m.cobradoCentavos)}</span>
      <span role="cell" class="text-right">{formatearPantalla(m.facturadoCentavos)}</span>
      <span role="cell" class="flex justify-end">
        {#if sin > 0}<Estado tono="error" texto={formatearPantalla(sin)} />{:else}{formatearPantalla(sin)}{/if}
      </span>
    </div>
  {/each}
  <div role="row" class="grid h-9 items-center gap-2.5 px-3 font-bold {COLUMNAS}" data-testid="fila-medio-total">
    <span role="cell">Total</span>
    <span role="cell" class="text-right">{total.cobros}</span>
    <span role="cell" class="text-right">{formatearPantalla(total.cobrado)}</span>
    <span role="cell" class="text-right">{formatearPantalla(total.facturado)}</span>
    <span role="cell" class="text-right">{formatearPantalla(total.cobrado - total.facturado)}</span>
  </div>
</Rejilla>
