<script lang="ts">
  // Pie de los estados del cobro de cuenta (T-PC6-15): «Reintentar» (con « · PIN» si hace falta), «Revisando…» apagado,
  // «Ver cuenta» y, en el hecho, «Enviar el saldo por WhatsApp» y «Listo». No roban el foco (RN-15). Solo presentación.
  import type { ResultadoCobroCC } from '../../lib/clientesApi'
  import type { EstadoPanelCC } from '../../lib/cobroCuentaPendiente'
  import { urlWhatsAppPago } from '../../lib/whatsapp'
  import Boton from '../base/Boton.svelte'

  interface Props {
    estado: EstadoPanelCC
    conPin?: boolean
    resultado?: ResultadoCobroCC | null
    onReintentar: () => void
    onVerCuenta: () => void
    onCerrar: () => void
    /** T-NUE-43: imprime de nuevo el comprobante del cobro. */
    onReimprimir?: () => void
    imprimiendo?: boolean
    /** El comprobante ya salió: el botón lo repite en vez de sacar el primero. */
    impreso?: boolean
  }
  const { estado, conPin = false, resultado = null, onReintentar, onVerCuenta, onCerrar, onReimprimir, imprimiendo = false, impreso = false }: Props = $props()

  const urlWa = $derived(
    resultado === null
      ? null
      : urlWhatsAppPago(resultado.cliente.telefono, resultado.cliente.nombre, resultado.pago.montoCentavos, resultado.saldoActualCentavos),
  )
</script>

{#if estado === 'registrado' || estado === 'yaRegistrado'}
  {#if onReimprimir}
    <Boton class="h-12!" icono="impresora" sinFoco disabled={imprimiendo} data-testid="cobro-cc-reimprimir" onclick={onReimprimir}>{impreso ? 'Reimprimir' : 'Imprimir el comprobante'}</Boton>
  {/if}
  {#if urlWa !== null}
    <Boton class="h-12!" href={urlWa} target="_blank" sinFoco data-testid="cobro-cc-whatsapp">Enviar el saldo por WhatsApp</Boton>
  {/if}
{/if}
<span class="flex-1"></span>
{#if estado === 'incierto'}
  <Boton variante="principal" tamano="grande" icono={conPin ? 'candado' : undefined} sinFoco data-testid="cobro-cc-reintentar" aria-label={conPin ? 'Reintentar · PIN' : undefined} onclick={onReintentar}>Reintentar</Boton>
{:else if estado === 'revisando'}
  <Boton variante="principal" tamano="grande" sinFoco disabled data-testid="cobro-cc-revisando">Revisando…</Boton>
{:else if estado === 'otrosDatos'}
  <Boton variante="principal" tamano="grande" sinFoco data-testid="cobro-cc-ver-cuenta" onclick={onVerCuenta}>Ver cuenta</Boton>
{:else}
  <Boton variante="principal" tamano="grande" sinFoco data-testid="cobro-cc-cerrar" onclick={onCerrar}>Listo</Boton>
{/if}
