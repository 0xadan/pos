<script lang="ts">
  // Columna de medios durante una espera (T-DIS-05, tanda 5): la misma lista del cobro, como el lienzo, con
  // el medio que se está cobrando marcado (aria-current) y todos deshabilitados: el medio no se cambia
  // mientras Mercado Pago tiene la orden (se sale con Cancelar o Elegir otro medio). Solo presentación.
  type Medio = 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado'
  interface Props {
    medio: Medio
    /** Cobro mixto: lo que falta cobrar después de este pago, ya formateado; vacío = no es mixto. */
    resto?: string
  }
  const { medio, resto = '' }: Props = $props()

  const MEDIOS: { id: Medio; nombre: string }[] = [
    { id: 'efectivo', nombre: 'Efectivo' },
    { id: 'transferencia', nombre: 'Transferencia' },
    { id: 'qr', nombre: 'QR' },
    { id: 'tarjeta', nombre: 'Tarjeta' },
    { id: 'fiado', nombre: 'Fiado' },
  ]
</script>

<div class="flex w-[16.25em] shrink-0 flex-col gap-[0.5em]" data-testid="espera-medios">
  <span class="text-[0.8125em] leading-[normal] font-bold uppercase tracking-[0.05em] text-tinta-2">Medio de pago</span>
  {#each MEDIOS as m (m.id)}
    {@const elegido = m.id === medio}
    <button
      type="button"
      tabindex="-1"
      disabled
      aria-current={elegido ? 'true' : undefined}
      data-testid="espera-medio-{m.id}"
      class="flex h-[3.2941em] shrink-0 cursor-default items-center rounded-[0.7059em] border px-[0.8235em] text-left text-[1.0625em] font-semibold {elegido
        ? 'border-marca bg-marca text-white'
        : 'border-borde bg-white text-tinta'}"
    >
      {m.nombre}
    </button>
  {/each}
  <div class="flex-1"></div>
  {#if resto}
    <div class="flex justify-between rounded-[0.75em] bg-fondo px-[0.875em] py-[0.75em] text-[1.125em] font-extrabold tabular-nums text-tinta">
      <span>Falta después</span><span data-testid="espera-resto">{resto}</span>
    </div>
  {:else}
    <button
      type="button"
      tabindex="-1"
      disabled
      class="h-[3.2em] shrink-0 cursor-default rounded-[0.6667em] border border-dashed border-borde-fuerte bg-white text-[0.9375em] font-semibold text-tinta-suave"
    >
      + Pagar una parte con otro medio
    </button>
  {/if}
</div>
