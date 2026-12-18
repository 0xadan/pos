<script lang="ts" generics="T extends string">
  // Pestañas de la conciliación (dibujos Almacén Conciliacion*): segmentado de cinco opciones con el ancho según el
  // texto (decisión 9). Mismas clases que marco/Segmentado, que no se toca. A diferencia de las de los modales de
  // la caja, se llega con Tab (en gestión no hay lector que proteger).
  interface Props {
    opciones: readonly { id: T; nombre: string }[]
    elegido: T
    onElegir: (id: T) => void
    etiqueta: string
    testid?: string
    /** Todas del mismo ancho (Control: dos mitades). */
    iguales?: boolean
  }
  let { opciones, elegido, onElegir, etiqueta, testid, iguales = false }: Props = $props()

  const CLASE_ELEGIDA = 'bg-white font-bold text-tinta shadow-[0_1px_2px_rgb(27_29_31/0.15)]'
  const CLASE_LIBRE = 'bg-transparent font-semibold text-tinta-suave hover:bg-white/60'
</script>

<div class="flex shrink-0 rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="tablist" aria-label={etiqueta} data-testid={testid}>
  {#each opciones as o (o.id)}
    <button
      type="button"
      role="tab"
      aria-selected={o.id === elegido}
      data-testid={testid ? `${testid}-${o.id}` : undefined}
      class="h-[2.8235em] {iguales ? 'flex-1' : 'flex-auto'} rounded-[0.5294em] px-[0.9412em] text-[1.0625em] whitespace-nowrap tabular-nums {o.id === elegido ? CLASE_ELEGIDA : CLASE_LIBRE}"
      onclick={() => onElegir(o.id)}>{o.nombre}</button
    >
  {/each}
</div>
