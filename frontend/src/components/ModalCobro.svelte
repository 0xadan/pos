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
import { aplicarBilleteRapido, cuentasParaMedio, resolverImpresion, restanteCobro, superaLimiteFiado, validarCobro, necesitaCuitFactura, TIPOS_DOCUMENTO, CODIGO_FALTA_RECEPTOR, validarDocumento, cuitSugeridoPreseleccionable, type AccionBillete, type AptitudCobro, type CuentaCobro, type MedioPago, type ReceptorCobro, type TramoCobroInput, } from '../lib/cobro'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../lib/dinero'
  import type { PedidoCobrar } from '../lib/ticket'
  import { mostrarConfirmarAMano, primerTramoIntegrado, puedeSumarMedio, type PedidoQR } from '../lib/cobroQR'
import { avisoPendiente as calcularAvisoPendiente, avisosTope as calcularAvisosTope, cuitDeC, derivarReceptor, errorCuitFactura, errorFiscalAlConfirmar, faltaAlgoFiscal as hayFaltaFiscal, montoComprobante as calcularMontoComprobante, rubrosConfirmados as calcularRubrosConfirmados, rubrosConfirmadosC as calcularRubrosConfirmadosC, } from '../lib/fiscalCobro'
import { aPedidoPago, armarTramo, cuentaInicial as cuentaInicialDe, ERRORES_POINT, esIntegradoTramo, etiquetaPrincipal, mediosParaSumar, montoDe as montoPuro, nuevoTramo as nuevoTramoEd, recargoDe as recargoPuro, recargoTotal, recibidoDe, validarIntegrado, vueltoTextoDe as vueltoPuro, pasoDeMedio, valorPrevio, type CampoTramo, type ClaveCampo, type ErrorCobro, type EstadoEdicion, type TramoEd, } from '../lib/tramosCobro'
  import type { PasoCobro, PropsModalCobro } from './cobro/propsCobro'
  import CobroAvisosTope from './cobro/CobroAvisosTope.svelte'
  import PanelEfectivo from './cobro/PanelEfectivo.svelte'; import CobroPie from './cobro/CobroPie.svelte'; import PanelTransferencia from './cobro/PanelTransferencia.svelte'; import PanelQR from './cobro/PanelQR.svelte'; import PanelTarjeta from './cobro/PanelTarjeta.svelte'
  import CobroPin from './cobro/CobroPin.svelte'
  import CobroSelector from './cobro/CobroSelector.svelte'
  import CobroSumar from './cobro/CobroSumar.svelte'
  import MarcoCobro from './cobro/MarcoCobro.svelte'
  import { accionAlTocarMedio, listaMedios } from '../lib/listaMedios'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { crearGuardaRafaga } from '../lib/rafaga'

  const NOMBRE_DIGITAL = { TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta' } as const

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
  const yaCobradoCentavos = $derived(totalFinalCentavos - aCobrarCentavos)
  const hayParciales = $derived(pagosParciales.some((p) => p.pasadoManual !== true))

  const enMixto = $derived(tramos.length > 1)
  const tramoEfectivo = $derived(tramos.find((t) => t.medio === 'EFECTIVO') ?? null)
  const tramoFiado = $derived(tramos.find((t) => t.medio === 'FIADO') ?? null)

  const montoDe = (t: TramoEd): number | null => montoPuro(t, enMixto, aCobrarCentavos)
  const recargoDe = (t: TramoEd): number | null => recargoPuro(t, montoDe(t))
  const vueltoTextoDe = (t: TramoEd): string => vueltoPuro(t, montoDe(t))
  const montoOCero = (t: TramoEd | null): number => (t === null ? 0 : (montoDe(t) ?? 0))

  let cuitFacturaElegido = $state('')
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

  const superaLimite = $derived.by(() => {
    if (tramoFiado === null || cliente === null) return false
    const monto = montoDe(tramoFiado)
    return monto !== null && monto > 0 && superaLimiteFiado(cliente, monto)
  })

  const vistaTramos = $derived(tramos.map((t) => ({ medio: t.medio, cuentaCobroId: t.cuentaId, integrado: esIntegrado(t) })))
  const indiceIntegrado = $derived(primerTramoIntegrado(vistaTramos, (v) => v.integrado))
  const medioIntegrado = $derived(indiceIntegrado === -1 ? null : tramos[indiceIntegrado].medio)
  const mostrarAMano = $derived(mostrarConfirmarAMano(vistaTramos, (v) => v.integrado))

  const mediosDisponiblesParaSumar = $derived(
    mediosParaSumar(tramos, pagosParciales, { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length }),
  )

  const imprimePorDefecto = $derived(resolverImpresion(impresionModo, impresionDefault, null))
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

  const alEditarRecibido = (t: TramoEd, ev: Event): void => editar({ id: t.id, campo: 'recibido' }, ev, (v) => (t.recibido = v))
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

  const fallar = (e: ErrorCobro): false => falla(e.mensaje, e.selector)

  export function elegirEfectivo(): void {
    if (enviando || paso !== 'selector') return
    arrancarCon('EFECTIVO')
    enfocar('[data-campo="recibido"]')
  }

  /** Arranca el cobro con un medio digital; false si no hay cuentas habilitadas. */
  function elegirDigital(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): boolean {
    if (enviando || paso !== 'selector') return false
    if (cuentasDe(medio).length === 0) {
      mostrarAviso(`No hay cuentas habilitadas para ${NOMBRE_DIGITAL[medio]}.`)
      return false
    }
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

  function errorFiado(verbo: 'cobrar con' | 'combinar con'): string | null {
    if (!fiadoEnabled) return 'El pago fiado no está habilitado.'
    return cliente === null ? `Asigná un cliente (W) antes de ${verbo} fiado.` : null
  }

  export function elegirFiado(): void {
    if (enviando || paso !== 'selector') return
    const sinFiado = errorFiado('cobrar con')
    if (sinFiado !== null) return void mostrarAviso(sinFiado)
    arrancarCon('FIADO')
    void tick().then(() => dialogoEl?.focus())
  }

  function sumarMedio(m: MedioPago): void {
    if (enviando || !puedeSumarMedio(m, tramos, pagosParciales)) return
    const sinFiado = m === 'FIADO' ? errorFiado('combinar con') : null
    if (sinFiado !== null) return void mostrarAviso(sinFiado)
    if ((m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA') && cuentasDe(m).length === 0) {
      return void mostrarAviso(`No hay cuentas habilitadas para ${NOMBRE_DIGITAL[m]}.`)
    }
    const nuevo = nuevoTramo(m, m === 'EFECTIVO' || m === 'FIADO' ? null : cuentaInicial(m))
    tramos = [...tramos, nuevo]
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
    limpiarError()
    cambiarPaso(pasoDeMedio(tramos[tramos.length - 1].medio))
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

  const itemsMedios = $derived(listaMedios({ paso, medios: tramos.map((t) => t.medio), enviando, fiadoEnabled, cliente,
    cuentas: { TRANSFERENCIA: cuentasTransferencia.length, QR: cuentasQr.length, TARJETA: cuentasTarjeta.length } }))
  const ELEGIR = { EFECTIVO: elegirEfectivo, TRANSFERENCIA: elegirTransferencia, QR: elegirQr, TARJETA: elegirTarjeta, FIADO: elegirFiado }

  // Tocar un medio de la lista: en el selector se elige; en el detalle es «Cambiar medio» + elegir (RF-06).
  function tocarMedio(m: MedioPago): void {
    if (accionAlTocarMedio(paso) === 'cambiar') { if (itemsMedios.find((i) => i.medio === m)?.elegido) return; volverASelector() }
    ELEGIR[m]()
  }

  function volverASelector(): void {
    if (enviando) return
    tramos = []
    textoPin = ''
    limpiarError()
    cambiarPaso('selector')
    void tick().then(() => dialogoEl?.focus())
  }

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    limpiarError()
    cambiarPaso(pasoDeMedio(tramos[0]?.medio ?? 'EFECTIVO'))
  }
</script>

<MarcoCobro
  titulo="Cobrar venta"
  idTitulo="titulo-modal-cobro"
  onCerrar={onCancelar}
  cerrarDeshabilitado={enviando}
  bind:dialogo={dialogoEl}
  cuerpoLibre
  tamano="h-[43em] max-w-[65em]"
  onkeydown={alTeclearModal}
  onfocusin={actualizarFocoTexto}
  onfocusout={() => queueMicrotask(actualizarFocoTexto)}
>
  <CobroSelector items={itemsMedios} onTocar={tocarMedio} />
  <div class="flex min-w-0 flex-1 flex-col overflow-y-auto pr-[0.25em]">
    {#if hayParciales}
      <div class="mt-3 grid grid-cols-2 gap-3 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-2.5">
        <div>
          <span class="block text-sm font-medium text-emerald-900">Ya cobrado</span>
          <span class="text-xl font-bold text-emerald-900" data-testid="cobro-ya-cobrado">{formatearPantalla(yaCobradoCentavos)}</span>
        </div>
        <div class="text-right">
          <span class="block text-sm font-medium text-slate-600">Falta cobrar</span>
          <span class="text-xl font-extrabold text-slate-900" data-testid="cobro-restante">{formatearPantalla(aCobrarCentavos)}</span>
        </div>
      </div>
    {/if}

    {#if errorVisible}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{errorVisible}</p>
    {/if}

    {#if paso === 'selector'}
      <p class="mt-4 text-base text-slate-600">Elegí el medio de pago:</p>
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
      <div class="mt-4 space-y-4" data-testid="tramos-cobro">
        {#if pedirCuitFactura}
          <div class="rounded-xl border border-violet-200 bg-violet-50 p-4">
            <label class="block text-base font-semibold text-violet-900" for="cuit-factura">
              Factura de la parte en efectivo o fiado: ¿con qué CUIT?
            </label>
            <select
              id="cuit-factura"
              data-testid="selector-cuit-factura"
              class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 py-2.5 text-lg"
              bind:value={cuitFacturaElegido}
              onchange={() => (errorLocal = null)}
            >
              <option value="">Elegí un CUIT</option>
              {#each cuitsFacturables as c (c.cuit)}
                <option value={c.cuit}>{c.razonSocial} ({c.cuit})</option>
              {/each}
            </select>
          </div>
        {/if}
        {#each tramos as t (t.id)}
          {@const medio = t.medio}
          {@const integ = esIntegrado(t)}
          {@const cuentaElegida = cuentaDe(t)}
          {@const recargoT = recargoDe(t)}
          <div data-testid="tramo-cobro" data-tramo={t.id}>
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
              onQuitar={() => quitarTramo(t.id)}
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
              valores={t}
              recargoTexto={recargoT === null ? '—' : formatearPantalla(recargoT)}
              totalTexto={recargoT === null || montoDe(t) === null ? '—' : formatearPantalla((montoDe(t) ?? 0) + recargoT)}
              onMontoInput={(ev) => alEditarMontoMedio(t, ev)}
              onElegirCuenta={(ev) => alElegirCuenta(t, ev)}
              onCampo={(campo, ev) => alEditarCampoTexto(t, campo, ev)}
              onQuitar={() => quitarTramo(t.id)}
            />
          {:else}
            <div class="rounded-xl border border-amber-200 bg-amber-50 p-4 space-y-3" data-testid="cobro-fiado">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-amber-950">Fiado</h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarTramo(t.id)}
                    class="inline-flex min-h-11 items-center px-4 text-base font-medium text-amber-800 underline hover:text-amber-950"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if cliente}
                <dl class="grid grid-cols-2 gap-y-1 text-sm text-amber-950">
                  <dt class="text-amber-800">Cliente</dt>
                  <dd class="text-right font-bold">{cliente.nombre}</dd>
                  <dt class="text-amber-800">Saldo actual</dt>
                  <dd class="text-right font-semibold">{formatearPantalla(cliente.saldoCentavos)}</dd>
                  <dt class="text-amber-800">Límite de fiado</dt>
                  <dd class="text-right font-semibold">
                    {cliente.limiteCentavos > 0 ? formatearPantalla(cliente.limiteCentavos) : 'Sin tope'}
                  </dd>
                </dl>
              {/if}

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-amber-900" for="cobro-monto-fiado-{t.id}">Monto fiado</label>
                  <input
                    id="cobro-monto-fiado-{t.id}"
                    value={t.monto}
                    data-campo="monto"
                    oninput={(ev) => alEditarMontoMedio(t, ev)}
                    class="mt-1 w-full rounded-lg border border-amber-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              {#if superaLimite}
                <div
                  class="rounded-lg border border-red-300 bg-red-50 px-3 py-2 text-sm font-semibold text-red-800"
                  data-testid="cobro-alerta-limite"
                >
                  Supera el límite de fiado. Al confirmar se pedirá el PIN del Dueño.
                </div>
              {/if}
            </div>
          {/if}
          </div>
        {/each}

        <CobroSumar medios={mediosDisponiblesParaSumar} {enviando} {fiadoEnabled} onSumar={sumarMedio} />
      </div>

      <div class="mt-4 flex flex-wrap items-center justify-between gap-2 text-sm text-slate-600">
        <button
          type="button"
          class="underline hover:text-slate-900"
          tabindex="-1"
          disabled={enviando}
          onclick={volverASelector}
        >
          Cambiar medio
        </button>
        <span>
          {#if impresionModo === 'siempre'}
            Se imprimirá el ticket siempre
          {:else if impresionModo === 'nunca'}
            Sin impresión de ticket
          {:else if imprimePorDefecto}
            Enter imprime ticket
          {:else}
            Enter cobra sin imprimir
          {/if}
        </span>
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
        {#if aptitud !== null && aptitud.receptorFijado !== null && !receptorForzado}
          <p class="mt-4 rounded-lg bg-slate-100 px-3 py-2 text-base text-slate-800" data-testid="receptor-fijado">
            Cliente identificado: {TIPOS_DOCUMENTO.find((x) => x.tipo === aptitud!.receptorFijado!.docTipo)?.nombre ?? 'Documento'}
            {aptitud.receptorFijado.docNro}
          </p>
        {:else if !receptor.visible}
          <button
            type="button"
            class="mt-4 min-h-11 rounded-lg border border-slate-300 px-4 text-base text-slate-700 hover:bg-slate-100"
            disabled={enviando}
            onclick={() => (receptorAbierto = true)}
          >
            Identificar cliente
          </button>
        {:else}
          <fieldset class="mt-4 space-y-3 rounded-xl border border-slate-300 bg-slate-50 p-4" data-testid="bloque-receptor">
            <legend class="px-1 text-base font-semibold text-slate-900">
              Identificar cliente{receptor.obligatorio ? ' (obligatorio)' : ''}
            </legend>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <label class="block text-sm font-medium text-slate-700">
                Tipo de documento
                <select
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  disabled={enviando}
                  value={String(docTipo)}
                  onchange={(ev) => (docTipo = Number((ev.currentTarget as HTMLSelectElement).value) as 80 | 86 | 96)}
                >
                  {#each TIPOS_DOCUMENTO as d (d.tipo)}
                    <option value={String(d.tipo)}>{d.nombre}</option>
                  {/each}
                </select>
              </label>
              <label class="block text-sm font-medium text-slate-700">
                Número de documento
                <input
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  type="text"
                  inputmode="numeric"
                  autocomplete="off"
                  spellcheck="false"
                  data-texto-libre="true"
                  disabled={enviando}
                  bind:value={docNro}
                />
              </label>
              <label class="block text-sm font-medium text-slate-700">
                Condición frente al IVA
                <select
                  class="mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base"
                  disabled={enviando}
                  bind:value={condicionIva}
                >
                  {#each aptitud !== null && aptitud.condiciones.length > 0 ? aptitud.condiciones : [{ id: 5, descripcion: 'Consumidor Final' }] as c (c.id)}
                    <option value={String(c.id)}>{c.descripcion}</option>
                  {/each}
                </select>
              </label>
            </div>
            {#if !resultadoDoc.valido && docNro.trim() !== ''}
              <p class="text-sm font-medium text-red-700" role="alert">{resultadoDoc.mensaje}</p>
            {:else if receptor.obligatorio && docNro.trim() === ''}
              <p class="text-sm text-slate-700">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}
      {/if}
    {/if}
  </div>
  {#snippet pie()}
    <CobroPie
      {enviando}
      {mostrarAMano}
      {impresionModo}
      etiqueta={etiquetaPrincipal(medioIntegrado)}
      teclaImprimir={teclas.confirmarImprimir}
      bloqueado={faltaAlgoFiscal || paso === 'selector' || paso === 'pin'}
      enDetalle={paso !== 'selector' && paso !== 'pin'}
      total={formatearPantalla(totalFinalCentavos)}
      totalConRecargo={hayTarjeta && recargoTotalPreview !== null && recargoTotalPreview > 0 ? formatearPantalla(totalACobrarPreview) : null}
      onConfirmar={(imprimir, aMano) => void confirmar(imprimir, aMano)}
    />
  {/snippet}
</MarcoCobro>
