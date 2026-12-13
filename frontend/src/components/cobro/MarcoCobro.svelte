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
  }
  const { titulo, onCerrar, children, pie }: Props = $props()

  const teclas = crearTeclasVisibles()
  const idTitulo = `marco-cobro-titulo-${Math.random().toString(36).slice(2, 8)}`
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
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
    class="caja aro-foco {teclas.estado.visible ? 'con-teclas' : 'sin-teclas'} flex max-h-full w-full max-w-[65em] flex-col overflow-hidden rounded-modal bg-white shadow-modal"
  >
    <header class="flex h-[4.5em] shrink-0 items-center justify-between border-b border-slate-200 px-[1.5em]">
      <h2 id={idTitulo} class="text-[1.25em] font-semibold">{titulo}</h2>
      <button
        type="button"
        tabindex="-1"
        aria-label="Cerrar"
        data-testid="marco-cobro-cerrar"
        class="flex h-[3em] w-[3em] items-center justify-center rounded-boton text-[1.25em] hover:bg-slate-100"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onCerrar}>✕</button
      >
    </header>
    <div class="min-h-0 flex-1 overflow-y-auto px-[1.5em] py-[1em]">
      {@render children()}
    </div>
    {#if pie}
      <footer class="flex h-[5.5em] shrink-0 items-center gap-[0.75em] border-t border-slate-200 px-[1.5em]">
        {@render pie()}
      </footer>
    {/if}
  </div>
</div>
