<script lang="ts">
  // Marco del modal de cobro. Lienzo «POS — Todas las pantallas y flujos» (versión 00f4): franja verde de 308 px
  // a la izquierda con «Cobrar», la tarjeta del total y los medios; a la derecha, cabecera con el nombre del medio
  // y la ✕, el cuerpo y el pie con el botón principal a la derecha. Sin franja (`aside` vacío) sigue siendo el
  // marco común (marco/MarcoModal.svelte). Solo presentación; sin style (CSP).
  import type { Snippet } from 'svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { crearTeclasVisibles } from '../../stores/teclasVisibles.svelte'

  interface Props {
    titulo: string
    onCerrar: () => void
    children: Snippet
    pie?: Snippet
    /** Franja verde de la izquierda (total y medios). Con ella, `titulo` va arriba de la franja. */
    aside?: Snippet
    /** Cabecera de la derecha con franja: el medio que se cobra («Efectivo», «QR de Mercado Pago»…). */
    subtitulo?: string
    /** Nombre de la franja («Total y medio de pago»; en el cobro de cuenta, «Cliente y medio de pago»). */
    etiquetaAside?: string
    /** Raíz del diálogo (para enfocarlo y buscar campos); la usa quien tiene que mover el foco. */
    dialogo?: HTMLDivElement
    /** Clases de tamaño (literales: Tailwind las lee del código del que llama). */
    tamano?: string
    /** Id del título (lo usan las pruebas de caracterización: `titulo-modal-cobro`). */
    idTitulo?: string
    /** Cuerpo con scroll propio (por defecto) o libre, para que el que llama reparta columnas. */
    cuerpoLibre?: boolean
    cerrarDeshabilitado?: boolean
    /** data-testid del diálogo (las esperas conservan `esperando-qr`, etc.). */
    testid?: string
    onkeydown?: (ev: KeyboardEvent) => void
    onfocusin?: (ev: FocusEvent) => void
    onfocusout?: (ev: FocusEvent) => void
  }
  let {
    titulo, onCerrar, children, pie, aside, subtitulo = '', etiquetaAside = 'Total y medio de pago', dialogo = $bindable(), tamano = 'h-[43em] max-w-[65em]',
    idTitulo = `marco-cobro-titulo-${Math.random().toString(36).slice(2, 8)}`,
    cuerpoLibre = false, cerrarDeshabilitado = false, testid, onkeydown, onfocusin, onfocusout,
  }: Props = $props()

  const teclas = crearTeclasVisibles()
</script>

<svelte:window
  onkeydown={(ev) => aside && teclas.alPresionar(ev)}
  onkeyup={(ev) => aside && teclas.alSoltar(ev)}
  onblur={() => aside && teclas.alPerderFoco()}
/>

{#if aside}
  <div class="fixed inset-0 z-20 flex items-center justify-center bg-velo p-4" role="presentation">
    <div
      bind:this={dialogo}
      data-testid={testid}
      tabindex="-1"
      {onkeydown}
      {onfocusin}
      {onfocusout}
      role="dialog"
      aria-modal="true"
      aria-labelledby={idTitulo}
      class="marco-modal caja aro-foco {teclas.estado.visible ? 'con-teclas' : 'sin-teclas'} flex max-h-full w-full {tamano} flex-row overflow-hidden outline-none rounded-modal bg-white text-tinta shadow-modal"
    >
      <aside
        aria-label={etiquetaAside}
        class="flex w-[19.25em] shrink-0 flex-col gap-[0.5em] overflow-y-auto bg-marca pt-[1.375em] pr-[1.5em] pb-[1.25em] pl-[1.5em] text-white"
      >
        <h2 id={idTitulo} class="mb-[0.1818em] text-[1.375em] leading-[normal] font-bold text-white">{titulo}</h2>
        {@render aside()}
      </aside>
      <div class="flex min-w-0 flex-1 flex-col">
        <header class="flex h-[calc(4.5em+1px)] shrink-0 items-center gap-[1em] pr-[1em] pl-[1.5em]">
          <h3 class="flex-1 text-[1.375em] leading-[normal] font-bold text-tinta" data-testid="cobro-subtitulo">{subtitulo}</h3>
          <kbd>Esc</kbd>
          <button
            type="button"
            tabindex="-1"
            disabled={cerrarDeshabilitado}
            aria-label="Cerrar"
            data-testid="marco-cobro-cerrar"
            class="flex h-[2.4em] w-[2.4em] items-center justify-center rounded-[0.5em] bg-fondo text-[1.25em] text-tinta hover:bg-superficie-2 disabled:opacity-60"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={onCerrar}>✕</button
          >
        </header>
        <div class="min-h-0 flex-1 {cuerpoLibre ? 'flex gap-[1.5em] overflow-hidden px-[1.5em] pb-[1.25em]' : 'overflow-y-auto px-[1.5em] pb-[1.25em]'}">
          {@render children()}
        </div>
        {#if pie}
          <footer class="flex h-[calc(5.5em+1px)] shrink-0 items-center justify-end gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em]">
            {@render pie()}
          </footer>
        {/if}
      </div>
    </div>
  </div>
{:else}
  <MarcoModal
    {titulo}
    {onCerrar}
    {pie}
    bind:dialogo
    {tamano}
    {idTitulo}
    claseCuerpo={cuerpoLibre ? 'flex gap-[1.5em] overflow-hidden px-[1.5em] py-[1.25em]' : 'overflow-y-auto px-[1.5em] py-[1em]'}
    alinearPie="libre"
    interlineadoNormal={false}
    {cerrarDeshabilitado}
    ariaCerrar="Cerrar"
    testidCerrar="marco-cobro-cerrar"
    {testid}
    {onkeydown}
    {onfocusin}
    {onfocusout}
  >
    {@render children()}
  </MarcoModal>
{/if}
