<script lang="ts">
  // Facturas y notas de crédito de una venta dentro de «Ventas» (RF-55, RF-38, RN-13, ADR 0028), como el lienzo
  // C-Ventas: un recuadro por comprobante con su estado y su entrega (Imprimir, WhatsApp, QR en el visor, No la
  // quiere). Solo vista: la lógica vive en lib/. La nota de crédito sale de «Deshacer esta venta…».
  import type { ComprobanteVenta, Entrega } from '../lib/comprobantesApi'
  import { formatearPantalla } from '../lib/dinero'
  import { seAbrioEnlace } from '../lib/enlaceExterno'
  import { textoEstadoFactura } from '../lib/notaCredito'
  import { urlWhatsAppFactura } from '../lib/whatsapp'
  import Boton from './base/Boton.svelte'
  import Estado, { type TonoEstado } from './base/Estado.svelte'
  import Icono from './base/Icono.svelte'

  let {
    comprobantes,
    telefono,
    ocupado = false,
    errorCarga = false,
    alReintentar = () => {},
    alImprimir,
    alWhatsApp,
    alRechazar,
    alMostrarQR,
    alPedirTelefono = () => {},
  }: {
    comprobantes: ComprobanteVenta[]
    telefono: string | null
    ocupado?: boolean
    errorCarga?: boolean
    alReintentar?: () => void
    alImprimir: (id: number) => void
    alWhatsApp: (id: number) => void
    alRechazar: (id: number) => void
    /** «Mostrar el QR» en el visor del cliente; sin él no se dibuja el botón. */
    alMostrarQR?: (id: number) => void
    /** Se tocó WhatsApp sin un teléfono válido. */
    alPedirTelefono?: () => void
  } = $props()

  /** La factura se anota entregada solo si WhatsApp se abrió (RF-55). */
  async function alAbrirWhatsApp(id: number): Promise<void> {
    if (await seAbrioEnlace()) alWhatsApp(id)
  }

  const TEXTO_ENTREGA: Record<Entrega, string> = { IMPRESO: 'Impresa', DIGITAL: 'Entregada en digital', RECHAZADO: 'No la quiso' }
  const TONO: Partial<Record<ComprobanteVenta['estado'], TonoEstado>> = {
    FacturadaCAE: 'listo',
    ConNCParcial: 'listo',
    AnuladaConNC: 'apagado',
    PendienteCAE: 'espera',
    RechazadaARCA: 'error',
    Descartado: 'apagado',
  }

  // Con facturas de más de un CUIT, cada una dice cuál la emitió (F-027).
  const variosCuits = $derived(new Set(comprobantes.map((c) => c.cuit)).size > 1)
  const relleno = (n: number, l: number) => String(n).padStart(l, '0')
  const tieneCAE = (c: ComprobanteVenta) => c.cae !== null && c.numero !== null
  const esNC = (c: ComprobanteVenta) => c.tipoCbte === 13

  function titulo(c: ComprobanteVenta): string {
    const letra = c.tipoCbte === 11 || c.tipoCbte === 13 ? 'C' : String(c.tipoCbte)
    const numero = c.numero === null ? 'sin número' : `${relleno(c.puntoVenta, 5)}-${relleno(c.numero, 8)}`
    return `${esNC(c) ? 'Nota de crédito' : 'Factura'} ${letra} ${numero}`
  }

  function textoAsociado(c: ComprobanteVenta): string | null {
    if (c.asociado === null) return null
    return `Anula la Factura C ${relleno(c.asociado.puntoVenta, 5)}-${relleno(c.asociado.numero, 8)}`
  }

  const completa = (c: ComprobanteVenta) => tieneCAE(c) && c.fechaCbte !== null && c.caeVto !== null && c.urlQr !== null

  function enlace(c: ComprobanteVenta): string | null {
    if (!completa(c)) return null
    return urlWhatsAppFactura(telefono, {
      tipo: c.tipoCbte === 11 ? 'Factura C' : 'Factura',
      puntoVenta: c.puntoVenta,
      numero: c.numero as number,
      fechaCbte: c.fechaCbte as string,
      montoCentavos: c.montoCentavos,
      cae: c.cae as string,
      caeVto: c.caeVto as string,
      razonSocial: c.razonSocial,
      urlQr: c.urlQr as string,
    })
  }

  const MEDIO = { TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta' } as const
  const ENLACE =
    'inline-flex h-7.5 shrink-0 items-center gap-1.5 rounded-control border border-borde-control bg-superficie px-3 text-control font-semibold whitespace-nowrap text-tinta no-underline hover:bg-azul-muy-claro'
</script>

<div data-testid="comprobantes-venta" class="flex flex-col gap-2">
  {#if errorCarga}
    <div data-testid="error-facturas" class="flex items-center gap-2.5 rounded-control border border-atencion-borde bg-atencion-fondo px-2.5 py-2 text-control" role="alert">
      <Icono nombre="atencion" tamano={18} class="text-atencion" />
      <span class="min-w-0 flex-1 font-semibold">No pudimos traer las facturas. Revisá la conexión y probá de nuevo.</span>
      <Boton tamano="chico" sinFoco data-testid="btn-reintentar-facturas" onclick={() => alReintentar()}>Reintentar</Boton>
    </div>
  {:else if comprobantes.length === 0}
    <p data-testid="sin-comprobantes" class="m-0 text-detalle text-tinta-suave">Esta venta no tiene facturas.</p>
  {:else}
    {#each comprobantes as c (c.id)}
      {@const url = enlace(c)}
      {@const con = tieneCAE(c)}
      <div class="rounded-control border border-linea">
        <div class="flex items-center gap-2 border-b border-linea-renglon px-3 py-2">
          <div class="min-w-0 flex-1">
            <p data-testid="comprobante-{c.id}" class="m-0">
              <b>{titulo(c)}</b> · {formatearPantalla(c.montoCentavos)}{c.medio ? ` · ${MEDIO[c.medio]}` : ''}{variosCuits ? ` · ${c.razonSocial}` : ''}
            </p>
            <!-- C-Ventas: una factura sin novedades no lleva segunda línea (queda para lectores de pantalla). -->
            <p class="m-0 text-detalle text-tinta-suave {!esNC(c) && c.entrega === null && c.ncConCaeCentavos === 0 ? 'sr-only' : ''}">
              <span data-testid="entrega-{c.id}">Entregada: {c.entrega ? TEXTO_ENTREGA[c.entrega] : '—'}</span>
              {#if esNC(c) && textoAsociado(c) !== null}
                · <span data-testid="nc-asociado-{c.id}">{textoAsociado(c)}</span>
              {/if}
              {#if !esNC(c) && c.saldoCentavos !== null}
                · NC con CAE: <span data-testid="nc-con-cae-{c.id}">{formatearPantalla(c.ncConCaeCentavos)}</span> · Saldo:
                <span data-testid="saldo-{c.id}">{formatearPantalla(c.saldoCentavos)}</span>
              {/if}
            </p>
          </div>
          <span data-testid="estado-{c.id}" class="shrink-0"><Estado tono={TONO[c.estado] ?? 'info'} texto={textoEstadoFactura(c.estado)} /></span>
        </div>
        <div class="flex flex-wrap gap-1.5 px-3 py-2">
          {#if esNC(c)}
            <Boton tamano="chico" sinFoco icono="impresora" data-testid="btn-imprimir-nc-{c.id}" disabled={!con || ocupado} onclick={() => alImprimir(c.id)}>Imprimir</Boton>
            <Boton tamano="chico" sinFoco data-testid="btn-entregue-digital-{c.id}" disabled={!con || ocupado} onclick={() => alWhatsApp(c.id)}>Entregué digital</Boton>
            <Boton tamano="chico" sinFoco variante="fantasma" data-testid="btn-no-la-quiso-{c.id}" disabled={!con || ocupado} onclick={() => alRechazar(c.id)}>No la quiso</Boton>
          {:else}
            <Boton tamano="chico" sinFoco icono="impresora" data-testid="btn-imprimir-factura-{c.id}" disabled={!con || ocupado} onclick={() => alImprimir(c.id)}>Imprimir</Boton>
            {#if url !== null && !ocupado}
              <a data-testid="btn-whatsapp-factura-{c.id}" class={ENLACE} href={url} target="_blank" rel="noopener noreferrer" tabindex="-1" onclick={() => void alAbrirWhatsApp(c.id)}>
                Mandar por WhatsApp
              </a>
            {:else}
              <Boton tamano="chico" sinFoco data-testid="btn-whatsapp-factura-{c.id}" disabled={!completa(c) || ocupado} onclick={() => alPedirTelefono()}>Mandar por WhatsApp</Boton>
            {/if}
            {#if alMostrarQR}
              <Boton tamano="chico" sinFoco data-testid="btn-qr-factura-{c.id}" disabled={!completa(c) || ocupado} onclick={() => alMostrarQR(c.id)}>Mostrar el QR</Boton>
            {/if}
            <Boton tamano="chico" sinFoco variante="fantasma" data-testid="btn-no-la-quiere-{c.id}" disabled={!con || ocupado} onclick={() => alRechazar(c.id)}>No la quiere</Boton>
          {/if}
        </div>
      </div>
    {/each}
  {/if}
</div>
