<script lang="ts">
  // «¿Cómo la pagaste?» al cargar una compra (RF-65, RF-43; decisión del Dueño, 2026-12-20): «Ya la pagué» o «Queda
  // a pagar», con la fecha en que vence. Solo «Queda a pagar» anota el pago en la Agenda (lo hace el backend, en la
  // misma operación que la compra). Misma pieza en la compra a mano y en la revisión de la boleta leída.
  import type { PagoBorrador } from '../../lib/compra'

  interface Props {
    pago: PagoBorrador
    /** Día de hoy (AAAA-MM-DD): no se puede vencer antes. */
    hoy: string
    idBase?: string
  }
  let { pago = $bindable(), hoy, idBase = 'compra' }: Props = $props()

  const SEGMENTO = 'h-[2.5em] rounded-[0.5em] px-[0.875em] text-[0.9375em] font-semibold whitespace-nowrap'
  const debe = $derived(pago.estado === 'PENDIENTE')
</script>

<div class="flex flex-wrap items-center gap-x-[0.875em] gap-y-[0.5em] leading-[normal]" data-testid="pago-compra" data-estado={pago.estado}>
  <span class="font-bold" id="{idBase}-pago-rotulo">Pago</span>
  <div class="flex rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="group" aria-labelledby="{idBase}-pago-rotulo">
    <button type="button" data-testid="pago-compra-pagada" aria-pressed={!debe} class="{SEGMENTO} {debe ? 'text-tinta-2 hover:text-tinta' : 'bg-white text-tinta shadow-sm'}" onclick={() => (pago.estado = 'PAGADA')}>
      Ya la pagué
    </button>
    <button type="button" data-testid="pago-compra-pendiente" aria-pressed={debe} class="{SEGMENTO} {debe ? 'bg-white text-tinta shadow-sm' : 'text-tinta-2 hover:text-tinta'}" onclick={() => (pago.estado = 'PENDIENTE')}>
      Queda a pagar
    </button>
  </div>
  {#if debe}
    <label class="flex items-center gap-[0.5em]">
      <span class="text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Vence</span>
      <input class="campo-gestion !h-[2.5em] w-[11em]" type="date" min={hoy} bind:value={pago.vence} data-testid="pago-compra-vence" />
    </label>
    <span class="text-[0.9375em] text-tinta-2">Se anota en la Agenda de pagos.</span>
  {/if}
</div>
