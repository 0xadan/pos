<script lang="ts">
  // «Facturar de nuevo» una venta cuya Factura C se anuló con Nota de Crédito (RF-38, ADR 0109, RN-21). No mueve plata:
  // pide el PIN del Dueño y el backend decide cuánto (lo anulado que ningún pago volvió a facturar).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { numeroVentaCorto } from '../../lib/ventasLista'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'

  let {
    ventaId,
    numeroTicket,
    onListo,
    onVolver,
  }: {
    ventaId: number
    numeroTicket: number
    onListo: (montoCentavos: number) => void
    onVolver: () => void
  } = $props()

  const audio = crearAudioWeb()
  let pin = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let campo: HTMLInputElement | undefined = $state()

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (pin.length < 4) {
      audio.error()
      error = 'Ingresá el PIN del Dueño.'
      campo?.focus()
      return
    }
    enviando = true
    error = null
    try {
      const r = await api.pedir<{ monto_centavos: number }>('POST', `/api/ventas/${ventaId}/factura-de-nuevo`, { pin })
      onListo(r.monto_centavos)
    } catch (e) {
      pin = ''
      audio.error()
      error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
      campo?.focus()
    } finally {
      enviando = false
    }
  }

  onMount(() => campo?.focus())
</script>

<Ventana
  titulo="Facturar de nuevo"
  tituloSufijo={`Venta ${numeroVentaCorto(numeroTicket)}`}
  onCerrar={onVolver}
  cerrarDeshabilitado={enviando}
  testid="ventana-factura-de-nuevo"
  ariaCerrar="Volver a Ventas"
>
  <p class="m-0 text-control">La factura de esta venta se anuló. Sale otra Factura C por lo anulado. No mueve plata.</p>
  <PinEnVentana bind:value={pin} bind:elemento={campo} {error} disabled={enviando} />
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onVolver}>Volver</Boton>
    <Boton variante="principal" sinFoco data-testid="factura-de-nuevo-confirmar" disabled={enviando} onclick={() => void confirmar()}>{enviando ? 'Enviando…' : 'Facturar de nuevo'}</Boton>
  {/snippet}
</Ventana>
