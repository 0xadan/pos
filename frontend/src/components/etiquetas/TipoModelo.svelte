<script lang="ts">
  // «Etiqueta | Cartel» de la ventana «Subir un modelo» (lámina P-Modelo-subir).
  import FilaBotones from '../base/FilaBotones.svelte'

  interface Props {
    tipo: 'etiqueta' | 'cartel'
    onTipo: (t: 'etiqueta' | 'cartel') => void
    deshabilitado?: boolean
  }
  let { tipo, onTipo, deshabilitado = false }: Props = $props()
</script>

<FilaBotones
  etiqueta="Qué tipo de modelo"
  testid="subir-tipo"
  estirar
  class="shrink-0 [&>button]:h-8"
  {deshabilitado}
  opciones={[
    { id: 'etiqueta', nombre: 'Etiqueta' },
    { id: 'cartel', nombre: 'Cartel' },
  ]}
  elegido={tipo}
  onElegir={(t) => onTipo(t as 'etiqueta' | 'cartel')}
/>
