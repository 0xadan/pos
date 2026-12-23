<script lang="ts">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/Ventana con la API que usan los modales sin rehacer: conserva la
  // escala en em (`.caja`), sus clases de tamaño, el foco (solo lo cuida fuera de la caja) y deja Esc a cargo de cada
  // modal o de teclado/caja.ts, como antes. Lo nuevo usa base/Ventana.
  import type { Snippet } from 'svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    titulo: string
    onCerrar: () => void
    children: Snippet
    pie?: Snippet
    dialogo?: HTMLDivElement
    /** Ancho y alto en em, como clases literales. */
    tamano?: string
    idTitulo?: string
    claseCuerpo?: string
    interlineadoNormal?: boolean
    alinearPie?: 'fin' | 'libre'
    cerrarDeshabilitado?: boolean
    tituloSufijo?: string
    altoPie?: string
    ariaCerrar?: string
    testidCerrar?: string
    testid?: string
    capa?: 'normal' | 'encima'
    onkeydown?: (ev: KeyboardEvent) => void
    onfocusin?: (ev: FocusEvent) => void
    onfocusout?: (ev: FocusEvent) => void
    cabeceraExtra?: Snippet
  }
  let {
    dialogo = $bindable(),
    tamano = 'h-[37.5em] max-w-[53.75em]',
    claseCuerpo = 'flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]',
    interlineadoNormal = true,
    altoPie = 'h-[calc(5.5em+1px)]',
    ariaCerrar = 'Volver a la caja',
    testidCerrar = 'marco-modal-cerrar',
    ...resto
  }: Props = $props()
</script>

<Ventana
  {...resto}
  bind:dialogo
  {tamano}
  {ariaCerrar}
  {testidCerrar}
  claseDialogo="marco-modal caja"
  claseCuerpo="{interlineadoNormal ? 'leading-[normal]' : ''} {claseCuerpo}"
  clasePie="{altoPie} gap-[0.75em] px-[1.5em]"
  escCierra={false}
  cuidaFoco="gestion"
/>
