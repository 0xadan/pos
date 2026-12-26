<script lang="ts">
  // Sí o no (S2): checkbox nativo de 16 px. Texto por `children` o `texto`; sin texto visible, `etiqueta` es obligatoria.
  import type { Snippet } from 'svelte'
  import type { HTMLInputAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'

  type Props = Omit<HTMLInputAttributes, 'class' | 'checked' | 'onchange'> & {
    checked?: boolean
    indeterminate?: boolean
    texto?: string
    etiqueta?: string
    class?: string
    onchange?: (marcada: boolean) => void
    children?: Snippet
  }
  let { checked = $bindable(false), indeterminate = false, texto, etiqueta, class: clase = '', onchange, children, disabled = false, ...resto }: Props = $props()
</script>

<label class="inline-flex min-w-0 cursor-pointer items-center gap-2 text-control has-disabled:cursor-default has-disabled:opacity-45 {clase}">
  <span class="relative flex size-4 shrink-0">
    <input
      {...resto}
      type="checkbox"
      {disabled}
      {checked}
      {indeterminate}
      aria-label={etiqueta}
      onchange={(ev) => {
        checked = ev.currentTarget.checked
        onchange?.(checked)
      }}
      class="peer m-0 size-4 cursor-pointer appearance-none rounded-[0.1875rem] border-[1.5px] border-borde-control bg-superficie checked:border-azul checked:bg-azul indeterminate:border-azul indeterminate:bg-azul"
    />
    <span class="pointer-events-none absolute inset-0 hidden items-center justify-center text-white peer-checked:flex peer-indeterminate:hidden"><Icono nombre="listo" tamano={12} grosor={3} /></span>
    <span class="pointer-events-none absolute inset-0 hidden items-center justify-center text-white peer-indeterminate:flex"><Icono nombre="menos" tamano={12} grosor={3} /></span>
  </span>
  {#if children}<span class="min-w-0">{@render children()}</span>{:else if texto}<span class="min-w-0">{texto}</span>{/if}
</label>
