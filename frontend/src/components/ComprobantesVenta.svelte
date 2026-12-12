<script lang="ts">
  // Facturas y notas de crédito de una venta dentro del detalle de Alt+T: monto, NC con CAE, saldo,
  // estado, entrega y botones (RF-55, RF-38, RN-13, ADR 0028). Solo vista: la lógica vive en lib/. T-PC3-06, T-PC3-07.
  import type { ComprobanteVenta, Entrega } from '../lib/comprobantesApi'
  import { formatearPantalla } from '../lib/dinero'
  import { textoEstadoFactura } from '../lib/notaCredito'
  import { urlWhatsAppFactura } from '../lib/whatsapp'

  let {
    comprobantes,
    telefono,
    ocupado = false,
    errorCarga = false,
    botonReintentar = true,
    alReintentar = () => {},
    alImprimir,
    alWhatsApp,
    alRechazar,
    alHacerNotaCredito,
  }: {
    comprobantes: ComprobanteVenta[]
    telefono: string | null
    ocupado?: boolean
    errorCarga?: boolean
    /** false cuando el panel de devolución ya ofrece el botón «Reintentar». */
    botonReintentar?: boolean
    alReintentar?: () => void
    alImprimir: (id: number) => void
    alWhatsApp: (id: number) => void
    alRechazar: (id: number) => void
    /** Abre el panel de devolución con esta factura elegida (solo si hay devolución posible). */
    alHacerNotaCredito?: (id: number) => void
  } = $props()

  const TEXTO_ENTREGA: Record<Entrega, string> = { IMPRESO: 'Impresa', DIGITAL: 'Abierta en WhatsApp', RECHAZADO: 'No la quiso' }

  const relleno = (n: number, l: number) => String(n).padStart(l, '0')
  const tieneCAE = (c: ComprobanteVenta) => c.cae !== null && c.numero !== null

  const esNC = (c: ComprobanteVenta) => c.tipoCbte === 13
  const puedeNC = (c: ComprobanteVenta) =>
    c.tipoCbte === 11 && (c.estado === 'FacturadaCAE' || c.estado === 'ConNCParcial') && (c.saldoCentavos ?? 0) > 0

  function titulo(c: ComprobanteVenta): string {
    const letra = c.tipoCbte === 11 || c.tipoCbte === 13 ? 'C' : String(c.tipoCbte)
    const numero = c.numero === null ? 'sin número' : `${relleno(c.puntoVenta, 5)}-${relleno(c.numero, 8)}`
    return `${esNC(c) ? 'Nota de crédito' : 'Factura'} ${letra} ${numero}`
  }

  function textoAsociado(c: ComprobanteVenta): string | null {
    if (c.asociado === null) return null
    return `Anula la Factura C ${relleno(c.asociado.puntoVenta, 5)}-${relleno(c.asociado.numero, 8)}`
  }

  function enlace(c: ComprobanteVenta): string | null {
    if (!tieneCAE(c) || c.fechaCbte === null || c.caeVto === null || c.urlQr === null) return null
    return urlWhatsAppFactura(telefono, {
      tipo: c.tipoCbte === 11 ? 'Factura C' : 'Factura',
      puntoVenta: c.puntoVenta,
      numero: c.numero as number,
      fechaCbte: c.fechaCbte,
      montoCentavos: c.montoCentavos,
      cae: c.cae as string,
      caeVto: c.caeVto,
      razonSocial: c.razonSocial,
      urlQr: c.urlQr,
    })
  }

  const boton = 'rounded-lg border border-slate-300 px-4 py-3 text-base font-semibold text-slate-800 [&:disabled]:opacity-50'
</script>

