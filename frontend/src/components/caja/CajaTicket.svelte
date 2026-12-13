<script lang="ts">
  // Tarjeta del ticket en curso (T-DIS-02, tanda 2): cliente, cabecera «N artículos · kg», lista de tres
  // columnas (Cant., Artículo, Importe) anclada abajo con column-reverse, y el Total, que es el botón
  // Cobrar. Solo presentación: ningún control toma el foco (RN-15).
  import { formatearCantidadEntera, formatearKg, formatearPantalla } from '../../lib/dinero'
  import { puedeAbrirCobro, type ItemTicket, type VentaTicket } from '../../lib/ticket'
  import { textoResumenArticulos } from '../../lib/ticketResumen'
  import { textoVentaCobrada } from '../../lib/cobroQR'

  let {
    items,
    venta,
    seleccionadoId,
    enviando,
    teclaCliente,
    teclaCobrar,
    teclaBorrar,
    onCambiarCliente,
    onSeleccionarItem,
    onQuitarItem,
    onCobrar,
    ultimaVenta = null,
    onCerrarUltimaVenta = () => {},
  }: {
    items: ItemTicket[]
    venta: VentaTicket | null
    seleccionadoId: number | null
    enviando: boolean
    teclaCliente: string
    teclaCobrar: string
    teclaBorrar: string
    onCambiarCliente: () => void
    onSeleccionarItem: (id: number) => void
    /** Quita la fila entera (el botón de cada fila). */
    onQuitarItem: (id: number) => void
    onCobrar: () => void
    /** Vuelto de la última venta: solo se ve con el ticket vacío. */
    ultimaVenta?: { numeroTicket: number | null; totalCentavos: number; tuvoEfectivo: boolean; vueltoCentavos: number; imprimir: boolean | null } | null
    onCerrarUltimaVenta?: () => void
  } = $props()

  // El último ítem agregado (o el último de la lista) va en amarillo.
  const ultimoId = $derived.by(() => {
    if (!venta || venta.items.length === 0) return null
    return (venta.items.find((i) => i.id === venta.ultimoItemId) ?? venta.items[venta.items.length - 1]).id
  })

  const hayParcial = $derived(
    venta !== null && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true) && (venta.restanteCentavos ?? 0) > 0,
  )
  const sinFoco = (ev: Event): void => ev.preventDefault()
  let lista: HTMLUListElement | undefined = $state()

  // La fila seleccionada siempre a la vista (↑ ↓ en una lista larga).
  $effect(() => {
    if (seleccionadoId === null || !lista) return
    const el = lista.querySelector<HTMLElement>('[data-seleccionado="true"]')
    el?.scrollIntoView?.({ block: 'nearest' })
  })
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-[12px] border border-borde bg-superficie">
  {#if venta?.cliente}
    {@const cli = venta.cliente}
    <div class="shrink-0 border-b border-borde bg-suave px-[0.9em] py-[0.5em]" data-testid="cliente-ticket">
      <div class="flex flex-wrap items-center justify-between gap-[0.5em]">
        <div class="min-w-0 truncate">
          <span class="text-[0.85em] font-medium text-tinta-2">Cliente:</span>
          <span class="ml-1 text-[1.0625em] font-bold text-tinta">{cli.nombre}</span>
        </div>
        <button
          type="button"
          class="min-h-[2.75em] rounded-[8px] border border-borde bg-superficie px-[0.9em] text-[0.875em] font-semibold text-tinta hover:bg-superficie-2"
          tabindex="-1"
          onmousedown={sinFoco}
          onclick={onCambiarCliente}
        >
          Cambiar <kbd>{teclaCliente}</kbd>
        </button>
      </div>
      {#if cli.saldoCentavos > 0}
        <div
          class="mt-[0.4em] rounded-[8px] border px-[0.75em] py-[0.4em] text-[0.9375em] font-semibold {cli.estadoDeuda === 'limite_superado'
            ? 'border-error-borde bg-error-fondo text-error-texto'
            : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
          data-testid="aviso-deuda-cliente"
          data-estado-deuda={cli.estadoDeuda}
        >
          {#if cli.estadoDeuda === 'limite_superado'}
            Límite de fiado superado · Deuda actual: {formatearPantalla(cli.saldoCentavos)}
            {#if cli.limiteCentavos > 0}
              (límite {formatearPantalla(cli.limiteCentavos)})
            {/if}
          {:else}
            Deuda en cuenta corriente: {formatearPantalla(cli.saldoCentavos)}
            {#if cli.limiteCentavos > 0}
              (límite {formatearPantalla(cli.limiteCentavos)})
            {/if}
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  <div class="flex shrink-0 items-center justify-between gap-[0.75em] border-b border-borde bg-suave px-[0.75em] py-[0.6em]">
    <p class="text-[0.8em] font-bold uppercase tracking-[0.04em] text-tinta-2" data-testid="ticket-cabecera">
      {textoResumenArticulos(items)}
    </p>
    <span class="sr-only">Unidades: <span data-testid="contador-unidades">{venta?.unidades ?? 0}</span></span>
    {#if venta?.facturarManual === true}
      <span
        class="rounded-full bg-violeta-fondo px-[0.75em] py-[0.15em] text-[0.8125em] font-bold text-factura"
        data-testid="ticket-factura-marca"
      >
        Factura
      </span>
    {/if}
  </div>

  <div class="grid shrink-0 grid-cols-[6.5em_minmax(0,1fr)_8em_2.75em] gap-x-[0.75em] border-b border-borde bg-suave py-[0.45em] pr-[0.75em] pl-[0.5em] text-[0.8em] font-bold uppercase tracking-[0.04em] text-tinta-2" aria-hidden="true">
    <span>Cant.</span>
    <span>Artículo</span>
    <span class="text-right">Importe</span>
    <span></span>
  </div>

  <!-- column-reverse: con pocas filas quedan pegadas al Total y con muchas la lista arranca abajo. -->
  <div class="flex min-h-0 flex-1 flex-col-reverse overflow-y-auto">
    <ul bind:this={lista} role="listbox" aria-label="Ticket" class="m-0 list-none p-0" data-testid="ticket-lista">
      {#if items.length === 0}
        <li class="px-[0.9em] py-[1.5em] text-center text-tinta-3" role="presentation" data-testid="ticket-vacio">
          <p>Todavía no hay ítems en este ticket.</p>
          <p class="mt-[0.25em] text-[0.875em]">Escaneá o escribí un código para empezar.</p>
          {#if ultimaVenta}
            <div
              class="mx-auto mt-[1em] flex max-w-[28em] flex-wrap items-center justify-between gap-[0.75em] rounded-[12px] border border-exito-borde bg-exito-fondo px-[1em] py-[0.75em] text-left text-exito-texto"
              data-testid="aviso-ultima-venta"
              role="status"
            >
              <div class="flex flex-wrap items-baseline gap-x-[1em] gap-y-[0.25em]">
                <span class="font-bold">{textoVentaCobrada(ultimaVenta.numeroTicket)}: {formatearPantalla(ultimaVenta.totalCentavos)}</span>
                {#if ultimaVenta.tuvoEfectivo}
                  <span class="text-[1.25em] font-extrabold">Vuelto: {formatearPantalla(ultimaVenta.vueltoCentavos)}</span>
                {/if}
                {#if ultimaVenta.imprimir !== null}
                  <span class="text-[0.8em]">{ultimaVenta.imprimir ? 'Con impresión' : 'Sin impresión'}</span>
                {/if}
              </div>
              <button
                type="button"
                class="min-h-[44px] rounded-[8px] px-[0.9em] text-[0.875em] font-semibold hover:bg-white/60"
                tabindex="-1"
                onmousedown={(ev) => ev.preventDefault()}
                onclick={onCerrarUltimaVenta}
              >
                Cerrar
              </button>
            </div>
          {/if}
        </li>
      {:else}
        {#each items as it (it.id)}
          {@const seleccionado = it.id === seleccionadoId}
          {@const ultimo = it.id === ultimoId}
          {@const pesable = it.tipo === 'PESABLE'}
          <li
            data-testid="ticket-item"
            data-tipo={it.tipo}
            data-seleccionado={seleccionado ? 'true' : 'false'}
            data-ultimo={ultimo ? 'true' : 'false'}
            role="option"
            aria-selected={seleccionado}
            tabindex="-1"
            class="grid cursor-pointer grid-cols-[6.5em_minmax(0,1fr)_8em_2.75em] min-h-[3.5em] items-center gap-x-[0.75em] border-b border-[#eceae4] py-[0.35em] pr-[0.75em] pl-[0.5em] last:border-b-0 {seleccionado
              ? 'bg-seleccion shadow-[inset_4px_0_0_var(--color-foco)]'
              : ultimo
                ? 'bg-destacado font-bold'
                : 'hover:bg-suave'}"
            onmousedown={sinFoco}
            onclick={() => onSeleccionarItem(it.id)}
            onkeydown={() => {}}
          >
            <span data-testid="item-cantidad" class="whitespace-nowrap font-bold text-tinta tabular-nums {pesable ? 'text-3xl' : 'text-[1.0625em]'}">
              {#if pesable}
                {formatearKg(it.cantidadMilesimas)}
              {:else}
                x{formatearCantidadEntera(it.cantidadMilesimas)}
              {/if}
            </span>
            <span class="min-w-0">
              <span data-testid="item-nombre" class="block {pesable ? 'line-clamp-2 break-words text-3xl font-semibold leading-tight' : 'truncate text-[1.0625em]'}">
                {it.descripcion}
                {#if it.unidadesPorPack > 1}
                  <span class="ml-1 text-[0.75em] font-normal text-tinta-3">(pack ×{it.unidadesPorPack})</span>
                {/if}
                {#if it.tipo === 'AJUSTE'}
                  <span class="ml-1.5 rounded bg-superficie-2 px-1.5 py-0.5 text-xs font-semibold text-tinta-2">AJUSTE</span>
                {:else if it.tipo === 'SENA'}
                  <span class="ml-1.5 rounded bg-info-fondo px-1.5 py-0.5 text-xs font-semibold text-info-texto">SEÑA</span>
                {:else if it.tipo === 'ENVASE'}
                  <span class="ml-1.5 rounded bg-exito-fondo px-1.5 py-0.5 text-xs font-semibold text-exito-texto">ENVASE</span>
                {/if}
              </span>
              <span class="block truncate text-[0.8em] font-normal text-tinta-2">
                {#if pesable}
                  {formatearPantalla(it.precioUnitarioCentavos)}/kg
                {:else}
                  {formatearPantalla(it.precioUnitarioCentavos)}
                {/if}
                {#if ultimo}<span class="ml-1 rounded bg-tinta px-1.5 py-0.5 text-[0.85em] font-bold text-white">Último</span>{/if}
              </span>
            </span>
            <span class="text-right font-bold tabular-nums {pesable ? 'whitespace-nowrap text-2xl' : 'text-[1.0625em]'}">{formatearPantalla(it.importeCentavos)}</span>
            <button
              type="button"
              data-testid="quitar-item"
              tabindex="-1"
              aria-label="Quitar {it.descripcion}"
              title="Quitar ({teclaBorrar})"
              class="flex size-[2.75em] items-center justify-center rounded-[8px] border border-error-borde bg-error-fondo text-error-texto hover:brightness-95 disabled:opacity-50"
              disabled={enviando}
              onmousedown={sinFoco}
              onclick={(ev) => {
                ev.stopPropagation()
                onQuitarItem(it.id)
              }}
            >
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"></path></svg>
            </button>
          </li>
        {/each}
      {/if}
    </ul>
  </div>

  <!-- El Total es el botón Cobrar: siempre a la vista, pegado al pie de la tarjeta. -->
  <button
    type="button"
    data-testid="boton-cobrar"
    tabindex="-1"
    class="flex min-h-[4.75em] w-full shrink-0 items-center justify-between gap-[1em] bg-cobrar px-[1.25em] py-[0.5em] text-left text-white hover:bg-cobrar-oscuro disabled:cursor-not-allowed disabled:bg-superficie-2 disabled:text-tinta-3"
    disabled={!puedeAbrirCobro(venta) || enviando}
    onmousedown={sinFoco}
    onclick={onCobrar}
  >
    <span class="flex flex-col">
      <span class="text-[1.125em] font-semibold">Cobrar <kbd class="bg-cobrar-oscuro! text-white! border-[#084b37]!">{teclaCobrar}</kbd></span>
      {#if hayParcial}
        <span class="text-[0.9375em] font-semibold">Falta cobrar</span>
      {/if}
    </span>
    <span class="flex items-center gap-[0.5em]">
    <span class="flex flex-col items-end">
      {#if hayParcial}
        <span class="text-[2.75em] font-extrabold leading-none tracking-[-0.02em] tabular-nums" data-testid="ticket-restante">{formatearPantalla(venta?.restanteCentavos ?? 0)}</span>
        <span class="text-[0.9375em] font-semibold opacity-90">Total <span data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span></span>
      {:else}
        <span class="text-[2.75em] font-extrabold leading-none tracking-[-0.02em] tabular-nums" data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span>
      {/if}
    </span>
    <svg width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"></path></svg>
    </span>
  </button>
</div>
