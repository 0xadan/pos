<script lang="ts">
  // Buscador de gestión (lienzo Productos, guía §3.5): 52 alto, radio 12, borde fuerte, lupa de 20 px y texto 17.
  // Con foco: borde 2,5 px azul + halo. `campo` queda ligado para enfocarlo desde la pantalla.
  interface Props {
    valor: string
    /** Indicación dentro del campo (no es la etiqueta). */
    indicacion?: string
    /** Nombre accesible. */
    etiqueta?: string
    testid?: string
    campo?: HTMLInputElement
    oninput?: (valor: string) => void
    onkeydown?: (ev: KeyboardEvent) => void
  }
  let { valor = $bindable(), indicacion = 'Nombre o código', etiqueta = 'Buscar', testid, campo = $bindable(), oninput, onkeydown }: Props = $props()
</script>

<label
  class="flex h-[3.25em] min-w-0 flex-1 items-center gap-[0.625em] rounded-[0.75em] border border-borde-fuerte bg-superficie px-[1em] buscador-gestion"
>
  <svg class="size-[1.25em] shrink-0 text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"
    ><circle cx="11" cy="11" r="7"></circle><path d="m20 20-3.5-3.5"></path></svg
  >
  <input
    bind:this={campo}
    bind:value={valor}
    aria-label={etiqueta}
    placeholder={indicacion}
    data-testid={testid}
    type="search"
    autocomplete="off"
    class="sin-aro min-w-0 flex-1 border-0 bg-transparent text-[1.0625em] outline-none [&::-webkit-search-cancel-button]:hidden"
    oninput={() => oninput?.(valor)}
    {onkeydown}
  />
</label>
