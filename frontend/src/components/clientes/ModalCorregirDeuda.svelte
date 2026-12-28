<script lang="ts">
  // «Corregir la deuda inicial» (propuesta 0123, ADR 0120; RF-21, RN-01, RN-21): cuánto debía de verdad, el motivo y, si
  // hace falta, el PIN del Dueño. Antes de guardar dice cuánto cambia y cuánto va a deber. La clave de la solicitud vive
  // mientras los datos no cambien: repetir un envío sin respuesta no corrige dos veces. El lector se ignora (RN-15).
  import { tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import type { Cliente, ClienteClientesApi } from '../../lib/clientesApi'
  import { MAX_MOTIVO_CORRECCION, resumenCorreccionDeuda, validarCorreccionDeuda } from '../../lib/clientesVista'
  import { formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from '../pendientes/pinInline.svelte'

  interface Props {
    cliente: Cliente
    clientesApi: ClienteClientesApi
    /** Con el fiado apagado solo se corrige para abajo. */
    fiadoHabilitado: boolean
    /** Cuánto de la deuda inicial que figura ya se pagó. */
    pagadaCentavos: number
    /** La cuenta pudo cambiar: se vuelve a leer. */
    alReleer: () => Promise<void>
    alCorregir: (nuevaCentavos: number, yaRegistrado: boolean) => void
    alCerrar: () => void
  }
  let { cliente, clientesApi, fiadoHabilitado, pagadaCentavos, alReleer, alCorregir, alCerrar }: Props = $props()

  // Con estos la clave ya no sirve y hay que mirar la cuenta de nuevo.
  const CAMBIO_LA_CUENTA = new Set(['deuda_inicial_cambio', 'clave_repetida'])

  const audio = crearAudioWeb()
  const pin = crearPinInline()
  let monto = $state('')
  let motivo = $state('')
  let error = $state<{ campo: 'monto' | 'motivo' | 'general'; mensaje: string } | null>(null)
  let clave = crypto.randomUUID()
  /** Un envío quedó sin respuesta: pudo haberse guardado. */
  let incierto = false
  let campoMonto: HTMLInputElement | undefined = $state()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  const anterior = $derived(cliente.deudaInicialCentavos ?? 0)
  const nueva = $derived(parsearCentavos(sinComaFinal(monto)))
  const resumen = $derived(nueva === null || nueva === anterior ? null : resumenCorreccionDeuda(cliente, anterior, nueva, pagadaCentavos))

  const guarda = crearGuardaRafaga<{ monto: string; motivo: string }>({
    capturar: () => ({ monto, motivo }),
    aplicar: (p) => {
      monto = p.monto
      motivo = p.motivo
    },
    esDeRafaga,
  })

  const mostrar = (e: string): string => formatearEntrada(e).replace('$', '')

  /** Otros datos = otra solicitud. */
  function cambio(): void {
    clave = crypto.randomUUID()
    error = null
  }

  async function confirmar(): Promise<void> {
    if (pin.enviando) return
    const v = validarCorreccionDeuda(monto, motivo, anterior, fiadoHabilitado)
    if (!v.ok) {
      audio.error()
      error = { campo: v.campo, mensaje: v.error }
      ;(v.campo === 'monto' ? campoMonto : campoMotivo)?.focus()
      return
    }
    error = null
    let yaRegistrado = false
    const r = await pin.enviar(async (p) => {
      const c = await clientesApi.corregirDeudaInicial(cliente.id, { anteriorCentavos: anterior, nuevaCentavos: v.nuevaCentavos, motivo: v.motivo, claveSolicitud: clave, pin: p })
      yaRegistrado = c.yaRegistrado === true
    })
    if (r === null) {
      if (pin.error) audio.error()
      await tick()
      campoPin?.focus()
      return
    }
    if (r.hecho) {
      alCorregir(v.nuevaCentavos, yaRegistrado)
      return
    }
    audio.error()
    error = { campo: 'general', mensaje: mensajeError(r.error) }
    const codigo = r.error instanceof ErrorApi ? r.error.codigo : ''
    if (codigo === 'sin_conexion') incierto = true
    if (CAMBIO_LA_CUENTA.has(codigo)) {
      clave = crypto.randomUUID()
      pin.pin = ''
      await alReleer()
    }
  }

  function cerrar(): void {
    if (incierto) void alReleer()
    alCerrar()
  }
</script>

<Ventana
  titulo="Corregir la deuda inicial"
  tituloSufijo={cliente.nombre}
  onCerrar={cerrar}
  cerrarDeshabilitado={pin.enviando}
  ariaCerrar="Volver a la cuenta"
  testid="modal-corregir-deuda"
  onkeydown={(ev) => {
    guarda.alTeclear(ev)
    if (ev.key === 'Enter' && ev.target instanceof HTMLInputElement && !ev.defaultPrevented && !esDeRafaga(ev)) {
      ev.preventDefault()
      void confirmar()
    }
  }}
>
  <p class="m-0 text-control" data-testid="deuda-que-figura">
    {#if anterior > 0}Hoy figura: <b>{formatearPantalla(anterior)}</b>{:else}Hoy no figura ninguna.{/if}
  </p>
  <Campo
    rotulo="Deuda inicial correcta"
    unidad="$"
    inputmode="decimal"
    importe
    value={mostrar(monto)}
    bind:elemento={campoMonto}
    readonly={pin.enviando}
    error={error?.campo === 'monto' ? error.mensaje : null}
    oninput={(ev) => {
      const c = ev.currentTarget as HTMLInputElement
      const e = entradaDesdeTexto(c.value)
      if (!guarda.restaurarSi(ev, (p) => e === p.monto)) {
        monto = e
        cambio()
      }
      c.value = mostrar(monto)
    }}
  />
  <Campo
    rotulo="Motivo"
    maxlength={MAX_MOTIVO_CORRECCION}
    value={motivo}
    bind:elemento={campoMotivo}
    readonly={pin.enviando}
    error={error?.campo === 'motivo' ? error.mensaje : null}
    oninput={(ev) => {
      const v = (ev.currentTarget as HTMLInputElement).value
      if (guarda.restaurarSi(ev, (p) => v === p.motivo)) return
      motivo = v
      cambio()
    }}
  />
  {#if resumen}
    <p class="m-0 text-control font-bold" role="status" data-testid="resultado-correccion">{resumen.texto}</p>
    {#if resumen.aviso}
      <Aviso tipo="atencion" titulo={resumen.aviso.titulo} texto={resumen.aviso.texto} testid="aviso-a-favor" />
    {/if}
  {/if}
  {#if error?.campo === 'general'}
    <Aviso tipo="error" titulo={error.mensaje} rol="alert" />
  {/if}
  {#if !pin.oculto}
    <PinEnVentana bind:value={pin.pin} bind:elemento={campoPin} error={pin.error} disabled={pin.enviando || pin.bloqueado} />
  {/if}
  {#snippet pie()}
    <Boton disabled={pin.enviando} onclick={cerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" data-testid="corregir-deuda-confirmar" disabled={pin.enviando || pin.bloqueado} onclick={() => void confirmar()}>{pin.enviando ? 'Guardando…' : 'Corregir'}</Boton>
  {/snippet}
</Ventana>
