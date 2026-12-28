<script lang="ts">
  // Columna derecha de «Ventas» (lienzo C-Ventas; RF-33, RF-47, RF-55): la venta elegida con sus productos, cómo se
  // pagó, sus devoluciones y sus facturas. Las acciones de la venta están al pie de la ventana. Solo vista.
  import type { Snippet } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoEstadoVenta, type DetalleVenta, type VentaResumen } from '../../lib/devolucionesApi'
  import { textoCantidad } from '../../lib/devolucionCantidades'
  import { nombreMedio } from '../../lib/devolucionForm'
  import { cuandoVisible } from '../../lib/fechaAR'
  import { cuandoVenta, numeroVentaCorto } from '../../lib/ventasLista'
  import Estado from '../base/Estado.svelte'
  import Cargando from '../base/Cargando.svelte'

  let {
    detalle,
    cargando,
    hoy,
    facturas,
    resumen = null,
  }: {
    detalle: DetalleVenta | null
    /** Fila del listado de la venta: trae el estado fiscal resumido y `factura_omitida`. */
    resumen?: VentaResumen | null
    cargando: boolean
    hoy: string
    /** Bloque de entrega de facturas (teléfono + ComprobantesVenta), lo arma la ventana. */
    facturas: Snippet
  } = $props()

  // Suma por medio de los pagos aprobados.
  const pagos = $derived.by(() => {
    type Medio = NonNullable<typeof detalle>['pagos'][number]['medio']
    const t: Partial<Record<Medio, number>> = {}
    for (const p of detalle?.pagos ?? []) if (p.estado === 'APROBADO') t[p.medio] = (t[p.medio] ?? 0) + p.montoCentavos
    return Object.entries(t) as [Medio, number][]
  })
</script>

<div class="flex w-160 max-w-[46%] shrink-0 flex-col gap-2 overflow-y-auto" data-testid="panel-venta">
  {#if cargando}
    <Cargando texto="Cargando la venta…" class="py-6 text-center" />
  {:else if !detalle}
    <p class="m-0 py-6 text-center text-tinta-suave">Elegí una venta de la lista para ver su detalle.</p>
  {:else}
    <div data-testid="venta-detalle" class="flex flex-col gap-2">
      <div class="flex flex-wrap items-baseline gap-x-2.5">
        <b class="text-panel">Venta {numeroVentaCorto(detalle.venta.numeroTicket)}</b>
        <span class="text-detalle text-tinta-suave">{cuandoVenta(detalle.venta.fechaHora, hoy)} · {detalle.venta.cliente?.nombre ?? 'Consumidor final'}</span>
        {#if detalle.venta.estado === 'Confirmada'}
          <span class="sr-only" data-testid="venta-detalle-estado">{textoEstadoVenta(detalle.venta.estado)}</span>
        {:else}
          <span data-testid="venta-detalle-estado"><Estado tono="apagado" texto={textoEstadoVenta(detalle.venta.estado)} /></span>
        {/if}
      </div>
      {#if resumen?.id === detalle.venta.id && resumen.factura === 'CON_ERROR'}
        <span data-testid="venta-detalle-factura-error"><Estado tono="error" texto="Factura con error: revisala en Facturas" /></span>
      {/if}
      {#if resumen?.id === detalle.venta.id && resumen.facturaOmitida}
        <span data-testid="venta-detalle-factura-omitida"><Estado tono="atencion" texto="Sin facturar (omitida)" /></span>
      {/if}
      <div data-testid="venta-items">
        {#each detalle.itemsDevolvibles as it (it.itemId)}
          <div class="flex min-h-6.5 items-center gap-2 border-b border-linea-renglon text-control">
            <b class="w-15.5 shrink-0 text-right">{textoCantidad(it, it.cantidadMilesimas)}</b>
            <span class="min-w-0 flex-1 truncate">{it.descripcion}</span>
            <b>{formatearPantalla(it.valorTotalCentavos)}</b>
          </div>
        {/each}
      </div>
      <div class="flex flex-wrap items-baseline gap-x-4 text-control">
        {#each pagos as [medio, monto] (medio)}<span>{nombreMedio(medio)} <b>{formatearPantalla(monto)}</b></span>{/each}
        <span class="flex-1"></span>
        <span>Total <b class="text-panel">{formatearPantalla(detalle.venta.totalFinalCentavos)}</b></span>
      </div>
      {#if detalle.devoluciones.length > 0}
        <div class="text-detalle text-tinta-suave" data-testid="venta-devoluciones">
          <p class="m-0 font-bold">Todavía se pueden devolver {formatearPantalla(detalle.remanenteCentavos)}</p>
          {#each detalle.devoluciones as dev (dev.id)}
            <p class="m-0">Devuelto {cuandoVisible(new Date(dev.fechaHora))} · {formatearPantalla(dev.montoCentavos)} — {dev.motivo}</p>
          {/each}
        </div>
      {/if}
      {@render facturas()}
    </div>
  {/if}
</div>
