<script lang="ts">
  // Borrador «etiquetas» (RF-83): cuántas quedaron en la cola y cuántas ya estaban. Imprimir se decide en Etiquetas.
  import type { Borrador as BorradorApi } from '../../lib/asistenteApi'
  import Boton from '../base/Boton.svelte'
  import Borrador from './Borrador.svelte'

  interface Props {
    borrador: Extract<BorradorApi, { tipo: 'ETIQUETAS' }>
    onVerEtiquetas: () => void
  }
  let { borrador, onVerEtiquetas }: Props = $props()

  const n = $derived(borrador.etiquetaIds.length)
  const ya = $derived(borrador.yaEstaban.length)
  const detalle = $derived(`${ya > 0 ? `${ya} ${ya === 1 ? 'ya estaba pendiente' : 'ya estaban pendientes'}. ` : ''}Las imprimís vos desde Etiquetas.`)
</script>

<Borrador tipo="ETIQUETAS" rotulo="BORRADOR · no se imprimió nada todavía" titulo="Etiquetas · {n} en la cola" {detalle}>
  {#snippet boton()}
    <Boton tamano="encabezado" data-testid="asistente-ver-etiquetas" onclick={onVerEtiquetas}>Abrir las etiquetas</Boton>
  {/snippet}
</Borrador>
