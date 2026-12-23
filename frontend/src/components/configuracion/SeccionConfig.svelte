<script lang="ts">
  // Sección de Configuración (lienzo «desde cero», H-): región con nombre, la acción principal en el encabezado de la
  // pantalla (arriba a la derecha) y debajo los paneles. La acción se posiciona contra el envoltorio `relative` de
  // views/Configuracion, así sigue dentro de la región en el DOM: ningún antecesor intermedio puede ser `relative`.
  import type { Snippet } from 'svelte'

  interface Props {
    titulo: string
    /** Nombre accesible de la región (por defecto, el título). */
    region?: string
    /** Ya no se dibuja (las láminas no tienen «?»); queda para no romper a quien la pasa. */
    descripcion?: string
    accion?: Snippet
    /** Avisos arriba de los paneles. */
    avisos?: Snippet
    children: Snippet
    /** Disposición del cuerpo (por defecto, paneles uno abajo del otro). */
    claseCuerpo?: string
    testid?: string
  }
  let { titulo, region, accion, avisos, children, claseCuerpo = 'flex flex-col gap-3', testid }: Props = $props()
</script>

<section aria-label={region ?? titulo} data-testid={testid} class="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
  <h2 class="sr-only">{titulo}</h2>
  {#if accion}<div class="absolute -top-0.75 right-1 flex items-center gap-2">{@render accion()}</div>{/if}
  {#if avisos}{@render avisos()}{/if}
  <div class="min-h-0 flex-1 overflow-y-auto {claseCuerpo}">
    {@render children()}
  </div>
</section>
