<script module lang="ts">
  export type { PasoCobro } from './cobro/propsCobro'
</script>

<script lang="ts">
  // Modal de cobro: efectivo, Transferencia/QR/Tarjeta (Manual o integrados), fiado y pagos mixtos 1–5
  // (RF-06, RF-40, RF-47, RF-53, RF-67, RF-71, RF-77, RN-04, RN-15, RN-21, CP-04, CP-29, CP-31, CP-34,
  // CP-37, CP-39, CP-43, HU-04, HU-07, HU-16, HU-18). Sin float ni redondeo de cobros; blindado contra
  // ráfagas del lector. T-DIS-01: la lógica pura vive en lib/tramosCobro y lib/fiscalCobro; la plantilla
  // de cada tramo se queda acá (muta `t` directo) y el resto son componentes de cobro/.
  import { onMount, tick, untrack } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
import { aplicarBilleteRapido, preseleccionarCuenta, TIPOS_DOCUMENTO, cuentasParaMedio, resolverImpresion, restanteCobro, validarCobro, necesitaCuitFactura, CODIGO_FALTA_RECEPTOR, validarDocumento, cuitSugeridoPreseleccionable, textoSinCuenta, textoFiadoSinCliente, superaLimiteFiado, MENSAJE_SIN_MARCA, habilitarPointAMano, PLAZO_SIN_RESPUESTA_S, type AccionBillete, type AptitudCobro, type CuentaCobro, type MedioPago, type ReceptorCobro, type TramoCobroInput, } from '../lib/cobro'
  import { centavosAEntrada, formatearPantalla } from '../lib/dinero'
  import type { PedidoCobrar } from '../lib/ticket'
  import { primerTramoIntegrado, puedeSumarMedio, usaQRIntegrado, type PedidoQR } from '../lib/cobroQR'
import { avisoPendiente as calcularAvisoPendiente, avisosTope as calcularAvisosTope, cuitDeC, derivarReceptor, errorCuitFactura, errorDelNumero, errorFiscalAlConfirmar, faltaAlgoFiscal as hayFaltaFiscal, montoComprobante as calcularMontoComprobante, rubrosConfirmados as calcularRubrosConfirmados, rubrosConfirmadosC as calcularRubrosConfirmadosC, ofrecerIdentificar, puedeCambiarDocumento, MENSAJE_SIN_NEGOCIO } from '../lib/fiscalCobro'
  import { TECLAS_SIN_MOVER } from '../lib/cobroTeclas'
  import ErrorCampo from './base/ErrorCampo.svelte'
