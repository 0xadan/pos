<script lang="ts">
  // Marco común de los modales de la caja (T-DIS-04 tanda 0; relevamiento «Marco común»). Generaliza el del cobro
  // (cobro/MarcoCobro.svelte, que ahora lo envuelve sin cambiar cómo se ve): velo, diálogo de ancho y alto fijos
  // por `tamano`, cabecera de 72 px con título 22/700 y ✕ de 48 px, cuerpo y pie opcional de 88 px. Solo
  // presentación: Enter/Esc/flechas los resuelve teclado/caja.ts. La ✕ no toma el foco. Sin style (CSP).
  import { onMount, tick, type Snippet } from 'svelte'
  import { crearTeclasVisibles } from '../../stores/teclasVisibles.svelte'

  interface Props {
    titulo: string
    onCerrar: () => void
    children: Snippet
    /** Pie de 88 px (sin pie el modal mide 88 px menos, como Ventas, Precio y Ayuda). */
    pie?: Snippet
    /** Raíz del diálogo (para enfocarlo y buscar campos). */
    dialogo?: HTMLDivElement
    /**
     * Ancho y alto del lienzo en em (px ÷ 16), como clases literales para que Tailwind las lea del que llama:
     * p. ej. 'h-[37.5em] max-w-[53.75em]' para 860×600. El diálogo nunca pasa del alto de la pantalla.
     */
    tamano?: string
    /** Id del título (aria-labelledby). */
    idTitulo?: string
    /** Clases del cuerpo; por defecto, columna con scroll, padding 20/24 y gap 14 del lienzo. */
    claseCuerpo?: string
    /**
     * Interlineado normal en el cuerpo, como el lienzo (que no fija line-height). El cobro conserva el heredado
     * con el que se ajustó en T-DIS-03/05.
     */
    interlineadoNormal?: boolean
    /** Alineación del pie: a la derecha como el lienzo ('fin') o la decide el snippet ('libre'). */
    alinearPie?: 'fin' | 'libre'
    cerrarDeshabilitado?: boolean
    /** Aclaración del título en letra chica y gris («· 1 de 2: contá el efectivo», lienzo 00f4); el título accesible la incluye. */
    tituloSufijo?: string
    /** Alto del pie (clase literal); por defecto 89 px como el lienzo; Consultar precio usa 80 px. */
    altoPie?: string
    /** Nombre accesible de la ✕ (el lienzo dice «Volver a la caja»; el cobro conserva «Cerrar»). */
    ariaCerrar?: string
    testidCerrar?: string
    /** data-testid del diálogo. */
    testid?: string
    /** 'encima' para una ventana sobre otro modal (la ventanita de PIN). */
    capa?: 'normal' | 'encima'
    onkeydown?: (ev: KeyboardEvent) => void
    onfocusin?: (ev: FocusEvent) => void
    onfocusout?: (ev: FocusEvent) => void
    /** Algo chico a la izquierda de la ✕ (p. ej. el cupo del Asistente); sin él la cabecera no cambia. */
    cabeceraExtra?: Snippet
  }
  let {
    titulo,
    onCerrar,
    children,
    pie,
    dialogo = $bindable(),
    tamano = 'h-[37.5em] max-w-[53.75em]',
    idTitulo = `marco-modal-titulo-${Math.random().toString(36).slice(2, 8)}`,
    claseCuerpo = 'flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]',
    interlineadoNormal = true,
    alinearPie = 'fin',
    cerrarDeshabilitado = false,
    tituloSufijo = '',
    altoPie = 'h-[calc(5.5em+1px)]',
    ariaCerrar = 'Volver a la caja',
    testidCerrar = 'marco-modal-cerrar',
    testid,
    capa = 'normal',
    onkeydown,
    onfocusin,
    onfocusout,
    cabeceraExtra,
  }: Props = $props()

  const teclas = crearTeclasVisibles()

  // Foco (Gestión): el marco lo cuida para todos sus modales. Al abrir, si el modal no enfocó nada por su cuenta, va al
  // botón marcado `data-foco-inicial` (la salida segura de una confirmación) o al primer campo; Tab no sale del
  // diálogo; al cerrar, el foco vuelve a donde estaba. En la caja no cambia nada: ahí el foco y las teclas son de
  // teclado/caja.ts (RN-15), salvo el `data-foco-inicial`, que vale en las dos zonas.
  const ENFOCABLES = 'button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])'
  function enGestion(): boolean {
    return document.documentElement.dataset.zona === 'gestion'
  }
  function enfocables(): HTMLElement[] {
    if (dialogo === undefined) return []
    return [...dialogo.querySelectorAll<HTMLElement>(ENFOCABLES)].filter((e) => !(e as HTMLButtonElement).disabled && e.tabIndex !== -1 && e.offsetParent !== null)
  }

  onMount(() => {
    const anterior = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => {
      if (dialogo === undefined) return
      const marcado = dialogo.querySelector<HTMLElement>('[data-foco-inicial]:not(:disabled)')
      const adentro = dialogo.contains(document.activeElement) && document.activeElement !== dialogo
      if (marcado !== null && (!adentro || document.activeElement === marcado)) marcado.focus()
      else if (!adentro && enGestion()) (dialogo.querySelector<HTMLElement>('input:not(:disabled):not([type=hidden]), select:not(:disabled), textarea:not(:disabled)') ?? dialogo).focus()
    })
    return () => {
      if (!enGestion() || anterior === null || !anterior.isConnected) return
      // Solo si el foco quedó en el aire: quien cierra y enfoca otra cosa a propósito manda.
      void tick().then(() => {
        if (document.activeElement === document.body || document.activeElement === null) anterior.focus()
      })
    }
  })

  function alTeclearMarco(ev: KeyboardEvent): void {
    onkeydown?.(ev)
    if (ev.key !== 'Tab' || ev.defaultPrevented || !enGestion() || dialogo === undefined) return
    const foco = enfocables()
    if (foco.length === 0) {
      ev.preventDefault()
      return
    }
    const primero = foco[0]
    const ultimo = foco[foco.length - 1]
    const actual = document.activeElement
    if (ev.shiftKey && (actual === primero || actual === dialogo)) {
      ev.preventDefault()
      ultimo.focus()
    } else if (!ev.shiftKey && (actual === ultimo || !dialogo.contains(actual))) {
      ev.preventDefault()
      primero.focus()
    }
  }
