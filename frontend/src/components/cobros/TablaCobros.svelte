<script lang="ts">
  // Tabla de la pantalla Cobros recibidos (I-Cobros-recibidos; RF-80, RF-81, RN-23, RNF-03, RNF-04, CP-51). El estado
  // va con ícono y palabra. Los datos que el backend todavía no manda salen con «—».
  import { TEXTO_SE_FACTURA_AL_CIERRE } from '../../lib/cierreCobros'
  import { etiquetaFiscalCobro, etiquetaMotivoARevisar, hrefResolverFactura, type AccionesCobro } from '../../lib/cobrosFacturacion'
  import { cobroComoFactura, etiquetaVinculoCobro, type CobroRecibido } from '../../lib/cobrosRecibidos'
  import { categoriaCobro, cuandoCobro, detalleCobro, numeroFactura, numeroLienzo } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import TicketsDelCobro from './TicketsDelCobro.svelte'

  interface Props {
    cobros: readonly CobroRecibido[]
    ahora: Date
    accionesDe: (c: CobroRecibido) => AccionesCobro
    /** La fila marcada: la que pide la ruta o la primera para revisar (su «Facturar» es el botón principal). */
    elegida: number | null
    /** La pide la ruta `#/cobros-recibidos/<id>`. */
    pedida?: number | null
    pedidas: readonly number[]
    resaltados: readonly number[]
    /** Los que se facturan si se cierra la caja ahora (ADR 0114). */
    alCierre?: readonly number[]
    ocupado: boolean
    onFacturar?: (c: CobroRecibido, origen: HTMLElement) => void
    onNoEsVenta?: (c: CobroRecibido) => void
    onVolverARevisar?: (id: number) => void
    onNotaCredito?: (id: number) => void
  }
  let {
    cobros,
    ahora,
    accionesDe,
    elegida,
    pedida = null,
    pedidas,
    resaltados,
    alCierre = [],
    ocupado,
    onFacturar,
    onNoEsVenta,
    onVolverARevisar,
    onNotaCredito,
  }: Props = $props()

  // Lo pendiente viene completo del backend y se puede acumular: se dibuja de a tandas.
  const TANDA = 200
  let tandas = $state(1)
  // El cobro que pide la ruta se ve siempre, aunque esté más abajo.
  const tope = $derived(Math.max(tandas * TANDA, pedida === null ? 0 : cobros.findIndex((c) => c.id === pedida) + 1))

  const COLUMNAS =
    'grid grid-cols-[5.625rem_7.5rem_6.875rem_12.5rem_6.25rem_minmax(0,1fr)_12.5rem] items-center gap-2.5 px-3 max-[1279px]:grid-cols-[4.5rem_minmax(0,5.5rem)_minmax(0,6rem)_minmax(0,1fr)_5.5rem_minmax(0,1.4fr)_8.25rem] max-[1279px]:gap-2'
</script>

