<script module lang="ts">
  export type { PasoCobro } from './cobro/propsCobro'
</script>

<script lang="ts">
  // Modal de cobro: efectivo, Transferencia/QR/Tarjeta (Manual o integrados), fiado y pagos mixtos 1–5
  // (RF-06, RF-40, RF-47, RF-53, RF-67, RF-71, RF-77, RN-04, RN-15, RN-21, CP-04, CP-29, CP-31, CP-34,
  // CP-37, CP-39, CP-43, HU-04, HU-07, HU-16, HU-18). Sin float ni redondeo de cobros; blindado contra
  // ráfagas del lector. T-DIS-01: la lógica pura vive en lib/tramosCobro y lib/fiscalCobro; la plantilla
  // de cada tramo se queda acá (muta `t` directo) y el resto son componentes de cobro/.
  import { onMount, tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
import { aplicarBilleteRapido, cuentasParaMedio, resolverImpresion, restanteCobro, validarCobro, necesitaCuitFactura, CODIGO_FALTA_RECEPTOR, validarDocumento, cuitSugeridoPreseleccionable, textoSinCuenta, textoFiadoSinCliente, type AccionBillete, type AptitudCobro, type CuentaCobro, type MedioPago, type ReceptorCobro, type TramoCobroInput, } from '../lib/cobro'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import type { PedidoCobrar } from '../lib/ticket'
  import { mostrarConfirmarAMano, primerTramoIntegrado, puedeSumarMedio, type PedidoQR } from '../lib/cobroQR'
import { avisoPendiente as calcularAvisoPendiente, avisosTope as calcularAvisosTope, cuitDeC, derivarReceptor, errorCuitFactura, errorFiscalAlConfirmar, faltaAlgoFiscal as hayFaltaFiscal, montoComprobante as calcularMontoComprobante, rubrosConfirmados as calcularRubrosConfirmados, rubrosConfirmadosC as calcularRubrosConfirmadosC, } from '../lib/fiscalCobro'
import { aPedidoPago, armarTramo, cuentaInicial as cuentaInicialDe, ERRORES_POINT, esIntegradoTramo, etiquetaPrincipal, mediosParaSumar, montoDe as montoPuro, rotuloCuentaTarjeta, nuevoTramo as nuevoTramoEd, recargoDe as recargoPuro, recargoTotal, recibidoDe, validarIntegrado, vueltoTextoDe as vueltoPuro, pasoDeMedio, valorPrevio, type CampoTramo, type ClaveCampo, type ErrorCobro, type EstadoEdicion, type TramoEd, } from '../lib/tramosCobro'
  import type { PasoCobro, PropsModalCobro } from './cobro/propsCobro'
  import CobroAvisosTope from './cobro/CobroAvisosTope.svelte'
  import PanelEfectivo from './cobro/PanelEfectivo.svelte'; import CobroPie from './cobro/CobroPie.svelte'; import EnlaceAMano from './cobro/EnlaceAMano.svelte'; import PanelTransferencia from './cobro/PanelTransferencia.svelte'; import PanelQR from './cobro/PanelQR.svelte'; import PanelTarjeta from './cobro/PanelTarjeta.svelte'
  import { pinListo } from '../lib/ventanaPin'
  import CobroPin from './cobro/CobroPin.svelte'; import PanelFiado from './cobro/PanelFiado.svelte'; import CobroReceptor from './cobro/CobroReceptor.svelte'
  import CobroSelector from './cobro/CobroSelector.svelte'
  import CobroSumar from './cobro/CobroSumar.svelte'
  import MarcoCobro from './cobro/MarcoCobro.svelte'
  import { accionAlTocarMedio, listaMedios } from '../lib/listaMedios'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { conComaDecimal, entradaDesdeTexto, formatearEntrada } from '../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../lib/tecladoNumerico'
  import { etiquetaMedio, totalCobro, tramoAlTocarMedio, tramoDeSelector, tramoVecino } from '../lib/resumenMixto'
  import TotalCobro from './cobro/TotalCobro.svelte'

  let {
    totalFinalCentavos, pagosParciales = [], cliente = null, fiadoEnabled = true, cuentas = [], facturar = false,
    cuitsFacturables = [], impresionModo = 'preguntar', impresionDefault = 'no_imprimir', enviando = false,
    errorExterno = null, codigoErrorExterno = null,
    teclas = { billete1000: 'F5', billete2000: 'F6', billete10000: 'F7', billete20000: 'F8', justo: 'J', confirmarImprimir: 'P' },
    qrIntegrado = false, pointIntegrado = false, manualQR = null, manualTransferencia = null, manualPoint = null,
    onPedirQR, onPedirTransferencia, onPedirPoint, onPasoChange, onCampoTextoChange, onConfirmarCobro, onCancelar,
    onLimpiarError, cargarAptitud,
  }: PropsModalCobro = $props()

  const audio = crearAudioWeb()

  let dialogoEl: HTMLDivElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  let paso = $state<PasoCobro>('selector')
  let tramos = $state<TramoEd[]>([])
  let proximoId = 1

  let textoPin = $state('')
  let errorLocal = $state<string | null>(null)
  let tramosPendientes = $state<TramoCobroInput[]>([])
  let imprimirPendiente = $state(false)

  const cuentasTransferencia = $derived(cuentasParaMedio(cuentas, 'TRANSFERENCIA'))
  const cuentasQr = $derived(cuentasParaMedio(cuentas, 'QR'))
  const cuentasTarjeta = $derived(cuentasParaMedio(cuentas, 'TARJETA'))

  // Lo que falta cobrar: el total menos los parciales aprobados (aritmética entera).
  const aCobrarCentavos = $derived(restanteCobro(totalFinalCentavos, pagosParciales))

  const enMixto = $derived(tramos.length > 1)
  // T-DIS-05 tanda 6 (16.1): un medio por vez en el panel; los demás tramos siguen vivos (ocultos).
  let idVisible = $state<number | null>(null)
  const tramoVisible = $derived(tramos.find((t) => t.id === idVisible) ?? tramos[tramos.length - 1] ?? null)
  const tramoEfectivo = $derived(tramos.find((t) => t.medio === 'EFECTIVO') ?? null)
  const tramoFiado = $derived(tramos.find((t) => t.medio === 'FIADO') ?? null)

  const montoDe = (t: TramoEd): number | null => montoPuro(t, enMixto, aCobrarCentavos)
  const recargoDe = (t: TramoEd): number | null => recargoPuro(t, montoDe(t))
  const vueltoTextoDe = (t: TramoEd): string => vueltoPuro(t, montoDe(t))
  const montoOCero = (t: TramoEd | null): number => (t === null ? 0 : (montoDe(t) ?? 0))

  let cuitFacturaElegido = $state('')
  const facturaEfectivo = $derived(montoOCero(tramoEfectivo) > 0)
  const pedirCuitFactura = $derived(
    necesitaCuitFactura({
      facturar,
      efectivoCentavos: montoOCero(tramoEfectivo),
      fiadoCentavos: montoOCero(tramoFiado),
      cuitsAptos: cuitsFacturables.length,
    }),
  )

  // T-PC3-04: al aparecer el selector de CUIT, el foco va ahí (teclado y lector).
  $effect(() => {
    // Un tick más tarde que el foco del tramo recién elegido, para que no lo pise.
    if (pedirCuitFactura) void tick().then(() => enfocar('[data-testid="selector-cuit-factura"]'))
  })

  // T-PC3-05: aptitud de cuentas, tope y receptor (lógica en lib/cobro.ts y lib/fiscalCobro.ts).
  let aptitud = $state<AptitudCobro | null>(null)
  let cuentasConfirmadas = $state<number[]>([])
  let receptorAbierto = $state(false)
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicionIva = $state('5')
  let receptorForzado = $state(false)
  let cuitsCConfirmados = $state<string[]>([])

  const digitales = $derived(tramos.filter((t) => t.medio === 'TRANSFERENCIA' || t.medio === 'QR' || t.medio === 'TARJETA'))
  const cuitC = $derived(cuitDeC(cuitFacturaElegido, cuitsFacturables))
  const avisosTope = $derived(calcularAvisosTope({ aptitud, digitales, facturar, cuitC, cuitsFacturables }))
  const avisoPendiente = $derived(
    calcularAvisoPendiente({ aptitud, digitales, cuentasConfirmadas, codigoErrorExterno, facturar, cuitC, cuitsCConfirmados }),
  )
  const rubrosConfirmados = $derived(calcularRubrosConfirmados(digitales, cuentasConfirmadas, aptitud))
  const rubrosConfirmadosC = $derived(calcularRubrosConfirmadosC(facturar, cuitC, cuitsCConfirmados))

  // RN-09: el monto del comprobante (con recargo) o la parte C (efectivo + fiado) contra el tope, en centavos.
  const montoComprobante = $derived(
    calcularMontoComprobante({
      digitales: digitales.map((t) => ({ medio: t.medio, montoCentavos: montoDe(t), recargoCentavos: recargoDe(t) })),
      facturar,
      efectivoCentavos: montoOCero(tramoEfectivo),
      fiadoCentavos: montoOCero(tramoFiado),
    }),
  )
  const hayComprobante = $derived(digitales.length > 0 || facturar)
  // Lienzo 64be (CobroTotal): qué pasa con la factura de este cobro, a la vista bajo el total.
  const estadoFactura = $derived<'auto' | 'si' | 'parte' | 'no'>(
    facturar ? 'si' : digitales.length === 0 ? 'no' : digitales.length < tramos.length ? 'parte' : 'auto',
  )
  const receptor = $derived(
    derivarReceptor({
      aptitud, receptorForzado, receptorAbierto, hayComprobante, montoComprobanteCentavos: montoComprobante, docTipo, docNro, condicionIva,
    }),
  )
  const resultadoDoc = $derived(validarDocumento(docTipo, docNro))
  const faltaAlgoFiscal = $derived(hayFaltaFiscal(avisoPendiente, receptor.bloquea))

  // Si el backend pide el documento (p. ej. porque cambió el tope), se muestra el bloque (por código, no por texto).
  $effect(() => {
    if (codigoErrorExterno === CODIGO_FALTA_RECEPTOR) receptorForzado = true
  })

  // C3: el aviso de rubro toma el foco apenas aparece, así Enter lo activa (teclado y lector no se pelean con él).
  let avisoVisto = ''
  $effect(() => {
    const a = avisoPendiente
    const clave = a === null ? '' : `${a.tramoId}:${a.cuentaId}:${a.texto}`
    if (clave !== '' && clave !== avisoVisto) void tick().then(() => enfocar('[data-testid="aviso-rubro"] button'))
    avisoVisto = clave
  })

  function limpiarError(): void {
    errorLocal = null
    onLimpiarError?.()
  }

  function cobrarIgual(): void {
    const a = avisoPendiente
    if (a === null) return
    if (a.cuentaId !== null) cuentasConfirmadas = [...cuentasConfirmadas, a.cuentaId]
    else if (cuitC !== '') cuitsCConfirmados = [...cuitsCConfirmados, cuitC]
    limpiarError()
  }

  function elegirOtraCuenta(): void {
    const a = avisoPendiente
    if (a === null) return
    if (a.tramoId === null) {
      // C: otro CUIT del selector (o, si hay uno solo, se cobra igual o se cambia en Configuración).
      void tick().then(() => enfocar('[data-testid="selector-cuit-factura"]'))
      return
    }
    const t = tramos.find((x) => x.id === a.tramoId)
    if (t) {
      t.cuentaId = null
      t.cuentaManual = true
      mostrarTramo(t.id)
    }
    void tick().then(() => enfocar(`[data-tramo="${a.tramoId}"] [data-campo="cuenta"]`))
  }

  function cuentasDe(medio: MedioPago): CuentaCobro[] {
    if (medio === 'TRANSFERENCIA') return cuentasTransferencia
    if (medio === 'QR') return cuentasQr
    if (medio === 'TARJETA') return cuentasTarjeta
    return []
  }

  function cuentaDe(t: TramoEd): CuentaCobro | null {
    return cuentasDe(t.medio).find((c) => c.id === t.cuentaId) ?? null
  }

  const esIntegrado = (t: TramoEd): boolean =>
    esIntegradoTramo(t, cuentaDe(t), {
      qrIntegrado, pointIntegrado, manualQR: manualQR !== null, manualTransferencia: manualTransferencia !== null, manualPoint: manualPoint !== null,
    })

  const hayTarjeta = $derived(tramos.some((t) => t.medio === 'TARJETA'))
  // Recargo de cuotas de todos los tramos de tarjeta; null si alguno no es válido.
  const recargoTotalPreview = $derived(recargoTotal(tramos, aCobrarCentavos))
  const totalACobrarPreview = $derived(aCobrarCentavos + (recargoTotalPreview ?? 0))

  const vistaTramos = $derived(tramos.map((t) => ({ medio: t.medio, cuentaCobroId: t.cuentaId, integrado: esIntegrado(t) })))
  const indiceIntegrado = $derived(primerTramoIntegrado(vistaTramos, (v) => v.integrado))
  const medioIntegrado = $derived(indiceIntegrado === -1 ? null : tramos[indiceIntegrado].medio)
  const mostrarAMano = $derived(mostrarConfirmarAMano(vistaTramos, (v) => v.integrado))

  const mediosDisponiblesParaSumar = $derived(
    mediosParaSumar(tramos, pagosParciales, { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length }),
  )

  const errorVisible = $derived(errorLocal ?? errorExterno)

  function actualizarFocoTexto(): void {
    const activo = document.activeElement
    const esTexto = activo instanceof HTMLInputElement && activo.dataset.textoLibre === 'true'
    onCampoTextoChange?.(esTexto)
  }

  function cambiarPaso(nuevo: PasoCobro): void {
    paso = nuevo
    onPasoChange?.(nuevo)
    if (nuevo === 'selector' || nuevo === 'pin') onCampoTextoChange?.(false)
    else queueMicrotask(actualizarFocoTexto)
  }

  function enfocar(selector: string): void {
    void tick().then(() => dialogoEl?.querySelector<HTMLElement>(selector)?.focus())
  }

  const nuevoTramo = (medio: MedioPago, cuentaId: number | null = null): TramoEd => nuevoTramoEd(proximoId++, medio, cuentaId)
  const cuentaInicial = (medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): number | null =>
    cuentaInicialDe(medio, tramos, cuentasDe(medio), aptitud, qrIntegrado, pointIntegrado)

  function aplicarAptitud(a: AptitudCobro): void {
    aptitud = a
    // T-PC3-09: el selector de la C arranca en el CUIT sugerido (lo elegido a mano no se pisa).
    // Solo si ese CUIT cubre los rubros del ticket (alguna cuenta suya apta); si no se sabe, queda como antes.
    const sug = cuitSugeridoPreseleccionable(a.cuitSugerido, a.cuentas, cuitsFacturables)
    if (cuitFacturaElegido === '' && sug !== null) cuitFacturaElegido = sug
    // C4: lo que el cajero ya tipeó no se pisa con la precarga que llega tarde.
    if (a.receptorPrecargado !== null && docNro.trim() === '') {
      docTipo = a.receptorPrecargado.docTipo
      docNro = a.receptorPrecargado.docNro
      condicionIva = String(a.receptorPrecargado.condicionIva)
    }
    for (const t of tramos) {
      if (t.cuentaManual || (t.medio !== 'TRANSFERENCIA' && t.medio !== 'QR' && t.medio !== 'TARJETA')) continue
      t.cuentaId = null
      t.cuentaId = cuentaInicial(t.medio)
    }
  }

  onMount(() => {
    void cargarAptitud?.().then((a) => {
      if (a !== null) aplicarAptitud(a)
    })
    onPasoChange?.('selector')
    onCampoTextoChange?.(false)
    dialogoEl?.focus()
    // «Pasar a Manual»: el medio a mano en la misma cuenta, con su aviso (RF-77, RN-03, RN-14).
    const manual = manualQR ?? manualTransferencia ?? manualPoint
    if (manualQR !== null) elegirQr()
    else if (manualTransferencia !== null) elegirTransferencia()
    else if (manualPoint !== null) elegirTarjeta()
    else elegirEfectivo() // T-DIS-05 (decisión 1): el cobro abre con Efectivo elegido
    if (manual !== null && tramos[0]) {
      tramos[0].cuentaId = manual.cuentaCobroId
      tramos[0].cuentaManual = true
    }
    return () => {
      onCampoTextoChange?.(false)
    }
  })

  const guardaRafaga = crearGuardaRafaga<EstadoEdicion>({
    capturar: () => ({ tramos: tramos.map((t) => ({ ...t })), textoPin, errorLocal }),
    aplicar: (s) => {
      tramos = s.tramos.map((t) => ({ ...t }))
      textoPin = s.textoPin
      errorLocal = s.errorLocal
    },
    esDeRafaga,
  })

  function intentarRestaurarTrasRafaga(clave: ClaveCampo, valor: string, ev: Event): boolean {
    return guardaRafaga.restaurarSi(ev, (previo) => valor === valorPrevio(previo, clave))
  }

  const alTeclearModal = guardaRafaga.alTeclear

  function alTeclearRecibido(t: TramoEd, ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los puntos pegados son miles (lib/montoEntrada).
    if (ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      t.recibido = conComaDecimal(t.recibido)
      limpiarError()
      return
    }
    if (ev.key === 'Backspace' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      t.recibido = ''
      limpiarError()
    }
  }

  /** Edita un campo de texto; una ráfaga del lector lo deja como estaba (RN-15). */
  function editar(clave: ClaveCampo, ev: Event, aplicar: (valor: string) => void): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga(clave, valor, ev)) return
    aplicar(valor)
    limpiarError()
  }

  // «Recibido en efectivo» se ve con formato ($20.000) y se guarda como entrada canónica (20000): mismos centavos.
  function alEditarRecibido(t: TramoEd, ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const valor = entradaDesdeTexto(campo.value)
    if (!intentarRestaurarTrasRafaga({ id: t.id, campo: 'recibido' }, valor, ev)) {
      t.recibido = valor
      limpiarError()
    }
    campo.value = formatearEntrada(t.recibido)
  }

  function teclaNumerica(tecla: TeclaNumerica): void {
    if (enviando || tramoEfectivo === null) return
    tramoEfectivo.recibido = aplicarTeclaNumerica(tramoEfectivo.recibido, tecla)
    limpiarError()
  }
  const alEditarPin = (ev: Event): void => editar('textoPin', ev, (v) => (textoPin = v))
  const alEditarCampoTexto = (t: TramoEd, campo: CampoTramo, ev: Event): void => editar({ id: t.id, campo }, ev, (v) => (t[campo] = v))

  function alEditarMontoMedio(t: TramoEd, ev: Event): void {
    editar({ id: t.id, campo: 'monto' }, ev, (valor) => {
      t.monto = valor
      const otro = tramos.length === 2 ? tramos.find((x) => x.id !== t.id) : undefined
      if (otro) {
        const m = parsearCentavos(valor)
        otro.monto = m !== null && m > 0 && m < aCobrarCentavos ? centavosAEntrada(aCobrarCentavos - m) : ''
      }
    })
  }

  function alElegirCuenta(t: TramoEd, ev: Event): void {
    const v = (ev.currentTarget as HTMLSelectElement).value
    t.cuentaId = v === '' ? null : Number(v)
    t.cuentaManual = true
    t.forzarManual = false
    limpiarError()
  }

  function arrancarCon(medio: MedioPago, cuentaId: number | null = null): void {
    tramos = [nuevoTramo(medio, cuentaId)]
    idVisible = tramos[0].id
    textoPin = ''
    limpiarError()
    cambiarPaso(pasoDeMedio(medio))
  }

  export function mostrarAviso(mensaje: string): void {
    audio.error()
    errorLocal = mensaje
  }

  function falla(mensaje: string, selector?: string | null): false {
    mostrarAviso(mensaje)
    if (selector) enfocar(selector)
    return false
  }

  const fallar = (e: ErrorCobro): false => {
    // Un error que apunta a un tramo oculto lo trae al panel antes de enfocarlo.
    const id = tramoDeSelector(e.selector)
    if (id !== null) mostrarTramo(id)
    return falla(e.mensaje, e.selector)
  }

  /** Muestra un tramo en el panel (mixto) y, si se pide, enfoca su campo principal. */
  function mostrarTramo(id: number, enfocarCampo = false): void {
    const t = tramos.find((x) => x.id === id)
    if (!t) return
    idVisible = id
    if (pasoDeMedio(t.medio) !== paso && paso !== 'pin') cambiarPaso(pasoDeMedio(t.medio))
    if (!enfocarCampo) return
    enfocar(`[data-tramo="${id}"] [data-campo="${t.medio === 'EFECTIVO' ? 'recibido' : 'monto'}"]`)
  }

  /** En mixto, elegir un medio (toque, Alt+N) muestra su tramo; un medio sin tramo suena a error. */
  function verEnMixto(m: MedioPago): boolean {
    if (!enMixto || paso === 'selector' || paso === 'pin' || enviando) return false
    const id = tramoAlTocarMedio(tramos, tramoVisible?.id ?? null, m)
    if (id === null) audio.error()
    else mostrarTramo(id, true)
    return true
  }

  /**
   * Elegir un medio desde otro medio (T-DIS-05): vuelve al estado de lista y deja elegir. No se puede con
   * dos o más medios (la lista está bloqueada) ni en el PIN. false si no corresponde.
   */
  const yaElegido = (m: MedioPago): boolean => paso !== 'selector' && paso !== 'pin' && tramos.length === 1 && tramos[0].medio === m

  function liberarParaElegir(): boolean {
    if (enviando) return false
    if (paso === 'selector') return true
    if (paso === 'pin' || tramos.length >= 2) return false
    tramos = []
    textoPin = ''
    cambiarPaso('selector')
    return true
  }

  export function elegirEfectivo(): void {
    if (verEnMixto('EFECTIVO')) return
    if (yaElegido('EFECTIVO') || !liberarParaElegir()) return
    arrancarCon('EFECTIVO')
    enfocar('[data-campo="recibido"]')
  }

  /** Arranca el cobro con un medio digital; false si no hay cuentas habilitadas. */
  function elegirDigital(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): boolean {
    if (verEnMixto(medio)) return false
    if (enviando || yaElegido(medio) || (paso !== 'selector' && (paso === 'pin' || tramos.length >= 2))) return false
    if (cuentasDe(medio).length === 0) {
      mostrarAviso(textoSinCuenta(medio))
      return false
    }
    if (!liberarParaElegir()) return false
    tramos = []
    arrancarCon(medio, cuentaInicial(medio))
    return true
  }

  export function elegirTransferencia(): void {
    if (elegirDigital('TRANSFERENCIA')) enfocar('[data-campo="cuenta"]')
  }

  export function elegirQr(): void {
    if (elegirDigital('QR')) enfocar('[data-campo="cuenta"]')
  }

  export function elegirTarjeta(): void {
    if (elegirDigital('TARJETA')) enfocar(esIntegrado(tramos[0]) ? '[data-campo="cuotas"]' : '[data-campo="marca"]')
  }

  function errorFiado(): string | null {
    if (!fiadoEnabled) return 'El pago fiado no está habilitado.'
    return cliente === null ? textoFiadoSinCliente(teclas.asignarCliente ?? 'W') : null
  }

  export function elegirFiado(): void {
    if (verEnMixto('FIADO')) return
    if (enviando || yaElegido('FIADO') || (paso !== 'selector' && (paso === 'pin' || tramos.length >= 2))) return
    const sinFiado = errorFiado()
    if (sinFiado !== null) return void mostrarAviso(sinFiado)
    if (!liberarParaElegir()) return
    arrancarCon('FIADO')
    void tick().then(() => dialogoEl?.focus())
  }

  function sumarMedio(m: MedioPago): void {
    if (enviando || !puedeSumarMedio(m, tramos, pagosParciales)) return
    const sinFiado = m === 'FIADO' ? errorFiado() : null
    if (sinFiado !== null) return void mostrarAviso(sinFiado)
    if ((m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA') && cuentasDe(m).length === 0) {
      return void mostrarAviso(textoSinCuenta(m))
    }
    const nuevo = nuevoTramo(m, m === 'EFECTIVO' || m === 'FIADO' ? null : cuentaInicial(m))
    tramos = [...tramos, nuevo]
    idVisible = nuevo.id
    limpiarError()
    cambiarPaso(pasoDeMedio(m))
    const base = `[data-tramo="${nuevo.id}"] `
    if (m === 'EFECTIVO' || m === 'FIADO') enfocar(`${base}[data-campo="monto"]`)
    else if (m === 'TARJETA' && !esIntegrado(nuevo)) enfocar(`${base}[data-campo="marca"]`)
    else enfocar(`${base}[data-campo="cuenta"]`)
  }

  function quitarTramo(id: number): void {
    if (enviando || tramos.length <= 1) return
    tramos = tramos.filter((t) => t.id !== id)
    if (tramos.length === 1) tramos[0].monto = ''
    if (idVisible === id) idVisible = tramos[tramos.length - 1].id
    limpiarError()
    cambiarPaso(pasoDeMedio((tramos.find((t) => t.id === idVisible) ?? tramos[tramos.length - 1]).medio))
  }

  export function aplicarBillete(accion: AccionBillete): void {
    if (enviando || paso === 'selector' || paso === 'pin' || tramoEfectivo === null) return
    const objetivo = montoDe(tramoEfectivo)
    const totalEf = objetivo !== null && objetivo > 0 ? objetivo : 0
    if (accion === 'justo' && totalEf <= 0) return void mostrarAviso('Ingresá primero el monto en efectivo.')
    const nuevo = aplicarBilleteRapido(recibidoDe(tramoEfectivo) ?? 0, accion, totalEf)
    tramoEfectivo.recibido = nuevo === 0 ? '' : centavosAEntrada(nuevo)
    limpiarError()
  }

  async function enviarCobro(lista: TramoCobroInput[], imprimir: boolean, pin?: string): Promise<void> {
    const pedido: PedidoCobrar = { pagos: lista.map(aPedidoPago), imprimir }
    if (pin !== undefined) pedido.pin = pin
    if (receptor.aEnviar !== undefined) pedido.receptor = receptor.aEnviar
    if (rubrosConfirmados.length > 0) pedido.rubrosConfirmados = rubrosConfirmados
    if (rubrosConfirmadosC.length > 0) pedido.rubrosConfirmadosC = rubrosConfirmadosC
    const errorCuit = errorCuitFactura(pedirCuitFactura, cuitFacturaElegido)
    if (errorCuit !== null) {
      fallar(errorCuit)
      return
    }
    if (pedirCuitFactura) pedido.cuitFactura = cuitFacturaElegido
    const ok = await onConfirmarCobro(pedido)
    if (!ok && paso === 'pin') {
      textoPin = ''
      void tick().then(() => campoPin?.focus())
    }
  }

  function camposFiscales(): { receptor?: ReceptorCobro; rubrosConfirmados?: number[] } {
    return {
      ...(receptor.aEnviar === undefined ? {} : { receptor: receptor.aEnviar }),
      ...(rubrosConfirmados.length > 0 ? { rubrosConfirmados } : {}),
    }
  }

  /** Pide por Mercado Pago el tramo integrado; los demás se cobran después (uno por vez). */
  async function pedirIntegrado(t: TramoEd, forzarImprimir: boolean): Promise<void> {
    const v = validarIntegrado(t, tramos, aCobrarCentavos)
    if (!v.ok) {
      // La validación de Point corría después de limpiar el error externo; las demás, antes.
      if (ERRORES_POINT.includes(v.error.mensaje)) limpiarError()
      fallar(v.error)
      return
    }
    limpiarError()
    const pedido: PedidoQR = { cuentaCobroId: v.cuentaCobroId, montoCentavos: v.montoCentavos, imprimir: forzarImprimir ? true : null, ...camposFiscales() }
    let mensaje: string | null | undefined
    if (t.medio === 'QR') mensaje = await onPedirQR?.(pedido)
    else if (t.medio === 'TRANSFERENCIA') mensaje = await onPedirTransferencia?.(pedido)
    else mensaje = await onPedirPoint?.({ ...pedido, cuotas: v.cuotas as number, recargoPb: v.recargoPb as number })
    if (mensaje) mostrarAviso(mensaje)
  }

  export async function confirmar(forzarImprimir = false, aMano = false): Promise<void> {
    if (enviando) return
    if (paso === 'selector') {
      mostrarAviso('Elegí un medio de pago (1 Efectivo, 2 Transf., 3 QR, 4 Tarjeta o 5 Fiado).')
      return
    }

    if (paso === 'pin') {
      const pinLimpio = textoPin.trim()
      if (pinLimpio === '') {
        mostrarAviso('Ingresá el PIN del Dueño.')
        void tick().then(() => campoPin?.focus())
        return
      }
      if (!pinListo(pinLimpio)) {
        mostrarAviso('El PIN tiene entre 4 y 8 números.')
        void tick().then(() => campoPin?.focus())
        return
      }
      limpiarError()
      await enviarCobro(tramosPendientes, imprimirPendiente, pinLimpio)
      return
    }

    if (avisoPendiente !== null) {
      // C3: Enter con el foco en un botón del aviso acciona ese botón (accionCaja ya hizo preventDefault).
      const activo = document.activeElement
      if (activo instanceof HTMLButtonElement && activo.closest('[data-testid="aviso-rubro"]') !== null) {
        activo.click()
        return
      }
    }
    // Enter con el foco en «Confirmar a mano» (se llega con Tab): confirma a mano, no manda la orden.
    const foco = document.activeElement
    if (!aMano && foco instanceof HTMLElement && foco.dataset.testid === 'boton-confirmar-a-mano') aMano = true
    const errorFiscal = errorFiscalAlConfirmar({ avisoPendiente, receptorBloquea: receptor.bloquea, docNro })
    if (errorFiscal !== null) {
      fallar(errorFiscal)
      return
    }

    // «Confirmar a mano» con Point: primero se piden los datos de la tarjeta.
    if (aMano) {
      const porPoint = tramos.filter((t) => t.medio === 'TARJETA' && esIntegrado(t))
      if (porPoint.length > 0) {
        for (const t of porPoint) t.forzarManual = true
        mostrarTramo(porPoint[0].id)
        limpiarError()
        enfocar(`[data-tramo="${porPoint[0].id}"] [data-campo="marca"]`)
        return
      }
    }

    if (!aMano && indiceIntegrado !== -1) {
      await pedirIntegrado(tramos[indiceIntegrado], forzarImprimir)
      return
    }

    const lista: TramoCobroInput[] = []
    for (const t of tramos) {
      const armado = armarTramo(t, montoDe(t))
      if (!armado.ok) {
        mostrarTramo(t.id) // el tramo con el error se ve (sin mover el foco si el error no lo pide)
        fallar(armado.error)
        return
      }
      lista.push(armado.tramo)
    }

    const validacion = validarCobro({
      totalFinalCentavos,
      pagosParciales,
      cliente: cliente ? { saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos } : null,
      fiadoEnabled,
      cuentas,
      tramos: lista,
    })
    if (!validacion.valido) {
      mostrarAviso(validacion.errorMensaje)
      return
    }

    const imprimirFinal = resolverImpresion(impresionModo, impresionDefault, forzarImprimir ? true : null)
    limpiarError()

    if (validacion.superaLimiteFiado) {
      tramosPendientes = lista
      imprimirPendiente = imprimirFinal
      textoPin = ''
      cambiarPaso('pin')
      void tick().then(() => campoPin?.focus())
      return
    }

    await enviarCobro(lista, imprimirFinal)
  }

  const itemsMedios = $derived(listaMedios({ paso, medios: tramos.map((t) => t.medio), visible: tramoVisible?.medio ?? null, enviando, fiadoEnabled, cliente,
    cuentas: { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length } }))
  const ELEGIR = { EFECTIVO: elegirEfectivo, TRANSFERENCIA: elegirTransferencia, QR: elegirQr, TARJETA: elegirTarjeta, FIADO: elegirFiado }

  // Tocar un medio de la lista: en el selector se elige; en el detalle es «Cambiar medio» + elegir (RF-06).
  function tocarMedio(m: MedioPago): void {
    if (verEnMixto(m)) return
    if (accionAlTocarMedio(paso) === 'cambiar' && itemsMedios.find((i) => i.medio === m)?.elegido) return
    ELEGIR[m]()
  }

  /** ↑/↓ cambian de medio (T-DIS-05, decisión 13): el vecino habilitado, sin dar la vuelta. */
  export function moverMedio(delta: -1 | 1): void {
    if (!medioCambiable()) return
    if (enMixto) {
      const id = tramoVecino(tramos, tramoVisible?.id ?? null, delta)
      if (id !== null) mostrarTramo(id, true)
      return
    }
    const i = itemsMedios.findIndex((x) => x.elegido)
    for (let j = i + delta; j >= 0 && j < itemsMedios.length; j += delta) {
      if (itemsMedios[j].deshabilitado && !itemsMedios[j].elegido) continue
      ELEGIR[itemsMedios[j].medio]()
      return
    }
  }

  /** Hay un medio elegido y no se está cobrando: ↑/↓ y Alt+N cambian de medio (en mixto, de tramo a la vista). */
  export function medioCambiable(): boolean {
    return !enviando && paso !== 'selector' && paso !== 'pin' && tramos.length >= 1
  }

  // Franja verde (lienzo «Todas las pantallas y flujos», CobroTotal): el total del ticket y, con varios medios o
  // un efectivo que no alcanza, una fila por parte y «Falta / Esperando / ✓ Completo».
  const tarjetaTotal = $derived.by(() => {
    const unicoEfectivo = tramos.length === 1 && tramos[0].medio === 'EFECTIVO' ? tramos[0] : null
    const r = totalCobro({
      parciales: pagosParciales,
      tramos: tramos.map((t) => ({ id: t.id, medio: t.medio, montoCentavos: montoDe(t), integrado: esIntegrado(t) })),
      visibleId: tramoVisible?.id ?? null,
      aCobrarCentavos,
      recibidoEfectivoCentavos: unicoEfectivo === null ? null : recibidoDe(unicoEfectivo),
    })
    return {
      partes: r.partes.map((p) => ({ etiqueta: p.etiqueta, monto: formatearPantalla(p.montoCentavos), estado: p.estado })),
      estado: r.estado === null ? null : { tipo: r.estado.tipo, monto: formatearPantalla(r.estado.montoCentavos) },
    }
  })

  // Un solo medio en efectivo y el recibido no alcanza: «Falta $X» y los botones para el resto (CobroEfectivoFalta).
  const faltaEfectivoCentavos = $derived.by(() => {
    if (paso === 'pin' || tramos.length !== 1 || tramos[0].medio !== 'EFECTIVO') return null
    const rec = recibidoDe(tramos[0])
    return rec !== null && rec > 0 && rec < aCobrarCentavos ? aCobrarCentavos - rec : null
  })
  const mediosResto = $derived(
    (['TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'] as const).map((m) => ({
      medio: m as MedioPago,
      etiqueta: etiquetaMedio(m),
      habilitado: mediosDisponiblesParaSumar.includes(m) && (m !== 'FIADO' || errorFiado() === null),
    })),
  )

  /** «¿Con qué paga el resto?»: el recibido queda como la parte en efectivo y el otro medio cubre lo que falta. */
  function pagarRestoCon(m: MedioPago): void {
    const t = tramos.length === 1 && tramos[0].medio === 'EFECTIVO' ? tramos[0] : null
    const rec = t === null ? null : recibidoDe(t)
    if (t === null || rec === null || rec <= 0 || rec >= aCobrarCentavos) return
    sumarMedio(m)
    if (tramos.length !== 2) return
    t.monto = centavosAEntrada(rec)
    tramos[1].monto = centavosAEntrada(aCobrarCentavos - rec)
  }

  // Cabecera de la derecha: el nombre del medio que se ve (lienzo: «Efectivo», «QR de Mercado Pago»…).
  const subtitulo = $derived.by(() => {
    if (paso === 'pin') return 'PIN del Dueño'
    const t = tramoVisible
    if (paso === 'selector' || t === null) return 'Elegí el medio de pago'
    const integ = esIntegrado(t)
    if (t.medio === 'TRANSFERENCIA') return integ ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'
    if (t.medio === 'QR') return integ ? 'QR de Mercado Pago' : 'QR (Manual)'
    if (t.medio === 'TARJETA') return integ ? 'Tarjeta con Mercado Pago Point' : 'Tarjeta (Manual)'
    return etiquetaMedio(t.medio)
  })

  // Botón principal: «Cobrar», «Esperar transferencia», «Cobrar $X» con Point (con recargo) o «Anotar en su cuenta».
  const etiquetaPie = $derived.by(() => {
    if (medioIntegrado === 'TARJETA') {
      const t = tramos[indiceIntegrado]
      const m = montoDe(t)
      const r = recargoDe(t)
      return m !== null && r !== null ? `Cobrar ${formatearPantalla(m + r)}` : 'Cobrar'
    }
    if (medioIntegrado === null && tramos.length === 1 && tramos[0].medio === 'FIADO') return 'Anotar en su cuenta'
    return etiquetaPrincipal(medioIntegrado)
  })
  // Con un solo medio digital el importe va en el panel con «Pagar solo una parte» (lienzo 00f4: Transferencia, QR de
  // Mercado Pago y Tarjeta; no en QR manual). Efectivo y fiado no lo llevan: el efectivo que no alcanza sigue con su
  // «Falta» y los botones «resto con…»; con dos o más medios, el botón queda en el pie para sumar otro.
  const importeEnPanel = $derived(
    !enMixto && tramoVisible !== null && tramoVisible.medio !== 'EFECTIVO' && tramoVisible.medio !== 'FIADO' && !(tramoVisible.medio === 'QR' && !esIntegrado(tramoVisible)),
  )
  const verSumar = $derived(paso !== 'selector' && paso !== 'pin')

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    limpiarError()
    cambiarPaso(pasoDeMedio(tramos[0]?.medio ?? 'EFECTIVO'))
  }
