<script lang="ts">
  // Las cuatro tarjetas «Dónde va» del modal Cartel (lienzo CartelMostrador): Góndola, Mostrador, Estante y
  // Vidriera, con el dibujito del papel. Una apagada (la venta cruzada no sale en la Epson) no se puede elegir.
  import { MEDIOS, type Medio } from '../../lib/cartelesModelos'

  interface Props {
    elegido: Medio
    /** Medios que tienen al menos un modelo para esta oferta. */
    disponibles: readonly Medio[]
    onElegir: (m: Medio) => void
    deshabilitado?: boolean
  }
  let { elegido, disponibles, onElegir, deshabilitado = false }: Props = $props()

  // Posición y tamaño del papel en el dibujito de 36 × 40, como el lienzo.
  const PAPEL: Record<Medio, { x: number; y: number; w: number; h: number }> = {
    gondola: { x: 4, y: 11, w: 27, h: 17 },
    mostrador: { x: 11, y: 3, w: 13, h: 33 },
    estante: { x: 1, y: 13, w: 33, h: 13 },
    vidriera: { x: 4, y: 1, w: 27, h: 37 },
  }
</script>

<div class="flex flex-col gap-[0.5em]" data-testid="cartel-donde-va">
  {#each MEDIOS as m (m.id)}
    {@const libre = disponibles.includes(m.id)}
    {@const papel = PAPEL[m.id]}
    <button
      type="button"
      tabindex="-1"
      aria-pressed={m.id === elegido}
      disabled={deshabilitado || !libre}
      data-testid="cartel-medio-{m.id}"
      class="flex h-[4em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] px-[0.75em] text-left disabled:opacity-40 {m.id === elegido
        ? 'border-[2.5px] border-foco bg-seleccion'
        : 'border border-borde bg-white hover:bg-fondo'}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onElegir(m.id)}
    >
      <svg width="36" height="40" viewBox="0 0 36 40" aria-hidden="true">
        <g transform="translate({papel.x} {papel.y})"><rect x="0.5" y="0.5" width={papel.w} height={papel.h} fill="#FFF" stroke="#20251F" /></g>
      </svg>
      <span class="flex-1">
        <span class="block text-[1.0625em] font-bold text-tinta">{m.nombre}</span>
        <span class="text-[0.875em] text-tinta-2">{m.detalle}</span>
      </span>
    </button>
  {/each}
</div>
