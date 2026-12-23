<script lang="ts">
  // Sección de Configuración (lienzo Configuracion, guía §2.1 y §9): fila con el `h2` 20/700 (el nombre del menú)
  // y la primaria de la sección a la derecha («Guardar · PIN», «+ Conectar cuenta»), descripción de 15 tinta-2 y,
  // debajo, las tarjetas (separación 12). Solo se desplaza el contenido de la sección.
  import type { Snippet } from 'svelte'
  import BotonAyuda from './BotonAyuda.svelte'

  interface Props {
    titulo: string
    descripcion?: string
    accion?: Snippet
    children: Snippet
    testid?: string
  }
  let { titulo, descripcion, accion, children, testid }: Props = $props()
  const idTitulo = `seccion-config-${Math.random().toString(36).slice(2, 8)}`
</script>

<section aria-labelledby={idTitulo} data-testid={testid} class="flex min-h-0 min-w-0 flex-1 flex-col gap-[0.75em] leading-[normal]">
  <div class="g-cabecera relative flex min-h-[3em] shrink-0 items-center justify-between gap-[0.75em]">
    <div class="flex min-w-0 items-center gap-[0.5em]"><h2 id={idTitulo} class="m-0 text-[1.25em] font-bold">{titulo}</h2>{#if descripcion}<BotonAyuda texto={descripcion} id="seccion" />{/if}</div>
    {#if accion}<div class="flex shrink-0 items-center gap-[0.75em]">{@render accion()}</div>{/if}
  </div>
  <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto">
    {@render children()}
  </div>
</section>
