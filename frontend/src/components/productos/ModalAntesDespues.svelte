<script lang="ts">
  // «Fondo quitado» (RF-56, dibujo ProductoFotoAntesDespues): la foto de antes (copiada como data: antes del
  // pedido) y la de después, lado a lado. 760×560, pie con «Listo». Esc o la tecla de volver también cierran.
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    antes: string
    despues: string
    onCerrar: () => void
  }
  let { antes, despues, onCerrar }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      onCerrar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Fondo quitado" idTitulo="titulo-antes-despues" {onCerrar} ariaCerrar="Cerrar" tamano="h-[35em] max-w-[47.5em]" testid="modal-antes-despues">
  <div class="grid min-h-0 flex-1 grid-cols-2 gap-[1em]">
    <div class="flex min-h-0 min-w-0 flex-col">
      <span class="etiqueta-campo">Antes</span>
      <img class="min-h-0 w-full flex-1 rounded-[0.5em] bg-superficie-2 object-contain" src={antes} alt="Foto con fondo" draggable="false" data-testid="foto-antes" />
    </div>
    <div class="flex min-h-0 min-w-0 flex-col">
      <span class="etiqueta-campo">Después</span>
      <img class="min-h-0 w-full flex-1 rounded-[0.5em] border border-borde bg-white object-contain" src={despues} alt="Foto sin fondo" draggable="false" data-testid="foto-despues" />
    </div>
  </div>
  {#snippet pie()}
    <button type="button" class="boton-primario" onclick={onCerrar}>Listo</button>
  {/snippet}
</MarcoModal>
