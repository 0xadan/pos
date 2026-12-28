<script lang="ts">
  // Copias «− 1 +» de una fila (lámina P-Carteles). De 1 a 10: «−» y «+» se apagan en los topes. Nada de teclas nuevas.
  import { puedeRestarCopia, puedeSumarCopia } from '../../lib/cartelesModal'
  import Boton from '../base/Boton.svelte'

  interface Props {
    copias: number
    onCambiar: (n: number) => void
    deshabilitado?: boolean
  }
  let { copias, onCambiar, deshabilitado = false }: Props = $props()
</script>

<!-- Tocar el contador no elige el renglón. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<span class="inline-flex items-center gap-1" data-testid="cartel-copias" onclick={(ev) => ev.stopPropagation()}>
  <Boton tamano="renglon" soloIcono icono="menos" nombre="Menos copias" data-testid="cartel-copias-menos" disabled={deshabilitado || !puedeRestarCopia(copias)} onclick={() => onCambiar(copias - 1)} />
  <b data-testid="cartel-copias-numero" class="num w-5 text-center">{copias}</b>
  <Boton tamano="renglon" soloIcono icono="mas" nombre="Más copias" data-testid="cartel-copias-mas" disabled={deshabilitado || !puedeSumarCopia(copias)} onclick={() => onCambiar(copias + 1)} />
</span>
