<script lang="ts">
  // La fila de un cobro recibido sin venta (RF-80, RN-23, RNF-03, RNF-04, CP-51), una sola para las dos listas (T-DIS-12,
  // propuesta 0058): variante 'caja' = tarjeta del panel y de la ventana de la caja (controles con tabindex -1: no roban
  // el foco del escaneo, RN-15); variante 'pantalla' = fila de la tabla de Gestión (#/cobros-recibidos), con la línea de
  // operación, el estado fiscal y las acciones de contingencia. Nunca muestra el nombre de quien paga.
  import {
    cobroComoFactura,
    etiquetaEstadoCobro,
    etiquetaTipoCobro,
    etiquetaVinculoCobro,
    type CobroRecibido,
  } from '../../lib/cobrosRecibidos'
  import { etiquetaFiscalCobro, etiquetaMotivoARevisar, hrefResolverFactura, type AccionesCobro } from '../../lib/cobrosFacturacion'
  import { fechaCortaBA, insigniaCobro, lineaOperacion, queEsCobro } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Candado from '../configuracion/Candado.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    variante: 'caja' | 'pantalla'
    cobro: CobroRecibido
    acciones?: AccionesCobro
    resaltado?: boolean
    ocupado?: boolean
    /** La factura se acaba de pedir: sin botones hasta que cambie el estado. */
    pedida?: boolean
    onFacturar?: (id: number) => void
    onNoEsVenta?: (id: number) => void
    /** Solo variante 'pantalla'. */
    onVolverARevisar?: (id: number) => void
    onNotaCredito?: (id: number) => void
    /** Solo variante 'pantalla': columnas de la tabla, «ahora» para «hoy/ayer» y si la fila es la pedida por la ruta. */
    columnas?: string
    ahora?: Date
    elegida?: boolean
  }
  let {
    variante,
    cobro: c,
    acciones: a,
    resaltado = false,
    ocupado = false,
    pedida = false,
    onFacturar,
    onNoEsVenta,
    onVolverARevisar,
    onNotaCredito,
    columnas = '',
    ahora = new Date(),
    elegida = false,
  }: Props = $props()

  const formatoHoraBA = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  function horaBA(iso: string | null): string {
    if (!iso) return ''
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return formatoHoraBA.format(d)
  }

  const vinculo = $derived(etiquetaVinculoCobro(c, c.ventaNumeroTicket))
  const fiscal = $derived(etiquetaFiscalCobro(cobroComoFactura(c)))
  const resolver = $derived(hrefResolverFactura(cobroComoFactura(c)))
  const fecha = $derived(fechaCortaBA(c.fechaPago, ahora))
  const ins = $derived(insigniaCobro({ ...cobroComoFactura(c), pagoId: c.pagoId }))
  // Lienzo 00f4: la fila dice «Qué es» en llano; el número de operación se ve al tocarla.
  let abierta = $state(false)
  const conVenta = $derived(c.pagoId !== null && c.estado !== 'ARevisar')
  const textoVenta = $derived(c.ventaNumeroTicket === null ? 'Con una venta de la caja' : `Con la venta ${c.ventaNumeroTicket} de la caja`)

  /** El botón de la fila no abre ni cierra el detalle de la fila. */
  function solo(ev: Event, accion: ((id: number) => void) | undefined): void {
    ev.stopPropagation()
    accion?.(c.id)
  }

  function evitarFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

