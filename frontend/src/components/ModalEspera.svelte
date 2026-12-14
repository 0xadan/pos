<script lang="ts">
  // Modal de tickets en espera (Q; RF-02, RF-27, RF-68, RN-15, CP-30, RNF-15).
  // Muestra los tickets pausados ordenados del más reciente al más antiguo,
  // con vista previa de ítems de la fila resaltada. ↑/↓ navegan, Enter o clic
  // retoma, Esc / Alt+V cierran. Toma el foco al abrir y lo devuelve al cerrar.
  // Plan T-PC1-14.
  import { onMount } from 'svelte'
  import { formatearCantidadEntera, formatearKg, formatearPantalla } from '../lib/dinero'
  import { formatearHoraEspera, resumenItemsEspera } from '../lib/espera'
  import type { VentaTicket } from '../lib/ticket'

  let {
    tickets,
    seleccion,
    cargando,
    enviando,
    error,
    onSeleccionar,
    onRetomar,
    onConfirmar,
    onCerrar,
  }: {
    tickets: VentaTicket[]
    seleccion: number
    cargando: boolean
    enviando: boolean
    error: string | null
    /** El ticket en curso tiene ítems: habilita «Guardar el actual en espera» (T-DIS-04 tanda 0; carril A). */
    hayTicketActual?: boolean
    /** Pone el ticket en curso en espera (lo mismo que F3). */
    onGuardarActual?: () => void
    onSeleccionar: (indice: number) => void
    onRetomar: (id: number) => void
    onConfirmar: () => void
    onCerrar: () => void
  } = $props()

  let contenedor: HTMLDivElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()

  const seleccionado = $derived(seleccion >= 0 && seleccion < tickets.length ? tickets[seleccion] : null)

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    contenedor?.focus()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function retenerFoco(ev: Event): void {
    ev.preventDefault()
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-full w-full max-w-4xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-espera"
    tabindex="-1"
    bind:this={contenedor}
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-espera" class="text-2xl font-bold">Tickets en espera</h2>
      <span class="text-sm text-slate-500">↑ ↓ elegir · Enter retomar · Esc cerrar</span>
    </div>

    {#if error}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
    {/if}

    {#if cargando && tickets.length === 0}
      <p class="mt-4 text-lg text-slate-500">Cargando…</p>
    {:else if tickets.length === 0}
      <p class="mt-4 text-lg text-slate-600">No hay tickets en espera.</p>
    {:else}
      <div class="mt-4 grid min-h-0 flex-1 grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_20rem]">
        <ul
          bind:this={lista}
          class="max-h-96 overflow-y-auto rounded-lg border border-slate-200"
          role="listbox"
          aria-label="Tickets pausados"
        >
          {#each tickets as t, i (t.id)}
            {@const elegida = i === seleccion}
            <li
              data-testid="espera-fila"
              role="option"
              aria-selected={elegida}
              tabindex="-1"
              class="cursor-pointer border-b border-slate-100 px-4 py-3 last:border-b-0 {elegida
                ? 'bg-amber-100 font-semibold'
                : 'hover:bg-slate-50'}"
              onmousedown={retenerFoco}
              onclick={() => {
                onSeleccionar(i)
                if (!enviando) onRetomar(t.id)
              }}
              onkeydown={() => {}}
            >
              <div class="flex items-baseline justify-between gap-3">
                <div class="flex items-baseline gap-2">
                  <span class="font-mono text-base font-bold text-slate-900">#{t.numeroTicket}</span>
                  <span class="text-sm font-normal text-slate-500">{formatearHoraEspera(t.fechaHora)}</span>
                  {#if t.cliente}
                    <span class="rounded bg-slate-200 px-2 py-0.5 text-xs font-semibold text-slate-800">{t.cliente.nombre}</span>
                  {/if}
                </div>
                <div class="flex items-baseline gap-3">
                  <span class="text-sm font-normal text-slate-600">
                    {t.unidades} {t.unidades === 1 ? 'unidad' : 'unidades'}
                  </span>
                  <span class="text-lg font-extrabold text-slate-900">{formatearPantalla(t.totalFinalCentavos)}</span>
                </div>
              </div>
              {#if t.items.length > 0}
                <p class="mt-1 truncate text-sm font-normal text-slate-600">{resumenItemsEspera(t.items)}</p>
              {/if}
            </li>
          {/each}
        </ul>

        <div
          class="flex max-h-96 flex-col overflow-y-auto rounded-lg border border-slate-200 bg-slate-50 p-4"
          data-testid="espera-vista-previa"
        >
          {#if seleccionado}
            <div class="flex items-baseline justify-between gap-2 border-b border-slate-200 pb-2">
              <div>
                <p class="text-base font-bold text-slate-900">Ticket #{seleccionado.numeroTicket}</p>
                {#if seleccionado.cliente}
                  <p class="text-xs font-medium text-slate-600">Cliente: {seleccionado.cliente.nombre}</p>
                {/if}
              </div>
              <p class="text-sm text-slate-500">{formatearHoraEspera(seleccionado.fechaHora)}</p>
            </div>
            <ul class="mt-2 flex-1 divide-y divide-slate-200 text-sm">
              {#each seleccionado.items as it (it.id)}
                <li class="flex items-baseline justify-between gap-2 py-1.5">
                  <div class="min-w-0">
                    <p class="truncate font-medium text-slate-800">{it.descripcion}</p>
                    <p class="text-xs text-slate-500">
                      {#if it.tipo === 'PESABLE'}
                        {formatearKg(it.cantidadMilesimas)}
                      {:else}
                        x{formatearCantidadEntera(it.cantidadMilesimas)}
                      {/if}
                      {#if it.unidadesPorPack > 1}
                        · pack ×{it.unidadesPorPack}
                      {/if}
                    </p>
                  </div>
                  <span class="shrink-0 font-semibold text-slate-900">{formatearPantalla(it.importeCentavos)}</span>
                </li>
              {/each}
            </ul>
            <div class="mt-3 flex items-baseline justify-between border-t border-slate-200 pt-2 text-base font-bold text-slate-900">
              <span>{seleccionado.unidades} {seleccionado.unidades === 1 ? 'unidad' : 'unidades'}</span>
              <span>{formatearPantalla(seleccionado.totalFinalCentavos)}</span>
            </div>
          {:else}
            <p class="text-sm text-slate-500">Elegí un ticket para ver sus ítems.</p>
          {/if}
        </div>
      </div>
    {/if}

    <div class="mt-5 flex justify-end gap-3">
      <button
        type="button"
        class="rounded-lg px-4 py-2.5 text-lg"
        tabindex="-1"
        disabled={enviando}
        onclick={onCerrar}
      >
        Cerrar (Esc)
      </button>
      {#if tickets.length > 0}
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
          tabindex="-1"
          disabled={enviando || seleccionado === null}
          onclick={onConfirmar}
        >
          {enviando ? 'Retomando…' : 'Retomar (Enter)'}
        </button>
      {/if}
    </div>
  </div>
</div>
