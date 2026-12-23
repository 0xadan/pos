<script lang="ts">
  // Modo del teclado, siempre presente en el encabezado de la caja (RF-27, sección 11; RN-15). Con una ventana
  // abierta dice si el lector escribe en ella o está en pausa.
  import type { ModoTeclado } from '../teclado/modos'
  import EtiquetaModo from './base/EtiquetaModo.svelte'

  let { modo, ventanaConCampo = false, enPausa = false }: { modo: ModoTeclado; ventanaConCampo?: boolean; enPausa?: boolean } = $props()

  const etiqueta = $derived(modo === 'modal' ? (ventanaConCampo ? 'ventana' : 'pausa') : enPausa ? 'pausa' : modo)
</script>

<span class="inline-flex shrink-0" data-testid="indicador-modo" data-modo={modo} title="Modo de teclado">
  <EtiquetaModo modo={etiqueta} />
</span>