{#if variante === 'caja'}
  <li
    data-testid="cobro-recibido-item"
    data-resaltado={resaltado ? 'true' : 'false'}
    class="flex flex-col gap-1.5 border-b border-linea-renglon px-3 py-2.5 last:border-b-0 {resaltado ? 'bg-azul-muy-claro' : ''}"
  >
    <div class="flex items-center gap-2">
      <b class="text-panel tabular-nums" data-testid="cobro-monto">{formatearPantalla(c.montoCentavos)}</b>
      {#if resaltado}<span class="sobre-azul rounded-full bg-azul px-2 py-px text-minimo font-bold text-white">Nuevo</span>{/if}
      <span class="flex-1"></span>
      <span class="text-detalle text-tinta-suave tabular-nums">{horaBA(c.fechaPago)}</span>
    </div>
    <p class="m-0 text-detalle text-tinta-suave">{etiquetaTipoCobro(c.tipo)} · Mercado Pago · <span data-testid="cobro-cuenta">{c.cuentaNombre}</span></p>
    {#if resolver}
      <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error"><Icono nombre="atencion" tamano={13} />Rechazada por ARCA</p>
    {:else if c.estado !== 'Recibido'}
      <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-atencion"><Icono nombre="info" tamano={13} />{etiquetaEstadoCobro(c.estado)}</p>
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
          <Boton tamano="chico" sinFoco data-testid="boton-facturar-cobro" disabled={ocupado || !a.facturar} onclick={() => onFacturar?.(c.id)}>Facturar</Boton>
          <Boton variante="fantasma" tamano="chico" sinFoco data-testid="boton-no-es-venta" disabled={ocupado || !a.noEsVenta} onclick={() => onNoEsVenta?.(c.id)}
            >No es venta</Boton
          >
        </div>
      {/if}
      {#if a.aviso}
        <p class="m-0 text-detalle text-tinta-suave" data-testid="cobro-aviso">{a.aviso}</p>
      {/if}
    {/if}
  </li>
{:else}
  <FilaGestion
    {columnas}
    resaltada={resaltado || elegida}
    datos={{ ...(elegida ? { 'data-elegida': 'true' } : {}), title: 'Tocá para ver el número de operación y el detalle' }}
    onElegir={() => (abierta = !abierta)}
    testid="fila-cobro-recibido"
  >
    <span role="cell" class="celda-gestion">{fecha.dia} <span class="text-tinta-2">{fecha.hora}</span></span>
    <span role="cell" class="celda-gestion">{c.cuentaNombre}</span>
    <span role="cell" class="min-w-0 py-[0.75em] leading-[normal]">
      <span class="celda-gestion block">{queEsCobro(c.tipo)}</span>
      {#if abierta}
        <!-- «Op. … · COELSA ···1234» entero: pasa a un segundo renglón en vez de cortarse (relevamiento completo 53). -->
        <span class="block min-w-0 text-[0.875em] break-words text-tinta-2 tabular-nums" data-testid="cobro-operacion">{lineaOperacion(c)}</span>
      {/if}
    </span>
    <span role="cell" class="celda-gestion text-right font-bold">{formatearPantalla(c.montoCentavos)}</span>
    <span role="cell" class="flex min-w-0 flex-col items-start gap-[0.25em] leading-[normal]">
      <Insignia tono={ins.tono} texto={ins.texto} />
    </span>
    <span role="cell" class="flex min-w-0 flex-col items-start gap-[0.375em] py-[0.75em]">
      {#if vinculo}
        <span class="text-[0.875em] font-semibold text-tinta-2" data-testid="cobro-vinculo">{conVenta ? textoVenta : vinculo}</span>
      {/if}
      {#if c.estado === 'ARevisar' && c.motivoARevisar}
        <span class="text-[0.875em] leading-[1.3] text-aviso-texto" data-testid="cobro-motivo-revisar">{etiquetaMotivoARevisar(c.motivoARevisar)}</span>
      {/if}
      {#if fiscal}
        <span class="text-[0.875em] leading-[1.3] text-tinta tabular-nums" data-testid="cobro-factura-estado">{fiscal}</span>
      {/if}
      {#if a?.aviso}
        <span class="text-[0.875em] leading-[1.3] text-tinta-2" data-testid={a.aviso.includes('rubro') ? 'cobro-aviso-rubro' : 'cobro-aviso'}>{a.aviso}</span>
      {/if}
      {#if resolver}
        <a class="boton-fila" href={resolver} data-testid="resolver-factura-cobro" onclick={(ev) => ev.stopPropagation()}>Resolver</a>
      {/if}
      {#if pedida}
        <span class="text-[0.875em] font-semibold text-info-texto" role="status" data-testid="cobro-factura-pedida">Factura pedida…</span>
      {:else if a && (a.facturar || a.noEsVenta || a.volverARevisar || a.notaCredito)}
        <span class="flex flex-wrap gap-[0.5em]">
          {#if a.facturar}
            <button type="button" class="boton-fila" data-testid="boton-facturar-cobro" disabled={ocupado} onclick={(ev) => solo(ev, onFacturar)}>{c.estado === 'ARevisar' ? 'Sí, facturar' : 'Facturar'}</button>
          {/if}
          {#if a.noEsVenta}
            <button type="button" class="boton-fila" data-testid="boton-no-es-venta" disabled={ocupado} onclick={(ev) => solo(ev, onNoEsVenta)}>No es venta</button>
          {/if}
          {#if a.volverARevisar}
            <button type="button" class="boton-fila" data-testid="boton-volver-a-revisar" disabled={ocupado} onclick={(ev) => solo(ev, onVolverARevisar)}>Volver a revisar</button>
          {/if}
          {#if a.notaCredito}
            <button type="button" class="boton-fila inline-flex items-center gap-[0.5em]" aria-label="Nota de crédito · PIN" data-testid="boton-nc-cobro" disabled={ocupado} onclick={(ev) => solo(ev, onNotaCredito)}><Candado />Nota de crédito</button>
          {/if}
        </span>
      {/if}
    </span>
  </FilaGestion>
{/if}
