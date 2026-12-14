<script lang="ts">
  // Detalle de una compra (RF-65; T-DIS-06 carril B, boceto CompraDetalle): subpantalla #/compras/<id> con el
  // proveedor de título, miga «Compras › fecha · factura», la tabla de líneas y el total abajo. Los importes de cada
  // línea son vista previa con la misma aritmética entera que el backend; el total es el que guardó el backend.
  import { onMount } from 'svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { subtituloDetalle } from '../../lib/comprasVista'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { mensajeError } from './errores'

  interface Props {
    id: number
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
  }
  let { id, comprasApi, proveedores }: Props = $props()

  // Boceto CompraDetalle: 1fr/160/150/150.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_10em_9.375em_9.375em]'

  let compra = $state<Compra | null>(null)
  let error = $state<string | null>(null)

  const proveedor = $derived(compra ? (proveedores.find((p) => p.id === compra?.proveedorId)?.nombre ?? 'Compra') : 'Compra')

  onMount(() => {
    comprasApi.ver(id).then(
      (c) => (compra = c),
      (e) => (error = mensajeError(e)),
    )
  })
</script>

<CabeceraGestion titulo={proveedor} miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: compra ? subtituloDetalle(compra) : 'Detalle' }]}>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras')}>Volver a la lista</a>
  {/snippet}
</CabeceraGestion>

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

{#if compra}
  <div class="flex min-h-0 flex-1 flex-col gap-[1em]" data-testid="compra-detalle">
    <TablaGestion
      columnas={COLUMNAS}
      encabezados={[{ texto: 'Producto' }, { texto: 'Cantidad', alinear: 'derecha' }, { texto: 'Costo unitario', alinear: 'derecha' }, { texto: 'Importe', alinear: 'derecha' }]}
      etiqueta="Productos de la compra"
    >
      {#each compra.items as it (it.productoId)}
        <FilaGestion columnas={COLUMNAS} testid="compra-detalle-linea">
          <span role="cell" class="celda-gestion">{it.descripcion}</span>
          <span role="cell" class="celda-gestion text-right"
            >{formatearCantidadEntera(it.cantidadMilesimas)}{it.unidadesPorPack > 1 ? ` (packs de ${it.unidadesPorPack})` : ''}</span
          >
          <span role="cell" class="celda-gestion text-right">{formatearPantalla(it.costoUnitarioCentavos)}</span>
          <span role="cell" class="celda-gestion text-right">{formatearPantalla(importeLinea(it.costoUnitarioCentavos, it.cantidadMilesimas))}</span>
        </FilaGestion>
      {/each}
    </TablaGestion>
    <div class="flex shrink-0 items-baseline justify-end gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]">
      <span class="text-[1.0625em] text-tinta-2">Total</span>
      <span class="text-[1.875em] font-extrabold tabular-nums" data-testid="compra-detalle-total">{formatearPantalla(compra.totalCentavos)}</span>
    </div>
  </div>
{/if}
