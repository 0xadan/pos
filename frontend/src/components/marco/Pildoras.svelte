<script lang="ts" generics="T extends string">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/FilaBotones (botones sueltos; no toman el foco al tocarlos).
  import { crearTabDeZona } from '../../lib/focoZona.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    opciones: readonly { id: T; nombre: string }[]
    elegido: T | null
    onElegir: (id: T) => void
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    tono?: 'foco' | 'marca'
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false }: Props = $props()
  const tab = crearTabDeZona()
</script>

<FilaBotones {opciones} {elegido} {onElegir} {etiqueta} {testid} {deshabilitado} variante="sueltas" sinFoco tabFijo={tab.valor} />
