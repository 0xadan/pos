<script lang="ts">
  // Datos de un paso como tabla: los textos ya formateados por el backend, tal cual.
  import type { TablaDatos } from '../../lib/asistente'

  interface Props {
    tabla: TablaDatos
    etiqueta: string
  }
  let { tabla, etiqueta }: Props = $props()
</script>

<!-- Una tabla larga se recorre adentro, para que la respuesta no quede lejos. -->
<div class="max-h-60 shrink-0 overflow-auto rounded-control border border-linea bg-superficie" data-testid="asistente-datos">
  <table class="w-full border-collapse text-control" aria-label={etiqueta}>
    <thead class="sobre-azul sticky top-0 bg-azul text-minimo text-white">
      <tr class="h-6.5">
        {#each tabla.columnas as c (c.clave)}
          <th scope="col" class="px-3 font-bold {c.derecha ? 'text-right' : 'text-left'}">{c.titulo}</th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each tabla.filas as fila, i (i)}
        <tr class="h-8.5 border-b border-linea-renglon last:border-b-0" data-testid="asistente-datos-fila">
          {#each fila as celda, j (j)}
            <td class="px-3 {tabla.columnas[j]?.derecha ? 'text-right' : ''}">{celda}</td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>
