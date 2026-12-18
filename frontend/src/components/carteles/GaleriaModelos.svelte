<script lang="ts">
  // Galería «Modelo» del modal Cartel (lienzo CartelMostrador): miniaturas-botón de los modelos que sirven a la
  // oferta en el medio elegido, todas con la oferta abierta. Con un solo modelo se ve igual, ya elegido.
  // T-DIS-14 (RF-16, ADR 0078): en la Epson, después de los fijos van los modelos que subió el Dueño, con su vista.
  import VistaModeloCartel from './VistaModeloCartel.svelte'
  import VistaMolde from './VistaMolde.svelte'
  import type { Partes } from '../../lib/cartelesApi'
  import { idSubido, rellenoDeCartel, vanEnMedio } from '../../lib/cartelModelo'
  import { galeria, type Medio } from '../../lib/cartelesModelos'
  import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'

  interface Props {
    partes: Partes
    medio: Medio
    elegido: string | null
    onElegir: (modelo: string) => void
    deshabilitado?: boolean
    /** Modelos subidos por el Dueño (con su SVG). */
    subidos?: ModeloCartelConSvg[]
  }
  let { partes, medio, elegido, onElegir, deshabilitado = false, subidos = [] }: Props = $props()

  const modelos = $derived(galeria(partes, medio))
  const propios = $derived(vanEnMedio(medio) ? subidos : [])
  const relleno = $derived(rellenoDeCartel(partes))
  // Ancho de cada miniatura (px del lienzo ÷ 16): 92 la vertical y la A4, 150 la horizontal, 316 la tira.
  const ANCHO: Record<Medio, string> = {
    mostrador: '[&>svg]:w-[5.75em]',
    vidriera: '[&>svg]:w-[5.75em]',
    gondola: '[&>svg]:w-[9.375em]',
    estante: '[&>svg]:w-[19.75em]',
  }
</script>

<div
  class="grid min-h-0 flex-1 content-start gap-[0.5em] overflow-auto {medio === 'estante' ? 'grid-cols-1' : medio === 'gondola' ? 'grid-cols-2' : 'grid-cols-3'}"
  data-testid="cartel-galeria"
>
  {#each modelos as m (m.id)}
    <button
      type="button"
      tabindex="-1"
      aria-pressed={m.id === elegido}
      disabled={deshabilitado}
      data-testid="cartel-modelo-{m.id}"
      class="flex flex-col items-center gap-[0.375em] rounded-[0.75em] px-[0.25em] pb-[0.375em] pt-[0.5em] disabled:opacity-60 {m.id === elegido
        ? 'border-[2.5px] border-foco bg-seleccion'
        : 'border border-borde bg-white hover:bg-fondo'}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(m.id)}
    >
      <span class="pointer-events-none block {ANCHO[medio]} [&>svg]:h-auto [&>svg]:max-w-full">
        <VistaMolde {partes} {medio} modelo={m.id} />
      </span>
      <span class="whitespace-nowrap text-[0.8125em] font-bold {m.id === elegido ? 'text-info-texto' : 'text-tinta'}">{m.nombre}</span>
    </button>
  {/each}
  {#each propios as m (m.id)}
    {@const clave = idSubido(m.id)}
    <button
      type="button"
      tabindex="-1"
      aria-pressed={clave === elegido}
      disabled={deshabilitado}
      data-testid="cartel-modelo-{clave}"
      class="flex flex-col items-center gap-[0.375em] rounded-[0.75em] px-[0.25em] pb-[0.375em] pt-[0.5em] disabled:opacity-60 {clave === elegido
        ? 'border-[2.5px] border-foco bg-seleccion'
        : 'border border-borde bg-white hover:bg-fondo'}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(clave)}
    >
      <span class="pointer-events-none block w-full max-w-[5.75em]">
        <VistaModeloCartel svg={m.svg} alto={m.alto_px} {relleno} alt={`Modelo ${m.nombre}`} testid="cartel-miniatura-subido" />
      </span>
      <span class="max-w-full truncate text-[0.8125em] font-bold {clave === elegido ? 'text-info-texto' : 'text-tinta'}">{m.nombre}</span>
    </button>
  {/each}
</div>
