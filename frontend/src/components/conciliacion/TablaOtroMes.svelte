<script lang="ts">
  // Pestaña «Facturado en otro mes» (dibujo Almacén ConciliacionOtroMes): el cobro del mes que se facturó después.
  import type { FacturadoOtroMes } from '../../lib/conciliacionApi'
  import { cuitConGuiones, diaCorto } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  let { filas }: { filas: readonly FacturadoOtroMes[] } = $props()

  const COLUMNAS = 'grid-cols-[7.75em_7.5em_minmax(0,1fr)]'
  const ENCABEZADOS = [{ texto: 'CUIT' }, { texto: 'Cobro', alinear: 'derecha' as const }, { texto: 'Facturado el' }]
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Facturado en otro mes" vacia={filas.length === 0} testid="tabla-otro-mes">
  {#snippet vacio()}
    <EstadoVacio icono="check" texto="Nada facturado en otro mes." testid="otro-mes-vacio" />
  {/snippet}
  {#each filas as f, n (n)}
    <FilaGestion columnas={COLUMNAS} testid="fila-otro-mes">
      <span role="cell" class="celda-gestion text-[0.90625em] tabular-nums">{cuitConGuiones(f.cuit)}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{formatearPantalla(f.montoCentavos)}</span>
      <span role="cell" class="celda-gestion tabular-nums">{diaCorto(f.fechaComprobante)}</span>
    </FilaGestion>
  {/each}
</TablaGestion>
