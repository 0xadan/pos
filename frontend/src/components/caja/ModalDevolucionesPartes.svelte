<script lang="ts">
  // Las devoluciones que quedaron sin resolver al salir de un cobro mixto, con el cobro ya cerrado (T-NUE-17, ADR 0094):
  // reintentar la de Mercado Pago o marcar la que se le dio al cliente. Nunca se reintenta sola.
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import { sinResolver, type crearClienteDevolucionPartes, type DevolucionParte } from '../../lib/devolucionPartes'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
  import DevolucionesPartes from '../cobro/DevolucionesPartes.svelte'

  interface Props {
    cliente: ReturnType<typeof crearClienteDevolucionPartes>
    lista: DevolucionParte[]
    onCambio: (lista: DevolucionParte[]) => void
    onCerrar: () => void
  }
  const { cliente, lista, onCambio, onCerrar }: Props = $props()

  const audio = crearAudioWeb()
  let enviando = $state(false)
  let error = $state<string | null>(null)

  async function operar(op: (id: number) => Promise<DevolucionParte>, id: number): Promise<void> {
    if (enviando) return
    enviando = true
    error = null
    try {
      const d = await op(id)
      if (d.estado === 'PENDIENTE') {
        audio.error()
        error = 'No pudimos confirmar la devolución. Reintentá.'
      }
      const nueva = sinResolver(lista.map((x) => (x.id === d.id ? d : x)))
      onCambio(nueva)
      if (nueva.length === 0) onCerrar()
    } catch (e) {
      audio.error()
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enviando = false
    }
  }

  async function noSalio(id: number, pin: string): Promise<string | null> {
    if (enviando) return null
    enviando = true
    error = null
    try {
      const d = await cliente.noSalio(id, pin)
      const nueva = sinResolver(lista.map((x) => (x.id === d.id ? d : x)))
      onCambio(nueva)
      if (nueva.length === 0) onCerrar()
      return null
    } catch (e) {
      audio.error()
      return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enviando = false
    }
  }
</script>

<Ventana titulo="Falta devolver plata" {onCerrar} tamano="max-w-150" testid="ventana-devoluciones">
  <p class="m-0 text-control">Lo de abajo todavía no le volvió al cliente.</p>
  <DevolucionesPartes {lista} {enviando} onReintentar={(id) => void operar(cliente.reintentar, id)} onHecha={(id) => void operar(cliente.hecha, id)} onNoSalio={noSalio} />
  {#if error}<Aviso tipo="error" rol="alert" titulo={error} />{/if}
  {#snippet pie()}
    <Boton sinFoco onclick={onCerrar}>Volver a la caja</Boton>
  {/snippet}
</Ventana>
