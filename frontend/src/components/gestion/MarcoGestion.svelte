<script lang="ts">
  // Marco de las pantallas de gestión (T-CERO-01): menú lateral y `main` con relleno 12 y separación 12 (el
  // encabezado de cada pantalla va de borde a borde). El contenido decide qué se desplaza (una tabla con
  // `flex-1 min-h-0`); si no entra, se desplaza el `main` entero. Dentro de `.caja`: las pantallas sin rehacer siguen
  // su escala en em. Esc (o la tecla «volver») sin modal abierto y fuera de un campo: de una subpantalla a la lista;
  // de la lista, a la caja (lib/gestion.hashAlVolver). En un campo, el primer Esc suelta el foco y el segundo vuelve.
  import type { Snippet } from 'svelte'
  import { hashAlVolver, type PantallaGestion } from '../../lib/gestion'
  import { esTeclaVolver, teclaUsada } from '../../teclado/volver'
  import { irA, ruta } from '../../stores/ruta.svelte'
  import { sinGuardar } from '../../stores/sinGuardar.svelte'
  import MenuPrincipal from '../marco/MenuPrincipal.svelte'
  import ModalSinGuardar from './ModalSinGuardar.svelte'

  let { activa, children }: { activa: PantallaGestion; children: Snippet } = $props()

  function esCampo(el: Element | null): boolean {
    return el instanceof HTMLElement && (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName))
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat || !esTeclaVolver(ev)) return
    if (document.querySelector('[role="dialog"], [aria-modal="true"]')) return
    const campo = document.activeElement
    if (esCampo(campo)) {
      // Con el foco en un campo, el primer Esc solo lo suelta (si nadie lo usó); el segundo ya vuelve.
      setTimeout(() => {
        if (!teclaUsada(ev) && document.activeElement === campo) (campo as HTMLElement).blur()
      })
      return
    }
    // Después de que todos los oyentes la vieron: si alguno la usó (cerrar un aviso, un desplegable), no se navega.
    setTimeout(() => {
      if (teclaUsada(ev) || document.querySelector('[role="dialog"], [aria-modal="true"]')) return
      irA(hashAlVolver(activa, ruta.partes))
    })
  }
</script>

<svelte:window onkeydown={alTeclear} />

<!-- El menú va después en el DOM y primero en pantalla: el Tab entra por el contenido y termina en el menú. -->
<div class="caja gestion flex h-screen bg-fondo font-sans text-tinta" data-testid="marco-gestion">
  <main class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto p-3" data-testid="contenido-gestion">
    {@render children()}
  </main>
  <MenuPrincipal {activa} class="order-first" />
</div>

{#if sinGuardar.destino !== null}<ModalSinGuardar />{/if}
