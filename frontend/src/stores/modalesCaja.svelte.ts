// Banderas de los modales de la caja, `estado` para lib/modalesCaja, abrir/cerrar los modales que son
// solo una bandera y los avisos de la pantalla (T-DIS-01 Tanda 4c; T-PC1-09, T-PC1-18, T-PC1-19, T-PC1-20).
// Es una fábrica: se instancia UNA vez en CajaPC.svelte. Se usa el objeto devuelto con sus getters;
// nunca se desestructura. La decisión de qué modal manda está en lib/modalesCaja (tabla).
import type { ModoModalSenaEnvase } from '../components/ModalSenaEnvase.svelte'
import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
import { LINEA_PIN } from '../lib/ventanaPin'
import { hayModalAbierto, tipoModalCaja, type EstadoModalesCaja } from '../lib/modalesCaja'
import type { TipoAjuste } from '../lib/ticket'
import { ventanaPin } from './ventanaPin.svelte'
import type { AvisoVentaCobrada } from './cobroCaja.svelte'

export type ModalCaja = 'retiro' | 'ingreso' | 'pago_proveedor' | 'declaracion' | 'cierre_z' | 'cierre_x' | 'reimprimir_cierre'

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
  let cancelarAbierto = $state(false)
  let modalCaja = $state<ModalCaja | null>(null)
  let modalAjuste = $state<TipoAjuste | null>(null)
  let informeAbierto = $state(false)
  let informeControlAbierto = $state(false)
  let rentabilidadAbierto = $state(false)
  let asistenteAbierto = $state(false)
  // T-PC5-07: el listado de mermas queda montado debajo del formulario «Dar de baja» (conserva período y vista).
  let mermasAbierto = $state(false)
  let mermaBajaAbierta = $state(false)
  let mermasDestacado = $state<number | null>(null)
  let consultarVentasAbierto = $state(false)
  let modalSenaEnvase = $state<ModoModalSenaEnvase | null>(null)
  let etiquetasAbierto = $state(false)
  let cobrosRecibidosAbierto = $state(false)
  let operadorAbierto = $state(false)
  let notasAbierto = $state(false)
  let avisosSaludAbierto = $state(false)
  // Operaciones en vuelo de los modales (bloquean teclas y cierres).
  let operandoCobroCC = $state(false)
  let operandoCaja = $state(false)
  let operandoDevoluciones = $state(false)

  // Aviso de caja: «La caja ya está abierta.» (T-PC1-09) o «Todavía no está disponible.» (T-PC1-11).
  let avisoCaja: string | null = $state(null)
  let avisoLector: { texto: string; marca: number } | null = $state(null)
  let marcaAviso = 0
  let ultimaVentaAviso = $state<AvisoVentaCobrada | null>(null)

  // Una sola tabla de modales (lib/modalesCaja): las 21 banderas de la pantalla. `pin` es la ventanita del PIN del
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
    consultarVentas: consultarVentasAbierto,
    senaEnvase: modalSenaEnvase !== null,
    informe: informeAbierto,
    informeControl: informeControlAbierto,
    rentabilidad: rentabilidadAbierto,
    asistente: asistenteAbierto,
    // Con el formulario encima, el listado no cuenta: la lectura es del campo de código del formulario.
    mermas: mermasAbierto && !mermaBajaAbierta,
    mermaBaja: mermaBajaAbierta,
    etiquetas: etiquetasAbierto,
    cobrosRecibidos: cobrosRecibidosAbierto,
    operador: operadorAbierto,
    notas: notasAbierto,
    avisosSalud: avisosSaludAbierto,
  })
  const abierto = $derived(hayModalAbierto(estado))
  const tipo = $derived(tipoModalCaja(estado))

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

  // G (T-DIS-04 tanda 0, decisión 3): abre directo la ventanita del PIN; el pedido y la auditoría CAJON_ABIERTO
  // son los de siempre. Un PIN incorrecto queda en la ventanita; el resultado sale en el aviso de la caja.
  function abrirModalCajon(): void {
    if (abierto) return
    avisoCaja = null
    ventanaPin.pedir({
      para: 'Para',
      que: 'abrir el cajón',
      linea: LINEA_PIN.cajon,
      alErrorDirecto: (e) => avisarTicketEnCurso(e instanceof ErrorApi ? e.message : MENSAJE_GENERICO),
      enviar: async (pin) => {
        await deps.abrirCajon(pin)
        alAbrirCajon()
        return { listo: true }
      },
    })
  }

  function alAbrirCajon(): void {
    avisoCaja = 'Cajón abierto.'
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

  // T-PC4-05: Informe de control (RF-76).
  function abrirInformeControl(): void {
    if (abierto) return
    avisoCaja = null
    informeControlAbierto = true
  }

  function cerrarInformeControl(): void {
    informeControlAbierto = false
    deps.enfocarCampo()
  }

  // T-PC5-06: Rentabilidad (RF-22, RN-26).
  function abrirRentabilidad(): void {
    if (abierto) return
    avisoCaja = null
    rentabilidadAbierto = true
  }

  function cerrarRentabilidad(): void {
    rentabilidadAbierto = false
    deps.enfocarCampo()
  }

  // T-PC5-07: Mermas y consumo (RF-51, CP-15). «Dar de baja» se abre encima del listado; al registrar o volver, el
  // listado sigue ahí (con la fila nueva destacada si hubo baja).
  function abrirMermas(): void {
    if (abierto) return
    avisoCaja = null
    mermasAbierto = true
    mermaBajaAbierta = false
    mermasDestacado = null
  }

  function cerrarMermas(): void {
    mermasAbierto = false
    mermaBajaAbierta = false
    mermasDestacado = null
    deps.enfocarCampo()
  }

  function abrirMermaBaja(): void {
    if (!mermasAbierto || mermaBajaAbierta) return
    mermasDestacado = null
    mermaBajaAbierta = true
  }

  function volverAlListado(destacadoId: number | null = null): void {
    mermaBajaAbierta = false
    mermasDestacado = destacadoId
  }

  function soltarMermasDestacado(): void {
    mermasDestacado = null
  }

  // T-PC5-10: Asistente de consultas (RF-82, RN-24).
  function abrirAsistente(): void {
    if (abierto) return
    avisoCaja = null
    asistenteAbierto = true
  }

  function cerrarAsistente(): void {
    asistenteAbierto = false
    deps.enfocarCampo()
  }

  function abrirModalEtiquetas(): void {
    if (abierto) return
    avisoCaja = null
    etiquetasAbierto = true
  }

  function cerrarModalEtiquetas(): void {
    etiquetasAbierto = false
    deps.enfocarCampo()
  }

  // T-DIS-02: ventana de cobros recibidos sin venta (botón de la caja). Abre solo sin otro modal.
  function abrirCobrosRecibidos(): void {
    if (abierto) return
    avisoCaja = null
    cobrosRecibidosAbierto = true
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
    get cobroCCAbierto() { return cobroCCAbierto },
    set cobroCCAbierto(v: boolean) { cobroCCAbierto = v },
    get cancelarAbierto() { return cancelarAbierto },
    set cancelarAbierto(v: boolean) { cancelarAbierto = v },
    get modalCaja() { return modalCaja },
    set modalCaja(v: ModalCaja | null) { modalCaja = v },
    get modalAjuste() { return modalAjuste },
    set modalAjuste(v: TipoAjuste | null) { modalAjuste = v },
    get informeAbierto() { return informeAbierto },
    get informeControlAbierto() { return informeControlAbierto },
    get rentabilidadAbierto() { return rentabilidadAbierto },
    get asistenteAbierto() { return asistenteAbierto },
    get mermasAbierto() { return mermasAbierto },
    get mermaBajaAbierta() { return mermaBajaAbierta },
    get mermasDestacado() { return mermasDestacado },
    get consultarVentasAbierto() { return consultarVentasAbierto },
    get modalSenaEnvase() { return modalSenaEnvase },
    set modalSenaEnvase(v: ModoModalSenaEnvase | null) { modalSenaEnvase = v },
    get etiquetasAbierto() { return etiquetasAbierto },
    get cobrosRecibidosAbierto() { return cobrosRecibidosAbierto },
    get operadorAbierto() { return operadorAbierto },
    get notasAbierto() { return notasAbierto },
    get avisosSaludAbierto() { return avisosSaludAbierto },
    get operandoCobroCC() { return operandoCobroCC },
    set operandoCobroCC(v: boolean) { operandoCobroCC = v },
    get operandoCaja() { return operandoCaja },
    set operandoCaja(v: boolean) { operandoCaja = v },
    get operandoDevoluciones() { return operandoDevoluciones },
    set operandoDevoluciones(v: boolean) { operandoDevoluciones = v },
    get avisoCaja() { return avisoCaja },
    set avisoCaja(v: string | null) { avisoCaja = v },
    get avisoLector() { return avisoLector },
    set avisoLector(v: { texto: string; marca: number } | null) { avisoLector = v },
    get ultimaVentaAviso() { return ultimaVentaAviso },
    set ultimaVentaAviso(v: AvisoVentaCobrada | null) { ultimaVentaAviso = v },
    mostrarAvisoLector,
    abrirModalCaja,
    cerrarModalCaja,
    avisarTicketEnCurso,
    abrirModalCajon,
    abrirModalConsultarVentas,
    cerrarModalConsultarVentas,
    abrirModalInforme,
    cerrarModalInforme,
    abrirInformeControl,
    cerrarInformeControl,
    abrirRentabilidad,
    cerrarRentabilidad,
    abrirAsistente,
    cerrarAsistente,
    abrirMermas,
    cerrarMermas,
    abrirMermaBaja,
    volverAlListado,
    soltarMermasDestacado,
    abrirModalEtiquetas,
    cerrarModalEtiquetas,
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
