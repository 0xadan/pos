<script lang="ts">
  // Pinta los elementos de un molde (dibujo.ts) dentro de un <svg>. Los moldes de 80 mm van sin marco, a
  // todo el ancho del papel. La letra es solo CartelSans o CartelSerif.
  import CodigoBarras from './CodigoBarras.svelte'
  import type { El } from './dibujo'

  interface Props {
    w: number
    h: number
    els: El[]
    /** Sombra de la hoja (A4), como el lienzo. */
    hoja?: boolean
    etiqueta?: string
    testid?: string
  }
  let { w, h, els, hoja = false, etiqueta = 'Cartel', testid }: Props = $props()
</script>

<svg
  width="{w}mm"
  height="{h}mm"
  viewBox="0 0 {w} {h}"
  role="img"
  aria-label={etiqueta}
  data-testid={testid}
  style="display: block; background: #FFFFFF;{hoja ? ' box-shadow: 0 1px 3px rgba(27,29,31,0.25), 0 8px 24px rgba(27,29,31,0.12);' : ''}"
>
    {#each els as e, i (i)}
      {#if e.k === 't'}
        <text
          x={e.x}
          y={e.y}
          font-family={e.fam}
          font-size={e.s}
          font-weight={e.peso}
          font-style={e.it ? 'italic' : undefined}
          text-anchor={e.a}
          fill={e.fill}
          textLength={e.fit}
          lengthAdjust={e.fit === undefined ? undefined : 'spacingAndGlyphs'}
          letter-spacing={e.ls}
          transform={e.tr}>{e.txt}</text
        >
      {:else if e.k === 'r'}
        <rect x={e.x} y={e.y} width={e.w} height={e.h} rx={e.r} fill={e.fill} stroke={e.stroke} stroke-width={e.sw} transform={e.tr} />
      {:else if e.k === 'l'}
        <line
          x1={e.x1}
          y1={e.y1}
          x2={e.x2}
          y2={e.y2}
          stroke={e.stroke}
          stroke-width={e.sw}
          stroke-dasharray={e.dash}
          stroke-linecap={e.round ? 'round' : undefined}
          transform={e.tr}
        />
      {:else if e.k === 'p'}
        <polygon points={e.puntos} fill={e.fill} transform={e.tr} />
      {:else if e.k === 'c'}
        <circle cx={e.cx} cy={e.cy} r={e.r} fill={e.fill} stroke={e.stroke} stroke-width={e.sw} transform={e.tr} />
      {:else}
        <CodigoBarras x={e.x} y={e.y} codigo={e.codigo} mod={e.mod} h={e.h} dig={e.dig} tr={e.tr} />
      {/if}
    {/each}
</svg>
