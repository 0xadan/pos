<script lang="ts">
  // Foto repetida (RF-72): el mensaje del backend, sin mostrar la compra anterior (decisión del Dueño 5). «Volver»
  // recibe el foco (la salida segura) y «Guardar igual» es la principal; Esc y la ✕ vuelven.
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    mensaje: string
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, alVolver, alGuardarIgual }: Props = $props()
</script>

<Ventana titulo="Foto repetida" onCerrar={alVolver} ariaCerrar="Volver a la boleta" testid="modal-boleta-repetida">
  <p class="m-0 text-control font-bold">{mensaje}</p>

  {#snippet pie()}
    <Boton data-foco-inicial data-testid="boleta-repetida-volver" onclick={alVolver}>Volver</Boton>
    <Boton variante="principal" data-testid="boleta-repetida-guardar-igual" onclick={alGuardarIgual}>Guardar igual</Boton>
  {/snippet}
</Ventana>