import { aPedidoPago, armarTramo, cuentaInicial as cuentaInicialDe, errorMarcaTarjeta, ERRORES_POINT, esIntegradoTramo, montoDe as montoPuro, rotuloCuentaTarjeta, nuevoTramo as nuevoTramoEd, recargoDe as recargoPuro, recargoTotal, recibidoDe, validarIntegrado, vueltoTextoDe as vueltoPuro, pasoDeMedio, valorPrevio, type CampoTramo, type ClaveCampo, type ErrorCobro, type EstadoEdicion, type TramoEd, } from '../lib/tramosCobro'
  import { pinDirecto, pinListo } from '../lib/ventanaPin'
  import { listaMedios } from '../lib/listaMedios'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal } from '../lib/montoEntrada'
  import { diferenciaReparto, faltaSinPago } from '../lib/repartoCobro'
  import { etiquetaMedio, tramoDeSelector } from '../lib/resumenMixto'
  import { guardarPlan, retomarPlan, tomarPlan, type PagoPlan, type PlanCobro } from '../lib/planCobro'
  import { usaPointIntegrado } from '../lib/cobroQR'
  import { recordarTerminalAMano, terminalAMano, ultimaTerminalAMano, type TerminalOfrecida } from '../lib/terminalTarjeta'
  import { internet, observarInternet } from '../lib/enLinea.svelte'
  import { ErrorApi, mensajeError, sinAvisoDeConexion } from '../lib/api'
  import { crearClienteDevolucionPartes, sinResolver, type DevolucionParte } from '../lib/devolucionPartes'
  import { cargarRecargosCuotas, porcentajeDePb, type RecargoCuotas } from '../lib/recargosCuotas'
  import { esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
  import { api } from '../stores/sesion.svelte'
  import { operador } from '../stores/operador.svelte'
  import { ticket } from '../stores/ticket.svelte'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import DevolucionesPartes from './cobro/DevolucionesPartes.svelte'
  import AvisoPuntoDecimal from './AvisoPuntoDecimal.svelte'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Icono from './base/Icono.svelte'
  import Ventana from './base/Ventana.svelte'
  import BandaCobro from './cobro/BandaCobro.svelte'
  import CobroAvisosTope from './cobro/CobroAvisosTope.svelte'
  import CobroReceptor from './cobro/CobroReceptor.svelte'
  import CuentaCobroVista from './cobro/CuentaCobro.svelte'
  import ElegirOpcion from './cobro/ElegirOpcion.svelte'
  import FacturaCobro from './cobro/FacturaCobro.svelte'
  import MediosCobro from './cobro/MediosCobro.svelte'
  import PanelEfectivo from './cobro/PanelEfectivo.svelte'
  import PanelFiado from './cobro/PanelFiado.svelte'
  import { tomarCambiarClienteFiado } from './cobro/contextoFiado'
  import PanelQR from './cobro/PanelQR.svelte'
  import RecuadroImporte from './cobro/RecuadroImporte.svelte'
  import PanelTarjeta from './cobro/PanelTarjeta.svelte'
  import PanelTransferencia from './cobro/PanelTransferencia.svelte'
  import PagosAnotados, { type PagoAnotado } from './cobro/PagosAnotados.svelte'
  import PieCobro from './cobro/PieCobro.svelte'
  import RegistrandoCobro from './cobro/RegistrandoCobro.svelte'
  import SinInternet from './cobro/SinInternet.svelte'
  import { bandaCobro, detalleCuenta, etiquetaPrincipal, montoFacturaPedida, negocioListoParaFacturar, ofreceFacturaEnCobro, textoErrorCobro, textoFactura } from './cobro/vistaCobro'
  import type { PasoCobro, PropsModalCobro } from './cobro/propsCobro'

  let {
    totalFinalCentavos, pagosParciales = [], cliente = null, fiadoEnabled = true, controlarLotes = false, cuentas: cuentasCaja = [], facturar = false,
    cuitsFacturables = [], impresionModo = 'preguntar', impresionDefault = 'no_imprimir', enviando = false,
    errorExterno = null, codigoErrorExterno = null,
    teclas = { billete1000: 'F5', billete2000: 'F6', billete10000: 'F7', billete20000: 'F8', justo: 'J', confirmarImprimir: 'P' },
    qrIntegrado = false, pointIntegrado = false, manualQR = null, manualTransferencia = null, manualPoint = null,
    onPedirQR, onPedirTransferencia, onPedirPoint, onPasoChange, onCampoTextoChange, onConfirmarCobro, onCancelar,
    onPartesDevueltas, onDevuelto, onLimpiarError, cargarAptitud, articulos = null, onFacturar, medioInicial = null, cuentaMedioInicial = null, debeDesde = null,
    onSoltar = null,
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
  // «Imprimir el ticket» (RF-47): null = lo que diga Configuración.
  let imprimirElegido = $state<boolean | null>(null)

  // Pasos de la misma ventana (lienzo K-Negocio y K-Receptor): la lista de cuentas y los datos del cliente.
  let subvista = $state<'cuenta' | 'receptor' | 'negocio' | 'devolucion' | 'devolver' | null>(null)
  let negocioPropuesto = $state('')
  let tramoElegirId = $state<number | null>(null)
  let cuentaPropuesta = $state<number | null>(null)
  let opcionRubro = $state<'sugerida' | 'igual' | null>(null)

  // T-PC3-05: aptitud de cuentas, tope y receptor (lógica en lib/cobro.ts y lib/fiscalCobro.ts).
  let aptitud = $state<AptitudCobro | null>(null)
  // El Point de este ticket pasado a manual se termina a mano con su cuenta, aunque sea «solo Point» (RN-14).
  const cuentas = $derived(
    habilitarPointAMano(cuentasCaja, [...(manualPoint === null ? [] : [manualPoint.cuentaCobroId]), ...(aptitud?.pointAMano ?? [])]),
  )
  const cuentasTransferencia = $derived(cuentasParaMedio(cuentas, 'TRANSFERENCIA'))
  const cuentasQr = $derived(cuentasParaMedio(cuentas, 'QR'))
  // Las que cobran a mano o, mientras no se pasó a manual, con el Point (el backend rechaza el otro modo).
  const cuentasTarjeta = $derived(
    cuentasParaMedio(cuentas, 'TARJETA').filter(
      (c) => c.admiteTarjetaManual !== false || (manualPoint === null && usaPointIntegrado(qrIntegrado, pointIntegrado, c)),
    ),
  )

  // Lo que falta cobrar: el total menos los parciales aprobados (aritmética entera).
  const aCobrarCentavos = $derived(restanteCobro(totalFinalCentavos, pagosParciales))

  const enMixto = $derived(tramos.length > 1)
  // Una sola pantalla (decisión del Dueño, 2026-12-26): un pago en el panel y los demás anotados en su renglón. El
  // que se ve vale «lo que falta» mientras no se le escriba otro monto; los anotados tienen el suyo fijo.
  let idVisible = $state<number | null>(null)
  // Tras «Agregar» no hay ninguno en el panel: falta elegir con qué se paga el resto.
  const SIN_PANEL = -1
  const tramoVisible = $derived(idVisible === SIN_PANEL ? null : (tramos.find((t) => t.id === idVisible) ?? tramos[tramos.length - 1] ?? null))
  const tramoEfectivo = $derived(tramos.find((t) => t.medio === 'EFECTIVO') ?? null)
  const tramoFiado = $derived(tramos.find((t) => t.medio === 'FIADO') ?? null)

  const montoDe = (t: TramoEd): number | null => montoPuro(t, tramos, aCobrarCentavos)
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

  let cuentasConfirmadas = $state<number[]>([])
  let receptorAbierto = $state(false)
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicionIva = $state('5')
  let receptorForzado = $state(false)
  // «Cambiar» sobre el documento que la venta ya tenía guardado (se reabrió el cobro).
  let corrigiendo = $state(false)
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
      aptitud, receptorForzado, receptorAbierto, hayComprobante, montoComprobanteCentavos: montoComprobante, docTipo, docNro, condicionIva, corrigiendo,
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

  // Recargo de cuotas de todos los tramos de tarjeta; null si alguno no es válido.
  const recargoTotalPreview = $derived(recargoTotal(tramos, aCobrarCentavos))
  const totalACobrarPreview = $derived(aCobrarCentavos + (recargoTotalPreview ?? 0))

  const vistaTramos = $derived(tramos.map((t) => ({ medio: t.medio, cuentaCobroId: t.cuentaId, integrado: esIntegrado(t) })))
  const indiceIntegrado = $derived(primerTramoIntegrado(vistaTramos, (v) => v.integrado))
  // Lo digital se pide primero y de a uno: el que se ve o, si ese no va por Mercado Pago, el primero anotado.
  const tramoIntegrado = $derived(
    tramoVisible !== null && esIntegrado(tramoVisible) ? tramoVisible : indiceIntegrado === -1 ? null : tramos[indiceIntegrado],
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

  /** Enfoca el campo con error o el principal del medio visible; sin ninguno, la ventana (nunca queda en `body`). */
  function enfocarPrincipal(): void {
    void tick().then(() => {
      if (!dialogoEl) return
      const t = tramoVisible
      const base = t === null ? '' : `[data-tramo="${t.id}"] `
      const campos = t === null ? [] : ['recibido', 'marca', 'cuotas', 'cuenta', 'monto']
      for (const s of ['[aria-invalid="true"]', ...campos.map((c) => `${base}[data-campo="${c}"]`)]) {
        const el = dialogoEl.querySelector<HTMLElement>(`${s}:not(:disabled)`)
        if (el !== null && el.offsetParent !== null) return el.focus()
      }
      dialogoEl.focus()
    })
  }

  const nuevoTramo = (medio: MedioPago, cuentaId: number | null = null): TramoEd => nuevoTramoEd(proximoId++, medio, cuentaId)
  const conPointIntegrado = (c: CuentaCobro): boolean => usaPointIntegrado(qrIntegrado, pointIntegrado, c)

  /** Las terminales que puede usar este pago: aptas para el ticket y no usadas en otro (U-113). */
  const terminalesPara = (tramoId: number | null): TerminalOfrecida[] =>
    cuentasTarjeta
      .filter((c) => aptitud === null || aptitud.cuentas.find((a) => a.id === c.id)?.apta === true)
      .filter((c) => !tramos.some((t) => t.id !== tramoId && t.medio === 'TARJETA' && t.cuentaId === c.id))
      .map((c) => ({ id: c.id, conPoint: conPointIntegrado(c), admiteAMano: c.admiteTarjetaManual !== false, cuit: c.cuit }))

  function cuentaInicial(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): number | null {
    const id = cuentaInicialDe(medio, tramos, cuentasDe(medio), aptitud, qrIntegrado, pointIntegrado)
    // Con el Point propuesto se queda el Point; a mano, la última terminal usada (U-113), siempre del mismo CUIT que la
    // propuesta (RN-16: la del CUIT sugerido).
    if (medio !== 'TARJETA' || cuentasTarjeta.some((c) => c.id === id && conPointIntegrado(c))) return id
    return ultimaTerminalAMano(terminalesPara(null), cuentasTarjeta.find((c) => c.id === id)?.cuit ?? null) ?? id
  }

  // La cuenta del Point que se dejó al pasar a «A mano», para volver a ella.
  let pointDejado: number | null = null

  /** «Con el Point» / «A mano»: a mano propone la última terminal a mano usada, no la del Point (U-113). */
  function elegirModoTarjeta(t: TramoEd, aMano: boolean): void {
    t.forzarManual = aMano
    const elegida = cuentaDe(t)
    if (manualPoint === null && elegida !== null) {
      // Un Point de este ticket ya pasado a manual se queda: ahí pagó el cliente (RN-14).
      if (aMano && conPointIntegrado(elegida) && !aptitud?.pointAMano?.includes(elegida.id)) {
        pointDejado = elegida.id
        const id = terminalAMano(elegida.id, terminalesPara(t.id))
        if (id !== elegida.id) {
          t.cuentaId = id
          t.cuentaManual = true
        }
      } else if (!aMano && !conPointIntegrado(elegida)) {
        const point = cuentasTarjeta.find((c) => c.id === pointDejado) ?? cuentasTarjeta.find(conPointIntegrado)
        if (point) {
          t.cuentaId = point.id
          t.cuentaManual = true
        }
      }
    }
    limpiarError()
    enfocar(`[data-tramo="${t.id}"] [data-campo="${aMano ? 'marca' : 'cuotas'}"]`)
  }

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

  // Tabla de recargos por cuotas del Dueño (T-NUE-15): con tabla, el recargo de cada tarjeta sale de ella.
  let recargos = $state<RecargoCuotas[]>([])
  const leerRecargos = (): void => void cargarRecargosCuotas(api).then((t) => (recargos = t), () => {})
  $effect(() => {
    if (recargos.length === 0) return
    for (const t of tramos) {
      if (t.medio !== 'TARJETA') continue
      const fila = recargos.find((x) => String(x.cuotas) === t.cuotas) ?? recargos[0]
      if (t.cuotas !== String(fila.cuotas)) t.cuotas = String(fila.cuotas)
      const pct = porcentajeDePb(fila.recargoPb)
      if (t.recargoPct !== pct) t.recargoPct = pct
    }
  })
  $effect(() => {
    if (codigoErrorExterno === 'recargo_distinto') leerRecargos()
  })
  // M6: el ticket cambió en otra pestaña: lo que se sabía de sus rubros y del tope ya no vale.
  $effect(() => {
    if (codigoErrorExterno !== 'ticket_modificado') return
    void untrack(() => cargarAptitud?.())?.then((a) => {
      if (a !== null) aplicarAptitud(a)
    }, () => {})
  })

  // Salir de un cobro mixto devolviendo lo cobrado (T-NUE-17, ADR 0094). Lo que queda sin resolver se ve acá.
  const clienteDevolucion = crearClienteDevolucionPartes(api)
  let devoluciones = $state<DevolucionParte[]>([])
  let devolviendo = $state(false)

  const mensajeDe = (e: unknown): string => mensajeError(e)

  /** Devolver plata siempre se pregunta antes, también con el Dueño en la caja, que no pasa por la ventana del PIN. */
  function preguntarDevolver(): void {
    if (enviando || devolviendo) return
    limpiarError()
    subvista = 'devolver'
  }

  function devolverPartes(): void {
    const venta = ticket.estado.venta
    if (venta === null || enviando || devolviendo) return
    limpiarError()
    const devuelto = cobradoCentavos
    ventanaPin.pedir({
      para: 'Para devolver',
      que: formatearPantalla(cobradoCentavos),
      linea: `Devolver ${formatearPantalla(cobradoCentavos)} y salir del cobro`,
      enviar: async (pin) => {
        devolviendo = true
        try {
          const hechas = await clienteDevolucion.devolver(venta.id, pin)
          onPartesDevueltas?.()
          await ticket.cargar()
          devoluciones = sinResolver(hechas)
          if (devoluciones.length === 0) {
            onCancelar()
            onDevuelto?.(devuelto)
          } else {
            // La venta volvió a editarse: desde acá solo se termina de devolver y se vuelve al ticket.
            subvista = 'devolucion'
          }
          return { listo: true }
        } catch (e) {
          if (e instanceof ErrorApi && esErrorDePin(e.codigo)) return resultadoErrorPin(e.codigo, e.message)
          mostrarAviso(mensajeDeDevolver(e))
          return { listo: true }
        } finally {
          devolviendo = false
        }
      },
      alErrorDirecto: (e) => mostrarAviso(mensajeDeDevolver(e)),
    })
  }

  const mensajeDeDevolver = (e: unknown): string =>
    e instanceof ErrorApi && e.codigo === 'parte_facturada' ? 'Esa parte ya tiene factura: se devuelve desde la venta, con su nota de crédito.' : mensajeDe(e)

  async function noSalioDevolucion(id: number, pin: string): Promise<string | null> {
    if (devolviendo) return null
    devolviendo = true
    limpiarError()
    try {
      const d = await clienteDevolucion.noSalio(id, pin)
      devoluciones = sinResolver(devoluciones.map((x) => (x.id === d.id ? d : x)))
      return null
    } catch (e) {
      return mensajeDe(e)
    } finally {
      devolviendo = false
    }
  }

  async function operarDevolucion(op: (id: number) => Promise<DevolucionParte>, id: number): Promise<void> {
    if (devolviendo) return
    devolviendo = true
    limpiarError()
    try {
      const d = await op(id)
      devoluciones = sinResolver(devoluciones.map((x) => (x.id === d.id ? d : x)))
      if (d.estado === 'PENDIENTE') mostrarAviso('No pudimos confirmar la devolución. Reintentá.')
    } catch (e) {
      mostrarAviso(mensajeDe(e))
    } finally {
      devolviendo = false
    }
  }

  onMount(() => {
    const bajaRed = observarInternet()
    leerRecargos()
    void clienteDevolucion.pendientes().then((l) => (devoluciones = sinResolver(l)), () => {})
    const aptitudLeida = (cargarAptitud?.() ?? Promise.resolve(null)).then((a) => {
      if (a !== null) aplicarAptitud(a)
    }, () => {})
    onPasoChange?.('selector')
    onCampoTextoChange?.(false)
    dialogoEl?.focus()
    const venta = ticket.estado.venta
    const plan = venta === null ? null : tomarPlan(venta.id)
    const retomado = plan === null ? null : retomarPlan(plan, aCobrarCentavos)
    if (plan !== null && retomado !== null) retomar(plan, retomado.pagos)
    // «Pasar a Manual»: el medio a mano en la misma cuenta, con su aviso (RF-77, RN-03, RN-14).
    const manual = manualQR ?? manualTransferencia ?? manualPoint
    if (manual !== null) {
      const medio: MedioPago = manualQR !== null ? 'QR' : manualTransferencia !== null ? 'TRANSFERENCIA' : 'TARJETA'
      const anotado = tramos.find((t) => t.medio === medio && t.cuentaId === manual.cuentaCobroId) ?? null
      if (anotado === null) {
        tramos = []
        ELEGIR[medio]()
        if (tramos[0]) {
          tramos[0].cuentaId = manual.cuentaCobroId
          tramos[0].cuentaManual = true
        }
      } else mostrarTramo(anotado.id)
    } else if (medioInicial !== null) {
      // Desde una espera terminada se abre en el medio tocado, para el pago que no entró; lo demás sigue anotado.
      if (plan !== null) tramos = tramos.filter((t) => t.id !== idPedido)
      idVisible = SIN_PANEL
      ELEGIR[medioInicial]()
      const t = tramoVisible
      if (t !== null && cuentasDe(t.medio).some((c) => c.id === cuentaMedioInicial)) {
        t.cuentaId = cuentaMedioInicial
        t.cuentaManual = true
      }
    }
    if (tramos.length === 0) elegirEfectivo() // T-DIS-05 (decisión 1): el cobro abre con Efectivo elegido
    porSeguir = retomado?.seguir === true && manual === null && medioInicial === null
    void aptitudLeida.then(tick).then(() => seguirSolo())
    return () => {
      bajaRed()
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

  // Importe que quedó en pocos pesos por el punto del numérico: se avisa bajo su campo.
  let marcaPunto = $state<{ id: number; campo: 'recibido' | 'monto'; entrada: string | null } | null>(null)
  const marcaDe = (t: TramoEd, campo: 'recibido' | 'monto'): string | null =>
    marcaPunto?.id === t.id && marcaPunto.campo === campo ? marcaPunto.entrada : null

  function alTeclearRecibido(t: TramoEd, ev: KeyboardEvent): void {
    // El punto del teclado numérico es la coma decimal; los demás puntos son miles (lib/montoEntrada).
    if (esPuntoNumerico(ev) && !esDeRafaga(ev)) {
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
    marcaPunto = { id: t.id, campo: 'recibido', entrada: marcaPuntoDecimal(campo.value) }
    if (!intentarRestaurarTrasRafaga({ id: t.id, campo: 'recibido' }, valor, ev)) {
      t.recibido = valor
      limpiarError()
    }
    campo.value = formatearEntrada(t.recibido).replace('$', '')
  }

  const alEditarPin = (ev: Event): void => editar('textoPin', ev, (v) => (textoPin = v))
  const alEditarCampoTexto = (t: TramoEd, campo: CampoTramo, ev: Event): void => editar({ id: t.id, campo }, ev, (v) => (t[campo] = v))

  // «Monto» se ve con miles ($ es la unidad del campo) y se guarda como entrada canónica, igual que «Recibió». Vacío
  // vale lo que falta: mientras se borra para escribir otro se ve vacío, y al salir del campo vuelve a mostrarlo.
  let montoBorrado = $state<number | null>(null)
  const montoALaVista = (t: TramoEd): string => {
    if (t.monto === '' && montoBorrado === t.id) return ''
    return formatearEntrada(t.monto === '' ? centavosAEntrada(montoDe(t) ?? 0) : t.monto).replace('$', '')
  }

  function alEditarMontoMedio(t: TramoEd, ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const valor = entradaDesdeTexto(campo.value)
    marcaPunto = { id: t.id, campo: 'monto', entrada: marcaPuntoDecimal(campo.value) }
    if (!intentarRestaurarTrasRafaga({ id: t.id, campo: 'monto' }, valor, ev)) {
      t.monto = valor
      montoBorrado = valor === '' ? t.id : null
      limpiarError()
    }
    // Tras una ráfaga los tramos se restauran: se lee el de ahora.
    campo.value = montoALaVista(tramos.find((x) => x.id === t.id) ?? t)
  }

  // El punto del teclado numérico es la coma decimal (como en «Recibió»).
  function alTeclearMonto(t: TramoEd, ev: KeyboardEvent): void {
    if (!esPuntoNumerico(ev) || esDeRafaga(ev)) return
    ev.preventDefault()
    t.monto = conComaDecimal(t.monto === '' && montoBorrado !== t.id ? centavosAEntrada(montoDe(t) ?? 0) : t.monto)
    limpiarError()
  }

  /** Lo que falta cobrar sin contar el pago que se ve: el importe grande de la franja. */
  const faltaCobrarCentavos = $derived(faltaSinPago(tramoVisible?.id ?? null, tramos, aCobrarCentavos))
  /** Lo que ya cubre un pago: en efectivo, lo recibido. */
  const cubre = (t: TramoEd): number =>
    t.medio === 'EFECTIVO' ? Math.min(recibidoDe(t) ?? 0, faltaSinPago(t.id, tramos, aCobrarCentavos)) : montoOCero(t)

  // Lo cargado en un medio que salió del cobro: vuelve al elegirlo otra vez. No es un pago y muere con el cobro.
  const recordado: Partial<Record<MedioPago, TramoEd>> = {}

  function descartar(t: TramoEd): void {
    recordado[t.medio] = { ...t }
    tramos = tramos.filter((x) => x.id !== t.id)
  }

  /** Vuelca en un tramo nuevo lo recordado de su medio; el monto se calcula de nuevo. */
  function recuperar(nuevo: TramoEd): void {
    const antes = recordado[nuevo.medio]
    if (!antes) return
    delete recordado[nuevo.medio]
    const { marca, cuotas, recargoPct, lote, cupon, recibido, forzarManual } = antes
    Object.assign(nuevo, { marca, cuotas, recargoPct, lote, cupon, recibido, forzarManual })
    // Las cuotas y el recargo que ya no están en la tabla los corrige el efecto de `recargos`.
    if (antes.cuentaId === null || !(antes.cuentaManual || lote !== '' || cupon !== '')) return
    const sigue = cuentasDe(nuevo.medio).some((c) => c.id === antes.cuentaId)
    if (sigue && !tramos.some((x) => x.medio === nuevo.medio && x.cuentaId === antes.cuentaId)) {
      nuevo.cuentaId = antes.cuentaId
      nuevo.cuentaManual = true
    } else {
      // El cupón era de esa terminal.
      nuevo.lote = ''
      nuevo.cupon = ''
    }
  }

  /** Deja fijo el monto de un pago al pasar a otro; el que no cubre nada no queda anotado. */
  function anotar(t: TramoEd): void {
    const monto = cubre(t)
    if (monto <= 0) descartar(t)
    else {
      t.monto = centavosAEntrada(monto)
      // Anotado con su cuenta a la vista: al volver a calcular la propuesta, ese pago no cambia de cuenta (RN-16).
      if (t.cuentaId !== null) t.cuentaManual = true
    }
  }

  export function mostrarAviso(mensaje: string): void {
    audio.error()
    errorLocal = mensaje
  }

  /** Volvió la conexión: el aviso de que no la había se va solo (F-021). Cualquier otro queda. */
  export function alVolverLaConexion(): void {
    errorLocal = sinAvisoDeConexion(errorLocal)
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

  /** Trae un pago al panel: el que estaba queda anotado y este pasa a valer lo que falta. */
  function mostrarTramo(id: number, enfocarCampo = false): void {
    const t = tramos.find((x) => x.id === id)
    if (!t) return
    const anterior = tramoVisible
    if (anterior !== null && anterior.id !== id) {
      anotar(anterior)
      // Si el que estaba no tenía nada, este conserva su monto: lo eligió el cajero.
      if (tramos.some((x) => x.id === anterior.id)) t.monto = ''
    }
    // En efectivo manda lo recibido: el monto se vuelve a calcular con lo que se escriba.
    if (t.medio === 'EFECTIVO' && t.id !== anterior?.id) t.monto = ''
    idVisible = id
    subvista = null
    montoBorrado = null
    if (paso !== 'pin') cambiarPaso(pasoDeMedio(t.medio))
    if (enfocarCampo) enfocarMedio(t)
    else if (anterior !== null && anterior.id !== id) enfocarPrincipal()
  }

  /** El foco al elegir un medio: el dato que se carga con más frecuencia (RN-15). */
  function enfocarMedio(t: TramoEd): void {
    const base = `[data-tramo="${t.id}"] `
    if (t.medio === 'EFECTIVO') enfocar(`${base}[data-campo="recibido"]`)
    else if (t.medio === 'FIADO') void tick().then(() => dialogoEl?.focus())
    else enfocar(`${base}[data-campo="${t.medio !== 'TARJETA' ? 'cuenta' : esIntegrado(t) ? 'cuotas' : 'marca'}"]`)
  }

  /**
   * Tocar un medio (lista, Alt+N, ↑/↓). Si el pago que se ve ya cubre lo que falta, es cambiar de medio; si cubre
   * solo una parte, queda anotado y el resto va con el medio tocado. Un medio ya anotado vuelve al panel.
   */
  function elegir(m: MedioPago): void {
    if (enviando || paso === 'pin') return
    porSeguir = false
    const actual = tramoVisible
    const cubierto = actual === null ? 0 : cubre(actual)
    const enParte = actual !== null && cubierto > 0 && cubierto < faltaCobrarCentavos
    const digital = m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA'
    const mismo = actual?.medio === m
    if (mismo && !(enParte && digital)) {
      const otro = tramos.find((t) => t.medio === m && t.id !== actual.id)
      if (otro) mostrarTramo(otro.id, true)
      return
    }
    const anotado = mismo ? undefined : tramos.find((t) => t.medio === m)
    if (anotado) return mostrarTramo(anotado.id, true)
    if (m === 'FIADO' && !fiadoEnabled) return mostrarAviso('El pago fiado no está habilitado.')
    if (digital && cuentasDe(m).length === 0) return mostrarAviso(textoSinCuenta(m))
    if ((enParte || (actual === null && tramos.length > 0)) && !puedeSumarMedio(m, tramos, pagosParciales)) return mostrarAviso('Podés cobrar con hasta 5 pagos por venta.')
    // El mismo medio y la misma cuenta no se repiten en una venta.
    if (mismo && !cuentasDe(m).some((c) => !tramos.some((t) => t.medio === m && t.cuentaId === c.id))) {
      return mostrarAviso('Para otro pago con el mismo medio hace falta otra cuenta. Elegí otro medio para el resto.')
    }
    if (actual !== null) {
      if (enParte) anotar(actual)
      else descartar(actual)
    }
    const nuevo = nuevoTramo(m, digital ? cuentaInicial(m) : null)
    // Un segundo pago del mismo medio arranca vacío.
    if (!mismo) recuperar(nuevo)
    tramos = [...tramos, nuevo]
    idVisible = nuevo.id
    textoPin = ''
    subvista = null
    montoBorrado = null
    limpiarError()
    cambiarPaso(pasoDeMedio(m))
    enfocarMedio(nuevo)
    // Lo recuperado queda seleccionado: escribir otro importe lo reemplaza, no se le pega atrás.
    if (nuevo.recibido !== '') void tick().then(() => dialogoEl?.querySelector<HTMLInputElement>(`[data-tramo="${nuevo.id}"] [data-campo="recibido"]`)?.select())
  }

  export const elegirEfectivo = (): void => elegir('EFECTIVO')
  export const elegirTransferencia = (): void => elegir('TRANSFERENCIA')
  export const elegirQr = (): void => elegir('QR')
  export const elegirTarjeta = (): void => elegir('TARJETA')
  export const elegirFiado = (): void => elegir('FIADO')

  // Fiado sin cliente: se pide ahí mismo (el mismo camino que «Cambiar cliente»).
  const elegirCliente = tomarCambiarClienteFiado()
  const sinCliente = $derived(cliente === null && tramos.some((t) => t.medio === 'FIADO'))

  /** Se ve el fiado sin cliente con su botón: la tecla de asignar cliente hace lo mismo. */
  export function faltaCliente(): boolean {
    return elegirCliente !== null && cliente === null && tramoVisible?.medio === 'FIADO' && vista === null && !enviando
  }

  /** Se ve «Pedir factura» y se puede tocar: la tecla que muestra hace lo mismo (F-003). */
  export function puedePedirFactura(): boolean {
    return facturaALaVista && pedirFactura !== null && !pedirFactura.enviando && vista === null
  }

  /** La caja va a cerrar el cobro para elegir el cliente: lo anotado se retoma al volver. */
  export function alElegirCliente(): void {
    guardar(null)
  }

  /** Guarda lo anotado mientras la ventana está cerrada (lib/planCobro). */
  function guardar(pedidoId: number | null, imprimir = imprimirElegido): void {
    const venta = ticket.estado.venta
    if (venta === null || tramos.length === 0) return
    guardarPlan({
      ventaId: venta.id,
      aCobrarCentavos,
      pagos: tramos.map((t) => ({ tramo: { ...t }, montoCentavos: montoOCero(t) })),
      pedidoId,
      visibleId: tramoVisible?.id ?? null,
      datos: { docTipo, docNro, condicionIva, cuitFactura: cuitFacturaElegido, cuentasConfirmadas: [...cuentasConfirmadas], cuitsCConfirmados: [...cuitsCConfirmados], imprimir, corrigiendo },
    })
  }

  // El pago que se pidió por Mercado Pago, ya con su número en esta ventana.
  let idPedido = -1

  function retomar(plan: PlanCobro, pagos: readonly PagoPlan[]): void {
    let visible: number | null = null
    tramos = pagos.map((p) => {
      const t = { ...p.tramo, id: proximoId++ }
      if (p.tramo.id === plan.pedidoId) idPedido = t.id
      if (p.tramo.id === plan.visibleId) visible = t.id
      return t
    })
    const d = plan.datos
    docTipo = d.docTipo
    docNro = d.docNro
    condicionIva = d.condicionIva
    cuitFacturaElegido = d.cuitFactura
    cuentasConfirmadas = d.cuentasConfirmadas
    cuitsCConfirmados = d.cuitsCConfirmados
    imprimirElegido = d.imprimir
    corrigiendo = d.corrigiendo === true
    idVisible = visible ?? tramos[tramos.length - 1].id
    const t = tramoVisible
    if (t !== null) cambiarPaso(pasoDeMedio(t.medio))
    enfocarPrincipal()
  }

  /**
   * Entró el pago por Mercado Pago y lo demás ya estaba anotado: el cobro sigue solo, una única vez. Si hace falta
   * algo de la persona (PIN, documento, rubro, cliente), queda en pantalla y espera.
   */
  let porSeguir = $state(false)
  function seguirSolo(): void {
    if (!porSeguir) return
    porSeguir = false
    if (dialogoEl === undefined || enviando || vista !== null || paso === 'selector' || paso === 'pin') return
    if (avisoPendiente !== null || receptor.bloquea || pidePin || noSuma || sinCliente) return
    void confirmar()
  }

  /** «Agregar»: el pago que se ve queda anotado y se elige con qué se paga el resto. */
  export function agregarPago(): void {
    const t = tramoVisible
    if (t === null || enviando || paso === 'pin' || vista !== null) return
    const cubierto = cubre(t)
    // Vacío o ya cubierto no hay nada que agregar: Enter cobra (también para quien venía tocando J y Enter).
    if (cubierto <= 0 || cubierto >= faltaCobrarCentavos) return
    if (tramos.length + aprobados.length >= 5) return mostrarAviso('Podés cobrar con hasta 5 pagos por venta.')
    anotar(t)
    idVisible = SIN_PANEL
    montoBorrado = null
    limpiarError()
    cambiarPaso('selector')
    void tick().then(() => dialogoEl?.focus())
  }

  function quitarTramo(id: number): void {
    if (enviando || paso === 'pin' || id === tramoVisible?.id) return
    tramos = tramos.filter((t) => t.id !== id)
    limpiarError()
    enfocarPrincipal()
  }

  export function aplicarBillete(accion: AccionBillete): void {
    if (enviando || paso === 'selector' || paso === 'pin' || tramoEfectivo === null || tramoEfectivo.id !== tramoVisible?.id) return
    const objetivo = montoDe(tramoEfectivo)
    const totalEf = objetivo !== null && objetivo > 0 ? objetivo : 0
    const nuevo = aplicarBilleteRapido(recibidoDe(tramoEfectivo) ?? 0, accion, totalEf)
    tramoEfectivo.recibido = nuevo === 0 ? '' : centavosAEntrada(nuevo)
    limpiarError()
  }

  // Lienzo K-Fiado: un fiado que pasa el límite muestra el campo del PIN apenas se elige (RN-21), sin apretar antes
  // «Anotar». El paso sigue siendo «fiado»: ↑/↓ y Alt+N siguen cambiando de medio. Con un pago por Mercado Pago pendiente, el PIN se pide al cobrar el resto.
  const sinPin = $derived(pinDirecto(operador.operador))
  const pidePinDirecto = $derived(
    !sinPin && paso === 'fiado' && tramoIntegrado === null && tramoFiado !== null && fiadoEnabled && cliente !== null &&
      superaLimiteFiado({ saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos }, montoOCero(tramoFiado)),
  )
  const pidePin = $derived(paso === 'pin' || pidePinDirecto)
  $effect(() => {
    if (!pidePinDirecto) return
    // Después de los focos que acompañan al cambio de medio.
    const t = setTimeout(() => {
      // Mientras se escribe el monto del fiado, el foco no salta.
      if ((document.activeElement as HTMLElement | null)?.dataset.campo !== 'monto') campoPin?.focus()
    }, 0)
    return () => clearTimeout(t)
  })

  /** El PIN tipeado si sirve para mandarlo; si no, avisa, vuelve al campo y da null. */
  function pinIngresado(): string | null {
    const pin = textoPin.trim()
    if (pinListo(pin)) return pin
    mostrarAviso(pin === '' ? 'Ingresá el PIN del Dueño.' : 'El PIN tiene entre 4 y 8 números.')
    void tick().then(() => campoPin?.focus())
    return null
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
    const terminales = lista.flatMap((t) =>
      t.medio === 'TARJETA' && cuentasTarjeta.some((c) => c.id === t.cuentaCobroId && !conPointIntegrado(c)) ? [t.cuentaCobroId] : [],
    )
    const ok = await onConfirmarCobro(pedido)
    if (ok) for (const id of terminales) if (typeof id === 'number') recordarTerminalAMano(id)
    if (!ok && (paso === 'pin' || pidePinDirecto)) {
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

  /** Arma los pagos a mano; con el primer error lo muestra y da null. */
  function armarTramos(pagos: readonly TramoEd[]): TramoCobroInput[] | null {
    const lista: TramoCobroInput[] = []
    for (const t of pagos) {
      const monto = montoDe(t)
      // Lo recibido vacío es que pagó justo (propuesta 0141); lo escrito que no alcanza o no se entiende sigue avisando.
      const justo = t.medio === 'EFECTIVO' && t.recibido.trim() === '' && monto !== null && monto > 0
      const armado = armarTramo(justo ? { ...t, recibido: centavosAEntrada(monto) } : t, monto, controlarLotes)
      const error = armado.ok ? errorMarcaTarjeta(t) : armado.error
      if (!armado.ok || error !== null) {
        mostrarTramo(t.id) // el tramo con el error se ve (sin mover el foco si el error no lo pide)
        if (error !== null) fallar(error)
        return null
      }
      lista.push(armado.tramo)
    }
    return lista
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
    // Lo demás se revisa antes de pedir el pago: cuando entre, el cobro sigue solo.
    if (armarTramos(tramos.filter((x) => x.id !== t.id && !esIntegrado(x))) === null) return
    limpiarError()
    guardar(t.id, forzarImprimir ? true : imprimirElegido)
    const pedido: PedidoQR = { cuentaCobroId: v.cuentaCobroId, montoCentavos: v.montoCentavos, imprimir: forzarImprimir ? true : imprimirElegido, ...camposFiscales() }
    let mensaje: string | null | undefined
    if (t.medio === 'QR') mensaje = await onPedirQR?.(pedido)
    else if (t.medio === 'TRANSFERENCIA') mensaje = await onPedirTransferencia?.(pedido)
    else mensaje = await onPedirPoint?.({ ...pedido, cuotas: v.cuotas as number, recargoPb: v.recargoPb as number })
    if (mensaje) mostrarAviso(mensaje)
  }

  export async function confirmar(forzarImprimir = false, aMano = false): Promise<void> {
    if (enviando) return
    porSeguir = false
    if (paso === 'selector') {
      mostrarAviso('Elegí un medio de pago (1 Efectivo, 2 Transf., 3 QR, 4 Tarjeta o 5 Fiado).')
      return
    }

    if (paso === 'pin') {
      const pin = pinIngresado()
      if (pin === null) return
      limpiarError()
      await enviarCobro(tramosPendientes, imprimirPendiente, pin)
      return
    }

    // En un paso de la ventana, Enter y «P» hacen lo que dice su botón principal: nunca cobran (RN-15).
    if (vista === 'devolucion') return onCancelar()
    if (vista === 'devolver') return // devolver plata se confirma solo con el botón
    if (vista === 'cuenta') return usarCuenta()
    if (vista === 'receptor') return seguirDeReceptor()
    if (vista === 'negocio') return usarNegocio()
    if (avisoPendiente !== null) {
      // C3: Enter con el foco en un botón u opción del aviso acciona lo elegido (accionCaja ya hizo preventDefault).
      const activo = document.activeElement
      if (activo instanceof HTMLButtonElement && activo.closest('[data-rubro]') !== null) {
        activo.click()
        return
      }
      if (vista === 'rubro') return seguirRubro()
    }
    // Enter con el foco en «Confirmar a mano» (se llega con Tab): confirma a mano, no manda la orden.
    const foco = document.activeElement
    if (!aMano && foco instanceof HTMLElement && foco.dataset.testid === 'boton-confirmar-a-mano') aMano = true
    const errorFiscal = errorFiscalAlConfirmar({ avisoPendiente, receptorBloquea: receptor.bloquea, docNro })
    if (errorFiscal !== null) {
      if (receptor.bloquea && avisoPendiente === null) subvista = 'receptor'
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

    if (difCentavos !== 0 || faltaEfectivoCentavos !== null) return mostrarAviso(textoDiferencia)
    // Sin cliente, Enter abre el buscador: la pregunta ya está a la vista y no se repite (U-025).
    if (sinCliente) return elegirCliente === null ? mostrarAviso(textoFiadoSinCliente(teclas.asignarCliente ?? 'W')) : elegirCliente()

    // Enter respeta el botón apagado: sin internet el QR no se manda.
    if (!aMano && qrCaido) return mostrarAviso('Sin internet no se puede cobrar con QR. Si ya pagó, cargalo a mano.')

    if (!aMano && tramoIntegrado !== null) {
      await pedirIntegrado(tramoIntegrado, forzarImprimir)
      return
    }

    const lista = armarTramos(tramos)
    if (lista === null) return

    const validacion = validarCobro({
      totalFinalCentavos,
      pagosParciales,
      cliente: cliente ? { saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos } : null,
      fiadoEnabled,
      controlarLotes,
      cuentas,
      tramos: lista,
    })
    if (!validacion.valido) {
      mostrarAviso(validacion.errorMensaje)
      return
    }

    const imprimirFinal = resolverImpresion(impresionModo, impresionDefault, forzarImprimir ? true : imprimirElegido)
    limpiarError()

    if (validacion.superaLimiteFiado && pidePinDirecto) {
      const pin = pinIngresado()
      if (pin !== null) await enviarCobro(lista, imprimirFinal, pin)
      return
    }

    if (validacion.superaLimiteFiado && !sinPin) {
      tramosPendientes = lista
      imprimirPendiente = imprimirFinal
      textoPin = ''
      if (tramoFiado !== null) mostrarTramo(tramoFiado.id)
      cambiarPaso('pin')
      void tick().then(() => campoPin?.focus())
      return
    }

    await enviarCobro(lista, imprimirFinal)
  }

  // En el PIN los demás medios se pueden tocar (lámina K-Fiado): es salir del PIN y elegir.
  const itemsMedios = $derived(listaMedios({ paso: paso === 'pin' ? 'fiado' : paso, medio: tramoVisible?.medio ?? null, enviando, fiadoEnabled, cliente, teclas: teclas.medios,
    cuentas: { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length } }))
  const ELEGIR = { EFECTIVO: elegirEfectivo, TRANSFERENCIA: elegirTransferencia, QR: elegirQr, TARJETA: elegirTarjeta, FIADO: elegirFiado }

  function tocarMedio(m: MedioPago): void {
    if (paso === 'pin') {
      if (m === 'FIADO' || enviando) return
      volverDePin()
    }
    elegir(m)
  }

  /** ↑/↓ cambian de medio (T-DIS-05, decisión 13): el vecino habilitado, sin dar la vuelta. */
  export function moverMedio(delta: -1 | 1): void {
    if (!medioCambiable()) return
    const i = itemsMedios.findIndex((x) => x.elegido)
    for (let j = i + delta; j >= 0 && j < itemsMedios.length; j += delta) {
      if (itemsMedios[j].deshabilitado) continue
      elegir(itemsMedios[j].medio)
      return
    }
  }

  /** Hay un medio elegido y no se está cobrando: ↑/↓ y Alt+N cambian de medio. */
  export function medioCambiable(): boolean {
    return !enviando && vista === null && paso !== 'selector' && paso !== 'pin' && tramos.length >= 1
  }

  const aprobados = $derived(pagosParciales.filter((p) => p.pasadoManual !== true))
  const cobradoCentavos = $derived(aprobados.reduce((s, p) => s + p.montoCentavos, 0))
  // El renglón de pagos: lo ya cobrado y lo anotado, sin el que está en el panel.
  const anotados = $derived<PagoAnotado[]>([
    ...aprobados.map((p, i) => ({ clave: `p${i}`, medio: p.medio, etiqueta: etiquetaMedio(p.medio), monto: formatearPantalla(p.montoCentavos), tramoId: null })),
    ...tramos
      .filter((t) => t.id !== tramoVisible?.id)
      .map((t) => ({ clave: `t${t.id}`, medio: t.medio, etiqueta: etiquetaMedio(t.medio), monto: formatearPantalla(montoOCero(t)), tramoId: t.id })),
  ])

  // Lo recibido en efectivo no alcanza: «Faltan $X» y el resto con otro medio.
  const faltaEfectivoCentavos = $derived.by(() => {
    if (paso === 'pin' || tramoVisible?.medio !== 'EFECTIVO') return null
    const rec = recibidoDe(tramoVisible)
    return rec !== null && rec > 0 && rec < faltaCobrarCentavos ? faltaCobrarCentavos - rec : null
  })
  const difCentavos = $derived(diferenciaReparto(tramos, aCobrarCentavos))
  const faltaCentavos = $derived(faltaEfectivoCentavos ?? Math.max(0, difCentavos))
  const textoDiferencia = $derived(
    faltaCentavos > 0
      ? `Faltan ${formatearPantalla(faltaCentavos)}: tocá otro medio para el resto.`
      : `Sobran ${formatearPantalla(-difCentavos)}: bajá el monto.`,
  )
  const noSuma = $derived(paso !== 'selector' && (difCentavos !== 0 || faltaEfectivoCentavos !== null))

  const qrSinInternet = $derived(!internet.enLinea && qrIntegrado && manualQR === null && cuentasQr.length > 0 && cuentasQr.every((c) => usaQRIntegrado(qrIntegrado, c)))

  const banda = $derived(
    bandaCobro({
      conPagos: anotados.length > 0,
      faltaCentavos: faltaCobrarCentavos,
      // El recargo se suma al importe grande solo si la tarjeta que se ve cubre todo lo que falta.
      recargoCentavos: tramoVisible?.medio === 'TARJETA' && difCentavos === 0 ? (recargoDe(tramoVisible) ?? 0) : 0,
      totalFinalCentavos,
      articulos,
    }),
  )

  const factura = $derived.by(() => {
    const t = tramoVisible
    if (t === null) return null
    const cuit = cuentaDe(t)?.cuit
    // N-01: si al negocio de la cuenta le falta el certificado o el punto de venta, la factura no sale sola.
    const negocioListo = negocioListoParaFacturar(cuit, aptitud?.cuitsListos)
    return textoFactura({
      esDueno: operador.estado.rol === 'DUENO',
      medio: t.medio,
      estado: estadoFactura,
      facturar,
      // RN-04: el efectivo y el fiado van juntos en una sola Factura C.
      montoCentavos: facturar && ofreceFacturaEnCobro(t.medio) ? montoFacturaPedida(tramos.map((x) => ({ medio: x.medio, montoCentavos: montoDe(x) }))) : montoDe(t),
      recargoCentavos: recargoDe(t) ?? 0,
      razonSocial: (cuitsFacturables.length > 0 ? cuitsFacturables : (aptitud?.cuitsListos ?? [])).find((c) => c.cuit === cuit)?.razonSocial,
      negocioListo,
    })
  })
  const pedirFactura = $derived(
    onFacturar && ofreceFacturaEnCobro(tramoVisible?.medio ?? null)
      ? { marcada: facturar, enviando, tecla: teclas.facturarC ?? 'C', onCambiar: onFacturar }
      : null,
  )

  /** El renglón de la factura se ve (y con él, si corresponde, «Pedir factura»). */
  const facturaALaVista = $derived(paso !== 'selector' && factura !== null && (!noSuma || (facturar && ofreceFacturaEnCobro(tramoVisible?.medio ?? null))))

  // Cuentas: recuadro, lista para elegir y aviso de rubro (RF-54, CP-28).
  const rotuloDeCuenta = (t: TramoEd): string =>
    t.medio === 'TARJETA' && esIntegrado(t) ? rotuloCuentaTarjeta(cuentasTarjeta, { qrIntegrado, pointIntegrado, manualPoint: manualPoint !== null }) : 'Cuenta que cobra'
  const detalleDe = (c: CuentaCobro, t: TramoEd): string =>
    detalleCuenta(c, t.medio === 'TARJETA' && esIntegrado(t), cuitsFacturables.find((f) => f.cuit === c.cuit)?.razonSocial)
  // Solo el nombre en la tarjeta a mano (lámina K-Tarjeta-a-mano) y en la transferencia, que abajo muestra el alias en grande.
  const detalleVisible = (c: CuentaCobro, t: TramoEd): string =>
    t.medio === 'TRANSFERENCIA' || (t.medio === 'TARJETA' && !esIntegrado(t)) ? '' : detalleDe(c, t)
  const esSugerida = (id: number): boolean => aptitud !== null && aptitud.cuitSugerido !== null && aptitud.cuentas.find((a) => a.id === id)?.cuit === aptitud.cuitSugerido
  const nombresRubros = (faltantes: readonly number[]): string => faltantes.map((id) => aptitud?.rubros.find((r) => r.id === id)?.nombre ?? `rubro ${id}`).join(' ni ')

  function elegirCuentaDe(t: TramoEd, id: number): void {
    t.cuentaId = id
    t.cuentaManual = true
    t.forzarManual = false
    limpiarError()
  }

  function abrirCuentas(t: TramoEd): void {
    tramoElegirId = t.id
    cuentaPropuesta = t.cuentaId ?? cuentasDe(t.medio)[0]?.id ?? null
    subvista = 'cuenta'
    enfocar('input[type="radio"]:checked')
  }

  const tramoElegir = $derived(tramos.find((t) => t.id === tramoElegirId) ?? null)
  const opcionesCuenta = $derived(
    (tramoElegir === null ? [] : cuentasDe(tramoElegir.medio)).map((c) => {
      const ap = aptitud?.cuentas.find((a) => a.id === c.id)
      const faltan = ap && !ap.apta ? ap.faltantes : []
      return {
        id: c.id,
        nombre: c.nombre,
        detalle: tramoElegir === null ? '' : detalleDe(c, tramoElegir),
        aviso: faltan.length > 0 ? `No factura ${nombresRubros(faltan)}, y el ticket lleva ${faltan.length === 1 ? 'de ese rubro' : faltan.length === 2 ? 'de los dos' : 'de esos rubros'}` : undefined,
        sugerida: esSugerida(c.id),
      }
    }),
  )

  function cerrarCuentas(): void {
    const id = tramoElegirId
    subvista = null
    enfocar(`[data-tramo="${id}"] [data-campo="cuenta"]`)
  }

  function usarCuenta(): void {
    if (tramoElegir !== null && cuentaPropuesta !== null) elegirCuentaDe(tramoElegir, cuentaPropuesta)
    cerrarCuentas()
  }

  // Aviso de rubro de una cuenta (lienzo K-Rubro): paso propio; el de la C (CUIT sin el rubro) queda en el panel.
  const tramoRubro = $derived(avisoPendiente === null || avisoPendiente.tramoId === null ? null : (tramos.find((t) => t.id === avisoPendiente.tramoId) ?? null))
  const cuentaRubro = $derived(tramoRubro === null ? null : cuentaDe(tramoRubro))
  const cuentaApta = $derived.by(() => {
    if (tramoRubro === null || aptitud === null) return null
    const libres = cuentasDe(tramoRubro.medio).filter((c) => aptitud?.cuentas.find((a) => a.id === c.id)?.apta === true)
    const id = preseleccionarCuenta(libres.map((c) => ({ id: c.id, integrada: false })), aptitud.cuentas, aptitud.cuitSugerido, null)
    return libres.find((c) => c.id === id) ?? null
  })
  const rubroElegido = $derived(opcionRubro ?? (cuentaApta !== null ? 'sugerida' : 'igual'))
  const opcionesRubro = $derived([
    ...(cuentaApta === null
      ? []
      : [{ id: 'sugerida' as const, nombre: `Cobrar con ${cuentaApta.nombre}`, detalle: 'Factura todos los rubros del ticket.', sugerida: true }]),
    { id: 'igual' as const, nombre: `Cobrar igual con ${cuentaRubro?.nombre ?? 'esta cuenta'}`, detalle: 'Queda anotado quién lo confirmó.' },
  ])
  const faltantesRubro = $derived(aptitud?.cuentas.find((a) => a.id === cuentaRubro?.id)?.faltantes ?? [])

  function seguirRubro(): void {
    const eleccion = rubroElegido
    opcionRubro = null
    if (eleccion === 'sugerida' && cuentaApta !== null && tramoRubro !== null) {
      const id = tramoRubro.id
      elegirCuentaDe(tramoRubro, cuentaApta.id)
      enfocar(`[data-tramo="${id}"] [data-campo="cuenta"]`)
      return
    }
    cobrarIgual()
    enfocarPrincipal()
  }

  // Datos del cliente: se abren solos la primera vez que son obligatorios (un solo medio) o si el backend los pide.
  let receptorAutoAbierto = false
  $effect(() => {
    if (!receptor.bloquea || !receptor.obligatorio || receptorAutoAbierto || paso === 'selector' || paso === 'pin' || enMixto) return
    receptorAutoAbierto = true
    subvista = 'receptor'
    enfocar('[data-testid="bloque-receptor"] input')
  })
  $effect(() => {
    if (codigoErrorExterno === CODIGO_FALTA_RECEPTOR) {
      subvista = 'receptor'
      enfocar('[data-testid="bloque-receptor"] input')
    }
  })

  function identificar(): void {
    receptorAbierto = true
    subvista = 'receptor'
    enfocar('[data-testid="bloque-receptor"] input')
  }

  // Lo que había antes de tocar «Cambiar»: salir con Esc o «Volver al cobro» lo deja como estaba.
  let antesDeCorregir: { docTipo: typeof docTipo; docNro: string; condicionIva: string; corrigiendo: boolean } | null = null

  function corregirDocumento(): void {
    const guardado = aptitud?.receptorFijado
    if (!guardado) return
    antesDeCorregir = { docTipo, docNro, condicionIva, corrigiendo }
    docTipo = guardado.docTipo
    docNro = guardado.docNro
    condicionIva = String(guardado.condicionIva)
    corrigiendo = true
    identificar()
  }

  function seguirDeReceptor(): void {
    if (receptor.bloquea) {
      fallar({ mensaje: docNro.trim() === '' ? 'Pedí DNI, CUIT o CUIL del cliente.' : 'Revisá el documento del cliente.', selector: '[data-testid="bloque-receptor"] input' })
      return
    }
    antesDeCorregir = null
    cerrarReceptor()
  }

  function cerrarReceptor(): void {
    if (antesDeCorregir !== null) {
      ;({ docTipo, docNro, condicionIva, corrigiendo } = antesDeCorregir)
      antesDeCorregir = null
    }
    subvista = null
    // Borrado todo, vale lo que la venta ya tenía (sacar el documento todavía no se puede).
    if (docNro.trim() === '') corrigiendo = false
    limpiarError()
    void tick().then(() => dialogoEl?.focus())
  }

  // «Registrando el cobro…» solo cuando tarda (lienzo K-Registrando): así un cobro rápido no parpadea.
  let lento = $state(false)
  $effect(() => {
    if (!enviando) return
    const t = setTimeout(() => (lento = true), 700)
    return () => {
      clearTimeout(t)
      lento = false
    }
  })
  let segundos = $state(0)
  // Pasado el plazo sin respuesta se ofrece salir a mirar en Ventas; el pedido sigue su curso (F-006).
  const sinRespuesta = $derived(lento && segundos >= PLAZO_SIN_RESPUESTA_S)
  // La salida toma el foco al aparecer: se llega con Enter, sin buscar el botón con el mouse.
  let botonSoltar = $state<HTMLElement>()
  $effect(() => {
    if (sinRespuesta) botonSoltar?.focus()
  })
  $effect(() => {
    if (!lento) return
    segundos = 1
    const t = setInterval(() => segundos++, 1000)
    return () => clearInterval(t)
  })

  const ofreceCliente = $derived(
    ofrecerIdentificar(!noSuma && ((aptitud !== null && (aptitud.receptorFijado === null || corrigiendo) && hayComprobante) || receptorForzado), receptor, cobradoCentavos),
  )
  const identificable = $derived(ofreceCliente === 'identificar')
  // Con el Point (ahí está «A mano» arriba) la lámina no dibuja «cargar a mano»: aparece cuando hace falta, sin internet
  // o tras un error. Con otro pago de Mercado Pago anotado tampoco: cargaría a mano los dos.
  const conPoint = $derived(tramoVisible?.medio === 'TARJETA' && esIntegrado(tramoVisible))
  const integrados = $derived(vistaTramos.filter((v) => v.integrado).length)
  const mostrarAMano = $derived(
    integrados > 0 && !noSuma && ((integrados === 1 && tramoVisible === tramoIntegrado && !conPoint) || !internet.enLinea || errorVisible !== null),
  )

  // Negocio que factura el efectivo o el fiado (RN-16): mismo paso que la cuenta (nota de la lámina K-Negocio).
  const negocio = $derived(cuitsFacturables.find((c) => c.cuit === cuitFacturaElegido) ?? null)
  const rotuloNegocio = $derived(`Negocio que hace la factura ${facturaEfectivo ? 'del efectivo' : 'del fiado'}`)

  function abrirNegocios(): void {
    negocioPropuesto = cuitFacturaElegido || cuitsFacturables[0]?.cuit || ''
    subvista = 'negocio'
    enfocar('input[type="radio"]:checked')
  }

  function cerrarNegocios(): void {
    subvista = null
    enfocar('[data-testid="selector-cuit-factura"]')
  }

  function usarNegocio(): void {
    cuitFacturaElegido = negocioPropuesto
    limpiarError()
    cerrarNegocios()
  }

  type Vista = 'registrando' | 'rubro' | 'cuenta' | 'receptor' | 'negocio' | 'devolucion' | 'devolver' | null
  const vista = $derived<Vista>(lento ? 'registrando' : subvista === 'devolucion' ? 'devolucion' : tramoRubro !== null ? 'rubro' : subvista)
  // Sin internet no se manda un QR a Mercado Pago: lo principal es «Ya pagó: cargar a mano».
  const qrCaido = $derived(!internet.enLinea && tramoIntegrado?.medio === 'QR' && tramoIntegrado.id === tramoVisible?.id)
  const errorNegocio = $derived(errorVisible === MENSAJE_SIN_NEGOCIO && pedirCuitFactura)
  const errorPin = $derived(
    pidePin && tramoVisible?.medio === 'FIADO' && cliente !== null && errorVisible !== null &&
      (errorLocal !== null ? errorLocal.includes('PIN') : codigoErrorExterno?.startsWith('pin_') === true)
      ? errorVisible
      : null,
  )
  // C3: el paso del rubro toma el foco en su botón apenas aparece, así Enter lo acciona.
  $effect(() => {
    if (tramoRubro !== null) enfocar('[data-testid="rubro-seguir"]')
  })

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

  const etiquetaPie = $derived(
    etiquetaPrincipal({
      noSuma: noSuma || (paso === 'selector' && anotados.length > 0),
      soloFiado: tramos.length === 1 && tramos[0].medio === 'FIADO',
      visible: tramoVisible?.medio ?? null,
      visibleEsElPedido: tramoIntegrado !== null && tramoIntegrado.id === tramoVisible?.id,
      pedido:
        tramoIntegrado === null
          ? null
          : {
              medio: tramoIntegrado.medio,
              centavos: montoOCero(tramoIntegrado) + (tramoIntegrado.medio === 'TARJETA' ? (recargoDe(tramoIntegrado) ?? 0) : 0),
            },
      hayAnotados: anotados.length > 0,
    }),
  )

  const sufijo = $derived.by(() => {
    if (vista !== null && tramoVisible !== null) return `${etiquetaMedio(tramoVisible.medio)} · ${formatearPantalla(montoOCero(tramoVisible) + (tramoVisible.medio === 'TARJETA' ? (recargoDe(tramoVisible) ?? 0) : 0))}`
    return ''
  })

  const imprimirMarcado = $derived(resolverImpresion(impresionModo, impresionDefault, imprimirElegido))
  const cuponRepetido = $derived(codigoErrorExterno === 'cupon_repetido' && errorExterno !== null)
  // Lo que se dice debajo de su campo no se repite en la franja de arriba (U-097).
  const faltaMarca = $derived(errorVisible === MENSAJE_SIN_MARCA && tramoVisible?.medio === 'TARJETA' && !esIntegrado(tramoVisible))
  const errorEnFranja = $derived(
    !faltaMarca &&
      !errorNegocio &&
      errorPin === null &&
      !(cuponRepetido && errorLocal === null && tramoVisible?.medio === 'TARJETA') &&
      !(vista === 'receptor' && !errorDelNumero(errorVisible, null).franja),
  )
  const avisoPie = $derived.by(() => {
    if (cuponRepetido) return 'Corregí el cupón'
    if (pidePin) return textoPin.trim() === '' ? 'Falta el PIN del Dueño' : null
    return null
  })
  const bloqueado = $derived(
    faltaAlgoFiscal || cuponRepetido || paso === 'selector' || noSuma || sinCliente || qrCaido ||
      (pidePin && textoPin.trim() === ''),
  )

  /** Esc o «Volver»: de un paso de la ventana vuelve al cobro (true); si no hay paso, false y la caja cierra. */
  export function volver(): boolean {
    if (vista === 'cuenta') cerrarCuentas()
    else if (vista === 'receptor') cerrarReceptor()
    else if (vista === 'negocio') cerrarNegocios()
    else if (vista === 'devolver') {
      if (!devolviendo) subvista = null
    } else return false // «devolucion»: Esc cierra el cobro
    return true
  }

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    limpiarError()
    cambiarPaso(pasoDeMedio(tramoVisible?.medio ?? 'EFECTIVO'))
    enfocarPrincipal()
  }

  // «Registrando…» reemplaza el cuerpo: si el cobro falla y la ventana sigue, el foco vuelve a un campo.
  let estuvoLento = false
  $effect(() => {
    if (lento) {
      estuvoLento = true
      return
    }
    if (!estuvoLento) return
    estuvoLento = false
    void tick().then(() => {
      const a = document.activeElement
      if (a !== null && a !== document.body && a !== dialogoEl) return
      if (paso === 'pin') campoPin?.focus()
      else enfocarPrincipal()
    })
  })
</script>

{#snippet pie()}
  <PieCobro
    {enviando}
    imprimir={imprimirMarcado}
    imprimirFijo={impresionModo !== 'preguntar'}
    teclaImprimir={teclas.confirmarImprimir}
    etiqueta={etiquetaPie}
    total={formatearPantalla(totalACobrarPreview)}
    {bloqueado}
    aviso={avisoPie}
    avisoTestid="cobro-falta-pin"
    volver={paso === 'pin' && enMixto ? 'Volver' : 'Volver al ticket'}
    avisoError={cuponRepetido}
    devolver={cobradoCentavos > 0 ? `Devolver los ${formatearPantalla(cobradoCentavos)} y salir` : null}
    onDevolver={preguntarDevolver}
    onImprimir={(marcada) => (imprimirElegido = marcada)}
    onVolver={paso === 'pin' && enMixto ? volverDePin : onCancelar}
    onConfirmar={() => void confirmar(paso === 'pin' ? imprimirPendiente : false)}
  />
{/snippet}

{#snippet piePasos()}
  {#if vista === 'registrando'}
    <span class="flex flex-1 items-center gap-1.5 text-control font-bold text-azul"><Icono nombre="reloj" tamano={15} />Lleva {segundos} {segundos === 1 ? 'segundo' : 'segundos'}</span>
    {#if sinRespuesta && onSoltar}
      <Boton data-testid="cobro-soltar" bind:elemento={botonSoltar} onclick={onSoltar}>Salir y revisar en Ventas</Boton>
    {/if}
  {:else if vista === 'devolucion'}
    <Boton variante="principal" tamano="grande" disabled={devolviendo} onclick={onCancelar}>Volver al ticket</Boton>
  {:else if vista === 'devolver'}
    <Boton class="h-12!" sinFoco disabled={devolviendo} onclick={volver}>Volver al cobro</Boton>
    <Boton variante="peligro-lleno" tamano="grande" sinFoco ocupado={devolviendo} data-testid="devolver-confirmar" onclick={devolverPartes}>
      {devolviendo ? 'Devolviendo…' : `Devolver ${formatearPantalla(cobradoCentavos)}`}
    </Boton>
  {:else if vista === 'cuenta'}
    <Boton class="h-12!" sinFoco onclick={cerrarCuentas}>Volver al cobro</Boton>
    <Boton variante="principal" tamano="grande" data-testid="cuenta-usar" onclick={usarCuenta}>
      Usar {opcionesCuenta.find((o) => o.id === cuentaPropuesta)?.nombre ?? 'esta cuenta'}
    </Boton>
  {:else if vista === 'negocio'}
    <Boton class="h-12!" sinFoco onclick={cerrarNegocios}>Volver al cobro</Boton>
    <Boton variante="principal" tamano="grande" data-testid="negocio-usar" onclick={usarNegocio}>
      Usar {cuitsFacturables.find((c) => c.cuit === negocioPropuesto)?.razonSocial ?? 'este negocio'}
    </Boton>
  {:else if vista === 'receptor'}
    <Boton class="h-12!" sinFoco onclick={cerrarReceptor}>Volver al cobro</Boton>
    <Boton variante="principal" tamano="grande" data-testid="receptor-seguir" disabled={receptor.bloquea} onclick={seguirDeReceptor}>Seguir con el cobro</Boton>
  {:else}
    <span data-rubro class="contents">
      <Boton class="h-12!" sinFoco disabled={enviando} onclick={elegirOtraCuenta}>Volver al cobro</Boton>
      <Boton variante="principal" tamano="grande" data-testid="rubro-seguir" disabled={enviando} onclick={seguirRubro}>
        {rubroElegido === 'sugerida' ? `Seguir con ${cuentaApta?.nombre}` : cuentaApta === null ? `Cobrar igual con ${cuentaRubro?.nombre ?? 'esta cuenta'}` : 'Cobrar igual'}
      </Boton>
    </span>
  {/if}
{/snippet}

{#snippet cuentaTramo(t: TramoEd)}
  {@const elegida = cuentaDe(t)}
  <CuentaCobroVista
    cuentas={cuentasDe(t.medio)}
    cuentaId={t.cuentaId}
    {elegida}
    rotulo={rotuloDeCuenta(t)}
    detalle={elegida === null ? '' : detalleVisible(elegida, t)}
    sugerida={elegida !== null && esSugerida(elegida.id)}
    {enviando}
    onCambiar={() => abrirCuentas(t)}
  />
{/snippet}

{#snippet medios()}
  <MediosCobro items={itemsMedios} {qrSinInternet} onTocar={tocarMedio} />
{/snippet}

{#snippet franja()}
  <BandaCobro
    rotulo={banda.rotulo}
    importe={banda.importe}
    nota={banda.nota}
    ticket={banda.ticket}
    recargo={banda.recargo}
    totalTicket={banda.totalTicket}
    conPagos={anotados.length > 0}
  />
{/snippet}

{#snippet montoYCuenta(t: TramoEd)}
  <div class="flex items-start gap-3">
    <Campo
      id="cobro-monto-{t.medio.toLowerCase()}-{t.id}"
      rotulo="Monto"
      aria-label="Monto · {etiquetaMedio(t.medio)}"
      unidad="$"
      class="w-42.5 shrink-0 [&>span:last-of-type]:h-11.5"
      data-campo="monto"
      inputmode="decimal"
      disabled={enviando || paso === 'pin'}
      value={montoALaVista(t)}
      onkeydown={(ev) => alTeclearMonto(t, ev)}
      oninput={(ev) => alEditarMontoMedio(t, ev)}
      onfocus={(ev) => ev.currentTarget.select()}
      onblur={() => (montoBorrado = null)}
    />
    {#if difCentavos > 0 && montoOCero(t) > 0}
      <Boton tamano="encabezado" class="mt-5 h-11.5!" sinFoco disabled={enviando || paso === 'pin'} data-testid="cobro-agregar" onclick={agregarPago}>Agregar</Boton>
    {/if}
    {#if t.medio !== 'FIADO'}<div class="min-w-0 flex-1">{@render cuentaTramo(t)}</div>{/if}
  </div>
  <AvisoPuntoDecimal marca={marcaDe(t, 'monto')} entrada={t.monto} />
{/snippet}

{#snippet paneles()}
  {#if paso !== 'selector' && tramoVisible !== null}
    {#key tramoVisible.id}
      {@const t = tramoVisible}
      {@const medio = t.medio}
      <div class="flex flex-col gap-3" data-testid="tramo-cobro" data-tramo={t.id}>
        {#if medio === 'EFECTIVO'}
          <PanelEfectivo
            tramoId={t.id}
            recibido={t.recibido}
            marcaPunto={marcaDe(t, 'recibido')}
            {enviando}
            vuelto={vueltoTextoDe(t)}
            {teclas}
            onRecibidoInput={(ev) => alEditarRecibido(t, ev)}
            onRecibidoKeydown={(ev) => alTeclearRecibido(t, ev)}
            onBillete={aplicarBillete}
            falta={faltaEfectivoCentavos === null ? null : formatearPantalla(faltaEfectivoCentavos)}
            onAgregar={agregarPago}
          />
        {:else if medio === 'TRANSFERENCIA'}
          <PanelTransferencia cuentaElegida={cuentaDe(t)} manual={manualTransferencia}>
            {#snippet cuenta()}{@render montoYCuenta(t)}{/snippet}
          </PanelTransferencia>
        {:else if medio === 'QR'}
          <PanelQR integrada={esIntegrado(t)} manual={manualQR} sinInternet={!internet.enLinea}>
            {#snippet cuenta()}{@render montoYCuenta(t)}{/snippet}
          </PanelQR>
        {:else if medio === 'TARJETA'}
          {@const recargoT = recargoDe(t)}
          {@const elegida = cuentaDe(t)}
          <PanelTarjeta
            tramoId={t.id}
            integrada={esIntegrado(t)}
            {enviando}
            manual={manualPoint}
            valores={t}
            {recargos}
            recargoTexto={recargoT === null ? '—' : formatearPantalla(recargoT)}
            totalTexto={recargoT === null || montoDe(t) === null ? '—' : formatearPantalla((montoDe(t) ?? 0) + recargoT)}
            hayPoint={manualPoint === null && elegida !== null && (conPointIntegrado(elegida) || (t.forzarManual === true && cuentasTarjeta.some(conPointIntegrado)))}
            admiteAMano={elegida?.admiteTarjetaManual !== false}
            {controlarLotes}
            errorCupon={cuponRepetido ? errorExterno : null}
            errorMarca={faltaMarca ? errorVisible : null}
            onModo={(aMano) => elegirModoTarjeta(t, aMano)}
            onCampo={(campo, ev) => alEditarCampoTexto(t, campo, ev)}
          >
            {#snippet cuenta()}{@render montoYCuenta(t)}{/snippet}
          </PanelTarjeta>
        {:else}
          <PanelFiado
            {cliente}
            montoCentavos={montoDe(t)}
            {enviando}
            {debeDesde}
            tecla={teclas.asignarCliente ?? 'W'}
            {sinPin}
            pin={pidePin ? { texto: textoPin, onInput: alEditarPin, error: errorPin } : null}
            onCambiarCliente={paso === 'pin' ? volverDePin : undefined}
            bind:campoPin
          >
            {#snippet monto()}{@render montoYCuenta(t)}{/snippet}
          </PanelFiado>
        {/if}
        {#if difCentavos !== 0 && medio !== 'EFECTIVO'}
          <RecuadroImporte
            etiqueta={difCentavos > 0 ? 'Falta' : 'Sobra: bajá el monto'}
            importe={formatearPantalla(Math.abs(difCentavos))}
            testid="cobro-falta"
          />
        {/if}
      </div>
    {/key}
  {/if}
{/snippet}

{#snippet bajoPaneles()}
  {#if pedirCuitFactura}
    <div role="group" aria-label={rotuloNegocio} data-testid="selector-cuit-factura" tabindex="-1" class="flex shrink-0 flex-col gap-1 outline-none">
      <span class="text-minimo font-semibold text-tinta-suave" aria-hidden="true">{rotuloNegocio}</span>
      <div class="flex min-h-11.5 items-center gap-3 rounded-control border py-1 pr-2 pl-3 {errorNegocio ? 'border-error shadow-[inset_0_0_0_1px_var(--color-error)]' : 'border-linea'}">
        <span class="min-w-0 flex-1" data-testid="cuit-factura-elegido" data-cuit={cuitFacturaElegido}>
          {#if negocio}
            <b class="text-texto">{negocio.razonSocial}</b> <span class="text-detalle text-tinta-suave">· CUIT {negocio.cuit}</span>
          {:else}
            <span class="font-semibold text-atencion">Elegí un negocio…</span>
          {/if}
        </span>
        <Boton tamano="chico" sinFoco disabled={enviando} data-testid="cuit-factura-cambiar" onclick={abrirNegocios}>
          {negocio ? 'Cambiar el negocio' : 'Elegir el negocio'}
        </Boton>
      </div>
      {#if errorNegocio}<ErrorCampo>{errorVisible}</ErrorCampo>{/if}
    </div>
  {/if}

  {#if facturaALaVista && factura !== null}
    <FacturaCobro estado={estadoFactura} titulo={factura.titulo} texto={factura.texto} pendiente={factura.pendiente} pedir={pedirFactura} />
  {/if}

  <CobroAvisosTope {avisosTope} />

  {#if avisoPendiente !== null && avisoPendiente.tramoId === null}
    <div data-testid="aviso-rubro" data-rubro role="alert" class="flex flex-col gap-2">
      <Aviso tipo="atencion" texto={avisoPendiente.texto} />
      <div class="flex flex-wrap gap-2">
        <Boton data-testid="rubro-seguir" disabled={enviando} onclick={cobrarIgual}>Cobrar igual</Boton>
        {#if cuitsFacturables.length > 1}
          <Boton disabled={enviando} onclick={elegirOtraCuenta}>Elegir otro CUIT</Boton>
        {/if}
      </div>
    </div>
  {/if}

  {#if aptitud !== null && aptitud.receptorFijado !== null && !receptorForzado && !corrigiendo && hayComprobante}
    <p class="m-0 flex items-center gap-2 text-control" data-testid="receptor-fijado">
      <span>Factura a: <b>{TIPOS_DOCUMENTO.find((x) => x.tipo === aptitud?.receptorFijado?.docTipo)?.nombre ?? 'Documento'} {aptitud.receptorFijado.docNro}</b></span>
      {#if puedeCambiarDocumento(cobradoCentavos)}
        <Boton tamano="chico" sinFoco disabled={enviando} data-testid="receptor-cambiar" onclick={corregirDocumento}>Cambiar</Boton>
      {/if}
    </p>
  {/if}
  {#if receptor.visible && receptor.bloquea && receptor.obligatorio}
    <Aviso tipo="atencion" testid="falta-receptor" texto="Falta el documento del cliente para facturar." />
  {:else if receptor.visible && receptor.aEnviar !== undefined}
    <p class="m-0 flex items-center gap-2 text-control" data-testid="receptor-cargado">
      <span>Factura a: <b>{TIPOS_DOCUMENTO.find((x) => x.tipo === receptor.aEnviar?.docTipo)?.nombre} {receptor.aEnviar.docNro}</b></span>
      {#if ofreceCliente === 'cambiar'}
        <Boton tamano="chico" sinFoco disabled={enviando} data-testid="receptor-cambiar" onclick={identificar}>Cambiar</Boton>
      {/if}
    </p>
  {/if}

  {#if identificable || mostrarAMano}
    <div class="flex flex-wrap items-center gap-2">
      {#if identificable}
        <Boton icono="usuario" sinFoco disabled={enviando} onclick={identificar}>Factura a nombre de…</Boton>
      {/if}
      <span class="flex-1"></span>
      {#if mostrarAMano}
        <!-- Toma foco con Tab (Enter lo acciona, ver `confirmar`); con el mouse no lo roba (RN-15). -->
        <Boton
          icono="candado"
          variante={qrCaido ? 'principal' : 'secundario'}
          disabled={enviando}
          data-testid="boton-confirmar-a-mano"
          onmousedown={(ev) => ev.preventDefault()}
          onclick={() => void confirmar(false, true)}>Ya pagó: cargar a mano</Boton
        >
      {/if}
    </div>
  {/if}
{/snippet}

{#snippet errores()}
  {#if errorVisible && errorEnFranja}
    <Aviso tipo="atencion" rol="alert" testid="cobro-error" texto={textoErrorCobro(errorVisible, errorLocal === null)} />
  {/if}
{/snippet}

<Ventana
  idTitulo="titulo-modal-cobro"
  titulo="Cobrar el ticket"
  tituloSufijo={sufijo}
  cabeceraGrande
  arribaFijo
  onCerrar={onCancelar}
  cerrarDeshabilitado={enviando}
  testidCerrar="marco-cobro-cerrar"
  tamano={vista === 'registrando' ? 'max-w-160' : vista !== null ? 'max-w-170' : 'max-w-195'}
  claseDialogo="{TECLAS_SIN_MOVER} [&_header>kbd]:hidden! {vista === 'registrando' || ((vista === null || vista === 'devolver') && cobradoCentavos > 0) ? '[&_[data-testid=marco-cobro-cerrar]]:invisible' : ''}"
  claseCuerpo="flex flex-col gap-3 overflow-y-auto px-4 py-3.5 {vista === null ? 'min-h-101' : ''}"
  pie={vista !== null ? piePasos : pie}
  alinearPie={vista !== null && vista !== 'registrando' ? 'fin' : 'libre'}
  clasePie="gap-3!"
  bind:dialogo={dialogoEl}
  onkeydown={alTeclearModal}
  onfocusin={actualizarFocoTexto}
  onfocusout={() => queueMicrotask(actualizarFocoTexto)}
>
  <h3 class="sr-only" data-testid="cobro-subtitulo">{subtitulo}</h3>
  {#if vista === 'registrando'}
    <RegistrandoCobro tarda={sinRespuesta && onSoltar !== null} />
  {:else if vista === 'devolucion'}
    <h3 class="m-0 text-pantalla font-extrabold">Falta devolver plata</h3>
    <p class="m-0 text-control">El ticket ya se puede editar. Lo de abajo todavía no le volvió al cliente.</p>
    {@render errores()}
    <DevolucionesPartes
      lista={devoluciones}
      enviando={devolviendo}
      onReintentar={(id) => void operarDevolucion(clienteDevolucion.reintentar, id)}
      onHecha={(id) => void operarDevolucion(clienteDevolucion.hecha, id)}
      onNoSalio={noSalioDevolucion}
    />
  {:else if vista === 'devolver'}
    <h3 class="m-0 text-pantalla font-extrabold" data-testid="devolver-pregunta">¿Devolver {formatearPantalla(cobradoCentavos)}?</h3>
    <p class="m-0 text-control">Se le devuelve al cliente todo lo que ya pagó y volvés al ticket para editarlo.</p>
    {@render errores()}
  {:else if vista === 'cuenta' && tramoElegir !== null}
    <h3 class="m-0 text-pantalla font-extrabold">{rotuloDeCuenta(tramoElegir)}</h3>
    <ElegirOpcion opciones={opcionesCuenta} elegido={cuentaPropuesta} onElegir={(id) => (cuentaPropuesta = id)} etiqueta={rotuloDeCuenta(tramoElegir)} />
  {:else if vista === 'negocio'}
    <h3 class="m-0 text-pantalla font-extrabold">Negocio que hace la factura</h3>
    <ElegirOpcion
      opciones={cuitsFacturables.map((c) => ({ id: c.cuit, testid: `cuit-factura-${c.cuit}`, nombre: c.razonSocial, detalle: `CUIT ${c.cuit}`, sugerida: aptitud?.cuitSugerido === c.cuit }))}
      elegido={negocioPropuesto}
      onElegir={(id) => (negocioPropuesto = id)}
      etiqueta="Negocio que hace la factura"
    />
  {:else if vista === 'receptor'}
    {@render errores()}
    <CobroReceptor
      obligatorio={receptor.obligatorio}
      {enviando}
      {docTipo}
      {docNro}
      {condicionIva}
      condiciones={aptitud !== null && aptitud.condiciones.length > 0 ? aptitud.condiciones : [{ id: 5, descripcion: 'Consumidor Final' }]}
      errorDoc={errorDelNumero(errorVisible, !resultadoDoc.valido && docNro.trim() !== '' ? resultadoDoc.mensaje : null).campo}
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
  {:else if vista === 'rubro'}
    {@render errores()}
    <div data-testid="aviso-rubro" data-rubro role="alert" class="flex flex-col gap-3">
      <h3 class="m-0 text-pantalla font-extrabold">Esta cuenta no puede facturar todo</h3>
      <p class="m-0 text-control">
        <b>{cuentaRubro?.nombre}</b> no puede facturar <b>{nombresRubros(faltantesRubro)}</b>, y el ticket lleva productos de esos rubros.
      </p>
      {#if cuentaApta !== null}
        <ElegirOpcion opciones={opcionesRubro} elegido={rubroElegido} onElegir={(id) => (opcionRubro = id)} etiqueta="Qué hacer con el rubro" />
      {:else}
        <!-- Sin otra cuenta que ofrecer no hay nada que elegir: queda el botón. -->
        <p class="m-0 text-control text-tinta-suave">Queda anotado quién lo confirmó.</p>
      {/if}
    </div>
  {:else}
    {@render franja()}
    {#if anotados.length > 0}
      <PagosAnotados pagos={anotados} enviando={enviando || paso === 'pin'} onVer={(id) => mostrarTramo(id, true)} onQuitar={quitarTramo} />
    {/if}
    {@render medios()}
    {@render errores()}
    {#if devoluciones.length > 0}
      <DevolucionesPartes
        lista={devoluciones}
        enviando={devolviendo}
        onReintentar={(id) => void operarDevolucion(clienteDevolucion.reintentar, id)}
        onHecha={(id) => void operarDevolucion(clienteDevolucion.hecha, id)}
      onNoSalio={noSalioDevolucion}
      />
    {/if}
    {#if paso === 'selector'}
      <p class="m-0 text-control">{anotados.length > 0 ? `Elegí con qué paga los ${formatearPantalla(faltaCobrarCentavos)} que faltan.` : 'Elegí el medio de pago.'}</p>
    {:else}
      {#if !internet.enLinea}
        <SinInternet
          tabla={tramoVisible?.medio === 'EFECTIVO'}
          qr={cuentasQr.length === 0 ? 'sin-cuenta' : qrSinInternet ? 'no' : 'mano'}
          hayTransferencia={cuentasTransferencia.length > 0}
          hayTarjeta={cuentasTarjeta.length > 0}
          {fiadoEnabled}
        />
      {/if}
      {@render paneles()}
      {@render bajoPaneles()}
    {/if}
  {/if}
</Ventana>
