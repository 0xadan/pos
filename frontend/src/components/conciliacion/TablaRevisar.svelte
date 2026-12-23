<script lang="ts">
  // Pestaña «Para revisar» (dibujos Almacén Conciliacion, ConciliacionCuit y ConciliacionNuevasFilas*): una línea por
  // tipo con «Venta 0412» debajo y los botones con los nombres del maestro y una flecha «›», porque solo navegan
  // (RF-89, CP-68, HU-12). Con un CUIT elegido se va la columna CUIT.
  import type { Inconsistencia } from '../../lib/conciliacionApi'
  import { cuitConGuiones, destinoAccion, diaCorto, etiquetaAccion, textoInconsistencia, type DestinoAccion } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  interface Props {
    filas: readonly Inconsistencia[]
    conCuit: boolean
    alIr: (destino: DestinoAccion) => void
  }
  let { filas, conCuit, alIr }: Props = $props()

  const COLUMNAS_TODOS = 'grid-cols-[3.5em_7.75em_minmax(0,1fr)_6.25em_15.625em]'
  const COLUMNAS_CUIT = 'grid-cols-[3.5em_minmax(0,1fr)_6.25em_15.625em]'
  const columnas = $derived(conCuit ? COLUMNAS_CUIT : COLUMNAS_TODOS)
  const encabezados = $derived([
    { texto: 'Fecha' },
    ...(conCuit ? [] : [{ texto: 'Quién factura' }]),
    { texto: 'Detalle' },
    { texto: 'Monto', alinear: 'derecha' as const },
    { texto: '' },
  ])
</script>

<TablaGestion {columnas} {encabezados} etiqueta="Para revisar" vacia={filas.length === 0} testid="tabla-revisar">
  {#snippet vacio()}
    <EstadoVacio icono="check" texto="Nada para revisar." testid="revisar-vacio" />
  {/snippet}
  {#each filas as i, n (n)}
    {@const x = textoInconsistencia(i)}
    <FilaGestion {columnas} testid="fila-inconsistencia" datos={{ 'data-tipo': i.tipo, 'data-cobro': String(i.cobroRecibidoId ?? '') }}>
      <span role="cell" class="celda-gestion">{diaCorto(i.fecha)}</span>
      {#if !conCuit}<span role="cell" class="celda-gestion text-[0.90625em] tabular-nums">{cuitConGuiones(i.cuit)}</span>{/if}
      <span role="cell" class="min-w-0 leading-[normal]">
        <span class="celda-gestion block font-semibold" data-testid="inconsistencia-titulo">{x.titulo}</span>
        {#if x.detalle}<span class="celda-gestion block text-[0.875em] text-tinta-2 tabular-nums" data-testid="inconsistencia-detalle">{x.detalle}</span>{/if}
      </span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{formatearPantalla(i.montoCentavos)}</span>
      <span role="cell" class="flex justify-end gap-[0.5em]">
        {#each i.acciones as a (a)}
          <button type="button" class="boton-fila" data-testid="accion-{a}" onclick={() => alIr(destinoAccion(i))}>
            {etiquetaAccion(a)}<svg class="size-[1.1429em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 6 6 6-6 6"></path></svg>
          </button>
        {/each}
      </span>
    </FilaGestion>
  {/each}
</TablaGestion>
