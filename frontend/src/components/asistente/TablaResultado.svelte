<script lang="ts">
  // Datos de un paso como tabla (dibujo AsistenteDatosFilas): los textos ya formateados por el backend, tal cual.
  import type { TablaDatos } from '../../lib/asistente'

  interface Props {
    tabla: TablaDatos
    etiqueta: string
  }
  let { tabla, etiqueta }: Props = $props()
  const plantilla = $derived(`grid-template-columns: ${tabla.columnas.map((c) => (c.derecha ? '8.75em' : 'minmax(0, 1fr)')).join(' ')}`)
</script>

<div role="table" aria-label={etiqueta} class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-white" data-testid="asistente-datos">
  <div role="row" class="grid gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em] text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase" style={plantilla}>
    {#each tabla.columnas as c (c.clave)}
      <span role="columnheader" class={c.derecha ? 'text-right' : 'text-left'}>{c.titulo}</span>
    {/each}
  </div>
  {#each tabla.filas as fila, i (i)}
    <div role="row" class="grid min-h-[3.25em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] last:border-b-0" style={plantilla} data-testid="asistente-datos-fila">
      {#each fila as celda, j (j)}
        <span role="cell" class="truncate tabular-nums {tabla.columnas[j]?.derecha ? 'text-right' : 'text-left'} {tabla.columnas[j]?.derecha && j === tabla.columnas.length - 1 ? 'font-bold' : ''}">{celda}</span>
      {/each}
    </div>
  {/each}
</div>
