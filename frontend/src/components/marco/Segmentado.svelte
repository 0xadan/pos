<script lang="ts" generics="T extends string">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/FilaBotones (botones pegados con `tablist`/`tab`, sin tomar el foco).
  import { crearTabDeZona } from '../../lib/focoZona.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    opciones: readonly { id: T; nombre: string }[]
    elegido: T
    onElegir: (id: T) => void
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    compacto?: boolean
    ficha?: boolean
    chico?: boolean
    /** Al ancho de su texto, a la izquierda. */
    angosto?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false, angosto = false }: Props = $props()
  const tab = crearTabDeZona()
</script>

<FilaBotones {opciones} {elegido} {onElegir} {etiqueta} {testid} {deshabilitado} semantica="pestanas" estirar={!angosto} sinFoco tabFijo={tab.valor} class="shrink-0 {angosto ? 'w-fit self-start' : ''}" />
