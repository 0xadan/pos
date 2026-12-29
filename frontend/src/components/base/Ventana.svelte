<script lang="ts">
  // Ventana modal (S3): encabezado azul que dice qué pasa, consecuencia en una frase, pie con botones (el principal con
  // el mismo verbo, último). `aria-modal`, foco al primer campo (o a `data-foco-inicial`), Tab no sale y al cerrar el
  // foco vuelve adonde estaba.
  // En gestión (con el menú lateral) el velo y el centrado son sobre el contenido, a la derecha del menú (láminas F, H, I,
  // L, P y Q); en la caja (C, K y Z) y sin menú (primer arranque, emparejar), sobre toda la pantalla. La capa igual cubre
  // toda la pantalla: con la ventana abierta el menú no se puede tocar.
  // Teclado (RN-15): en la caja (`data-zona="caja"`) Esc, Enter y flechas los resuelve teclado/caja.ts, como siempre; la
  // ventana no los toca. Fuera de la caja, Esc llama a `onCerrar` (salvo `escCierra={false}`).
  import { onMount, tick, type Snippet } from 'svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import { crearTeclasVisibles } from '../../stores/teclasVisibles.svelte'
  import Icono from './Icono.svelte'
  // El espacio antes de un bloque se pierde al compilar: va como expresión.
  const ESPACIO = ' '

  interface Props {
    titulo: string
    /** Aclaración en letra chica junto al título (queda dentro del nombre accesible). */
    tituloSufijo?: string
    /** Si no entra todo, se corta el título y no la aclaración (un precio, por ejemplo). */
    sufijoEntero?: boolean
    onCerrar: () => void
    children: Snippet
    pie?: Snippet
    /** Algo a la derecha del título, antes de la ✕ («El lector espera…»). */
    cabeceraExtra?: Snippet
    /** Clases de ancho y alto. Por defecto 460 px de lámina y alto según el contenido; el cobro, `max-w-195`. */
    tamano?: string
    /** Encabezado de 50 px y título 19/800 (el cobro). */
    cabeceraGrande?: boolean
    /** Además del borde de arriba, que nunca se mueve, un alto mínimo común (el cobro). */
    arribaFijo?: boolean
    claseDialogo?: string
    claseCuerpo?: string
    clasePie?: string
    /** Alineación del pie: a la derecha ('fin') o la decide el snippet ('libre'). */
    alinearPie?: 'fin' | 'libre'
    dialogo?: HTMLDivElement
    idTitulo?: string
    ariaCerrar?: string
    testidCerrar?: string
    testid?: string
    cerrarDeshabilitado?: boolean
    /** 'encima' para una ventana sobre otra (la del PIN). */
    capa?: 'normal' | 'encima'
    escCierra?: boolean
    /** Foco al abrir y Tab encerrado: 'siempre' o solo fuera de la caja ('gestion'). */
    cuidaFoco?: 'siempre' | 'gestion'
    onkeydown?: (ev: KeyboardEvent) => void
    onfocusin?: (ev: FocusEvent) => void
    onfocusout?: (ev: FocusEvent) => void
  }
  const propio = $props.id()
  let {
    titulo,
    tituloSufijo = '',
    sufijoEntero = false,
    onCerrar,
    children,
    pie,
    cabeceraExtra,
    tamano = 'max-w-115',
    cabeceraGrande = false,
    arribaFijo = false,
    claseDialogo = '',
    claseCuerpo = 'flex flex-col gap-3 overflow-y-auto px-4 py-3.5',
    clasePie = '',
    alinearPie = 'fin',
    dialogo = $bindable(),
    idTitulo = `ventana-${propio}`,
    ariaCerrar = 'Cerrar',
    testidCerrar = 'ventana-cerrar',
    testid,
    cerrarDeshabilitado = false,
    capa = 'normal',
    escCierra = true,
    cuidaFoco = 'siempre',
    onkeydown,
    onfocusin,
    onfocusout,
  }: Props = $props()

  const teclas = crearTeclasVisibles()
  const hayMenu = (): boolean => typeof document !== 'undefined' && document.documentElement.dataset.zona === 'gestion' && document.querySelector('nav[data-testid="barra-gestion"]') !== null
  let sobreContenido = $state(hayMenu())
  const ENFOCABLES = 'button, input, select, textarea, a[href], [tabindex]:not([tabindex="-1"])'
  const enCaja = (): boolean => document.documentElement.dataset.zona === 'caja'
  const cuida = (): boolean => cuidaFoco === 'siempre' || document.documentElement.dataset.zona === 'gestion'

  function enfocables(): HTMLElement[] {
    if (dialogo === undefined) return []
    return [...dialogo.querySelectorAll<HTMLElement>(ENFOCABLES)].filter((e) => !(e as HTMLButtonElement).disabled && e.tabIndex !== -1 && e.offsetParent !== null)
  }

  /** Los redondos de un grupo son una sola parada de Tab: el elegido o, sin ninguno elegido, cualquiera de ellos. */
  function mismaParada(a: Element | null, b: HTMLElement): boolean {
    if (a === b) return true
    return a instanceof HTMLInputElement && b instanceof HTMLInputElement && a.type === 'radio' && b.type === 'radio' && a.name !== '' && a.name === b.name && a.form === b.form
  }
  const elegidoDe = (e: HTMLElement, foco: readonly HTMLElement[]): HTMLElement => foco.find((o) => mismaParada(o, e) && (o as HTMLInputElement).checked) ?? e

  onMount(() => {
    sobreContenido = hayMenu()
    const anterior = document.activeElement instanceof HTMLElement ? document.activeElement : null
    void tick().then(() => {
      if (dialogo === undefined) return
      const marcado = dialogo.querySelector<HTMLElement>('[data-foco-inicial]:not(:disabled)')
      const adentro = dialogo.contains(document.activeElement) && document.activeElement !== dialogo
      if (marcado !== null && (!adentro || document.activeElement === marcado)) marcado.focus()
      else if (!adentro && cuida()) (dialogo.querySelector<HTMLElement>('input:not(:disabled):not([type=hidden]), select:not(:disabled), textarea:not(:disabled)') ?? dialogo).focus()
    })
    return () => {
      if (!cuida() || anterior === null || !anterior.isConnected) return
      // Solo si el foco quedó en el aire: quien cierra y enfoca otra cosa a propósito manda.
      void tick().then(() => {
        if (document.activeElement === document.body || document.activeElement === null) anterior.focus()
      })
    }
  })

  function alTeclear(ev: KeyboardEvent): void {
    onkeydown?.(ev)
    if (escCierra && !cerrarDeshabilitado && !enCaja() && !teclaUsada(ev) && esTeclaVolver(ev)) {
      usarTecla(ev)
      onCerrar()
      return
    }
    if (ev.key !== 'Tab' || ev.defaultPrevented || !cuida() || dialogo === undefined) return
    const foco = enfocables()
    if (foco.length === 0) {
      ev.preventDefault()
      return
    }
    const primero = foco[0]
    const ultimo = foco[foco.length - 1]
    const actual = document.activeElement
    if (ev.shiftKey && (mismaParada(actual, primero) || actual === dialogo)) {
      ev.preventDefault()
      elegidoDe(ultimo, foco).focus()
    } else if (!ev.shiftKey && (mismaParada(actual, ultimo) || !dialogo.contains(actual))) {
      ev.preventDefault()
      elegidoDe(primero, foco).focus()
    }
  }
