<script lang="ts">
  // Marco del modal de cobro (T-DIS-03, tanda 0). Desde T-DIS-04 (tanda 0) envuelve el marco común
  // (marco/MarcoModal.svelte) sin cambiar cómo se ve: cuerpo con 16 px arriba y abajo, ✕ «Cerrar» con su
  // testid y el pie alineado por quien lo usa. Sin style (CSP).
  import type { Snippet } from 'svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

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
</script>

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
