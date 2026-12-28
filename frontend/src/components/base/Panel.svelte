<script lang="ts">
  // Panel blanco con borde (sin sombra): cabecera opcional de 44 px con `h2` 16/800 y acciones, cuerpo y pie.
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'

  type Props = Omit<HTMLAttributes<HTMLElement>, 'class' | 'title'> & {
    titulo?: string
    /** Ficha de un cliente, un proveedor…: el título va del tamaño del de un producto. */
    ficha?: boolean
    /** Nombre accesible si no hay `titulo`. */
    etiqueta?: string
    acciones?: Snippet
    pie?: Snippet
    children: Snippet
    claseCuerpo?: string
    class?: string
    testid?: string
    elemento?: HTMLElement
  }
  let {
    titulo,
    ficha = false,
    etiqueta,
    acciones,
    pie,
    children,
    claseCuerpo = 'flex flex-col gap-2.5 p-3',
    class: clase = '',
    testid,
    elemento = $bindable(),
    ...resto
  }: Props = $props()
  const id = $props.id()
</script>

<section
  bind:this={elemento}
  {...resto}
  class="flex min-h-0 min-w-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie {clase}"
  aria-labelledby={titulo ? id : undefined}
  aria-label={titulo ? undefined : etiqueta}
  data-testid={testid}
>
  {#if titulo}
    <header class="flex h-11 shrink-0 items-center gap-2 border-b border-linea px-3">
      <h2 {id} class="m-0 min-w-0 truncate {ficha ? 'text-pantalla' : 'text-panel'} font-extrabold">{titulo}</h2>
      <span class="flex-1"></span>
      {#if acciones}{@render acciones()}{/if}
    </header>
  {/if}
  <div class="min-h-0 flex-1 {claseCuerpo}">{@render children()}</div>
  {#if pie}<footer class="flex shrink-0 items-center justify-end gap-2 border-t border-linea bg-fondo px-4 py-2.5">{@render pie()}</footer>{/if}
</section>
