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
  }
  let { rotulo, cifra, tono = 'neutro', testid }: Props = $props()

  const CLASE: Record<TonoResumen, string> = {
    neutro: 'border border-borde bg-superficie text-tinta',
    aviso: 'bg-aviso-fondo text-aviso-texto',
    exito: 'bg-exito-fondo text-exito-texto',
  }
</script>

<div class="rounded-[0.75em] px-[1.125em] py-[0.875em] leading-[normal] {CLASE[tono]}" data-testid={testid} data-tono={tono}>
  <div class="text-[0.875em] opacity-85">{rotulo}</div>
  <div class="text-[1.75em] font-extrabold tabular-nums">{cifra}</div>
</div>
