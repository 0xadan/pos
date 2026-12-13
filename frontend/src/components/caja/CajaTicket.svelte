<script lang="ts">
  // Ticket en curso: cliente, último ítem destacado, tabla de ítems y totales. Solo presentación.
  import { formatearCantidadEntera, formatearKg, formatearPantalla } from '../../lib/dinero'
  import type { ItemTicket, VentaTicket } from '../../lib/ticket'

  let {
    items,
    venta,
    seleccionadoId,
    teclaCliente,
    onCambiarCliente,
    onSeleccionarItem,
  }: {
    items: ItemTicket[]
    venta: VentaTicket | null
    seleccionadoId: number | null
    teclaCliente: string
    onCambiarCliente: () => void
    onSeleccionarItem: (id: number) => void
  } = $props()

  // El último ítem agregado (o el último de la lista) se muestra grande.
  const itemDestacado = $derived.by(() => {
    if (!venta || venta.items.length === 0) return null
    return venta.items.find((i) => i.id === venta.ultimoItemId) ?? venta.items[venta.items.length - 1]
  })
</script>

{#if venta?.cliente}
  {@const cli = venta.cliente}
  <div class="mt-4 rounded-xl border border-slate-300 bg-white px-4 py-3 shadow" data-testid="cliente-ticket">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <span class="text-sm font-medium text-slate-500">Cliente:</span>
        <span class="ml-1 text-lg font-bold text-slate-900">{cli.nombre}</span>
      </div>
      <button
        type="button"
        class="rounded border border-slate-300 px-2.5 py-1 text-sm font-medium text-slate-700 hover:bg-slate-50"
        tabindex="-1"
        onclick={onCambiarCliente}
      >
        Cambiar ({teclaCliente})
      </button>
    </div>
    {#if cli.saldoCentavos > 0}
      <div
        class="mt-2 rounded-lg border px-3 py-2 text-base font-semibold {cli.estadoDeuda === 'limite_superado'
          ? 'border-red-400 bg-red-50 text-red-900'
          : 'border-amber-400 bg-amber-50 text-amber-900'}"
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

<div class="mt-4 rounded-xl bg-slate-900 px-5 py-4 text-white shadow" data-testid="item-destacado">
  {#if itemDestacado}
    <div class="flex items-baseline justify-between gap-4">
      <div class="min-w-0">
        <p class="truncate text-2xl font-bold">{itemDestacado.descripcion}</p>
        <p class="mt-0.5 text-base text-slate-300">
          {#if itemDestacado.tipo === 'PESABLE'}
            {formatearKg(itemDestacado.cantidadMilesimas)} · {formatearPantalla(itemDestacado.precioUnitarioCentavos)}/kg
          {:else}
            x{formatearCantidadEntera(itemDestacado.cantidadMilesimas)} · {formatearPantalla(itemDestacado.precioUnitarioCentavos)}
          {/if}
        </p>
      </div>
      <p class="shrink-0 text-3xl font-extrabold">{formatearPantalla(itemDestacado.importeCentavos)}</p>
    </div>
  {:else}
    <p class="text-lg text-slate-300">Ticket vacío. Escaneá o escribí un código para empezar.</p>
  {/if}
</div>

<div class="mt-4 overflow-hidden rounded-xl bg-white shadow">
  <table class="w-full border-collapse text-lg" data-testid="ticket-lista">
    <thead>
      <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
        <th class="px-4 py-2">Artículo</th>
        <th class="px-4 py-2 text-right">Cant.</th>
        <th class="px-4 py-2 text-right">Precio</th>
        <th class="px-4 py-2 text-right">Subtotal</th>
      </tr>
    </thead>
    <tbody>
      {#if items.length === 0}
        <tr>
          <td colspan="4" class="px-4 py-6 text-center text-slate-500">Todavía no hay ítems en este ticket.</td>
        </tr>
      {:else}
        {#each items as it (it.id)}
          {@const seleccionado = it.id === seleccionadoId}
          {@const pesable = it.tipo === 'PESABLE'}
          <tr
            data-testid="ticket-item"
            data-tipo={it.tipo}
            data-seleccionado={seleccionado ? 'true' : 'false'}
            class="cursor-pointer border-b {seleccionado ? 'bg-amber-100 font-semibold' : 'hover:bg-slate-50'}"
            onclick={() => onSeleccionarItem(it.id)}
          >
            <td class="px-4 py-2.5 {pesable ? 'max-w-0 text-3xl font-semibold' : ''}">
              <span class={pesable ? 'line-clamp-2 break-words' : ''}>{it.descripcion}</span>
              {#if it.unidadesPorPack > 1}
                <span class="ml-1 text-sm font-normal text-slate-500">(pack ×{it.unidadesPorPack})</span>
              {/if}
              {#if it.tipo === 'AJUSTE'}
                <span class="ml-1.5 rounded bg-slate-200 px-1.5 py-0.5 text-xs font-semibold text-slate-700">AJUSTE</span>
              {:else if it.tipo === 'SENA'}
                <span class="ml-1.5 rounded bg-sky-100 px-1.5 py-0.5 text-xs font-semibold text-sky-800">SEÑA</span>
              {:else if it.tipo === 'ENVASE'}
                <span class="ml-1.5 rounded bg-emerald-100 px-1.5 py-0.5 text-xs font-semibold text-emerald-800">ENVASE</span>
              {/if}
            </td>
            <td class="px-4 py-2.5 text-right {pesable ? 'whitespace-nowrap text-3xl font-semibold' : ''}">
              {#if it.tipo === 'PESABLE'}
                {formatearKg(it.cantidadMilesimas)}
              {:else}
                x{formatearCantidadEntera(it.cantidadMilesimas)}
              {/if}
            </td>
            <td class="px-4 py-2.5 text-right text-slate-600">
              {#if it.tipo === 'PESABLE'}
                {formatearPantalla(it.precioUnitarioCentavos)}/kg
              {:else}
                {formatearPantalla(it.precioUnitarioCentavos)}
              {/if}
            </td>
            <td class="px-4 py-2.5 text-right font-bold {pesable ? 'whitespace-nowrap text-2xl' : ''}">{formatearPantalla(it.importeCentavos)}</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>

  <div class="flex flex-wrap items-center justify-between gap-4 border-t bg-slate-50 px-5 py-4">
    <p class="text-lg font-medium text-slate-700">
      Unidades: <span class="font-bold text-slate-900" data-testid="contador-unidades">{venta?.unidades ?? 0}</span>
    </p>
    <p class="text-2xl font-bold text-slate-900">
      Total: <span class="text-3xl font-extrabold" data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span>
    </p>
    {#if venta && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true) && (venta.restanteCentavos ?? 0) > 0}
      <p class="w-full text-right text-lg font-semibold text-emerald-800">
        Falta cobrar: <span class="text-2xl font-extrabold" data-testid="ticket-restante">{formatearPantalla(venta.restanteCentavos ?? 0)}</span>
      </p>
    {/if}
  </div>
</div>
