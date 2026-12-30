// Cobro de la caja: cuentas, apertura/cierre/confirmación, QR, transferencia y Point, reapertura parcial
// y aviso de pago (RF-06, RF-08, RF-53, RF-77, RN-03, RN-15, CP-05, CP-36). T-DIS-01 Tanda 4b.
// Es una fábrica: se instancia UNA vez en CajaPC.svelte, en el <script> (los $effect necesitan el
// dueño del componente). Se usa el objeto devuelto con sus getters; nunca se desestructura.
import { textoAnotado, tomarPlan, verPlan, vuelveAlCobro } from '../lib/planCobro'
import { untrack } from 'svelte'
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import { AVISO_COBRO_SIN_RESPUESTA, cuentasParaMedio, FALLO_EN_DUDA, FALLO_SIN_ANOTAR, FALLO_SIN_COBRAR, mensajeErrorFiscal, type MedioPago, type PagoParcialCobro } from '../lib/cobro'
import { botonesDe, crearClienteCobroQR, usaPointIntegrado, type BotonQR, type CobroQR, type PedidoPoint, type PedidoQR } from '../lib/cobroQR'
import { errorAlCancelar } from '../lib/estadoVisualEspera'
import {
  abreCobroAMano, accionCobro, AVISO_SEGUNDO_ESC, avisoCobroDigital, crearCandidatasVistas, crearDedupeMarca, escEnEspera, guardarUltimoPedido, leerUltimoPedido, montoCobroManual, pedidoConPin, pedidoDeNuevo,
  PLAZO_SEGUNDO_ESC_MS, type EscArmado, type UltimoPedidoCobro,
} from '../lib/cobroCajaPuro'
import { LINEA_PIN, esErrorDePin, lineaPinCobroManual, resultadoErrorPin } from '../lib/ventanaPin'
import { ventanaPin } from './ventanaPin.svelte'
import { transferenciaRepetida } from './transferenciaRepetida.svelte'
import { parecidasDe, type TransferenciaParecida } from '../lib/transferenciaRepetida'
import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
import { avisoReaperturaFallida, puedeAbrirCobro, type PedidoCobrar } from '../lib/ticket'
import type { PasoCobro } from '../lib/listaMedios'
import { cobroQR } from './cobroQR.svelte'
import { cobrosRecibidos } from './cobrosRecibidos.svelte'
import { api } from './sesion.svelte'
import { clienteTicket, ticket } from './ticket.svelte'
import { facturaPedidaDe, mediosDeLaVenta, type DatosUltimaVenta } from '../lib/ultimaVenta'

