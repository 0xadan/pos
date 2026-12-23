<script lang="ts">
  // Tarjeta del ticket en curso (T-DIS-02, tanda 2; T-DIS-07 tanda 2, estilo Almacén): cliente, cabecera
  // «Cant. · N artículos · kg · Importe», lista de arriba hacia abajo (T-DIS-05) con «− cantidad +» o «Quitar»
  // en el renglón elegido, y la tarjeta del Total. Cobrar es un botón aparte (CajaCobrar). Solo presentación:
  // ningún control toma el foco (RN-15).
  import type { Snippet } from 'svelte'
  import { formatearCantidadEntera, formatearPantalla } from '../../lib/dinero'
  import { type ItemTicket, type VentaTicket } from '../../lib/ticket'
  import { textoResumenArticulos } from '../../lib/ticketResumen'
  import { cantidadVisible, controlesLinea, detalleLinea, esAjusteOferta, ordenarTicket } from '../../lib/lineaTicket'
  import { textoResumenUltima, textoUltimaVenta, type DatosUltimaVenta } from '../../lib/ultimaVenta'

  let {
    items,
    venta,
    seleccionadoId,
    enviando,
    teclaCliente,
    teclaBorrar,
    vencidoCliente = null,
    onCambiarCliente,
    onSeleccionarItem,
    onQuitarItem,
    onSumarItem,
    onRestarItem,
    ultimaVenta = null,
    cruzada,
  }: {
    items: ItemTicket[]
    venta: VentaTicket | null
    seleccionadoId: number | null
    enviando: boolean
    teclaCliente: string
    teclaBorrar: string
    /** Saldo vencido del cliente (T-PC4-07), ya filtrado: null = sin aviso. */
    vencidoCliente?: number | null
    onCambiarCliente: () => void
    onSeleccionarItem: (id: number) => void
    /** Quita la fila entera (el botón de cada fila). */
    onQuitarItem: (id: number) => void
    /** Suma una unidad a la línea (solo productos comunes y packs). */
    onSumarItem: (id: number) => void
    /** Resta uno (con una unidad quita la fila, como Supr). */
    onRestarItem: (id: number) => void
    /** Vuelto de la última venta: solo se ve con el ticket vacío. */
    ultimaVenta?: DatosUltimaVenta | null
    /** Tarjeta de venta cruzada (RF-84): va dentro del ticket, debajo de la última línea (lienzo 00f4). */
    cruzada?: Snippet
  } = $props()

  // El último ítem agregado (o el último de la lista) va más grande y en negrita (RF-68), sin color.
  const ultimoId = $derived.by(() => {
    if (!venta || venta.items.length === 0) return null
    // El «último agregado» nunca es el ajuste de una oferta (AD-7).
    const propios = ordenarTicket(venta.items).filter((i) => !esAjusteOferta(i))
    if (propios.length === 0) return null
    return (propios.find((i) => i.id === venta.ultimoItemId) ?? propios[propios.length - 1]).id
  })
  const filas = $derived(ordenarTicket(items))

  const hayParcial = $derived(
    venta !== null && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true) && (venta.restanteCentavos ?? 0) > 0,
  )
  const sinFoco = (ev: Event): void => ev.preventDefault()
  const iniciales = (nombre: string): string =>
    nombre
      .split(/\s+/)
      .filter((p) => p !== '')
      .slice(0, 2)
      .map((p) => p.charAt(0).toUpperCase())
      .join('')
  // Hora de la última venta (Buenos Aires): se toma cuando aparece la tarjeta.
  const horaFmt = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })
  const horaUltima = $derived(ultimaVenta ? horaFmt.format(new Date()) : '')
  const textoUltima = $derived(ultimaVenta ? textoUltimaVenta(ultimaVenta, horaUltima) : null)
  // Lienzo 64be: la última venta se recuerda para mostrarla, más tranquila, cuando el ticket queda vacío.
  let recordada = $state<{ datos: DatosUltimaVenta; hora: string } | null>(null)
  $effect(() => {
    if (ultimaVenta) recordada = { datos: ultimaVenta, hora: horaUltima }
  })
  let lista: HTMLUListElement | undefined = $state()

  // Con filas nuevas, el último agregado a la vista (la lista crece hacia abajo).
  $effect(() => {
    void items.length
    void ultimoId
    if (!lista) return
    lista.querySelector<HTMLElement>('[data-ultimo="true"]')?.scrollIntoView?.({ block: 'nearest' })
  })

  // Cuando aparece o se va una banda (error, aviso, cliente), la lista cambia de alto: se vuelve a mostrar
  // la fila elegida o, si no hay, la última (relevamiento completo, M4).
  let desplazable: HTMLDivElement | undefined = $state()
  $effect(() => {
    const caja = desplazable
    if (!caja || typeof ResizeObserver === 'undefined') return
    let alto = caja.clientHeight
    const obs = new ResizeObserver(() => {
      if (caja.clientHeight === alto) return
      alto = caja.clientHeight
      const fila =
        caja.querySelector<HTMLElement>('[data-seleccionado="true"]') ?? caja.querySelector<HTMLElement>('[data-ultimo="true"]')
      fila?.scrollIntoView?.({ block: 'nearest' })
    })
    obs.observe(caja)
    return () => obs.disconnect()
  })

  // La fila seleccionada siempre a la vista (↑ ↓ en una lista larga).
  $effect(() => {
    if (seleccionadoId === null || !lista) return
    const el = lista.querySelector<HTMLElement>('[data-seleccionado="true"]')
    el?.scrollIntoView?.({ block: 'nearest' })
  })
