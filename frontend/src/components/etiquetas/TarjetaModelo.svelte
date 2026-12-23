<script lang="ts">
  // Tarjeta para elegir un modelo, la misma en «Etiquetas» y en «Carteles» (RF-15, RF-16, propuesta 0068): miniatura sobre
  // fondo beige y el nombre abajo; la elegida lleva borde verde, fondo verde claro y un ✓ en un círculo. Solo presentación.
  import type { Snippet } from 'svelte'

  interface Props {
    nombre: string
    activo: boolean
    deshabilitado?: boolean
    onElegir: () => void
    testid?: string
    datos?: Record<string, string>
    /** Miniatura alta (los carteles son más altos que las etiquetas). */
    alta?: boolean
    children: Snippet
  }
  let { nombre, activo, deshabilitado = false, onElegir, testid, datos = {}, alta = false, children }: Props = $props()
</script>

<button
  type="button"
  role="radio"
  aria-checked={activo}
  disabled={deshabilitado}
  data-testid={testid}
  {...datos}
  class="relative flex shrink-0 flex-col items-center gap-[0.375em] rounded-[0.75em] px-[0.375em] pt-[0.5em] pb-[0.375em] disabled:opacity-60 {activo
    ? 'border-2 border-marca bg-marca-tinte'
    : 'border border-borde bg-white hover:bg-fondo'}"
  onclick={onElegir}
>
  <span class="pointer-events-none flex w-full items-center justify-center overflow-hidden rounded-[0.375em] bg-superficie-2 p-[0.25em] {alta ? 'h-[6.5em]' : 'h-[4.5em]'}">{@render children()}</span>
  <span class="max-w-full truncate text-[0.8125em] font-bold {activo ? 'text-marca' : 'text-tinta'}">{nombre}</span>
  {#if activo}
    <span class="absolute top-[0.375em] right-[0.375em] flex size-[1.5em] items-center justify-center rounded-full bg-marca text-white" aria-hidden="true">
      <svg class="size-[0.875em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12l5 5 9-10" /></svg>
    </span>
  {/if}
</button>
