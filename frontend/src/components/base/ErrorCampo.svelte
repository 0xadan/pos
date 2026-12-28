<script lang="ts">
  // Error bajo un campo (F-119): borde del campo aparte, acá el ícono de atención y la frase que dice cómo arreglarlo.
  // La usa `Campo` y los lugares que arman su campo a mano. Los atributos (id, data-*) pasan tal cual.
  import type { Snippet } from 'svelte'
  import type { HTMLAttributes } from 'svelte/elements'
  import Icono from './Icono.svelte'

  type Props = HTMLAttributes<HTMLElement> & {
    como?: 'p' | 'span'
    /** 13,5 px en lugar de 12 (ventanas de PIN y de Configuración). */
    detalle?: boolean
    icono?: number
    class?: string
    children: Snippet
  }
  let { como = 'span', detalle = false, icono = 13, class: clase = '', children, ...resto }: Props = $props()
</script>

<svelte:element this={como} role="alert" {...resto} class="flex items-center gap-1 font-semibold text-error {detalle ? 'text-detalle' : 'text-minimo'} {como === 'p' ? 'm-0' : ''} {clase}">
  <Icono nombre="atencion" tamano={icono} />{@render children()}
</svelte:element>
