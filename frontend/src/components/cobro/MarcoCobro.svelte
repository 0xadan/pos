<script lang="ts">
  // Marco del modal de cobro (T-DIS-03, tanda 0): velo + diálogo con cabecera, cuerpo con scroll y
  // pie fijo. Solo presentación; los atajos los resuelve quien lo use. Sin style (CSP).
  import type { Snippet } from 'svelte'
  import { crearTeclasVisibles } from '../../stores/teclasVisibles.svelte'

  interface Props {
    titulo: string
    onCerrar: () => void
    children: Snippet
    pie?: Snippet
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
    titulo, onCerrar, children, pie, dialogo = $bindable(), tamano = 'h-[43em] max-w-[65em]', idTitulo = `marco-cobro-titulo-${Math.random().toString(36).slice(2, 8)}`,
    cuerpoLibre = false, cerrarDeshabilitado = false, testid, onkeydown, onfocusin, onfocusout,
  }: Props = $props()

  const teclas = crearTeclasVisibles()
</script>

<svelte:window
  onkeydown={(ev) => teclas.alPresionar(ev)}
  onkeyup={(ev) => teclas.alSoltar(ev)}
  onblur={() => teclas.alPerderFoco()}
/>

<div
  class="fixed inset-0 z-20 flex items-center justify-center bg-velo p-4"
  role="presentation"
>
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
    class="marco-cobro caja aro-foco {teclas.estado.visible ? 'con-teclas' : 'sin-teclas'} flex max-h-full w-full {tamano} flex-col overflow-hidden outline-none rounded-modal bg-white text-tinta shadow-modal"
  >
    <header class="flex h-[calc(4.5em+1px)] shrink-0 items-center justify-between border-b border-superficie-2 pl-[1.5em] pr-[1em]">
      <h2 id={idTitulo} class="text-[1.375em] font-bold">{titulo}</h2>
      <div class="flex items-center gap-[0.5em]">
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
      </div>
    </header>
    <div class="min-h-0 flex-1 {cuerpoLibre ? 'flex gap-[1.5em] overflow-hidden px-[1.5em] py-[1.25em]' : 'overflow-y-auto px-[1.5em] py-[1em]'}">
      {@render children()}
    </div>
    {#if pie}
      <footer class="flex h-[calc(5.5em+1px)] shrink-0 items-center gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em]">
        {@render pie()}
      </footer>
    {/if}
  </div>
</div>
