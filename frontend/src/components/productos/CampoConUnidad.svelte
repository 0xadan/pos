<script lang="ts">
  // Campo de gestión con «$» adelante o «%» atrás, fijos dentro del recuadro (T-DIS-06 carril A; relevamiento
  // 2.12, lienzo ProductoFicha). El recuadro es el de `.campo-gestion` (52 alto, 17 px) y toma el foco con el
  // borde azul y el halo del buscador. `grande`: texto de 22 px (Precio de venta del lienzo). `importe`: se ve con
  // separador de miles («3.300») mientras se escribe y `valor` guarda la entrada canónica («3300», «3300,5»):
  // los puntos son miles y la coma el decimal (lib/montoEntrada; relevamiento completo 76/77). `modal`: recuadro de
  // 56 y texto 20 de los modales (boceto CompraNuevoProducto); `derecha`: el número alineado a la derecha.
  import { importeVisible } from '../../lib/formProducto'
  import { entradaDesdeTexto } from '../../lib/montoEntrada'

  interface Props {
    id: string
    valor: string
    prefijo?: string
    sufijo?: string
    grande?: boolean
    importe?: boolean
    modal?: boolean
    derecha?: boolean
    campo?: HTMLInputElement
    inputmode?: 'decimal' | 'numeric'
    placeholder?: string
    maxlength?: number
  }
  let {
    id,
    valor = $bindable(),
    prefijo,
    sufijo,
    grande = false,
    importe = false,
    modal = false,
    derecha = false,
    campo = $bindable(),
    inputmode = 'decimal',
    placeholder,
    maxlength,
  }: Props = $props()

  function alEscribir(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    c.value = importeVisible(e)
    valor = e
  }
</script>

<div
  class="{modal ? 'campo-chico h-[2.8em]' : 'campo-gestion px-[0.9412em]'} buscador-gestion flex items-center {grande ? '[&>*]:text-[1.2941em]' : ''}"
>
  {#if prefijo}<span aria-hidden="true" class="num">{prefijo}</span>{/if}
  {#if importe}
    <input
      {id}
      bind:this={campo}
      value={importeVisible(valor)}
      oninput={alEscribir}
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent outline-none {modal ? 'px-[0.1em] py-0' : 'p-0'} {derecha ? 'text-right' : ''}"
      type="text"
      {inputmode}
      {placeholder}
      {maxlength}
      autocomplete="off"
    />
  {:else}
    <input
      {id}
      bind:this={campo}
      bind:value={valor}
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent outline-none {modal ? 'px-[0.1em] py-0' : 'p-0'} {derecha ? 'text-right' : ''}"
      type="text"
      {inputmode}
      {placeholder}
      {maxlength}
      autocomplete="off"
    />
  {/if}
  {#if sufijo}<span aria-hidden="true" class="num pl-[0.25em]">{sufijo}</span>{/if}
</div>
