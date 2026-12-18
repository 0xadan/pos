<script lang="ts">
  // Lista repetida (RF-17; dibujo Almacén ListaRepetida, 640×460): el mismo archivo ya se cargó como lista (409
  // `lista_repetida`). Con el texto de la API; «Volver» recibe el foco y «Guardar igual» manda
  // `aceptar_lista_repetida`. Igual que `ModalBoletaRepetida`. Plan T-PC6-01, tanda 4.
  import { onMount } from 'svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    mensaje: string
    guardando?: boolean
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, guardando = false, alVolver, alGuardarIgual }: Props = $props()

  let botonVolver = $state<HTMLButtonElement>()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      alVolver()
    }
  }

  onMount(() => botonVolver?.focus())
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Lista repetida" onCerrar={alVolver} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Volver a la lista" testid="modal-lista-repetida">
  <p class="m-0 text-[1.25em] font-bold">{mensaje}</p>

  {#snippet pie()}
    <button bind:this={botonVolver} type="button" class="boton-secundario boton-60" data-testid="lista-repetida-volver" onclick={alVolver}>Volver</button>
    <button type="button" class="boton-primario" data-testid="lista-repetida-guardar-igual" disabled={guardando} onclick={alGuardarIgual}>Guardar igual</button>
  {/snippet}
</MarcoModal>
