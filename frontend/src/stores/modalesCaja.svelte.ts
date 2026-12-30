// Banderas de los modales de la caja, `estado` para teclado/modalesCaja, abrir/cerrar los modales que son
// solo una bandera y los avisos de la pantalla (T-DIS-01 Tanda 4c; T-PC1-09, T-PC1-18, T-PC1-19, T-PC1-20).
// Es una fábrica: se instancia UNA vez en CajaPC.svelte. Se usa el objeto devuelto con sus getters;
// nunca se desestructura. La decisión de qué modal manda está en teclado/modalesCaja (tabla).
import type { ModoModalSenaEnvase } from '../lib/modalesDinero'
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import { LINEA_PIN, pinRequeridoDe } from '../lib/ventanaPin'
import { hayModalAbierto, tipoModalCaja, type EstadoModalesCaja } from '../teclado/modalesCaja'
import type { TipoAjuste } from '../lib/ticket'
import { ventanaPin } from './ventanaPin.svelte'
import { transferenciaRepetida } from './transferenciaRepetida.svelte'
import type { AvisoVentaCobrada } from './cobroCaja.svelte'

/** Una buena noticia de la caja. `hecho`: algo que ya se hizo (verde); si no, algo que sigue esperando (azul). */
export interface AvisoBueno {
  titulo: string
  texto: string
  hecho?: boolean
}
const enUnaLinea = (a: AvisoBueno): string => `${a.titulo} ${a.texto}`.trim()

export type ModalCaja = 'retiro' | 'ingreso' | 'pago_proveedor' | 'declaracion' | 'cierre_z' | 'cierre_bloqueado' | 'cierre_x' | 'reimprimir_cierre'

/** Banderas que viven en otros stores (entrada, cobro, espera); se leen perezosamente. */
export type BanderasExternas = Pick<
  EstadoModalesCaja,
  'generico' | 'pesable' | 'rapido' | 'espera' | 'cobro' | 'reabriendo' | 'esperaQR'
>

export interface DepsModalesCaja {
  audio: { error(): void }
  externas(): BanderasExternas
  enfocarCampo(): void
  /** POST /api/caja/cajon/abrir con el PIN de la ventanita (G; RF-39, RN-21). Tira ErrorApi si falla. */
  abrirCajon(pin: string): Promise<unknown>
}