</script>

{#snippet paso(testid: string, etiqueta: string, titulo: string, trazo: string, accion: () => void)}
  <button
    type="button"
    data-testid={testid}
    tabindex="-1"
    aria-label={etiqueta}
    title={titulo}
    class="flex size-[2.8235em] min-h-[48px] min-w-[48px] items-center justify-center rounded-[12px] border border-borde-fuerte bg-superficie text-marca hover:brightness-95 disabled:opacity-50"
    disabled={enviando}
    onmousedown={sinFoco}
    onclick={(ev) => {
      ev.stopPropagation()
      accion()
    }}
  >
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={trazo}></path></svg>
  </button>
{/snippet}

<div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[16px] border border-borde bg-superficie">
  {#if venta?.cliente}
    {@const cli = venta.cliente}
    {@const hayVencido = vencidoCliente !== null && vencidoCliente > 0}
    <div
      class="flex min-h-[3.75em] shrink-0 items-center gap-[0.6em] border-b border-borde bg-suave py-[0.4em] pr-[0.5em] pl-[0.9em]"
      data-testid="cliente-ticket"
    >
      <span aria-hidden="true" class="flex size-[2.1em] flex-none items-center justify-center rounded-full bg-marca text-[0.875em] font-bold text-white">{iniciales(cli.nombre)}</span>
      <span class="min-w-0 shrink truncate text-[1.0625em] font-bold whitespace-nowrap text-tinta">{cli.nombre}</span>
      {#if cli.saldoCentavos > 0}
        <span
          class="inline-flex min-w-0 items-center rounded-full border px-[0.7em] py-[0.25em] text-[0.85em] font-bold whitespace-nowrap tabular-nums {cli.estadoDeuda === 'limite_superado'
            ? 'border-error-borde bg-error-fondo text-error'
            : 'border-aviso-borde-suave bg-aviso-fondo text-aviso-texto'}"
          data-testid="aviso-deuda-cliente"
          data-estado-deuda={cli.estadoDeuda}
          >Debe {formatearPantalla(cli.saldoCentavos)}{#if hayVencido}<span data-testid="aviso-vencido-cliente">&nbsp;· {formatearPantalla(vencidoCliente ?? 0)} vencido</span>{/if}{cli.estadoDeuda === 'limite_superado' ? ' · pasó el límite' : ''}</span
        >
      {:else if hayVencido}
        <span class="inline-flex items-center rounded-full border border-aviso-borde-suave bg-aviso-fondo px-[0.7em] py-[0.25em] text-[0.85em] font-bold whitespace-nowrap text-aviso-texto tabular-nums" data-testid="aviso-vencido-cliente">{formatearPantalla(vencidoCliente ?? 0)} vencido</span>
      {/if}
      <button
        type="button"
        class="ml-auto flex h-[3.15em] min-h-[44px] flex-none items-center gap-[0.45em] rounded-[8px] border border-borde bg-superficie px-[0.9em] text-[0.875em] font-semibold text-tinta hover:bg-superficie-2"
        tabindex="-1"
        onmousedown={sinFoco}
        onclick={onCambiarCliente}
      >
        Cambiar <kbd>{teclaCliente}</kbd>
      </button>
    </div>
  {/if}

  <!-- Encabezado con los rótulos de columna; el resumen «N artículos · kg» está al pie, junto al Total (propuesta 0059, RF-68). -->
  <div class="grid shrink-0 grid-cols-[6em_minmax(0,1fr)_7.4em] items-center gap-x-[0.75em] border-b border-borde bg-suave py-[0.6em] pr-[1.33em] pl-[0.5em] text-[0.8em] leading-[normal] font-bold uppercase tracking-[0.04em] text-tinta-2">
    <span class="text-right" aria-hidden="true">Cant.</span>
    <span class="flex min-w-0 items-center gap-[0.75em]">
      <span class="truncate" data-testid="ticket-cabecera">Producto</span>
      {#if venta?.facturarManual === true}
        <span
          class="rounded-full bg-violeta-fondo px-[0.75em] py-[0.15em] text-[0.8125em] font-bold normal-case tracking-normal text-factura"
          data-testid="ticket-factura-marca"
        >
          Factura
        </span>
      {/if}
    </span>
    <span class="text-right" aria-hidden="true">Importe</span>
    <span class="sr-only">Unidades: <span data-testid="contador-unidades">{venta?.unidades ?? 0}</span></span>
  </div>

  <!-- De arriba hacia abajo (pedido del Dueño, aparte del lienzo, que usa column-reverse). -->
  <div bind:this={desplazable} class="flex min-h-0 flex-1 flex-col overflow-y-auto" data-testid="ticket-desplazable">
    <ul bind:this={lista} role="listbox" aria-label="Ticket" class="m-0 list-none p-0 {items.length === 0 ? 'flex flex-1 flex-col' : ''}" data-testid="ticket-lista">
      {#if filas.length === 0}
        <!-- Lienzo CajaVacia (T-DIS-05): tarjeta verde con el vuelto y, debajo, el ícono con la invitación. -->
        <li class="flex flex-1 flex-col items-center justify-center gap-[1.25em] p-[1em] text-tinta-2" role="presentation" data-testid="ticket-vacio">
          {#if textoUltima}
            <div
              class="flex items-center gap-[2em] rounded-[16px] bg-exito-fondo px-[2em] py-[1.25em] leading-[normal] text-exito-texto"
              data-testid="aviso-ultima-venta"
              role="status"
            >
              <div>
                <div class="text-[1.125em] font-bold">{textoUltima.rotulo}</div>
                <div class="text-[4em] leading-none font-extrabold tracking-[-0.02em] tabular-nums" data-testid="ultima-venta-vuelto">
                  {formatearPantalla(textoUltima.importeCentavos)}
                </div>
                <div class="mt-[0.4em] text-[0.9375em] tabular-nums" data-testid="ultima-venta-detalle">{textoUltima.detalle}</div>
              </div>
            </div>
          {/if}
          {#if !textoUltima && recordada}
            <!-- Lienzo 64be: con el ticket vacío se ve la última venta. -->
            <div
              class="box-border flex min-w-[22em] items-center gap-[1.25em] rounded-[14px] border border-borde bg-suave px-[1.25em] py-[0.9em] leading-[normal] text-tinta"
              data-testid="ultima-venta-quieta"
              role="status"
            >
              <div class="min-w-0 flex-1">
                <div class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Última venta · {recordada.hora}</div>
                <div class="mt-[0.15em] flex items-baseline gap-[0.6em]">
                  <b class="text-[1.6em] tabular-nums">{formatearPantalla(recordada.datos.totalCentavos)}</b>
                  <span class="text-[0.9375em] text-tinta-2 tabular-nums">{textoResumenUltima(recordada.datos)}</span>
                </div>
              </div>
            </div>
          {:else if !textoUltima}
            <div class="flex items-center gap-[0.6em] text-[1.125em]">
              <svg class="text-tinta-3" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><path d="M3 6v12M6 6v12M9 6v12M12 6v12M15 6v12M18 6v12M21 6v12"></path></svg>
              Escaneá un producto para empezar otra venta
            </div>
          {/if}
        </li>
      {:else}
        {#each filas as it, idx (it.id)}
          {#if esAjusteOferta(it)}
            <!-- Lienzo 00f4: la línea de oferta va en verde, con la etiqueta y el importe en verde; sin cantidad, sin ✕ ni «Quitar». -->
            <li
              data-testid="ticket-item"
              data-tipo={it.tipo}
              data-oferta="true"
              data-seleccionado={it.id === seleccionadoId ? 'true' : 'false'}
              data-ultimo="false"
              role="option"
              aria-selected={it.id === seleccionadoId}
              tabindex="-1"
              class="grid min-h-[2.6em] cursor-pointer grid-cols-[4.5em_minmax(0,1fr)_7em] items-center gap-x-[0.75em] border-b border-superficie-2 pr-[1em] pb-[0.35em] pl-[0.5em] text-[1.0625em] text-exito-texto {it.id === seleccionadoId
                ? 'bg-seleccion shadow-[inset_4px_0_0_var(--color-foco)]'
                : 'bg-oferta-fondo hover:brightness-[0.98]'}"
              onmousedown={sinFoco}
              onclick={() => onSeleccionarItem(it.id)}
              onkeydown={() => {}}
            >
              <span aria-hidden="true"></span>
              <span class="flex min-w-0 items-center gap-[0.35em] text-[0.9em] font-bold">
                <svg class="flex-none" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12V4h8l10 10-8 8z"></path><circle cx="7.5" cy="8.5" r="1.4"></circle></svg>
                <span data-testid="item-nombre" class="block min-w-0 truncate leading-[normal]">{it.descripcion}</span>
              </span>
              <span class="text-right font-bold tabular-nums">{it.importeCentavos < 0 ? '− ' : ''}{formatearPantalla(Math.abs(it.importeCentavos))}</span>
            </li>
          {:else}
          {@const seleccionado = it.id === seleccionadoId}
          {@const ultimo = it.id === ultimoId}
          {@const detalle = detalleLinea(it)}
          {@const sigueAjuste = idx + 1 < filas.length && esAjusteOferta(filas[idx + 1])}
          {@const pasos = seleccionado && controlesLinea(it) === 'pasos'}
          <li
            data-testid="ticket-item"
            data-tipo={it.tipo}
            data-seleccionado={seleccionado ? 'true' : 'false'}
            data-ultimo={ultimo ? 'true' : 'false'}
            role="option"
            aria-selected={seleccionado}
            tabindex="-1"
            class="grid h-[3.5em] cursor-pointer items-center gap-x-[0.75em] pr-[1em] pl-[0.5em] text-[1.0625em] {sigueAjuste ? '' : 'border-b border-superficie-2'} {pasos
              ? 'grid-cols-[auto_minmax(0,1fr)_auto_auto]'
              : seleccionado
                ? 'grid-cols-[4.5em_minmax(0,1fr)_auto_auto]'
                : 'grid-cols-[4.5em_minmax(0,1fr)_7em]'} {ultimo ? 'font-bold' : ''} {seleccionado ? 'bg-seleccion shadow-[inset_4px_0_0_var(--color-foco)]' : 'hover:bg-suave'}"
            onmousedown={sinFoco}
            onclick={() => onSeleccionarItem(it.id)}
            onkeydown={() => {}}
          >
            <!-- Un solo renglón para todo (consistencia de la caja, 2026-12-20): elegido no cambia de alto ni de forma.
                 A la izquierda, la cantidad (con − y + si es un producto común o un pack); a la derecha, siempre el mismo tacho. -->
            {#if pasos}
              <span role="group" aria-label="Cantidad" class="flex items-center justify-end gap-[0.15em]">
                {@render paso('item-restar', `Restar uno a ${it.descripcion}`, `Restar uno (${teclaBorrar})`, 'M5 12h14', () => onRestarItem(it.id))}
                <b data-testid="item-cantidad" aria-live="polite" class="min-w-[1.6em] text-center tabular-nums">{formatearCantidadEntera(it.cantidadMilesimas)}</b>
                {@render paso('item-sumar', `Sumar uno a ${it.descripcion}`, 'Sumar uno', 'M12 5v14M5 12h14', () => onSumarItem(it.id))}
              </span>
            {:else}
              {@const cant = cantidadVisible(it)}
              <span data-testid="item-cantidad" class="text-right font-medium text-tinta-2 tabular-nums {cant.length > 5 ? 'text-[0.8em] tracking-[-0.02em]' : ''}">{cant}</span>
            {/if}
            <span class="min-w-0 {ultimo ? 'text-[1.15em]' : ''}">
              <span data-testid="item-nombre" class="block truncate leading-[normal]" title={seleccionado ? it.descripcion : undefined}>
                {it.descripcion}
                {#if it.tipo === 'AJUSTE'}
                  <span class="ml-1.5 rounded bg-superficie-2 px-1.5 py-0.5 text-xs font-semibold text-tinta-2">AJUSTE</span>
                {:else if it.tipo === 'SENA'}
                  <span class="ml-1.5 rounded bg-info-fondo px-1.5 py-0.5 text-xs font-semibold text-info-texto">SEÑA</span>
                {:else if it.tipo === 'ENVASE'}
                  <span class="ml-1.5 rounded bg-exito-fondo px-1.5 py-0.5 text-xs font-semibold text-exito-texto">ENVASE</span>
                {/if}
              </span>
              {#if detalle !== ''}
                <span data-testid="item-detalle" class="block truncate text-[0.8em] leading-[1.25] font-normal tabular-nums text-tinta-2">{detalle}</span>
              {/if}
            </span>
            <span class="text-right font-bold tabular-nums {ultimo ? 'text-[1.15em]' : ''}">{formatearPantalla(it.importeCentavos)}</span>
            {#if seleccionado}
              <button
                type="button"
                data-testid="quitar-item"
                tabindex="-1"
                aria-label="Quitar {it.descripcion}"
                title="Quitar ({teclaBorrar})"
                class="relative flex size-[2.8235em] min-h-[48px] min-w-[48px] items-center justify-center rounded-[12px] border border-error-borde bg-superficie text-error hover:brightness-95 disabled:opacity-50"
                disabled={enviando}
                onmousedown={sinFoco}
                onclick={(ev) => {
                  ev.stopPropagation()
                  onQuitarItem(it.id)
                }}
              >
                <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"></path></svg>
                <kbd class="absolute -top-[0.6em] -right-[0.6em]">{teclaBorrar}</kbd>
              </button>
            {/if}
          </li>
          {/if}
        {/each}
      {/if}
    </ul>
    {#if cruzada}{@render cruzada()}{/if}
  </div>

  <!-- Tarjeta del Total (lienzo Main): línea punteada y el importe enorme; «Falta cobrar» chico (D7). -->
  <div class="flex shrink-0 flex-col justify-center border-t-2 border-dashed border-borde px-[1.25em] {hayParcial ? 'min-h-[6em] gap-[0.2em] py-[0.5em]' : 'h-[4.625em]'}" data-testid="ticket-total-tarjeta">
    {#if hayParcial}
      <div class="flex items-baseline justify-between text-[1.0625em] font-semibold text-tinta-2">
        <span>Falta cobrar</span>
        <span class="text-[1.25em] font-extrabold tabular-nums text-tinta" data-testid="ticket-restante">{formatearPantalla(venta?.restanteCentavos ?? 0)}</span>
      </div>
    {/if}
    <div class="flex items-center justify-between">
      <span class="flex flex-col">
        <span class="text-[1.25em] font-bold">Total</span>
        {#if items.length > 0}
          <span class="text-[0.8125em] leading-[1.2] font-normal text-tinta-2" data-testid="ticket-resumen">{textoResumenArticulos(items)}</span>
        {/if}
      </span>
      <span class="{hayParcial ? 'text-[2em]' : 'text-[3.25em]'} leading-none font-extrabold tracking-[-0.03em] tabular-nums" data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span>
    </div>
  </div>
</div>
