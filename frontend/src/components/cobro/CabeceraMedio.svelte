<script lang="ts">
  // «Quitar» de un medio digital en cobro mixto (T-DIS-03, tanda 3). Con la franja verde el nombre del medio va en
  // la cabecera del marco: `titulo` vacío deja solo «Quitar» a la derecha (lienzo CobroMixtoTransferencia).
  interface Props {
    titulo: string
    enMixto: boolean
    enviando: boolean
    onQuitar: () => void
  }
  const { titulo, enMixto, enviando, onQuitar }: Props = $props()
</script>

<div class="flex items-center {titulo ? 'justify-between' : 'justify-end'}">
  {#if titulo}<h3 class="text-[1.25em] font-bold text-tinta">{titulo}</h3>{/if}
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
