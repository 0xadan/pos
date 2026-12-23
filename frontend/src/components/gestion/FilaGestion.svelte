<script lang="ts">
  // Fila de TablaGestion (guía §3.4): grilla con las mismas `columnas` que la tabla, 57 alto mínimo (56 + la línea), relleno 0×18,
  // separación 16, 16 px, línea inferior superficie-2. Cada celda es un `<span role="cell" class="celda-gestion">`
  // (con `text-right` para importes). Elegida: fondo selección + barra izquierda de 4 px azul. Con `onElegir`
  // la fila entera se toca (y se llega con Tab y Enter); los botones de fila (`.boton-fila`) van en la última celda.
  import type { Snippet } from 'svelte'

  interface Props {
    columnas: string
    children: Snippet
    elegida?: boolean
    resaltada?: boolean
    onElegir?: () => void
    testid?: string
    etiqueta?: string
    /** Atributos `data-*` de la fila (por ejemplo `{ 'data-id': '3' }`). */
    datos?: Record<string, string>
    /** Medidas de ComisionesTarjeta: 53 de alto mínimo (52 + la línea), relleno 0×14, separación 12. */
    compacta?: boolean
    /** Medidas propias de la lista de ofertas del Dueño (lienzo OfertasSeleccion): 65 de alto mínimo, relleno 0 18 0 8, separación 12 y solo el tinte al elegir (sin barra). */
    ajustada?: boolean
    /** Filas de las listas de Productos y de Grupos de precio (T-DIS-23, bocetos 10 y 10b): 63 de alto mínimo. */
    alta?: boolean
  }
  let { columnas, children, elegida = false, resaltada = false, onElegir, testid, etiqueta, datos, compacta = false, ajustada = false, alta = false }: Props = $props()

  function alTeclear(ev: KeyboardEvent): void {
    if (onElegir && (ev.key === 'Enter' || ev.key === ' ') && ev.target === ev.currentTarget) {
      ev.preventDefault()
      onElegir()
    }
  }
</script>

<div
  role="row"
  aria-selected={onElegir ? elegida : undefined}
  aria-label={etiqueta}
  tabindex={onElegir ? 0 : undefined}
  data-testid={testid}
  {...datos}
  class="g-fila grid {columnas} {ajustada ? 'min-h-[4.0625em] gap-[0.75em] pl-[0.5em] pr-[1.125em]' : alta ? 'min-h-[3.9375em] gap-[1em] px-[1.125em]' : compacta ? 'min-h-[3.3125em] gap-[0.75em] px-[0.875em]' : 'min-h-[3.5625em] gap-[1em] px-[1.125em]'} items-center border-b border-superficie-2 text-[1em] transition-colors duration-[120ms] {elegida
    ? ajustada
      ? 'bg-seleccion'
      : 'bg-seleccion shadow-[inset_0.25em_0_0_var(--color-foco)]'
    : resaltada
      ? 'bg-destacado'
      : onElegir
        ? 'cursor-pointer hover:bg-suave'
        : ''}"
  onclick={onElegir}
  onkeydown={alTeclear}
>
  {@render children()}
</div>
