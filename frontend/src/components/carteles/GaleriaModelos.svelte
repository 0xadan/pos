<script lang="ts">
  // Columna «Modelo» de los carteles (RF-16; propuesta 0068): las mismas tarjetas que en «Etiquetas», con los modelos que
  // sirven a la oferta en el lugar elegido. Primero los del sistema, después los que subió el Dueño (en la Epson, ADR 0078)
  // y al final «Lista de todas».
  import VistaModeloCartel from './VistaModeloCartel.svelte'
  import VistaMolde from './VistaMolde.svelte'
  import TarjetaModelo from '../etiquetas/TarjetaModelo.svelte'
  import type { Partes } from '../../lib/cartelesApi'
  import { idSubido, rellenoDeCartel, vanEnMedio } from '../../lib/cartelModelo'
  import { galeria, type Medio } from '../../lib/cartelesModelos'
  import type { ModoLista } from '../../lib/cartelesLista.svelte'
  import type { ModeloCartelConSvg } from '../../lib/modelosCartelApi'

  interface Props {
    /** null con «Lista de todas» sin ninguna oferta elegida. */
    partes: Partes | null
    medio: Medio
    elegido: string | null
    onElegir: (modelo: string) => void
    deshabilitado?: boolean
    /** Modelos subidos por el Dueño (con su SVG). */
    subidos?: ModeloCartelConSvg[]
    /** «Lista de todas»: un modelo más, al final (un ticket con todas las ofertas vigentes). Sin esto no se ofrece. */
    lista?: ModoLista
  }
  let { partes, medio, elegido, onElegir, deshabilitado = false, subidos = [], lista }: Props = $props()

  const modelos = $derived(partes === null ? [] : galeria(partes, medio))
  const propios = $derived(partes !== null && vanEnMedio(medio) ? subidos : [])
  const activo = (clave: string): boolean => lista?.activa !== true && clave === elegido
  const alta = $derived(medio === 'mostrador' || medio === 'vidriera')
</script>

<div class="flex min-h-0 w-[11em] shrink-0 flex-col gap-[0.5em] overflow-y-auto" role="radiogroup" aria-label="Modelo de cartel" data-testid="cartel-galeria">
  {#each modelos as m (m.id)}
    <TarjetaModelo nombre={m.nombre} activo={activo(m.id)} {deshabilitado} {alta} testid="cartel-modelo-{m.id}" onElegir={() => onElegir(m.id)}>
      <span class="flex h-full w-full items-center justify-center [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full">
        {#if partes !== null}<VistaMolde {partes} {medio} modelo={m.id} />{/if}
      </span>
    </TarjetaModelo>
  {/each}
  {#each propios as m (m.id)}
    {@const clave = idSubido(m.id)}
    <TarjetaModelo nombre={m.nombre} activo={activo(clave)} {deshabilitado} {alta} testid="cartel-modelo-{clave}" onElegir={() => onElegir(clave)}>
      <span class="flex h-full w-full items-center justify-center [&>img]:h-full [&>img]:w-auto [&>img]:max-w-full [&>img]:object-contain">
        {#if partes !== null}<VistaModeloCartel svg={m.svg} alto={m.alto_px} relleno={rellenoDeCartel(partes)} alt={`Modelo ${m.nombre}`} testid="cartel-miniatura-subido" />{/if}
      </span>
    </TarjetaModelo>
  {/each}
  {#if lista}
    <TarjetaModelo nombre="Lista de todas" activo={lista.activa} {deshabilitado} {alta} testid="cartel-modelo-lista" onElegir={() => lista.elegir()}>
      <span class="flex h-full items-center justify-center bg-white px-[0.75em] shadow-papel {lista.activa ? 'text-marca' : 'text-tinta-2'}">
        <svg class="size-[2.25em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01" /></svg>
      </span>
    </TarjetaModelo>
  {/if}
</div>
