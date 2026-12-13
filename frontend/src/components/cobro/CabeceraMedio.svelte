<script lang="ts">
  // Título del detalle de un medio digital y «Quitar» (en cobro mixto). T-DIS-03, tanda 3: solo presentación.
  interface Props {
    titulo: string
    enMixto: boolean
    enviando: boolean
    onQuitar: () => void
  }
  const { titulo, enMixto, enviando, onQuitar }: Props = $props()
</script>

<div class="flex items-center justify-between">
  <h3 class="text-[1.25em] font-bold text-tinta">{titulo}</h3>
  {#if enMixto}
    <button
      type="button"
      tabindex="-1"
      disabled={enviando}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={onQuitar}
      class="inline-flex h-[3em] items-center px-[1em] text-[1em] font-medium text-tinta-2 underline hover:text-tinta"
    >
      Quitar
    </button>
  {/if}
</div>
