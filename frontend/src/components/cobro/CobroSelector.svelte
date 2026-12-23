<script lang="ts">
  // Medios del cobro en la franja verde (lienzo «Todas las pantallas y flujos», CobroMedios): siempre a la vista,
  // el elegido en blanco con letra verde (aria-pressed), los demás con borde claro sobre el verde y los que no se
  // pueden tocar con borde punteado. La nota va como texto. Solo presentación: lo que muestra viene de
  // lib/listaMedios.
  import type { ItemMedio } from '../../lib/listaMedios'
  import type { MedioPago } from '../../lib/cobro'

  interface Props {
    items: ItemMedio[]
    onTocar: (medio: MedioPago) => void
  }
  const { items, onTocar }: Props = $props()
</script>

<div role="group" aria-label="Medio de pago" class="flex shrink-0 flex-col gap-[0.5em]" data-testid="cobro-selector">
  <span class="mt-[0.4615em] text-[0.8125em] font-bold uppercase leading-[normal] tracking-[0.06em] text-marca-claro">Medio de pago</span>
  {#each items as it (it.medio)}
    <button
      type="button"
      data-testid={it.testid}
      tabindex="-1"
      aria-pressed={it.elegido}
      disabled={it.deshabilitado && !it.avisaAlTocar}
      aria-disabled={it.avisaAlTocar ? 'true' : undefined}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onTocar(it.medio)}
      class="flex h-[3.2942em] shrink-0 items-center gap-[0.706em] rounded-[0.706em] border px-[0.8235em] text-left text-[1.0625em] font-semibold disabled:cursor-default {it.elegido
        ? 'border-white bg-white text-marca'
        : it.deshabilitado
          ? 'border-dashed border-white/30 bg-transparent text-white/55'
          : 'border-white/40 bg-transparent text-white hover:bg-white/10'}"
    >
      <span class="flex-1">{it.etiqueta}</span>
      {#if it.nota}
        <span class="text-[0.765em] font-semibold opacity-75">{it.nota}</span>
      {/if}
      <kbd>{it.atajo}</kbd>
    </button>
  {/each}
</div>
