// Operaciones de la caja: fondo de apertura, tickets en espera (pausar/retomar), cliente y cobro de
// cuenta, cancelar ticket, ajuste, seña/envase, factura C, cierre Z y consultor de precios
// (RF-19, RF-20, RF-30, RF-33, RN-21, CP-45). T-DIS-01 Tanda 4c.
// Es una fábrica: se instancia UNA vez en CajaPC.svelte. Se usa el objeto devuelto con sus getters;
// nunca se desestructura. Las decisiones puras están en lib/operacionesCajaPuro.
import type { ModoModalSenaEnvase } from '../lib/modalesDinero'
import { MENSAJE_GENERICO } from '../lib/api'
import { esCodigoConsultor, mensajeConsultor, productoDeFila, type OrigenConsulta, type ProductoConsultado } from '../lib/busqueda'
import type { ResultadoCierreZ } from '../lib/cajaApi'
import { buscaDirecto } from '../lib/cobroQR'
import type { CobroRecibido } from '../lib/cobrosRecibidos'
import { textoTicketsEnEspera } from '../lib/cierre'
import { AVISO_DEVOLUCION_REPETIDA, type ResultadoDevolucion } from '../lib/devolucionesApi'
import {
  avisoFacturaSinTicket,
  avisoSenaEnvaseDevuelta,
  decidirCancelacion,
  resolverErrorFondo,
  validarAjuste,
  validarFondo,
} from '../lib/operacionesCajaPuro'
import { textoTicketEnEspera } from '../lib/ticketEsperando'
import type { PedidoAgregarAjuste, PedidoAgregarSenaEnvase, TipoAjuste } from '../lib/ticket'
import { clienteBusqueda } from './busqueda.svelte'
import { cobrosRecibidos } from './cobrosRecibidos.svelte'
import { consultorNombre } from './consultorNombre.svelte'
import { descarteEspera } from './descarteEspera.svelte'
import type { CobroCaja } from './cobroCaja.svelte'
import type { EntradaCaja } from './entradaCaja.svelte'
import { espera } from './espera.svelte'
import type { ModalesCaja } from './modalesCaja.svelte'
import { notasTurno } from './notasTurno.svelte'
import { ticket } from './ticket.svelte'
import { turno } from './turno.svelte'

export interface DepsOperacionesCaja {
  audio: { error(): void }
  modales: ModalesCaja
  entrada: EntradaCaja
  cobro: CobroCaja
  /** Espera a que la cola de lecturas termine lo que tiene. */
  esperarLecturas(): Promise<void>
  /** Vacía el campo Código en el DOM (sin foco). */
  vaciarCampoCodigo(): void
  /** Foco directo en Código, sin mirar modales. */
  enfocarCodigo(): void
  /** Foco en Código (o Buscar) solo si no hay modal. */
  enfocarCampo(): void
  /** La tecla de «Tickets en espera» vigente. */
  teclaVerEspera?(): string
}

