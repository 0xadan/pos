<script lang="ts">
  // El QR de un enlace como SVG: módulos tinta sobre blanco con el margen de la norma (4 módulos).
  import { matrizQR } from '../../lib/qr'

  let { texto, etiqueta, class: clase = '' }: { texto: string; etiqueta: string; class?: string } = $props()

  const matriz = $derived(matrizQR(texto))
  const lado = $derived(matriz.length + 8)
  const trazo = $derived(matriz.map((fila, y) => fila.map((negro, x) => (negro ? `M${x + 4} ${y + 4}h1v1h-1z` : '')).join('')).join(''))
</script>

<svg viewBox="0 0 {lado} {lado}" shape-rendering="crispEdges" role="img" aria-label={etiqueta} class="rounded-ventana bg-white text-tinta {clase}">
  <path d={trazo} fill="currentColor" />
</svg>