<div role="table" aria-label="Cobros recibidos" data-testid="tabla-cobros-recibidos" class="min-h-0 overflow-auto rounded-control border border-linea text-control">
  <div role="row" class="sticky top-0 z-1 h-6.5 bg-azul text-minimo font-bold text-white {COLUMNAS}">
    <span role="columnheader">Cuándo</span>
    <span role="columnheader">Cuenta</span>
    <span role="columnheader">Operación</span>
    <span role="columnheader">Qué es</span>
    <span role="columnheader" class="text-right">Importe</span>
    <span role="columnheader">Estado</span>
    <span role="columnheader"><span class="sr-only">Qué hacer</span></span>
  </div>
  {#each cobros.slice(0, tope) as c (c.id)}
    {@const a = accionesDe(c)}
    {@const f = cobroComoFactura(c)}
    {@const fiscal = etiquetaFiscalCobro(f)}
    {@const resolver = hrefResolverFactura(f)}
    {@const vinculo = etiquetaVinculoCobro(c, c.ventaNumeroTicket)}
    {@const activa = c.id === elegida}
    {@const enviada = pedidas.includes(c.id)}
    <div
      role="row"
      data-testid="fila-cobro-recibido"
      data-elegida={c.id === pedida ? 'true' : undefined}
      data-resaltado={resaltados.includes(c.id) ? 'true' : undefined}
      class="min-h-10.5 border-b border-linea-renglon py-1 last:border-b-0 {COLUMNAS} {activa
        ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]'
        : resaltados.includes(c.id)
          ? 'bg-azul-muy-claro'
          : ''}"
    >
      <span role="cell">{cuandoCobro(c.fechaPago, ahora)}</span>
      <span role="cell" class="truncate" title={c.cuentaNombre}>{c.cuentaNombre}</span>
      <span role="cell" class="min-w-0 truncate" title="Operación {c.operacionId}" data-testid="cobro-operacion">#{c.operacionId}</span>
      <span role="cell" class="min-w-0">{detalleCobro(c)}{#if c.e2eFin}<span class="block text-minimo font-normal text-tinta-suave" data-testid="cobro-termina-en">termina en {c.e2eFin}</span>{/if}</span>
      <span role="cell" class="text-right font-bold">{formatearPantalla(c.montoCentavos)}</span>
      <span role="cell" class="flex min-w-0 flex-col items-start gap-px">
        {#if enviada}
          <span role="status" class="flex items-center gap-1 text-detalle font-semibold text-apagado" data-testid="cobro-factura-pedida"><Icono nombre="reloj" tamano={13} />Factura pedida…</span>
        {:else if resolver}
          <span class="flex items-center gap-1 text-detalle font-semibold text-error"><Icono nombre="atencion" tamano={13} /><span data-testid="cobro-factura-estado">Factura rechazada por ARCA</span></span>
        {:else if c.comprobante?.estado === 'PendienteCAE'}
          <span class="flex items-center gap-1 text-detalle font-semibold text-apagado"><Icono nombre="reloj" tamano={13} /><span data-testid="cobro-factura-estado">Factura pedida: esperando a ARCA</span></span>
        {:else if c.comprobante?.estado === 'FacturadaCAE' || c.comprobante?.estado === 'ConNCParcial'}
          <span class="flex items-center gap-1 text-detalle font-semibold text-listo"><Icono nombre="listo" tamano={13} /><span>Facturado sin venta · <span data-testid="cobro-factura-estado">{c.comprobante.estado === 'FacturadaCAE' && c.comprobante.puntoVenta !== undefined ? `Factura ${numeroFactura(c.comprobante)}` : fiscal}</span></span></span>
        {:else if fiscal}
          <span class="flex items-center gap-1 text-detalle font-semibold text-apagado"><Icono nombre="prohibido" tamano={13} /><span data-testid="cobro-factura-estado">{fiscal}</span></span>
        {:else if c.estado === 'NoEsVenta'}
          <Estado tono="apagado" texto="No es venta · lo marcó {c.marcadoPor ?? '—'}" />
        {:else if vinculo}
          <span class="flex items-center gap-1 text-detalle font-semibold text-listo">
            <Icono nombre="listo" tamano={13} />
            <span data-testid="cobro-vinculo">De {c.ventaNumeroTicket === null ? 'una venta de la caja' : `la venta ${numeroLienzo(c.ventaNumeroTicket)}`}{c.ventaFacturada === undefined ? ' · —' : c.ventaFacturada ? ' · facturado' : ''}</span>
          </span>
        {:else if c.estado === 'Recibido' && alCierre.includes(c.id)}
          <span class="flex items-center gap-1 text-detalle font-semibold text-apagado"><Icono nombre="reloj" tamano={13} /><span data-testid="cobro-al-cierre">{TEXTO_SE_FACTURA_AL_CIERRE}</span></span>
        {:else if categoriaCobro(c) === 'revisar'}
          <span class="flex items-center gap-1 text-detalle font-semibold text-error">
            <Icono nombre="atencion" tamano={13} />
            <span>Para revisar{#if c.estado === 'ARevisar' && c.motivoARevisar}:&#32;<span data-testid="cobro-motivo-revisar">{etiquetaMotivoARevisar(c.motivoARevisar, c.montoDevueltoCentavos, c.fiados)}{c.motivoARevisar === 'monto_distinto_venta' ? ` ${c.ventaSugeridaNumero === undefined ? '—' : numeroLienzo(c.ventaSugeridaNumero)}` : ''}</span>{:else if c.estado === 'Recibido'}: no coincide con ninguna venta{/if}</span>
          </span>
        {:else}
          <Estado tono="apagado" texto="Para facturar" icono="reloj" />
        {/if}
        {#if c.motivoARevisar === 'ticket_en_espera' && c.pagoId === null}
          <TicketsDelCobro tickets={c.tickets ?? []} />
        {/if}
        {#if a.aviso && !enviada}
          <span class="text-minimo font-normal text-tinta-suave" data-testid={a.aviso.includes('rubro') ? 'cobro-aviso-rubro' : 'cobro-aviso'}>{a.aviso}</span>
        {/if}
      </span>
      <span role="cell" class="flex flex-wrap items-center justify-end gap-1.5">
        {#if resolver}
          <Boton tamano="renglon" href={resolver} data-testid="resolver-factura-cobro">Resolver</Boton>
        {/if}
        {#if !enviada}
          {#if a.facturar}
            <Boton variante={activa ? 'principal' : 'secundario'} tamano="renglon" data-testid="boton-facturar-cobro" disabled={ocupado} onclick={(ev) => onFacturar?.(c, ev.currentTarget as HTMLElement)}>Facturar</Boton>
          {/if}
          {#if a.noEsVenta}
            <Boton tamano="renglon" data-testid="boton-no-es-venta" disabled={ocupado} onclick={() => onNoEsVenta?.(c)}>No es venta</Boton>
          {/if}
          {#if a.volverARevisar}
            <Boton tamano="renglon" data-testid="boton-volver-a-revisar" disabled={ocupado} onclick={() => onVolverARevisar?.(c.id)}>Volver a revisar</Boton>
          {/if}
          {#if a.notaCredito}
            <Boton tamano="renglon" data-testid="boton-nc-cobro" disabled={ocupado} onclick={() => onNotaCredito?.(c.id)}>Nota de crédito</Boton>
          {/if}
        {/if}
      </span>
    </div>
  {/each}
  {#if cobros.length > tope}
    <div class="flex justify-center py-2">
      <Boton tamano="chico" data-testid="mas-cobros" onclick={() => (tandas = Math.ceil(tope / TANDA) + 1)}>Ver más cobros</Boton>
    </div>
  {/if}
</div>
