<script lang="ts">
  // «¿Terminar la oferta?» (HU-11, T-PC5-01): el foco empieza en «Cancelar».
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    ocupado: boolean
    onConfirmar: () => void
    onCancelar: () => void
  }
  let { ocupado, onConfirmar, onCancelar }: Props = $props()
</script>

<Ventana titulo="¿Terminar la oferta?" onCerrar={onCancelar} testid="modal-terminar-oferta">
  <p class="m-0 text-texto">La saca de la caja hoy y no se borra. No se puede deshacer.</p>
  {#snippet pie()}
    <Boton data-foco-inicial onclick={onCancelar}>Cancelar</Boton>
    <Boton variante="peligro-lleno" disabled={ocupado} data-testid="oferta-terminar-confirmar" onclick={onConfirmar}>Terminar oferta</Boton>
  {/snippet}
</Ventana>