</script>

<svelte:window
  onkeydown={(ev) => teclas.alPresionar(ev)}
  onkeyup={(ev) => teclas.alSoltar(ev)}
  onblur={() => teclas.alPerderFoco()}
/>

<div
  class="fixed inset-0 {capa === 'encima' ? 'z-30' : 'z-20'} flex items-center justify-center bg-velo p-4"
  role="presentation"
>
  <div
    bind:this={dialogo}
    data-testid={testid}
    tabindex="-1"
    onkeydown={alTeclearMarco}
    {onfocusin}
    {onfocusout}
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
    class="marco-modal caja aro-foco {teclas.estado.visible ? 'con-teclas' : 'sin-teclas'} flex max-h-full w-full {tamano} flex-col overflow-hidden outline-none rounded-modal bg-white text-tinta shadow-modal"
  >
    <header class="flex h-[calc(4.5em+1px)] shrink-0 items-center justify-between border-b border-superficie-2 pl-[1.5em] pr-[1em]">
      <h2 id={idTitulo} class="text-[1.375em] leading-[normal] font-bold">{titulo}{#if tituloSufijo}<span class="text-[0.8em] font-semibold text-tinta-2"> {tituloSufijo}</span>{/if}</h2>
      <div class="flex items-center gap-[0.5em]">
      {#if cabeceraExtra}{@render cabeceraExtra()}{/if}
      <kbd>Esc</kbd>
      <button
        type="button"
        tabindex="-1"
        disabled={cerrarDeshabilitado}
        aria-label={ariaCerrar}
        data-testid={testidCerrar}
        class="flex h-[2.4em] w-[2.4em] items-center justify-center rounded-[0.5em] bg-fondo text-[1.25em] text-tinta hover:bg-superficie-2 disabled:opacity-60"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onCerrar}>✕</button
      >
      </div>
    </header>
    <div class="min-h-0 flex-1 {interlineadoNormal ? 'leading-[normal]' : ''} {claseCuerpo}">
      {@render children()}
    </div>
    {#if pie}
      <footer class="flex {altoPie} shrink-0 items-center {alinearPie === 'fin' ? 'justify-end' : ''} gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em]">
        {@render pie()}
      </footer>
    {/if}
  </div>
</div>
