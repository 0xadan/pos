<script lang="ts">
  // Retiro (R) e ingreso (Alt+I) de efectivo (láminas Z-Retiro y Z-Ingreso; RF-20, RF-69, RN-22, CP-15, @PC-1 HU-18).
  // Modo MODAL (el lector se ignora; una ráfaga que llegó al campo se deshace, RN-15). Enter registra (teclado/caja.ts),
  // Esc / Alt+V / ✕ cierran. Motivo sin preelegido; el ingreso lo exige. El detalle del retiro viaja en el concepto.
  // Cuánto hay en el cajón lo ve solo el Dueño verificado (EfectivoCajon). El backend valida, abre el cajón e imprime.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type MovimientoCaja } from '../lib/cajaApi'
  import { ErrorNoGuardado } from '../lib/cobroCuentaPendiente'
  import { parsearCentavos } from '../lib/dinero'
  import { conceptoMovimiento, motivosDe, type MotivoMovimiento, type TipoMovimiento } from '../lib/modalesDinero'
  import { enviarMovimiento, ErrorMovimientoIncierto, movimientoPendiente, textoIncierto, textoYaRegistrado } from '../lib/movimientoPendiente'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../lib/montoEntrada'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { api } from '../stores/sesion.svelte'
  import { esDeRafaga } from '../teclado/lectorDom'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Circulos from './base/Circulos.svelte'
  import EfectivoCajon from './cierre/EfectivoCajon.svelte'
  import Ventana from './base/Ventana.svelte'

  let {
    tipoInicial: tipo,
    onHecho,
    onEnviandoChange,
    onCerrar,
  }: {
    /** R → retiro, Alt+I → ingreso. */
    tipoInicial: TipoMovimiento
    onHecho: (m: MovimientoCaja) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()
  // El tipo no cambia con la ventana abierta: CajaPC la monta de nuevo para el otro.
  const retiro = $derived(tipo === 'RETIRO')

  let campoMonto: HTMLInputElement | undefined = $state()
  let campoOtro: HTMLInputElement | undefined = $state()
  let monto = $state('')
  let motivo = $state<MotivoMovimiento | null>(null)
  let otro = $state('')
  let detalle = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  /** Dónde va el mensaje: bajo el importe, bajo «¿Cuál?» o arriba. */
  let errorEn = $state<'monto' | 'otro' | 'general'>('general')
  /** Un envío anterior quedó sin respuesta (también si se cerró la ventana): se reintenta con su misma clave. */
  let incierto = $state<string | null>(null)
  /** El reintento encontró el movimiento ya registrado: solo queda cerrar. */
  let registrado = $state<MovimientoCaja | null>(null)
  interface Cargado { monto: string; motivo: MotivoMovimiento | null; otro: string; detalle: string }

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))

  const guarda = crearGuardaRafaga<{ monto: string; otro: string; detalle: string; error: string | null }>({
    capturar: () => ({ monto, otro, detalle, error }),
    aplicar: (p) => {
      monto = p.monto
      otro = p.otro
      detalle = p.detalle
      error = p.error
    },
    esDeRafaga,
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return e instanceof ErrorNoGuardado ? e.message : MENSAJE_GENERICO
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const p = movimientoPendiente<Cargado>(tipo)
    if (p !== null) {
      ;({ monto, motivo, otro, detalle } = p.formulario)
      incierto = textoIncierto(tipo, p.montoCentavos)
    }
    campoMonto?.focus()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (!guarda.restaurarSi(ev, (p) => e === p.monto)) {
      monto = e
      error = null
    }
    c.value = formatearEntrada(monto).replace('$', '')
  }

  function alEscribirOtro(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.otro)) return
    otro = v
    error = null
  }

  function alEscribirDetalle(ev: Event): void {
    const v = (ev.currentTarget as HTMLInputElement).value
    if (guarda.restaurarSi(ev, (p) => v === p.detalle)) return
    detalle = v
    error = null
  }

  async function elegirMotivo(m: MotivoMovimiento): Promise<void> {
    if (enviando) return
    motivo = m
    error = null
    await tick()
    if (m === 'otro' && !retiro) campoOtro?.focus()
  }

  function fallar(mensaje: string, en: 'monto' | 'otro' | 'general'): void {
    audio.error()
    error = mensaje
    errorEn = en
    if (en === 'monto') campoMonto?.focus()
    else if (en === 'otro') campoOtro?.focus()
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    if (registrado !== null) {
      onHecho(registrado)
      return
    }
    if (centavos === null || centavos <= 0) {
      fallar('Ingresá un importe mayor a $0.', 'monto')
      return
    }
    const c = conceptoMovimiento(tipo, motivo, otro, retiro ? detalle : '')
    if (!c.ok) {
      fallar(c.mensaje, c.foco === 'otro' ? 'otro' : 'general')
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    incierto = null
    try {
      const m = await enviarMovimiento<Cargado>(caja, { tipo, montoCentavos: centavos, concepto: c.concepto, proveedorId: null }, { monto, motivo, otro, detalle })
      if (m.yaRegistrado) registrado = m
      else onHecho(m)
    } catch (e) {
      if (e instanceof ErrorMovimientoIncierto) {
        audio.error()
        incierto = textoIncierto(tipo, centavos)
        return
      }
      if (movimientoPendiente<Cargado>(tipo) !== null) incierto = textoIncierto(tipo, centavos)
      fallar(mensajeError(e), 'general')
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<Ventana
  titulo={retiro ? 'Retiro de efectivo' : 'Ingreso de efectivo'}
  {onCerrar}
  tamano="max-w-110"
  idTitulo={retiro ? 'titulo-retiro' : 'titulo-ingreso'}
  testid="modal-movimiento"
  cerrarDeshabilitado={enviando}
  onkeydown={(ev) => guarda.alTeclear(ev)}
>
  {#if error && errorEn === 'general'}
    <Aviso tipo="error" texto={error} rol="alert" class="shrink-0" />
  {/if}
  {#if registrado}
    <Aviso tipo="listo" texto={textoYaRegistrado(registrado)} class="shrink-0" testid="movimiento-ya-registrado" />
  {:else if incierto}
    <Aviso tipo="atencion" texto={incierto} rol="alert" class="shrink-0" testid="movimiento-incierto" />
  {/if}
  <Campo
    rotulo="Importe"
    unidad="$"
    inputmode="decimal"
    data-foco-inicial
    importe
    value={formatearEntrada(monto).replace('$', '')}
    oninput={alEscribirMonto}
    bind:elemento={campoMonto}
    error={errorEn === 'monto' ? error : null}
  />
  <Circulos
    opciones={motivosDe(tipo)}
    elegido={motivo}
    onElegir={(m) => void elegirMotivo(m)}
    rotulo={retiro ? 'Motivo (opcional: no viene ninguno marcado)' : 'Motivo (obligatorio)'}
    testid="movimiento-motivo"
    deshabilitado={enviando}
    class="shrink-0"
  />
  {#if retiro}
    <Campo rotulo="Detalle (opcional)" maxlength={55} value={detalle} oninput={alEscribirDetalle} />
  {:else if motivo === 'otro'}
    <Campo rotulo="¿Cuál?" maxlength={80} value={otro} oninput={alEscribirOtro} bind:elemento={campoOtro} error={errorEn === 'otro' ? error : null} />
  {/if}
  <EfectivoCajon importeCentavos={centavos} signo={retiro ? -1 : 1} />
  <p class="m-0 text-detalle text-tinta-suave">Abre el cajón e imprime un comprobante interno. Queda registrado con tu usuario.</p>

  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" sinFoco data-testid="movimiento-confirmar" disabled={enviando} onclick={() => void confirmar()}>
      {enviando ? 'Registrando…' : registrado ? 'Cerrar' : incierto ? 'Reintentar' : retiro ? 'Registrar el retiro' : 'Registrar el ingreso'}
    </Boton>
  {/snippet}
</Ventana>
