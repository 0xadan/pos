<script lang="ts">
  // Columna «Modelo» de las etiquetas (lienzo 00f4, ProdEtiquetas; propuesta 0068): una tarjeta por modelo, con la miniatura
  // armada con el producto que se está mirando. Todos se pueden elegir siempre: al producto que el modelo no le sirve le toca
  // la clásica, y la pestaña avisa cuántos son. Solo presentación.
  import { MUESTRA, MUESTRA_PESABLE } from '../../lib/etiquetaModeloMuestra'
  import { soloPesables, sirvePara, type DatosEtiqueta, type ModeloConSvg } from '../../lib/modelosEtiquetaApi'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'
  import TarjetaModelo from './TarjetaModelo.svelte'

  interface Props {
    modelos: ModeloConSvg[]
    elegidoId: number
    datos: DatosEtiqueta | null
    deshabilitado?: boolean
    onElegir: (id: number) => void
  }
  let { modelos, elegidoId, datos, deshabilitado = false, onElegir }: Props = $props()

  /** El producto que se mira si el modelo le sirve; si no, uno de muestra. */
  const datosPara = (m: ModeloConSvg): DatosEtiqueta => (datos !== null && sirvePara(m, datos.pesable) ? datos : soloPesables(m) ? MUESTRA_PESABLE : MUESTRA)
</script>

<div class="flex min-h-0 w-[11em] shrink-0 flex-col gap-[0.5em] overflow-y-auto" role="radiogroup" aria-label="Modelo de etiqueta" data-testid="modelos-etiqueta-columna">
  {#each modelos as m (m.id)}
    <TarjetaModelo nombre={m.nombre} activo={m.id === elegidoId} {deshabilitado} testid="modelo-etiqueta-opcion" datos={{ 'data-modelo': m.nombre }} onElegir={() => onElegir(m.id)}>
      <span class="flex w-full justify-center text-[0.45em]">
        <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={datosPara(m)} alt={`Modelo ${m.nombre}`} testid="modelo-etiqueta-miniatura" />
      </span>
    </TarjetaModelo>
  {/each}
</div>
