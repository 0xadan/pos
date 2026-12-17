<script lang="ts">
  // Una fila del ticket del visor (RF-52): cantidad, descripción con su detalle chico e importe. Letra a 1,5em
  // (la caja usa 17 px) para leer a 1 o 2 metros. Copia la fila de los dibujos Visor*.dc.html. T-PC5-05.
  import { formatearPantalla } from '../../lib/dinero'
  import { detalleFila, type VisorItem } from '../../lib/visor'

  let { item, ultimo, estirada }: { item: VisorItem; ultimo: boolean; estirada: boolean } = $props()
  const fila = $derived(detalleFila(item))
</script>

<div
  class="grid min-h-[3em] grid-cols-[2.25em_minmax(0,1fr)_8em] items-center gap-[0.75em] border-b border-superficie-2 py-[0.25em] pr-[1em] pl-[0.5em] text-[1.5em] {estirada ? 'flex-1' : ''} {ultimo ? 'bg-destacado font-bold' : ''}"
  data-testid="visor-fila"
  data-ultimo={ultimo}
>
  <span class="text-right font-bold tabular-nums">{fila.cantidad}</span>
  <div class="min-w-0">
    <div class="truncate">{item.descripcion}</div>
    {#if fila.detalle !== null}
      <div class="text-[0.75em] font-normal text-tinta-2 tabular-nums" data-testid="visor-detalle">{fila.detalle}</div>
    {/if}
  </div>
  <span class="text-right font-bold tabular-nums">{formatearPantalla(item.importeCentavos)}</span>
</div>
