<script lang="ts">
  // Foto repetida (RF-72; dibujo Almacén BoletaRepetida, confirmación de 640×460): el mensaje del backend, sin mostrar
  // la compra anterior (decisión del Dueño 5). «Volver» recibe el foco (la salida segura) y «Guardar igual» es la
  // primaria; Esc y la ✕ vuelven. Igual que `ModalNumeroRepetido`. Plan T-PC5-09, tanda 3.
  import { onMount } from 'svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    mensaje: string
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, alVolver, alGuardarIgual }: Props = $props()

  let botonVolver = $state<HTMLButtonElement>()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      alVolver()
    }
  }

  onMount(() => botonVolver?.focus())
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo (un botón que se deshabilita). -->
<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Foto repetida" onCerrar={alVolver} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Volver a la boleta" testid="modal-boleta-repetida">
  <p class="m-0 text-[1.25em] font-bold">{mensaje}</p>

  {#snippet pie()}
    <button bind:this={botonVolver} type="button" class="boton-secundario boton-60" data-testid="boleta-repetida-volver" onclick={alVolver}>Volver</button>
    <button type="button" class="boton-primario" data-testid="boleta-repetida-guardar-igual" onclick={alGuardarIgual}>Guardar igual</button>
  {/snippet}
</MarcoModal>
