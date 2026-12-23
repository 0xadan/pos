<script lang="ts">
  // Tickets en espera (Q; RF-02, RF-27, RF-68, RN-15, CP-30, RNF-15; plan T-PC1-14). Desde T-DIS-04 (carril A)
  // es el lienzo Espera: marco común de 780×520, una columna de filas de 80 px (hora, «N artículos · …», total
  // y «Retomar» en cada fila), la nota «Al retomar uno, el ticket que tenés abierto pasa a espera.» y el pie
  // «Guardar el actual en espera» (lo mismo que F3, y vuelve a la caja). ↑/↓ mueven la fila marcada (borde azul), Enter la retoma,
  // Esc / Alt+V cierran (teclado/caja.ts). Toma el foco al abrir y lo devuelve al cerrar.
  import { onMount } from 'svelte'
  import { formatearPantalla } from '../lib/dinero'
  import { detalleEspera, formatearHoraEspera } from '../lib/espera'
  import type { VentaTicket } from '../lib/ticket'
  import ErrorCarga from './caja/ErrorCarga.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'

  let {
    tickets,
    seleccion,
    cargando,
    enviando,
    error,
    hayTicketActual = false,
    onGuardarActual,
    onReintentar,
    onSeleccionar,
    onRetomar,
    onCerrar,
  }: {
    tickets: VentaTicket[]
    seleccion: number
    cargando: boolean
    enviando: boolean
    error: string | null
    /** El ticket en curso tiene ítems: habilita «Guardar el actual en espera». */
    hayTicketActual?: boolean
    /** Pone el ticket en curso en espera (lo mismo que F3). */
    onGuardarActual?: () => void
    /** Vuelve a pedir la lista cuando falló la carga. */
    onReintentar?: () => void
    onSeleccionar: (indice: number) => void
    onRetomar: (id: number) => void
    /** Enter: retoma la fila marcada. */
    onConfirmar: () => void
    onCerrar: () => void
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()
  const fallaCarga = $derived(error !== null && !cargando && tickets.length === 0 && onReintentar !== undefined)

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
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

<MarcoModal
  titulo="Tickets en espera"
  {onCerrar}
  idTitulo="titulo-espera"
  tamano="h-[32.5em] max-w-[48.75em]"
  bind:dialogo
  testid="modal-espera"
>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="flex min-h-0 flex-1 flex-col gap-[0.5em]" onmousedown={retenerFoco}>
    {#if error && !fallaCarga}
      <p class="font-semibold text-error" role="alert">{error}</p>
    {/if}
    {#if cargando && tickets.length === 0}
      <p class="py-[1em] text-center text-tinta-2">Cargando…</p>
    {:else if fallaCarga && error !== null}
      <ErrorCarga mensaje={error} testid="espera-error-carga" onReintentar={() => onReintentar?.()} />
    {:else if tickets.length === 0}
      <p class="py-[1em] text-center text-tinta-2">No hay tickets en espera.</p>
    {:else}
      <div bind:this={lista} class="flex min-h-0 flex-col gap-[0.5em] overflow-y-auto" role="listbox" aria-label="Tickets pausados">
        {#each tickets as t, i (t.id)}
          {@const marcada = i === seleccion}
          <div
            data-testid="espera-fila"
            role="option"
            aria-selected={marcada}
            tabindex="-1"
            class="flex h-[calc(5em+2px)] shrink-0 cursor-pointer items-center gap-[1em] rounded-[0.75em] pl-[1.25em] pr-[0.75em] {marcada
              ? 'border-[2.5px] border-foco bg-seleccion'
              : 'border border-borde bg-suave hover:bg-fondo'}"
            onclick={() => onSeleccionar(i)}
            onkeydown={() => {}}
          >
            <div class="min-w-0 flex-1">
              <p class="truncate text-[1.125em] font-bold leading-[normal]">
                {formatearHoraEspera(t.fechaHora)}{#if t.cliente}<span class="font-semibold text-tinta-2"> · {t.cliente.nombre}</span>{/if}
              </p>
              <p class="truncate text-[0.875em] leading-[normal] tabular-nums text-tinta-2">{detalleEspera(t.items)}</p>
            </div>
            <span class="shrink-0 text-[1.375em] font-extrabold tabular-nums">{formatearPantalla(t.totalFinalCentavos)}</span>
            <button
              type="button"
              tabindex="-1"
              disabled={enviando}
              class="h-[3em] min-h-[44px] shrink-0 rounded-[0.625em] border border-borde bg-superficie px-[1.25em] font-semibold text-tinta hover:bg-superficie-2 disabled:opacity-60"
              onclick={(ev) => {
                ev.stopPropagation()
                onSeleccionar(i)
                onRetomar(t.id)
              }}>Retomar</button
            >
          </div>
        {/each}
      </div>
    {/if}
    <div class="flex-1"></div>
    <p class="shrink-0 text-[0.9375em] leading-[normal] text-tinta-2">
      Al retomar uno, el ticket que tenés abierto pasa a espera.
    </p>
  </div>
  {#snippet pie()}
    <button
      type="button"
      class="boton-secundario"
      tabindex="-1"
      disabled={enviando || !hayTicketActual || onGuardarActual === undefined}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onGuardarActual?.()}>Guardar el actual en espera</button
    >
  {/snippet}
</MarcoModal>
