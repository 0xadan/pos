<script lang="ts">
  // Campo de código de la caja (S2 «Campos especiales», C-Venta): 40 px, borde azul de 2 px siempre. Lo que pase en
  // el input lo maneja el que lo usa (teclado/ y el lector no cambian): los atributos de `<input>` pasan tal cual.
  import type { Snippet } from 'svelte'
  import type { HTMLInputAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value'> & {
    etiqueta?: string
    value?: string
    elemento?: HTMLInputElement
    /** Antes del input (la insignia «3 ×» del multiplicador). */
    prefijo?: Snippet
    class?: string
    testidCaja?: string
  }
  let {
    etiqueta = 'Código',
    value = $bindable(''),
    elemento = $bindable(),
    prefijo,
    class: clase = '',
    testidCaja,
    placeholder = 'Escaneá o escribí un código',
    ...resto
  }: Props = $props()
</script>

<label class="flex h-10 min-w-0 items-center gap-2 rounded-control border-2 border-azul bg-superficie px-2.5 {clase}" data-testid={testidCaja}>
  <Icono nombre="codigo" tamano={18} class="text-azul" />
  {#if prefijo}{@render prefijo()}{/if}
  <input
    bind:this={elemento}
    {...resto}
    {value}
    {placeholder}
    type="text"
    autocomplete="off"
    spellcheck="false"
    aria-label={etiqueta}
    oninput={(ev) => {
      // Con `oninput` el valor lo maneja el que usa el campo (controlado); sin él, `bind:value`.
      if (resto.oninput) resto.oninput(ev)
      else value = ev.currentTarget.value
    }}
    class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-panel font-semibold outline-none"
  />
</label>
