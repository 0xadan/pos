<script lang="ts">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/Panel para los cuerpos que viven en una pantalla de gestión
  // (informes, mermas, asistente) y usan las mismas props que MarcoModal.
  import type { Snippet } from 'svelte'
  import Panel from '../base/Panel.svelte'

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
  let { children, titulo, pie, dialogo = $bindable(), claseCuerpo = 'flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]', testid, onkeydown, cabeceraExtra }: Props = $props()
  let elemento: HTMLElement | undefined = $state()
  $effect(() => {
    dialogo = elemento as HTMLDivElement | undefined
  })
</script>

<Panel
  bind:elemento
  {testid}
  etiqueta={titulo}
  {pie}
  {onkeydown}
  tabindex={-1}
  class="min-h-[30em] flex-1 leading-[normal] outline-none"
  claseCuerpo="g-pagina overflow-y-auto {claseCuerpo}"
>
  {#if cabeceraExtra}
    <div class="flex shrink-0 justify-end">{@render cabeceraExtra()}</div>
  {/if}
  {@render children()}
</Panel>