/** El ticket de la pantalla ya no es el del servidor (cambió, o se cobró o canceló en otra pestaña): se relee. */
const TICKET_CAMBIADO = new Set(['ticket_modificado', 'ticket_vacio'])
const AVISO_TICKET_CERRADO = 'Ese ticket ya no está abierto y no se cobró desde acá. Buscalo en Ventas o en Tickets en espera.'
const AVISO_TICKET_VACIO = 'El ticket quedó sin productos. No se cobró nada.'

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
  /** El aviso que está en la caja: el de «No llegó la respuesta» no lo borra abrir otro cobro (N-34). */
  avisoActual?(): string | null
  fijarVentaAviso(aviso: AvisoVentaCobrada | null): void
  /** Vacía el texto del campo Código (estado). */
  limpiarEntradaCodigo(): void
  /** Vacía el campo Código en el DOM y le da el foco. */
  vaciarYEnfocarCodigo(): void
  /** Abre la ventana de Ventas (para ver si un cobro sin respuesta quedó hecho, F-006). */
  abrirVentas(): void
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
      if (!hayAvisoDeDuda()) deps.fijarAviso(null)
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

  /** RN-03 (T-NUE-154): pregunta si es la misma transferencia. Devuelve lo visto si se dijo que es otra; si no, null. */
  async function esOtraTransferencia(parecidas: TransferenciaParecida[], montoCentavos: number | null): Promise<string[] | null> {
    return (await transferenciaRepetida.preguntar({ parecidas, montoCentavos })) ? parecidas.map((p) => p.clave) : null
  }

  /** El importe que se repite; con varias transferencias en el pedido no se sabe cuál es. */
  function montoRepetido(pedido: PedidoCobrar): number | null {
    const t = pedido.pagos.filter((p) => p.medio === 'TRANSFERENCIA')
    return t.length === 1 ? t[0].montoCentavos : null
  }

  const nombreCuenta = (id: number | null | undefined): string => cuentasCobro.find((c) => c.id === id)?.nombre ?? ''

  /** Un solo medio digital en el pedido (una venta mixta o fiada muestra el aviso de siempre). */
  function digitalDe(ventaId: number, pedido: PedidoCobrar): Pick<AvisoVentaCobrada, 'digital'> {
    const [p, ...resto] = pedido.pagos
    if (p === undefined || resto.length > 0) return {}
    if (p.medio !== 'QR' && p.medio !== 'TARJETA' && p.medio !== 'TRANSFERENCIA') return {}
    return { digital: { ventaId, medio: p.medio, cuenta: nombreCuenta(p.cuentaCobroId), automatico: false } }
  }

  const hayAvisoDeDuda = (): boolean => deps.avisoActual?.() === AVISO_COBRO_SIN_RESPUESTA

  async function alConfirmarCobro(confirmado: PedidoCobrar): Promise<boolean> {
    const totalPrevio = ticket.estado.venta?.totalFinalCentavos ?? 0
    const clientePrevio = ticket.estado.venta?.cliente?.nombre ?? null
    const ventaId = ticket.estado.venta?.id ?? null
    // N-31: el pedido dice de qué venta es; también el que se reenvía con el PIN.
    // M6: y con qué total a la vista se confirmó.
    let pedido: PedidoCobrar = ventaId === null ? confirmado : { ...confirmado, ventaId, totalCentavos: totalPrevio }
    const soltadosAntes = cobrosSoltados
    let res = await ticket.cobrar(pedido)
    // El cajero dejó de esperar esta respuesta (F-006): un error tardío no abre nada; un cobro hecho sí se anuncia.
    const tarde = cobrosSoltados !== soltadosAntes
    if (res === null && tarde) return false
    // Primero «¿es la misma?» y después el PIN. Vuelve a preguntar si mientras tanto apareció otro cobro igual.
    while (res === null) {
      const parecidas = ticket.estado.parecidas
      if (parecidas !== null) {
        ticket.limpiarError()
        const vistas = await esOtraTransferencia(parecidas, montoRepetido(pedido))
        if (vistas === null) return false
        pedido = { ...pedido, transferenciasVistas: vistas }
        res = await ticket.cobrar(pedido)
        if (res === null && cobrosSoltados !== soltadosAntes) return false
      } else if (ticket.estado.codigoError === 'pin_requerido') {
        res = await cobrarConPin(pedido)
        if (res === null && ticket.estado.parecidas === null) break
      } else break
    }
    if (res === null) {
      const codigo = ticket.estado.codigoError
      // Sin conexión el pedido pudo llegar igual: el aviso queda en la caja, también cuando la conexión vuelve.
      if (codigo === 'sin_conexion') {
        avisoIncierto = true
        deps.fijarAviso(AVISO_COBRO_SIN_RESPUESTA)
      }
      // El cobro del que se salió sí había entrado: «no hay nada que cobrar» con los productos a la vista invita a
      // cargarlos y cobrar otra vez. Se relee el ticket y se manda a mirar Ventas.
      else if (ventaSoltada !== null && ventaSoltada === ventaId && (codigo === 'ticket_vacio' || codigo === 'ticket_modificado')) {
        revisarEnVentas()
        await ticket.cargar()
      }
      else if (codigo === 'error_interno') await aclararFallo(ventaId, pedido)
      // N-31, M6: el pedido era de un ticket que ya no es el de la caja, o que cambió. Se relee para mostrar el que hay; el
      // mensaje queda y no se cobra solo.
      else if (codigo !== null && TICKET_CAMBIADO.has(codigo)) {
        const texto = ticket.estado.error
        await ticket.cargar()
        if (!cerrarSiEsOtroTicket(ventaId) && ticket.estado.error === null) {
          ticket.estado.error = texto
          ticket.estado.codigoError = codigo
        }
      }
      return false
    }
    if (tarde || avisoIncierto || hayAvisoDeDuda()) deps.fijarAviso(null)
    avisoIncierto = false
    ventaSoltada = null
    cobrosRecibidos.releerTrasCobro() // el cobro pudo usar uno recibido o cerrar el ticket que esperaba
    deps.fijarVentaAviso({
      numeroTicket: res.venta.numeroTicket,
      totalCentavos: res.venta.totalFinalCentavos || totalPrevio,
      vueltoCentavos: res.vueltoCentavos,
      tuvoEfectivo: res.pagos.some((p) => p.medio === 'EFECTIVO'),
      soloEfectivo: res.pagos.length > 0 && res.pagos.every((p) => p.medio === 'EFECTIVO'),
      efectivoRecibidoCentavos: res.efectivoRecibidoCentavos,
      // La respuesta trae todos los pagos de la venta, también los que ya había cobrado Mercado Pago.
      medios: mediosDeLaVenta(undefined, res.pagos),
      fiadoA: res.pagos.some((p) => p.medio === 'FIADO') ? (res.venta.cliente?.nombre ?? clientePrevio) : null,
      imprimir: res.imprimir,
      ...digitalDe(res.venta.id, pedido),
      ...facturaPedidaDe(res.venta, digitalDe(res.venta.id, pedido).digital !== undefined, mediosDeLaVenta(undefined, res.pagos)),
    })
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    deps.limpiarEntradaCodigo()
    deps.vaciarYEnfocarCodigo()
    return true
  }

  /**
   * Releído, el ticket que se cobraba ya no está (se cobró, se canceló o fue a espera en otra pestaña) o quedó vacío: se
   * cierra el cobro y se avisa en la caja. También si ahora hay otro: el documento, la cuenta y los pagos anotados en la
   * ventana son del cliente anterior.
   */
  function cerrarSiEsOtroTicket(ventaId: number | null): boolean {
    const v = ticket.estado.venta
    if (ticket.estado.error !== null || (v !== null && v.id === ventaId && v.items.length > 0)) return false
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    audio.error()
    deps.fijarAviso(v !== null && v.id === ventaId ? AVISO_TICKET_VACIO : AVISO_TICKET_CERRADO)
    return true
  }

  /**
   * El servidor falló al cobrar (U-100). «No se cobró nada» solo se dice si al releerlo sigue abierto el mismo ticket
   * y sin nada cobrado; ante la duda se manda a mirar Ventas.
   */
  async function aclararFallo(ventaId: number | null, pedido: PedidoCobrar): Promise<void> {
    ticket.estado.error = FALLO_EN_DUDA
    const v = await clienteTicket.obtener().catch(() => null)
    const sinCobrar = v !== null && v.id === ventaId && v.estado === 'EnCurso' && (v.pagosParciales ?? []).length === 0
    // Con tarjeta o transferencia a mano el cliente ya pagó afuera: la venta no quedó anotada, pero la plata puede estar.
    const soloCaja = pedido.pagos.every((p) => p.medio === 'EFECTIVO' || p.medio === 'FIADO')
    // Si mientras tanto se cargó otra cosa o se cobró de nuevo, lo que dice la pantalla ya no es de este fallo.
    if (sinCobrar && ticket.estado.error === FALLO_EN_DUDA) ticket.estado.error = soloCaja ? FALLO_SIN_COBRAR : FALLO_SIN_ANOTAR
  }

  // F-006: si la respuesta del cobro no vuelve, el cajero puede dejar de esperarla. El pedido NO se corta (el backend
  // puede estar terminándolo) y nada se cobra de nuevo solo: se relee el ticket y se abre Ventas para mirar.
  let cobrosSoltados = 0
  /** La venta del cobro del que se salió sin respuesta, hasta que un cobro vuelva bien. */
  let ventaSoltada: number | null = null
  /** El aviso de duda lo dejó un cobro que falló por la conexión: el cobro siguiente que sale bien lo saca. */
  let avisoIncierto = false
  /** Cierra el cobro y abre Ventas con el aviso de duda. El aviso va después de abrir Ventas, que saca el que hubiera. */
  function revisarEnVentas(): void {
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    deps.abrirVentas()
    deps.fijarAviso(AVISO_COBRO_SIN_RESPUESTA)
  }
  async function soltarCobro(): Promise<void> {
    const venta = ticket.estado.venta?.id ?? null
    if (!ticket.soltarCobro()) return
    cobrosSoltados++
    ventaSoltada = venta
    // Ventas y el aviso no esperan a releer el ticket: si el sistema no contesta, esa lectura tampoco vuelve.
    revisarEnVentas()
    await ticket.cargar()
  }

  /** Volvió la conexión: el código del último pedido que falló por no tenerla ya no dice nada (F-021). */
  function alVolverLaConexion(): void {
    if (ultimoCodigoQR === 'sin_conexion') ultimoCodigoQR = null
  }

  function textoDeError(e: unknown): string {
    ultimoCodigoQR = e instanceof ErrorApi ? e.codigo : null
    return e instanceof ErrorApi ? mensajeErrorFiscal(e.codigo, e.message) : MENSAJE_GENERICO
  }

  /** El pedido dice de qué venta es (N-39); «Cobrar de nuevo» ya trae la del cobro que repite. */
  const conVenta = <P extends PedidoQR>(p: P): P => {
    const v = ticket.estado.venta
    const id = p.ventaId ?? v?.id
    if (id === undefined) return p
    return { ...p, ventaId: id, ...(v?.id === id ? { totalCentavos: v.totalFinalCentavos } : {}) }
  }

  async function falloDeInicio(e: unknown): Promise<string> {
    // N-39, como N-31: el pedido era de un ticket que ya no es el de la caja. Se relee para mostrar el que hay.
    if (e instanceof ErrorApi && TICKET_CAMBIADO.has(e.codigo)) {
      const ventaId = ticket.estado.venta?.id ?? null
      await ticket.cargar()
      cerrarSiEsOtroTicket(ventaId)
    }
    // La orden pudo quedar creada aunque se haya perdido la respuesta.
    else leerCobroQR()
    return textoDeError(e)
  }

  // Lo que el cajero confirmó en el último pedido que salió bien («Cobrar igual», el documento): «Cobrar de nuevo» lo
  // repite, porque desde la espera no hay cómo confirmarlo otra vez (F-005). Para que también valga tras recargar la
  // página (N-36) queda en sessionStorage sin el documento del cliente: ese ya lo guarda la venta (ADR 0137).
  let ultimoPedido: UltimoPedidoCobro | null = leerUltimoPedido()
  function recordarPedido(c: CobroQR, p: PedidoQR | PedidoPoint): void {
    ultimoPedido = {
      ventaId: c.ventaId,
      cuentaCobroId: p.cuentaCobroId,
      ...(p.receptor !== undefined ? { receptor: p.receptor } : {}),
      ...(p.rubrosConfirmados !== undefined ? { rubrosConfirmados: p.rubrosConfirmados } : {}),
    }
    guardarUltimoPedido(ultimoPedido)
  }

  async function pedirQR(p: PedidoQR): Promise<string | null> {
    if (operandoQR) return null
    operandoQR = true
    errorQR = null
    ultimoCodigoQR = null
    noCobradoQR = null
    try {
      const c = await clienteQR.iniciar(conVenta(p))
      recordarPedido(c, p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      return await falloDeInicio(e)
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
      const c = await clienteQR.iniciarTransferencia(conVenta(p))
      recordarPedido(c, p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      return await falloDeInicio(e)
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
      const c = await clienteQR.iniciarCobroPoint(conVenta(p))
      recordarPedido(c, p)
      cobroAbierto = false
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      cobroQR.respuesta(c)
      return null
    } catch (e) {
      return await falloDeInicio(e)
    } finally {
      operandoQR = false
    }
  }

  async function confirmarTransferencia(pagoId: number, vistas: string[] = []): Promise<void> {
    if (operandoQR || transferenciaRepetida.abierta || ventanaPin.abierta) return
    operandoQR = true
    errorQR = null
    let parecidas: TransferenciaParecida[] | null = null
    let faltaPin = false
    try {
      const r = await clienteQR.confirmarTransferencia(pagoId, vistas)
      if (cobroQR.estado.cobro !== null) cobroQR.respuesta(r)
    } catch (e) {
      parecidas = parecidasDe(e)
      faltaPin = e instanceof ErrorApi && e.codigo === 'pin_requerido'
      audio.error()
      if (parecidas !== null || faltaPin) return
      errorQR = textoDeError(e)
      leerCobroQR()
    } finally {
      operandoQR = false
      if (parecidas !== null) void preguntarYConfirmar(pagoId, parecidas)
      else if (faltaPin) confirmarConPin(pagoId, vistas)
    }
  }

  /** RN-23: la transferencia puede ser de otro pago que espera que el Dueño elija. Se confirma lo mismo, con su PIN. */
  function confirmarConPin(pagoId: number, vistas: string[]): void {
    const c = cobroQR.estado.cobro
    if (c === null) return
    ventanaPin.pedir({
      para: '',
      que: '',
      linea: LINEA_PIN.transferenciaDeOtro,
      enviar: async (pin) => {
        const sigue = cobroQR.estado.cobro
        if (operandoQR || sigue?.ventaId !== c.ventaId || sigue.numero !== c.numero) return { listo: true }
        operandoQR = true
        try {
          cobroQR.respuesta(await clienteQR.confirmarTransferencia(pagoId, vistas, pin))
        } catch (e) {
          if (e instanceof ErrorApi && esErrorDePin(e.codigo)) return resultadoErrorPin(e.codigo, e.message)
          audio.error()
          const parecidas = parecidasDe(e)
          if (parecidas !== null) void preguntarYConfirmar(pagoId, parecidas)
          else {
            errorQR = textoDeError(e)
            leerCobroQR()
          }
        } finally {
          operandoQR = false
        }
        return { listo: true }
      },
    })
  }

  async function preguntarYConfirmar(pagoId: number, parecidas: TransferenciaParecida[]): Promise<void> {
    const c = cobroQR.estado.cobro
    if (c === null) return
    const otra = await esOtraTransferencia(parecidas, c.montoCentavos)
    const sigue = cobroQR.estado.cobro
    if (otra !== null && sigue?.ventaId === c.ventaId && sigue.numero === c.numero) await confirmarTransferencia(pagoId, otra)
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

  // Esc en la espera (U-063, decisión D10 a): en la transferencia el primero avisa y el segundo cancela.
  let escArmado: EscArmado | null = null
  let relojEsc: ReturnType<typeof setTimeout> | undefined
  /** El aviso y el segundo Esc van juntos: nunca queda uno sin el otro. */
  function desarmarEsc(): void {
    clearTimeout(relojEsc)
    escArmado = null
    if (errorQR === AVISO_SEGUNDO_ESC) errorQR = null
  }
  function escEnLaEspera(): void {
    const c = cobroQR.estado.cobro
    if (c === null || operandoQR) return
    const r = escEnEspera(c, escArmado, Date.now())
    desarmarEsc()
    if (r.accion === 'avisar') {
      audio.error()
      escArmado = r.armado
      errorQR = AVISO_SEGUNDO_ESC
      // Vencido el plazo el aviso se va: ya no es cierto que el Esc siguiente cancele.
      relojEsc = setTimeout(desarmarEsc, PLAZO_SEGUNDO_ESC_MS + 1)
      return
    }
    void accionQR(r.accion)
  }

  async function accionQR(b: BotonQR): Promise<void> {
    const c = cobroQR.estado.cobro
    if (c === null || operandoQR) return
    desarmarEsc()
    errorQR = null
    if (b === 'volver') {
      cobroQR.cerrar()
      if (vuelveAlCobro(verPlan(c.ventaId), hayParteCobrada(c.ventaId))) void reabrirCobroParcial()
      return
    }
    if (b === 'otro') {
      const pedido = { ...pedidoDeNuevo(c, ultimoPedido), ventaId: c.ventaId }
      const falla = await ('cuotas' in pedido ? pedirPoint(pedido) : c.medio === 'TRANSFERENCIA' ? pedirTransferencia(pedido) : pedirQR(pedido))
      if (falla !== null && ultimoCodigoQR !== null && TICKET_CAMBIADO.has(ultimoCodigoQR)) {
        // M6: «Cobrar de nuevo» repite el monto del intento, que ya no es el del ticket: se vuelve a la caja, con el total
        // que hay, a cobrar desde ahí.
        cobroPrevio = null
        cobroQR.cerrar()
        if (ticket.estado.venta?.id === c.ventaId) {
          audio.error()
          deps.fijarAviso(falla)
        }
      } else if (falla !== null) {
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
          else if (r.sinConfirmar === true) leerCobroQR()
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
      errorQR = b === 'cancelar' ? errorAlCancelar(textoDeError(e), c.medio) : textoDeError(e)
      leerCobroQR()
    } finally {
      operandoQR = false
      pasandoAMano = false
    }
  }

  function avisarCobradaQR(c: CobroQR): void {
    const v = ticketDelQR?.ventaId === c.ventaId ? ticketDelQR : null
    audio.ok()
    // N-34: ya hay un cobro bueno: la duda del anterior se va.
    if (hayAvisoDeDuda()) deps.fijarAviso(null)
    avisoIncierto = false
    ventaSoltada = null
    deps.fijarVentaAviso(avisoCobroDigital(c, v, nombreCuenta(c.cuentaCobroId)))
    ticket.establecerVenta(null)
    deps.limpiarEntradaCodigo()
    void ticket.cargar()
  }

  // El número de ticket se guarda mientras dura la espera.
  let ticketDelQR: { ventaId: number; numeroTicket: number; totalCentavos: number; conParciales: boolean; parciales: PagoParcialCobro[] } | null = null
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
          parciales: v.pagosParciales ?? [],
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
        // La espera cambió de estado o terminó sola (otra pantalla, /ws): la pregunta ya no vale.
        if (previo !== null && transferenciaRepetida.abierta) transferenciaRepetida.esLaMisma()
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
          case 'cancelado-sin-confirmar':
            // Lo dice y lo hace sonar «revisá en Mercado Pago» (`sinVenta`); se relee por si no llegó por /ws.
            cobroPrevio = null
            cobroQR.cerrar()
            void volverDeEspera(c.ventaId)
            leerCobroQR()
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
    if (pasandoAMano || !vuelveAlCobro(verPlan(ventaId), hayParteCobrada(ventaId))) await ticket.cargar()
    else await reabrirCobroParcial()
  }

  /** Esa venta ya tiene una parte cobrada (las pasadas a mano sin terminar no cuentan). */
  function hayParteCobrada(ventaId: number): boolean {
    const v = ticket.estado.venta
    return v !== null && v.id === ventaId && (v.pagosParciales ?? []).some((p) => p.pasadoManual !== true)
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
    soltarCobro,
    alVolverLaConexion,
    escEnLaEspera,
    pedirQR,
    pedirTransferencia,
    soltarTransferencia,
    pedirPoint,
    confirmarTransferencia,
    accionQR,
    entenderPagoQR,
    restoTrasTramo,
    anotadoEn,
    /** Fin de un cobro integrado (lo llaman los efectos; a la vista para las pruebas, donde no corren). */
    avisarCobradaQR,
  }
}

export type CobroCaja = ReturnType<typeof crearCobroCaja>
