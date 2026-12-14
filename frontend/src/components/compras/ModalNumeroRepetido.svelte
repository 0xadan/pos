<script lang="ts">
  // Número repetido (RF-65; T-DIS-06 carril B, boceto CompraNumeroRepetido, confirmación de 640×460): el mensaje del
  // backend y, en un recuadro de dato, el proveedor y el número. «Volver» recibe el foco (la salida segura) y
  // «Guardar igual» es la primaria. Esc y la ✕ vuelven.
  import { onMount } from 'svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    mensaje: string
    proveedor: string
    numero: string
    alVolver: () => void
    alGuardarIgual: () => void
  }
  let { mensaje, proveedor, numero, alVolver, alGuardarIgual }: Props = $props()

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

<MarcoModal titulo="Número repetido" onCerrar={alVolver} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Volver a la compra" testid="modal-numero-repetido">
  <p class="m-0 text-[1.25em] font-bold">{mensaje}</p>
  <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
    <span class="text-[0.9375em] text-tinta-2">{proveedor}</span>
    <span class="text-[1.25em] font-bold tabular-nums">{numero}</span>
  </div>

  {#snippet pie()}
    <button bind:this={botonVolver} type="button" class="boton-secundario boton-60" onclick={alVolver}>Volver</button>
    <button type="button" class="boton-primario" onclick={alGuardarIgual}>Guardar igual</button>
  {/snippet}
</MarcoModal>
