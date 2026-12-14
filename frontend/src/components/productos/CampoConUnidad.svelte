<script lang="ts">
  // Campo de gestión con «$» adelante o «%» atrás, fijos dentro del recuadro (T-DIS-06 carril A; relevamiento
  // 2.12, lienzo ProductoFicha): el valor se sigue escribiendo igual («3300», «35»). El recuadro es el de
  // `.campo-gestion` (52 alto, 17 px) y toma el foco con el borde azul y el halo del buscador. `grande`: texto
  // de 22 px (Precio de venta del lienzo).
  interface Props {
    id: string
    valor: string
    prefijo?: string
    sufijo?: string
    grande?: boolean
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
    campo = $bindable(),
    inputmode = 'decimal',
    placeholder,
    maxlength,
  }: Props = $props()
</script>

<div class="campo-gestion buscador-gestion flex items-center {grande ? '[&>*]:text-[1.2941em]' : ''}">
  {#if prefijo}<span aria-hidden="true" class="num">{prefijo}</span>{/if}
  <input
    {id}
    bind:this={campo}
    bind:value={valor}
    class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 outline-none"
    type="text"
    {inputmode}
    {placeholder}
    {maxlength}
    autocomplete="off"
  />
  {#if sufijo}<span aria-hidden="true" class="num pl-[0.25em]">{sufijo}</span>{/if}
</div>
