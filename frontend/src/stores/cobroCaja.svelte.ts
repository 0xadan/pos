// Cobro de la caja: cuentas, apertura/cierre/confirmación, QR, transferencia y Point, reapertura parcial
// y aviso de pago (RF-06, RF-08, RF-53, RF-77, RN-03, RN-15, CP-05, CP-36). T-DIS-01 Tanda 4b.
// Es una fábrica: se instancia UNA vez en CajaPC.svelte, en el <script> (los $effect necesitan el
// dueño del componente). Se usa el objeto devuelto con sus getters; nunca se desestructura.
import { textoAnotado, tomarPlan, verPlan } from '../lib/planCobro'
import { untrack } from 'svelte'
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import { cuentasParaMedio, mensajeErrorFiscal, type MedioPago } from '../lib/cobro'
import { botonesDe, crearClienteCobroQR, usaPointIntegrado, type BotonQR, type CobroQR, type PedidoPoint, type PedidoQR } from '../lib/cobroQR'
import { abreCobroAMano, accionCobro, avisoCobroDigital, crearCandidatasVistas, crearDedupeMarca, montoCobroManual, pedidoConPin } from '../lib/cobroCajaPuro'
import { esErrorDePin, lineaPinCobroManual, resultadoErrorPin } from '../lib/ventanaPin'
import { ventanaPin } from './ventanaPin.svelte'
import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
import { avisoReaperturaFallida, puedeAbrirCobro, type PedidoCobrar } from '../lib/ticket'
import type { PasoCobro } from '../components/ModalCobro.svelte'
import { cobroQR } from './cobroQR.svelte'
import { cobrosRecibidos } from './cobrosRecibidos.svelte'
import { api } from './sesion.svelte'
import { ticket } from './ticket.svelte'
import type { DatosUltimaVenta } from '../lib/ultimaVenta'

export interface AvisoVentaCobrada extends DatosUltimaVenta {
  imprimir: boolean | null
}

export interface DepsCobroCaja {
  audio: { ok(): void; error(): void }
  modalAbierto(): boolean
  operandoEspera(): boolean
  /** Espera a que la cola de lecturas termine lo que tiene. */
  esperarLecturas(): Promise<void>
  fijarAviso(texto: string | null): void
  fijarVentaAviso(aviso: AvisoVentaCobrada | null): void
  /** Vacía el texto del campo Código (estado). */
  limpiarEntradaCodigo(): void
  /** Vacía el campo Código en el DOM y le da el foco. */
  vaciarYEnfocarCodigo(): void
}

