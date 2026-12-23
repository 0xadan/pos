<script lang="ts">
  // Los cuatro botones «Dónde va» de «Carteles» (boceto 04): Góndola, Mostrador, Estante y Vidriera A4, con el
  // dibujito del papel. Uno apagado (la venta cruzada no sale en la Epson) no se puede elegir.
  import { MEDIOS, type Medio } from '../../lib/cartelesModelos'

  interface Props {
    elegido: Medio
    /** Medios que tienen al menos un modelo para esta oferta. */
    disponibles: readonly Medio[]
    onElegir: (m: Medio) => void
    deshabilitado?: boolean
    /** Ninguno marcado (con el modelo «Lista de todas» el medio no cuenta). */
    sinElegir?: boolean
  }
  let { elegido, disponibles, onElegir, deshabilitado = false, sinElegir = false }: Props = $props()

  // Posición y tamaño del papel en el dibujito de 18 × 20.
  const PAPEL: Record<Medio, { x: number; y: number; w: number; h: number }> = {
    gondola: { x: 2, y: 5, w: 13, h: 9 },
    mostrador: { x: 5, y: 1, w: 7, h: 17 },
    estante: { x: 0, y: 6, w: 16, h: 6 },
    vidriera: { x: 2, y: 0, w: 13, h: 18 },
  }
  const NOMBRE: Record<Medio, string> = { gondola: 'Góndola', mostrador: 'Mostrador', estante: 'Estante', vidriera: 'Vidriera A4' }
</script>

<div class="grid shrink-0 grid-cols-[1fr_1.1fr_1fr_1.3fr] gap-[0.5em]" role="group" aria-label="Dónde va" data-testid="cartel-donde-va">
  {#each MEDIOS as m (m.id)}
    {@const libre = disponibles.includes(m.id)}
    {@const papel = PAPEL[m.id]}
    {@const marcado = !sinElegir && m.id === elegido}
    <button
      type="button"
      aria-pressed={marcado}
      disabled={deshabilitado || !libre}
      title={m.detalle}
      data-testid="cartel-medio-{m.id}"
      class="flex h-[3em] min-w-0 items-center justify-center gap-[0.375em] rounded-[0.75em] px-[0.375em] disabled:opacity-40 {marcado
        ? 'border-2 border-marca bg-marca-tinte font-bold text-marca'
        : 'border border-borde bg-white font-semibold text-tinta hover:bg-fondo'}"
      onclick={() => onElegir(m.id)}
    >
      <!-- El ✓ va en lugar del dibujito: al lado no entraba y cortaba el nombre. -->
      {#if marcado}
        <span class="shrink-0" aria-hidden="true">✓</span>
      {:else}
        <svg width="18" height="20" viewBox="0 0 18 20" class="shrink-0" aria-hidden="true">
          <g transform="translate({papel.x} {papel.y})"><rect x="0.5" y="0.5" width={papel.w} height={papel.h} fill="#FFF" stroke="currentColor" /></g>
        </svg>
      {/if}
      <span class="truncate text-[0.9375em]">{NOMBRE[m.id]}</span>
    </button>
  {/each}
</div>
