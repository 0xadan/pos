<script lang="ts">
  // «¿Terminar la oferta?» (T-PC5-01 tanda 2; lienzo OfertaTerminar 640×460, HU-11). Sin PIN: terminar no se puede
  // deshacer pero no cambia plata. El foco inicial va a «Cancelar», no al botón rojo (AD-6): un Enter perdido no termina nada.
  import { onMount, tick } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    ocupado: boolean
    onConfirmar: () => void
    onCancelar: () => void
  }
  let { ocupado, onConfirmar, onCancelar }: Props = $props()

  let cancelar = $state<HTMLButtonElement>()

  onMount(() => {
    void tick().then(() => cancelar?.focus())
  })

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || !esTeclaVolver(ev)) return
    usarTecla(ev)
    if (!ocupado) onCancelar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="¿Terminar la oferta?" onCerrar={onCancelar} cerrarDeshabilitado={ocupado} ariaCerrar="Cerrar" tamano="h-[28.75em] max-w-[40em]" testid="modal-terminar-oferta">
  <p class="m-0 text-[1.25em] font-bold">No se puede deshacer.</p>
  {#snippet pie()}
    <button type="button" bind:this={cancelar} class="boton-secundario" disabled={ocupado} onclick={onCancelar}>Cancelar</button>
    <button type="button" class="boton-peligro" disabled={ocupado} data-testid="oferta-terminar-confirmar" onclick={onConfirmar}>Terminar oferta</button>
  {/snippet}
</MarcoModal>
