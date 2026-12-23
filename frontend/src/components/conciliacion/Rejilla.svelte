<script lang="ts">
  // Tabla chica de la conciliación (I-Conciliacion): encabezado azul de 26, renglones de 42 (36 por medio), columnas
  // con `grid-template-columns`. Las filas las pone quien la usa con `role="row"` y la clase `fila`.
  import type { Snippet } from 'svelte'

  interface Props {
    etiqueta: string
    /** Clases de la rejilla (columnas), las mismas para el encabezado y las filas. */
    columnas: string
    encabezados: readonly { texto: string; derecha?: boolean }[]
    vacia?: boolean
    vacio?: Snippet
    children: Snippet
    testid?: string
  }
  let { etiqueta, columnas, encabezados, vacia = false, vacio, children, testid }: Props = $props()
</script>

<div role="table" aria-label={etiqueta} data-testid={testid} class="shrink-0 overflow-x-auto rounded-control border border-linea text-control">
  <div role="row" class="grid h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white {columnas}">
    {#each encabezados as e, i (i)}
      <span role="columnheader" class="truncate {e.derecha ? 'text-right' : ''}">{e.texto}</span>
    {/each}
  </div>
  {#if vacia}
    <div class="p-3">{@render vacio?.()}</div>
  {:else}
    {@render children()}
  {/if}
</div>
