<script lang="ts">
  // Pestaña «Facturado en otro mes» (RF-89): lo cobrado en el mes que se facturó después.
  import type { FacturadoOtroMes } from '../../lib/conciliacionApi'
  import { diaCorto } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Estado from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas, negocio }: { filas: readonly FacturadoOtroMes[]; negocio: (cuit: string) => string } = $props()

  const COLUMNAS = 'grid-cols-[7rem_minmax(0,1fr)_8rem]'
</script>

<Rejilla
  etiqueta="Facturado en otro mes"
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Facturado el' }, { texto: 'Negocio' }, { texto: 'Cobro', derecha: true }]}
  vacia={filas.length === 0}
  testid="tabla-otro-mes"
>
  {#snippet vacio()}
    <div class="flex justify-center py-3" data-testid="otro-mes-vacio"><Estado tono="listo" texto="Nada facturado en otro mes." /></div>
  {/snippet}
  {#each filas as f, n (n)}
    <div role="row" class="grid min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-otro-mes">
      <span role="cell">{diaCorto(f.fechaComprobante)}</span>
      <span role="cell" class="truncate">{negocio(f.cuit)}</span>
      <span role="cell" class="text-right font-bold">{formatearPantalla(f.montoCentavos)}</span>
    </div>
  {/each}
</Rejilla>