</script>

<svelte:window
  onkeydown={(ev) => teclas.alPresionar(ev)}
  onkeyup={(ev) => teclas.alSoltar(ev)}
  onblur={() => teclas.alPerderFoco()}
/>

<div
  class="fixed inset-0 {capa === 'encima' ? 'z-30' : 'z-20'} flex flex-col items-center justify-start p-4 {sobreContenido
    ? 'bg-[linear-gradient(to_right,transparent_9.25rem,var(--color-velo)_9.25rem)] pl-[10.25rem] max-[68.75rem]:bg-[linear-gradient(to_right,transparent_7.75rem,var(--color-velo)_7.75rem)] max-[68.75rem]:pl-[8.75rem]'
    : 'bg-velo'}"
  role="presentation"
>
  <!-- El borde de arriba queda siempre a la misma altura, cambie lo que cambie adentro: el hueco es el de una ventana de
       40rem centrada; con más contenido se achica primero, y la ventana sube solo si no entra. -->
  <div aria-hidden="true" class="min-h-0 shrink-[999] basis-[max(0px,calc((100%-40rem)/2))]"></div>
  <div
    bind:this={dialogo}
    data-arriba-fijo={arribaFijo ? '' : undefined}
    data-testid={testid}
    tabindex="-1"
    onkeydown={alTeclear}
    {onfocusin}
    {onfocusout}
    role="dialog"
    aria-modal="true"
    aria-labelledby={idTitulo}
    class="sin-aro {teclas.estado.visible ? 'con-teclas' : 'sin-teclas'} flex max-h-full w-full flex-col overflow-hidden rounded-ventana border border-azul-oscuro bg-superficie text-texto text-tinta outline-none {arribaFijo ? 'min-h-[min(32.75rem,100%)]' : ''} {tamano} {claseDialogo}"
  >
    <header class="sobre-azul flex shrink-0 items-center gap-2.5 bg-azul pr-1.5 pl-4 text-white {cabeceraGrande ? 'h-12.5' : 'h-11.5'}">
      <h2 id={idTitulo} class="m-0 min-w-0 {sufijoEntero ? 'flex items-baseline' : 'truncate'} font-extrabold {cabeceraGrande ? 'text-pantalla' : 'text-panel'}">
        {#if sufijoEntero}<span class="min-w-0 truncate" title={titulo}>{titulo}</span>{:else}{titulo}{/if}{#if tituloSufijo}{ESPACIO}<span class="ml-1.5 {sufijoEntero ? 'shrink-0' : ''} text-detalle font-normal text-menu-texto">{tituloSufijo}</span>{/if}
      </h2>
      <span class="flex-1"></span>
      {#if cabeceraExtra}{@render cabeceraExtra()}{/if}
      <kbd class="tecla-alt">Esc</kbd>
      <button
        type="button"
        tabindex="-1"
        disabled={cerrarDeshabilitado}
        aria-label={ariaCerrar}
        title={ariaCerrar}
        data-testid={testidCerrar}
        class="flex size-8.5 shrink-0 cursor-pointer items-center justify-center rounded-control border-0 bg-transparent text-white enabled:hover:bg-azul-encima disabled:cursor-default disabled:opacity-45"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onCerrar}><Icono nombre="cerrar" tamano={18} /></button
      >
    </header>
    <div class="min-h-0 flex-1 {claseCuerpo}">
      {@render children()}
    </div>
    {#if pie}
      <footer class="flex shrink-0 items-center gap-2 border-t border-linea bg-fondo px-4 py-2.5 {alinearPie === 'fin' ? 'justify-end' : ''} {clasePie}">
        {@render pie()}
      </footer>
    {/if}
  </div>
</div>