export function crearCobroCaja(deps: DepsCobroCaja) {
  const { audio } = deps
  const cuentasApi = crearClienteCuentas(api)
  const clienteQR = crearClienteCobroQR(api)

  let cuentasCobro = $state<CuentaCobro[]>([])
  let cuentasCargadas = false
  const transferenciaHabilitada = $derived(cuentasParaMedio(cuentasCobro, 'TRANSFERENCIA').length > 0)
  const qrHabilitado = $derived(cuentasParaMedio(cuentasCobro, 'QR').length > 0)
  const tarjetaHabilitada = $derived(
    cuentasParaMedio(cuentasCobro, 'TARJETA').some((c) => c.admiteTarjetaManual !== false || usaPointIntegrado(qrIntegrado, pointIntegrado, c)),
  )
  let cobroAbierto = $state(false)
  let reabriendoCobro = $state(false)
  let cobroPaso = $state<PasoCobro>('selector')
  let cobroEnCampoTexto = $state(false)
  // QR, transferencia y Point integrados (T-PC2-03, T-PC2-05, T-PC2-06).
  let qrIntegrado = $state(false)
  let pointIntegrado = $state(false)
  let operandoQR = $state(false)
  let errorQR = $state<string | null>(null)
  let noCobradoQR = $state<string | null>(null)
  // Intento que el cajero pidió cerrar: su cierre no se avisa como falla.
  let cerradoPorCajero = ''
  let manualQR = $state<{ cuentaCobroId: number; aviso: string } | null>(null)
  let manualTransferencia = $state<{ cuentaCobroId: number; aviso: string; conCandidatas?: boolean } | null>(null)
  let manualPoint = $state<{ cuentaCobroId: number; aviso: string } | null>(null)
  const esperaQR = $derived(cobroQR.estado.cobro)
  let abriendoCobro = false
  // T-PC3-05: código del último error de apertura QR/Point/transferencia; el modal de cobro reacciona al código.
  let ultimoCodigoQR = $state<string | null>(null)
  const codigoErrorCobro = $derived(ticket.estado.codigoError ?? ultimoCodigoQR)

  function cargarIntegrados(): void {
    void clienteQR
      .integrado()
      .then((v) => (qrIntegrado = v))
      .catch(() => {})
    void clienteQR
      .pointIntegrado()
      .then((v) => (pointIntegrado = v))
      .catch(() => {})
  }

  function leerCobroQR(alAplicar?: () => void): void {
    const pedidaEn = cobroQR.version()
    void clienteQR
      .ver()
      .then((r) => {
        if (cobroQR.leido(r, pedidaEn)) alAplicar?.()
      })
      .catch(() => {})
  }

  function cargarCuentasCobro(): void {
    void cuentasApi
      .listar()
      .then((lista) => {
        cuentasCobro = lista
        cuentasCargadas = true
      })
      .catch(() => {})
  }

  /** Relee las cuentas; sin red se mantienen las ya cargadas (el efectivo anda igual). */
  async function recargarCuentas(marcarCargadas: boolean): Promise<void> {
    try {
      cuentasCobro = await cuentasApi.listar()
      if (marcarCargadas) cuentasCargadas = true
    } catch {
      // Sin red se sigue con las cuentas ya cargadas.
    }
  }

  // Medio con el que abrir el cobro (lo pide una espera terminada sin pago); null = Efectivo.
  let medioInicial = $state<MedioPago | null>(null)
  // Cuenta con la que abrir ese medio: la de la transferencia que llegó (RF-80); null = la de siempre.
  let cuentaInicial = $state<number | null>(null)

  async function abrirModalCobro(medio: MedioPago | null = null, cuentaId: number | null = null): Promise<void> {
    if (abriendoCobro || deps.operandoEspera() || deps.modalAbierto()) return
    abriendoCobro = true
    try {
      await deps.esperarLecturas()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      if (deps.modalAbierto()) return
      const v = ticket.estado.venta
      // Tras recargar la página la marca sigue, pero los CUIT no: se piden de nuevo (es idempotente).
      if (v?.facturarManual === true && ticket.estado.cuitsFactura.length === 0) await ticket.alternarFactura(true)
      if (v === null || v.items.length === 0) {
        audio.error()
        deps.fijarAviso('Agregá al menos un producto antes de cobrar.')
        return
      }
      if (!puedeAbrirCobro(v)) {
        audio.error()
        deps.fijarAviso('Esta venta tiene un cobro en curso.')
        return
      }
      deps.fijarAviso(null)
      deps.fijarVentaAviso(null)
      await recargarCuentas(true)
      if (deps.modalAbierto()) return
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      manualQR = null
      manualTransferencia = null
      manualPoint = null
      noCobradoQR = null
      medioInicial = medio
      cuentaInicial = cuentaId
      cobroAbierto = true
    } finally {
      abriendoCobro = false
    }
  }

  function cerrarModalCobro(): void {
    if (ticket.estado.enviando || operandoQR) return
    // Al salir del cobro no queda nada anotado (salvo que se haya ido a elegir el cliente).
    const id = ticket.estado.venta?.id
    if (id !== undefined && verPlan(id)?.pedidoId != null) tomarPlan(id)
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    ultimoCodigoQR = null
    ticket.limpiarError()
  }

  /** RF-77, RN-21: el cobro a mano del Cajero pide el PIN del Dueño; se reenvía el MISMO pedido con `pin`. */
  function cobrarConPin(pedido: PedidoCobrar): Promise<Awaited<ReturnType<typeof ticket.cobrar>>> {
    ticket.estado.error = null
    ticket.estado.codigoError = null
    return new Promise((resolver) => {
      const abierta = ventanaPin.pedir({
        para: '',
        que: '',
        linea: lineaPinCobroManual(montoCobroManual(pedido.pagos)),
        enviar: async (pin) => {
          const r = await ticket.cobrar(pedidoConPin(pedido, pin))
          const codigo = ticket.estado.codigoError
          if (r === null && codigo !== null && esErrorDePin(codigo)) {
            const texto = ticket.estado.error ?? ''
            ticket.estado.error = null
            ticket.estado.codigoError = null
            return resultadoErrorPin(codigo, texto)
          }
          resolver(r)
          return { listo: true }
        },
        alCancelar: () => resolver(null),
      })
      if (!abierta) resolver(null)
    })
  }

  const nombreCuenta = (id: number | null | undefined): string => cuentasCobro.find((c) => c.id === id)?.nombre ?? ''

  /** Un solo medio digital en el pedido (una venta mixta o fiada muestra el aviso de siempre). */
  function digitalDe(ventaId: number, pedido: PedidoCobrar): Pick<AvisoVentaCobrada, 'digital'> {
    const [p, ...resto] = pedido.pagos
    if (p === undefined || resto.length > 0) return {}
    if (p.medio !== 'QR' && p.medio !== 'TARJETA' && p.medio !== 'TRANSFERENCIA') return {}
    return { digital: { ventaId, medio: p.medio, cuenta: nombreCuenta(p.cuentaCobroId), automatico: false } }
  }

  async function alConfirmarCobro(pedido: PedidoCobrar): Promise<boolean> {
    const totalPrevio = ticket.estado.venta?.totalFinalCentavos ?? 0
    let res = await ticket.cobrar(pedido)
    if (res === null && ticket.estado.codigoError === 'pin_requerido') res = await cobrarConPin(pedido)
    if (res === null) return false
    cobrosRecibidos.releerTrasCobro() // el cobro pudo usar uno recibido o cerrar el ticket que esperaba
    deps.fijarVentaAviso({
      numeroTicket: res.venta.numeroTicket,
      totalCentavos: res.venta.totalFinalCentavos || totalPrevio,
      vueltoCentavos: res.vueltoCentavos,
      tuvoEfectivo: res.pagos.some((p) => p.medio === 'EFECTIVO'),
      soloEfectivo: res.pagos.length > 0 && res.pagos.every((p) => p.medio === 'EFECTIVO'),
      efectivoRecibidoCentavos: res.efectivoRecibidoCentavos,
      imprimir: res.imprimir,
      ...digitalDe(res.venta.id, pedido),
    })
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    deps.limpiarEntradaCodigo()
    deps.vaciarYEnfocarCodigo()
    return true
  }

  function textoDeError(e: unknown): string {
    ultimoCodigoQR = e instanceof ErrorApi ? e.codigo : null
    return e instanceof ErrorApi ? mensajeErrorFiscal(e.codigo, e.message) : MENSAJE_GENERICO
  }

  async function pedirQR(p: PedidoQR): Promise<string | null> {
    if (operandoQR) return null
    operandoQR = true
    errorQR = null
    ultimoCodigoQR = null
    noCobradoQR = null
    try {
      const c = await clienteQR.iniciar(p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      // La orden pudo quedar creada aunque se haya perdido la respuesta.
      leerCobroQR()
      return textoDeError(e)
    } finally {
      operandoQR = false
    }
  }

  async function pedirTransferencia(p: PedidoQR): Promise<string | null> {
    if (operandoQR) return null
    operandoQR = true
    errorQR = null
    ultimoCodigoQR = null
    noCobradoQR = null
    try {
      const c = await clienteQR.iniciarTransferencia(p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      leerCobroQR()
      return textoDeError(e)
    } finally {
      operandoQR = false
    }
  }

  async function pedirPoint(p: PedidoPoint): Promise<string | null> {
    if (operandoQR) return null
    operandoQR = true
    errorQR = null
    ultimoCodigoQR = null
    noCobradoQR = null
    try {
      const c = await clienteQR.iniciarCobroPoint(p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      leerCobroQR()
      return textoDeError(e)
    } finally {
      operandoQR = false
    }
  }

  async function confirmarTransferencia(pagoId: number): Promise<void> {
    if (operandoQR) return
    operandoQR = true
    errorQR = null
    try {
      const r = await clienteQR.confirmarTransferencia(pagoId)
      if (cobroQR.estado.cobro !== null) cobroQR.respuesta(r)
    } catch (e) {
      audio.error()
      errorQR = textoDeError(e)
      leerCobroQR()
    } finally {
      operandoQR = false
    }
  }

  /** Cancela la búsqueda de la transferencia y deja el ticket abierto (RF-08). `false`: no se canceló y la espera sigue. */
  async function soltarTransferencia(): Promise<boolean> {
    const c = cobroQR.estado.cobro
    if (c === null || operandoQR) return false
    operandoQR = true
    errorQR = null
    cerradoPorCajero = `${c.ventaId}-${c.numero}`
    try {
      const r = await clienteQR.cancelar()
      if (r.estado !== 'Cancelado') {
        cobroQR.respuesta(r)
        return false
      }
      cobroPrevio = null
      cobroQR.cerrar()
      await ticket.cargar()
      return true
    } catch (e) {
      cerradoPorCajero = ''
      audio.error()
      errorQR = textoDeError(e)
      leerCobroQR()
      return false
    } finally {
      operandoQR = false
    }
  }

  async function accionQR(b: BotonQR): Promise<void> {
    const c = cobroQR.estado.cobro
    if (c === null || operandoQR) return
    errorQR = null
    if (b === 'volver') {
      cobroQR.cerrar()
      if (textoAnotado(verPlan(c.ventaId)) !== '') void reabrirCobroParcial()
      return
    }
    if (b === 'otro') {
      if (c.medio === 'POINT') {
        const baseCentavos = c.montoCentavos - c.recargoCentavos
        const falla = await pedirPoint({
          cuentaCobroId: c.cuentaCobroId,
          montoCentavos: baseCentavos,
          cuotas: c.cuotas || 1,
          recargoPb: c.recargoPb,
          imprimir: c.imprimir,
        })
        if (falla !== null) {
          audio.error()
          errorQR = falla
        }
        return
      }
      const pedir = c.medio === 'TRANSFERENCIA' ? pedirTransferencia : pedirQR
      const falla = await pedir({ cuentaCobroId: c.cuentaCobroId, montoCentavos: c.montoCentavos, imprimir: c.imprimir })
      if (falla !== null) {
        audio.error()
        errorQR = falla
      }
      return
    }
    operandoQR = true
    pasandoAMano = b === 'manual'
    if (b === 'cancelar' || b === 'manual') cerradoPorCajero = `${c.ventaId}-${c.numero}`
    try {
      const r = await clienteQR[b]()
      if (b === 'manual') {
        if (r.estado === 'Aprobado') {
          if (cobroQR.estado.cobro !== null) cobroQR.respuesta(r)
          return
        }
        if (!abreCobroAMano({ medio: c.medio, estado: r.estado }, cuentasCobro.find((x) => x.id === r.cuentaCobroId))) {
          // Mercado Pago ya cerró la orden: se dice que no se cobró y la tarjeta se manda de nuevo al Point.
          cerradoPorCajero = ''
          pasandoAMano = false
          if (cobroQR.estado.cobro !== null) cobroQR.respuesta(r)
          else {
            audio.error()
            noCobradoQR = `No se cobró: ${r.mensaje || 'El cobro se canceló.'}`
          }
          return
        }
        cobroPrevio = null
        cobroQR.cerrar()
        await ticket.cargar()
        const aMano = { cuentaCobroId: r.cuentaCobroId, aviso: r.mensaje }
        if (c.medio === 'TRANSFERENCIA') manualTransferencia = { ...aMano, conCandidatas: c.candidatas.length > 0 }
        else if (c.medio === 'POINT') manualPoint = aMano
        else manualQR = aMano
        cobroPaso = 'selector'
        cobroAbierto = true
      } else if (cobroQR.estado.cobro !== null) {
        // Si el resultado ya llegó por /ws, la respuesta no lo reabre.
        cobroQR.respuesta(r)
      }
    } catch (e) {
      cerradoPorCajero = ''
      audio.error()
      errorQR = textoDeError(e)
      leerCobroQR()
    } finally {
      operandoQR = false
      pasandoAMano = false
    }
  }

  function avisarCobradaQR(c: CobroQR): void {
    const v = ticketDelQR?.ventaId === c.ventaId ? ticketDelQR : null
    audio.ok()
    deps.fijarVentaAviso(avisoCobroDigital(c, v, nombreCuenta(c.cuentaCobroId)))
    ticket.establecerVenta(null)
    deps.limpiarEntradaCodigo()
    void ticket.cargar()
  }

  // El número de ticket se guarda mientras dura la espera.
  let ticketDelQR: { ventaId: number; numeroTicket: number; totalCentavos: number; conParciales: boolean } | null = null
  let cobroPrevio: CobroQR | null = null
  const dedupeMarca = crearDedupeMarca()
  const candidatasVistas = crearCandidatasVistas()
  const candidatasLeidas: string[] = []

  /**
   * Los 4 $effect del cobro. Se llaman desde el <script> de CajaPC en el mismo lugar relativo que antes
   * (después de los de carga, conexión, foco y espera), así el orden de creación no cambia.
   */
  function crearEfectos(): void {
    $effect(() => {
      const v = ticket.estado.venta
      if (v !== null && esperaQR?.ventaId === v.id) {
        ticketDelQR = {
          ventaId: v.id,
          numeroTicket: v.numeroTicket,
          totalCentavos: v.totalFinalCentavos,
          conParciales: (v.pagosParciales ?? []).some((p) => p.pasadoManual !== true),
        }
      }
    })

    // Cada cambio de estado del intento se atiende una vez, venga de la API o de /ws.
    $effect(() => {
      const c = esperaQR
      if (!dedupeMarca.cambio(c)) return
      untrack(() => {
        const previo = cobroPrevio
        cobroPrevio = c
        if (c === null) {
          errorQR = null
          // Se cerró con el pago pendiente (p. ej. al reconectar): se relee el
          // ticket; si ya no está, se cobró.
          if (previo !== null && botonesDe(previo).includes('verificar')) void revisarCierre(previo)
          return
        }
        cobroAbierto = false
        switch (accionCobro(c, cerradoPorCajero)) {
          case 'reabrir-parcial':
            // Un tramo aprobado que deja resto: se vuelve al cobro por el restante (RF-06).
            cobroPrevio = null
            cobroQR.cerrar()
            void reabrirCobroParcial()
            break
          case 'recargar-ticket':
            cobroPrevio = null
            cobroQR.cerrar()
            void ticket.cargar()
            break
          case 'avisar-cobrada':
            cobroPrevio = null
            avisarCobradaQR(c)
            cobroQR.cerrar()
            break
          case 'cancelado-aviso':
            cobroPrevio = null
            cobroQR.cerrar()
            void volverDeEspera(c.ventaId).then(() => (noCobradoQR = `No se cobró: ${c.mensaje || 'El cobro se canceló.'}`))
            audio.error()
            break
          case 'cancelado-mudo':
            cobroPrevio = null
            cobroQR.cerrar()
            void volverDeEspera(c.ventaId)
            break
          case 'volver-error':
            audio.error()
            void ticket.cargar()
            break
          case 'ninguna':
            break
        }
      })
    })

    // Suena cuando aparece una transferencia candidata nueva (RF-08).
    // La primera vez que se ve un cobro (p. ej. tras F5) las candidatas ya guardadas no suenan.
    $effect(() => {
      const c = esperaQR
      untrack(() => {
        if (candidatasVistas.alVer(c)) audio.ok()
      })
    })

    // El aviso de /ws no trae el nombre de quien pagó ni «ya facturada»: se piden al servidor (ADR 0113).
    $effect(() => {
      const c = esperaQR
      if (c === null || c.medio !== 'TRANSFERENCIA' || c.candidatas.length === 0) return
      const clave = `${c.ventaId}-${c.numero}-${c.candidatas.map((k) => k.id).join(',')}`
      if (candidatasLeidas.includes(clave)) return
      untrack(() => leerCobroQR(() => candidatasLeidas.push(clave)))
    })

    // Cada aviso de pago suena una vez (D1, D6).
    $effect(() => {
      void cobroQR.estado
      untrack(() => {
        if (cobroQR.hayAvisosNuevos()) audio.error()
      })
    })
  }

  async function entenderPagoQR(intentoId: number): Promise<void> {
    try {
      cobroQR.entendido(await clienteQR.entendido(intentoId), intentoId)
    } catch (e) {
      audio.error()
      deps.fijarAviso(textoDeError(e))
    }
  }

  // Lo que queda por cobrar después del tramo en espera (aritmética entera).
  function restoTrasTramo(c: CobroQR): number {
    const v = ticket.estado.venta
    if (v === null || v.id !== c.ventaId) return 0
    const falta = v.restanteCentavos ?? v.totalFinalCentavos
    return Math.max(0, falta - (c.montoCentavos - c.recargoCentavos))
  }

  /** Los otros pagos que ya se cargaron, para la espera («Efectivo $2.000 ya anotado»). */
  const anotadoEn = (c: CobroQR): string => textoAnotado(verPlan(c.ventaId))

  // «Cargar a mano» abre el cobro por su cuenta: el aviso de que se canceló la orden no lo abre otra vez.
  let pasandoAMano = false
  /** El pago no entró: con otros ya anotados se vuelve al cobro como estaba; si no, al ticket. */
  async function volverDeEspera(ventaId: number): Promise<void> {
    if (pasandoAMano || textoAnotado(verPlan(ventaId)) === '') await ticket.cargar()
    else await reabrirCobroParcial()
  }

  async function reabrirCobroParcial(): Promise<void> {
    // Modal de cobro desde el primer instante: la lectura se ignora (RN-15).
    reabriendoCobro = true
    try {
      await ticket.cargar()
      await recargarCuentas(false)
      let v = ticket.estado.venta
      if (v === null || !puedeAbrirCobro(v)) {
        await ticket.cargar()
        v = ticket.estado.venta
      }
      if (cobroAbierto) return
      if (v === null || !puedeAbrirCobro(v)) {
        audio.error()
        deps.fijarAviso(avisoReaperturaFallida(v))
        return
      }
      abrirModalCobroParcial()
    } finally {
      reabriendoCobro = false
    }
  }

  function abrirModalCobroParcial(): void {
    deps.fijarAviso(null)
    deps.fijarVentaAviso(null)
    manualQR = null
    manualTransferencia = null
    manualPoint = null
    noCobradoQR = null
    medioInicial = null
    cuentaInicial = null
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    cobroAbierto = true
  }

  async function revisarCierre(c: CobroQR): Promise<void> {
    await ticket.cargar()
    if (ticket.estado.venta === null && ticket.estado.error === null) avisarCobradaQR(c)
  }

  return {
    get cuentas() { return cuentasCobro },
    get transferenciaHabilitada() { return transferenciaHabilitada },
    get qrHabilitado() { return qrHabilitado },
    get tarjetaHabilitada() { return tarjetaHabilitada },
    get medioInicial() { return medioInicial },
    get cuentaInicial() { return cuentaInicial },
    get abierto() { return cobroAbierto },
    set abierto(v: boolean) { cobroAbierto = v },
    get reabriendo() { return reabriendoCobro },
    get paso() { return cobroPaso },
    set paso(v: PasoCobro) { cobroPaso = v },
    get enCampoTexto() { return cobroEnCampoTexto },
    set enCampoTexto(v: boolean) { cobroEnCampoTexto = v },
    get qrIntegrado() { return qrIntegrado },
    get pointIntegrado() { return pointIntegrado },
    get operandoQR() { return operandoQR },
    get errorQR() { return errorQR },
    get noCobradoQR() { return noCobradoQR },
    set noCobradoQR(v: string | null) { noCobradoQR = v },
    get manualQR() { return manualQR },
    get manualTransferencia() { return manualTransferencia },
    get manualPoint() { return manualPoint },
    get espera() { return esperaQR },
    get abriendo() { return abriendoCobro },
    get codigoError() { return codigoErrorCobro },
    crearEfectos,
    cargarIntegrados,
    leerCobroQR,
    cargarCuentasCobro,
    get cuentasCargadas() { return cuentasCargadas },
    recargarCuentas,
    abrirModalCobro,
    cerrarModalCobro,
    alConfirmarCobro,
    pedirQR,
    pedirTransferencia,
    soltarTransferencia,
    pedirPoint,
    confirmarTransferencia,
    accionQR,
    entenderPagoQR,
    restoTrasTramo,
    anotadoEn,
  }
}

export type CobroCaja = ReturnType<typeof crearCobroCaja>
