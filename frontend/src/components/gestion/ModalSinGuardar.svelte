<script lang="ts">
  // «Tenés cambios sin guardar» (guía §9): aparece al querer salir de una ficha con cambios (otra fila, otra pantalla,
  // Esc). El foco arranca en «Seguir editando», la salida que no pierde nada; Esc también se queda.
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import { irA } from '../../stores/ruta.svelte'
  import { quedarse, salirSinGuardar } from '../../stores/sinGuardar.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  function salir(): void {
    const destino = salirSinGuardar()
    if (destino !== null) irA(destino)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || !esTeclaVolver(ev)) return
    usarTecla(ev)
    quedarse()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Tenés cambios sin guardar" onCerrar={quedarse} tamano="h-auto max-w-[35em]" ariaCerrar="Seguir editando" capa="encima" testid="modal-sin-guardar">
  <p class="m-0 text-[1.0625em]">Si salís ahora se pierde lo que cambiaste.</p>
  {#snippet pie()}
    <button type="button" class="boton-secundario boton-60" data-foco-inicial data-testid="sin-guardar-quedarse" onclick={quedarse}>Seguir editando</button>
    <button type="button" class="boton-peligro boton-18" data-testid="sin-guardar-salir" onclick={salir}>Salir sin guardar</button>
  {/snippet}
</MarcoModal>
