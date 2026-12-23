<script lang="ts" generics="T extends string | number | null">
  // Lista para elegir (S2): un `<select>` nativo (mouse, teclado y lector de pantalla andan solos) con el recuadro del
  // sistema. Opciones por `opciones` o como `<option>` en `children`.
  import type { Snippet } from 'svelte'
  import type { HTMLSelectAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'

  type Props = Omit<HTMLSelectAttributes, 'class' | 'value' | 'children' | 'onchange'> & {
    rotulo?: string
    /** Nombre accesible cuando no hay `rotulo`. */
    etiqueta?: string
    value: T
    opciones?: readonly { id: T; nombre: string; deshabilitado?: boolean }[]
    error?: string | null
    class?: string
    onchange?: (valor: T) => void
    children?: Snippet
  }

  const propio = $props.id()
  let { rotulo, etiqueta, value = $bindable(), opciones, error = null, class: clase = '', onchange, children, id = propio, disabled = false, ...resto }: Props = $props()
</script>

<div class="flex min-w-0 flex-col gap-0.75 {clase}">
  {#if rotulo}<label for={id} class="truncate text-minimo font-semibold text-tinta-suave">{rotulo}</label>{/if}
  <span class="relative flex min-w-0">
    <select
      {...resto}
      {id}
      {disabled}
      bind:value
      aria-label={rotulo ? undefined : etiqueta}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={error ? `${id}-error` : undefined}
      onchange={() => onchange?.(value)}
      class="h-8.5 w-full min-w-0 cursor-pointer appearance-none truncate rounded-control border pr-7.5 pl-2.5 text-texto font-medium disabled:cursor-default disabled:bg-fondo disabled:text-tinta-suave {error
        ? 'border-error bg-superficie shadow-[inset_0_0_0_1px_var(--color-error)]'
        : 'border-borde-control bg-superficie'}"
    >
      {#if opciones}
        {#each opciones as o (o.id)}<option value={o.id} disabled={o.deshabilitado}>{o.nombre}</option>{/each}
      {:else}
        {@render children?.()}
      {/if}
    </select>
    <Icono nombre="abajo" tamano={15} class="pointer-events-none absolute top-1/2 right-2 -translate-y-1/2 text-tinta-suave" />
  </span>
  {#if error}
    <span id="{id}-error" role="alert" class="flex items-center gap-1 text-minimo font-semibold text-error"><Icono nombre="atencion" tamano={13} />{error}</span>
  {/if}
</div>
