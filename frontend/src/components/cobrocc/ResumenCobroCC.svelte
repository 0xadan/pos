<script lang="ts">
  // Resumen del cobro de cuenta registrado (RF-21, RF-44). El lienzo no lo dibuja: se conserva con su estilo
  // (verde «✓», montos alineados, WhatsApp). Solo presentación.
  import type { ResultadoCobroCC } from '../../lib/clientesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { urlWhatsAppPago } from '../../lib/whatsapp'

  let { resultado, nombreMedio }: { resultado: ResultadoCobroCC; nombreMedio: string } = $props()

  const urlWa = $derived(
    urlWhatsAppPago(
      resultado.cliente.telefono,
      resultado.cliente.nombre,
      resultado.pago.montoCentavos,
      resultado.saldoActualCentavos,
    ),
  )
</script>

<div class="flex w-full flex-col gap-[1em] rounded-[0.75em] border border-exito-borde bg-exito-fondo p-[1.5em]" data-testid="cobro-cc-resultado">
  <p class="flex items-center gap-[0.5em] text-[1.375em] font-extrabold text-exito-texto">
    <svg class="h-[1.1em] w-[1.1em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12l5 5L20 7" /></svg>
    Cobro registrado
  </p>
  <dl class="grid grid-cols-2 gap-y-[0.5em] text-[1.0625em]">
    <dt class="text-tinta-2">Cliente</dt>
    <dd class="text-right font-semibold text-tinta">{resultado.cliente.nombre}</dd>
    <dt class="text-tinta-2">Monto cobrado</dt>
    <dd class="text-right font-bold tabular-nums text-tinta">{formatearPantalla(resultado.pago.montoCentavos)}</dd>
{#if resultado.pago.medio === 'EFECTIVO'}
    <dt class="text-tinta-2">Efectivo recibido</dt>
    <dd class="text-right font-medium tabular-nums text-tinta">{formatearPantalla(resultado.efectivoRecibidoCentavos)}</dd>
    <dt class="text-tinta-2">Vuelto</dt>
    <dd class="text-right font-bold tabular-nums text-tinta">{formatearPantalla(resultado.pago.vueltoCentavos)}</dd>
{:else}
    <dt class="text-tinta-2">Medio</dt>
    <dd class="text-right font-medium text-tinta">{nombreMedio}</dd>
{/if}
    <dt class="text-tinta-2">Nuevo saldo</dt>
    <dd class="text-right text-[1.25em] font-extrabold tabular-nums text-tinta">{formatearPantalla(resultado.saldoActualCentavos)}</dd>
  </dl>
  {#if urlWa !== null}
    <a
      href={urlWa}
      target="_blank"
      rel="noopener noreferrer"
      tabindex="-1"
      class="inline-flex h-[3em] items-center self-start rounded-[0.625em] bg-cobrar px-[1.25em] text-[1.0625em] font-semibold text-white hover:bg-cobrar-oscuro"
    >
      Enviar comprobante por WhatsApp
    </a>
  {:else}
    <p class="text-[0.9375em] text-tinta-2">Cliente sin teléfono válido para WhatsApp.</p>
  {/if}
</div>
