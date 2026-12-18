<script lang="ts">
  // Barras EAN de los carteles (RF-16). Se dibuja dentro del <svg> de un molde: junta los módulos negros
  // contiguos en un solo rectángulo. Código inválido: no dibuja nada.
  import { modulosEan } from '../../../lib/cartelesEan'

  interface Props {
    x: number
    y: number
    codigo: string
    mod?: number
    h?: number
    dig?: number
    tr?: string
  }
  let { x, y, codigo, mod = 0.25, h = 9, dig = 2.1, tr }: Props = $props()

  const bits = $derived(modulosEan(codigo))
  const corridas = $derived.by(() => {
    const salida: { i: number; n: number }[] = []
    if (bits === null) return salida
    let i = 0
    while (i < bits.length) {
      if (bits[i] === '1') {
        let n = 1
        while (bits[i + n] === '1') n++
        salida.push({ i, n })
        i += n
      } else i++
    }
    return salida
  })
  const ancho = $derived((bits?.length ?? 0) * mod)
</script>

{#if bits !== null}
  <g transform={tr}>
    {#each corridas as c (c.i)}
      <rect x={Math.round((x + c.i * mod) * 1000) / 1000} {y} width={Math.round(c.n * mod * 1000) / 1000} height={h} fill="#000" />
    {/each}
    <text
      x={Math.round((x + ancho / 2) * 100) / 100}
      y={Math.round((y + h + dig * 1.05) * 100) / 100}
      font-family="CartelSans"
      font-size={dig}
      font-weight="400"
      text-anchor="middle"
      fill="#000"
      letter-spacing="0.25">{codigo}</text
    >
  </g>
{/if}
