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
    /** Variante 'caja' dentro de la ventana (lienzo 00f4): tarjeta más grande. */
    grande?: boolean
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
    grande = false,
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
    class="rounded-lg border px-3 py-2 transition {grande ? 'rounded-[0.75em] px-[1em] py-[0.75em]' : ''} {resaltado ? (grande ? 'border-borde-fuerte bg-superficie-2' : 'border-exito-borde bg-exito-fondo ring-2 ring-exito-borde') : grande ? 'border-borde bg-white' : 'border-borde bg-suave'}"
  >
    <div class="flex items-baseline justify-between gap-2">
      <span class="{grande ? 'text-[1.375em] font-bold' : 'text-base font-extrabold'} text-tinta" data-testid="cobro-monto">{formatearPantalla(c.montoCentavos)}</span>
      <span class="text-xs font-medium text-tinta-2">{horaBA(c.fechaPago)}</span>
    </div>
    <div class="mt-1 flex flex-wrap items-center justify-between gap-1.5">
      <span class="{grande ? 'text-[0.9375em] font-bold text-tinta' : 'rounded bg-info-fondo px-2 py-0.5 text-xs font-bold text-info-texto'}" data-testid="cobro-cuenta">{c.cuentaNombre}</span>
      <span class="text-xs text-tinta-2">{etiquetaTipoCobro(c.tipo)}</span>
      {#if resolver}
        <span class="rounded bg-error-fondo px-1.5 py-0.5 text-xs font-semibold text-error-texto">Rechazada por ARCA</span>
      {:else if c.estado !== 'Recibido'}
        <span class="rounded bg-aviso-fondo px-1.5 py-0.5 text-xs font-semibold text-aviso-texto">{etiquetaEstadoCobro(c.estado)}</span>
      {/if}
    </div>
    {#if vinculo}
      <p class="mt-1 text-xs font-semibold text-tinta-suave" data-testid="cobro-vinculo">{vinculo}</p>
    {/if}
    {#if resolver}
      <a
        href={resolver}
        tabindex="-1"
        class="mt-2 inline-flex min-h-11 items-center rounded-lg border border-borde-fuerte bg-white px-4 py-2 text-base font-semibold text-tinta hover:bg-superficie-2"
        data-testid="resolver-factura-cobro"
        onmousedown={evitarFoco}>Resolver</a
      >
    {/if}
    {#if pedida}
      <p class="mt-1 text-sm font-semibold text-info-texto" role="status" data-testid="cobro-factura-pedida">Factura pedida…</p>
    {:else if a}
      {#if a.facturar || a.noEsVenta}
        <div class="mt-2 flex flex-wrap gap-2">
          <button
            type="button"
            class="min-h-11 rounded-lg border border-borde-fuerte bg-white px-4 py-2 text-base font-semibold text-tinta hover:bg-superficie-2 disabled:opacity-50"
            tabindex="-1"
            data-testid="boton-facturar-cobro"
            disabled={ocupado || !a.facturar}
            onmousedown={evitarFoco}
            onclick={() => onFacturar?.(c.id)}
          >
            Facturar
          </button>
          <button
            type="button"
            class="min-h-11 rounded-lg border border-borde-fuerte bg-white px-4 py-2 text-base font-semibold text-tinta hover:bg-superficie-2 disabled:opacity-50"
            tabindex="-1"
            data-testid="boton-no-es-venta"
            disabled={ocupado || !a.noEsVenta}
            onmousedown={evitarFoco}
            onclick={() => onNoEsVenta?.(c.id)}
          >
            No es venta
          </button>
        </div>
      {/if}
      {#if a.aviso}
        <p class="mt-1 text-xs text-tinta-2" data-testid="cobro-aviso">{a.aviso}</p>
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