</script>

{#snippet sumarEnPanel()}
  {#if verSumar}
    <CobroSumar medios={mediosDisponiblesParaSumar} {enviando} {fiadoEnabled} onSumar={sumarMedio} />
  {/if}
{/snippet}

<MarcoCobro
  titulo="Cobrar"
  idTitulo="titulo-modal-cobro"
  onCerrar={onCancelar}
  cerrarDeshabilitado={enviando}
  bind:dialogo={dialogoEl}
  cuerpoLibre
  tamano="h-[43em] max-w-[65em]"
  {subtitulo}
  onkeydown={alTeclearModal}
  onfocusin={actualizarFocoTexto}
  onfocusout={() => queueMicrotask(actualizarFocoTexto)}
>
  {#snippet aside()}
    <TotalCobro total={formatearPantalla(totalFinalCentavos)} partes={tarjetaTotal.partes} estado={tarjetaTotal.estado} factura={estadoFactura} teclaFactura={teclas.facturarC ?? 'C'} />
    <CobroSelector items={itemsMedios} onTocar={tocarMedio} />
  {/snippet}
  <div class="-mx-[0.25em] -mt-[0.25em] flex min-w-0 flex-1 flex-col gap-[0.875em] overflow-y-auto px-[0.25em] pt-[0.25em]">

    {#if errorVisible}
      <!-- Lienzo 00f4 (CobroFiadoSinCliente): el aviso del cobro va en ámbar, arriba del panel. -->
      <p class="shrink-0 rounded-[0.5em] bg-aviso-fondo px-[1em] py-[0.3em] font-medium text-aviso-texto" role="alert">{errorVisible}</p>
    {/if}

    {#if paso === 'selector'}
      <p class="text-base text-tinta-2">Elegí el medio de pago:</p>
    {:else if paso === 'pin'}
      <CobroPin
        {cliente}
        {textoPin}
        {enviando}
        bind:campoPin
        onEditar={alEditarPin}
        onVolver={volverDePin}
        {onCancelar}
        onConfirmar={() => void confirmar(imprimirPendiente)}
      />
    {:else}
      <div class="flex flex-1 flex-col gap-[1em]" data-testid="tramos-cobro">
        {#if pedirCuitFactura}
          <!-- Lienzo 00f4 (CobroFacturaC): una tarjeta por negocio; la elegida va en verde con ✓. -->
          <div role="radiogroup" aria-labelledby="cuit-factura-rotulo" data-testid="selector-cuit-factura" tabindex="-1" class="outline-none">
            <span id="cuit-factura-rotulo" class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">
              ¿Qué negocio factura {facturaEfectivo ? 'el efectivo' : 'el fiado'}?
            </span>
            <div class="mt-[0.375em] grid grid-cols-[repeat(auto-fit,minmax(14em,1fr))] gap-[0.5em]">
              {#each cuitsFacturables as c (c.cuit)}
                {@const elegido = cuitFacturaElegido === c.cuit}
                <button
                  type="button"
                  role="radio"
                  aria-checked={elegido}
                  tabindex="-1"
                  data-testid="cuit-factura-{c.cuit}"
                  class="flex min-h-[3.5em] min-w-0 flex-col justify-center rounded-[0.75em] border px-[1em] py-[0.5em] text-left {elegido ? 'border-2 border-marca bg-marca-tinte' : 'border-borde bg-superficie hover:bg-suave'}"
                  onmousedown={(ev) => ev.preventDefault()}
                  onclick={() => {
                    cuitFacturaElegido = c.cuit
                    errorLocal = null
                  }}
                >
                  <span class="truncate font-bold text-tinta">{#if elegido}<span aria-hidden="true">✓ </span>{/if}{c.razonSocial}</span>
                  <span class="truncate text-[0.8125em] text-tinta-2">CUIT {c.cuit}</span>
                </button>
              {/each}
            </div>
          </div>
        {/if}
        {#each tramos as t (t.id)}
          {@const medio = t.medio}
          {@const integ = esIntegrado(t)}
          {@const cuentaElegida = cuentaDe(t)}
          {@const recargoT = recargoDe(t)}
          <div class="flex flex-col {medio === 'EFECTIVO' || (!enMixto && medio !== 'FIADO') ? 'flex-1' : 'shrink-0'}" hidden={t.id !== tramoVisible?.id} data-testid="tramo-cobro" data-tramo={t.id}>
          {#if medio === 'EFECTIVO'}
            <PanelEfectivo
              tramoId={t.id}
              recibido={t.recibido}
              monto={t.monto}
              {enMixto}
              {enviando}
              vuelto={vueltoTextoDe(t)}
              {teclas}
              onRecibidoInput={(ev) => alEditarRecibido(t, ev)}
              onRecibidoKeydown={(ev) => alTeclearRecibido(t, ev)}
              onMontoInput={(ev) => alEditarMontoMedio(t, ev)}
              onBillete={aplicarBillete}
              onTecla={teclaNumerica}
              onQuitar={() => quitarTramo(t.id)}
              falta={faltaEfectivoCentavos === null ? null : formatearPantalla(faltaEfectivoCentavos)}
              {mediosResto}
              onResto={pagarRestoCon}
            />
          {:else if medio === 'TRANSFERENCIA'}
            <PanelTransferencia
              tramoId={t.id}
              integrada={integ}
              {enMixto}
              {enviando}
              monto={t.monto}
              cuentas={cuentasTransferencia}
              cuentaId={t.cuentaId}
              {cuentaElegida}
              manual={manualTransferencia}
              importe={importeEnPanel ? formatearPantalla(aCobrarCentavos) : ''}
              sumar={sumarEnPanel}
              onAMano={mostrarAMano && integ && t.id === tramoVisible?.id ? () => void confirmar(false, true) : null}
              onMontoInput={(ev) => alEditarMontoMedio(t, ev)}
              onElegirCuenta={(ev) => alElegirCuenta(t, ev)}
              onQuitar={() => quitarTramo(t.id)}
            />
          {:else if medio === 'QR'}
            <PanelQR
              tramoId={t.id}
              integrada={integ}
              {enMixto}
              {enviando}
              monto={t.monto}
              cuentas={cuentasQr}
              cuentaId={t.cuentaId}
              {cuentaElegida}
              manual={manualQR}
              importe={importeEnPanel ? formatearPantalla(aCobrarCentavos) : ''}
              sumar={sumarEnPanel}
              onAMano={mostrarAMano && integ && t.id === tramoVisible?.id ? () => void confirmar(false, true) : null}
              onMontoInput={(ev) => alEditarMontoMedio(t, ev)}
              onElegirCuenta={(ev) => alElegirCuenta(t, ev)}
              onQuitar={() => quitarTramo(t.id)}
            />
          {:else if medio === 'TARJETA'}
            <PanelTarjeta
              tramoId={t.id}
              integrada={integ}
              {enMixto}
              {enviando}
              monto={t.monto}
              cuentas={cuentasTarjeta}
              cuentaId={t.cuentaId}
              {cuentaElegida}
              manual={manualPoint}
              importe={importeEnPanel ? formatearPantalla(aCobrarCentavos) : ''}
              sumar={sumarEnPanel}
              rotuloCuenta={rotuloCuentaTarjeta(cuentasTarjeta, { qrIntegrado, pointIntegrado, manualPoint: manualPoint !== null })}
              onAMano={mostrarAMano && integ && t.id === tramoVisible?.id ? () => void confirmar(false, true) : null}
              valores={t}
              recargoTexto={recargoT === null ? '—' : formatearPantalla(recargoT)}
              totalTexto={recargoT === null || montoDe(t) === null ? '—' : formatearPantalla((montoDe(t) ?? 0) + recargoT)}
              onMontoInput={(ev) => alEditarMontoMedio(t, ev)}
              onElegirCuenta={(ev) => alElegirCuenta(t, ev)}
              onCampo={(campo, ev) => alEditarCampoTexto(t, campo, ev)}
              onQuitar={() => quitarTramo(t.id)}
            />
          {:else}
            <PanelFiado tramoId={t.id} {cliente} montoCentavos={montoDe(t)} monto={t.monto} {enMixto} {enviando} onMontoInput={(ev) => alEditarMontoMedio(t, ev)} onQuitar={() => quitarTramo(t.id)} />
          {/if}
          </div>
        {/each}
        {#if mostrarAMano && tramoVisible && !esIntegrado(tramoVisible)}
          <!-- Mixto con el tramo de Mercado Pago en otro panel: el enlace sigue a mano (decisión 4). -->
          <EnlaceAMano {enviando} onAMano={() => void confirmar(false, true)} />
        {/if}

      </div>

      <CobroAvisosTope
        {avisosTope}
        {avisoPendiente}
        hayVariosCuits={cuitsFacturables.length > 1}
        {enviando}
        onCobrarIgual={cobrarIgual}
        onElegirOtra={elegirOtraCuenta}
      />

      {#if (aptitud !== null && hayComprobante) || receptorForzado}
        <CobroReceptor
          fijado={aptitud !== null && !receptorForzado ? aptitud.receptorFijado : null}
          visible={receptor.visible}
          obligatorio={receptor.obligatorio}
          {enviando}
          {docTipo}
          {docNro}
          {condicionIva}
          condiciones={aptitud !== null && aptitud.condiciones.length > 0 ? aptitud.condiciones : [{ id: 5, descripcion: 'Consumidor Final' }]}
          errorDoc={!resultadoDoc.valido && docNro.trim() !== '' ? resultadoDoc.mensaje : null}
          onAbrir={() => {
            receptorAbierto = true
            enfocar('[data-testid="bloque-receptor"] input')
          }}
          onTipo={(t) => {
            docTipo = t
            limpiarError()
          }}
          onNro={(n) => {
            docNro = n
            limpiarError()
          }}
          onCondicion={(c) => {
            condicionIva = c
            limpiarError()
          }}
        />
      {/if}
    {/if}
  </div>
  {#snippet pie()}
    {#if verSumar && enMixto && faltaEfectivoCentavos === null && !enviando}
      <!-- Mixto: «Pagar solo una parte» queda a mano en el pie para sumar otro medio (ADR 0028). -->
      <div class="flex-1"><CobroSumar medios={mediosDisponiblesParaSumar} {enviando} {fiadoEnabled} onSumar={sumarMedio} enPie /></div>
    {/if}
    <CobroPie
      {enviando}
      {impresionModo}
      etiqueta={etiquetaPie}
      falta={faltaEfectivoCentavos === null ? null : formatearPantalla(faltaEfectivoCentavos)}
      teclaImprimir={teclas.confirmarImprimir}
      bloqueado={faltaAlgoFiscal || paso === 'selector' || paso === 'pin'}
      enDetalle={paso !== 'selector' && paso !== 'pin'}
      total={formatearPantalla(aCobrarCentavos)}
      totalConRecargo={hayTarjeta && recargoTotalPreview !== null && recargoTotalPreview > 0 ? formatearPantalla(totalACobrarPreview) : null}
      onConfirmar={(imprimir) => void confirmar(imprimir)}
    />
  {/snippet}
</MarcoCobro>
