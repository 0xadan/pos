<script lang="ts">
  // El sorteo del Dueño, por estado (RF-100, RN-32, RN-21; láminas P-Sorteo-*): conteos, cupones, costo y ganador, y
  // las ventanas de suspender, reanudar, elegir, elegir otro y retirar. Elegir el ganador pide siempre el PIN.
  import { onDestroy, onMount } from 'svelte'
  import type { ClienteSorteosApi, FichaSorteo } from '../../lib/sorteosApi'
  import {
    dialogoElegir,
    dialogoElegirOtro,
    dialogoReanudar,
    dialogoRetirar,
    dialogoSuspender,
    pidePinSorteo,
    respuestaPerdida,
    resultadoDialogo,
  } from '../../lib/sorteosDialogos'
  import { accionesDetalle, estadoDeSorteo, textoSuspension } from '../../lib/sorteosVista'
  import { hoyAR } from '../../lib/fechaAR'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import CostoSorteo from './CostoSorteo.svelte'
  import CuponesSorteo from './CuponesSorteo.svelte'
  import DialogoSorteo from './DialogoSorteo.svelte'
  import PanelGanador from './PanelGanador.svelte'
  import TarjetasConteo from './TarjetasConteo.svelte'

  interface Props {
    cliente: ClienteSorteosApi
    ficha: FichaSorteo
    /** Vuelve a leer el sorteo. */
    onCambio: () => Promise<void>
    onEditar: () => void
  }
  let { cliente, ficha, onCambio, onEditar }: Props = $props()

  let hoy = $state(hoyAR())
  let gratis = $state<{ hoy: number; tope: number } | null>(null)
  let lectura = 0

  const acciones = $derived(accionesDetalle(ficha, hoy))
  const suspension = $derived(textoSuspension(ficha))

  /** El contador del día llega con el sorteo en marcha. */
  async function leerGratis(): Promise<void> {
    const mia = ++lectura
    try {
      const m = await cliente.enMarcha()
      if (mia === lectura) gratis = { hoy: m.gratisHoy, tope: m.gratisTope }
    } catch {
      if (mia === lectura) gratis = null
    }
  }

  async function releer(): Promise<void> {
    hoy = hoyAR()
    await onCambio()
    if (acciones.cuponGratis) await leerGratis()
  }

  onMount(() => {
    if (acciones.cuponGratis) void leerGratis()
  })
  onDestroy(() => {
    lectura++
  })

  // --- Ventanas ---
  type Accion = 'suspender' | 'reanudar' | 'elegir' | 'elegirOtro' | 'retirar'

  let ventana = $state<Accion | null>(null)
  let enVuelo = $state(false)
  let errorPin = $state<{ mensaje: string; bloqueado?: boolean } | null>(null)
  let errorVentana = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let pinPedido = $state(false)
  /** Una por ventana abierta: el reintento de un pedido sin respuesta no elige ni entrega dos veces. */
  let clave = ''

  const dialogo = $derived.by(() => {
    if (ventana === null) return null
    if (ventana === 'suspender') return dialogoSuspender(ficha)
    if (ventana === 'reanudar') return dialogoReanudar(ficha, hoy)
    if (ventana === 'elegir') return dialogoElegir(ficha)
    return ventana === 'elegirOtro' ? dialogoElegirOtro(ficha, hoy) : dialogoRetirar(ficha)
  })
  const pedirPin = $derived(ventana !== null && (pinPedido || pidePinSorteo(ventana, { directo: pinDirecto(operador.operador) })))

  function abrir(a: Accion): void {
    hoy = hoyAR()
    clave = crypto.randomUUID()
    errorPin = null
    errorVentana = null
    aviso = null
    pinPedido = false
    ventana = a
  }

  function cerrar(): void {
    ventana = null
  }

  function pedido(a: Accion, pin: string, motivo: string): Promise<unknown> {
    if (a === 'suspender') return cliente.suspender(ficha.id, { motivo, pin })
    if (a === 'reanudar') return cliente.reanudar(ficha.id, { pin })
    if (a === 'retirar') return cliente.retirar(ficha.id, { claveSolicitud: clave, resultadoId: ficha.resultado?.id ?? 0 })
    return cliente.elegirGanador(ficha.id, { claveSolicitud: clave, pin, reemplazaA: a === 'elegirOtro' ? ficha.resultado?.id : undefined })
  }

  async function confirmar(pin: string, motivo: string): Promise<void> {
    const a = ventana
    if (a === null || enVuelo) return
    enVuelo = true
    errorPin = null
    errorVentana = null
    try {
      await pedido(a, pin, motivo)
      if (pin !== '') operador.alPinAceptado()
      cerrar()
      await releer()
    } catch (e) {
      const r = resultadoDialogo(e)
      if (r.tipo === 'pin') {
        errorPin = r
        if (!pedirPin) {
          pinPedido = true
          void operador.alPinRequerido()
        }
      } else if (r.tipo === 'cerrar') {
        // Ya había ganador: se cierra y se lo muestra.
        cerrar()
        aviso = r.mensaje
        await releer()
      } else {
        errorVentana = r.mensaje
        if (!respuestaPerdida(e)) await releer()
      }
    } finally {
      enVuelo = false
    }
  }
