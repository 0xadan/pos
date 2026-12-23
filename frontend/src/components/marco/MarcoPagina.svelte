<script lang="ts">
  // Marco de página para los cuerpos que viven en una pantalla de Gestión (T-DIS-09, propuestas 0053 y 0056): mismas
  // props que MarcoModal (los informes, mermas y el asistente eligen uno u otro con `enPagina`), pero sin velo, sin
  // cabecera con ✕ y sin rol de diálogo: es una tarjeta que llena el contenido de la pantalla. El título lo pone la
  // pantalla (Informes, Asistente). Solo presentación.
  import type { Snippet } from 'svelte'

  interface Props {
    children: Snippet
    pie?: Snippet
    dialogo?: HTMLDivElement
    claseCuerpo?: string
    testid?: string
    onkeydown?: (ev: KeyboardEvent) => void
    cabeceraExtra?: Snippet
    // Props del modal que acá no se usan (para que el que llama pase las mismas).
    titulo?: string
    onCerrar?: () => void
    tamano?: string
    idTitulo?: string
    alinearPie?: 'fin' | 'libre'
    interlineadoNormal?: boolean
    cerrarDeshabilitado?: boolean
    ariaCerrar?: string
    testidCerrar?: string
    capa?: 'normal' | 'encima'
    onfocusin?: (ev: FocusEvent) => void
    onfocusout?: (ev: FocusEvent) => void
  }
  let { children, titulo, pie, dialogo = $bindable(), claseCuerpo = 'flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]', testid, onkeydown, cabeceraExtra, alinearPie = 'fin' }: Props = $props()
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
  bind:this={dialogo}
  data-testid={testid}
  tabindex="-1"
  {onkeydown}
  role="region"
  aria-label={titulo}
  class="flex min-h-[30em] min-w-0 flex-1 flex-col overflow-hidden rounded-[1em] border border-borde bg-white leading-[normal] outline-none"
>
  {#if cabeceraExtra}
    <div class="flex shrink-0 justify-end border-b border-superficie-2 px-[1.5em] py-[0.5em]">{@render cabeceraExtra()}</div>
  {/if}
  <div class="g-pagina min-h-0 flex-1 overflow-y-auto {claseCuerpo}">
    {@render children()}
  </div>
  {#if pie}
    <footer class="flex shrink-0 items-center {alinearPie === 'fin' ? 'justify-end' : ''} gap-[0.75em] border-t border-superficie-2 bg-suave px-[1.5em] py-[1em]">
      {@render pie()}
    </footer>
  {/if}
</div>
