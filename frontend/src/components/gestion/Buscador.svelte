<script lang="ts">
  // Buscador de gestión (lienzo Productos, guía §3.5): 54 alto (52 + el borde), radio 12, borde fuerte, lupa de 20 px y texto 17.
  // Con foco: borde 2,5 px azul hacia adentro + halo. El input lleva el padding nativo de 2 px del lienzo. Inválido (boceto CompraCodigoInexistente): borde 2,5 px rojo + halo #F2C9C5,
  // también con foco. `campo` queda ligado para enfocarlo desde la pantalla.
  interface Props {
    valor: string
    /** Indicación dentro del campo (no es la etiqueta). */
    indicacion?: string
    /** Nombre accesible. */
    etiqueta?: string
    testid?: string
    /** Lo escrito no sirve (código inexistente): borde rojo y `aria-invalid`. */
    invalido?: boolean
    campo?: HTMLInputElement
    /** Variante de modal del lienzo (BoletaElegirProducto): 64 de alto, letra 22, lupa 22 (base 17). */
    grande?: boolean
    /** Buscador de un modal de la caja (T-DIS-23, boceto 07): 56 de alto, radio 10, letra 18 y lupa 20 (base 16). */
    modal?: boolean
    /** `text` en los modales (campo de texto común); `search` por defecto. */
    tipo?: 'search' | 'text'
    oninput?: (valor: string) => void
    onkeydown?: (ev: KeyboardEvent) => void
  }
  let { valor = $bindable(), indicacion = 'Nombre o código', etiqueta = 'Buscar', testid, invalido = false, grande = false, modal = false, tipo = 'search', campo = $bindable(), oninput, onkeydown }: Props = $props()
</script>

<label
  class="flex {modal ? 'h-[3.5em] shrink-0 rounded-[0.625em]' : `${grande ? 'h-[3.7647em]' : 'h-[3.375em]'} flex-1 rounded-[0.75em]`} min-w-0 items-center gap-[0.625em] border border-borde-fuerte bg-superficie px-[1em] buscador-gestion {invalido ? 'buscador-invalido' : ''}"
>
  <svg class="{modal ? 'size-[1.25em]' : grande ? 'size-[1.2941em]' : 'size-[1.25em]'} shrink-0 text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"
    ><circle cx="11" cy="11" r="7"></circle><path d="m20 20-3.5-3.5"></path></svg
  >
  <input
    bind:this={campo}
    bind:value={valor}
    aria-label={etiqueta}
    aria-invalid={invalido ? 'true' : undefined}
    placeholder={indicacion}
    data-testid={testid}
    type={tipo}
    autocomplete="off"
    class="sin-aro min-w-0 flex-1 border-0 bg-transparent px-[0.1176em] {modal ? 'text-[1.125em]' : grande ? 'text-[1.2941em]' : 'text-[1.0625em]'} outline-none [&::-webkit-search-cancel-button]:hidden"
    oninput={() => oninput?.(valor)}
    {onkeydown}
  />
</label>
