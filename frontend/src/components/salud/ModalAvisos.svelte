<script lang="ts">
  // Lista de avisos de salud (RF-75; T-PC4-04, diseño AvisosLista / AvisosListaZ, GUIA-ALMACEN 2.3 y 3.9): 640×460, sin
  // pie, una fila por aviso, sin «Ver los» ni ✕. Se abre encima del modal que la llama (caja o previa del Z). La ✕ y Esc
  // la cierran; Esc lo resuelve quien la monta (teclado/caja.ts). Modo MODAL: el lector se ignora.
  import { onMount } from 'svelte'
  import type { Aviso } from '../../lib/saludApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import LineaAviso from './LineaAviso.svelte'

  interface Props {
    avisos: readonly Aviso[]
    onCerrar: () => void
    /** Nombre accesible de la ✕: «Cerrar» en la caja, «Volver al cierre» en la previa del Z. */
    ariaCerrar?: string
  }
  const { avisos, onCerrar, ariaCerrar = 'Cerrar' }: Props = $props()

  let dialogo: HTMLDivElement | undefined = $state()

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })
</script>

<MarcoModal
  titulo="Avisos"
  idTitulo="titulo-avisos"
  tamano="h-[28.75em] max-w-[40em]"
  capa="encima"
  testid="modal-avisos"
  testidCerrar="modal-avisos-cerrar"
  {ariaCerrar}
  bind:dialogo
  {onCerrar}
>
  <div class="flex flex-col gap-[0.5em]" data-testid="avisos-lista">
    {#each avisos as a (a.codigo)}
      <LineaAviso aviso={a} alto="lista" />
    {/each}
  </div>
</MarcoModal>