export function crearModalesCaja(deps: DepsModalesCaja) {
  const { audio } = deps

  let fondoAbierto = $state(false)
  let ayudaAbierta = $state(false)
  let consultorAbierto = $state(false)
  let clienteAbierto = $state(false)
  let cobroCCAbierto = $state(false)
  /** Cliente de una espera de transferencia: el cobro de cuenta se abre en él y no en el del ticket (ADR 0102). */
  let cobroCCEspera = $state<number | null>(null)
  let cancelarAbierto = $state(false)
  let modalCaja = $state<ModalCaja | null>(null)
  let modalAjuste = $state<TipoAjuste | null>(null)
  let informeAbierto = $state(false)
  let consultarVentasAbierto = $state(false)
  let modalSenaEnvase = $state<ModoModalSenaEnvase | null>(null)
  // La columna de cobros recibidos no es un modal (lienzo C-Cobros-recibidos): el lector sigue sumando al ticket.
  // Solo su pregunta («¿Facturar $X?») cuenta como modal (bandera `cobrosRecibidos`).
  let cobrosRecibidosAbierto = $state(false)
  let cobrosPreguntaAbierta = $state(false)
  let operadorAbierto = $state(false)
  let notasAbierto = $state(false)
  let devolucionesPartesAbierto = $state(false)
  let avisosSaludAbierto = $state(false)
  let notaTicketAbierta = $state(false)
  // Operaciones en vuelo de los modales (bloquean teclas y cierres).
  let operandoCobroCC = $state(false)
  let operandoCaja = $state(false)
  let operandoDevoluciones = $state(false)

  // Aviso de caja: «La caja ya está abierta.» (T-PC1-09) o «Todavía no está disponible.» (T-PC1-11).
  let avisoCaja: string | null = $state(null)
  // Una buena noticia. Va como `avisoCaja`, así la cierra todo lo que ya cierra ese aviso; vale mientras siga siendo él.
  let avisoBueno: AvisoBueno | null = $state(null)
  let avisoLector: { texto: string; marca: number } | null = $state(null)
  let marcaAviso = 0
  let ultimaVentaAviso = $state<AvisoVentaCobrada | null>(null)

  // Una sola tabla de modales (teclado/modalesCaja): las 21 banderas de la pantalla. `pin` es la ventanita del PIN del
  // Dueño (stores/ventanaPin; T-DIS-04 tanda 0), que también abre G.
  const estado: EstadoModalesCaja = $derived({
    fondo: fondoAbierto,
    ...deps.externas(),
    ayuda: ayudaAbierta,
    consultor: consultorAbierto,
    cliente: clienteAbierto,
    cobroCC: cobroCCAbierto,
    cancelar: cancelarAbierto,
    caja: modalCaja !== null,
    ajuste: modalAjuste !== null,
    pin: ventanaPin.abierta,
    transferenciaRepetida: transferenciaRepetida.abierta,
    consultarVentas: consultarVentasAbierto,
    senaEnvase: modalSenaEnvase !== null,
    informe: informeAbierto,
    // El modal de Alt+E pasó a la pantalla «Etiquetas y carteles» (T-DIS-18): la caja ya no lo abre.
    etiquetas: false,
    cobrosRecibidos: cobrosPreguntaAbierta,
    operador: operadorAbierto,
    notas: notasAbierto,
    devolucionesPartes: devolucionesPartesAbierto,
    avisosSalud: avisosSaludAbierto,
    notaTicket: notaTicketAbierta,
  })
  const abierto = $derived(hayModalAbierto(estado))
  const tipo = $derived(tipoModalCaja(estado))

  function avisarBien(aviso: AvisoBueno): void {
    avisoBueno = aviso
    avisoCaja = enUnaLinea(aviso)
  }

  function mostrarAvisoLector(texto: string): void {
    avisoLector = { texto, marca: ++marcaAviso }
  }

  function abrirModalCaja(m: ModalCaja): void {
    if (abierto) return
    avisoCaja = null
    modalCaja = m
  }

  function cerrarModalCaja(): void {
    if (operandoCaja) return
    modalCaja = null
  }

  function avisarTicketEnCurso(texto: string): void {
    audio.error()
    avisoCaja = texto
  }

  /** Z con un ticket en curso: la ventana «Todavía no se puede cerrar» (lámina Z-Cierre-bloqueado). */
  function abrirCierreBloqueado(): void {
    if (abierto) return
    audio.error()
    abrirModalCaja('cierre_bloqueado')
  }

  // G (T-DIS-04 tanda 0, decisión 3): abre directo la ventanita del PIN; el pedido y la auditoría CAJON_ABIERTO
  // son los de siempre. Un PIN incorrecto queda en la ventanita; el resultado sale en el aviso de la caja.
  function abrirModalCajon(): void {
    if (abierto) return
    avisoCaja = null
    ventanaPin.pedir({
      para: 'Para',
      que: 'abrir el cajón',
      linea: LINEA_PIN.cajon,
      permiso: 'abrirCajon',
      alErrorDirecto: (e) => avisarTicketEnCurso(e instanceof ErrorApi ? e.message : MENSAJE_GENERICO),
      enviar: async (pin) => {
        try {
          await deps.abrirCajon(pin)
        } catch (e) {
          // Se creía que no hacía falta el PIN (permiso recién sacado, Dueño ya no verificado): se abre la ventanita.
          if (e instanceof ErrorApi && e.codigo === 'pin_requerido') return pinRequeridoDe(e.message)
          throw e
        }
        alAbrirCajon()
        return { listo: true }
      },
    })
  }

  function alAbrirCajon(): void {
    avisarBien({ titulo: 'Cajón abierto.', texto: '', hecho: true })
    deps.enfocarCampo()
  }

  function abrirModalConsultarVentas(): void {
    if (abierto) return
    avisoCaja = null
    consultarVentasAbierto = true
  }

  function cerrarModalConsultarVentas(): void {
    if (operandoDevoluciones) return
    consultarVentasAbierto = false
  }

  function abrirModalInforme(): void {
    if (abierto) return
    avisoCaja = null
    informeAbierto = true
  }

  function cerrarModalInforme(): void {
    informeAbierto = false
    deps.enfocarCampo()
  }

  // T-DIS-02: ventana de cobros recibidos sin venta (botón de la caja). Abre solo sin otro modal.
  function abrirCobrosRecibidos(): void {
    if (abierto) return
    avisoCaja = null
    cobrosRecibidosAbierto = true
    deps.enfocarCampo()
  }

  function cerrarCobrosRecibidos(): void {
    cobrosRecibidosAbierto = false
    deps.enfocarCampo()
  }

  // T-PC4-02: «Cambiar operador» (U o el indicador de la cabecera). Abre solo sin otro modal; el ticket no se toca.
  function abrirOperador(): void {
    if (abierto) return
    avisoCaja = null
    operadorAbierto = true
  }

  function cerrarOperador(): void {
    operadorAbierto = false
    deps.enfocarCampo()
  }

  // T-PC4-08: «Notas» (menú, «Ver las N» o el botón «N notas»). Abre solo sin otro modal.
  function abrirNotas(): void {
    if (abierto) return
    avisoCaja = null
    notasAbierto = true
  }

  function cerrarNotas(): void {
    notasAbierto = false
    deps.enfocarCampo()
  }

  // Devoluciones sin resolver de un cobro mixto (ADR 0094). Abre solo sin otro modal.
  function abrirDevolucionesPartes(): void {
    if (abierto) return
    avisoCaja = null
    devolucionesPartesAbierto = true
  }

  function cerrarDevolucionesPartes(): void {
    devolucionesPartesAbierto = false
    deps.enfocarCampo()
  }

  // T-PC4-04: lista de avisos de salud («Ver los N» de la banda). Abre solo sin otro modal.
  function abrirAvisosSalud(): void {
    if (abierto) return
    avisoCaja = null
    avisosSaludAbierto = true
  }

  function cerrarAvisosSalud(): void {
    avisosSaludAbierto = false
    deps.enfocarCampo()
  }

  function abrirNotaTicket(): void {
    if (abierto) return
    avisoCaja = null
    notaTicketAbierta = true
  }

  function cerrarNotaTicket(): void {
    notaTicketAbierta = false
    deps.enfocarCampo()
  }

  return {
    get estado() { return estado },
    get abierto() { return abierto },
    get tipo() { return tipo },
    get fondoAbierto() { return fondoAbierto },
    set fondoAbierto(v: boolean) { fondoAbierto = v },
    get ayudaAbierta() { return ayudaAbierta },
    set ayudaAbierta(v: boolean) { ayudaAbierta = v },
    get consultorAbierto() { return consultorAbierto },
    set consultorAbierto(v: boolean) { consultorAbierto = v },
    get clienteAbierto() { return clienteAbierto },
    set clienteAbierto(v: boolean) { clienteAbierto = v },
    get cobroCCEspera() { return cobroCCEspera },
    set cobroCCEspera(v: number | null) { cobroCCEspera = v },
    get cobroCCAbierto() { return cobroCCAbierto },
    set cobroCCAbierto(v: boolean) { cobroCCAbierto = v },
    get cancelarAbierto() { return cancelarAbierto },
    set cancelarAbierto(v: boolean) { cancelarAbierto = v },
    get modalCaja() { return modalCaja },
    set modalCaja(v: ModalCaja | null) { modalCaja = v },
    get modalAjuste() { return modalAjuste },
    set modalAjuste(v: TipoAjuste | null) { modalAjuste = v },
    get informeAbierto() { return informeAbierto },
    get consultarVentasAbierto() { return consultarVentasAbierto },
    get modalSenaEnvase() { return modalSenaEnvase },
    set modalSenaEnvase(v: ModoModalSenaEnvase | null) { modalSenaEnvase = v },
    get cobrosRecibidosAbierto() { return cobrosRecibidosAbierto },
    set cobrosPreguntaAbierta(v: boolean) {
      const cerrada = cobrosPreguntaAbierta && !v
      cobrosPreguntaAbierta = v
      if (cerrada) queueMicrotask(deps.enfocarCampo)
    },
    get operadorAbierto() { return operadorAbierto },
    get notasAbierto() { return notasAbierto },
    get devolucionesPartesAbierto() { return devolucionesPartesAbierto },
    abrirDevolucionesPartes,
    cerrarDevolucionesPartes,
    get avisosSaludAbierto() { return avisosSaludAbierto },
    get notaTicketAbierta() { return notaTicketAbierta },
    abrirNotaTicket,
    cerrarNotaTicket,
    get operandoCobroCC() { return operandoCobroCC },
    set operandoCobroCC(v: boolean) { operandoCobroCC = v },
    get operandoCaja() { return operandoCaja },
    set operandoCaja(v: boolean) { operandoCaja = v },
    get operandoDevoluciones() { return operandoDevoluciones },
    set operandoDevoluciones(v: boolean) { operandoDevoluciones = v },
    get avisoCaja() { return avisoCaja },
    set avisoCaja(v: string | null) { avisoCaja = v },
    get avisoBueno() { return avisoBueno !== null && avisoCaja === enUnaLinea(avisoBueno) ? avisoBueno : null },
    avisarBien,
    get avisoLector() { return avisoLector },
    set avisoLector(v: { texto: string; marca: number } | null) { avisoLector = v },
    get ultimaVentaAviso() { return ultimaVentaAviso },
    set ultimaVentaAviso(v: AvisoVentaCobrada | null) { ultimaVentaAviso = v },
    mostrarAvisoLector,
    abrirModalCaja,
    cerrarModalCaja,
    avisarTicketEnCurso,
    abrirCierreBloqueado,
    abrirModalCajon,
    abrirModalConsultarVentas,
    cerrarModalConsultarVentas,
    abrirModalInforme,
    cerrarModalInforme,
    abrirCobrosRecibidos,
    cerrarCobrosRecibidos,
    abrirOperador,
    cerrarOperador,
    abrirNotas,
    cerrarNotas,
    abrirAvisosSalud,
    cerrarAvisosSalud,
  }
}

export type ModalesCaja = ReturnType<typeof crearModalesCaja>
