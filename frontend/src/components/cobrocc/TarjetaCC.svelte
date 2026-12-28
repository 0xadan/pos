<script lang="ts">
  // Datos de la tarjeta en un cobro de cuenta (RF-21, RF-77): los mismos campos y en el mismo orden que en el cobro de un
  // ticket; la marca que falta se dice debajo de su campo (U-097). Solo presentación: el estado y la guarda del lector
  // son de ModalCobroCC.
  import Campo from '../base/Campo.svelte'
  import CampoMarca from '../cobro/CampoMarca.svelte'
  import CuotasElegir from '../cobro/CuotasElegir.svelte'

  interface Props {
    marca: string
    cuotas: string
    lote: string
    cupon: string
    controlarLotes: boolean
    enviando: boolean
    errorMarca?: string | null
    onCampo: (campo: 'marca' | 'cuotas' | 'lote' | 'cupon', ev: Event) => void
  }
  const { marca, cuotas, lote, cupon, controlarLotes, enviando, errorMarca = null, onCampo }: Props = $props()
</script>

{#snippet elegirCuotas()}
  <CuotasElegir id="cc-cuotas" valor={cuotas} {enviando} onCambiar={(_, ev) => onCampo('cuotas', ev)} />
{/snippet}

<!-- Sin lotes, la marca y las cuotas van en un solo renglón, como en el cobro de un ticket. -->
<div class="flex items-start gap-3">
  <CampoMarca id="cc-marca" class="min-w-0 flex-1" error={errorMarca} disabled={enviando} value={marca} oninput={(ev) => onCampo('marca', ev)} />
  {#if controlarLotes}
    <Campo id="cc-lote" rotulo="Lote" class="min-w-0 flex-1" inputmode="numeric" disabled={enviando} value={lote} oninput={(ev) => onCampo('lote', ev)} />
    <Campo id="cc-cupon" rotulo="Cupón" class="min-w-0 flex-1" inputmode="numeric" disabled={enviando} value={cupon} oninput={(ev) => onCampo('cupon', ev)} />
  {:else}
    {@render elegirCuotas()}
  {/if}
</div>
{#if controlarLotes}{@render elegirCuotas()}{/if}