<div data-testid="comprobantes-venta" class="space-y-2 rounded-lg border border-slate-200 p-3">
  <h4 class="text-base font-bold text-slate-900">Facturas</h4>
  {#if errorCarga}
    <div data-testid="error-facturas" class="space-y-2 rounded-lg bg-amber-50 p-3" role="alert">
      <p class="text-base font-semibold text-amber-900">No pudimos traer las facturas. Revisá la conexión y probá de nuevo.</p>
      {#if botonReintentar}
        <button type="button" data-testid="btn-reintentar-facturas" class={boton} tabindex="-1" onclick={() => alReintentar()}>
          Reintentar
        </button>
      {/if}
    </div>
  {:else if comprobantes.length === 0}
    <p data-testid="sin-comprobantes" class="text-sm text-slate-600">Esta venta no tiene facturas.</p>
  {:else}
    {#each comprobantes as c (c.id)}
      {@const url = enlace(c)}
      {@const con = tieneCAE(c)}
      <div class="space-y-2 border-b pb-3 last:border-b-0 {esNC(c) ? 'ml-4 border-l-4 border-l-amber-300 pl-3' : ''}">
        <p data-testid="comprobante-{c.id}" class="text-base font-semibold text-slate-900">
          {titulo(c)} · {formatearPantalla(c.montoCentavos)} ·
          <span data-testid="estado-{c.id}">{textoEstadoFactura(c.estado)}</span> ·
          <span data-testid="entrega-{c.id}">Entregada: {c.entrega ? TEXTO_ENTREGA[c.entrega] : '—'}</span>
        </p>
        {#if esNC(c) && textoAsociado(c) !== null}
          <p data-testid="nc-asociado-{c.id}" class="text-sm text-slate-700">{textoAsociado(c)}</p>
        {/if}
        {#if !esNC(c) && c.saldoCentavos !== null}
          <p class="text-sm text-slate-700">
            NC con CAE: <span data-testid="nc-con-cae-{c.id}">{formatearPantalla(c.ncConCaeCentavos)}</span> · Saldo:
            <span data-testid="saldo-{c.id}">{formatearPantalla(c.saldoCentavos)}</span>
          </p>
        {/if}
        {#if esNC(c)}
          <div class="flex flex-wrap gap-2">
            <button type="button" data-testid="btn-imprimir-nc-{c.id}" class={boton} tabindex="-1" disabled={!con || ocupado} onclick={() => alImprimir(c.id)}>
              Imprimir
            </button>
            <button type="button" data-testid="btn-entregue-digital-{c.id}" class={boton} tabindex="-1" disabled={!con || ocupado} onclick={() => alWhatsApp(c.id)}>
              Entregué digital
            </button>
            <button type="button" data-testid="btn-no-la-quiso-{c.id}" class={boton} tabindex="-1" disabled={!con || ocupado} onclick={() => alRechazar(c.id)}>
              No la quiso
            </button>
          </div>
        {:else}
        <div class="flex flex-wrap gap-2">
          <button
            type="button"
            data-testid="btn-imprimir-factura-{c.id}"
            class={boton}
            tabindex="-1"
            disabled={!con || ocupado}
            onclick={() => alImprimir(c.id)}
          >
            Imprimir factura
          </button>
          {#if con && url !== null && !ocupado}
            <a
              data-testid="btn-whatsapp-factura-{c.id}"
              class="{boton} inline-block"
              href={url}
              target="_blank"
              rel="noopener noreferrer"
              tabindex="-1"
              onclick={() => alWhatsApp(c.id)}
            >
              Enviar por WhatsApp
            </a>
          {:else}
            <button type="button" data-testid="btn-whatsapp-factura-{c.id}" class={boton} tabindex="-1" disabled>
              {con && !ocupado && c.fechaCbte !== null && c.caeVto !== null && c.urlQr !== null ? 'Sin teléfono' : 'Enviar por WhatsApp'}
            </button>
          {/if}
          <button
            type="button"
            data-testid="btn-no-la-quiere-{c.id}"
            class={boton}
            tabindex="-1"
            disabled={!con || ocupado}
            onclick={() => alRechazar(c.id)}
          >
            No la quiere
          </button>
          {#if alHacerNotaCredito && puedeNC(c)}
            <button
              type="button"
              data-testid="btn-hacer-nc-{c.id}"
              class="{boton} border-amber-500 bg-amber-50"
              tabindex="-1"
              disabled={ocupado}
              onclick={() => alHacerNotaCredito(c.id)}
            >
              Hacer nota de crédito
            </button>
          {/if}
        </div>
        {/if}
      </div>
    {/each}
  {/if}
</div>
