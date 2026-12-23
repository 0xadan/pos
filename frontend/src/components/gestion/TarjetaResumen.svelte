<script lang="ts">
  // Tarjeta de resumen (guía §3.4; lienzo Clientes, Compras, ClienteFicha): relleno 14×18, radio 12, rótulo 14 y
  // cifra 28/800. Blanca con borde; ámbar si es deuda o pendiente; verde si es saldo a favor. Se ponen en una
  // grilla de 2 o 3 columnas con separación 12 (`grid grid-cols-3 gap-[0.75em]`).
  export type TonoResumen = 'neutro' | 'aviso' | 'exito'

  interface Props {
    rotulo: string
    cifra: string
    tono?: TonoResumen
    testid?: string
    /** Cifra de 26 (lienzo 00f4, resumen de Clientes); por defecto, 28. */
    chica?: boolean
    /** Línea chica debajo de la cifra. */
    detalle?: string
    /** Con enlace, la tarjeta entera se toca. */
    href?: string
  }
  let { rotulo, cifra, tono = 'neutro', testid, chica = false, detalle, href }: Props = $props()

  const CLASE: Record<TonoResumen, string> = {
    neutro: 'border border-borde bg-superficie text-tinta',
    aviso: 'bg-aviso-fondo text-aviso-texto',
    exito: 'bg-exito-fondo text-exito-texto',
  }
</script>

<svelte:element
  this={href ? 'a' : 'div'}
  {href}
  class="block rounded-[0.75em] px-[1.125em] py-[0.875em] leading-[normal] {CLASE[tono]} {href ? 'text-inherit no-underline hover:brightness-[0.98]' : ''}"
  data-testid={testid}
  data-tono={tono}
>
  <div class="text-[0.875em] opacity-85">{rotulo}</div>
  <div class="{chica ? 'text-[1.625em]' : 'text-[1.75em]'} font-extrabold tabular-nums">{cifra}</div>
  {#if detalle}<div class="text-[0.875em] tabular-nums opacity-85">{detalle}{#if href}<span aria-hidden="true">&nbsp;›</span>{/if}</div>{/if}
</svelte:element>
