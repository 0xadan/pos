<script lang="ts">
  // Buscador (S2): 36 px con lupa. Los atributos de `<input>` pasan tal cual.
  import type { HTMLInputAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value'> & {
    /** Nombre accesible; también es el texto de ejemplo si no se pasa `placeholder`. */
    etiqueta: string
    value?: string
    invalido?: boolean
    elemento?: HTMLInputElement
    class?: string
  }
  let { etiqueta, value = $bindable(''), invalido = false, elemento = $bindable(), class: clase = '', placeholder, ...resto }: Props = $props()
</script>

<label
  class="flex h-9 min-w-0 items-center gap-2 rounded-control border bg-superficie px-2.5 {invalido
    ? 'border-error shadow-[inset_0_0_0_1px_var(--color-error)]'
    : 'border-borde-control focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)]'} {clase}"
>
  <Icono nombre="buscar" class="text-tinta-suave" />
  <input
    bind:this={elemento}
    {...resto}
    {value}
    type="text"
    autocomplete="off"
    spellcheck="false"
    aria-label={etiqueta}
    aria-invalid={invalido ? 'true' : undefined}
    placeholder={placeholder ?? etiqueta}
    oninput={(ev) => {
      // Con `oninput` el valor lo maneja el que usa el campo (controlado); sin él, `bind:value`.
      if (resto.oninput) resto.oninput(ev)
      else value = ev.currentTarget.value
    }}
    class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-texto outline-none"
  />
</label>
