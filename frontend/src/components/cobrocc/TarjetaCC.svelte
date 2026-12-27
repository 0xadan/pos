<script lang="ts">
  // Datos de la tarjeta en un cobro de cuenta (RF-21, RF-77): la marca que falta se dice debajo de su campo (U-097).
  // Solo presentación: el estado y la guarda del lector son de ModalCobroCC.
  import Campo from '../base/Campo.svelte'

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

<div class="grid grid-cols-4 items-start gap-2">
  <Campo id="cc-marca" rotulo="Marca" error={errorMarca} disabled={enviando} value={marca} oninput={(ev) => onCampo('marca', ev)} />
  <Campo id="cc-cuotas" rotulo="Cuotas" inputmode="numeric" disabled={enviando} value={cuotas} oninput={(ev) => onCampo('cuotas', ev)} />
  {#if controlarLotes}
    <Campo id="cc-lote" rotulo="Lote" inputmode="numeric" disabled={enviando} value={lote} oninput={(ev) => onCampo('lote', ev)} />
    <Campo id="cc-cupon" rotulo="Cupón" inputmode="numeric" disabled={enviando} value={cupon} oninput={(ev) => onCampo('cupon', ev)} />
  {/if}
</div>
