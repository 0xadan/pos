<script lang="ts">
  // Columna «Modelo» de las etiquetas (boceto 03): una tarjeta por modelo (la clásica y los del Dueño) con su miniatura
  // armada con el producto que se está mirando. Con un fiambre tildado, los modelos sin precio por kilo y cada 100 g
  // se ven apagados (no sirven para fiambres). Solo presentación: la elección y el aviso viven en la pestaña.
  import { MUESTRA } from '../../lib/etiquetaModeloMuestra'
  import type { DatosEtiqueta, ModeloConSvg } from '../../lib/modelosEtiquetaApi'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'

  interface Props {
    modelos: ModeloConSvg[]
    elegidoId: number
    datos: DatosEtiqueta | null
    hayPesable: boolean
    deshabilitado?: boolean
    onElegir: (id: number) => void
  }
  let { modelos, elegidoId, datos, hayPesable, deshabilitado = false, onElegir }: Props = $props()

  const sirve = (m: ModeloConSvg): boolean => !hayPesable || m.clasica || m.para_pesables
</script>

<div class="flex min-h-0 w-[11em] shrink-0 flex-col gap-[0.5em] overflow-y-auto" role="radiogroup" aria-label="Modelo de etiqueta" data-testid="modelos-etiqueta-columna">
  {#each modelos as m (m.id)}
    {@const activo = m.id === elegidoId}
    {@const puede = sirve(m)}
    <button
      type="button"
      role="radio"
      aria-checked={activo}
      aria-disabled={!puede}
      disabled={deshabilitado || !puede}
      title={puede ? undefined : 'No sirve para fiambres'}
      data-testid="modelo-etiqueta-opcion"
      data-modelo={m.nombre}
      class="flex shrink-0 flex-col items-center gap-[0.375em] rounded-[0.75em] px-[0.375em] pt-[0.5em] pb-[0.375em] disabled:opacity-50 {activo ? 'border-[2.5px] border-foco bg-seleccion' : 'border border-borde bg-white hover:bg-fondo'}"
      onclick={() => onElegir(m.id)}
    >
      <span class="pointer-events-none flex h-[4.5em] w-full items-center justify-center overflow-hidden rounded-[0.375em] bg-superficie-2 px-[0.25em]">
        <span class="flex w-full justify-center text-[0.45em]">
          <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={datos ?? MUESTRA} alt={`Modelo ${m.nombre}`} testid="modelo-etiqueta-miniatura" />
        </span>
      </span>
      <span class="max-w-full truncate text-[0.8125em] font-bold {activo ? 'text-info-texto' : 'text-tinta'}">{m.nombre}</span>
    </button>
  {/each}
</div>