</script>

<TarjetasConteo conteos={ficha} />

{#if aviso !== null}<Aviso tipo="error" titulo={aviso} rol="alert" class="shrink-0" onCerrar={() => (aviso = null)} />{/if}

<div class="grid shrink-0 grid-cols-1 gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:flex-1 min-[68.75rem]:shrink min-[68.75rem]:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)]">
  <CuponesSorteo
    {cliente}
    sorteoId={ficha.id}
    nombre={ficha.nombre}
    rol="DUENO"
    tope={ficha.tope ?? 0}
    estado={estadoDeSorteo(ficha.situacion)}
    gratis={acciones.cuponGratis ? gratis : null}
    hayGanador={ficha.resultado !== null}
    onEditar={acciones.editar ? onEditar : undefined}
    onCambio={() => void releer()}
    pie={acciones.suspender || acciones.reanudar !== null ? pie : undefined}
  />
  <div class="flex flex-col gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:overflow-y-auto">
    <CostoSorteo costoCentavos={ficha.costoCentavos} margenPb={ficha.margenPb} ventasDeMasCentavos={ficha.ventasDeMasCentavos} />
    <PanelGanador {ficha} {acciones} {hoy} onElegir={() => abrir('elegir')} onRetirar={() => abrir('retirar')} onElegirOtro={() => abrir('elegirOtro')} />
  </div>
</div>

{#snippet pie()}
  {#if acciones.suspender}
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">Suspenderlo deja de entregar números. Se puede reanudar.</span>
    <Boton variante="peligro" data-testid="sorteo-suspender" onclick={() => abrir('suspender')}>Suspender el sorteo</Boton>
  {:else if acciones.reanudar !== null}
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">
      {#if suspension !== null}<b>{suspension.titulo}</b> {suspension.motivo}{/if}
    </span>
    {#if acciones.reanudar.nota !== null}<span class="text-detalle text-tinta-suave">{acciones.reanudar.nota}</span>{/if}
    <Boton disabled={!acciones.reanudar.habilitado} data-testid="sorteo-reanudar" onclick={() => abrir('reanudar')}>Reanudar el sorteo</Boton>
  {/if}
{/snippet}

{#if dialogo !== null}
  <DialogoSorteo
    {dialogo}
    {pedirPin}
    conMotivo={ventana === 'suspender'}
    icono={ventana === 'suspender' || ventana === 'reanudar' ? undefined : 'listo'}
    error={errorVentana}
    {errorPin}
    ocupado={enVuelo}
    onConfirmar={(pin, motivo) => void confirmar(pin, motivo)}
    onCerrar={cerrar}
  />
{/if}
