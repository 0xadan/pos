<script lang="ts">
  // «Importe a cobrar» de un medio digital con un solo medio (lienzo «Todas las pantallas y flujos», CobroQR,
  // CobroTransferencia, CobroTarjetaPoint): el monto en un recuadro de 52 px y, al lado, «Pagar solo una parte».
  // Solo presentación.
  import type { Snippet } from 'svelte'

  interface Props {
    monto: string
    /** «Pagar solo una parte» (CobroSumar); sin otros medios no va. */
    sumar?: Snippet
  }
  const { monto, sumar }: Props = $props()
</script>

<div class="flex shrink-0 flex-col gap-[0.875em]">
  <span class="text-[0.8125em] leading-[normal] font-bold uppercase tracking-[0.05em] text-tinta-2">Importe a cobrar</span>
  <div class="flex h-[3.25em] items-center gap-[0.625em] rounded-[0.75em] border border-borde bg-white pr-[0.375em] pl-[1em]">
    <span class="text-[1.625em] font-extrabold tracking-[-0.01em] tabular-nums text-tinta" data-testid="cobro-importe">{monto}</span>
    {@render sumar?.()}
  </div>
</div>
