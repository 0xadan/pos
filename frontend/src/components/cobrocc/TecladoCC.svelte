<script lang="ts">
  // Teclado numérico del cobro de cuenta (T-DIS-05, tanda 6; lienzo CobroCuenta): 12 teclas en 3 columnas que
  // llenan el alto. No toma el foco (tabindex -1 y mousedown sin default): el campo sigue con el cursor.
  // Mismas teclas y misma regla que el teclado del cobro en efectivo (lib/tecladoNumerico.ts).
  import { TECLAS_NUMERICAS, type TeclaNumerica } from '../../lib/tecladoNumerico'

  let { onTecla, deshabilitado = false }: { onTecla: (t: TeclaNumerica) => void; deshabilitado?: boolean } = $props()
</script>

<div class="grid w-[16.5em] shrink-0 auto-rows-fr grid-cols-3 gap-[0.5em]" data-testid="cc-teclado">
  {#each TECLAS_NUMERICAS as tecla (tecla)}
    <button
      type="button"
      tabindex="-1"
      disabled={deshabilitado}
      aria-label={tecla === '⌫' ? 'Retroceso' : tecla}
      class="flex min-h-[1.6923em] items-center justify-center rounded-[0.3846em] border border-borde bg-suave text-[1.625em] font-bold tabular-nums text-tinta hover:bg-superficie-2 disabled:opacity-60"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onTecla(tecla)}
    >
      {#if tecla === '⌫'}
        <svg class="h-[1em] w-[1em]" viewBox="0 0 24 24" aria-hidden="true">
          <path fill="currentColor" d="M22 4H8.5a1 1 0 0 0-.77.36l-5.5 7a1 1 0 0 0 0 1.28l5.5 7A1 1 0 0 0 8.5 20H22a1 1 0 0 0 1-1V5a1 1 0 0 0-1-1Z" />
          <path stroke="#FAF9F6" stroke-width="2.2" stroke-linecap="round" d="M11.5 8.5l7 7m0-7l-7 7" />
        </svg>
      {:else}
        {tecla}
      {/if}
    </button>
  {/each}
</div>
