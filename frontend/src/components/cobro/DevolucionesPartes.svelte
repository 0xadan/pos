<script lang="ts">
  // Lo que quedó sin devolver al salir de un cobro mixto (ADR 0094, RN-21): por Mercado Pago sin respuesta se
  // reintenta; lo que hay que dar a mano se marca cuando se le dio al cliente. Nunca se reintenta solo. Si en Mercado
  // Pago se ve que no salió, el Dueño la pasa a «a mano» con su PIN.
  import { tick } from 'svelte'
  import type { DevolucionParte } from '../../lib/devolucionPartes'
  import { formatearPantalla } from '../../lib/dinero'
  import { etiquetaMedio } from '../../lib/resumenMixto'
  import type { MedioPago } from '../../lib/cobro'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'

  interface Props {
    lista: DevolucionParte[]
    enviando: boolean
    onReintentar: (id: number) => void
    onHecha: (id: number) => void
    /** Devuelve el mensaje de error, o null si quedó resuelto. */
    onNoSalio: (id: number, pin: string) => Promise<string | null>
  }
  const { lista, enviando, onReintentar, onHecha, onNoSalio }: Props = $props()

  let confirmando = $state<number | null>(null)
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let errorPin = $state<string | null>(null)
  let campo: HTMLInputElement | undefined = $state()

  async function abrir(id: number): Promise<void> {
    confirmando = id
    pin = ''
    errorPin = null
    await tick()
    campo?.focus()
  }

  async function confirmar(id: number): Promise<void> {
    if (enviando) return
    if (!sinPin && pin.length < 4) {
      errorPin = 'Ingresá el PIN del Dueño.'
      return
    }
    errorPin = await onNoSalio(id, pin)
    pin = ''
    if (errorPin === null) confirmando = null
    else campo?.focus()
  }
</script>

<div class="flex flex-col gap-2" data-testid="devoluciones-tramo">
  {#each lista as d (d.id)}
    <Aviso tipo="atencion" testid="devolucion-tramo">
      <b>
        {d.estado === 'PENDIENTE'
          ? `No pudimos confirmar la devolución de ${formatearPantalla(d.montoCentavos)}.`
          : `Devolvele ${formatearPantalla(d.montoCentavos)} en mano o por transferencia.`}
      </b>
      <span class="text-tinta-suave">{etiquetaMedio(d.medio as MedioPago)} · {d.cuentaNombre} · venta {d.ventaNumeroTicket}</span>
      {#snippet acciones()}
        {#if d.estado === 'PENDIENTE'}
          <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => onReintentar(d.id)}>Reintentar</Boton>
          {#if confirmando !== d.id}
            <Boton tamano="chico" sinFoco disabled={enviando} data-testid="no-salio" onclick={() => void abrir(d.id)}>Confirmé en Mercado Pago que no salió</Boton>
          {/if}
        {:else}
          <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => onHecha(d.id)}>Ya se la devolví</Boton>
        {/if}
      {/snippet}
    </Aviso>
    {#if confirmando === d.id && d.estado === 'PENDIENTE'}
      <div class="flex shrink-0 flex-col gap-1.5" data-testid="no-salio-pin">
        <PinEnVentana
          texto="Queda para devolver a mano. Pide el PIN del Dueño."
          bind:value={pin}
          bind:elemento={campo}
          error={errorPin}
          disabled={enviando}
          onkeydown={(ev) => {
            if (ev.key !== 'Enter') return
            ev.preventDefault()
            ev.stopPropagation()
            void confirmar(d.id)
          }}
        />
        <div class="flex justify-end gap-2">
          <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => (confirmando = null)}>Volver</Boton>
          <Boton tamano="chico" variante="principal" sinFoco disabled={enviando} data-testid="no-salio-confirmar" onclick={() => void confirmar(d.id)}>No salió</Boton>
        </div>
      </div>
    {/if}
  {/each}
</div>
