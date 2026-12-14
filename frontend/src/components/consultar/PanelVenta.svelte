<script lang="ts">
  // Panel derecho de Consultar ventas como el lienzo Ventas (T-DIS-04 carril D; RF-33, RF-47, RF-55, ADR 0043–0045):
  // «Venta 0086» y total, artículos, insignia de cada factura, ítems y tres botones (Reimprimir ticket y factura,
  // Devolver productos, Anular venta). Se conservan, debajo de los ítems y con scroll, la entrega de la factura
  // (teléfono, imprimir, WhatsApp, no la quiere), reintentar la carga, «Hacer nota de crédito», el remanente y las
  // devoluciones registradas. Solo vista: la lógica vive en ModalConsultarVentas y lib/.
  import type { Snippet } from 'svelte'
  import type { ComprobanteVenta } from '../../lib/comprobantesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoEstadoVenta, type DetalleVenta } from '../../lib/devolucionesApi'
  import { textoCantidad } from '../../lib/devolucionCantidades'
  import { fechaHoraAR } from '../../lib/fecha'
  import { CLASE_TONO, numeroComprobante, numeroVenta, textoArticulos, type TonoInsignia } from '../../lib/ventasLista'

  let {
    detalle,
    cargando,
    comprobantes,
    puedeDevolver,
    ocupado,
    onReimprimir,
    onDevolver,
    onAnular,
    facturas,
  }: {
    detalle: DetalleVenta | null
    cargando: boolean
    comprobantes: ComprobanteVenta[]
    puedeDevolver: boolean
    ocupado: boolean
    onReimprimir: () => void
    onDevolver: () => void
    onAnular: () => void
    /** Bloque de entrega de facturas (teléfono + ComprobantesVenta), lo arma el modal. */
    facturas: Snippet
  } = $props()

  function insignia(c: ComprobanteVenta): { texto: string; tono: TonoInsignia } {
    const nombre = c.tipoCbte === 13 ? 'NC C' : 'Factura C'
    const numero = c.numero !== null ? ` ${numeroComprobante(c.puntoVenta, c.numero)}` : ''
    switch (c.estado) {
      case 'FacturadaCAE':
        return { texto: `✓ ${nombre}${numero}`, tono: 'exito' }
      case 'ConNCParcial':
        return { texto: `✓ ${nombre}${numero} · NC parcial`, tono: 'exito' }
      case 'AnuladaConNC':
        return { texto: `↩ ${nombre}${numero} · anulada`, tono: 'gris' }
      case 'RechazadaARCA':
        return { texto: `✕ ${nombre} rechazada`, tono: 'error' }
      case 'PendienteCAE':
        return { texto: `… ${nombre} en trámite`, tono: 'info' }
      default:
        return { texto: `${nombre}${numero}`, tono: 'gris' }
    }
  }

  const lineas = $derived(detalle?.itemsDevolvibles ?? [])
</script>

<div class="flex w-[21.25em] shrink-0 flex-col gap-[0.625em] rounded-[0.75em] border border-borde bg-suave p-[1em]" data-testid="panel-venta">
  {#if cargando}
    <p class="py-[2em] text-center text-tinta-2">Cargando la venta…</p>
  {:else if !detalle}
    <p class="py-[2em] text-center text-tinta-2">Elegí una venta de la lista para ver su detalle.</p>
  {:else}
    <div data-testid="venta-detalle" class="flex min-h-0 flex-1 flex-col gap-[0.625em]">
      <div class="flex items-baseline justify-between gap-[0.5em]">
        <span class="text-[1.25em] font-bold">Venta {numeroVenta(detalle.venta.numeroTicket)}</span>
        <span class="num text-[1.5em] font-extrabold">{formatearPantalla(detalle.venta.totalFinalCentavos)}</span>
      </div>
      <div class="num flex flex-wrap items-center gap-x-[0.5em] text-[0.9375em] text-tinta-2">
        <span>{textoArticulos(lineas.length)}</span>
        {#if detalle.venta.cliente}<span>· {detalle.venta.cliente.nombre}</span>{/if}
        {#if detalle.venta.estado === 'Confirmada'}
          <span class="sr-only" data-testid="venta-detalle-estado">{textoEstadoVenta(detalle.venta.estado)}</span>
        {/if}
      </div>
      <div class="flex min-h-[6em] flex-1 flex-col gap-[0.625em] overflow-y-auto" data-testid="panel-venta-scroll">
      {#if detalle.venta.estado !== 'Confirmada'}
        <span
          data-testid="venta-detalle-estado"
          class="self-start rounded-[0.5714em] bg-error-fondo px-[0.7143em] py-[0.2857em] text-[0.875em] font-bold text-error-texto"
          >{textoEstadoVenta(detalle.venta.estado)}</span
        >
      {/if}
      {#each comprobantes.filter((c) => c.tipoCbte === 11) as c (c.id)}
        {@const i = insignia(c)}
        <span class="self-start rounded-[0.5714em] px-[0.7143em] py-[0.2857em] text-[0.875em] font-bold {CLASE_TONO[i.tono]}">{i.texto}</span>
      {/each}
        <div class="num text-[0.9375em] leading-[1.15] text-tinta-suave" data-testid="venta-items">
          {#each lineas as it (it.itemId)}
            <div>
              {it.cantidadMilesimas !== 1000 ? `${textoCantidad(it, it.cantidadMilesimas)} × ` : ''}{it.descripcion} · {formatearPantalla(it.valorTotalCentavos)}
            </div>
          {/each}
        </div>
        {#if detalle.devoluciones.length > 0}
          <div class="mt-[0.75em] text-[0.875em] text-tinta-2" data-testid="venta-devoluciones">
            <p class="font-bold">Remanente {formatearPantalla(detalle.remanenteCentavos)}</p>
            {#each detalle.devoluciones as dev (dev.id)}
              <p>↩ {fechaHoraAR.format(new Date(dev.fechaHora))} · {formatearPantalla(dev.montoCentavos)} — {dev.motivo}</p>
            {/each}
          </div>
        {/if}
        {@render facturas()}
      </div>
      <button type="button" tabindex="-1" data-testid="btn-reimprimir" class="boton-secundario w-full" disabled={ocupado} onclick={onReimprimir}
        >Reimprimir ticket y factura</button
      >
      <button
        type="button"
        tabindex="-1"
        data-testid="btn-devolver-productos"
        class="boton-secundario w-full"
        disabled={ocupado || !puedeDevolver}
        onclick={onDevolver}>Devolver productos</button
      >
      <button
        type="button"
        tabindex="-1"
        data-testid="btn-anular-venta"
        class="boton-peligro-claro w-full"
        disabled={ocupado || !puedeDevolver}
        onclick={onAnular}>Anular venta</button
      >
    </div>
  {/if}
</div>
