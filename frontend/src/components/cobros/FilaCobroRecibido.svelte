<script lang="ts">
  // La tarjeta de un cobro recibido sin venta en el panel y en la ventana de la caja (RF-80, RN-23, RNF-03, RNF-04,
  // CP-51). Sus controles no roban el foco del escaneo (RN-15). La pantalla completa usa `TablaCobros.svelte`.
  // El nombre de quien paga aparece solo si Mercado Pago lo informa (C-Cobros-recibidos).
  import {
    cobroComoFactura,
    etiquetaEstadoCobro,
    etiquetaVinculoCobro,
    type CobroRecibido,
  } from '../../lib/cobrosRecibidos'
  import { TEXTO_SE_FACTURA_AL_CIERRE } from '../../lib/cierreCobros'
  import { queEsCobro } from '../../lib/cobrosRecibidosVista'
  import { etiquetaMotivoARevisar, hrefResolverFactura, type AccionesCobro } from '../../lib/cobrosFacturacion'
  import { formatearPantalla } from '../../lib/dinero'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import TicketsDelCobro from './TicketsDelCobro.svelte'
  import { horaDeInstante } from '../../lib/fechaAR'

  interface Props {
    variante: 'caja'
    cobro: CobroRecibido
    acciones?: AccionesCobro
    resaltado?: boolean
    /** Se factura si se cierra la caja ahora (ADR 0114). */
    alCierre?: boolean
    ocupado?: boolean
    /** La factura se acaba de pedir: sin botones hasta que cambie el estado. */
    pedida?: boolean
    /** El Cajero no ve «Facturar». */
    sinFacturar?: boolean
    onFacturar?: (id: number, origen: HTMLElement) => void
    onNoEsVenta?: (id: number) => void
    onVolverARevisar?: (id: number) => void
    /** La cuenta ya está dicha arriba (una sola, o elegida): no se repite en cada renglón. */
    cuentaDicha?: boolean
  }
  let { cobro: c, acciones: a, resaltado = false, alCierre = false, ocupado = false, pedida = false, sinFacturar = false, onFacturar, onNoEsVenta, onVolverARevisar, cuentaDicha = false }: Props = $props()

  const vinculo = $derived(etiquetaVinculoCobro(c, c.ventaNumeroTicket))
  const resolver = $derived(hrefResolverFactura(cobroComoFactura(c)))

  const medio = $derived(c.medio === 'qr' ? 'QR' : c.medio === 'point' ? 'Tarjeta' : queEsCobro(c.tipo))

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<li
  data-testid="cobro-recibido-item"
  data-resaltado={resaltado ? 'true' : 'false'}
  class="flex flex-col gap-1.5 border-b border-linea-renglon px-3 py-2.5 last:border-b-0 {resaltado ? 'bg-azul-muy-claro' : ''}"
>
  <div class="flex items-center gap-2">
    <b class="text-panel tabular-nums" data-testid="cobro-monto">{formatearPantalla(c.montoCentavos)}</b>
    {#if resaltado}<span class="sobre-azul rounded-full bg-azul px-2 py-px text-minimo font-bold text-white">Nuevo</span>{/if}
    <span class="flex-1"></span>
    <span class="text-detalle text-tinta-suave tabular-nums">{horaDeInstante(c.fechaPago)}</span>
  </div>
  <p class="m-0 text-detalle text-tinta-suave">{medio}{c.nombrePagador ? ` de ${c.nombrePagador}` : ''} · Mercado Pago<span class={cuentaDicha ? 'sr-only' : ''}>&#32;· <span data-testid="cobro-cuenta">{c.cuentaNombre}</span></span>{#if c.e2eFin}&#32;· <span class="whitespace-nowrap" data-testid="cobro-termina-en">termina en {c.e2eFin}</span>{/if}</p>
  {#if resolver}
    <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error"><Icono nombre="atencion" tamano={13} />Rechazada por ARCA</p>
  {:else if c.estado === 'Recibido' && alCierre && c.pagoId === null && !c.comprobante}
    <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-tinta-suave" data-testid="cobro-al-cierre"><Icono nombre="reloj" tamano={13} />{TEXTO_SE_FACTURA_AL_CIERRE}</p>
  {:else if c.estado === 'NoEsVenta'}
    <!-- Ya está resuelto: en gris, sin nada que llame la atención. -->
    <p class="m-0 text-detalle font-semibold text-tinta-suave" data-testid="cobro-no-es-venta">{etiquetaEstadoCobro(c.estado)}</p>
  {:else if c.estado !== 'Recibido' && !(c.estado === 'ARevisar' && c.pagoId !== null)}
    <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-atencion"><Icono nombre="info" tamano={13} />{etiquetaEstadoCobro(c.estado)}</p>
  {/if}
  {#if (c.motivoARevisar === 'devuelto' || c.motivoARevisar === 'fiado_facturado') && c.pagoId === null}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="cobro-motivo-revisar">{etiquetaMotivoARevisar(c.motivoARevisar, c.montoDevueltoCentavos, c.fiados)}</p>
  {/if}
  {#if c.motivoARevisar === 'ticket_en_espera' && c.pagoId === null}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="cobro-motivo-revisar">{etiquetaMotivoARevisar(c.motivoARevisar)}</p>
    <TicketsDelCobro tickets={c.tickets ?? []} grande />
  {/if}
  {#if vinculo}
    <p class="m-0 text-detalle font-semibold text-tinta-suave" data-testid="cobro-vinculo">{vinculo}</p>
  {/if}
  {#if resolver}
    <a
      href={resolver}
      tabindex="-1"
      class="inline-flex h-8 w-fit items-center rounded-control border border-borde-control bg-superficie px-3 text-control font-semibold text-tinta no-underline hover:bg-azul-muy-claro"
      data-testid="resolver-factura-cobro"
      onmousedown={evitarFoco}>Resolver</a
    >
  {/if}
  {#if pedida}
    <p class="m-0 flex items-center gap-1 text-control font-semibold text-azul" role="status" data-testid="cobro-factura-pedida"><Icono nombre="reloj" tamano={14} />Factura pedida…</p>
  {:else if a}
    {#if a.facturar || a.noEsVenta}
      <div class="flex flex-wrap gap-2">
        {#if !sinFacturar}
          <Boton tamano="chico" sinFoco data-testid="boton-facturar-cobro" disabled={ocupado || !a.facturar} onclick={(ev) => onFacturar?.(c.id, ev.currentTarget as HTMLElement)}>Facturar</Boton>
        {/if}
        <Boton variante="fantasma" tamano="chico" sinFoco data-testid="boton-no-es-venta" disabled={ocupado || !a.noEsVenta} onclick={() => onNoEsVenta?.(c.id)}
          >No es venta</Boton
        >
      </div>
    {:else if a.volverARevisar && onVolverARevisar}
      <div class="flex">
        <Boton tamano="chico" sinFoco data-testid="boton-deshacer-no-es-venta" disabled={ocupado} onclick={() => onVolverARevisar(c.id)}>Deshacer</Boton>
      </div>
    {/if}
    {#if a.freno === 'sin_rubro' && !sinFacturar}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="cobro-falta-rubro">
        Falta elegir el rubro de la cuenta. <a href="#/configuracion/cuentas-de-cobro/{c.cuentaCobroId}" tabindex="-1" class="font-semibold text-azul underline" onmousedown={evitarFoco}>Elegirlo en Configuración</a>
      </p>
    {/if}
    {#if a.aviso}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="cobro-aviso">{a.aviso}</p>
    {/if}
  {/if}
</li>
