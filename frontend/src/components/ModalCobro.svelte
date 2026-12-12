<script lang="ts">
  // Modal de cobro en efectivo, medios digitales en modo Manual (Transferencia,
  // QR, Tarjeta), fiado y pagos mixtos 1–5 (Espacio; RF-06, RF-40, RF-47, RF-53,
  // RF-67, RF-71, RF-77, RN-04, RN-15, RN-21, CP-04, CP-29, CP-31, CP-34,
  // CP-37, CP-39, CP-43, HU-04, HU-07, HU-16, HU-18). Sin float ni redondeo de
  // cobros. Blindado contra ráfagas del lector en todos sus subpasos.
  // T-PC2-07: lista de tramos (un medio digital se repite en otra cuenta) y
  // cobro por el restante cuando ya hay pagos parciales aprobados.
  import { onMount, tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import type { ImpresionDefault, ImpresionModo } from '../lib/clientesApi'
  import {
    aplicarBilleteRapido,
    calcularVueltoEfectivo,
    cuentasParaMedio,
    resolverImpresion,
    restanteCobro,
    superaLimiteFiado,
    validarCobro,
    type AccionBillete,
    type CuentaCobro,
    type MedioPago,
    type PagoParcialCobro,
    type TramoCobroInput,
    necesitaCuitFactura,
    TIPOS_DOCUMENTO,
    avisoRubro,
    avisoRubroC,
    CODIGO_FALTA_RECEPTOR,
    CODIGO_RUBRO_C,
    preseleccionarCuenta,
    exigeReceptor,
    validarDocumento,
    type AptitudCobro,
    type ReceptorCobro,
    cuitSugeridoPreseleccionable,
  } from '../lib/cobro'
  import type { CuitFacturable } from '../lib/ticket'
  import { avisoNivelCuit, claseNivelTope, type NivelTope } from '../lib/topeVista'
  import {
    calcularRecargoCuotas,
    centavosAEntrada,
    formatearPantalla,
    parsearCentavos,
    parsearPuntosBasicosNoNegativo,
  } from '../lib/dinero'
  import type { ClienteVentaEnTicket, PedidoCobrar, TramoCobroPedido } from '../lib/ticket'
  import {
    mostrarConfirmarAMano,
    primerTramoIntegrado,
    puedeSumarMedio,
    usaPointIntegrado,
    usaQRIntegrado,
    usaTransferenciaIntegrada,
    type PedidoPoint,
    type PedidoQR,
  } from '../lib/cobroQR'
  import { esDeRafaga } from '../teclado/lectorDom'

  export type PasoCobro = 'selector' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | 'pin'

  const MARCAS_SUGERIDAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']

  /** Un tramo del cobro tal como se edita: todo texto, sin float. */
  interface TramoEd {
    id: number
    medio: MedioPago
    monto: string
    recibido: string
    cuentaId: number | null
    marca: string
    cuotas: string
    recargoPct: string
    lote: string
    cupon: string
    ultimos4: string
    forzarManual: boolean
    /** El cajero eligió la cuenta (o viene de «Pasar a Manual»): la aptitud no la pisa. */
    cuentaManual: boolean
  }

  type CampoTramo = 'monto' | 'recibido' | 'marca' | 'cuotas' | 'recargoPct' | 'lote' | 'cupon' | 'ultimos4'

  let {
    totalFinalCentavos,
    pagosParciales = [],
    cliente = null,
    fiadoEnabled = true,
    cuentas = [],
    facturar = false,
    cuitsFacturables = [],
    impresionModo = 'preguntar',
    impresionDefault = 'no_imprimir',
    enviando = false,
    errorExterno = null,
    codigoErrorExterno = null,
    teclas = {
      billete1000: 'F5',
      billete2000: 'F6',
      billete10000: 'F7',
      billete20000: 'F8',
      justo: 'J',
      confirmarImprimir: 'P',
    },
    qrIntegrado = false,
    pointIntegrado = false,
    manualQR = null,
    manualTransferencia = null,
    manualPoint = null,
    onPedirQR,
    onPedirTransferencia,
    onPedirPoint,
    onPasoChange,
    onCampoTextoChange,
    onConfirmarCobro,
    onCancelar,
    onLimpiarError,
    cargarAptitud,
  }: {
    totalFinalCentavos: number
    /** Tramos ya aprobados de esta venta: el modal cobra solo el restante (RF-06). */
    pagosParciales?: PagoParcialCobro[]
    cliente?: ClienteVentaEnTicket | null
    fiadoEnabled?: boolean
    cuentas?: CuentaCobro[]
    /** Ticket marcado como Factura (tecla C, T-PC3-04) y CUIT listos para facturar. */
    facturar?: boolean
    cuitsFacturables?: CuitFacturable[]
    impresionModo?: ImpresionModo
    impresionDefault?: ImpresionDefault
    enviando?: boolean
    errorExterno?: string | null
    /** Código del error del backend (falta_receptor, rubro_no_habilitado_c…): el modal reacciona al código, no al texto. */
    codigoErrorExterno?: string | null
    teclas?: {
      billete1000: string
      billete2000: string
      billete10000: string
      billete20000: string
      justo: string
      confirmarImprimir: string
    }
    /** Flag mp_integracion_enabled (T-PC2-03). */
    qrIntegrado?: boolean
    /** Flag mp_integracion_enabled + mp_point en terminales (T-PC2-06). */
    pointIntegrado?: boolean
    /** Viene de «Pasar a Manual»: QR a mano en esa cuenta, con el aviso (RF-77). */
    manualQR?: { cuentaCobroId: number; aviso: string } | null
    /** Pide la orden QR; devuelve el mensaje de error o null. */
    onPedirQR?: (p: PedidoQR) => Promise<string | null>
    /** Viene de «Pasar a Manual» en una transferencia: Manual en esa cuenta, con el aviso (RN-03). */
    manualTransferencia?: { cuentaCobroId: number; aviso: string; conCandidatas?: boolean } | null
    /** Abre la espera de la transferencia; devuelve el mensaje de error o null. */
    onPedirTransferencia?: (p: PedidoQR) => Promise<string | null>
    /** Viene de «Pasar a Manual» en Point: tarjeta manual en esa cuenta, con el aviso (RN-14). */
    manualPoint?: { cuentaCobroId: number; aviso: string } | null
    /** Inicia el cobro en terminal Point; devuelve el mensaje de error o null. */
    onPedirPoint?: (p: PedidoPoint) => Promise<string | null>
    onPasoChange?: (paso: PasoCobro) => void
    onCampoTextoChange?: (enTexto: boolean) => void
    onConfirmarCobro: (pedido: PedidoCobrar) => Promise<boolean>
    onCancelar: () => void
    onLimpiarError?: () => void
    /** Pide la aptitud de las cuentas y el tope al abrir (T-PC3-05); null si no se pudo (offline). */
    cargarAptitud?: () => Promise<AptitudCobro | null>
  } = $props()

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

  let cuitFacturaElegido = $state('')
  const pedirCuitFactura = $derived(
    necesitaCuitFactura({
      facturar,
      efectivoCentavos: tramoEfectivo === null ? 0 : (montoDe(tramoEfectivo) ?? 0),
      fiadoCentavos: tramoFiado === null ? 0 : (montoDe(tramoFiado) ?? 0),
      cuitsAptos: cuitsFacturables.length,
    }),
  )


  // T-PC3-04: al aparecer el selector de CUIT, el foco va ahí (teclado y lector).
  $effect(() => {
    // Un tick más tarde que el foco del tramo recién elegido, para que no lo pise.
    if (pedirCuitFactura) void tick().then(() => enfocar('[data-testid="selector-cuit-factura"]'))
  })

  // T-PC3-05: aptitud de cuentas, tope y receptor (lógica en lib/cobro.ts).
  let aptitud = $state<AptitudCobro | null>(null)
  let cuentasConfirmadas = $state<number[]>([])
  let receptorAbierto = $state(false)
  let docTipo = $state<80 | 86 | 96>(96)
  let docNro = $state('')
  let condicionIva = $state('5')
  let receptorForzado = $state(false)

  const digitales = $derived(tramos.filter((t) => t.medio === 'TRANSFERENCIA' || t.medio === 'QR' || t.medio === 'TARJETA'))

  // CUIT de la factura C (efectivo/fiado): el elegido o el único apto (RN-16).
  let cuitsCConfirmados = $state<string[]>([])
  const cuitC = $derived(cuitFacturaElegido !== '' ? cuitFacturaElegido : cuitsFacturables.length === 1 ? cuitsFacturables[0].cuit : '')

  // T-PC3-09: aviso de nivel del tope para los CUIT que van a facturar este cobro (informativo; no cambia de CUIT solo).
  const avisosTope = $derived.by((): Array<{ cuit: string; nivel: NivelTope; texto: string }> => {
    if (aptitud === null) return []
    const cuits: string[] = []
    for (const t of digitales) {
      const c = aptitud.cuentas.find((a) => a.id === t.cuentaId)?.cuit
      if (c !== undefined && !cuits.includes(c)) cuits.push(c)
    }
    if (facturar && cuitC !== '' && !cuits.includes(cuitC)) cuits.push(cuitC)
    const lista: Array<{ cuit: string; nivel: NivelTope; texto: string }> = []
    for (const cuit of cuits) {
      const n = aptitud.topesMonotributo.find((x) => x.cuit === cuit)
      const texto = n === undefined ? null : avisoNivelCuit(cuit, n.nivel, n.porcentajePB, cuitsFacturables.find((f) => f.cuit === cuit)?.razonSocial)
      if (n !== undefined && texto !== null) lista.push({ cuit, nivel: n.nivel, texto })
    }
    return lista
  })

  /**
   * Primer aviso de rubro sin confirmar: el de un tramo digital (cuenta no apta, RF-54, CP-28) o, si el backend dijo
   * `rubro_no_habilitado_c`, el de la C (CUIT sin el rubro, RN-16). `tramoId` null = es el aviso de la C.
   */
  const avisoPendiente = $derived.by((): { tramoId: number | null; cuentaId: number | null; texto: string } | null => {
    if (aptitud !== null) {
      for (const t of digitales) {
        if (t.cuentaId === null || cuentasConfirmadas.includes(t.cuentaId)) continue
        const ap = aptitud.cuentas.find((a) => a.id === t.cuentaId)
        if (ap === undefined || ap.apta) continue
        const texto = avisoRubro(ap.faltantes, aptitud.rubros)
        if (texto !== null) return { tramoId: t.id, cuentaId: t.cuentaId, texto }
      }
    }
    if (codigoErrorExterno === CODIGO_RUBRO_C && facturar && cuitC !== '' && !cuitsCConfirmados.includes(cuitC)) {
      return { tramoId: null, cuentaId: null, texto: avisoRubroC(cuitC) }
    }
    return null
  })

  /** Cuentas de los tramos digitales confirmadas con «Cobrar igual» (solo las que no eran aptas). */
  const rubrosConfirmados = $derived.by(() => {
    const ids: number[] = []
    for (const t of digitales) {
      if (t.cuentaId === null || ids.includes(t.cuentaId)) continue
      if (cuentasConfirmadas.includes(t.cuentaId) && aptitud?.cuentas.find((a) => a.id === t.cuentaId)?.apta === false) ids.push(t.cuentaId)
    }
    return ids
  })
  const rubrosConfirmadosC = $derived(facturar && cuitC !== '' && cuitsCConfirmados.includes(cuitC) ? [cuitC] : [])

  // RN-09: el monto del comprobante (con recargo) o la parte C (efectivo + fiado) contra el tope, en centavos.
  const montoComprobante = $derived.by(() => {
    let mayor = 0
    for (const t of digitales) {
      const monto = (montoDe(t) ?? 0) + (t.medio === 'TARJETA' ? (recargoDe(t) ?? 0) : 0)
      if (monto > mayor) mayor = monto
    }
    if (facturar) {
      const c = (tramoEfectivo === null ? 0 : (montoDe(tramoEfectivo) ?? 0)) + (tramoFiado === null ? 0 : (montoDe(tramoFiado) ?? 0))
      if (c > mayor) mayor = c
    }
    return mayor
  })
  const receptorObligatorio = $derived(
    receptorForzado || (aptitud !== null && exigeReceptor(montoComprobante, aptitud.topeCentavos)),
  )
  const hayComprobante = $derived(digitales.length > 0 || facturar)
  // Si el backend dijo `falta_receptor` el bloque se muestra aunque la aptitud no haya cargado (offline) o vaya vieja (F5).
  const receptorVisible = $derived(
    receptorForzado ||
      (aptitud !== null && aptitud.receptorFijado === null && hayComprobante && (receptorObligatorio || receptorAbierto)),
  )
  const resultadoDoc = $derived(validarDocumento(docTipo, docNro))
  const receptorBloquea = $derived(
    receptorVisible && !resultadoDoc.valido && (receptorObligatorio || docNro.trim() !== ''),
  )
  const receptorAEnviar = $derived.by((): ReceptorCobro | undefined => {
    if (!receptorVisible || !resultadoDoc.valido) return undefined
    return { docTipo: resultadoDoc.docTipo, docNro: resultadoDoc.docNro, condicionIva: Number(condicionIva) }
  })
  const faltaAlgoFiscal = $derived(avisoPendiente !== null || receptorBloquea)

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

  function cobrarIgual(): void {
    const a = avisoPendiente
    if (a === null) return
    if (a.cuentaId !== null) cuentasConfirmadas = [...cuentasConfirmadas, a.cuentaId]
    else if (cuitC !== '') cuitsCConfirmados = [...cuitsCConfirmados, cuitC]
    errorLocal = null
    onLimpiarError?.()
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

  function montoDe(t: TramoEd): number | null {
    if (!enMixto) return aCobrarCentavos
    return parsearCentavos(t.monto)
  }

  function recibidoDe(t: TramoEd): number | null {
    return t.recibido.trim() === '' ? null : parsearCentavos(t.recibido)
  }

  /** Mensaje para un «efectivo recibido» que no se pudo leer (vacío o con formato que no se entiende). */
  function mensajeRecibidoInvalido(texto: string): string {
    return texto.trim() === ''
      ? 'Ingresá el efectivo recibido.'
      : 'No entendí el importe. Escribilo sin puntos: 13000 o 13000,50.'
  }

  function pbDe(t: TramoEd): number | null {
    const limpio = t.recargoPct.trim()
    if (limpio === '') return 0
    return parsearPuntosBasicosNoNegativo(limpio)
  }

  function recargoDe(t: TramoEd): number | null {
    const base = montoDe(t)
    const pb = pbDe(t)
    if (base === null || base <= 0 || pb === null) return null
    try {
      return calcularRecargoCuotas(base, pb)
    } catch {
      return null
    }
  }

  function vueltoTextoDe(t: TramoEd): string {
    const rec = recibidoDe(t)
    if (t.recibido.trim() === '' || rec === null) return '—'
    const objetivo = montoDe(t)
    if (objetivo === null || objetivo <= 0) return '—'
    const res = calcularVueltoEfectivo(objetivo, rec)
    if (!res.cubre) return 'Falta efectivo'
    return formatearPantalla(res.vueltoCentavos)
  }

  /** Va por Mercado Pago (sin «Pasar a Manual» previo ni «Confirmar a mano»). */
  function esIntegrado(t: TramoEd): boolean {
    const c = cuentaDe(t)
    if (c === null) return false
    if (t.medio === 'QR') return manualQR === null && usaQRIntegrado(qrIntegrado, c)
    if (t.medio === 'TRANSFERENCIA') return manualTransferencia === null && usaTransferenciaIntegrada(qrIntegrado, c)
    if (t.medio === 'TARJETA') {
      return manualPoint === null && !t.forzarManual && usaPointIntegrado(qrIntegrado, pointIntegrado, c)
    }
    return false
  }

  const hayTarjeta = $derived(tramos.some((t) => t.medio === 'TARJETA'))

  // Recargo de cuotas de todos los tramos de tarjeta; null si alguno no es válido.
  const recargoTotalPreview = $derived.by(() => {
    let suma = 0
    for (const t of tramos) {
      if (t.medio !== 'TARJETA') continue
      const r = recargoDe(t)
      if (r === null) return null
      suma += r
    }
    return suma
  })

  const totalACobrarPreview = $derived(aCobrarCentavos + (recargoTotalPreview ?? 0))

  const superaLimite = $derived.by(() => {
    if (tramoFiado === null || cliente === null) return false
    const monto = montoDe(tramoFiado)
    if (monto === null || monto <= 0) return false
    return superaLimiteFiado(cliente, monto)
  })

  const vistaTramos = $derived(tramos.map((t) => ({ medio: t.medio, cuentaCobroId: t.cuentaId, integrado: esIntegrado(t) })))
  const indiceIntegrado = $derived(primerTramoIntegrado(vistaTramos, (v) => v.integrado))
  const medioIntegrado = $derived(indiceIntegrado === -1 ? null : tramos[indiceIntegrado].medio)
  const mostrarAMano = $derived(mostrarConfirmarAMano(vistaTramos, (v) => v.integrado))

  const mediosDisponiblesParaSumar = $derived.by(() => {
    const lista: MedioPago[] = []
    for (const m of ['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'] as const) {
      if (!puedeSumarMedio(m, tramos, pagosParciales)) continue
      if (m === 'TRANSFERENCIA' && cuentasTransferencia.length === 0) continue
      if (m === 'QR' && cuentasQr.length === 0) continue
      if (m === 'TARJETA' && cuentasTarjeta.length === 0) continue
      lista.push(m)
    }
    return lista
  })

  const imprimePorDefecto = $derived(resolverImpresion(impresionModo, impresionDefault, null))
  const errorVisible = $derived(errorLocal ?? errorExterno)

  function pasoDeMedio(m: MedioPago): PasoCobro {
    if (m === 'EFECTIVO') return 'efectivo'
    if (m === 'TRANSFERENCIA') return 'transferencia'
    if (m === 'QR') return 'qr'
    if (m === 'TARJETA') return 'tarjeta'
    return 'fiado'
  }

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

  function nuevoTramo(medio: MedioPago, cuentaId: number | null = null): TramoEd {
    return {
      id: proximoId++,
      medio,
      monto: '',
      recibido: '',
      cuentaId,
      marca: '',
      cuotas: '1',
      recargoPct: '0',
      lote: '',
      cupon: '',
      ultimos4: '',
      forzarManual: false,
      cuentaManual: false,
    }
  }

  /** Cuenta por defecto: la única que queda sin usar o, si hay varias, la integrada. */
  function cuentaInicial(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): number | null {
    const usadas = new Set(tramos.filter((t) => t.medio === medio).map((t) => t.cuentaId))
    const libres = cuentasDe(medio).filter((c) => !usadas.has(c.id))
    if (aptitud !== null) {
      // RF-54, CP-28: solo se preselecciona una cuenta cuyo CUIT tenga los rubros del ticket.
      // T-PC3-09: el CUIT sugerido (más margen de tope) primero; nunca cambia de CUIT solo.
      const ofrecidas = libres.map((c) => ({
        id: c.id,
        integrada: medio === 'QR' ? usaQRIntegrado(qrIntegrado, c) : medio === 'TARJETA' ? usaPointIntegrado(qrIntegrado, pointIntegrado, c) : false,
      }))
      return preseleccionarCuenta(ofrecidas, aptitud.cuentas, aptitud.cuitSugerido, null)
    }
    if (libres.length === 1) return libres[0].id
    const integrada = libres.find((c) =>
      medio === 'QR'
        ? usaQRIntegrado(qrIntegrado, c)
        : medio === 'TARJETA'
          ? usaPointIntegrado(qrIntegrado, pointIntegrado, c)
          : false,
    )
    return integrada?.id ?? null
  }

  // T-PC3-05: aptitud de cuentas, tope y receptor (lógica en lib/cobro.ts).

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
    if (manualQR !== null) {
      elegirQr()
      if (tramos[0]) { tramos[0].cuentaId = manualQR.cuentaCobroId; tramos[0].cuentaManual = true }
    } else if (manualTransferencia !== null) {
      elegirTransferencia()
      if (tramos[0]) { tramos[0].cuentaId = manualTransferencia.cuentaCobroId; tramos[0].cuentaManual = true }
    } else if (manualPoint !== null) {
      elegirTarjeta()
      if (tramos[0]) { tramos[0].cuentaId = manualPoint.cuentaCobroId; tramos[0].cuentaManual = true }
    }
    return () => {
      onCampoTextoChange?.(false)
    }
  })

  interface EstadoEdicion {
    tramos: TramoEd[]
    textoPin: string
    errorLocal: string | null
  }

  type ClaveCampo = 'textoPin' | { id: number; campo: CampoTramo }

  let enRafaga = false
  let candidatoPrevio: EstadoEdicion | null = null
  let previoALaRafaga: EstadoEdicion | null = null

  function capturarEstado(): EstadoEdicion {
    return { tramos: tramos.map((t) => ({ ...t })), textoPin, errorLocal }
  }

  function restaurarEstado(s: EstadoEdicion): void {
    tramos = s.tramos.map((t) => ({ ...t }))
    textoPin = s.textoPin
    errorLocal = s.errorLocal
  }

  function valorPrevio(s: EstadoEdicion, clave: ClaveCampo): string | null {
    if (clave === 'textoPin') return s.textoPin
    return s.tramos.find((t) => t.id === clave.id)?.[clave.campo] ?? null
  }

  function intentarRestaurarTrasRafaga(clave: ClaveCampo, valor: string, ev: Event): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted) return false
    if (valor !== valorPrevio(previoALaRafaga, clave)) return false
    restaurarEstado(previoALaRafaga)
    enRafaga = false
    previoALaRafaga = null
    candidatoPrevio = null
    return true
  }

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturarEstado()
      }
    } else if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturarEstado() : null
    }
  }

  function alTeclearRecibido(t: TramoEd, ev: KeyboardEvent): void {
    if (ev.key === 'Backspace' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      t.recibido = ''
      errorLocal = null
      onLimpiarError?.()
    }
  }

  function alEditarRecibido(t: TramoEd, ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga({ id: t.id, campo: 'recibido' }, valor, ev)) return
    t.recibido = valor
    errorLocal = null
    onLimpiarError?.()
  }

  function alEditarMontoMedio(t: TramoEd, ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga({ id: t.id, campo: 'monto' }, valor, ev)) return
    t.monto = valor
    errorLocal = null
    onLimpiarError?.()
    if (tramos.length === 2) {
      const otro = tramos.find((x) => x.id !== t.id)
      if (otro) {
        const m = parsearCentavos(valor)
        if (m !== null && m > 0 && m < aCobrarCentavos) {
          otro.monto = centavosAEntrada(aCobrarCentavos - m)
        } else {
          otro.monto = ''
        }
      }
    }
  }

  function alEditarPin(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('textoPin', valor, ev)) return
    textoPin = valor
    errorLocal = null
    onLimpiarError?.()
  }

  function alEditarCampoTexto(t: TramoEd, campo: CampoTramo, ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga({ id: t.id, campo }, valor, ev)) return
    t[campo] = valor
    errorLocal = null
    onLimpiarError?.()
  }

  function alElegirCuenta(t: TramoEd, ev: Event): void {
    const v = (ev.currentTarget as HTMLSelectElement).value
    t.cuentaId = v === '' ? null : Number(v)
    t.cuentaManual = true
    t.forzarManual = false
    errorLocal = null
    onLimpiarError?.()
  }

  function arrancarCon(medio: MedioPago, cuentaId: number | null = null): void {
    tramos = [nuevoTramo(medio, cuentaId)]
    textoPin = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(pasoDeMedio(medio))
  }

  export function elegirEfectivo(): void {
    if (enviando || paso !== 'selector') return
    arrancarCon('EFECTIVO')
    enfocar('[data-campo="recibido"]')
  }

  export function elegirTransferencia(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasTransferencia.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para transferencia.'
      return
    }
    tramos = []
    arrancarCon('TRANSFERENCIA', cuentaInicial('TRANSFERENCIA'))
    enfocar('[data-campo="cuenta"]')
  }

  export function elegirQr(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasQr.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para QR.'
      return
    }
    tramos = []
    arrancarCon('QR', cuentaInicial('QR'))
    enfocar('[data-campo="cuenta"]')
  }

  export function elegirTarjeta(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasTarjeta.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para tarjeta.'
      return
    }
    tramos = []
    arrancarCon('TARJETA', cuentaInicial('TARJETA'))
    enfocar(esIntegrado(tramos[0]) ? '[data-campo="cuotas"]' : '[data-campo="marca"]')
  }

  export function elegirFiado(): void {
    if (enviando || paso !== 'selector') return
    if (!fiadoEnabled) {
      audio.error()
      errorLocal = 'El pago fiado no está habilitado.'
      return
    }
    if (cliente === null) {
      audio.error()
      errorLocal = 'Asigná un cliente (W) antes de cobrar con fiado.'
      return
    }
    arrancarCon('FIADO')
    void tick().then(() => dialogoEl?.focus())
  }

  function sumarMedio(m: MedioPago): void {
    if (enviando || !puedeSumarMedio(m, tramos, pagosParciales)) return
    if (m === 'FIADO') {
      if (!fiadoEnabled) {
        audio.error()
        errorLocal = 'El pago fiado no está habilitado.'
        return
      }
      if (cliente === null) {
        audio.error()
        errorLocal = 'Asigná un cliente (W) antes de combinar con fiado.'
        return
      }
    }
    if ((m === 'TRANSFERENCIA' || m === 'QR' || m === 'TARJETA') && cuentasDe(m).length === 0) {
      audio.error()
      errorLocal = `No hay cuentas habilitadas para ${m === 'TRANSFERENCIA' ? 'transferencia' : m === 'QR' ? 'QR' : 'tarjeta'}.`
      return
    }
    const nuevo = nuevoTramo(m, m === 'EFECTIVO' || m === 'FIADO' ? null : cuentaInicial(m))
    tramos = [...tramos, nuevo]
    errorLocal = null
    onLimpiarError?.()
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
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(pasoDeMedio(tramos[tramos.length - 1].medio))
  }

  export function aplicarBillete(accion: AccionBillete): void {
    if (enviando || paso === 'selector' || paso === 'pin' || tramoEfectivo === null) return
    const objetivo = montoDe(tramoEfectivo)
    const totalEf = objetivo !== null && objetivo > 0 ? objetivo : 0
    if (accion === 'justo' && totalEf <= 0) {
      audio.error()
      errorLocal = 'Ingresá primero el monto en efectivo.'
      return
    }
    const actual = recibidoDe(tramoEfectivo) ?? 0
    const nuevo = aplicarBilleteRapido(actual, accion, totalEf)
    tramoEfectivo.recibido = nuevo === 0 ? '' : centavosAEntrada(nuevo)
    errorLocal = null
    onLimpiarError?.()
  }

  export function mostrarAviso(mensaje: string): void {
    audio.error()
    errorLocal = mensaje
  }

  function aPedidoPago(t: TramoCobroInput): TramoCobroPedido {
    if (t.medio === 'EFECTIVO') {
      return { medio: 'EFECTIVO', montoCentavos: t.montoCentavos, efectivoRecibidoCentavos: t.efectivoRecibidoCentavos }
    }
    if (t.medio === 'FIADO') {
      return { medio: 'FIADO', montoCentavos: t.montoCentavos }
    }
    if (t.medio === 'TRANSFERENCIA' || t.medio === 'QR') {
      return { medio: t.medio, montoCentavos: t.montoCentavos, cuentaCobroId: t.cuentaCobroId }
    }
    return {
      medio: 'TARJETA',
      montoCentavos: t.montoCentavos,
      cuentaCobroId: t.cuentaCobroId,
      marcaTarjeta: t.marcaTarjeta,
      ultimos4: t.ultimos4 ?? null,
      cuotas: t.cuotas,
      recargoPb: t.recargoPb ?? 0,
      lote: t.lote,
      cupon: t.cupon,
    }
  }

  async function enviarCobro(lista: TramoCobroInput[], imprimir: boolean, pin?: string): Promise<void> {
    const pedido: PedidoCobrar = {
      pagos: lista.map(aPedidoPago),
      imprimir,
    }
    if (pin !== undefined) pedido.pin = pin
    if (receptorAEnviar !== undefined) pedido.receptor = receptorAEnviar
    if (rubrosConfirmados.length > 0) pedido.rubrosConfirmados = rubrosConfirmados
    if (rubrosConfirmadosC.length > 0) pedido.rubrosConfirmadosC = rubrosConfirmadosC
    if (pedirCuitFactura) {
      if (cuitFacturaElegido === '') {
        falla('Elegí con qué CUIT se factura.', '[data-testid="selector-cuit-factura"]')
        return
      }
      pedido.cuitFactura = cuitFacturaElegido
    }
    const ok = await onConfirmarCobro(pedido)
    if (!ok && paso === 'pin') {
      textoPin = ''
      void tick().then(() => campoPin?.focus())
    }
  }

  function camposFiscales(): { receptor?: ReceptorCobro; rubrosConfirmados?: number[] } {
    return {
      ...(receptorAEnviar === undefined ? {} : { receptor: receptorAEnviar }),
      ...(rubrosConfirmados.length > 0 ? { rubrosConfirmados } : {}),
    }
  }

  function parsearCuotas(raw: string): number | null {
    const limpio = raw.trim()
    if (!/^[0-9]+$/.test(limpio)) return null
    const n = Number(limpio)
    if (!Number.isSafeInteger(n) || n < 1 || n > 999) return null
    return n
  }

  function falla(mensaje: string, selector?: string): false {
    audio.error()
    errorLocal = mensaje
    if (selector) enfocar(selector)
    return false
  }

  /** Pide por Mercado Pago el tramo integrado; los demás se cobran después (uno por vez). */
  async function pedirIntegrado(t: TramoEd, forzarImprimir: boolean): Promise<void> {
    const base = `[data-tramo="${t.id}"] `
    let suma = 0
    for (const x of tramos) {
      const m = montoDe(x)
      if (m === null || m <= 0) {
        falla('Ingresá un monto válido en cada pago.', `${base}[data-campo="monto"]`)
        return
      }
      if (x.medio !== 'EFECTIVO' && x.medio !== 'FIADO' && x.cuentaId === null) {
        falla('Elegí una cuenta de cobro en cada pago.', `[data-tramo="${x.id}"] [data-campo="cuenta"]`)
        return
      }
      suma += m
    }
    if (suma !== aCobrarCentavos) {
      falla(`Los pagos tienen que sumar ${formatearPantalla(aCobrarCentavos)}.`)
      return
    }
    const monto = montoDe(t) ?? 0
    const cuentaCobroId = t.cuentaId as number
    const imprimir = forzarImprimir ? true : null
    errorLocal = null
    onLimpiarError?.()
    let mensaje: string | null | undefined
    if (t.medio === 'QR') {
      mensaje = await onPedirQR?.({ cuentaCobroId, montoCentavos: monto, imprimir, ...camposFiscales() })
    } else if (t.medio === 'TRANSFERENCIA') {
      mensaje = await onPedirTransferencia?.({ cuentaCobroId, montoCentavos: monto, imprimir, ...camposFiscales() })
    } else {
      const cuotas = parsearCuotas(t.cuotas)
      if (cuotas === null) {
        falla('Indicá la cantidad de cuotas (1 o más).', `${base}[data-campo="cuotas"]`)
        return
      }
      const pb = pbDe(t)
      if (pb === null) {
        falla('Ingresá un porcentaje de recargo válido (0 o más).')
        return
      }
      if (recargoDe(t) === null) {
        falla('El total con recargo de tarjeta supera el tope permitido.')
        return
      }
      mensaje = await onPedirPoint?.({ cuentaCobroId, montoCentavos: monto, cuotas, recargoPb: pb, imprimir, ...camposFiscales() })
    }
    if (mensaje) mostrarAviso(mensaje)
  }

  /** Arma y valida un tramo a mano; devuelve null (con el error en pantalla) si no sirve. */
  function armarTramo(t: TramoEd): TramoCobroInput | null {
    const base = `[data-tramo="${t.id}"] `
    const monto = montoDe(t)
    if (t.medio === 'EFECTIVO') {
      if (monto === null || monto <= 0) return falla('Ingresá un monto en efectivo válido.') || null
      const rec = recibidoDe(t)
      if (rec === null) {
        return falla(mensajeRecibidoInvalido(t.recibido), `${base}[data-campo="recibido"]`) || null
      }
      if (rec < monto) {
        return falla('El efectivo recibido tiene que cubrir el monto en efectivo.', `${base}[data-campo="recibido"]`) || null
      }
      return { medio: 'EFECTIVO', montoCentavos: monto, efectivoRecibidoCentavos: rec }
    }
    if (t.medio === 'FIADO') {
      if (monto === null || monto <= 0) return falla('Ingresá un monto fiado válido.') || null
      return { medio: 'FIADO', montoCentavos: monto }
    }
    if (t.medio === 'TRANSFERENCIA' || t.medio === 'QR') {
      const nombre = t.medio === 'QR' ? 'QR' : 'transferencia'
      if (monto === null || monto <= 0) return falla(`Ingresá un monto de ${nombre} válido.`) || null
      if (t.cuentaId === null) {
        return falla(`Elegí una cuenta de cobro para ${nombre}.`, `${base}[data-campo="cuenta"]`) || null
      }
      return { medio: t.medio, montoCentavos: monto, cuentaCobroId: t.cuentaId }
    }
    if (monto === null || monto <= 0) return falla('Ingresá un monto de tarjeta válido.') || null
    if (t.cuentaId === null) {
      return falla('Elegí una cuenta de cobro para tarjeta.', `${base}[data-campo="cuenta"]`) || null
    }
    const cuotas = parsearCuotas(t.cuotas)
    if (cuotas === null) return falla('Indicá la cantidad de cuotas (1 o más).') || null
    const pb = pbDe(t)
    if (pb === null) return falla('Ingresá un porcentaje de recargo válido (0 o más).') || null
    const u4 = t.ultimos4.trim()
    return {
      medio: 'TARJETA',
      montoCentavos: monto,
      cuentaCobroId: t.cuentaId,
      marcaTarjeta: t.marca,
      cuotas,
      recargoPb: pb,
      lote: t.lote,
      cupon: t.cupon,
      ultimos4: u4 === '' ? null : u4,
    }
  }

  export async function confirmar(forzarImprimir = false, aMano = false): Promise<void> {
    if (enviando) return
    if (paso === 'selector') {
      audio.error()
      errorLocal = 'Elegí un medio de pago (1 Efectivo, 2 Transf., 3 QR, 4 Tarjeta o 5 Fiado).'
      return
    }

    if (paso === 'pin') {
      const pinLimpio = textoPin.trim()
      if (pinLimpio === '') {
        audio.error()
        errorLocal = 'Ingresá el PIN del Dueño.'
        void tick().then(() => campoPin?.focus())
        return
      }
      errorLocal = null
      onLimpiarError?.()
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
      falla('Elegí otra cuenta o tocá «Cobrar igual».', '[data-testid="aviso-rubro"] button')
      return
    }
    if (receptorBloquea) {
      const msg = docNro.trim() === '' ? 'Pedí DNI, CUIT o CUIL del cliente.' : 'Revisá el documento del cliente.'
      falla(msg, '[data-testid="bloque-receptor"] input')
      return
    }

    // «Confirmar a mano» con Point: primero se piden los datos de la tarjeta.
    if (aMano) {
      const porPoint = tramos.filter((t) => t.medio === 'TARJETA' && esIntegrado(t))
      if (porPoint.length > 0) {
        for (const t of porPoint) t.forzarManual = true
        errorLocal = null
        onLimpiarError?.()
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
      const armado = armarTramo(t)
      if (armado === null) return
      lista.push(armado)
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
      audio.error()
      errorLocal = validacion.errorMensaje
      return
    }

    const imprimirFinal = resolverImpresion(impresionModo, impresionDefault, forzarImprimir ? true : null)
    errorLocal = null
    onLimpiarError?.()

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

  function volverASelector(): void {
    if (enviando) return
    tramos = []
    textoPin = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('selector')
    void tick().then(() => dialogoEl?.focus())
  }

  function volverDePin(): void {
    if (enviando) return
    textoPin = ''
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(pasoDeMedio(tramos[0]?.medio ?? 'EFECTIVO'))
  }

  function etiquetaSumar(m: MedioPago): string {
    if (m === 'EFECTIVO') return 'Combinar con Efectivo'
    if (m === 'FIADO') return 'Combinar con Fiado'
    if (m === 'TRANSFERENCIA') return '+ Transferencia'
    if (m === 'QR') return '+ QR'
    return '+ Tarjeta'
  }

  function testidSumar(m: MedioPago): string {
    if (m === 'EFECTIVO') return 'sumar-medio-efectivo'
    if (m === 'TRANSFERENCIA') return 'sumar-medio-transferencia'
    if (m === 'QR') return 'sumar-medio-qr'
    if (m === 'TARJETA') return 'sumar-medio-tarjeta'
    return 'sumar-medio-fiado'
  }

  function etiquetaPrincipal(): string {
    if (medioIntegrado === 'QR') return 'Cobrar con QR'
    if (medioIntegrado === 'TRANSFERENCIA') return 'Esperar transferencia'
    if (medioIntegrado === 'TARJETA') return 'Cobrar con Point'
    return 'Confirmar'
  }
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogoEl}
    class="flex max-h-[94vh] w-full max-w-2xl flex-col rounded-xl bg-white p-6 shadow-xl outline-none"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-modal-cobro"
    tabindex="-1"
    onkeydown={alTeclearModal}
    onfocusin={actualizarFocoTexto}
    onfocusout={() => queueMicrotask(actualizarFocoTexto)}
  >
    <div class="flex flex-wrap items-baseline justify-between gap-2 border-b border-slate-200 pb-3">
      <h2 id="titulo-modal-cobro" class="text-2xl font-bold text-slate-900">Cobrar venta</h2>
      <div class="text-right">
        <p class="text-2xl font-extrabold text-slate-900" data-testid="cobro-total">{formatearPantalla(totalFinalCentavos)}</p>
        {#if hayTarjeta && recargoTotalPreview !== null && recargoTotalPreview > 0}
          <p class="text-sm font-semibold text-indigo-700" data-testid="cobro-total-con-recargo">
            Total a cobrar: {formatearPantalla(totalACobrarPreview)}
          </p>
        {/if}
      </div>
    </div>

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
      <div class="mt-4 space-y-3" data-testid="cobro-selector">
        <p class="text-base text-slate-600">Elegí el medio de pago:</p>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <button
            type="button"
            data-testid="medio-efectivo"
            tabindex="-1"
            disabled={enviando}
            onclick={elegirEfectivo}
            class="flex items-center justify-between rounded-lg border-2 border-slate-900 bg-slate-900 px-4 py-3 text-left text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
          >
            <span>1 · Efectivo</span>
            <span class="rounded bg-slate-700 px-2 py-0.5 text-sm font-mono">1</span>
          </button>

          <button
            type="button"
            data-testid="medio-transferencia"
            tabindex="-1"
            disabled={cuentasTransferencia.length === 0 || enviando}
            onclick={elegirTransferencia}
            class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {cuentasTransferencia.length > 0
              ? 'border-sky-700 bg-sky-50 text-sky-950 hover:bg-sky-100'
              : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
          >
            <span>2 · Transferencia</span>
            {#if cuentasTransferencia.length > 0}
              <span class="rounded bg-sky-200 px-2 py-0.5 text-sm font-mono text-sky-900">2</span>
            {:else}
              <span class="text-xs">Sin cuenta</span>
            {/if}
          </button>

          <button
            type="button"
            data-testid="medio-qr"
            tabindex="-1"
            disabled={cuentasQr.length === 0 || enviando}
            onclick={elegirQr}
            class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {cuentasQr.length > 0
              ? 'border-emerald-700 bg-emerald-50 text-emerald-950 hover:bg-emerald-100'
              : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
          >
            <span>3 · QR</span>
            {#if cuentasQr.length > 0}
              <span class="rounded bg-emerald-200 px-2 py-0.5 text-sm font-mono text-emerald-900">3</span>
            {:else}
              <span class="text-xs">Sin cuenta</span>
            {/if}
          </button>

          <button
            type="button"
            data-testid="medio-tarjeta"
            tabindex="-1"
            disabled={cuentasTarjeta.length === 0 || enviando}
            onclick={elegirTarjeta}
            class="flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {cuentasTarjeta.length > 0
              ? 'border-indigo-700 bg-indigo-50 text-indigo-950 hover:bg-indigo-100'
              : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-60"
          >
            <span>4 · Tarjeta</span>
            {#if cuentasTarjeta.length > 0}
              <span class="rounded bg-indigo-200 px-2 py-0.5 text-sm font-mono text-indigo-900">4</span>
            {:else}
              <span class="text-xs">Sin cuenta</span>
            {/if}
          </button>

          <button
            type="button"
            data-testid="medio-fiado"
            tabindex="-1"
            disabled={!fiadoEnabled || enviando}
            onclick={elegirFiado}
            class="sm:col-span-2 flex items-center justify-between rounded-lg border-2 px-4 py-3 text-left text-lg font-semibold {fiadoEnabled
              ? 'border-amber-600 bg-amber-50 text-amber-950 hover:bg-amber-100'
              : 'border-slate-200 bg-slate-100 text-slate-400'} disabled:opacity-50"
          >
            <span>
              5 · Fiado
              {#if !fiadoEnabled}
                <span class="ml-2 text-sm font-normal">(Deshabilitado)</span>
              {:else if cliente}
                <span class="ml-2 text-sm font-normal text-amber-800">— {cliente.nombre}</span>
              {:else}
                <span class="ml-2 text-sm font-normal text-slate-500">(Sin cliente asignado)</span>
              {/if}
            </span>
            <span class="rounded bg-amber-200/70 px-2 py-0.5 text-sm font-mono text-amber-900">5</span>
          </button>
        </div>
      </div>

      <div class="mt-6 flex justify-end">
        <button
          type="button"
          class="rounded-lg px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={onCancelar}
        >
          Cancelar (Esc)
        </button>
      </div>
    {:else if paso === 'pin'}
      <div class="mt-4 space-y-4" data-testid="cobro-pin">
        <div class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900">
          <p class="font-semibold">Autorización requerida</p>
          <p class="text-sm">
            El fiado supera el límite de {cliente?.nombre ?? 'este cliente'}. Ingresá el PIN del Dueño para confirmar.
          </p>
        </div>

        <div>
          <label class="block text-base font-medium text-slate-700" for="cobro-pin-input">PIN del Dueño</label>
          <input
            id="cobro-pin-input"
            bind:this={campoPin}
            value={textoPin}
            oninput={alEditarPin}
            class="mt-1 w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-widest"
            type="password"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
          />
        </div>
      </div>

      <div class="mt-6 flex justify-between gap-3">
        <button
          type="button"
          class="rounded-lg border border-slate-300 px-4 py-2.5 text-base font-medium text-slate-700 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={volverDePin}
        >
          Volver
        </button>
        <div class="flex gap-3">
          <button
            type="button"
            class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={onCancelar}
          >
            Cancelar (Esc)
          </button>
          <button
            type="button"
            class="rounded-lg bg-slate-900 px-4 py-2.5 text-lg font-semibold text-white disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={() => void confirmar(imprimirPendiente)}
          >
            {enviando ? 'Confirmando…' : 'Confirmar (Enter)'}
          </button>
        </div>
      </div>
    {:else}
      <div class="mt-4 min-h-0 flex-1 space-y-4 overflow-y-auto pr-1" data-testid="tramos-cobro">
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
            <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 space-y-3" data-testid="cobro-efectivo">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-slate-900">Efectivo</h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarTramo(t.id)}
                    class="inline-flex min-h-11 items-center px-4 text-base font-medium text-slate-500 underline hover:text-slate-900"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="cobro-monto-efectivo-{t.id}">Monto efectivo</label>
                  <input
                    id="cobro-monto-efectivo-{t.id}"
                    value={t.monto}
                    data-campo="monto"
                    oninput={(ev) => alEditarMontoMedio(t, ev)}
                    class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-slate-700" for="cobro-recibido-{t.id}">Efectivo recibido</label>
                <input
                  id="cobro-recibido-{t.id}"
                  value={t.recibido}
                  data-campo="recibido"
                  onkeydown={(ev) => alTeclearRecibido(t, ev)}
                  oninput={(ev) => alEditarRecibido(t, ev)}
                  class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-4 py-3 text-right text-3xl font-bold"
                  type="text"
                  inputmode="decimal"
                  autocomplete="off"
                  spellcheck="false"
                  placeholder="0"
                />
              </div>

              <div class="grid grid-cols-3 gap-2 sm:grid-cols-6">
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_1000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete1000} · $1.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_2000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete2000} · $2.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_10000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete10000} · $10.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('billete_20000')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold hover:bg-slate-100"
                >
                  {teclas.billete20000} · $20.000
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('justo')}
                  class="rounded-lg border border-emerald-400 bg-emerald-50 px-2 py-2 text-sm font-semibold text-emerald-900 hover:bg-emerald-100"
                >
                  {teclas.justo} · Justo
                </button>
                <button
                  type="button"
                  tabindex="-1"
                  disabled={enviando}
                  onclick={() => aplicarBillete('retroceso')}
                  class="rounded-lg border border-slate-300 bg-white px-2 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100"
                >
                  Borrar
                </button>
              </div>

              <div class="flex items-baseline justify-between rounded-lg border border-slate-200 bg-white px-4 py-3">
                <span class="text-base font-medium text-slate-700">Vuelto</span>
                <span class="text-2xl font-extrabold text-slate-900" data-testid="cobro-vuelto">{vueltoTextoDe(t)}</span>
              </div>
            </div>
          {:else if medio === 'TRANSFERENCIA'}
            <div class="rounded-xl border border-sky-200 bg-sky-50 p-4 space-y-3" data-testid="cobro-transferencia">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-sky-950">
                  {integ ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'}
                </h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarTramo(t.id)}
                    class="inline-flex min-h-11 items-center px-4 text-base font-medium text-sky-800 underline hover:text-sky-950"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-sky-900" for="cobro-monto-transferencia-{t.id}">
                    Monto transferencia
                  </label>
                  <input
                    id="cobro-monto-transferencia-{t.id}"
                    value={t.monto}
                    data-campo="monto"
                    oninput={(ev) => alEditarMontoMedio(t, ev)}
                    class="mt-1 w-full rounded-lg border border-sky-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              {#if manualTransferencia}
                <p class="rounded-lg bg-amber-100 px-3 py-2 font-medium text-amber-900" data-testid="aviso-transferencia-manual">
                  {manualTransferencia.aviso}
                </p>
                {#if manualTransferencia.conCandidatas}
                  <p class="rounded-lg bg-red-50 px-3 py-2 font-medium text-red-800" data-testid="aviso-transferencia-candidata">
                    Ya llegó una transferencia por este monto: si la cobrás a mano, revisá que no sea de otra venta.
                  </p>
                {/if}
              {/if}

              <div>
                <label class="block text-sm font-medium text-sky-900" for="cobro-cuenta-transferencia-{t.id}">
                  Cuenta de cobro
                </label>
                <select
                  id="cobro-cuenta-transferencia-{t.id}"
                  value={t.cuentaId === null ? '' : String(t.cuentaId)}
                  data-campo="cuenta"
                  onchange={(ev) => alElegirCuenta(t, ev)}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-sky-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasTransferencia as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.alias ? ` (${c.alias})` : ''}</option>
                  {/each}
                </select>
                {#if cuentaElegida?.alias || cuentaElegida?.cvu}
                  <p class="mt-1 text-xs text-sky-900">
                    {#if cuentaElegida.alias}Alias: {cuentaElegida.alias}{/if}
                    {#if cuentaElegida.alias && cuentaElegida.cvu} · {/if}
                    {#if cuentaElegida.cvu}CVU: {cuentaElegida.cvu}{/if}
                  </p>
                {/if}
              </div>
            </div>
          {:else if medio === 'QR'}
            <div class="rounded-xl border border-emerald-200 bg-emerald-50 p-4 space-y-3" data-testid="cobro-qr">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-emerald-950">{integ ? 'QR de Mercado Pago' : 'QR (Manual)'}</h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarTramo(t.id)}
                    class="inline-flex min-h-11 items-center px-4 text-base font-medium text-emerald-800 underline hover:text-emerald-950"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if manualQR}
                <p class="rounded-lg bg-amber-100 px-3 py-2 font-medium text-amber-900" data-testid="aviso-qr-manual">
                  {manualQR.aviso}
                </p>
              {/if}

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-emerald-900" for="cobro-monto-qr-{t.id}">Monto QR</label>
                  <input
                    id="cobro-monto-qr-{t.id}"
                    value={t.monto}
                    data-campo="monto"
                    oninput={(ev) => alEditarMontoMedio(t, ev)}
                    class="mt-1 w-full rounded-lg border border-emerald-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-emerald-900" for="cobro-cuenta-qr-{t.id}">Cuenta de cobro</label>
                <select
                  id="cobro-cuenta-qr-{t.id}"
                  value={t.cuentaId === null ? '' : String(t.cuentaId)}
                  data-campo="cuenta"
                  onchange={(ev) => alElegirCuenta(t, ev)}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-emerald-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasQr as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.alias ? ` (${c.alias})` : ''}</option>
                  {/each}
                </select>
                {#if cuentaElegida?.alias || cuentaElegida?.cvu}
                  <p class="mt-1 text-xs text-emerald-900">
                    {#if cuentaElegida.alias}Alias: {cuentaElegida.alias}{/if}
                    {#if cuentaElegida.alias && cuentaElegida.cvu} · {/if}
                    {#if cuentaElegida.cvu}CVU: {cuentaElegida.cvu}{/if}
                  </p>
                {/if}
              </div>
            </div>
          {:else if medio === 'TARJETA'}
            <div class="rounded-xl border border-indigo-200 bg-indigo-50 p-4 space-y-3" data-testid="cobro-tarjeta">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-indigo-950">
                  {integ ? 'Tarjeta con Mercado Pago Point' : 'Tarjeta (Manual)'}
                </h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarTramo(t.id)}
                    class="inline-flex min-h-11 items-center px-4 text-base font-medium text-indigo-800 underline hover:text-indigo-950"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if manualPoint}
                <p class="rounded-lg bg-amber-100 px-3 py-2 font-medium text-amber-900" data-testid="aviso-point-manual">
                  {manualPoint.aviso}
                </p>
              {/if}

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-monto-tarjeta-{t.id}">Monto tarjeta</label>
                  <input
                    id="cobro-monto-tarjeta-{t.id}"
                    value={t.monto}
                    data-campo="monto"
                    oninput={(ev) => alEditarMontoMedio(t, ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-indigo-900" for="cobro-cuenta-tarjeta-{t.id}">Cuenta de cobro</label>
                <select
                  id="cobro-cuenta-tarjeta-{t.id}"
                  value={t.cuentaId === null ? '' : String(t.cuentaId)}
                  data-campo="cuenta"
                  onchange={(ev) => alElegirCuenta(t, ev)}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasTarjeta as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.terminalId ? ` (${c.terminalId})` : ''}</option>
                  {/each}
                </select>
                {#if integ && cuentaElegida?.terminalId}
                  <p class="mt-1 text-xs text-indigo-900">Terminal Point: {cuentaElegida.terminalId}</p>
                {/if}
              </div>

              <div class="grid grid-cols-1 gap-3 {integ ? 'sm:grid-cols-2' : 'sm:grid-cols-3'}">
                {#if !integ}
                  <div class="sm:col-span-1">
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-marca-{t.id}">Marca</label>
                    <input
                      id="cobro-tarjeta-marca-{t.id}"
                      data-texto-libre="true"
                      list="marcas-tarjeta-sugeridas-{t.id}"
                      value={t.marca}
                      data-campo="marca"
                      oninput={(ev) => alEditarCampoTexto(t, 'marca', ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                      placeholder="Visa, Mastercard…"
                    />
                    <datalist id="marcas-tarjeta-sugeridas-{t.id}">
                      {#each MARCAS_SUGERIDAS as m (m)}
                        <option value={m}></option>
                      {/each}
                    </datalist>
                  </div>
                {/if}

                <div>
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-cuotas-{t.id}">Cuotas</label>
                  <input
                    id="cobro-tarjeta-cuotas-{t.id}"
                    value={t.cuotas}
                    data-campo="cuotas"
                    oninput={(ev) => alEditarCampoTexto(t, 'cuotas', ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-right text-base"
                    type="number"
                    min="1"
                    step="1"
                    autocomplete="off"
                  />
                </div>

                <div>
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-recargo-pct-{t.id}">Recargo (%)</label>
                  <input
                    id="cobro-tarjeta-recargo-pct-{t.id}"
                    value={t.recargoPct}
                    oninput={(ev) => alEditarCampoTexto(t, 'recargoPct', ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-right text-base"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              </div>

              {#if !integ}
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-lote-{t.id}">Lote</label>
                    <input
                      id="cobro-tarjeta-lote-{t.id}"
                      data-texto-libre="true"
                      value={t.lote}
                      oninput={(ev) => alEditarCampoTexto(t, 'lote', ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-cupon-{t.id}">Cupón</label>
                    <input
                      id="cobro-tarjeta-cupon-{t.id}"
                      data-texto-libre="true"
                      value={t.cupon}
                      oninput={(ev) => alEditarCampoTexto(t, 'cupon', ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-ultimos4-{t.id}">
                      Últimos 4 (opcional)
                    </label>
                    <input
                      id="cobro-tarjeta-ultimos4-{t.id}"
                      value={t.ultimos4}
                      oninput={(ev) => alEditarCampoTexto(t, 'ultimos4', ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-right text-base"
                      type="text"
                      inputmode="numeric"
                      maxlength="4"
                      autocomplete="off"
                      spellcheck="false"
                    />
                  </div>
                </div>
              {/if}

              <div class="grid grid-cols-2 gap-3 rounded-lg border border-indigo-200 bg-white px-4 py-2.5">
                <div>
                  <span class="block text-xs font-medium text-slate-600">Recargo cuotas</span>
                  <span class="text-lg font-bold text-indigo-900" data-testid="cobro-tarjeta-recargo">
                    {recargoT === null ? '—' : formatearPantalla(recargoT)}
                  </span>
                </div>
                <div class="text-right">
                  <span class="block text-xs font-medium text-slate-600">Total tarjeta</span>
                  <span class="text-xl font-extrabold text-slate-900" data-testid="cobro-tarjeta-total">
                    {recargoT === null || montoDe(t) === null ? '—' : formatearPantalla((montoDe(t) ?? 0) + recargoT)}
                  </span>
                </div>
              </div>
            </div>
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

        {#if mediosDisponiblesParaSumar.length > 0}
          <div class="flex flex-wrap items-center gap-2 rounded-lg border border-dashed border-slate-300 bg-slate-50 px-3 py-2">
            <span class="text-xs font-medium text-slate-600">Sumar otro medio:</span>
            {#each mediosDisponiblesParaSumar as m (m)}
              <button
                type="button"
                data-testid={testidSumar(m)}
                tabindex="-1"
                disabled={enviando || (m === 'FIADO' && !fiadoEnabled)}
                onclick={() => sumarMedio(m)}
                class="rounded border border-slate-300 bg-white min-h-11 px-4 text-base font-semibold text-slate-800 hover:bg-slate-100 disabled:opacity-50"
              >
                {etiquetaSumar(m)}
              </button>
            {/each}
          </div>
        {/if}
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

      {#each avisosTope as av (av.cuit)}
        <p class="mt-3 rounded-lg px-3 py-2 text-base font-medium {claseNivelTope(av.nivel)}" role="status" data-testid="aviso-tope-cuit">{av.texto}</p>
      {/each}

      {#if avisoPendiente !== null}
        <div class="mt-4 space-y-3 rounded-xl border border-amber-300 bg-amber-50 p-4" role="alert" data-testid="aviso-rubro">
          <p class="text-base font-medium text-amber-900">{avisoPendiente.texto}</p>
          <div class="flex flex-wrap gap-3">
            <button
              type="button"
              class="min-h-11 rounded-lg bg-amber-600 px-4 text-base font-semibold text-white hover:bg-amber-700"
              disabled={enviando}
              onclick={cobrarIgual}
            >
              Cobrar igual
            </button>
            {#if avisoPendiente.tramoId !== null || cuitsFacturables.length > 1}
            <button
              type="button"
              class="min-h-11 rounded-lg border border-amber-600 bg-white px-4 text-base font-semibold text-amber-900 hover:bg-amber-100"
              disabled={enviando}
              onclick={elegirOtraCuenta}
            >
              {avisoPendiente.tramoId === null ? 'Elegir otro CUIT' : 'Elegir otra cuenta'}
            </button>
            {/if}
          </div>
        </div>
      {/if}

      {#if (aptitud !== null && hayComprobante) || receptorForzado}
        {#if aptitud !== null && aptitud.receptorFijado !== null && !receptorForzado}
          <p class="mt-4 rounded-lg bg-slate-100 px-3 py-2 text-base text-slate-800" data-testid="receptor-fijado">
            Cliente identificado: {TIPOS_DOCUMENTO.find((x) => x.tipo === aptitud!.receptorFijado!.docTipo)?.nombre ?? 'Documento'}
            {aptitud.receptorFijado.docNro}
          </p>
        {:else if !receptorVisible}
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
              Identificar cliente{receptorObligatorio ? ' (obligatorio)' : ''}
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
            {:else if receptorObligatorio && docNro.trim() === ''}
              <p class="text-sm text-slate-700">Pedí DNI, CUIT o CUIL del cliente.</p>
            {/if}
          </fieldset>
        {/if}
      {/if}

      <div class="mt-4 flex flex-wrap justify-end gap-3">
        <button
          type="button"
          class="rounded-lg px-4 py-2.5 text-lg disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={onCancelar}
        >
          Cancelar (Esc)
        </button>
        {#if mostrarAMano}
          <button
            type="button"
            class="rounded-lg border border-slate-300 px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            data-testid="boton-confirmar-a-mano"
            onclick={() => void confirmar(false, true)}
          >
            Confirmar a mano
          </button>
        {/if}
        {#if impresionModo === 'preguntar'}
          <button
            type="button"
            class="rounded-lg border border-slate-900 bg-white px-4 py-2.5 text-lg font-semibold text-slate-900 hover:bg-slate-50 disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
            onclick={() => void confirmar(true)}
          >
            {etiquetaPrincipal()} e imprimir ({teclas.confirmarImprimir})
          </button>
        {/if}
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-5 py-2.5 text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
          tabindex="-1"
          data-testid="boton-confirmar-cobro"
          disabled={enviando || faltaAlgoFiscal}
          onclick={() => void confirmar(false)}
        >
          {enviando ? 'Confirmando…' : `${etiquetaPrincipal()} (Enter)`}
        </button>
      </div>
    {/if}
  </div>
</div>
