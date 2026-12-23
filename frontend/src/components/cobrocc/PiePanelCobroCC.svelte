<script lang="ts">
  // Pie de los paneles del cobro de cuenta (T-PC6-15): «Reintentar» (con « · PIN» si hace falta), «Revisando…»
  // apagado, «Ver cuenta» y, en el hecho, «Enviar comprobante por WhatsApp» secundario y «Cerrar» primario.
  // Los botones no roban el foco (tabindex -1, RN-15). Solo presentación.
  import Candado from '../configuracion/Candado.svelte'
  import type { ResultadoCobroCC } from '../../lib/clientesApi'
  import { urlWhatsAppPago } from '../../lib/whatsapp'
  import type { EstadoPanelCC } from '../../lib/cobroCuentaPendiente'

  interface Props {
    estado: EstadoPanelCC
    conPin?: boolean
    resultado?: ResultadoCobroCC | null
    onReintentar: () => void
    onVerCuenta: () => void
    onCerrar: () => void
  }
  const { estado, conPin = false, resultado = null, onReintentar, onVerCuenta, onCerrar }: Props = $props()

  const urlWa = $derived(
    resultado === null
      ? null
      : urlWhatsAppPago(resultado.cliente.telefono, resultado.cliente.nombre, resultado.pago.montoCentavos, resultado.saldoActualCentavos),
  )
  const PRIMARIO =
    'h-[3.75em] min-w-[11em] rounded-[0.75em] bg-marca px-[1.3em] text-[1.25em] font-bold text-white enabled:hover:bg-marca-oscuro disabled:bg-superficie-2 disabled:text-tinta-3'
  const SECUNDARIO = 'inline-flex h-[3.5294em] items-center rounded-[0.75em] border border-borde bg-white px-[1.2941em] text-[1.0625em] font-semibold text-tinta hover:bg-fondo'
</script>

<div class="flex-1"></div>
{#if estado === 'incierto'}
  <button type="button" class={PRIMARIO} tabindex="-1" data-testid="cobro-cc-reintentar" aria-label={conPin ? 'Reintentar · PIN' : undefined} onmousedown={(ev) => ev.preventDefault()} onclick={onReintentar}>
    {#if conPin}<Candado />{/if}Reintentar
  </button>
{:else if estado === 'revisando'}
  <button type="button" class={PRIMARIO} tabindex="-1" disabled data-testid="cobro-cc-revisando">Revisando…</button>
{:else if estado === 'otrosDatos'}
  <button type="button" class={PRIMARIO} tabindex="-1" data-testid="cobro-cc-ver-cuenta" onmousedown={(ev) => ev.preventDefault()} onclick={onVerCuenta}>Ver cuenta</button>
{:else}
  {#if urlWa !== null}
    <a href={urlWa} target="_blank" rel="noopener noreferrer" tabindex="-1" class={SECUNDARIO} data-testid="cobro-cc-whatsapp">Enviar comprobante por WhatsApp</a>
  {/if}
  <button type="button" class={PRIMARIO} tabindex="-1" data-testid="cobro-cc-cerrar" onmousedown={(ev) => ev.preventDefault()} onclick={onCerrar}>Cerrar</button>
{/if}