export function crearOperacionesCaja(deps: DepsOperacionesCaja) {
  const { audio, modales, entrada, cobro } = deps

  // Apertura de turno (T-PC1-09).
  let textoFondo = $state('')
  let errorFondo: string | null = $state(null)

  let operandoEspera = $state(false)

  // Consultor de precios V (T-PC1-13, RF-30): no toca el ticket.
  let consultorCodigo = $state('')
  let consultorProducto: ProductoConsultado | null = $state(null)
  let consultorError: string | null = $state(null)
  let consultorCargando = $state(false)
  let consultorRespuesta: { codigo: string; marca: number } | null = $state(null)
  let consultaVigente = 0

  // Cliente asignado al ticket (T-PC1-15).
  let clienteError: string | null = $state(null)

  function abrirModalFondo(): void {
    textoFondo = ''
    errorFondo = null
    modales.avisoCaja = null
    modales.fondoAbierto = true
  }

  function cerrarModalFondo(): void {
    if (turno.estado.enviando) return
    modales.fondoAbierto = false
    errorFondo = null
  }

  async function confirmarFondo(): Promise<void> {
    if (turno.estado.enviando) return
    const v = validarFondo(textoFondo)
    if (!v.ok) {
      errorFondo = v.mensaje
      return
    }
    errorFondo = null
    try {
      notasTurno.alAbrirTurno(await turno.abrir(v.centavos))
      modales.fondoAbierto = false
    } catch (e) {
      const r = resolverErrorFondo(e)
      if (r.tipo === 'turno_abierto') {
        modales.avisoCaja = r.aviso
        modales.fondoAbierto = false
      } else {
        errorFondo = r.mensaje
      }
    }
  }

  function abrirConsultor(): void {
    consultaVigente++
    consultorCodigo = ''
    consultorProducto = null
    consultorError = null
    consultorCargando = false
    consultorRespuesta = null
    consultorNombre.limpiar()
    modales.consultorAbierto = true
  }

  function cerrarConsultor(): void {
    consultaVigente++
    modales.consultorAbierto = false
    consultorCargando = false
    consultorNombre.limpiar()
  }

  async function consultarPrecio(codigo: string, origen: OrigenConsulta): Promise<void> {
    const mia = ++consultaVigente
    consultorCargando = true
    consultorError = null
    consultorProducto = null
    consultorNombre.limpiar()
    try {
      // T-DIS-04 (lienzo Precio): «Código o nombre»; un texto que no es código busca por nombre (sin turno).
      if (codigo.trim() !== '' && !esCodigoConsultor(codigo)) {
        const r = await clienteBusqueda.consultarNombre(codigo)
        if (mia !== consultaVigente) return
        if (r.resultados.length === 0) {
          audio.error()
          consultorError = 'No encontramos ese producto.'
        } else if (r.resultados.length === 1) consultorProducto = productoDeFila(r.resultados[0])
        else consultorNombre.fijar(codigo, r.resultados, r.hayMas)
        return
      }
      const p = await clienteBusqueda.consultarPrecio(codigo, origen)
      if (mia !== consultaVigente) return
      consultorNombre.origen = origen
      consultorProducto = p
    } catch (e) {
      if (mia !== consultaVigente) return
      audio.error()
      consultorError = mensajeConsultor(e)
    } finally {
      if (mia === consultaVigente) {
        consultorCargando = false
        consultorRespuesta = { codigo, marca: mia }
      }
    }
  }

  function abrirEspera(): void {
    if (operandoEspera || espera.estado.enviando) return
    modales.avisoCaja = null
    void espera.abrir()
  }

  function cerrarEspera(): void {
    if (operandoEspera || espera.estado.enviando) return
    // N1: con la pregunta de «Descartar» abierta, Esc vuelve a la lista.
    if (descarteEspera.pendiente !== null) return descarteEspera.cancelar()
    espera.cerrar()
  }

  /** Esc: si se está escribiendo la seña, la deja como estaba; si no, cierra. */
  function volverEspera(): void {
    if (operandoEspera || espera.estado.enviando) return
    if (descarteEspera.pendiente === null && espera.estado.editando !== null) return espera.dejarSena()
    cerrarEspera()
  }

  /** Después de pausar o retomar: el ticket nuevo arranca con la entrada limpia. */
  function limpiarTrasEspera(): void {
    entrada.entradaCodigo = ''
    deps.vaciarCampoCodigo()
    ticket.limpiarEntrada()
    ticket.cerrarAviso()
    modales.avisoCaja = null
    // El aviso de una transferencia dice si su ticket está en espera o abierto: eso acaba de cambiar.
    if (cobrosRecibidos.estado.avisosTicket.length > 0) cobrosRecibidos.releerTrasCobro()
    deps.enfocarCampo()
  }

  /**
   * Enter en «Tickets en espera» y su botón azul, que dice lo mismo (RF-02, propuesta 0138): guarda la seña que se está
   * escribiendo, guarda este ticket en espera o retoma el marcado. Sin nada marcado (la lista no cargó) no hace nada.
   */
  async function confirmarEspera(): Promise<void> {
    if (descarteEspera.pendiente !== null) return descarteEspera.confirmar()
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    if (typeof espera.estado.editando === 'number') return void (await espera.guardarSena())
    const marcado = espera.objetivo()
    if (marcado?.tipo === 'actual') return pausarTicket(marcado.id)
    if (marcado?.tipo === 'ticket') return retomarTicket(marcado.id)
  }

  /** F3; con `deLista`, el id de «Este ticket» en la ventana: guarda antes su seña y cierra la ventana. */
  async function pausarTicket(deLista?: number): Promise<void> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    operandoEspera = true
    modales.avisoCaja = null
    try {
      await deps.esperarLecturas()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      if (deLista !== undefined) {
        // Una lectura en curso pudo cambiar el ticket: solo se guarda el que se veía marcado.
        const ahora = espera.objetivo()
        if (!espera.estado.abierto || ahora?.tipo !== 'actual' || ahora.id !== deLista) return
        if (!(await espera.guardarSenaActual())) return
      }
      const ok = await espera.pausar()
      if (ok) {
        if (deLista !== undefined) espera.cerrar()
        limpiarTrasEspera()
      } else if (espera.estado.error) {
        modales.avisoCaja = espera.estado.error
      }
    } finally {
      operandoEspera = false
    }
  }

  async function retomarTicket(id: number): Promise<void> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    operandoEspera = true
    try {
      await deps.esperarLecturas()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      while (espera.estado.cargando && espera.estado.abierto) await new Promise((r) => setTimeout(r, 10))
      if (!espera.estado.abierto) return
      // El abierto pasa a espera solo: lo escrito en su seña va con él.
      if (!(await espera.guardarSenaActual())) return
      const ok = await espera.retomar(id)
      if (ok) limpiarTrasEspera()
    } finally {
      operandoEspera = false
    }
  }

  /** «Atender a otro mientras llega» (RF-08, propuesta 0128): cancela la búsqueda y deja el ticket en espera, todo junto. */
  async function atenderAOtro(): Promise<void> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    const cuentaId = cobro.espera?.cuentaCobroId
    operandoEspera = true
    modales.avisoCaja = null
    try {
      if (!(await cobro.soltarTransferencia())) return
      if (await espera.pausar()) {
        limpiarTrasEspera()
        modales.avisoLector = null // «Terminá el cobro antes de escanear»: ya se puede
        modales.avisarBien(textoTicketEnEspera(cobrosRecibidos.avisaCuenta(cuentaId), deps.teclaVerEspera?.() ?? 'Q'))
      } else if (espera.estado.error) modales.avisoCaja = espera.estado.error
    } finally {
      operandoEspera = false
    }
  }

  /**
   * «Retomar y cobrar» del aviso de transferencia (RF-80, propuesta 0128): si hace falta, primero deja en espera el actual,
   * y busca la transferencia en la cuenta donde entró. Si falta un dato o el total cambió, abre el cobro en Transferencia;
   * devuelve lo que falta, para mostrarlo ahí.
   */
  async function retomarYCobrar(recibido: Pick<CobroRecibido, 'id' | 'cuentaCobroId' | 'montoCentavos'>, id: number, dejarActual: boolean): Promise<string | null> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando || cobro.abriendo) return null
    const { cuentaCobroId, montoCentavos } = recibido
    let falta: string | null = null
    operandoEspera = true
    modales.avisoCaja = null
    try {
      await deps.esperarLecturas()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      if (!((!dejarActual || (await espera.pausar())) && (await espera.retomar(id)))) {
        if (espera.estado.error) modales.avisoCaja = espera.estado.error
        return null
      }
      cobrosRecibidos.cerrarAvisoTicket(recibido.id)
      limpiarTrasEspera()
      if (buscaDirecto(ticket.estado.venta, montoCentavos, cobro.qrIntegrado, cobro.cuentas.find((c) => c.id === cuentaCobroId))) {
        falta = await cobro.pedirTransferencia({ cuentaCobroId, montoCentavos, imprimir: null })
        if (falta === null) return null
      }
    } finally {
      operandoEspera = false
    }
    await cobro.abrirModalCobro('TRANSFERENCIA', cuentaCobroId)
    return falta
  }

  function abrirModalCliente(): void {
    if (modales.abierto) return
    modales.avisoCaja = null
    clienteError = null
    modales.clienteAbierto = true
  }

  function cerrarModalCliente(): void {
    if (ticket.estado.enviando) return
    modales.clienteAbierto = false
    clienteError = null
    ticket.limpiarError()
  }

  async function asignarClienteATicket(clienteId: number | null): Promise<void> {
    if (ticket.estado.enviando) return
    clienteError = null
    const ok = await ticket.asignarCliente(clienteId)
    if (ok) {
      modales.clienteAbierto = false
      clienteError = null
    } else {
      clienteError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  /** `clienteEspera`: abre en el cliente de una transferencia esperada. */
  async function abrirModalCobroCC(clienteEspera: number | null = null): Promise<void> {
    if (modales.abierto) return
    modales.avisoCaja = null
    await cobro.recargarCuentas(true)
    if (modales.abierto) return // mientras cargaba se abrió otro modal (Alt+W y enseguida R)
    modales.cobroCCEspera = clienteEspera
    modales.cobroCCAbierto = true
  }

  function cerrarModalCobroCC(): void {
    if (modales.operandoCobroCC) return
    modales.cobroCCAbierto = false
  }

  /** Alt+W cobró una cuenta: refresca el ticket si es de ese cliente. Lo dice la ventana «Cobro registrado». */
  async function alCobrarCC(res: { cliente: { id: number }; pago: { medio: string } }): Promise<void> {
    cobrosRecibidos.releerTrasCobro()
    await ticket.refrescarSiCliente(res.cliente.id)
  }

  // RF-10: tecla C y botón «Ticket / Factura». El backend es quien decide (CUIT listo, ticket abierto).
  async function alternarFacturaTicket(): Promise<void> {
    const aviso = avisoFacturaSinTicket(ticket.estado.venta)
    if (aviso !== null) {
      modales.avisoCaja = aviso
      return
    }
    modales.avisoCaja = null
    await ticket.alternarFactura()
  }

  async function iniciarCancelacionTicket(): Promise<void> {
    if (cobro.abriendo || ticket.estado.enviando || operandoEspera) return
    await deps.esperarLecturas()
    while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
    if (modales.abierto) return
    const v = ticket.estado.venta
    const d = decidirCancelacion(v)
    if (d.tipo === 'sin_ticket') {
      audio.error()
      modales.avisoCaja = d.aviso
      return
    }
    if (d.tipo === 'cancelar_vacio') {
      const cancelada = await ticket.cancelar()
      if (cancelada !== null) {
        entrada.entradaCodigo = ''
        deps.vaciarCampoCodigo()
        modales.avisarBien({ titulo: 'Ticket cancelado.', texto: '', hecho: true })
        deps.enfocarCampo()
      }
      return
    }
    if (d.tipo === 'pago_parcial') {
      // Con una parte cobrada no se cancela: el backend explica cómo seguir.
      await ticket.cancelar()
      if (ticket.estado.error !== null) {
        modales.avisoCaja = ticket.estado.error
        ticket.limpiarError()
      }
      return
    }
    modales.avisoCaja = null
    ticket.limpiarError()
    modales.cancelarAbierto = true
  }

  function cerrarModalCancelar(): void {
    if (ticket.estado.enviando) return
    modales.cancelarAbierto = false
    ticket.limpiarError()
  }

  async function confirmarCancelacion(motivo: string): Promise<void> {
    const cancelada = await ticket.cancelar(motivo)
    if (cancelada !== null) {
      modales.cancelarAbierto = false
      entrada.entradaCodigo = ''
      deps.vaciarCampoCodigo()
      modales.avisarBien({ titulo: 'Ticket cancelado.', texto: '', hecho: true })
      deps.enfocarCodigo()
    }
  }

  // Z (RF-20, CP-45): la caja queda sin turno; los tickets en espera se cancelan (los que tienen plata cobrada pasan).
  function alCerrarZ(r: ResultadoCierreZ): void {
    modales.modalCaja = null
    modales.operandoCaja = false
    entrada.entradaCodigo = ''
    deps.vaciarCampoCodigo()
    modales.ultimaVentaAviso = null
    void turno.cargar()
    void espera.cargar() // el cierre cancela tickets: el contador tiene que bajar
    cobrosRecibidos.releerTrasCierre(r.facturasDeCobros?.pedidas ?? 0)
    modales.avisoCaja = textoTicketsEnEspera(r.ticketsEnEspera)
  }

  /** Al cerrar resultó que el turno ya estaba cerrado (se había cortado la respuesta): la caja se pone al día. */
  function alEncontrarTurnoCerrado(): void {
    modales.modalCaja = null
    modales.operandoCaja = false
    entrada.entradaCodigo = ''
    deps.vaciarCampoCodigo()
    modales.ultimaVentaAviso = null
    void turno.cargar()
    void espera.cargar()
    cobrosRecibidos.releerTrasCierre(0)
  }

  function avisarTicketEnCurso(): void {
    modales.abrirCierreBloqueado()
  }

  function abrirModalAjuste(tipo: TipoAjuste): void {
    if (modales.abierto) return
    const v = validarAjuste(ticket.estado.venta)
    if (!v.ok) {
      audio.error()
      modales.avisoCaja = v.aviso
      return
    }
    modales.avisoCaja = null
    ticket.limpiarError()
    modales.modalAjuste = tipo
  }

  function cerrarModalAjuste(): void {
    if (ticket.estado.enviando) return
    modales.modalAjuste = null
    ticket.limpiarError()
  }

  async function confirmarAjuste(pedido: PedidoAgregarAjuste): Promise<void> {
    const ok = await ticket.agregarAjuste(pedido)
    if (ok) {
      modales.modalAjuste = null
      deps.enfocarCampo()
    }
  }

  function abrirModalSenaEnvase(m: ModoModalSenaEnvase): void {
    if (modales.abierto) return
    modales.avisoCaja = null
    ticket.limpiarError()
    modales.modalSenaEnvase = m
  }

  function cerrarModalSenaEnvase(): void {
    if (ticket.estado.enviando || modales.operandoDevoluciones) return
    modales.modalSenaEnvase = null
    ticket.limpiarError()
  }

  async function confirmarAgregarSenaEnvase(pedido: PedidoAgregarSenaEnvase): Promise<void> {
    const ok = await ticket.agregarSenaEnvase(pedido)
    if (ok) {
      modales.modalSenaEnvase = null
      deps.enfocarCampo()
    }
  }

  function alDevolverSenaEnvase(res: ResultadoDevolucion): void {
    modales.modalSenaEnvase = null
    modales.operandoDevoluciones = false
    // Lo que se devolvió es una buena noticia (verde); que ya estaba devuelto, un aviso común.
    if (res.repetida) modales.avisoCaja = AVISO_DEVOLUCION_REPETIDA
    else modales.avisarBien({ titulo: avisoSenaEnvaseDevuelta(res.devolucion), texto: '', hecho: true })
    deps.enfocarCampo()
  }

  return {
    get textoFondo() { return textoFondo },
    set textoFondo(v: string) { textoFondo = v },
    get errorFondo() { return errorFondo },
    set errorFondo(v: string | null) { errorFondo = v },
    get operandoEspera() { return operandoEspera },
    get consultorCodigo() { return consultorCodigo },
    set consultorCodigo(v: string) { consultorCodigo = v },
    get consultorProducto() { return consultorProducto },
    get consultorError() { return consultorError },
    get consultorCargando() { return consultorCargando },
    get consultorRespuesta() { return consultorRespuesta },
    get clienteError() { return clienteError },
    abrirModalFondo,
    cerrarModalFondo,
    confirmarFondo,
    abrirConsultor,
    cerrarConsultor,
    consultarPrecio,
    abrirEspera,
    cerrarEspera,
    volverEspera,
    confirmarEspera,
    pausarTicket,
    retomarTicket,
    atenderAOtro,
    retomarYCobrar,
    abrirModalCliente,
    cerrarModalCliente,
    asignarClienteATicket,
    abrirModalCobroCC,
    cerrarModalCobroCC,
    alCobrarCC,
    alternarFacturaTicket,
    iniciarCancelacionTicket,
    cerrarModalCancelar,
    confirmarCancelacion,
    alCerrarZ,
    alEncontrarTurnoCerrado,
    avisarTicketEnCurso,
    abrirModalAjuste,
    cerrarModalAjuste,
    confirmarAjuste,
    abrirModalSenaEnvase,
    cerrarModalSenaEnvase,
    confirmarAgregarSenaEnvase,
    alDevolverSenaEnvase,
  }
}

export type OperacionesCaja = ReturnType<typeof crearOperacionesCaja>
