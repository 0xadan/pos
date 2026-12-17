<script lang="ts">
  // «¿Quitar la foto?» (RF-56, dibujo ProductoFotoQuitar): confirmación mostrando la foto, sin texto. 640×460.
  // La ✕ y Esc cancelan; «Quitar foto» (rojo lleno) la quita.
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    fotoUrl: string
    onConfirmar: () => void
    onCerrar: () => void
  }
  let { fotoUrl, onConfirmar, onCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      onCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="¿Quitar la foto?" idTitulo="titulo-quitar-foto" {onCerrar} ariaCerrar="Cancelar" tamano="h-[28.75em] max-w-[40em]" testid="modal-quitar-foto" claseCuerpo="flex items-center justify-center px-[1.5em] py-[1.25em]">
  <img class="h-full max-h-[16.25em] w-[21.75em] max-w-full rounded-[0.75em] bg-superficie-2 object-contain" src={fotoUrl} alt="Foto a quitar" draggable="false" />
  {#snippet pie()}
    <button type="button" class="boton-peligro !h-[3.3333em]" onclick={onConfirmar}>Quitar foto</button>
  {/snippet}
</MarcoModal>
