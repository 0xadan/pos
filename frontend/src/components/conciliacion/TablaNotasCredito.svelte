<script lang="ts">
  // Pestaña «Anuladas»: las Notas de Crédito del mes con la factura que anulan (RF-89).
  import type { NotaCreditoMes } from '../../lib/conciliacionApi'
  import { diaCorto, textoNC } from '../../lib/conciliacionVista'
  import Estado from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas, negocio }: { filas: readonly NotaCreditoMes[]; negocio: (cuit: string) => string } = $props()

  const COLUMNAS = 'grid-cols-[4.5rem_minmax(0,1fr)_minmax(0,11rem)_minmax(0,11rem)_8rem]'
</script>

<Rejilla
  etiqueta="Notas de Crédito"
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Negocio' }, { texto: 'Número' }, { texto: 'Factura' }, { texto: 'Importe', derecha: true }]}
  vacia={filas.length === 0}
  testid="tabla-nc"
>
  {#snippet vacio()}
    <div class="flex justify-center py-3" data-testid="nc-vacio"><Estado tono="listo" texto="No hubo Notas de Crédito en el mes." /></div>
  {/snippet}
  {#each filas as n (n.comprobanteId)}
    <div role="row" class="grid min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-nc">
      <span role="cell">{diaCorto(n.fechaComprobante)}</span>
      <span role="cell" class="truncate">{negocio(n.cuit)}</span>
      <span role="cell" class="truncate">{n.numero}</span>
      <span role="cell" class="truncate">{n.facturaAsociada}</span>
      <span role="cell" class="text-right font-bold">{textoNC(n.montoCentavos)}</span>
    </div>
  {/each}
</Rejilla>
