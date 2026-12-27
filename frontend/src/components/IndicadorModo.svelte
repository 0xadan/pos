<script lang="ts">
  // Modo del teclado, siempre presente en el encabezado de la caja (RF-27, sección 11; RN-15). Con una ventana
  // abierta (o un menú) dice «Ventana abierta» (propuesta 0161-2).
  import type { ModoTeclado } from '../teclado/modos'
  import EtiquetaModo from './base/EtiquetaModo.svelte'

  let { modo, enPausa = false }: { modo: ModoTeclado; enPausa?: boolean } = $props()

  const etiqueta = $derived(modo === 'modal' || enPausa ? 'ventana' : modo)
</script>

<span class="inline-flex shrink-0" data-testid="indicador-modo" data-modo={modo} title="Modo de teclado">
  <EtiquetaModo modo={etiqueta} />
</span>
