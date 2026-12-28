<script lang="ts">
  // El precio de venta, en todos lados igual: recuadro todo amarillo, sin otro borde adentro. Mientras se escribe se marca
  // el contorno del recuadro (en azul, o en rojo si no se entiende). Sin `children` dibuja el campo con el «$» (los atributos de `<input>` pasan tal cual; con `oninput` lo maneja
  // quien lo usa, sin él `bind:value`). Con `children` va otro control (`CampoConUnidad diseno="precio"`) o el importe solo.
  import type { Snippet } from 'svelte'
  import type { HTMLInputAttributes } from 'svelte/elements'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value' | 'children'> & {
    rotulo: string
    value?: string
    /** A la derecha del rótulo («Cambió hace 7 días»). */
    nota?: string
    invalido?: boolean
    class?: string
    elemento?: HTMLInputElement
    children?: Snippet
  }
  const propio = $props.id()
  let {
    rotulo,
    value = $bindable(''),
    nota = '',
    invalido = false,
    class: clase = '',
    elemento = $bindable(),
    children,
    id = propio,
    autocomplete = 'off',
    ...resto
  }: Props = $props()
</script>

<div
  class="flex min-w-0 flex-col gap-1 rounded-bloque bg-amarillo px-3 py-2 text-azul-oscuro focus-within:shadow-[inset_0_0_0_2px_var(--color-azul)] has-[[aria-invalid=true]]:shadow-[inset_0_0_0_2px_var(--color-error)] {clase}"
  data-testid="recuadro-precio"
>
  <div class="flex flex-wrap items-baseline justify-between gap-x-2 text-detalle font-bold">
    <label for={id}>{rotulo}</label>
    {#if nota !== ''}<span>{nota}</span>{/if}
  </div>
  {#if children}
    {@render children()}
  {:else}
    <div class="flex min-w-0 items-baseline text-precio leading-none font-black tracking-[-0.02em]">
      <span aria-hidden="true" class="num">$</span>
      <input
        bind:this={elemento}
        {...resto}
        {id}
        {value}
        {autocomplete}
        type="text"
        aria-invalid={invalido ? 'true' : undefined}
        oninput={(ev) => {
          if (resto.oninput) resto.oninput(ev)
          else value = ev.currentTarget.value
        }}
        class="sin-aro num w-full min-w-0 flex-1 border-0 bg-transparent p-0 outline-none"
      />
    </div>
  {/if}
</div>
