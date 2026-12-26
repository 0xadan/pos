<script lang="ts">
  // «¿Quitar la foto?» (RF-56): confirmación mostrando la foto. «Volver», la ✕ y Esc cancelan.
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    fotoUrl: string
    onConfirmar: () => void
    onCerrar: () => void
  }
  let { fotoUrl, onConfirmar, onCerrar }: Props = $props()
</script>

<Ventana titulo="¿Quitar la foto?" {onCerrar} ariaCerrar="Cancelar" tamano="max-w-105" testid="modal-quitar-foto">
  <img class="h-52 w-full rounded-control object-contain" src={fotoUrl} alt="Foto a quitar" draggable="false" />
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="peligro-lleno" onclick={onConfirmar}>Quitar foto</Boton>
  {/snippet}
</Ventana>
