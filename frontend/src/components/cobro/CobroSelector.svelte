<script lang="ts">
  // Lista fija de medios del cobro (T-DIS-03, tanda 1): siempre a la vista, con el elegido marcado por
  // aria-pressed y la nota como texto. Solo presentación: lo que muestra viene de lib/listaMedios.
  import type { ItemMedio } from '../../lib/listaMedios'
  import type { MedioPago } from '../../lib/cobro'

  interface Props {
    items: ItemMedio[]
    onTocar: (medio: MedioPago) => void
  }
  const { items, onTocar }: Props = $props()
</script>

<div class="flex w-[16.25em] shrink-0 flex-col gap-[0.5em]" data-testid="cobro-selector">
  <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Medio de pago</span>
  {#each items as it (it.medio)}
    <button
      type="button"
      data-testid={it.testid}
      tabindex="-1"
      aria-pressed={it.elegido}
      disabled={it.deshabilitado}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onTocar(it.medio)}
      class="flex h-[3.5em] items-center gap-[0.75em] rounded-[0.75em] border px-[0.875em] text-left text-[1.0625em] font-semibold disabled:cursor-default {it.elegido
        ? 'border-tinta bg-tinta text-white'
        : 'border-borde bg-white text-tinta'} {it.elegido ? '' : it.deshabilitado ? 'bg-fondo text-tinta-3' : 'hover:bg-fondo'}"
    >
      <span class="flex-1">{it.etiqueta}</span>
      {#if it.nota}
        <span class="text-[0.75em] font-semibold {it.elegido ? 'text-white' : 'text-tinta-2'}">{it.nota}</span>
      {/if}
      <kbd>{it.atajo}</kbd>
    </button>
  {/each}
</div>
