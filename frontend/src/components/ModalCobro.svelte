<script lang="ts">
  // Modal de cobro en efectivo, medios digitales en modo Manual (Transferencia,
  // QR, Tarjeta), fiado y pagos mixtos 1–5 (Espacio; RF-06, RF-40, RF-47, RF-53,
  // RF-67, RF-71, RF-77, RN-04, RN-15, RN-21, CP-04, CP-29, CP-31, CP-34,
  // CP-37, CP-39, CP-43, HU-04, HU-07, HU-16, HU-18). Sin float ni redondeo de
  // cobros. Blindado contra ráfagas del lector en todos sus subpasos.
  import { onMount, tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import type { ImpresionDefault, ImpresionModo } from '../lib/clientesApi'
  import {
    aplicarBilleteRapido,
    calcularVueltoEfectivo,
    cuentasParaMedio,
    resolverImpresion,
    superaLimiteFiado,
    validarCobro,
    type AccionBillete,
    type CuentaCobro,
    type MedioPago,
    type TramoCobroInput,
  } from '../lib/cobro'
  import {
    calcularRecargoCuotas,
    centavosAEntrada,
    formatearPantalla,
    parsearCentavos,
    parsearPuntosBasicosNoNegativo,
  } from '../lib/dinero'
  import type { ClienteVentaEnTicket, PedidoCobrar, TramoCobroPedido } from '../lib/ticket'
  import { usaPointIntegrado, usaQRIntegrado, usaTransferenciaIntegrada, type PedidoPoint, type PedidoQR } from '../lib/cobroQR'
  import { esDeRafaga } from '../teclado/lectorDom'

  export type PasoCobro = 'selector' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | 'pin'

  const MARCAS_SUGERIDAS = ['Visa', 'Mastercard', 'Naranja', 'Cabal', 'Amex', 'Prex', 'Visa Débito', 'Mastercard Débito']

  let {
    totalFinalCentavos,
    cliente = null,
    fiadoEnabled = true,
    cuentas = [],
    impresionModo = 'preguntar',
    impresionDefault = 'no_imprimir',
    enviando = false,
    errorExterno = null,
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
  }: {
    totalFinalCentavos: number
    cliente?: ClienteVentaEnTicket | null
    fiadoEnabled?: boolean
    cuentas?: CuentaCobro[]
    impresionModo?: ImpresionModo
    impresionDefault?: ImpresionDefault
    enviando?: boolean
    errorExterno?: string | null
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
  } = $props()

  const audio = crearAudioWeb()

  let dialogoEl: HTMLDivElement | undefined = $state()
  let campoRecibido: HTMLInputElement | undefined = $state()
  let campoMontoEfectivo: HTMLInputElement | undefined = $state()
  let campoMontoFiado: HTMLInputElement | undefined = $state()
  let campoCuentaTransferencia: HTMLSelectElement | undefined = $state()
  let campoCuentaQr: HTMLSelectElement | undefined = $state()
  let campoCuentaTarjeta: HTMLSelectElement | undefined = $state()
  let campoMarcaTarjeta: HTMLInputElement | undefined = $state()
  let campoCuotasTarjeta: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()
  let forzarManualTarjeta = $state(false)

  let paso = $state<PasoCobro>('selector')
  let ordenMedios = $state<MedioPago[]>([])

  let textoRecibido = $state('')
  let textoMontoEfectivo = $state('')
  let textoMontoTransferencia = $state('')
  let textoMontoQr = $state('')
  let textoMontoTarjeta = $state('')
  let textoMontoFiado = $state('')

  let cuentaTransferenciaId = $state<number | null>(null)
  let cuentaQrId = $state<number | null>(null)
  let cuentaTarjetaId = $state<number | null>(null)

  let marcaTarjeta = $state('')
  let cuotasTarjeta = $state('1')
  let recargoPctTarjeta = $state('0')
  let loteTarjeta = $state('')
  let cuponTarjeta = $state('')
  let ultimos4Tarjeta = $state('')

  let textoPin = $state('')
  let errorLocal = $state<string | null>(null)
  let tramosPendientes = $state<TramoCobroInput[]>([])
  let imprimirPendiente = $state(false)

  const cuentasTransferencia = $derived(cuentasParaMedio(cuentas, 'TRANSFERENCIA'))
  const cuentasQr = $derived(cuentasParaMedio(cuentas, 'QR'))
  const cuentasTarjeta = $derived(cuentasParaMedio(cuentas, 'TARJETA'))

  const enMixto = $derived(ordenMedios.length > 1)
  const incluyeEfectivo = $derived(ordenMedios.includes('EFECTIVO'))
  const incluyeTarjeta = $derived(ordenMedios.includes('TARJETA'))
  const incluyeFiado = $derived(ordenMedios.includes('FIADO'))

  function montoTextoDe(m: MedioPago): string {
    if (m === 'EFECTIVO') return textoMontoEfectivo
    if (m === 'TRANSFERENCIA') return textoMontoTransferencia
    if (m === 'QR') return textoMontoQr
    if (m === 'TARJETA') return textoMontoTarjeta
    return textoMontoFiado
  }

  function fijarMontoTextoDe(m: MedioPago, val: string): void {
    if (m === 'EFECTIVO') textoMontoEfectivo = val
    else if (m === 'TRANSFERENCIA') textoMontoTransferencia = val
    else if (m === 'QR') textoMontoQr = val
    else if (m === 'TARJETA') textoMontoTarjeta = val
    else textoMontoFiado = val
  }

  function montoCentavosDe(m: MedioPago): number | null {
    if (!ordenMedios.includes(m)) return 0
    if (!enMixto) return totalFinalCentavos
    return parsearCentavos(montoTextoDe(m))
  }

  const montoEfectivoCentavos = $derived(montoCentavosDe('EFECTIVO'))
  const montoTransferenciaCentavos = $derived(montoCentavosDe('TRANSFERENCIA'))
  const montoQrCentavos = $derived(montoCentavosDe('QR'))
  const montoTarjetaCentavos = $derived(montoCentavosDe('TARJETA'))
  const montoFiadoCentavos = $derived(montoCentavosDe('FIADO'))

  const recibidoCentavos = $derived(textoRecibido.trim() === '' ? null : parsearCentavos(textoRecibido))

  const vueltoTexto = $derived.by(() => {
    if (!incluyeEfectivo) return '—'
    if (textoRecibido.trim() === '' || recibidoCentavos === null) return '—'
    const objetivo = montoEfectivoCentavos
    if (objetivo === null || objetivo <= 0) return '—'
    const res = calcularVueltoEfectivo(objetivo, recibidoCentavos)
    if (!res.cubre) return 'Falta efectivo'
    return formatearPantalla(res.vueltoCentavos)
  })

  const recargoPbTarjeta = $derived.by(() => {
    const limpio = recargoPctTarjeta.trim()
    if (limpio === '') return 0
    return parsearPuntosBasicosNoNegativo(limpio)
  })

  const recargoTarjetaPreview = $derived.by(() => {
    if (!incluyeTarjeta) return 0
    const base = montoTarjetaCentavos
    if (base === null || base <= 0 || recargoPbTarjeta === null) return null
    try {
      return calcularRecargoCuotas(base, recargoPbTarjeta)
    } catch {
      return null
    }
  })

  const tarjetaTotalPreview = $derived.by(() => {
    if (!incluyeTarjeta || montoTarjetaCentavos === null || recargoTarjetaPreview === null) return null
    return montoTarjetaCentavos + recargoTarjetaPreview
  })

  const totalACobrarPreview = $derived.by(() => {
    if (!incluyeTarjeta || recargoTarjetaPreview === null) return totalFinalCentavos
    return totalFinalCentavos + recargoTarjetaPreview
  })

  const superaLimite = $derived.by(() => {
    if (!incluyeFiado || cliente === null) return false
    const monto = montoFiadoCentavos
    if (monto === null || monto <= 0) return false
    return superaLimiteFiado(cliente, monto)
  })

  const cuentaTransferenciaElegida = $derived(
    cuentasTransferencia.find((c) => c.id === cuentaTransferenciaId) ?? null,
  )
  const cuentaQrElegida = $derived(cuentasQr.find((c) => c.id === cuentaQrId) ?? null)
  const cuentaTarjetaElegida = $derived(cuentasTarjeta.find((c) => c.id === cuentaTarjetaId) ?? null)

  // El QR integrado cobra solo el total (mixtos en T-PC2-07).
  const integrado = $derived(
    manualQR === null &&
      !enMixto &&
      ordenMedios[0] === 'QR' &&
      cuentaQrElegida !== null &&
      usaQRIntegrado(qrIntegrado, cuentaQrElegida),
  )

  // La transferencia integrada también cobra solo el total.
  const integradoTransferencia = $derived(
    manualTransferencia === null &&
      !enMixto &&
      ordenMedios[0] === 'TRANSFERENCIA' &&
      cuentaTransferenciaElegida !== null &&
      usaTransferenciaIntegrada(qrIntegrado, cuentaTransferenciaElegida),
  )

  // Point integrado también cobra solo el total (mixtos en T-PC2-07).
  const integradoPoint = $derived(
    manualPoint === null &&
      !forzarManualTarjeta &&
      !enMixto &&
      ordenMedios[0] === 'TARJETA' &&
      cuentaTarjetaElegida !== null &&
      usaPointIntegrado(qrIntegrado, pointIntegrado, cuentaTarjetaElegida),
  )

  const mediosDisponiblesParaSumar = $derived.by(() => {
    const lista: MedioPago[] = []
    for (const m of ['EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'] as const) {
      if (ordenMedios.includes(m)) continue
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

  onMount(() => {
    onPasoChange?.('selector')
    onCampoTextoChange?.(false)
    dialogoEl?.focus()
    if (manualQR !== null) {
      elegirQr()
      cuentaQrId = manualQR.cuentaCobroId
    } else if (manualTransferencia !== null) {
      elegirTransferencia()
      cuentaTransferenciaId = manualTransferencia.cuentaCobroId
    } else if (manualPoint !== null) {
      elegirTarjeta()
      cuentaTarjetaId = manualPoint.cuentaCobroId
    }
    return () => {
      onCampoTextoChange?.(false)
    }
  })

  interface EstadoEdicion {
    textoRecibido: string
    textoMontoEfectivo: string
    textoMontoTransferencia: string
    textoMontoQr: string
    textoMontoTarjeta: string
    textoMontoFiado: string
    marcaTarjeta: string
    cuotasTarjeta: string
    recargoPctTarjeta: string
    loteTarjeta: string
    cuponTarjeta: string
    ultimos4Tarjeta: string
    textoPin: string
    errorLocal: string | null
  }

  type CampoEdicion = keyof Omit<EstadoEdicion, 'errorLocal'>

  let enRafaga = false
  let candidatoPrevio: EstadoEdicion | null = null
  let previoALaRafaga: EstadoEdicion | null = null

  function capturarEstado(): EstadoEdicion {
    return {
      textoRecibido,
      textoMontoEfectivo,
      textoMontoTransferencia,
      textoMontoQr,
      textoMontoTarjeta,
      textoMontoFiado,
      marcaTarjeta,
      cuotasTarjeta,
      recargoPctTarjeta,
      loteTarjeta,
      cuponTarjeta,
      ultimos4Tarjeta,
      textoPin,
      errorLocal,
    }
  }

  function restaurarEstado(s: EstadoEdicion): void {
    textoRecibido = s.textoRecibido
    textoMontoEfectivo = s.textoMontoEfectivo
    textoMontoTransferencia = s.textoMontoTransferencia
    textoMontoQr = s.textoMontoQr
    textoMontoTarjeta = s.textoMontoTarjeta
    textoMontoFiado = s.textoMontoFiado
    marcaTarjeta = s.marcaTarjeta
    cuotasTarjeta = s.cuotasTarjeta
    recargoPctTarjeta = s.recargoPctTarjeta
    loteTarjeta = s.loteTarjeta
    cuponTarjeta = s.cuponTarjeta
    ultimos4Tarjeta = s.ultimos4Tarjeta
    textoPin = s.textoPin
    errorLocal = s.errorLocal
  }

  function intentarRestaurarTrasRafaga(campo: CampoEdicion, valor: string, ev: Event): boolean {
    if (!enRafaga || previoALaRafaga === null || ev.isTrusted) return false
    if (valor !== previoALaRafaga[campo]) return false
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

  function alTeclearRecibido(ev: KeyboardEvent): void {
    if (ev.key === 'Backspace' && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !esDeRafaga(ev)) {
      ev.preventDefault()
      textoRecibido = ''
      errorLocal = null
      onLimpiarError?.()
    }
  }

  function alEditarRecibido(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga('textoRecibido', valor, ev)) return
    textoRecibido = valor
    errorLocal = null
    onLimpiarError?.()
  }

  function alEditarMontoMedio(medio: MedioPago, campo: CampoEdicion, ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga(campo, valor, ev)) return
    fijarMontoTextoDe(medio, valor)
    errorLocal = null
    onLimpiarError?.()
    if (ordenMedios.length === 2) {
      const otro = ordenMedios.find((m) => m !== medio)
      if (otro) {
        const m = parsearCentavos(valor)
        if (m !== null && m > 0 && m < totalFinalCentavos) {
          fijarMontoTextoDe(otro, centavosAEntrada(totalFinalCentavos - m))
        } else {
          fijarMontoTextoDe(otro, '')
        }
      }
    }
  }

  function alEditarCampoTexto(campo: CampoEdicion, asignar: (v: string) => void, ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (intentarRestaurarTrasRafaga(campo, valor, ev)) return
    asignar(valor)
    errorLocal = null
    onLimpiarError?.()
  }

  function limpiarCamposMontosYDatos(): void {
    textoRecibido = ''
    textoMontoEfectivo = ''
    textoMontoTransferencia = ''
    textoMontoQr = ''
    textoMontoTarjeta = ''
    textoMontoFiado = ''
    cuentaTransferenciaId = null
    cuentaQrId = null
    cuentaTarjetaId = null
    forzarManualTarjeta = false
    marcaTarjeta = ''
    cuotasTarjeta = '1'
    recargoPctTarjeta = '0'
    loteTarjeta = ''
    cuponTarjeta = ''
    ultimos4Tarjeta = ''
  }

  function inicializarCuentaSiUnica(medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA'): void {
    if (medio === 'TRANSFERENCIA') {
      cuentaTransferenciaId = cuentasTransferencia.length === 1 ? cuentasTransferencia[0].id : null
    } else if (medio === 'QR') {
      const integrada = cuentasQr.find((c) => usaQRIntegrado(qrIntegrado, c))
      cuentaQrId = cuentasQr.length === 1 ? cuentasQr[0].id : (integrada?.id ?? null)
    } else {
      const integrada = cuentasTarjeta.find((c) => usaPointIntegrado(qrIntegrado, pointIntegrado, c))
      cuentaTarjetaId = cuentasTarjeta.length === 1 ? cuentasTarjeta[0].id : (integrada?.id ?? null)
      forzarManualTarjeta = false
      marcaTarjeta = ''
      cuotasTarjeta = '1'
      recargoPctTarjeta = '0'
      loteTarjeta = ''
      cuponTarjeta = ''
      ultimos4Tarjeta = ''
    }
  }

  export function elegirEfectivo(): void {
    if (enviando || paso !== 'selector') return
    ordenMedios = ['EFECTIVO']
    limpiarCamposMontosYDatos()
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('efectivo')
    void tick().then(() => campoRecibido?.focus())
  }

  export function elegirTransferencia(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasTransferencia.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para transferencia.'
      return
    }
    ordenMedios = ['TRANSFERENCIA']
    limpiarCamposMontosYDatos()
    inicializarCuentaSiUnica('TRANSFERENCIA')
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('transferencia')
    void tick().then(() => campoCuentaTransferencia?.focus())
  }

  export function elegirQr(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasQr.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para QR.'
      return
    }
    ordenMedios = ['QR']
    limpiarCamposMontosYDatos()
    inicializarCuentaSiUnica('QR')
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('qr')
    void tick().then(() => campoCuentaQr?.focus())
  }

  export function elegirTarjeta(): void {
    if (enviando || paso !== 'selector') return
    if (cuentasTarjeta.length === 0) {
      audio.error()
      errorLocal = 'No hay cuentas habilitadas para tarjeta.'
      return
    }
    ordenMedios = ['TARJETA']
    limpiarCamposMontosYDatos()
    inicializarCuentaSiUnica('TARJETA')
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('tarjeta')
    void tick().then(() =>
      integradoPoint ? (campoCuotasTarjeta ?? campoCuentaTarjeta)?.focus() : campoMarcaTarjeta?.focus(),
    )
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
    ordenMedios = ['FIADO']
    limpiarCamposMontosYDatos()
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso('fiado')
    void tick().then(() => dialogoEl?.focus())
  }

  function sumarMedio(m: MedioPago): void {
    if (enviando || ordenMedios.includes(m)) return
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
    if (m === 'TRANSFERENCIA') {
      if (cuentasTransferencia.length === 0) {
        audio.error()
        errorLocal = 'No hay cuentas habilitadas para transferencia.'
        return
      }
      inicializarCuentaSiUnica('TRANSFERENCIA')
    } else if (m === 'QR') {
      if (cuentasQr.length === 0) {
        audio.error()
        errorLocal = 'No hay cuentas habilitadas para QR.'
        return
      }
      inicializarCuentaSiUnica('QR')
    } else if (m === 'TARJETA') {
      if (cuentasTarjeta.length === 0) {
        audio.error()
        errorLocal = 'No hay cuentas habilitadas para tarjeta.'
        return
      }
      inicializarCuentaSiUnica('TARJETA')
    }

    const primero = ordenMedios[0]
    ordenMedios = [...ordenMedios, m]
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(pasoDeMedio(m))

    void tick().then(() => {
      if (primero === 'EFECTIVO' && ordenMedios.length === 2 && m === 'FIADO') {
        campoMontoEfectivo?.focus()
      } else if (primero === 'FIADO' && ordenMedios.length === 2 && m === 'EFECTIVO') {
        campoMontoFiado?.focus()
      } else if (m === 'TRANSFERENCIA') {
        campoCuentaTransferencia?.focus()
      } else if (m === 'QR') {
        campoCuentaQr?.focus()
      } else if (m === 'TARJETA') {
        campoMarcaTarjeta?.focus()
      } else if (m === 'EFECTIVO') {
        campoMontoEfectivo?.focus()
      }
    })
  }

  function quitarMedio(m: MedioPago): void {
    if (enviando || ordenMedios.length <= 1) return
    fijarMontoTextoDe(m, '')
    if (m === 'EFECTIVO') textoRecibido = ''
    ordenMedios = ordenMedios.filter((x) => x !== m)
    if (ordenMedios.length === 1) {
      fijarMontoTextoDe(ordenMedios[0], '')
    }
    errorLocal = null
    onLimpiarError?.()
    cambiarPaso(pasoDeMedio(ordenMedios[ordenMedios.length - 1]))
  }

  export function aplicarBillete(accion: AccionBillete): void {
    if (enviando || paso === 'selector' || paso === 'pin' || !incluyeEfectivo) return
    const objetivo = montoEfectivoCentavos
    const totalEf = objetivo !== null && objetivo > 0 ? objetivo : 0
    if (accion === 'justo' && totalEf <= 0) {
      audio.error()
      errorLocal = 'Ingresá primero el monto en efectivo.'
      return
    }
    const actual = recibidoCentavos ?? 0
    const nuevo = aplicarBilleteRapido(actual, accion, totalEf)
    textoRecibido = nuevo === 0 ? '' : centavosAEntrada(nuevo)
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

  async function enviarCobro(tramos: TramoCobroInput[], imprimir: boolean, pin?: string): Promise<void> {
    const pedido: PedidoCobrar = {
      pagos: tramos.map(aPedidoPago),
      imprimir,
    }
    if (pin !== undefined) pedido.pin = pin
    const ok = await onConfirmarCobro(pedido)
    if (!ok && paso === 'pin') {
      textoPin = ''
      void tick().then(() => campoPin?.focus())
    }
  }

  function parsearCuotas(raw: string): number | null {
    const limpio = raw.trim()
    if (!/^[0-9]+$/.test(limpio)) return null
    const n = Number(limpio)
    if (!Number.isSafeInteger(n) || n < 1 || n > 999) return null
    return n
  }

  export async function confirmar(forzarImprimir = false, aMano = false): Promise<void> {
    if (enviando) return
    if (integrado && !aMano && paso === 'qr' && cuentaQrId !== null) {
      errorLocal = null
      onLimpiarError?.()
      const falla = await onPedirQR?.({
        cuentaCobroId: cuentaQrId,
        montoCentavos: totalFinalCentavos,
        imprimir: forzarImprimir ? true : null,
      })
      if (falla) mostrarAviso(falla)
      return
    }
    if (integradoTransferencia && !aMano && paso === 'transferencia' && cuentaTransferenciaId !== null) {
      errorLocal = null
      onLimpiarError?.()
      const falla = await onPedirTransferencia?.({
        cuentaCobroId: cuentaTransferenciaId,
        montoCentavos: totalFinalCentavos,
        imprimir: forzarImprimir ? true : null,
      })
      if (falla) mostrarAviso(falla)
      return
    }
    if (integradoPoint && aMano && paso === 'tarjeta') {
      forzarManualTarjeta = true
      errorLocal = null
      onLimpiarError?.()
      void tick().then(() => campoMarcaTarjeta?.focus())
      return
    }
    if (integradoPoint && !aMano && paso === 'tarjeta' && cuentaTarjetaId !== null) {
      const cuotas = parsearCuotas(cuotasTarjeta)
      if (cuotas === null) {
        audio.error()
        errorLocal = 'Indicá la cantidad de cuotas (1 o más).'
        void tick().then(() => campoCuotasTarjeta?.focus())
        return
      }
      const pb = recargoPbTarjeta
      if (pb === null) {
        audio.error()
        errorLocal = 'Ingresá un porcentaje de recargo válido (0 o más).'
        return
      }
      if (recargoTarjetaPreview === null) {
        audio.error()
        errorLocal = 'El total con recargo de tarjeta supera el tope permitido.'
        return
      }
      errorLocal = null
      onLimpiarError?.()
      const falla = await onPedirPoint?.({
        cuentaCobroId: cuentaTarjetaId,
        montoCentavos: totalFinalCentavos,
        cuotas,
        recargoPb: pb,
        imprimir: forzarImprimir ? true : null,
      })
      if (falla) mostrarAviso(falla)
      return
    }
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

    const tramos: TramoCobroInput[] = []
    for (const m of ordenMedios) {
      if (m === 'EFECTIVO') {
        const monto = montoEfectivoCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto en efectivo válido.'
          return
        }
        if (recibidoCentavos === null) {
          audio.error()
          errorLocal = 'Ingresá el efectivo recibido.'
          void tick().then(() => campoRecibido?.focus())
          return
        }
        if (recibidoCentavos < monto) {
          audio.error()
          errorLocal = 'El efectivo recibido tiene que cubrir el monto en efectivo.'
          void tick().then(() => campoRecibido?.focus())
          return
        }
        tramos.push({ medio: 'EFECTIVO', montoCentavos: monto, efectivoRecibidoCentavos: recibidoCentavos })
      } else if (m === 'TRANSFERENCIA') {
        const monto = montoTransferenciaCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto de transferencia válido.'
          return
        }
        if (cuentaTransferenciaId === null) {
          audio.error()
          errorLocal = 'Elegí una cuenta de cobro para transferencia.'
          void tick().then(() => campoCuentaTransferencia?.focus())
          return
        }
        tramos.push({ medio: 'TRANSFERENCIA', montoCentavos: monto, cuentaCobroId: cuentaTransferenciaId })
      } else if (m === 'QR') {
        const monto = montoQrCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto de QR válido.'
          return
        }
        if (cuentaQrId === null) {
          audio.error()
          errorLocal = 'Elegí una cuenta de cobro para QR.'
          void tick().then(() => campoCuentaQr?.focus())
          return
        }
        tramos.push({ medio: 'QR', montoCentavos: monto, cuentaCobroId: cuentaQrId })
      } else if (m === 'TARJETA') {
        const monto = montoTarjetaCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto de tarjeta válido.'
          return
        }
        if (cuentaTarjetaId === null) {
          audio.error()
          errorLocal = 'Elegí una cuenta de cobro para tarjeta.'
          void tick().then(() => campoCuentaTarjeta?.focus())
          return
        }
        const cuotas = parsearCuotas(cuotasTarjeta)
        if (cuotas === null) {
          audio.error()
          errorLocal = 'Indicá la cantidad de cuotas (1 o más).'
          return
        }
        const pb = recargoPbTarjeta
        if (pb === null) {
          audio.error()
          errorLocal = 'Ingresá un porcentaje de recargo válido (0 o más).'
          return
        }
        const u4 = ultimos4Tarjeta.trim()
        tramos.push({
          medio: 'TARJETA',
          montoCentavos: monto,
          cuentaCobroId: cuentaTarjetaId,
          marcaTarjeta,
          cuotas,
          recargoPb: pb,
          lote: loteTarjeta,
          cupon: cuponTarjeta,
          ultimos4: u4 === '' ? null : u4,
        })
      } else {
        const monto = montoFiadoCentavos
        if (monto === null || monto <= 0) {
          audio.error()
          errorLocal = 'Ingresá un monto fiado válido.'
          return
        }
        tramos.push({ medio: 'FIADO', montoCentavos: monto })
      }
    }

    const validacion = validarCobro({
      totalFinalCentavos,
      cliente: cliente ? { saldoCentavos: cliente.saldoCentavos, limiteCentavos: cliente.limiteCentavos } : null,
      fiadoEnabled,
      cuentas,
      tramos,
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
      tramosPendientes = tramos
      imprimirPendiente = imprimirFinal
      textoPin = ''
      cambiarPaso('pin')
      void tick().then(() => campoPin?.focus())
      return
    }

    await enviarCobro(tramos, imprimirFinal)
  }

  function volverASelector(): void {
    if (enviando) return
    ordenMedios = []
    limpiarCamposMontosYDatos()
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
    cambiarPaso(pasoDeMedio(ordenMedios[0] ?? 'EFECTIVO'))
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
        {#if incluyeTarjeta && recargoTarjetaPreview !== null && recargoTarjetaPreview > 0}
          <p class="text-sm font-semibold text-indigo-700" data-testid="cobro-total-con-recargo">
            Total a cobrar: {formatearPantalla(totalACobrarPreview)}
          </p>
        {/if}
      </div>
    </div>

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
            oninput={(ev) => alEditarCampoTexto('textoPin', (v) => (textoPin = v), ev)}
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
      <div class="mt-4 min-h-0 flex-1 space-y-4 overflow-y-auto pr-1">
        {#each ordenMedios as medio (medio)}
          {#if medio === 'EFECTIVO'}
            <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 space-y-3" data-testid="cobro-efectivo">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-slate-900">Efectivo</h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarMedio('EFECTIVO')}
                    class="text-xs font-medium text-slate-500 underline hover:text-slate-900"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-slate-700" for="cobro-monto-efectivo">Monto efectivo</label>
                  <input
                    id="cobro-monto-efectivo"
                    bind:this={campoMontoEfectivo}
                    value={textoMontoEfectivo}
                    oninput={(ev) => alEditarMontoMedio('EFECTIVO', 'textoMontoEfectivo', ev)}
                    class="mt-1 w-full rounded-lg border border-slate-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-slate-700" for="cobro-recibido">Efectivo recibido</label>
                <input
                  id="cobro-recibido"
                  bind:this={campoRecibido}
                  value={textoRecibido}
                  onkeydown={alTeclearRecibido}
                  oninput={alEditarRecibido}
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
                <span class="text-2xl font-extrabold text-slate-900" data-testid="cobro-vuelto">{vueltoTexto}</span>
              </div>
            </div>
          {:else if medio === 'TRANSFERENCIA'}
            <div class="rounded-xl border border-sky-200 bg-sky-50 p-4 space-y-3" data-testid="cobro-transferencia">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-sky-950">
                  {integradoTransferencia ? 'Transferencia con Mercado Pago' : 'Transferencia (Manual)'}
                </h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarMedio('TRANSFERENCIA')}
                    class="text-xs font-medium text-sky-800 underline hover:text-sky-950"
                  >
                    Quitar
                  </button>
                {/if}
              </div>

              {#if enMixto}
                <div>
                  <label class="block text-sm font-medium text-sky-900" for="cobro-monto-transferencia">
                    Monto transferencia
                  </label>
                  <input
                    id="cobro-monto-transferencia"
                    value={textoMontoTransferencia}
                    oninput={(ev) => alEditarMontoMedio('TRANSFERENCIA', 'textoMontoTransferencia', ev)}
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
                <label class="block text-sm font-medium text-sky-900" for="cobro-cuenta-transferencia">
                  Cuenta de cobro
                </label>
                <select
                  id="cobro-cuenta-transferencia"
                  bind:this={campoCuentaTransferencia}
                  value={cuentaTransferenciaId === null ? '' : String(cuentaTransferenciaId)}
                  onchange={(ev) => {
                    const v = (ev.currentTarget as HTMLSelectElement).value
                    cuentaTransferenciaId = v === '' ? null : Number(v)
                    errorLocal = null
                    onLimpiarError?.()
                  }}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-sky-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasTransferencia as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.alias ? ` (${c.alias})` : ''}</option>
                  {/each}
                </select>
                {#if cuentaTransferenciaElegida?.alias || cuentaTransferenciaElegida?.cvu}
                  <p class="mt-1 text-xs text-sky-900">
                    {#if cuentaTransferenciaElegida.alias}Alias: {cuentaTransferenciaElegida.alias}{/if}
                    {#if cuentaTransferenciaElegida.alias && cuentaTransferenciaElegida.cvu} · {/if}
                    {#if cuentaTransferenciaElegida.cvu}CVU: {cuentaTransferenciaElegida.cvu}{/if}
                  </p>
                {/if}
              </div>
            </div>
          {:else if medio === 'QR'}
            <div class="rounded-xl border border-emerald-200 bg-emerald-50 p-4 space-y-3" data-testid="cobro-qr">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-emerald-950">{integrado ? 'QR de Mercado Pago' : 'QR (Manual)'}</h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarMedio('QR')}
                    class="text-xs font-medium text-emerald-800 underline hover:text-emerald-950"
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
                  <label class="block text-sm font-medium text-emerald-900" for="cobro-monto-qr">Monto QR</label>
                  <input
                    id="cobro-monto-qr"
                    value={textoMontoQr}
                    oninput={(ev) => alEditarMontoMedio('QR', 'textoMontoQr', ev)}
                    class="mt-1 w-full rounded-lg border border-emerald-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-emerald-900" for="cobro-cuenta-qr">Cuenta de cobro</label>
                <select
                  id="cobro-cuenta-qr"
                  bind:this={campoCuentaQr}
                  value={cuentaQrId === null ? '' : String(cuentaQrId)}
                  onchange={(ev) => {
                    const v = (ev.currentTarget as HTMLSelectElement).value
                    cuentaQrId = v === '' ? null : Number(v)
                    errorLocal = null
                    onLimpiarError?.()
                  }}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-emerald-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasQr as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.alias ? ` (${c.alias})` : ''}</option>
                  {/each}
                </select>
                {#if cuentaQrElegida?.alias || cuentaQrElegida?.cvu}
                  <p class="mt-1 text-xs text-emerald-900">
                    {#if cuentaQrElegida.alias}Alias: {cuentaQrElegida.alias}{/if}
                    {#if cuentaQrElegida.alias && cuentaQrElegida.cvu} · {/if}
                    {#if cuentaQrElegida.cvu}CVU: {cuentaQrElegida.cvu}{/if}
                  </p>
                {/if}
              </div>
            </div>
          {:else if medio === 'TARJETA'}
            <div class="rounded-xl border border-indigo-200 bg-indigo-50 p-4 space-y-3" data-testid="cobro-tarjeta">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-bold text-indigo-950">
                  {integradoPoint ? 'Tarjeta con Mercado Pago Point' : 'Tarjeta (Manual)'}
                </h3>
                {#if enMixto}
                  <button
                    type="button"
                    tabindex="-1"
                    disabled={enviando}
                    onclick={() => quitarMedio('TARJETA')}
                    class="text-xs font-medium text-indigo-800 underline hover:text-indigo-950"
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
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-monto-tarjeta">Monto tarjeta</label>
                  <input
                    id="cobro-monto-tarjeta"
                    value={textoMontoTarjeta}
                    oninput={(ev) => alEditarMontoMedio('TARJETA', 'textoMontoTarjeta', ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-4 py-2.5 text-right text-2xl"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              {/if}

              <div>
                <label class="block text-sm font-medium text-indigo-900" for="cobro-cuenta-tarjeta">Cuenta de cobro</label>
                <select
                  id="cobro-cuenta-tarjeta"
                  bind:this={campoCuentaTarjeta}
                  value={cuentaTarjetaId === null ? '' : String(cuentaTarjetaId)}
                  onchange={(ev) => {
                    const v = (ev.currentTarget as HTMLSelectElement).value
                    cuentaTarjetaId = v === '' ? null : Number(v)
                    forzarManualTarjeta = false
                    errorLocal = null
                    onLimpiarError?.()
                  }}
                  disabled={enviando}
                  class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2.5 text-base font-medium text-slate-900"
                >
                  <option value="">Elegí una cuenta…</option>
                  {#each cuentasTarjeta as c (c.id)}
                    <option value={String(c.id)}>{c.nombre}{c.terminalId ? ` (${c.terminalId})` : ''}</option>
                  {/each}
                </select>
                {#if integradoPoint && cuentaTarjetaElegida?.terminalId}
                  <p class="mt-1 text-xs text-indigo-900">Terminal Point: {cuentaTarjetaElegida.terminalId}</p>
                {/if}
              </div>

              <div class="grid grid-cols-1 gap-3 {integradoPoint ? 'sm:grid-cols-2' : 'sm:grid-cols-3'}">
                {#if !integradoPoint}
                  <div class="sm:col-span-1">
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-marca">Marca</label>
                    <input
                      id="cobro-tarjeta-marca"
                      bind:this={campoMarcaTarjeta}
                      data-texto-libre="true"
                      list="marcas-tarjeta-sugeridas"
                      value={marcaTarjeta}
                      oninput={(ev) => alEditarCampoTexto('marcaTarjeta', (v) => (marcaTarjeta = v), ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                      placeholder="Visa, Mastercard…"
                    />
                    <datalist id="marcas-tarjeta-sugeridas">
                      {#each MARCAS_SUGERIDAS as m (m)}
                        <option value={m}></option>
                      {/each}
                    </datalist>
                  </div>
                {/if}

                <div>
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-cuotas">Cuotas</label>
                  <input
                    id="cobro-tarjeta-cuotas"
                    bind:this={campoCuotasTarjeta}
                    value={cuotasTarjeta}
                    oninput={(ev) => alEditarCampoTexto('cuotasTarjeta', (v) => (cuotasTarjeta = v), ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-right text-base"
                    type="number"
                    min="1"
                    step="1"
                    autocomplete="off"
                  />
                </div>

                <div>
                  <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-recargo-pct">Recargo (%)</label>
                  <input
                    id="cobro-tarjeta-recargo-pct"
                    value={recargoPctTarjeta}
                    oninput={(ev) => alEditarCampoTexto('recargoPctTarjeta', (v) => (recargoPctTarjeta = v), ev)}
                    class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-right text-base"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    spellcheck="false"
                  />
                </div>
              </div>

              {#if !integradoPoint}
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-lote">Lote</label>
                    <input
                      id="cobro-tarjeta-lote"
                      data-texto-libre="true"
                      value={loteTarjeta}
                      oninput={(ev) => alEditarCampoTexto('loteTarjeta', (v) => (loteTarjeta = v), ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-cupon">Cupón</label>
                    <input
                      id="cobro-tarjeta-cupon"
                      data-texto-libre="true"
                      value={cuponTarjeta}
                      oninput={(ev) => alEditarCampoTexto('cuponTarjeta', (v) => (cuponTarjeta = v), ev)}
                      class="mt-1 w-full rounded-lg border border-indigo-400 bg-white px-3 py-2 text-base"
                      type="text"
                      autocomplete="off"
                      spellcheck="false"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-indigo-900" for="cobro-tarjeta-ultimos4">
                      Últimos 4 (opcional)
                    </label>
                    <input
                      id="cobro-tarjeta-ultimos4"
                      value={ultimos4Tarjeta}
                      oninput={(ev) => alEditarCampoTexto('ultimos4Tarjeta', (v) => (ultimos4Tarjeta = v), ev)}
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
                    {recargoTarjetaPreview === null ? '—' : formatearPantalla(recargoTarjetaPreview)}
                  </span>
                </div>
                <div class="text-right">
                  <span class="block text-xs font-medium text-slate-600">Total tarjeta</span>
                  <span class="text-xl font-extrabold text-slate-900" data-testid="cobro-tarjeta-total">
                    {tarjetaTotalPreview === null ? '—' : formatearPantalla(tarjetaTotalPreview)}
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
                    onclick={() => quitarMedio('FIADO')}
                    class="text-xs font-medium text-amber-800 underline hover:text-amber-950"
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
                  <label class="block text-sm font-medium text-amber-900" for="cobro-monto-fiado">Monto fiado</label>
                  <input
                    id="cobro-monto-fiado"
                    bind:this={campoMontoFiado}
                    value={textoMontoFiado}
                    oninput={(ev) => alEditarMontoMedio('FIADO', 'textoMontoFiado', ev)}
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
                class="rounded border border-slate-300 bg-white px-2.5 py-1 text-xs font-semibold text-slate-800 hover:bg-slate-100 disabled:opacity-50"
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
        {#if integrado || integradoTransferencia || integradoPoint}
          <button
            type="button"
            class="rounded-lg border border-slate-300 px-4 py-2.5 text-lg text-slate-700 hover:bg-slate-100 disabled:opacity-60"
            tabindex="-1"
            disabled={enviando}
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
            {integrado ? 'Cobrar con QR e imprimir' : integradoTransferencia ? 'Esperar transferencia e imprimir' : integradoPoint ? 'Cobrar con Point e imprimir' : 'Confirmar e imprimir'} ({teclas.confirmarImprimir})
          </button>
        {/if}
        <button
          type="button"
          class="rounded-lg bg-slate-900 px-5 py-2.5 text-lg font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
          tabindex="-1"
          disabled={enviando}
          onclick={() => void confirmar(false)}
        >
          {enviando
            ? 'Confirmando…'
            : integrado
              ? 'Cobrar con QR (Enter)'
              : integradoTransferencia
                ? 'Esperar transferencia (Enter)'
                : integradoPoint
                  ? 'Cobrar con Point (Enter)'
                  : 'Confirmar (Enter)'}
        </button>
      </div>
    {/if}
  </div>
</div>
