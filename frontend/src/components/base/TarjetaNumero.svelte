<script lang="ts">
  // Tarjeta de número (I-Hoy): rótulo, un número grande y, si hace falta, un estado al lado o debajo y un botón.
  // `amarilla` es el importe que se dice en voz alta (uno por pantalla: total, lo que se cobra, precio de venta).
  import type { Snippet } from 'svelte'

  interface Props {
    rotulo: string
    valor: string
    amarilla?: boolean
    /** Tamaño del número: 26 (tarjetas), 32 (precio) o 44 (total). */
    tamano?: 'cifra' | 'precio' | 'total'
    /** Junto al número (un `Estado`). */
    children?: Snippet
    /** A la derecha de la tarjeta. */
    accion?: Snippet
    testid?: string
    class?: string
  }
  let { rotulo, valor, amarilla = false, tamano = 'cifra', children, accion, testid, class: clase = '' }: Props = $props()
  const TAMANO = { cifra: 'text-cifra tracking-[-0.02em]', precio: 'text-precio tracking-[-0.03em]', total: 'text-total tracking-[-0.03em]' }
</script>

<div
  class="flex min-w-0 flex-wrap items-start gap-2.5 {amarilla ? 'rounded-control bg-amarillo px-3 py-2 text-azul-oscuro' : 'rounded-bloque border border-linea bg-superficie px-3.5 py-2.25'} {clase}"
  data-testid={testid}
>
  <div class="flex-1">
    <div class="font-bold {amarilla ? 'text-minimo' : 'text-detalle text-tinta-suave'}">{rotulo}</div>
    <div class="flex flex-wrap items-baseline gap-x-2">
      <span class="font-black whitespace-nowrap {TAMANO[tamano]}">{valor}</span>
      {#if children}{@render children()}{/if}
    </div>
  </div>
  {#if accion}<div class="self-center">{@render accion()}</div>{/if}
</div>
