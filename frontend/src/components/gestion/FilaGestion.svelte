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
    /** Atributos `data-*` extra de la fila (`{ 'data-tipo': 'rechazado' }`), para las pruebas. */
    datos?: Record<string, string>
  }
  let { columnas, children, elegida = false, resaltada = false, onElegir, testid, etiqueta, datos }: Props = $props()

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
  class="grid {columnas} min-h-[3.5625em] items-center gap-[1em] border-b border-superficie-2 px-[1.125em] text-[1em] transition-colors duration-[120ms] {elegida
    ? 'bg-seleccion shadow-[inset_0.25em_0_0_var(--color-foco)]'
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
