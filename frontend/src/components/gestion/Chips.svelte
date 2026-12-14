<script lang="ts" generics="T extends string">
  // Chips de filtro de gestión (guía §3.2; lienzo Productos): 48 alto, padding 0 16, radio 999, 15/600,
  // separación 8; el elegido con borde 2 px azul, fondo selección y texto info. A diferencia de marco/Pildoras
  // (modales de la caja), se llega con Tab: en gestión no hay lector que proteger.
  interface Props {
    opciones: readonly { id: T; texto: string }[]
    elegido: T | null
    onElegir: (id: T) => void
    /** Nombre accesible del grupo. */
    etiqueta: string
    testid?: string
    deshabilitado?: boolean
    /** Ancho mínimo de 72 (bocetos ConfigImpresora/ConfigImpresion: chips de un número). */
    anchoMinimo?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, deshabilitado = false, anchoMinimo = false }: Props = $props()

  const CLASE_ELEGIDO = 'border-2 border-foco bg-seleccion text-info-texto'
  const CLASE_LIBRE = 'border border-borde bg-superficie text-tinta hover:bg-fondo'
</script>

<div class="flex flex-wrap gap-[0.5em]" role="radiogroup" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="radio"
      aria-checked={o.id === elegido}
      disabled={deshabilitado}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="h-[3.2em] {anchoMinimo ? 'min-w-[4.8em]' : 'min-w-[3em]'} rounded-full px-[1.0667em] text-[0.9375em] leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms] disabled:opacity-60 {o.id === elegido
        ? CLASE_ELEGIDO
        : CLASE_LIBRE}"
      onclick={() => onElegir(o.id)}>{o.texto}</button
    >
  {/each}
</div>
