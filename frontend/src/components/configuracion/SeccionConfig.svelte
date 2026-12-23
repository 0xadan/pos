<script lang="ts">
  // Sección de Configuración del carril C (lienzo Configuracion; bocetos Config*): igual que
  // gestion/SeccionConfiguracion (h2 20/700 con la acción a la derecha, descripción de 15, tarjetas con separación 12
  // y solo se desplaza el contenido), pero con el nombre accesible de la región aparte del título: las pruebas y las
  // ayudas de e2e buscan la región por su nombre de antes («Datos del comercio», «Atajos», «CUITs»).
  import type { Snippet } from 'svelte'
  import BotonAyuda from '../gestion/BotonAyuda.svelte'

  interface Props {
    titulo: string
    /** Nombre accesible de la región (por defecto, el título). */
    region?: string
    descripcion?: string
    accion?: Snippet
    /** Avisos entre la descripción y las tarjetas (no se desplazan). */
    avisos?: Snippet
    children: Snippet
    testid?: string
  }
  let { titulo, region, descripcion, accion, avisos, children, testid }: Props = $props()
</script>

<section aria-label={region ?? titulo} data-testid={testid} class="flex min-h-0 min-w-0 flex-1 flex-col gap-[0.75em] leading-[normal]">
  <div class="relative flex min-h-[3em] shrink-0 items-center justify-between gap-[0.75em]">
    <div class="flex min-w-0 items-center gap-[0.5em]"><h2 class="m-0 text-[1.25em] font-bold">{titulo}</h2>{#if descripcion}<BotonAyuda texto={descripcion} id="seccion" />{/if}</div>
    {#if accion}<div class="flex shrink-0 items-center gap-[0.75em]">{@render accion()}</div>{/if}
  </div>
  {#if avisos}{@render avisos()}{/if}
  <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto [&_.campo-gestion]:!h-[2.8235em]">
    {@render children()}
  </div>
</section>
