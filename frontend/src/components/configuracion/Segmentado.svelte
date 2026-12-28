<script lang="ts" generics="T extends string">
  // Una entre pocas, como botones pegados: envoltorio de la pieza base `FilaBotones`.
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    opciones: readonly { id: T; texto: string }[]
    elegido: T | null
    onElegir: (id: T) => void
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false }: Props = $props()
</script>

<FilaBotones
  variante="unida"
  opciones={opciones.map((o) => ({ id: o.id, nombre: o.texto }))}
  elegido={elegido ?? ''}
  onElegir={(id) => onElegir(id as T)}
  {etiqueta}
  {testid}
  {deshabilitado}
/>
