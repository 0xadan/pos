<script lang="ts">
  // Lista repetida (RF-17): el mismo archivo ya se cargó como lista (409 `lista_repetida`). Con el texto de la API;
  // «Volver» recibe el foco y «Guardar igual» manda `aceptar_lista_repetida`.
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    mensaje: string
    guardando?: boolean
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, guardando = false, alVolver, alGuardarIgual }: Props = $props()
</script>

<Ventana titulo="Lista repetida" onCerrar={alVolver} ariaCerrar="Volver a la lista" testid="modal-lista-repetida">
  <p class="m-0 text-control font-bold">{mensaje}</p>

  {#snippet pie()}
    <Boton data-foco-inicial data-testid="lista-repetida-volver" onclick={alVolver}>Volver</Boton>
    <Boton variante="principal" data-testid="lista-repetida-guardar-igual" disabled={guardando} onclick={alGuardarIgual}>Guardar igual</Boton>
  {/snippet}
</Ventana>
