<script lang="ts">
  // Franja amarilla de una espera de cobro (láminas K-Espera-* y 0131-2): qué se cobra, en qué cuenta y cuánto. La usan la
  // espera de una venta y la de una deuda.
  interface Props {
    banda: string
    /** Líneas a la izquierda del importe (cuenta, o ticket y recargo). */
    detalle?: string[]
    /** Lo que se cobra, ya formateado, y su testid. */
    monto: string
    idMonto: string
  }
  const { banda, detalle = [], monto, idMonto }: Props = $props()
</script>

<div class="flex shrink-0 flex-wrap items-center gap-x-3 rounded-bloque bg-amarillo px-4 py-2 text-azul-oscuro">
  <span class="text-control font-bold">{banda}</span>
  <span class="flex-1"></span>
  <span class="text-right text-detalle leading-[1.35] font-semibold">
    {#each detalle as linea, i (i)}<span class="block">{linea}</span>{/each}
  </span>
  <span class="text-n40 leading-[1.1] font-black tracking-[-0.03em] whitespace-nowrap tabular-nums" data-testid="cobro-total">
    <span data-testid={idMonto}>{monto}</span>
  </span>
</div>
