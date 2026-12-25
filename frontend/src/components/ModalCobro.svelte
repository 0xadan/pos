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
import { aplicarBilleteRapido, preseleccionarCuenta, TIPOS_DOCUMENTO, cuentasParaMedio, resolverImpresion, restanteCobro, validarCobro, necesitaCuitFactura, CODIGO_FALTA_RECEPTOR, validarDocumento, cuitSugeridoPreseleccionable, textoSinCuenta, textoFiadoSinCliente, superaLimiteFiado, habilitarPointAMano, type AccionBillete, type AptitudCobro, type CuentaCobro, type MedioPago, type ReceptorCobro, type TramoCobroInput, } from '../lib/cobro'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import type { PedidoCobrar } from '../lib/ticket'
  import { mostrarConfirmarAMano, primerTramoIntegrado, puedeSumarMedio, usaQRIntegrado, type PedidoQR } from '../lib/cobroQR'
import { avisoPendiente as calcularAvisoPendiente, avisosTope as calcularAvisosTope, cuitDeC, derivarReceptor, errorCuitFactura, errorFiscalAlConfirmar, faltaAlgoFiscal as hayFaltaFiscal, montoComprobante as calcularMontoComprobante, rubrosConfirmados as calcularRubrosConfirmados, rubrosConfirmadosC as calcularRubrosConfirmadosC, } from '../lib/fiscalCobro'
import { aPedidoPago, armarTramo, cuentaInicial as cuentaInicialDe, ERRORES_POINT, esIntegradoTramo, mediosParaSumar, montoDe as montoPuro, rotuloCuentaTarjeta, nuevoTramo as nuevoTramoEd, recargoDe as recargoPuro, recargoTotal, recibidoDe, validarIntegrado, vueltoTextoDe as vueltoPuro, pasoDeMedio, valorPrevio, type CampoTramo, type ClaveCampo, type ErrorCobro, type EstadoEdicion, type TramoEd, } from '../lib/tramosCobro'
  import { pinListo } from '../lib/ventanaPin'
  import { accionAlTocarMedio, listaMedios } from '../lib/listaMedios'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { crearGuardaRafaga } from '../lib/rafaga'
  import { conComaDecimal, entradaDesdeTexto, esPuntoNumerico, formatearEntrada, marcaPuntoDecimal, sinComaFinal } from '../lib/montoEntrada'
  import { etiquetaMedio, totalCobro, tramoAlTocarMedio, tramoVecino, tramoDeSelector } from '../lib/resumenMixto'
  import { usaPointIntegrado } from '../lib/cobroQR'
  import { internet, observarInternet } from '../lib/enLinea.svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearClienteDevolucionPartes, sinResolver, type DevolucionParte } from '../lib/devolucionPartes'
  import { cargarRecargosCuotas, porcentajeDePb, type RecargoCuotas } from '../lib/recargosCuotas'
  import { esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
  import { api } from '../stores/sesion.svelte'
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
  import CobroSumar from './cobro/CobroSumar.svelte'
  import CuentaCobroVista from './cobro/CuentaCobro.svelte'
  import ElegirOpcion from './cobro/ElegirOpcion.svelte'
  import FacturaCobro from './cobro/FacturaCobro.svelte'
  import MediosCobro from './cobro/MediosCobro.svelte'
  import PanelEfectivo from './cobro/PanelEfectivo.svelte'
  import PanelFiado from './cobro/PanelFiado.svelte'
  import { tomarCambiarClienteFiado } from './cobro/contextoFiado'
  import PanelQR from './cobro/PanelQR.svelte'
  import PanelTarjeta from './cobro/PanelTarjeta.svelte'
  import PanelTransferencia from './cobro/PanelTransferencia.svelte'
  import PartesPago from './cobro/PartesPago.svelte'
  import PieCobro from './cobro/PieCobro.svelte'
  import RegistrandoCobro from './cobro/RegistrandoCobro.svelte'
  import SinInternet from './cobro/SinInternet.svelte'
  import ResumenPartes from './cobro/ResumenPartes.svelte'
  import { bandaCobro, detalleCuenta, filasPartes, textoFactura } from './cobro/vistaCobro'
  import type { PasoCobro, PropsModalCobro } from './cobro/propsCobro'

  let {
    totalFinalCentavos, pagosParciales = [], cliente = null, fiadoEnabled = true, cuentas: cuentasCaja = [], facturar = false,
    cuitsFacturables = [], impresionModo = 'preguntar', impresionDefault = 'no_imprimir', enviando = false,
    errorExterno = null, codigoErrorExterno = null,
    teclas = { billete1000: 'F5', billete2000: 'F6', billete10000: 'F7', billete20000: 'F8', justo: 'J', confirmarImprimir: 'P' },
    qrIntegrado = false, pointIntegrado = false, manualQR = null, manualTransferencia = null, manualPoint = null,
    onPedirQR, onPedirTransferencia, onPedirPoint, onPasoChange, onCampoTextoChange, onConfirmarCobro, onCancelar,
    onPartesDevueltas, onLimpiarError, cargarAptitud, articulos = null, onFacturar, medioInicial = null, cuentaMedioInicial = null, debeDesde = null,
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
  let subvista = $state<'cuenta' | 'receptor' | 'negocio' | 'devolucion' | null>(null)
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
  const hayAMano = $derived(mostrarConfirmarAMano(vistaTramos, (v) => v.integrado))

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

  /** Enfoca el campo con error o el principal del medio visible; sin ninguno, la ventana (nunca queda en `body`). */
  function enfocarPrincipal(): void {
    void tick().then(() => {
      if (!dialogoEl) return
      const t = tramoVisible
      const base = t === null ? '' : `[data-tramo="${t.id}"] `
      const campos = t === null ? [] : enPartes ? [t.medio === 'EFECTIVO' ? 'recibido' : 'monto', 'monto'] : ['recibido', 'marca', 'cuotas', 'cuenta', 'monto']
      for (const s of ['[aria-invalid="true"]', ...campos.map((c) => `${base}[data-campo="${c}"]`)]) {
        const el = dialogoEl.querySelector<HTMLElement>(`${s}:not(:disabled)`)
        if (el !== null && el.offsetParent !== null) return el.focus()
      }
      dialogoEl.focus()
    })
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

  // Salir de un cobro mixto devolviendo lo cobrado (T-NUE-17, ADR 0094). Lo que queda sin resolver se ve acá.
  const clienteDevolucion = crearClienteDevolucionPartes(api)
  let devoluciones = $state<DevolucionParte[]>([])
  let devolviendo = $state(false)

  const mensajeDe = (e: unknown): string => (e instanceof ErrorApi ? e.message : MENSAJE_GENERICO)

  function devolverPartes(): void {
    const venta = ticket.estado.venta
    if (venta === null || enviando || devolviendo) return
    limpiarError()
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
          if (devoluciones.length === 0) onCancelar()
          else {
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

  // Sin internet, el cobro abre con lo que anda y lo que no (lámina K-Sin-internet); el efectivo aparece al tocarlo
  // o al escribir lo recibido.
  let verEfectivo = $state(false)

  onMount(() => {
    const bajaRed = observarInternet()
    leerRecargos()
    void clienteDevolucion.pendientes().then((l) => (devoluciones = sinResolver(l)), () => {})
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
    // Desde una espera terminada se abre ya en el medio tocado; si no se puede, o si no hay pedido, Efectivo.
    else if (medioInicial !== null) ELEGIR[medioInicial]()
    if (medioInicial !== null && tramos[0] && cuentasDe(tramos[0].medio).some((c) => c.id === cuentaMedioInicial)) {
      tramos[0].cuentaId = cuentaMedioInicial
      tramos[0].cuentaManual = true
    }
    if (tramos.length === 0) elegirEfectivo() // T-DIS-05 (decisión 1): el cobro abre con Efectivo elegido
    if (manual !== null && tramos[0]) {
      tramos[0].cuentaId = manual.cuentaCobroId
      tramos[0].cuentaManual = true
    }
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

  // «Monto de esta parte» se ve con miles ($ es la unidad del campo) y se guarda como entrada canónica, igual que
  // «Recibió»: mismos centavos.
  function alEditarMontoMedio(t: TramoEd, ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const valor = entradaDesdeTexto(campo.value)
    marcaPunto = { id: t.id, campo: 'monto', entrada: marcaPuntoDecimal(campo.value) }
    if (!intentarRestaurarTrasRafaga({ id: t.id, campo: 'monto' }, valor, ev)) {
      t.monto = valor
      const otro = tramos.length === 2 ? tramos.find((x) => x.id !== t.id) : undefined
      if (otro) {
        const m = parsearCentavos(sinComaFinal(valor))
        otro.monto = m !== null && m > 0 && m < aCobrarCentavos ? centavosAEntrada(aCobrarCentavos - m) : ''
      }
      limpiarError()
    }
    // Tras una ráfaga los tramos se restauran: se lee el de ahora.
    campo.value = formatearEntrada((tramos.find((x) => x.id === t.id) ?? t).monto).replace('$', '')
  }

  // El punto del teclado numérico es la coma decimal (como en «Recibió»).
  function alTeclearMonto(t: TramoEd, ev: KeyboardEvent): void {
    if (!esPuntoNumerico(ev) || esDeRafaga(ev)) return
    ev.preventDefault()
    t.monto = conComaDecimal(t.monto)
    limpiarError()
  }

  function arrancarCon(medio: MedioPago, cuentaId: number | null = null): void {
    tramos = [nuevoTramo(medio, cuentaId)]
    idVisible = tramos[0].id
    textoPin = ''
    subvista = null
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
    // Si el foco está en otra parte, al ocultarla se perdería (RN-15): va al monto de la que se muestra.
    const conFoco = document.activeElement?.closest('[data-tramo]')?.getAttribute('data-tramo') ?? null
    idVisible = id
    subvista = null
    if (pasoDeMedio(t.medio) !== paso && paso !== 'pin') cambiarPaso(pasoDeMedio(t.medio))
    if (!enfocarCampo && conFoco !== null && conFoco !== String(id)) enfocar(`[data-tramo="${id}"] [data-campo="monto"]`)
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

  const textoSinCliente = $derived(textoFiadoSinCliente(teclas.asignarCliente ?? 'W'))
  function errorFiado(): string | null {
    if (!fiadoEnabled) return 'El pago fiado no está habilitado.'
    return cliente === null ? textoSinCliente : null
  }

  // Nota de K-Fiado: sin cliente elegido, el botón dice «Elegir cliente» (el mismo camino que «Cambiar cliente»). Con
  // varias partes no se ofrece, como ahí: elegir cierra el cobro y se perderían los montos cargados.
  const elegirCliente = tomarCambiarClienteFiado()
  const ofreceElegirCliente = $derived(elegirCliente !== null && cliente === null && !enMixto && errorLocal === textoSinCliente)

  /** Se ve el aviso de fiado sin cliente con su botón: la tecla de asignar cliente hace lo mismo. */
  export function faltaCliente(): boolean {
    return ofreceElegirCliente && vista === null && !enviando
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
    enfocarPrincipal()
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

  // Lienzo K-Fiado: un fiado que pasa el límite muestra el campo del PIN apenas se elige (RN-21), sin apretar antes
  // «Anotar». El paso sigue siendo «fiado»: ↑/↓ y Alt+N siguen cambiando de medio. En partes, el PIN se pide al cobrar.
  const pidePinDirecto = $derived(
    paso === 'fiado' && !enMixto && tramoFiado !== null && fiadoEnabled && cliente !== null &&
      superaLimiteFiado({ saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos }, montoOCero(tramoFiado)),
  )
  const pidePin = $derived(paso === 'pin' || pidePinDirecto)
  $effect(() => {
    if (!pidePinDirecto) return
    // Después de los focos que acompañan al cambio de medio.
    const t = setTimeout(() => campoPin?.focus(), 0)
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
    const ok = await onConfirmarCobro(pedido)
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
    const pedido: PedidoQR = { cuentaCobroId: v.cuentaCobroId, montoCentavos: v.montoCentavos, imprimir: forzarImprimir ? true : imprimirElegido, ...camposFiscales() }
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
      const pin = pinIngresado()
      if (pin === null) return
      limpiarError()
      await enviarCobro(tramosPendientes, imprimirPendiente, pin)
      return
    }

    // En un paso de la ventana, Enter y «P» hacen lo que dice su botón principal: nunca cobran (RN-15).
    if (vista === 'devolucion') return onCancelar()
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

    const imprimirFinal = resolverImpresion(impresionModo, impresionDefault, forzarImprimir ? true : imprimirElegido)
    limpiarError()

    if (validacion.superaLimiteFiado && pidePinDirecto) {
      const pin = pinIngresado()
      if (pin !== null) await enviarCobro(lista, imprimirFinal, pin)
      return
    }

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

  // En el PIN de un solo medio los demás se pueden tocar (lámina K-Fiado): es salir del PIN y elegir.
  const itemsMedios = $derived(listaMedios({ paso: paso === 'pin' && tramos.length === 1 ? 'fiado' : paso, medios: tramos.map((t) => t.medio), visible: tramoVisible?.medio ?? null, enviando, fiadoEnabled, cliente, teclas: teclas.medios,
    cuentas: { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length } }))
  const ELEGIR = { EFECTIVO: elegirEfectivo, TRANSFERENCIA: elegirTransferencia, QR: elegirQr, TARJETA: elegirTarjeta, FIADO: elegirFiado }

  // Tocar un medio de la lista: en el selector se elige; en el detalle es «Cambiar medio» + elegir (RF-06).
  function tocarMedio(m: MedioPago): void {
    if (m === 'EFECTIVO') verEfectivo = true
    if (paso === 'pin' && tramos.length === 1) {
      if (m === 'FIADO' || enviando) return
      volverDePin()
    }
    if (enMixto && tramoVisible !== null && !tramos.some((t) => t.medio === m)) return cambiarMedioParte(m)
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
    return !enviando && vista === null && paso !== 'selector' && paso !== 'pin' && tramos.length >= 1
  }

  // Tarjeta del total y las partes (cobro en partes o con pagos ya aprobados).
  const enPartes = $derived(enMixto || pagosParciales.some((p) => p.pasadoManual !== true))
  const reparto = $derived(
    totalCobro({
      parciales: pagosParciales,
      tramos: tramos.map((t) => ({ id: t.id, medio: t.medio, montoCentavos: montoDe(t), integrado: esIntegrado(t) })),
      visibleId: tramoVisible?.id ?? null,
      aCobrarCentavos,
      recibidoEfectivoCentavos: null,
    }),
  )
  const aprobados = $derived(pagosParciales.filter((p) => p.pasadoManual !== true))
  const resumenPartes = $derived(
    reparto.partes.map((p, i) => ({ etiqueta: p.etiqueta, monto: formatearPantalla(p.montoCentavos), estado: p.estado, cobrada: i < aprobados.length })),
  )
  const faltaPartesCentavos = $derived(reparto.estado?.tipo === 'falta' ? reparto.estado.montoCentavos : 0)
  const cobradoCentavos = $derived(aprobados.reduce((s, p) => s + p.montoCentavos, 0))
  const filas = $derived(
    filasPartes(
      aprobados,
      tramos.map((t) => ({ id: t.id, medio: t.medio, montoCentavos: montoDe(t), integrado: esIntegrado(t) })),
      tramoVisible?.id ?? null,
    ),
  )
  const numeroParte = $derived(aprobados.length + tramos.findIndex((t) => t.id === tramoVisible?.id) + 1)
  const completaLoQueFalta = $derived(
    tramoVisible !== null && enMixto && faltaPartesCentavos === 0 && tramos.indexOf(tramoVisible) > 0,
  )

  const DESPUES: Record<MedioPago, string> = { EFECTIVO: 'del efectivo', TRANSFERENCIA: 'de la transferencia', QR: 'del QR', TARJETA: 'de la tarjeta', FIADO: 'del fiado' }
  const despuesDe = $derived(tramos.length + aprobados.length === 2 ? DESPUES[aprobados[0]?.medio ?? tramos[0].medio] : 'de las otras partes')

  function ponerLoQueFalta(): void {
    if (tramoVisible === null) return
    tramoVisible.monto = centavosAEntrada((montoDe(tramoVisible) ?? 0) + faltaPartesCentavos)
    limpiarError()
  }

  // Un solo medio en efectivo y el recibido no alcanza: «Falta $X» y el resto con otro medio.
  const faltaEfectivoCentavos = $derived.by(() => {
    if (paso === 'pin' || tramos.length !== 1 || tramos[0].medio !== 'EFECTIVO') return null
    const rec = recibidoDe(tramos[0])
    return rec !== null && rec > 0 && rec < aCobrarCentavos ? aCobrarCentavos - rec : null
  })
  const mediosResto = $derived(mediosDisponiblesParaSumar.filter((m) => m !== 'EFECTIVO' && (m !== 'FIADO' || errorFiado() === null)))

  /** «Pagar el resto con otro medio»: el recibido queda como la parte en efectivo y la parte 2 cubre lo que falta. */
  function pagarResto(): void {
    const t = tramos.length === 1 && tramos[0].medio === 'EFECTIVO' ? tramos[0] : null
    const rec = t === null ? null : recibidoDe(t)
    const m = mediosResto[0]
    if (t === null || rec === null || rec <= 0 || rec >= aCobrarCentavos || m === undefined) return
    sumarMedio(m)
    if (tramos.length !== 2) return
    t.monto = centavosAEntrada(rec)
    tramos[1].monto = centavosAEntrada(aCobrarCentavos - rec)
  }

  const puedeSerMedio = (m: MedioPago): boolean => {
    const otros = tramos.filter((t) => t.id !== tramoVisible?.id)
    if (!puedeSumarMedio(m, otros, pagosParciales)) return false
    if (m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA') return cuentasDe(m).length > 0
    return m !== 'FIADO' || errorFiado() === null
  }

  /** En partes, tocar un medio sin parte cambia el de la parte que se ve (conserva su monto). */
  function cambiarMedioParte(m: MedioPago): void {
    const anterior = tramoVisible
    if (enviando || paso === 'pin' || anterior === null) return
    const sinFiado = m === 'FIADO' ? errorFiado() : null
    if (sinFiado !== null) return void mostrarAviso(sinFiado)
    if (!puedeSerMedio(m)) return void audio.error()
    const nuevo = nuevoTramo(m, m === 'EFECTIVO' || m === 'FIADO' ? null : cuentaInicial(m))
    nuevo.monto = anterior.monto
    tramos = tramos.map((t) => (t.id === anterior.id ? nuevo : t))
    limpiarError()
    mostrarTramo(nuevo.id, true)
  }

  const itemsBanda = $derived(
    enMixto ? itemsMedios.map((i) => ({ ...i, deshabilitado: enviando || paso === 'pin' || (!i.conTramo && !puedeSerMedio(i.medio) && !(i.medio === 'FIADO' && fiadoEnabled && cliente === null)) })) : itemsMedios,
  )

  const qrSinInternet = $derived(!internet.enLinea && qrIntegrado && manualQR === null && cuentasQr.length > 0 && cuentasQr.every((c) => usaQRIntegrado(qrIntegrado, c)))

  const banda = $derived(
    bandaCobro({
      medio: tramoVisible?.medio ?? null,
      enPartes,
      numeroParte,
      montoParteCentavos: tramoVisible === null ? null : montoDe(tramoVisible),
      recargoParteCentavos: tramoVisible === null ? 0 : (recargoDe(tramoVisible) ?? 0),
      aCobrarCentavos,
      recargoTotalCentavos: recargoTotalPreview ?? 0,
      totalFinalCentavos,
      articulos,
    }),
  )

  const tarjetaAMano = $derived(tramoVisible?.medio === 'TARJETA' && !esIntegrado(tramoVisible))
  const factura = $derived.by(() => {
    const t = tramoVisible
    if (t === null) return null
    const cuit = cuentaDe(t)?.cuit
    // Tarjeta a mano (lámina K-Tarjeta-a-mano): el negocio sale de la terminal elegida, no hace falta nombrarlo.
    if (tarjetaAMano && estadoFactura === 'auto') return { titulo: 'Se factura sola,', texto: 'a nombre del negocio dueño de esa terminal.' }
    return textoFactura({
      medio: t.medio,
      estado: estadoFactura,
      facturar,
      montoCentavos: montoDe(t),
      recargoCentavos: recargoDe(t) ?? 0,
      razonSocial: cuitsFacturables.find((c) => c.cuit === cuit)?.razonSocial,
      hayEfectivo: tramos.some((x) => x.medio === 'EFECTIVO') || aprobados.some((p) => p.medio === 'EFECTIVO'),
    })
  })
  const pedirFactura = $derived(
    onFacturar && tramoVisible?.medio === 'EFECTIVO'
      ? { marcada: facturar, enviando, tecla: teclas.facturarC ?? 'C', onCambiar: onFacturar }
      : null,
  )

  // Cuentas: recuadro, lista para elegir y aviso de rubro (RF-54, CP-28).
  const rotuloDeCuenta = (t: TramoEd): string =>
    t.medio === 'TARJETA' && esIntegrado(t) ? rotuloCuentaTarjeta(cuentasTarjeta, { qrIntegrado, pointIntegrado, manualPoint: manualPoint !== null }) : 'Cuenta que cobra'
  const detalleDe = (c: CuentaCobro, t: TramoEd): string =>
    detalleCuenta(c, t.medio === 'TARJETA' && esIntegrado(t), cuitsFacturables.find((f) => f.cuit === c.cuit)?.razonSocial)
  // En partes va solo el negocio que factura, y en la tarjeta a mano solo el nombre (láminas K-Mixto, K-Tarjeta-a-mano).
  const detalleVisible = (c: CuentaCobro, t: TramoEd): string => {
    if (t.medio === 'TARJETA' && !esIntegrado(t)) return ''
    if (!enPartes && !(t.medio === 'TARJETA' && esIntegrado(t))) return detalleDe(c, t)
    return detalleCuenta({ ...c, alias: null, cvu: null }, false, cuitsFacturables.find((f) => f.cuit === c.cuit)?.razonSocial)
  }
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

  function seguirDeReceptor(): void {
    if (receptor.bloquea) {
      fallar({ mensaje: docNro.trim() === '' ? 'Pedí DNI, CUIT o CUIL del cliente.' : 'Revisá el documento del cliente.', selector: '[data-testid="bloque-receptor"] input' })
      return
    }
    cerrarReceptor()
  }

  function cerrarReceptor(): void {
    subvista = null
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
  $effect(() => {
    if (!lento) return
    segundos = 1
    const t = setInterval(() => segundos++, 1000)
    return () => clearInterval(t)
  })

  const faltanPartes = $derived(enPartes && faltaPartesCentavos > 0)
  const identificable = $derived(
    !faltanPartes && ((aptitud !== null && aptitud.receptorFijado === null && hayComprobante) || receptorForzado),
  )
  // Ni en partes ni con el Point (ahí está «A mano» arriba) la lámina dibuja «cargar a mano»: aparece cuando hace
  // falta, sin internet o tras un error.
  const conPoint = $derived(tramoVisible?.medio === 'TARJETA' && esIntegrado(tramoVisible))
  const mostrarAMano = $derived(hayAMano && ((!enPartes && !conPoint) || !internet.enLinea || errorVisible !== null))
  const puedeUnaParte = $derived(
    !enPartes && paso !== 'selector' && paso !== 'pin' && tramoVisible !== null && tramoVisible.medio !== 'EFECTIVO' &&
      tramoVisible.medio !== 'FIADO' && !(tramoVisible.medio === 'QR' && !esIntegrado(tramoVisible)),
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

  type Vista = 'registrando' | 'rubro' | 'cuenta' | 'receptor' | 'negocio' | 'devolucion' | null
  const vista = $derived<Vista>(lento ? 'registrando' : subvista === 'devolucion' ? 'devolucion' : tramoRubro !== null ? 'rubro' : subvista)
  const resumenSinInternet = $derived(
    !internet.enLinea && !verEfectivo && !enPartes && paso === 'efectivo' && tramoVisible !== null && tramoVisible.recibido === '',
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

  const etiquetaPie = $derived.by(() => {
    if (medioIntegrado === 'TARJETA') return 'Cobrar con el Point'
    if (medioIntegrado === 'TRANSFERENCIA') return 'Esperar transferencia'
    if (medioIntegrado === 'QR') return 'Cobrar con QR'
    if (tramos.length === 1 && tramos[0].medio === 'FIADO') return 'Anotar en su cuenta'
    return 'Cobrar'
  })

  const sufijo = $derived.by(() => {
    if (vista !== null && tramoVisible !== null) return `${etiquetaMedio(tramoVisible.medio)} · ${banda.importe}`
    if (enPartes) return `Pago en ${aprobados.length + tramos.length} partes`
    return internet.enLinea ? '' : 'Sin internet'
  })

  const imprimirMarcado = $derived(resolverImpresion(impresionModo, impresionDefault, imprimirElegido))
  const cuponRepetido = $derived(codigoErrorExterno === 'cupon_repetido' && errorExterno !== null)
  const avisoPie = $derived.by(() => {
    if (cuponRepetido) return 'Corregí el cupón'
    if (pidePin) return textoPin.trim() === '' ? 'Falta el PIN del Dueño' : null
    return faltaEfectivoCentavos === null ? null : `Falta ${formatearPantalla(faltaEfectivoCentavos)}`
  })
  // Todas las partes con monto y no alcanzan (lámina K-Mixto-falta). Con una vacía, el botón sigue para decir cuál.
  const partesCortas = $derived(enPartes && faltaPartesCentavos > 0 && tramos.every((t) => (montoDe(t) ?? 0) > 0))
  const bloqueado = $derived(
    faltaAlgoFiscal || cuponRepetido || paso === 'selector' || faltaEfectivoCentavos !== null || partesCortas ||
      (pidePin && textoPin.trim() === ''),
  )

  /** Esc o «Volver»: de un paso de la ventana vuelve al cobro (true); si no hay paso, false y la caja cierra. */
  export function volver(): boolean {
    if (vista === 'cuenta') cerrarCuentas()
    else if (vista === 'receptor') cerrarReceptor()
    else if (vista === 'negocio') cerrarNegocios()
    else return false // «devolucion»: Esc cierra el cobro
    return true
  }

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    limpiarError()
    cambiarPaso(pasoDeMedio(tramos[0]?.medio ?? 'EFECTIVO'))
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
    total={formatearPantalla(aCobrarCentavos)}
    totalConRecargo={hayTarjeta && recargoTotalPreview !== null && recargoTotalPreview > 0 ? formatearPantalla(totalACobrarPreview) : null}
    {bloqueado}
    aviso={avisoPie}
    avisoTestid={faltaEfectivoCentavos === null ? 'cobro-falta-pin' : 'cobro-pie-falta'}
    volver={paso === 'pin' && enMixto ? 'Volver' : 'Volver al ticket'}
    apilado={enPartes}
    avisoError={cuponRepetido}
    devolver={cobradoCentavos > 0 ? `Devolver los ${formatearPantalla(cobradoCentavos)} y salir` : null}
    onDevolver={devolverPartes}
    onImprimir={(marcada) => (imprimirElegido = marcada)}
    onVolver={paso === 'pin' && enMixto ? volverDePin : onCancelar}
    onConfirmar={() => void confirmar(paso === 'pin' ? imprimirPendiente : false)}
  />
{/snippet}

{#snippet piePasos()}
  {#if vista === 'registrando'}
    <span class="flex flex-1 items-center gap-1.5 text-control font-bold text-azul"><Icono nombre="reloj" tamano={15} />Lleva {segundos} segundos</span>
  {:else if vista === 'devolucion'}
    <Boton variante="principal" tamano="grande" disabled={devolviendo} onclick={onCancelar}>Volver al ticket</Boton>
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
        {rubroElegido === 'sugerida' ? `Seguir con ${cuentaApta?.nombre}` : 'Cobrar igual'}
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
    onElegir={(id) => elegirCuentaDe(t, id)}
  />
{/snippet}

{#snippet medios()}
  <MediosCobro items={itemsBanda} {qrSinInternet} onTocar={tocarMedio} />
{/snippet}

{#snippet franja()}
  <BandaCobro
    rotulo={banda.rotulo}
    importe={banda.importe}
    nota={banda.nota}
    ticket={banda.ticket}
    recargo={banda.recargo}
    totalTicket={banda.totalTicket}
    importeDigital={banda.digital}
  />
{/snippet}

{#snippet montoParte(t: TramoEd)}
  {#if enMixto}
    <div class="flex items-start gap-3">
      <Campo
        id="cobro-monto-{t.medio.toLowerCase()}-{t.id}"
        rotulo="Monto de esta parte"
        aria-label="Monto de esta parte · {etiquetaMedio(t.medio)}"
        unidad="$"
        class="w-47.5 shrink-0"
        data-campo="monto"
        inputmode="decimal"
        value={formatearEntrada(t.monto).replace('$', '')}
        onkeydown={(ev) => alTeclearMonto(t, ev)}
        oninput={(ev) => alEditarMontoMedio(t, ev)}
      />
      {#if t.id === tramoVisible?.id && faltaPartesCentavos > 0}
        <Boton class="mt-4.75" tamano="encabezado" sinFoco disabled={enviando} data-testid="poner-lo-que-falta" onclick={ponerLoQueFalta}>
          Poner lo que falta: {formatearPantalla((montoDe(t) ?? 0) + faltaPartesCentavos)}
        </Boton>
      {:else if t.id === tramoVisible?.id && completaLoQueFalta}
        <span class="mt-4.75 self-center text-control text-tinta-suave">Es lo que falta después {despuesDe}.</span>
      {/if}
    </div>
    <AvisoPuntoDecimal marca={marcaDe(t, 'monto')} entrada={t.monto} />
  {/if}
{/snippet}

{#snippet paneles()}
  {#if paso !== 'selector'}
    <div class="flex flex-col gap-3" data-testid="tramos-cobro">
      {#each tramos as t (t.id)}
        {@const medio = t.medio}
        <div class="flex flex-col gap-3" hidden={t.id !== tramoVisible?.id} data-testid="tramo-cobro" data-tramo={t.id}>
          {#if medio !== 'TARJETA'}{@render montoParte(t)}{/if}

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
              puedeResto={mediosResto.length > 0}
              onResto={pagarResto}
            />
          {:else if medio === 'TRANSFERENCIA'}
            <PanelTransferencia cuentaElegida={enPartes ? null : cuentaDe(t)} manual={manualTransferencia}>
              {#snippet cuenta()}{@render cuentaTramo(t)}{/snippet}
            </PanelTransferencia>
          {:else if medio === 'QR'}
            <PanelQR integrada={esIntegrado(t)} manual={manualQR}>
              {#snippet cuenta()}{@render cuentaTramo(t)}{/snippet}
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
              enPartes={enPartes}
              unaSola={cuentasTarjeta.length === 1}
              recargoTexto={recargoT === null ? '—' : formatearPantalla(recargoT)}
              totalTexto={recargoT === null || montoDe(t) === null ? '—' : formatearPantalla((montoDe(t) ?? 0) + recargoT)}
              hayPoint={manualPoint === null && elegida !== null && usaPointIntegrado(qrIntegrado, pointIntegrado, elegida)}
              admiteAMano={elegida?.admiteTarjetaManual !== false}
              errorCupon={cuponRepetido ? errorExterno : null}
              onModo={(aMano) => {
                t.forzarManual = aMano
                limpiarError()
                enfocar(`[data-tramo="${t.id}"] [data-campo="${aMano ? 'marca' : 'cuotas'}"]`)
              }}
              onCampo={(campo, ev) => alEditarCampoTexto(t, campo, ev)}
            >
              {#snippet cuenta()}{@render cuentaTramo(t)}{/snippet}
              {#snippet monto()}{@render montoParte(t)}{/snippet}
            </PanelTarjeta>
          {:else}
            <PanelFiado
              {cliente}
              montoCentavos={montoDe(t)}
              {enMixto}
              {enviando}
              {debeDesde}
              pin={pidePin ? { texto: textoPin, onInput: alEditarPin } : null}
              onCambiarCliente={paso === 'pin' ? volverDePin : undefined}
              bind:campoPin
            />
          {/if}
        </div>
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet bajoPaneles()}
  {#if pedirCuitFactura}
    <div role="group" aria-label={rotuloNegocio} data-testid="selector-cuit-factura" tabindex="-1" class="flex shrink-0 flex-col gap-1 outline-none">
      <span class="text-minimo font-semibold text-tinta-suave" aria-hidden="true">{rotuloNegocio}</span>
      <div class="flex min-h-11.5 items-center gap-3 rounded-control border border-linea py-1 pr-2 pl-3">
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
    </div>
  {/if}

  {#if paso !== 'selector' && factura !== null && (faltaEfectivoCentavos === null || facturar) && !faltanPartes}
    <FacturaCobro estado={estadoFactura} titulo={factura.titulo} texto={factura.texto} pedir={pedirFactura} />
  {/if}
  {#if tarjetaAMano && !faltanPartes && paso !== 'selector'}
    <p class="m-0 text-detalle text-tinta-suave [@media(max-height:900px)]:hidden">
      Para cuando se cobra con un posnet que el sistema no maneja. Funciona sin internet. Lote y cupón no se pueden repetir.
    </p>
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

  {#if aptitud !== null && aptitud.receptorFijado !== null && !receptorForzado && hayComprobante}
    <p class="m-0 text-control" data-testid="receptor-fijado">
      Cliente identificado: <b>{TIPOS_DOCUMENTO.find((x) => x.tipo === aptitud?.receptorFijado?.docTipo)?.nombre ?? 'Documento'} {aptitud.receptorFijado.docNro}</b>
    </p>
  {/if}
  {#if receptor.visible && receptor.bloquea && receptor.obligatorio}
    <Aviso tipo="atencion" testid="falta-receptor" texto="Falta el documento del cliente para facturar." />
  {:else if receptor.visible && receptor.aEnviar !== undefined}
    <p class="m-0 text-control">
      Cliente: <b>{TIPOS_DOCUMENTO.find((x) => x.tipo === receptor.aEnviar?.docTipo)?.nombre} {receptor.aEnviar.docNro}</b>
    </p>
  {/if}

  {#if identificable || mostrarAMano || puedeUnaParte}
    <div class="flex flex-wrap items-center gap-2">
      {#if identificable}
        <!-- En la tarjeta a mano la lámina no lo dibuja: queda como enlace chico. -->
        <Boton
          icono="usuario"
          variante={tarjetaAMano ? 'fantasma' : 'secundario'}
          sinFoco
          class={tarjetaAMano ? 'h-7! text-detalle!' : 'h-9!'}
          disabled={enviando}
          onclick={identificar}>Identificar cliente</Boton
        >
      {/if}
      <span class="flex-1"></span>
      <!-- Ni el efectivo (su «resto con…»), ni el fiado, ni el QR a mano llevan «Pagar solo una parte». Las láminas
           no lo dibujan: queda como enlace chico, el único camino para partir sin efectivo. -->
      {#if puedeUnaParte}
        <CobroSumar discreto chico={tarjetaAMano} medios={mediosDisponiblesParaSumar} {enviando} {fiadoEnabled} onSumar={sumarMedio} />
      {/if}
      {#if mostrarAMano}
        <!-- Toma foco con Tab (Enter lo acciona, ver `confirmar`); con el mouse no lo roba (RN-15). -->
        <Boton
          icono="candado"
          class="h-9!"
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
  {#if errorVisible && !(cuponRepetido && errorLocal === null && tramoVisible?.medio === 'TARJETA')}
    <!-- En los datos del cliente el error ya se ve bajo el número (lámina K-Receptor): el aviso queda solo para lectores de pantalla. -->
    <div class={vista === 'receptor' && errorVisible === 'Revisá el documento del cliente.' ? 'sr-only' : 'contents'}>
      <Aviso tipo="atencion" rol="alert" testid="cobro-error" texto={errorVisible}>
        {#snippet acciones()}
          {#if ofreceElegirCliente}
            <Boton tamano="chico" sinFoco disabled={enviando} onclick={() => elegirCliente?.()}>Elegir cliente</Boton>
          {/if}
        {/snippet}
      </Aviso>
    </div>
  {/if}
{/snippet}

{#snippet lector()}
  <span class="flex min-w-0 items-center gap-1.5 truncate text-detalle text-menu-texto max-md:hidden">
    <Icono nombre="codigo" tamano={15} />El lector espera hasta terminar el cobro
  </span>
{/snippet}

<Ventana
  idTitulo="titulo-modal-cobro"
  titulo="Cobrar el ticket"
  tituloSufijo={sufijo}
  cabeceraGrande
  cabeceraExtra={vista === 'registrando' ? undefined : lector}
  onCerrar={onCancelar}
  cerrarDeshabilitado={enviando}
  testidCerrar="marco-cobro-cerrar"
  tamano={vista === 'registrando' ? 'max-w-160' : vista !== null ? 'max-w-170' : enPartes ? 'h-152.5 max-w-280' : 'max-w-195 [&.con-teclas]:max-w-215'}
  claseDialogo="[&_header>kbd]:hidden! {vista === 'registrando' || (vista === null && cobradoCentavos > 0) ? '[&_[data-testid=marco-cobro-cerrar]]:invisible' : ''}"
  claseCuerpo={enPartes && vista === null ? 'flex gap-3 overflow-hidden bg-fondo p-3' : 'flex flex-col gap-3 overflow-y-auto px-4 py-3.5'}
  pie={vista !== null ? piePasos : enPartes ? undefined : pie}
  alinearPie={vista !== null && vista !== 'registrando' ? 'fin' : 'libre'}
  clasePie="gap-3!"
  bind:dialogo={dialogoEl}
  onkeydown={alTeclearModal}
  onfocusin={actualizarFocoTexto}
  onfocusout={() => queueMicrotask(actualizarFocoTexto)}
>
  <h3 class="sr-only" data-testid="cobro-subtitulo">{subtitulo}</h3>
  {#if vista === 'registrando'}
    <RegistrandoCobro />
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
  {:else if vista === 'cuenta' && tramoElegir !== null}
    <h3 class="m-0 text-pantalla font-extrabold">{rotuloDeCuenta(tramoElegir)}</h3>
    <p class="m-0 text-control">Ya viene elegida la que conviene. Cambiala solo si el cliente pide pagar a otra cuenta.</p>
    <ElegirOpcion opciones={opcionesCuenta} elegido={cuentaPropuesta} onElegir={(id) => (cuentaPropuesta = id)} etiqueta={rotuloDeCuenta(tramoElegir)} />
  {:else if vista === 'negocio'}
    <h3 class="m-0 text-pantalla font-extrabold">Negocio que hace la factura</h3>
    <p class="m-0 text-control">
      {negocio ? 'Cambialo solo si la factura tiene que salir a nombre de otro negocio.' : 'Elegí a nombre de qué negocio sale la factura.'}
    </p>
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
      errorDoc={!resultadoDoc.valido && docNro.trim() !== '' ? resultadoDoc.mensaje : null}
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
      <ElegirOpcion opciones={opcionesRubro} elegido={rubroElegido} onElegir={(id) => (opcionRubro = id)} etiqueta="Qué hacer con el rubro" />
      <p class="m-0 text-detalle text-tinta-suave">Aparece al elegir una cuenta que no factura algún rubro del ticket. No pide PIN.</p>
    </div>
  {:else if enPartes}
    <PartesPago
      filas={filas}
      falta={faltaPartesCentavos > 0 ? formatearPantalla(faltaPartesCentavos) : null}
      {enviando}
      onVer={(id) => mostrarTramo(id, true)}
    >
      {#snippet sumar()}
        {#if paso !== 'pin'}
          <CobroSumar medios={mediosDisponiblesParaSumar} {enviando} {fiadoEnabled} onSumar={sumarMedio} texto="Agregar otro pago" ancho />
        {/if}
      {/snippet}
    </PartesPago>
    <div class="flex min-w-0 flex-1 flex-col gap-2.5 overflow-y-auto rounded-bloque border border-linea bg-superficie px-4 py-3">
      <div class="flex min-h-8 shrink-0 items-center gap-2.5">
        <h3 class="m-0 text-panel font-extrabold whitespace-nowrap">Parte {numeroParte} · {tramoVisible ? etiquetaMedio(tramoVisible.medio) : ''}</h3>
        <span class="flex-1"></span>
        {#if enMixto && tramoVisible}
          <Boton variante="peligro" tamano="chico" icono="cerrar" sinFoco class="h-8!" disabled={enviando} onclick={() => quitarTramo(tramoVisible.id)}>Quitar esta parte</Boton>
        {/if}
      </div>
      {@render errores()}
      {@render franja()}
      {@render medios()}
      {@render paneles()}
      {#if faltaPartesCentavos > 0}
        <Aviso tipo="atencion">
          <b>Las partes suman {formatearPantalla(totalFinalCentavos - faltaPartesCentavos)}. Faltan {formatearPantalla(faltaPartesCentavos)}.</b>
          <span class="text-tinta-suave">Subí esta parte o agregá otro pago.</span>
        </Aviso>
      {/if}
      {#if cobradoCentavos > 0}
        <Aviso tipo="info">
          <b>Ya cobraste {formatearPantalla(cobradoCentavos)} con {aprobados.map((p) => etiquetaMedio(p.medio)).join(' y ')}.</b>
          <span class="text-tinta-suave">Para salir del cobro primero hay que devolverlos.</span>
        </Aviso>
      {/if}
      {@render bajoPaneles()}
      {#if faltaPartesCentavos === 0 && cobradoCentavos === 0 && paso !== 'pin'}
        <p class="m-0 mt-auto text-detalle text-tinta-suave">
          Una parte en efectivo o fiado queda «Cargada» y se cobra al final, con el botón. Una parte por Mercado Pago o tarjeta pasa a «Cobrada» apenas
          entra la plata.
        </p>
      {/if}
    </div>
    <div class="flex w-72.5 shrink-0 flex-col gap-2.5 overflow-y-auto max-xl:w-62.5">
      <ResumenPartes
        total={formatearPantalla(totalFinalCentavos)}
        partes={resumenPartes}
        estado={reparto.estado === null ? null : { tipo: reparto.estado.tipo, monto: formatearPantalla(reparto.estado.montoCentavos) }}
      />
      {@render pie()}
    </div>
  {:else}
    {@render franja()}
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
      <p class="m-0 text-control">Elegí el medio de pago.</p>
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
      <div class={resumenSinInternet ? 'sr-only' : 'contents'}>
        {@render paneles()}
        {@render bajoPaneles()}
      </div>
      {#if tramoVisible?.medio === 'EFECTIVO' && faltaEfectivoCentavos === null && internet.enLinea}
        <p class="m-0 text-detalle text-tinta-suave">Cada billete suma a lo recibido. Al cobrar se abre el cajón.</p>
      {:else if faltaEfectivoCentavos !== null && mediosResto.length > 0}
        <p class="m-0 text-detalle text-tinta-suave">
          Al tocarlo se abre el pago en partes: el efectivo queda en {formatearPantalla(aCobrarCentavos - faltaEfectivoCentavos)} y aparece la parte 2 por lo
          que falta, donde se elige el medio.
        </p>
      {/if}
    {/if}
  {/if}
</Ventana>
