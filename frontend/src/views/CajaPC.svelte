<script lang="ts">
  // Vista de caja (T-PC1-09 apertura de turno; T-PC1-10 ticket en curso,
  // escaneo, multiplicador N*, genéricos 01–09, alta rápida CP-02, ↑/↓ y Supr;
  // T-PC1-11 modos de teclado, mapa de atajos, ayuda H y lector por velocidad;
  // T-PC1-13 resultados de la búsqueda A/M/B y consultor de precios V;
  // T-PC1-17 P reimprime el último ticket y aviso de la impresora que no bloquea;
  // T-PC1-18 R, Alt+I, Y, F2, X, Z y F6: movimientos y cierres de caja).
  // T-DIS-01: el estado y las operaciones viven en stores/ (cobroCaja, entradaCaja, modalesCaja,
  // operacionesCaja); acá quedan las instancias, los $effect, el foco, los oyentes y las refs.
  import Boton from '../components/base/Boton.svelte'
  import Icono from '../components/base/Icono.svelte'
  import { formatearPantalla } from '../lib/dinero'
  import { altaDesdeTexto } from '../lib/busqueda'
  import VentanaNotaTicket from '../components/caja/VentanaNotaTicket.svelte'
  import { alCambiarElDia } from '../lib/ofertasVista'
  import { crearClienteVentaExtra } from '../lib/ventaExtraApi'
  import { onDestroy, onMount, tick } from 'svelte'
  import { itemsAbrirTurno } from '../lib/menuTurno'
  import { pasoVolverAlCierre } from '../lib/volverAlCierre'
  import { ponerCambiarClienteFiado } from '../components/cobro/contextoFiado'
  import CajaAvisos from '../components/caja/CajaAvisos.svelte'
  import { crearClienteTope, type ResumenTope } from '../lib/topeApi'
  import AvisoLector from '../components/AvisoLector.svelte'
  import CajaAccionesTicket from '../components/caja/CajaAccionesTicket.svelte'
  import CajaCabecera from '../components/caja/CajaCabecera.svelte'
  import type { GrupoMenuCaja } from '../components/caja/MenuCaja.svelte'
  import PanelTeclas from '../components/caja/PanelTeclas.svelte'
  import CajaSinTurno from '../components/caja/CajaSinTurno.svelte'
  import CajaCobrar from '../components/caja/CajaCobrar.svelte'
  import CajaTicket from '../components/caja/CajaTicket.svelte'
  import VentanaCobrosRecibidos from '../components/caja/VentanaCobrosRecibidos.svelte'
  import ModalAjuste from '../components/ModalAjuste.svelte'
  import ModalAsignarCliente from '../components/ModalAsignarCliente.svelte'
  import ModalAyuda from '../components/ModalAyuda.svelte'
  import ModalCancelarTicket from '../components/ModalCancelarTicket.svelte'
  import EsperaPoint from '../components/EsperaPoint.svelte'
  import EsperaQR from '../components/EsperaQR.svelte'
  import EsperaTransferencia from '../components/EsperaTransferencia.svelte'
  import ModalCobro from '../components/ModalCobro.svelte'
  import ModalCobroCC from '../components/ModalCobroCC.svelte'
  import ModalCierreBloqueado from '../components/cierre/ModalCierreBloqueado.svelte'
  import ModalCierreX from '../components/ModalCierreX.svelte'
  import * as consultaPedida from '../stores/consultaPedida.svelte'
  import ModalConsultarVentas from '../components/ModalConsultarVentas.svelte'
  import ModalConsultor from '../components/ModalConsultor.svelte'
  import ModalDeclaracion from '../components/ModalDeclaracion.svelte'
  import ModalEspera from '../components/ModalEspera.svelte'
  import ModalFondoFijo from '../components/ModalFondoFijo.svelte'
  import ModalGenericoImporte from '../components/ModalGenericoImporte.svelte'
  import ModalMovimientoCaja from '../components/ModalMovimientoCaja.svelte'
  import ModalPagoProveedor from '../components/ModalPagoProveedor.svelte'
  import ModalPesable from '../components/ModalPesable.svelte'
  import ModalProductoRapido from '../components/ModalProductoRapido.svelte'
  import ModalOperador from '../components/caja/ModalOperador.svelte'
  import ModalNotas from '../components/caja/ModalNotas.svelte'
  import ModalAvisos from '../components/salud/ModalAvisos.svelte'
  import { avisoRetiro } from '../stores/avisoRetiro.svelte'
  import { saludCaja } from '../stores/saludCaja.svelte'
  import ModalInformeVentas from '../components/ModalInformeVentas.svelte'
  import ModalReimprimirCierre from '../components/ModalReimprimirCierre.svelte'
  import ModalSenaEnvase from '../components/ModalSenaEnvase.svelte'
  import VentanaPin from '../components/base/VentanaPin.svelte'
  import PanelBusqueda from '../components/PanelBusqueda.svelte'
  import CajaColumnaProductos from '../components/caja/CajaColumnaProductos.svelte'
  import { hrefGestion } from '../lib/gestion'
  import { decidirAlternarStock } from '../lib/stockFicha'
  import { crearAudioWeb } from '../lib/audio'
  import { seguirAvisoHecho, SIN_AVISO_HECHO, tamanoDelTicket } from '../lib/avisoHecho'
  import { crearClienteClientesApi, type ImpresionDefault, type ImpresionModo } from '../lib/clientesApi'
  import { crearVencidoCaja } from '../lib/vencidoCaja'
  import { cerrarMenusCaja, menusCaja } from '../lib/menusCaja.svelte'
  import { quitarFilaCompleta, TXT_NO_SE_PUDO_QUITAR } from '../lib/quitarFila'
  import { crearClienteAptitud } from '../lib/aptitudApi'
  import { avisoConSalida, avisosDelSistema } from '../lib/avisosCaja'
  import { ordenarTicket, pasoDeRenglon } from '../lib/lineaTicket'
  import { crearLecturaPendiente } from '../lib/lecturaPendiente'
  import { sinCuitListo } from '../lib/cuitListo'
  import { crearClienteDevoluciones } from '../lib/devolucionesApi'
  import { crearClienteDevolucionPartes, sinResolver, type DevolucionParte } from '../lib/devolucionPartes'
  import Aviso from '../components/base/Aviso.svelte'
  import ModalDevolucionesPartes from '../components/caja/ModalDevolucionesPartes.svelte'
  import { ticketsSinCobrar } from '../lib/ticketEsperando'
  import { resumenArticulos } from '../lib/ticketResumen'
  import { botonAActivar } from '../teclado/botonEnfocado'
  import { botonesDe, puedeAtenderAOtro } from '../lib/cobroQR'
  import { crearClienteCobroIntegradoCC, type CobroIntegradoCC, type DecisionTardio } from '../lib/cobroIntegradoCC'
  import { textoSinCuenta } from '../lib/cobro'
  import { contarCobrosPendientes, idsCobrosNuevos } from '../lib/cobrosRecibidos'
  import { cobroQR } from '../stores/cobroQR.svelte'
  import { crearCobroCaja, type CobroCaja } from '../stores/cobroCaja.svelte'
  import { crearBusquedaCaja, type BusquedaCaja } from '../stores/busquedaCaja'
  import { crearEntradaCaja, type EntradaCaja } from '../stores/entradaCaja.svelte'
  import { crearModalesCaja, type ModalesCaja } from '../stores/modalesCaja.svelte'
  import { crearOperacionesCaja, type OperacionesCaja } from '../stores/operacionesCaja.svelte'
  import { crearColaSerial } from '../lib/colaSerial'
  import { busqueda as buscador } from '../stores/busqueda.svelte'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { espera, ticketConProductos } from '../stores/espera.svelte'
  import { cobrosCuenta } from '../stores/cobrosCuenta.svelte'
  import { esperasCuenta } from '../stores/esperasCuenta.svelte'
  import { impresora } from '../stores/impresora.svelte'
  import { panel } from '../stores/panel.svelte'
  import { descarteEspera } from '../stores/descarteEspera.svelte'
  import { hoyLocal } from '../lib/fecha'
  import { ErrorApi, MENSAJE_GENERICO, sinAvisoDeConexion, mensajeError } from '../lib/api'
  import type { MovimientoCaja } from '../lib/cajaApi'
  import { avisoMovimientoAnotado } from '../lib/movimientoPendiente'
  import { api, sesion } from '../stores/sesion.svelte'
  import { ticket } from '../stores/ticket.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { consultorNombre } from '../stores/consultorNombre.svelte'
  import { teclasVisibles } from '../stores/teclasVisibles.svelte'
  import { turno } from '../stores/turno.svelte'
  import { operador } from '../stores/operador.svelte'
  import { pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { irA } from '../stores/ruta.svelte'
  import { notasTurno } from '../stores/notasTurno.svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { presentacion } from '../lib/notasTurno'
  import type { ItemTicket } from '../lib/ticket'
  import { esErrorDePin, resultadoErrorPin } from '../lib/ventanaPin'
  import { ventanaPin, type ResultadoPin } from '../stores/ventanaPin.svelte'
  import { transferenciaRepetida } from '../stores/transferenciaRepetida.svelte'
  import VentanaTransferenciaRepetida from '../components/cobro/VentanaTransferenciaRepetida.svelte'
  import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'
  import { accionCaja } from '../teclado/caja'
  import { flechaOcupada, indiceVecino } from '../teclado/flechas'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarFocoCaja } from '../teclado/focoCajaDom'
import { esDeRafaga, instalarLector } from '../teclado/lectorDom'
  import { FILAS_ESPERA, FILAS_MEDIO_COBRO, filasAyuda, filasFijas, teclaDe } from '../teclado/mapa'
  import { AVISO_SIN_TURNO, avisoLecturasSinCaja, type DestinoLectura, destinoLectura, modoDe } from '../teclado/modos'
  import { ACCIONES_QUE_ESPERAN, crearTeclaEnEspera } from '../teclado/teclaEnEspera'
  import { crearTeclasListaEspera } from '../teclado/teclasListaEspera'
  import { crearDespachoCaja } from '../teclado/despachoCaja'
  import { decidirLectura, TXT_ESPERA } from '../teclado/lecturaCaja'
  import { modalActivo } from '../teclado/modalesCaja'
  import {
    claveAviso,
    cerradasDe,
    conAgregar,
    montoPorAceptar,
    guardarCerradas,
    leerCerradas,
    crearClienteCruzada,
    crearConsultaAviso,
    debeMarcarMostrado,
    multiplicadorComplemento,
    tarjetaVisible,
    type AvisoCruzada,
  } from '../lib/cruzadaCaja'
  import { esCodigoPLU } from '../teclado/caja'
  import { untrack } from 'svelte'

  const TXT_NO_DISPONIBLE = 'Todavía no está disponible.'
  const TXT_FIADO_APAGADO = 'El pago fiado no está habilitado.'

  // Estado del ticket en curso (T-PC1-10): el campo Código y sus refs viven acá (bind:this).
  let campoCodigo: HTMLInputElement | undefined = $state()
  let modalPesableRef: { confirmar(): void } | undefined = $state()

  // Modos de teclado (T-PC1-11). La búsqueda vive en stores/busqueda.svelte.ts (T-PC1-13).
  const busquedaAbierta = $derived(buscador.estado.tipo !== null)
  // «Stock» de la búsqueda (RF-19): dura hasta cerrarla.
  let verStock = $state(false)
  $effect(() => {
    if (!busquedaAbierta) verStock = false
  })
  let panelBusqueda: { enfocar(): void } | undefined = $state()
  const esperaAbierta = $derived(espera.estado.abierto)

  // Clientes y cuenta corriente (T-PC1-15: W asignar cliente, Alt+W cobro CC).
  const clientesApi = crearClienteClientesApi(api)
  // T-PC4-07: saldo vencido del cliente de la venta (el ticket no trae la antigüedad); solo avisa.
  let vencidoCliente = $state<number | null>(null)
  let debeDesdeCliente = $state<string | null>(null)
  const vencidoCaja = crearVencidoCaja({
    obtener: (id) => clientesApi.obtener(id),
    alCambiar: (v) => (vencidoCliente = v),
    alDeuda: (desde) => (debeDesdeCliente = desde),
  })
  $effect(() => {
    const v = ticket.estado.venta
    vencidoCaja.actualizar({
      clienteId: v?.cliente?.id ?? null,
      saldoCentavos: v?.cliente?.saldoCentavos ?? 0,
      cobroAbierto: cobro.abierto,
      ventaId: v?.id ?? null,
    })
  })
  let fiadoHabilitado = $state(true)
  // Apagada hasta que el sistema diga otra cosa, como en el backend (ADR 0132; N-04).
  let controlarLotes = $state(false)
  let impresionModo = $state<ImpresionModo>('preguntar')
  let impresionDefault = $state<ImpresionDefault>('no_imprimir')
  let modalClienteRef: { moverSeleccion(delta: -1 | 1): void; confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalCobroCCRef: { confirmar(): Promise<void>; volver(): boolean; medioCambiable(): boolean; moverMedio(delta: -1 | 1): void } | undefined = $state()
  /** El cobro que responde a las flechas: el de la deuda si está abierto; si no, el del ticket. */
  const cobroConMedios = () => (modales.cobroCCAbierto ? modalCobroCCRef : modalCobroRef)

  /** ← → sobre los productos rápidos: el rubro vecino, dando la vuelta. */
  function moverRubro(paso: -1 | 1): void {
    const datos = panel.estado.panel
    if (datos) panel.seleccionarPestana(indiceVecino(panel.estado.pestanaActiva, paso, datos.categorias.length + 1))
    enfocarCampo()
  }

  // Cobro en efectivo/fiado/manuales (Espacio) y cancelación F11 (T-PC1-16, T-PC1-23).
  const clienteAptitud = crearClienteAptitud(api)
  // T-PC3-09: recordatorio de recategorización (solo lectura; si falla, no se muestra y la caja sigue).
  let resumenTope = $state<ResumenTope | null>(null)
  // El chip «N facturas trabadas» de la fila «Avisos» y el de la caja sin turno leen este store.
  onMount(() => facturacionPendiente.observar())

  onMount(() => {
    operador.cerrarSinPermiso()
    void crearClienteTope(api).resumen().then((r) => (resumenTope = r), () => {})
  })
  // T-PC3-05: sin conexión o con error el cobro sigue (el backend valida igual al confirmar).
  const cargarAptitud = () => clienteAptitud.cargar().catch(() => null)
  let modalCobroRef:
    | {
        elegirEfectivo(): void
        elegirTransferencia(): void
        elegirQr(): void
        elegirTarjeta(): void
        elegirFiado(): void
        moverMedio(delta: -1 | 1): void
        medioCambiable(): boolean
        faltaCliente(): boolean
        puedePedirFactura(): boolean
        alVolverLaConexion(): void
        alElegirCliente(): void
        aplicarBillete(a: 'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000'): void
        agregarPago(): void
        confirmar(forzarImprimir?: boolean): Promise<void>
        volver(): boolean
        mostrarAviso(mensaje: string): void
      }
    | undefined = $state()

  // «Cambiar» del panel de fiado (T-DIS-05, tanda 6): cierra el cobro, abre «Asignar cliente» (W) y, al asignar
  // o al salir con Esc, vuelve a abrir el cobro con Fiado elegido. Sin backend nuevo: es el mismo camino que W.
  let volverAlFiado = false
  // El buscador abierto desde el fiado no trae ninguna fila marcada: Enter no le fía al primero sin elegirlo.
  let clienteSinMarcar = $state(false)
  $effect(() => {
    if (!modales.clienteAbierto) clienteSinMarcar = false
  })
  function cambiarClienteDesdeFiado(): void {
    modalCobroRef?.alElegirCliente()
    cobro.cerrarModalCobro()
    if (cobro.abierto) return
    volverAlFiado = true
    clienteSinMarcar = true
    ops.abrirModalCliente()
    if (!modales.clienteAbierto) volverAlFiado = false
  }
  async function volverAlCobroFiado(): Promise<void> {
    if (!volverAlFiado || modales.clienteAbierto) return
    volverAlFiado = false
    await cobro.abrirModalCobro()
    if (!cobro.abierto) return
    await tick()
    modalCobroRef?.elegirFiado()
  }
  function cerrarCliente(): void {
    ops.cerrarModalCliente()
    void volverAlCobroFiado()
  }
  ponerCambiarClienteFiado(cambiarClienteDesdeFiado)
  let modalCancelarRef: { confirmar(): Promise<void> } | undefined = $state()

  // Movimientos y cierres de caja (T-PC1-18), ajustes, ventas, señas/envases (T-PC1-19) (las etiquetas pasaron a «Etiquetas y carteles», T-DIS-18).
  // T-DIS-04 tanda 0: `volver()` (opcional) deja que un modal con pasos adentro (Devolución sobre Ventas, alta de
  // cliente o proveedor, conteo → resumen del Z) resuelva Esc / Alt+V: devuelve true si volvió a su paso anterior
  // y el modal sigue abierto. Sin `volver`, Esc cierra el modal como siempre.
  let modalCajaRef: { confirmar(): Promise<void>; moverSeleccion?(delta: -1 | 1): void; volver?(): boolean } | undefined = $state()
  let modalAjusteRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalInformeRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalConsultarVentasRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalSenaEnvaseRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  // Ventanita del PIN del Dueño (T-DIS-04 tanda 0): una sola, encima de todo; la abren G y los modales que piden PIN.
  let ventanaPinRef: { confirmar(): Promise<void> } | undefined = $state()
  // «Cambiar operador» (U; T-PC4-02): lista y PIN del elegido; Esc no cierra mientras espera la respuesta.
  let ventanaCobrosRef: { volver(): boolean } | undefined = $state()
  let modalOperadorRef: { confirmar(): Promise<void>; volver(): boolean } | undefined = $state()
  // «Notas» (T-PC4-08; RF-91): lista y «Nueva nota» son un solo modal para la caja (bandera `notas`).
  let modalNotasRef: { confirmar(): Promise<void>; volver(): boolean } | undefined = $state()
  // Banda o botón, nunca los dos: con cliente asignado o la ✕ de este turno, la nota va al botón de la cabecera.
  const notasBanda = $derived(notasTurno.notasDeLaBanda)
  const vistaNotas = $derived(
    presentacion({ hayBanda: notasBanda.length > 0, cerradaConX: notasTurno.cerradaConX, conCliente: !!ticket.estado.venta?.cliente }),
  )
  const devolucionesApi = crearClienteDevoluciones(api)
  // Lo que quedó sin devolver de un cobro mixto (ADR 0094): se vuelve a leer cada vez que el cobro queda cerrado.
  const clienteDevolucionPartes = crearClienteDevolucionPartes(api)
  let devolucionesSinResolver = $state<DevolucionParte[]>([])
  const textoDevoluciones = $derived(
    `Falta devolver ${formatearPantalla(devolucionesSinResolver.reduce((s, d) => s + d.montoCentavos, 0))} de un cobro.`,
  )
  $effect(() => {
    if (cobro.abierto) return
    void clienteDevolucionPartes.pendientes().then((l) => (devolucionesSinResolver = sinResolver(l)), () => {})
  })
  let modalRapidoRef: { consultarEAN(codigo: string): Promise<void>; confirmar(): Promise<void> } | undefined = $state()

  const audio = crearAudioWeb()

  // Los stores se crean en este orden; se leen entre sí de forma perezosa (callbacks).
  const modales: ModalesCaja = crearModalesCaja({
    audio,
    enfocarCampo: () => enfocarCampo(),
    abrirCajon: (pin) => devolucionesApi.abrirCajon(pin),
    externas: () => ({
      generico: entrada.genericoPendiente !== null,
      pesable: entrada.pesablePendiente !== null,
      rapido: entrada.modalRapidoAbierto,
      espera: esperaAbierta,
      cobro: cobro.abierto,
      reabriendo: cobro.reabriendo,
      esperaQR: cobro.espera !== null,
    }),
  })

  // Cobro de la caja (stores/cobroCaja): estado y operaciones; los $effect se crean más abajo.
  const cobro: CobroCaja = crearCobroCaja({
    audio,
    modalAbierto: () => modales.abierto,
    operandoEspera: () => ops.operandoEspera,
    esperarLecturas: () => colaLecturas.esperar(),
    fijarAviso: (t) => (modales.avisoCaja = t),
    avisoActual: () => modales.avisoCaja,
    fijarVentaAviso: (a) => (modales.ultimaVentaAviso = a),
    abrirVentas: () => modales.abrirModalConsultarVentas(),
    limpiarEntradaCodigo: () => (entrada.entradaCodigo = ''),
    vaciarYEnfocarCodigo: () => {
      if (campoCodigo) campoCodigo.value = ''
      campoCodigo?.focus()
    },
  })
  const esperaQR = $derived(cobro.espera)

  const entrada: EntradaCaja = crearEntradaCaja({ audio, modales, enfocarCampo: () => enfocarCampo() })

  const ops: OperacionesCaja = crearOperacionesCaja({
    audio,
    modales,
    entrada,
    cobro,
    esperarLecturas: () => colaLecturas.esperar(),
    vaciarCampoCodigo: () => {
      if (campoCodigo) campoCodigo.value = ''
    },
    enfocarCodigo: () => campoCodigo?.focus(),
    enfocarCampo: () => enfocarCampo(),
    teclaVerEspera: () => teclaEspera,
  })

  const busq: BusquedaCaja = crearBusquedaCaja({
    audio,
    entrada,
    enfocarCampo: () => enfocarCampo(),
    bloqueado: () => modales.abierto || ops.operandoEspera,
    soloLectura: () => turno.estado.carga !== 'abierto',
  })

  // U-084: el alta rápida desde «No hay resultados», con lo tipeado como nombre. Cancelar vuelve a la búsqueda;
  // si el producto se creó (y entró al ticket), la búsqueda se cierra como al agregar una fila.
  let altaDesdeBusqueda = false
  function crearDesdeBusqueda(): void {
    const texto = buscador.estado.texto.trim()
    entrada.abrirModalRapido()
    // Solo números (4 o más): es un código, no un nombre. «7» de «7 Up» sigue yendo a Nombre.
    const destino = altaDesdeTexto(texto)
    if (destino.codigo !== '') entrada.rapidoCodigo = destino.codigo
    entrada.rapidoNombre = destino.nombre
    altaDesdeBusqueda = true
  }
  function abrirAlta(): void {
    altaDesdeBusqueda = false
    entrada.abrirModalRapido()
  }
  async function confirmarAlta(): Promise<void> {
    await entrada.confirmarProductoRapido()
    if (altaDesdeBusqueda && !entrada.modalRapidoAbierto) busq.cerrarBusqueda()
  }

  const modo = $derived(modoDe({ modal: modales.tipo, busqueda: busquedaAbierta }))
  const teclaAyuda = $derived(teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'ayuda') : null)
  const teclaEspera = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'ver_espera') ?? 'Q') : 'Q')
  const teclaCliente = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'asignar_cliente') ?? 'W') : 'W')
  const teclaFactura = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'alternar_factura') ?? 'C') : 'C')
  const teclaEsperaF3 = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'enviar_espera') ?? 'F3') : 'F3')
  const teclaCobrar = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'cobrar') ?? 'Espacio') : 'Espacio')
  const teclaBorrar = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'borrar_item') ?? 'Supr') : 'Supr')
  const teclaMapa = (accion: string, defecto: string): string =>
    teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, accion) ?? defecto) : defecto
  const teclasCobro = $derived({
    billete1000: teclaMapa('billete_1000', 'F5'),
    billete2000: teclaMapa('billete_2000', 'F6'),
    billete10000: teclaMapa('billete_10000', 'F7'),
    billete20000: teclaMapa('billete_20000', 'F8'),
    justo: teclaMapa('justo', 'J'),
    confirmarImprimir: teclaMapa('confirmar_imprimir', 'P'),
    asignarCliente: teclaMapa('asignar_cliente', 'W'),
    facturarC: teclaMapa('alternar_factura', 'C'),
    medios: {
      EFECTIVO: teclaMapa('medio_efectivo', 'Alt+1'),
      TRANSFERENCIA: teclaMapa('medio_transferencia', 'Alt+2'),
      QR: teclaMapa('medio_qr', 'Alt+3'),
      TARJETA: teclaMapa('medio_tarjeta', 'Alt+4'),
      FIADO: teclaMapa('medio_fiado', 'Alt+5'),
    },
  })
  const accionesHabilitadas = $derived(
    fiadoHabilitado
      ? ACCIONES_IMPLEMENTADAS
      : new Set([...ACCIONES_IMPLEMENTADAS].filter((a) => a !== 'asignar_cliente' && a !== 'cobro_cuenta_corriente')),
  )
  const filas = $derived(teclado.estado.config ? filasAyuda(teclado.estado.config.atajos, accionesHabilitadas) : [])
  const fijas = $derived(teclado.estado.config ? [...filasFijas(teclado.estado.config.fijas), ...FILAS_MEDIO_COBRO, ...FILAS_ESPERA] : [])
  const enviandoModal = $derived(
    turno.estado.enviando || ticket.estado.enviando || espera.estado.enviando || ops.operandoEspera ||
      modales.operandoCobroCC || cobro.operandoQR || modales.operandoCaja || modales.operandoDevoluciones ||
      ventanaPin.enviando || notasTurno.estado.guardando,
  )
  const avisoActivo = $derived(modales.avisoCaja ?? ticket.estado.aviso)
  const tieneCobrosMonitoreados = $derived(cobrosRecibidos.estado.cuentas.some((c) => c.verCobros))
  const cobrosPendientes = $derived(contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas))
  const cobrosNuevos = $derived(idsCobrosNuevos(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas, cobrosRecibidos.estado.vistos))
  // Transferencias que coinciden con un ticket sin cobrar (ADR 0113): mientras sigan sin venta.
  const avisosTicket = $derived(
    cobrosRecibidos.estado.cobros
      .filter(
        (c) => cobrosRecibidos.estado.avisosTicket.includes(c.id) && c.pagoId === null && c.estado === 'ARevisar' && c.motivoARevisar === 'ticket_en_espera',
      )
      .map((c) => ({ ...c, tickets: ticketsSinCobrar(c.tickets) }))
      .filter((c) => c.tickets.length > 0),
  )
  const ocupaOtroTicket = (ventaId: number): boolean => {
    const v = ticket.estado.venta
    return v !== null && v.id !== ventaId && v.items.length > 0
  }
  async function retomarYCobrar(cobroId: number, ventaId: number): Promise<void> {
    const recibido = avisosTicket.find((c) => c.id === cobroId)
    if (modales.abierto || recibido === undefined) return
    const falta = await ops.retomarYCobrar(recibido, ventaId, ocupaOtroTicket(ventaId))
    if (falta === null) return
    await tick()
    modalCobroRef?.mostrarAviso(falta)
  }
  // «Ticket en espera. Te avisamos…» se va con el primer producto del siguiente cliente.
  $effect(() => {
    if (modales.avisoBueno !== null && !modales.avisoBueno.hecho && (ticket.estado.venta?.items.length ?? 0) > 0) modales.avisoCaja = null
  })

  // Lo que ya se hizo («Cajón abierto.», «Ticket cancelado.») se va con lo próximo que entra al ticket (U-003).
  let avisoHechoSeguido = SIN_AVISO_HECHO
  $effect(() => {
    const paso = seguirAvisoHecho(avisoHechoSeguido, modales.avisoBueno, tamanoDelTicket(ticket.estado.venta))
    avisoHechoSeguido = paso.sigue
    if (paso.cerrar) modales.avisoCaja = null
  })

  const itemAjustableSeleccionado = $derived.by(() => {
    const v = ticket.estado.venta
    if (!v || ticket.estado.itemSeleccionadoId === null) return null
    const it = v.items.find((i) => i.id === ticket.estado.itemSeleccionadoId)
    if (!it || it.tipo === 'AJUSTE') return null
    return { id: it.id, descripcion: it.descripcion, importeCentavos: it.importeCentavos }
  })

  // T-PC1-17: el resultado de P (RF-47) se va solo; cada P nuevo reinicia la cuenta.
  const DURACION_MENSAJE_REIMPRESION_MS = 5000
  $effect(() => {
    if (impresora.estado.mensaje === null) return
    const t = setTimeout(() => impresora.cerrarMensaje(), DURACION_MENSAJE_REIMPRESION_MS)
    return () => clearTimeout(t)
  })

  // Lecturas del lector en orden, de a una, sin perderse (hueco 11). Al salir de la caja no se agregan más.
  let desmontada = false
  onDestroy(() => (desmontada = true))
  let descartadasSinAviso = 0
  const colaLecturas = crearColaSerial<string>(async (codigo) => {
    // Si hay otro envío en vuelo (Enter a mano, Supr) o el turno todavía carga, la lectura espera su turno.
    while (!desmontada && (ticket.estado.enviando || turno.estado.carga === 'cargando')) await new Promise((r) => setTimeout(r, 10))
    if (desmontada) return
    if (descartadasSinAviso > 0) {
      descartadasSinAviso--
      return
    }
    if (turno.estado.carga !== 'abierto') {
      audio.error()
      // Si la carga falló, un solo aviso y un solo sonido por todo lo que estaba en cola.
      if (turno.estado.carga === 'error') {
        descartadasSinAviso = colaLecturas.pendientes - 1
        modales.mostrarAvisoLector(avisoLecturasSinCaja(colaLecturas.pendientes))
      } else modales.mostrarAvisoLector(AVISO_SIN_TURNO)
      return
    }
    await ticket.escanear(codigo, 'lector')
  })

  // Con el turno demorado más de 3 s se dice qué está pasando.
  let cargaDemorada = $state(false)
  $effect(() => {
    if (turno.estado.carga !== 'cargando') {
      cargaDemorada = false
      return
    }
    const t = setTimeout(() => (cargaDemorada = true), 3000)
    return () => clearTimeout(t)
  })

  const lecturaFeatures = crearLecturaPendiente(() =>
    clientesApi.obtenerFeatures().then((f) => {
      fiadoHabilitado = f.fiadoEnabled
      controlarLotes = f.controlarLotes
      impresionModo = f.impresionModo
      impresionDefault = f.impresionDefault
    }),
  )
  function cargarFeatures(): void {
    lecturaFeatures.leer()
    cobro.cargarIntegrados()
  }
  // Si no se llegó a leer (N-32: sin «Controlar lotes» faltaban lote y cupón), se pide de nuevo al abrir el cobro.
  $effect(() => {
    if (cobro.abierto) untrack(() => lecturaFeatures.reintentarSiFalto())
  })

  onMount(() => {
    // Las pendientes (banda y cuenta del menú) se piden con el turno ya conocido; la apertura trae las suyas.
    void turno.cargar().then(() => notasTurno.cargar('pendientes'))
    void teclado.cargar()
    cargarFeatures()
    cobro.cargarCuentasCobro()
    void cobrosRecibidos.cargar()
    cobro.leerCobroQR()
    if (turno.estado.carga === 'abierto') {
      void ticket.cargar()
      void panel.cargar()
      void espera.cargar()
    }
    // Las ofertas empiezan y terminan a la medianoche: con la caja abierta, el panel se vuelve a pedir al cambiar el día.
    const cortarDia = alCambiarElDia(() => void panel.cargar())
    // T-DIS-15: antes que el lector (su oyente de captura tiene que correr primero). Sin turno, modal, menú ni cobro no actúa.
    const desinstalarFoco = instalarFocoCaja({
      activo: () => turno.estado.carga === 'abierto' && !modales.abierto && menusCaja.abiertos === 0 && !ventanaPin.abierta && !cobro.abierto && esperaQR === null && !esperaAbierta,
      enfocar: () => enfocarCampo(),
    })
    const desinstalarLector = instalarLector<DestinoLectura>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      // El destino se fija con el modo en que arrancó la ráfaga: si su primera
      // letra abrió la Búsqueda o cerró la ayuda, la lectura entera va adonde
      // iba (hallazgo 1).
      contexto: () => destinoLectura({ modal: modales.tipo, busqueda: busquedaAbierta, turno: turno.estado.carga, menu: menusCaja.abiertos > 0 }),
      alLeer,
    })
    return () => {
      desinstalarLector()
      desinstalarFoco()
      cortarDia()
      cobrosRecibidos.fijarModalCobroAbierto(false)
    }
  })

  // Pagos a proveedores por vencer (RF-43) en la pantalla sin turno: los carga el Dueño una vez (el Cajero no pide la
  // ruta: daría 403); si ya están (los cargó la Gestión), no se piden de nuevo.
  $effect(() => {
    if (operador.estado.rol === 'DUENO') untrack(() => pagosAvisos.cargarUnaVez())
  })

  // Transferencias de cobros de cuenta sin confirmar (ADR 0102): al entrar, al cerrar la ventana del cobro y al cobrar un
  // ticket, que pudo usar una de ellas.
  $effect(() => {
    void modales.ultimaVentaAviso
    if (!modales.cobroCCAbierto) untrack(() => void esperasCuenta.cargar())
  })

  // Cobros de deudas con QR (T-NUE-124, ADR 0128). Al entrar a la caja, uno que quedó esperando (se reinició la PC) vuelve a
  // su ventana, una sola vez; los pagos que llegaron tarde quedan como aviso fijo y suenan al llegar.
  let cobroCuentaVisto = $state<'leyendo' | 'leido' | 'listo'>('leyendo')
  onMount(() => void cobrosCuenta.cargar().then(() => (cobroCuentaVisto = 'leido')))
  $effect(() => {
    if (cobroCuentaVisto !== 'leido' || turno.estado.carga !== 'abierto' || modales.abierto) return
    cobroCuentaVisto = 'listo'
    const c = untrack(() => cobrosCuenta.esperando)
    if (c !== null) untrack(() => void ops.abrirModalCobroCC(c.clienteId))
  })
  $effect(() => {
    if (cobrosCuenta.avisos.length > 0 && cobrosCuenta.hayNuevos()) audio.error()
  })
  const cobrosCuentaApi = crearClienteCobroIntegradoCC(api)
  let resolviendoCuentaQR = $state(false)

  /** «Anotarlo en su cuenta», «Es el cobro de…» o «Lo devolví en Mercado Pago»; con un Cajero, con el PIN del Dueño (RN-21). */
  async function resolverPagoTardio(c: CobroIntegradoCC, d: DecisionTardio): Promise<void> {
    if (resolviendoCuentaQR || modales.abierto) return
    const enviar = async (pin?: string): Promise<ResultadoPin> => {
      resolviendoCuentaQR = true
      try {
        await cobrosCuentaApi.resolverTardio(c.clienteId, c.id, d, pin)
        modales.avisoCaja = null
        if (d === 'anotar') {
          void ops.alCobrarCC({ cliente: { id: c.clienteId }, pago: { medio: 'QR' } })
          modales.avisarBien({ titulo: `Se anotó en la cuenta de ${c.clienteNombre}.`, texto: '', hecho: true })
        }
        else if (typeof d === 'object') modales.avisarBien({ titulo: `Listo: es el cobro de ${d.clienteNombre}.`, texto: 'No se anotó ni se factura de nuevo.', hecho: true })
      } catch (e) {
        if (e instanceof ErrorApi && esErrorDePin(e.codigo) && pin !== undefined) return resultadoErrorPin(e.codigo, e.message)
        if (e instanceof ErrorApi && e.codigo === 'pin_requerido') {
          pedirPin()
          return { listo: true }
        }
        audio.error()
        modales.avisoCaja = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
      } finally {
        resolviendoCuentaQR = false
      }
      await cobrosCuenta.cargar()
      enfocarCampo()
      return { listo: true }
    }
    const pedirPin = () =>
      ventanaPin.pedir({
        para: '',
        que: '',
        linea: `${typeof d === 'object' ? `Unir al cobro de ${d.clienteNombre}` : d === 'anotar' ? 'Anotar en su cuenta' : 'Marcar como devuelto'} el pago de ${formatearPantalla(c.montoPagadoCentavos)}`,
        enviar,
      })
    if (operador.estado.rol === 'CAJERO') pedirPin()
    else await enviar()
  }

  async function entenderCobroCuenta(c: CobroIntegradoCC): Promise<void> {
    try {
      await cobrosCuentaApi.entendido(c.clienteId, c.id)
    } catch (e) {
      audio.error()
      modales.avisoCaja = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
    await cobrosCuenta.cargar()
    enfocarCampo()
  }

  // Un modal que se abre cierra los menús desplegados.
  $effect(() => {
    if (modales.abierto) cerrarMenusCaja()
  })

  // No sonar ni interrumpir con avisos de cobros recibidos mientras hay un cobro abierto (CP-51).
  $effect(() => {
    cobrosRecibidos.fijarModalCobroAbierto(cobro.abierto || esperaQR !== null)
  })

  // T-PC5-08 (RF-89): la Conciliación pide «Consultar ventas» con una venta; se abre apenas hay turno (abierto o
  // sin turno, como Alt+T) y ningún otro modal.
  let ventaPedida = $state<{ ventaId: number; dia: string } | null>(null)
  $effect(() => {
    if (!conOSinTurno || modales.abierto) return
    const p = consultaPedida.tomar()
    if (p === null) return
    ventaPedida = p.ventaId !== null && p.dia !== null ? { ventaId: p.ventaId, dia: p.dia } : null
    modales.abrirModalConsultarVentas()
  })
  $effect(() => {
    if (!modales.consultarVentasAbierto) ventaPedida = null
  })

  // «Ver la venta» del aviso de cuotas (T-NUE-131): el aviso puede ser de otro día; el día sale de la venta.
  async function verVentaDeAviso(ventaId: number): Promise<void> {
    if (modales.abierto) return
    try {
      const { venta } = await devolucionesApi.detalleVenta(ventaId)
      if (modales.abierto) return
      if (!['Confirmada', 'DevueltaParcial', 'Anulada'].includes(venta.estado)) {
        modales.avisoCaja = 'Esa venta todavía no se terminó de cobrar.'
        return
      }
      ventaPedida = { ventaId, dia: hoyLocal(new Date(venta.fechaHora)) }
      modales.abrirModalConsultarVentas()
    } catch (e) {
      audio.error()
      modales.avisoCaja = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
  }

  // Otra pantalla guardó la Configuración: se releen los features (T-PC1-24).
  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    cargarFeatures()
    void teclado.cargar()
    void cobrosRecibidos.cargar()
  })

  // T-PC4-04: los avisos de salud se piden cada vez que el turno pasa a uno abierto (al cargar o al abrir con F).
  $effect(() => {
    saludCaja.alCambiarTurno(turno.estado.carga === 'abierto' ? (turno.estado.turno?.id ?? null) : null)
  })

  // «Conviene hacer un retiro.» (RF-20, propuesta 0135): se pregunta al abrir la caja, cuando entra el Dueño, al cerrarse
  // una ventana (cobrar, retirar, pagar: todo lo que mueve efectivo pasa por una) y al cambiar la configuración.
  $effect(() => {
    void avisos.configuracion
    const c = { turnoId: conTurno ? (turno.estado.turno?.id ?? null) : null, dueno: operador.duenoVerificado, ocupada: modales.abierto }
    untrack(() => avisoRetiro.actualizar(c))
  })
  onDestroy(() => avisoRetiro.actualizar({ turnoId: null, dueno: false, ocupada: false }))

  // Al volver la conexión en vivo se releen los features y lo que no cargó.
  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') {
      // «Sin conexión con el sistema.» ya no es cierto (F-021): se va de la caja y del cobro. El del ticket lo saca su store.
      untrack(() => {
        modales.avisoCaja = sinAvisoDeConexion(modales.avisoCaja)
        cobro.alVolverLaConexion()
        modalCobroRef?.alVolverLaConexion()
      })
      if (teclado.estado.carga === 'error') void teclado.cargar()
      cargarFeatures()
      if (!cobro.cuentasCargadas) cobro.cargarCuentasCobro()
      void cobrosRecibidos.cargar()
      void esperasCuenta.cargar()
      void cobrosCuenta.cargar()
      cobro.leerCobroQR()
      if (!modales.notasAbierto) void notasTurno.cargar('pendientes')
    }
    conexionPrevia = e
  })

  // Sin modal, el foco vive en Buscar (Búsqueda abierta) o en Código (hallazgo 3).
  $effect(() => {
    if (turno.estado.carga === 'abierto' && !modales.abierto) {
      if (busquedaAbierta) panelBusqueda?.enfocar()
      else campoCodigo?.focus()
    }
  })

  // Sin turno la búsqueda es de solo lectura (RF-20); mientras el turno no se conoce, se cierra.
  $effect(() => {
    const carga = turno.estado.carga
    if (carga !== 'abierto' && carga !== 'sin_turno' && buscador.estado.tipo !== null) buscador.cerrar()
  })

  // Sincroniza tickets en espera con el turno y al reconectar WebSocket (T-PC1-14).
  $effect(() => {
    espera.alCambiarEstadoTurno(turno.estado.carga)
  })

  $effect(() => {
    espera.alCambiarConexion(conexion.estado, turno.estado.carga === 'abierto')
  })

  // Si el ticket desaparece (ej. cobro confirmado cuya respuesta se perdió y se
  // recupera al reconectar WS), cerramos cobro/cancelación para no trabar en MODAL.
  $effect(() => {
    if (ticket.estado.venta === null && !ticket.estado.enviando && (cobro.abierto || modales.cancelarAbierto)) {
      cobro.abierto = false
      cobro.paso = 'selector'
      modales.cancelarAbierto = false
    }
  })

  // Los $effect del cobro se crean acá (stores/cobroCaja), después de los de carga, conexión, foco
  // y espera, para conservar el orden de creación.
  cobro.crearEfectos()

  // T-DIS-02: con un modal abierto las teclas visibles se apagan (y Alt no las muestra). Efecto nuevo,
  // al final de los existentes: no cambia el orden de los demás.
  $effect(() => {
    teclasVisibles.modalAbierto(modales.abierto)
  })
  onDestroy(() => teclasVisibles.alPerderFoco())

  function enfocarCampo(): void {
    if (turno.estado.carga !== 'abierto' || modales.abierto) return
    if (busquedaAbierta) panelBusqueda?.enfocar()
    else campoCodigo?.focus()
  }

  // Venta cruzada (RF-84, T-PC5-01): el backend dice si hay aviso; la tarjeta no suena y no toma el foco.
  const cruzadaApi = crearClienteCruzada(api)
  const consultaAviso = crearConsultaAviso((signal) => cruzadaApi.aviso(signal, cerradasDe(ticket.estado.venta?.id ?? 0, cerradasCruzada)))
  let avisoCruzada = $state<AvisoCruzada | null>(null)
  let mostradasCruzada = $state<ReadonlySet<string>>(new Set())
  let cerradasCruzada = $state<ReadonlySet<string>>(leerCerradas())
  let cruzadaBloqueada = $state(false)
  let generacionCruzada = 0
  const cobroOcupado = $derived(cobro.abierto || esperaQR !== null)
  // «Pedir factura» apagado sin un CUIT listo (auditoría U-090): se pregunta una vez por ticket y al cambiar la configuración.
  let sinCuit = $state(false)
  const ventaConProductos = $derived(turno.estado.carga === 'abierto' && ticket.estado.venta?.estado === 'EnCurso' && ticket.estado.venta.items.length > 0 ? ticket.estado.venta.id : null)
  $effect(() => {
    void avisos.configuracion
    if (ventaConProductos === null) return
    void sinCuitListo(api).then((r) => (sinCuit = r))
  })
  const tarjetaCruzada = $derived.by(() => {
    const v = ticket.estado.venta
    return v !== null && tarjetaVisible(avisoCruzada, v.id, cerradasCruzada, cobroOcupado) ? avisoCruzada : null
  })
  $effect(() => {
    const v = ticket.estado.venta
    const firma = v ? v.items.map((i) => `${i.id}:${i.cantidadMilesimas}`).join(',') : ''
    const activa = v !== null && v.estado === 'EnCurso' && v.items.length > 0 && !cobroOcupado
    void firma
    const mia = ++generacionCruzada
    if (!activa || v === null) {
      avisoCruzada = null
      return
    }
    // Sin seguir a las cerradas: al cerrar una no aparece otra encima, recién con el próximo cambio del ticket.
    void untrack(() => consultaAviso.consultar()).then(({ vigente, aviso }) => {
      if (!vigente || mia !== generacionCruzada) return
      avisoCruzada = aviso
    })
  })
  // Cuenta como mostrada (RF-84) recién cuando la zona de avisos la dibuja: detrás de otro aviso no se vio.
  function alVerseLaOferta(): void {
    const v = ticket.estado.venta
    const aviso = avisoCruzada
    if (v === null || aviso === null) return
    const marcar = debeMarcarMostrado(aviso, v.id, mostradasCruzada)
    // El de monto se recuerda aunque ya se hubiera mostrado: al aplicarse cuenta como aceptado.
    if (!marcar && aviso.tipo !== 'MONTO') return
    mostradasCruzada = new Set([...mostradasCruzada, claveAviso(v.id, aviso.ofertaId)])
    if (marcar) void cruzadaApi.mostrado(aviso.ofertaId).catch(() => {})
  }
  // T-NUE-160: el descuento por monto no tiene «Agregar»: se acepta solo cuando llega al ticket, una vez.
  const aceptadasMonto: string[] = []
  $effect(() => {
    const v = ticket.estado.venta
    const ofertaId = untrack(() => montoPorAceptar(v, mostradasCruzada))
    if (v === null || ofertaId === null) return
    const clave = claveAviso(v.id, ofertaId)
    if (aceptadasMonto.includes(clave)) return
    aceptadasMonto.push(clave)
    void cruzadaApi.aceptado(ofertaId).catch(() => {})
  })
  function cerrarCruzada(): void {
    const v = ticket.estado.venta
    if (v === null || avisoCruzada === null) return
    cerradasCruzada = new Set([...cerradasCruzada, claveAviso(v.id, avisoCruzada.ofertaId)])
    guardarCerradas(cerradasCruzada)
  }
  function errorCruzada(e: unknown): void {
    ticket.estado.error = mensajeError(e)
  }
  // «Agregar»: al primer toque la tarjeta se oculta y queda bloqueada (AD-2).
  async function agregarCruzada(): Promise<void> {
    const v = ticket.estado.venta
    const a = avisoCruzada
    if (v === null || a === null || a.complemento === null || cruzadaBloqueada || ticket.estado.enviando) return
    const c = a.complemento
    cruzadaBloqueada = true
    cerrarCruzada()
    try {
      try {
        await cruzadaApi.aceptado(a.ofertaId)
      } catch (e) {
        errorCruzada(e)
        return
      }
      if (c.tipo === 'NORMAL') {
        let mult: number
        try {
          mult = multiplicadorComplemento(c.cantidadMilesimas)
        } catch {
          abrirBusquedaCruzada(c.nombre)
          return
        }
        await ticket.agregarProductoPanel(c.productoId, mult)
        return
      }
      // PESABLE (AD-3): se confirma que el PLU es del producto del aviso; si no, va la búsqueda.
      if (c.plu === null || !esCodigoPLU(String(c.plu))) {
        abrirBusquedaCruzada(c.nombre)
        return
      }
      const res = await ticket.consultarCodigo(String(c.plu))
      if (res.tipo === 'pesable' && res.producto.productoId === c.productoId) {
        if (!entrada.rechazarPesableSinPrecio(res.producto.precioKgCentavos)) entrada.abrirPesable({ ...res.producto, gramosIniciales: c.cantidadMilesimas })
      } else {
        ticket.estado.error = null
        abrirBusquedaCruzada(c.nombre)
      }
    } finally {
      cruzadaBloqueada = false
      enfocarCampo()
    }
  }
  // H3: la búsqueda se abre con el nombre del complemento ya escrito (y buscado).
  function abrirBusquedaCruzada(texto: string): void {
    if (!busquedaAbierta) buscador.abrir('articulo')
    buscador.escribir(texto)
  }

  // «Ver los tickets» desde el Cierre Z: al cerrar la lista vuelve el Cierre Z (auditoría U-083).
  let volverAlCierre = $state(false)
  $effect(() => {
    if (!volverAlCierre) return
    const paso = pasoVolverAlCierre({
      esperaAbierta,
      productosEnTicket: ticket.estado.venta?.items.length ?? 0,
      turnoAbierto: turno.estado.carga === 'abierto',
    })
    if (paso === 'seguir') return
    volverAlCierre = false
    if (paso === 'reabrir') untrack(() => modales.abrirModalCaja('cierre_z'))
  })

  // T-DIS-02: el botón de «En espera» hace lo mismo que F3 (con ítems) o que Q (ticket vacío con tickets en espera).
  function alPulsarEspera(): void {
    if ((ticket.estado.venta?.items.length ?? 0) === 0 && espera.estado.cantidad > 0) ops.abrirEspera()
    else void ops.pausarTicket()
  }

  const ventaExtra = crearClienteVentaExtra(api)
  let notaTicketRef: { confirmar(): Promise<void> } | undefined = $state()

  // Y con el cierre de la caja: ese ticket ya no se recupera (F-019).
  $effect(() => {
    const carga = turno.estado.carga
    const id = turno.estado.turno?.id ?? null
    if (carga === 'abierto' || carga === 'sin_turno') untrack(() => descarteEspera.alCambiarTurno(carga === 'abierto' ? id : null))
  })

  // El aviso de «Descartaste el ticket…» se va con el próximo producto.
  let ultimoAlDescartar: number | null | undefined
  $effect(() => {
    const ultimo = ticket.estado.venta?.ultimoItemId ?? null
    if (descarteEspera.descartado === null) ultimoAlDescartar = undefined
    else if (ultimoAlDescartar === undefined) ultimoAlDescartar = ultimo
    else if (ultimo !== null && ultimo !== ultimoAlDescartar) descarteEspera.olvidar()
  })
  async function guardarNotaTicket(nota: string): Promise<void> {
    const v = ticket.estado.venta
    if (v !== null) ticket.establecerVenta(await ventaExtra.guardarNota(v.id, nota))
  }
  /** Rubro de la insignia del ticket: el del renglón o, si no llega, el del panel de rápidos. */
  const rubrosDelPanel = $derived.by(() => {
    const p = panel.estado.panel
    return new Map([...(p?.masUsados ?? []), ...(p?.categorias.flatMap((c) => c.productos) ?? [])].map((x) => [x.productoId, x.rubroNombre]))
  })
  const rubroDe = (it: ItemTicket): string | null => it.rubroNombre ?? (it.productoId === null ? null : (rubrosDelPanel.get(it.productoId) ?? null))

  // T-DIS-02: la X de cada fila quita la fila entera en un solo pedido (RF-02).
  async function quitarFila(id: number): Promise<void> {
    if (modales.abierto || ops.operandoEspera || ticket.estado.enviando) return
    ticket.seleccionarItem(id)
    const quitada = await quitarFilaCompleta({
      sigueFila: () => ordenarTicket(ticket.estado.venta?.items ?? [], ticket.estado.venta).some((i) => i.id === id),
      seleccionada: () => ticket.estado.itemSeleccionadoId === id,
      modalAbierto: () => modales.abierto,
      cambio: () => String(ticket.estado.venta?.items.find((i) => i.id === id)?.cantidadMilesimas ?? ''),
      enviando: () => ticket.estado.enviando,
      hayError: () => !!ticket.estado.error,
      suprimir: () => ticket.quitarSeleccionado(),
      pausa: (ms) => new Promise((r) => setTimeout(r, ms)),
    })
    if (!quitada && !ticket.estado.error) modales.avisoCaja = TXT_NO_SE_PUDO_QUITAR
    enfocarCampo()
  }

  /** Quita la letra de consultar_precio del principio de una lectura que abrió el consultor. */
  function sinTeclaConsultor(codigo: string): string {
    const tecla = teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'consultar_precio') : null
    if (tecla !== null && tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla) return codigo.slice(1)
    return codigo
  }

  // Destino de cada lectura según el modo en que arrancó (RN-15, CP-37, CP-38).
  function alLeer(codigo: string, d: DestinoLectura): void {
    // La decisión es pura (teclado/lecturaCaja); acá se aplican el audio, los avisos y la cola.
    // Protección ADR 0013: si la 1ª tecla de la ráfaga abrió cobro, Q, H, W, Alt+W o F11, se ignora toda la lectura.
    const dec = decidirLectura(codigo, d, {
      banderas: modales.estado,
      codigoSinTeclaConsultor: sinTeclaConsultor(codigo),
      ticketEnviando: ticket.estado.enviando,
      operandoEspera: ops.operandoEspera,
      esperaEnviando: espera.estado.enviando,
      busquedaAbierta,
      entradaCodigo: entrada.entradaCodigo,
      multiplicador: ticket.estado.multiplicador,
      colaLlena: false,
    })
    if (dec.tipo === 'error') {
      audio.error()
      modales.mostrarAvisoLector(dec.aviso)
    } else if (dec.tipo === 'consultor') {
      // Consultor V: la lectura llena su campo y consulta sola (RF-30, RN-15).
      ops.consultorCodigo = dec.codigo
      void ops.consultarPrecio(dec.codigo, 'lector')
    } else if (dec.tipo === 'rapido') {
      entrada.rapidoCodigo = dec.codigo
      entrada.rapidoError = null
      void modalRapidoRef?.consultarEAN(dec.codigo)
    } else if (dec.tipo === 'ticket') {
      // Al ticket: reemplaza lo tecleado a mano (conserva N*) y se lleva el
      // multiplicador fijado (hallazgo 9); en Búsqueda, la búsqueda sigue abierta.
      if (dec.limpiarEntrada) {
        entrada.entradaCodigo = ''
        if (campoCodigo) campoCodigo.value = ''
      }
      if (dec.tomarMultiplicador) ticket.tomarMultiplicador()
      if (!colaLecturas.encolar(dec.entrada)) {
        audio.error()
        modales.mostrarAvisoLector(TXT_ESPERA)
      }
    }
  }

  function cancelarModalActivo(): void {
    switch (modalActivo(modales.estado, 'cancelar')) {
      case 'pin': return ventanaPin.cancelar()
      case 'transferenciaRepetida': return transferenciaRepetida.esLaMisma()
      case 'operador': return modalOperadorRef?.volver() ? undefined : modales.cerrarOperador()
      case 'notas': return modalNotasRef?.volver() ? undefined : modales.cerrarNotas()
      case 'devolucionesPartes': return modales.cerrarDevolucionesPartes()
      case 'avisosSalud': return modales.cerrarAvisosSalud()
      case 'notaTicket': return modales.cerrarNotaTicket()
      case 'informe': return modalInformeRef?.volver?.() ? undefined : modales.cerrarModalInforme()
      case 'ajuste': return modalAjusteRef?.volver?.() ? undefined : ops.cerrarModalAjuste()
      case 'consultarVentas': return modalConsultarVentasRef?.volver?.() ? undefined : modales.cerrarModalConsultarVentas()
      case 'senaEnvase': return modalSenaEnvaseRef?.volver?.() ? undefined : ops.cerrarModalSenaEnvase()
      case 'caja': return modalCajaRef?.volver?.() ? undefined : modales.cerrarModalCaja()
      case 'ayuda': modales.ayudaAbierta = false; return
      case 'consultor': return ops.cerrarConsultor()
      case 'espera': return ops.volverEspera()
      case 'cliente': return modalClienteRef?.volver?.() ? undefined : cerrarCliente()
      case 'cobroCC': return modalCobroCCRef?.volver() ? undefined : ops.cerrarModalCobroCC()
      case 'esperaQR': return cobro.escEnLaEspera()
      case 'cobro': return modalCobroRef?.volver() ? undefined : cobro.cerrarModalCobro()
      case 'cancelar': return ops.cerrarModalCancelar()
      case 'fondo': return ops.cerrarModalFondo()
      case 'generico': return entrada.cerrarModalGenerico()
      case 'pesable': return entrada.cerrarModalPesable()
      case 'rapido': return entrada.cerrarModalRapido()
      case 'cobrosRecibidos': return void ventanaCobrosRef?.volver()
    }
  }

  async function confirmarModalActivo(): Promise<void> {
    const cual = modalActivo(modales.estado, 'confirmar')
    // Enter con un botón enfocado (se llega con Tab): lo acciona, no confirma el modal.
    // En «Cobros recibidos» Enter no confirma nada, pero sí acciona el botón enfocado («¿Facturar $X?», «Facturar igual»).
    if ((cual !== null && cual !== 'pin') || (cual === null && modales.estado.cobrosRecibidos)) {
      const b = botonAActivar(document.activeElement as HTMLButtonElement | null)
      if (b !== null) {
        b.click()
        return
      }
    }
    switch (cual) {
      case 'pin': return await ventanaPinRef?.confirmar()
      case 'transferenciaRepetida': return
      case 'operador': return await modalOperadorRef?.confirmar()
      case 'notas': return await modalNotasRef?.confirmar()
      case 'devolucionesPartes': return
      case 'avisosSalud': return modales.cerrarAvisosSalud()
      case 'notaTicket': return await notaTicketRef?.confirmar()
      case 'informe': return await modalInformeRef?.confirmar()
      case 'ajuste': return await modalAjusteRef?.confirmar()
      case 'consultarVentas': return await modalConsultarVentasRef?.confirmar()
      case 'senaEnvase': return await modalSenaEnvaseRef?.confirmar()
      case 'caja': return await modalCajaRef?.confirmar()
      case 'ayuda': modales.ayudaAbierta = false; return
      case 'consultor': return consultorNombre.elegirMarcada(ops.consultorCodigo) ? undefined : await ops.consultarPrecio(ops.consultorCodigo, 'teclado')
      case 'espera': return await ops.confirmarEspera()
      case 'cliente': return await modalClienteRef?.confirmar()
      case 'cobroCC': return await modalCobroCCRef?.confirmar()
      case 'cobro': return await modalCobroRef?.confirmar(false)
      case 'cancelar': return await modalCancelarRef?.confirmar()
      case 'fondo': return await ops.confirmarFondo()
      case 'generico': return await entrada.confirmarGenerico()
      case 'pesable': return modalPesableRef?.confirmar()
      case 'rapido': return await modalRapidoRef?.confirmar()
    }
  }

  // Retiro, ingreso o pago a proveedor anotado (U-053): la ventana se cierra y la caja dice qué quedó.
  function alAnotarMovimiento(m: MovimientoCaja): void {
    modales.modalCaja = null
    modales.avisarBien(avisoMovimientoAnotado(m))
  }

  // «Salir» del Dueño verificado (RF-32): sin PIN; el foco vuelve a Código.
  const teclaOperadorTexto = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'cambiar_usuario') ?? 'U') : 'U')
  async function salirOperador(): Promise<void> {
    try {
      await operador.salir()
    } catch (e) {
      modales.avisoCaja = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
    enfocarCampo()
  }

  function cerrarAvisoActivo(): void {
    operador.cerrarSinPermiso()
    modales.avisoCaja = null
    ticket.cerrarAviso()
    enfocarCampo()
  }

  // «Tickets en espera» (RF-02, CP-98): 1 a 9 retoman el de esa fila; una lectura del lector no retoma nada (RN-15).
  const teclasListaEspera = crearTeclasListaEspera(() => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS)
  function retomarPorNumero(n: number): void {
    const id = espera.ticketNumero(n)
    if (id === null) return
    teclasListaEspera.numero(() => {
      if (esperaAbierta && espera.estado.editando === null && descarteEspera.pendiente === null) void ops.retomarTicket(id)
    })
  }

  // Tabla acción -> manejador (teclado/despachoCaja); cada acción tiene el suyo.
  // RF-19: alterna la insignia del elegido; sin control en el elegido no hace nada.
  function alternarStock(): void {
    const f = buscador.estado.resultados[buscador.estado.seleccion]
    const d = decidirAlternarStock(f)
    if (d === 'alternar') verStock = !verStock
    else if (d === 'error') audio.error()
  }

  // «+» y «−» de un renglón: los botones y las teclas + / - hacen exactamente lo mismo (propuesta 0161-35).
  function sumarRenglon(id: number): void {
    if (modales.abierto || ops.operandoEspera) return
    void ticket.sumarItem(id).then(() => enfocarCampo())
  }
  function restarRenglon(id: number): void {
    // Igual que Supr: una unidad menos y, con una sola, quita la fila (D6).
    if (modales.abierto || ops.operandoEspera) return
    ticket.seleccionarItem(id)
    void ticket.suprimirSeleccionado().then(() => enfocarCampo())
  }
  /** Las teclas andan solo donde el renglón elegido tiene los botones (un pesable no los tiene). */
  function pasoRenglon(paso: (id: number) => void): void {
    pasoDeRenglon(ticket.estado.venta?.items ?? [], ticket.estado.itemSeleccionadoId, paso, () => audio.error())
  }

  const despachar = crearDespachoCaja({
    abrir_modal: () => ops.abrirModalFondo(),
    cancelar: () => cancelarModalActivo(),
    confirmar: () => void confirmarModalActivo(),
    reintentar: () => void turno.cargar(),
    cerrar_aviso: () => cerrarAvisoActivo(),
    subir: () => ticket.moverSeleccion(-1),
    bajar: () => ticket.moverSeleccion(1),
    suprimir: () => void ticket.suprimirSeleccionado(),
    sumar_uno: () => pasoRenglon(sumarRenglon),
    restar_uno: () => pasoRenglon(restarRenglon),
    enviar_codigo: () => void entrada.enviarCodigoActual(),
    crear_producto: () => abrirAlta(),
    limpiar_entrada: () => entrada.limpiarTodoEntrada(),
    abrir_busqueda: (ev) => busq.abrirBusqueda(ev),
    cerrar_busqueda: () => busq.cerrarBusqueda(),
    abrir_ayuda: () => (modales.ayudaAbierta = true),
    cambiar_pestana: (ev) => busq.cambiarPestanaDesdeTecla(ev),
    abrir_consultor: () => ops.abrirConsultor(),
    elegir_resultado: () => void busq.elegirResultado(),
    resultado_anterior: () => buscador.anterior(),
    resultado_siguiente: () => buscador.siguiente(),
    enviar_espera: () => void (esperaQR !== null ? ops.atenderAOtro() : ops.pausarTicket()),
    ver_espera: () => ops.abrirEspera(),
    espera_anterior: () => espera.moverSeleccion(-1),
    espera_siguiente: () => espera.moverSeleccion(1),
    espera_numero: (ev) => retomarPorNumero(Number(ev.key)),
    espera_sena: () => espera.editarSena(),
    consultor_anterior: () => consultorNombre.mover(-1),
    consultor_siguiente: () => consultorNombre.mover(1),
    abrir_asignar_cliente: () => (cobro.abierto ? cambiarClienteDesdeFiado() : ops.abrirModalCliente()),
    abrir_cobro_cc: () => void ops.abrirModalCobroCC(),
    cliente_anterior: () => modalClienteRef?.moverSeleccion(-1),
    cliente_siguiente: () => modalClienteRef?.moverSeleccion(1),
    abrir_cobro: () => void cobro.abrirModalCobro(),
    cancelar_ticket: () => void ops.iniciarCancelacionTicket(),
    alternar_factura: () => void ops.alternarFacturaTicket(),
    elegir_efectivo: () => modalCobroRef?.elegirEfectivo(),
    elegir_transferencia: () => modalCobroRef?.elegirTransferencia(),
    elegir_qr: () => modalCobroRef?.elegirQr(),
    elegir_tarjeta: () => modalCobroRef?.elegirTarjeta(),
    elegir_fiado: () => modalCobroRef?.elegirFiado(),
    medio_anterior: () => cobroConMedios()?.moverMedio(-1),
    medio_siguiente: () => cobroConMedios()?.moverMedio(1),
    rubro_anterior: () => moverRubro(-1),
    rubro_siguiente: () => moverRubro(1),
    billete_1000: () => modalCobroRef?.aplicarBillete('billete_1000'),
    billete_2000: () => modalCobroRef?.aplicarBillete('billete_2000'),
    billete_10000: () => modalCobroRef?.aplicarBillete('billete_10000'),
    billete_20000: () => modalCobroRef?.aplicarBillete('billete_20000'),
    justo: () => modalCobroRef?.agregarPago(),
    confirmar_imprimir: () => void modalCobroRef?.confirmar(true),
    reimprimir_ultimo: () => void impresora.reimprimirUltimo(),
    abrir_retiro: () => modales.abrirModalCaja('retiro'),
    abrir_ingreso: () => modales.abrirModalCaja('ingreso'),
    abrir_pago_proveedor: () => modales.abrirModalCaja('pago_proveedor'),
    abrir_declaracion: () => modales.abrirModalCaja('declaracion'),
    abrir_cierre_x: () => modales.abrirModalCaja('cierre_x'),
    abrir_cierre_z: () => modales.abrirModalCaja('cierre_z'),
    avisar_ticket_en_curso: () => ops.avisarTicketEnCurso(),
    abrir_reimprimir_cierre: () => modales.abrirModalCaja('reimprimir_cierre'),
    abrir_recargo: () => ops.abrirModalAjuste('RECARGO'),
    abrir_descuento: () => ops.abrirModalAjuste('DESCUENTO'),
    abrir_cajon: () => modales.abrirModalCajon(),
    abrir_consultar_ventas: () => modales.abrirModalConsultarVentas(),
    abrir_etiquetas: () => irA(hrefGestion('etiquetas')),
    abrir_operador: () => modales.abrirOperador(),
    ver_stock: alternarStock,
    abrir_informe_ventas: () => modales.abrirModalInforme(),
    proveedor_anterior: () => modalCajaRef?.moverSeleccion?.(-1),
    cierre_anterior: () => modalCajaRef?.moverSeleccion?.(-1),
    proveedor_siguiente: () => modalCajaRef?.moverSeleccion?.(1),
    cierre_siguiente: () => modalCajaRef?.moverSeleccion?.(1),
    no_disponible: () => {
      if (cobro.abierto) modalCobroRef?.mostrarAviso(TXT_NO_DISPONIBLE)
      else modales.avisoCaja = TXT_NO_DISPONIBLE
    },
    // La tecla de un medio sin cuenta en el cobro (o con el fiado apagado): el aviso dice qué falta; sin enlace (propuesta 0059).
    sin_cuenta_transferencia: () => modalCobroRef?.mostrarAviso(textoSinCuenta('TRANSFERENCIA')),
    sin_cuenta_qr: () => modalCobroRef?.mostrarAviso(textoSinCuenta('QR')),
    sin_cuenta_tarjeta: () => modalCobroRef?.mostrarAviso(textoSinCuenta('TARJETA')),
    fiado_apagado: () => modalCobroRef?.mostrarAviso(TXT_FIADO_APAGADO),
  })

  // Menús de la cabecera (T-DIS-02). Hacen lo mismo que el atajo: las funciones validan igual.
  const conTurno = $derived(turno.estado.carga === 'abierto')
  const delSistema = $derived(
    avisosDelSistema({
      rol: operador.estado.rol,
      ticketVacio: (ticket.estado.venta?.items.length ?? 0) === 0,
      salud: saludCaja.avisos,
      convieneRetiro: avisoRetiro.visible && conTurno && operador.duenoVerificado && !cobroOcupado,
    }),
  )

  const conOSinTurno = $derived(turno.estado.carga === 'abierto' || turno.estado.carga === 'sin_turno')
  // «Caja y turno» (C-Menus). El candado marca lo que pide PIN (RN-21).
  const gruposCaja = $derived<GrupoMenuCaja[]>([
    {
      titulo: 'Movimientos',
      items: [
        { id: 'retiro', texto: 'Retiro de efectivo', icono: 'menos', tecla: teclaMapa('retiro', 'R'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('retiro') },
        { id: 'ingreso', texto: 'Ingreso de efectivo', icono: 'mas', tecla: teclaMapa('ingreso_valores', 'Alt+I'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('ingreso') },
        { id: 'pago-proveedor', texto: 'Pago a proveedor', icono: 'transferencia', tecla: teclaMapa('pago_proveedores', 'Y'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('pago_proveedor') },
        { id: 'abrir-cajon', texto: 'Abrir el cajón', icono: 'cajon', candado: true, tecla: teclaMapa('abrir_cajon', 'G'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalCajon() },
      ],
    },
    {
      titulo: 'Cierres',
      items: [
        ...itemsAbrirTurno(turno.estado.carga, teclaMapa('fondo_fijo', 'F'), ops.abrirModalFondo),
        { id: 'declaracion', texto: 'Contar el efectivo', icono: 'efectivo', tecla: teclaMapa('declaracion_caja', 'F2'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('declaracion') },
        { id: 'cierre-x', texto: 'Cómo va el turno', icono: 'fiado', tecla: teclaMapa('cierre_x', 'X'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('cierre_x') },
        {
          id: 'cierre-z',
          texto: 'Cerrar el turno',
          icono: 'candado',
          tecla: teclaMapa('cierre_z', 'Z'),
          deshabilitado: !conTurno,
          onElegir: () => ((ticket.estado.venta?.items.length ?? 0) > 0 ? ops.avisarTicketEnCurso() : modales.abrirModalCaja('cierre_z')),
        },
        { id: 'reimprimir-cierres', texto: 'Cierres anteriores', icono: 'impresora', tecla: teclaMapa('reimprimir_cierres', 'F6'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalCaja('reimprimir_cierre') },
      ],
    },
    {
      titulo: '',
      items: [
        { id: 'avisos-salud', texto: 'Cómo está el sistema', icono: 'info', onElegir: () => modales.abrirAvisosSalud() },
        { id: 'cambiar-usuario', texto: 'Cambiar de usuario', icono: 'usuario', tecla: teclaOperadorTexto, onElegir: () => modales.abrirOperador() },
        ...(operador.operador?.rol === 'DUENO' && operador.operador.duenoVerificado
          ? [{ id: 'salir-dueno', texto: 'Salir del modo Dueño', icono: 'candado' as const, onElegir: () => void salirOperador() }]
          : []),
      ],
    },
  ])
  // Aviso de teclas con Alt (C-Venta-con-Alt): las que no tienen un botón a la vista.
  const teclasAlt = $derived([
    { teclas: [teclaMapa('buscar_articulo', 'A')], accion: 'buscar por código' },
    { teclas: [teclaBorrar], accion: 'quitar uno' },
    { teclas: [teclaMapa('sumar_uno', '+'), teclaMapa('restar_uno', '-')], accion: 'sumar o restar' },
    { teclas: [teclaEsperaF3], accion: 'a espera' },
    { teclas: [teclaMapa('cancelar_ticket', 'F11')], accion: 'cancelar' },
    { teclas: [teclaMapa('abrir_cajon', 'G')], accion: 'cajón' },
  ])

  function accionDe(ev: KeyboardEvent): ReturnType<typeof accionCaja> {
    return accionCaja(ev, {
      turno: turno.estado.carga,
      modalAbierto: modales.abierto,
      enviando: enviandoModal,
      aviso: avisoActivo !== null,
      hayEntrada: entrada.entradaCodigo.trim().length > 0,
      tieneMultiplicador: ticket.estado.multiplicador > 1,
      hayInexistente: ticket.estado.codigoInexistente !== null || ticket.estado.error !== null,
      // U-068: Enter abre el alta solo con el aviso del código a la vista y sin un botón o enlace enfocado.
      codigoSinProducto:
        ticket.estado.codigoInexistente !== null && !ticket.estado.enviando && !(ev.target instanceof Element && ev.target.closest('button, a, select') !== null),
      mapa: teclado.estado.mapa,
      busqueda: busquedaAbierta,
      ayudaAbierta: modales.ayudaAbierta,
      esperaAbierta,
      esperaSena: espera.estado.editando !== null,
      esperaPregunta: descarteEspera.pendiente !== null,
      consultorAbierto: modales.consultorAbierto,
      clienteAbierto: modales.clienteAbierto,
      cobroCCAbierto: modales.cobroCCAbierto,
      cobroAbierto: cobro.abierto,
      cobroPaso: cobro.paso,
      esperandoQR: esperaQR !== null,
      puedeAtenderAOtro: esperaQR !== null && puedeAtenderAOtro(esperaQR, cobro.restoTrasTramo(esperaQR), ticket.estado.venta?.pagosParciales ?? []),
      cancelarAbierto: modales.cancelarAbierto,
      ticketConItems: (ticket.estado.venta?.items.length ?? 0) > 0,
      pagoProveedorAbierto: modales.modalCaja === 'pago_proveedor',
      reimprimirCierreAbierto: modales.modalCaja === 'reimprimir_cierre',
      fiadoHabilitado,
      transferenciaHabilitada: cobro.transferenciaHabilitada,
      qrHabilitado: cobro.qrHabilitado,
      tarjetaHabilitada: cobro.tarjetaHabilitada,
      cobroMedioCambiable: cobroConMedios()?.medioCambiable() ?? false,
      flechaOcupada: flechaOcupada(ev),
      cobroFaltaCliente: modalCobroRef?.faltaCliente() ?? false,
      cobroPuedeFacturar: modalCobroRef?.puedePedirFactura() ?? false,
      enCampoTexto: cobro.enCampoTexto,
      enRafaga: esDeRafaga(ev),
      pinAbierto: ventanaPin.abierta,
      repetidaAbierta: transferenciaRepetida.abierta,
    })
  }

  const tapada = (): boolean => modales.abierto || menusCaja.abiertos > 0 || ventanaPin.abierta
  const esCampoTexto = (e: EventTarget | null): boolean => e instanceof HTMLElement && (e.matches('input, textarea, select') || e.isContentEditable)

  // La F apretada antes de saber el turno (o las teclas) abre el fondo apenas se sabe que no hay turno. Igual Alt+T,
  // Alt+E, Alt+Z y U, que andan con o sin turno (N-29). Ninguna tecla que toque el ticket espera.
  const teclaEnEspera = crearTeclaEnEspera<KeyboardEvent>()
  $effect(() => {
    if (turno.estado.carga === 'cargando' || teclado.estado.carga === 'cargando') return
    untrack(() => {
      const ev = teclaEnEspera.tomar()
      if (ev === null || tapada()) return
      const accion = accionDe(ev)
      if (ACCIONES_QUE_ESPERAN.has(accion)) despachar(accion, ev)
    })
  })

  function alTeclear(ev: KeyboardEvent): void {
    // La columna de cobros no es un modal: Esc la cierra si no hay otra cosa que Esc tenga que cerrar antes.
    if (ev.key === 'Escape' && modales.cobrosRecibidosAbierto && !modales.abierto && !busquedaAbierta && !ventanaPin.abierta && menusCaja.abiertos === 0 && entrada.entradaCodigo === '') {
      ev.preventDefault()
      modales.cerrarCobrosRecibidos()
      return
    }
    if (turno.estado.carga === 'cargando' || teclado.estado.carga === 'cargando') {
      if (tapada() || esCampoTexto(ev.target)) teclaEnEspera.descartar()
      else teclaEnEspera.anotar(ev, esDeRafaga(ev))
    }
    if (esperaAbierta && teclasListaEspera.tragar(ev)) {
      ev.preventDefault()
      return
    }
    const accion = accionDe(ev)
    if (accion === 'ninguna') return
    ev.preventDefault()
    if (ops.operandoEspera && !modales.abierto) return
    despachar(accion, ev)
  }

</script>

<svelte:window
  onkeydown={alTeclear}
  onpointerdowncapture={() => teclaEnEspera.descartar()}
  onkeydowncapture={(ev) => teclasVisibles.alPresionar(ev)}
  onkeyup={(ev) => teclasVisibles.alSoltar(ev)}
  onblur={() => teclasVisibles.alPerderFoco()}
/>

<div class="flex h-full min-h-0 flex-col bg-fondo font-sans text-texto text-tinta {teclasVisibles.estado.visible ? 'con-teclas' : 'sin-teclas'}">

<CajaCabecera
  nombre={sesion.dispositivo?.nombre ?? ''}
  {modo}
  enPausa={menusCaja.abiertos > 0}
  cobrando={cobro.abierto || esperaQR !== null}
  conexion={conexion.estado}
  turno={turno.estado.carga === 'abierto' ? turno.estado.turno : null}
  sinTurno={turno.estado.carga === 'sin_turno'}
  teclaAyuda={teclaAyuda || 'H'}
  {gruposCaja}
  operador={operador.operador}
  notas={notasTurno.estado.pendientes.length}
  onAbrirNotas={() => modales.abrirNotas()}
  onAbrirAyuda={() => (modales.ayudaAbierta = true)}
  onMenuCerrado={enfocarCampo}
/>

  {#if teclado.estado.carga === 'error'}
    <div class="mx-3 mt-3 flex shrink-0 flex-col">
      <Aviso tipo="error" rol="alert" titulo={teclado.estado.error ?? ''}>
        {#snippet acciones()}<Boton tamano="chico" sinFoco onclick={() => void teclado.cargar()}>Reintentar</Boton>{/snippet}
      </Aviso>
    </div>
  {/if}

  {#snippet avisos()}
    <CajaAvisos
      modalAbierto={modales.abierto}
      codigoInexistente={ticket.estado.codigoInexistente}
      errorTicket={ticket.estado.error && !modales.abierto && !operador.estado.sinPermiso ? avisoConSalida(ticket.estado.error) : null}
      devoluciones={devolucionesSinResolver.length > 0 && !cobro.abierto ? textoDevoluciones : null}
      onVerDevoluciones={modales.abrirDevolucionesPartes}
      oferta={turno.estado.carga === 'abierto' && tarjetaCruzada !== null ? { texto: tarjetaCruzada.texto, faltaUna: tarjetaCruzada.faltaUna, agregable: conAgregar(tarjetaCruzada), bloqueada: cruzadaBloqueada } : null}
      onOfertaALaVista={alVerseLaOferta}
      onAgregarOferta={() => void agregarCruzada()}
      onCerrarOferta={cerrarCruzada}
      avisosImpresora={impresora.estado.avisos}
      qrPagados={cobroQR.estado.pagados}
      qrSinVenta={cobroQR.estado.sinVenta}
      qrNoCobrado={cobro.noCobradoQR}
      avisosTicket={turno.estado.carga === 'abierto' ? avisosTicket : []}
      ocupaOtroTicket={(t) => ocupaOtroTicket(t.ventaId)}
      ticketDeshabilitado={modales.abierto || ops.operandoEspera}
      onRetomarTicket={(cobroId, t) => void retomarYCobrar(cobroId, t.ventaId)}
      onCerrarTicket={(cobroId) => {
        cobrosRecibidos.cerrarAvisoTicket(cobroId)
        enfocarCampo()
      }}
      avisosCuenta={turno.estado.carga === 'abierto' ? esperasCuenta.avisos : []}
      onAbrirCuenta={(id) => void ops.abrirModalCobroCC(id)}
      onCerrarCuenta={(id) => { esperasCuenta.cerrar(id); enfocarCampo() }}
      avisosCuentaQR={turno.estado.carga === 'abierto' ? cobrosCuenta.avisos : []}
      {resolviendoCuentaQR}
      onResolverCuentaQR={(c, d) => void resolverPagoTardio(c, d)}
      onEntendidoCuentaQR={(c) => void entenderCobroCuenta(c)}
      avisosCuotas={cobroQR.estado.avisosCuotas}
      ventaAbiertaId={ticket.estado.venta?.id ?? null}
      onVerVentaCuotas={(id) => void verVentaDeAviso(id)}
      onCerrarCuotas={(id) => { void cobro.entenderPagoQR(id); enfocarCampo() }}
      {resumenTope}
      turnoId={turno.estado.turno?.id ?? null}
      mensajeReimpresion={impresora.estado.mensaje}
      avisoCaja={avisoConSalida(avisoActivo)}
      avisoBueno={modales.avisoBueno}
      sinPermiso={operador.estado.sinPermiso}
      nota={vistaNotas === 'banda' && (ticket.estado.venta?.items.length ?? 0) === 0 ? { notas: notasBanda, error: notasTurno.estado.errorMarcar } : null}
      convieneRetiro={delSistema.convieneRetiro}
      onHacerRetiro={() => modales.abrirModalCaja('retiro')}
      onCerrarRetiro={() => { avisoRetiro.cerrar(); enfocarCampo() }}
      avisosSalud={delSistema.salud}
      onVerAvisosSalud={() => modales.abrirAvisosSalud()}
      onCerrarSalud={() => { saludCaja.descartar(); enfocarCampo() }}
      onHechaNota={(id) => void notasTurno.marcar(id)}
      onVerNotas={() => modales.abrirNotas()}
      onCerrarNota={() => notasTurno.cerrarBanda()}
      onCerrarErrorNota={() => notasTurno.limpiarErrorMarcar()}
      onCerrarSinPermiso={() => { operador.cerrarSinPermiso(); enfocarCampo() }}
      onCambiarOperador={() => modales.abrirOperador()}
      onCrearProducto={abrirAlta}
      onDescartarCodigo={entrada.limpiarTodoEntrada}
      onCerrarImpresora={(objeto) => impresora.cerrarAviso(objeto)}
      onEntendidoQR={(id) => void cobro.entenderPagoQR(id)}
      onCerrarNoCobrado={() => (cobro.noCobradoQR = null)}
      onCerrarAvisoCaja={cerrarAvisoActivo}
    />
  {/snippet}

  {#if turno.estado.carga === 'abierto' || turno.estado.carga === 'sin_turno'}
    {@const abierta = turno.estado.carga === 'abierto'}
    {@const venta = abierta ? ticket.estado.venta : null}
    {@const items = venta?.items ?? []}

    <div class="teclas-encima flex min-h-0 flex-1 gap-3 p-3">
      <section aria-label="Ticket" class="flex min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie">
        <!-- Grilla de código y ticket: la búsqueda se superpone a las dos (PanelBusqueda). -->
        <div class="relative grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_auto] grid-rows-[auto_minmax(0,1fr)]">
          <div class="col-start-1 row-start-1 min-w-0 border-b border-linea py-2.5 pr-2 pl-3">
            {#if abierta}
              <label class="sr-only" for="campo-codigo">Código</label>
              <div
                class="flex h-10 min-w-0 items-center gap-2 rounded-control border-2 bg-superficie px-2.5 {busquedaAbierta ? 'invisible' : ''} {ticket.estado.codigoInexistente !== null
                  ? 'border-error-contorno'
                  : 'border-azul'}"
                data-testid="campo-codigo-caja"
                data-error={ticket.estado.codigoInexistente !== null ? 'true' : 'false'}
              >
                <Icono nombre="codigo" tamano={18} class="text-azul" />
                {#if ticket.estado.multiplicador > 1}
                  <span class="sobre-azul shrink-0 rounded-etiqueta bg-azul px-1.5 text-panel font-extrabold text-white" data-testid="multiplicador-activo">
                    {ticket.estado.multiplicador}×
                  </span>
                {/if}
                <input
                  id="campo-codigo"
                  bind:this={campoCodigo}
                  value={entrada.entradaCodigo}
                  onkeydown={entrada.alTeclearCodigo}
                  oninput={entrada.alEditarCodigo}
                  class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-panel font-semibold outline-none placeholder:font-medium placeholder:text-tinta-suave focus:outline-none"
                  type="text"
                  inputmode="decimal"
                  autocomplete="off"
                  spellcheck="false"
                  placeholder="Escaneá o escribí un código"
                />
              </div>
            {:else}
              <div class="flex h-10 items-center gap-2 rounded-control border border-borde-control bg-fondo px-3 text-panel text-tinta-suave" data-testid="campo-codigo-cerrado">
                <Icono nombre="codigo" tamano={18} />Abrí el turno para escanear
              </div>
            {/if}
          </div>
          <div class="col-start-2 row-start-1 flex items-center gap-2 border-b border-linea py-2.5 pr-3">
            <Boton tamano="codigo" sinFoco icono="buscar" atajo={teclaMapa('buscar_nombre', 'M')} data-testid="boton-buscar-nombre" disabled={!(abierta || turno.estado.carga === 'sin_turno') || modales.abierto || ops.operandoEspera} onclick={busq.abrirBusquedaPorNombre}>Buscar</Boton>
            <Boton tamano="codigo" sinFoco icono="precio" atajo={teclaMapa('consultar_precio', 'V')} data-testid="boton-consultar-precio" disabled={modales.abierto} onclick={() => ops.abrirConsultor()}>Consultar precio</Boton>
          </div>

          <div class="col-span-2 col-start-1 row-start-2 flex min-h-0 flex-col">
            {#snippet cajaCerrada()}
              <CajaSinTurno
                onAbrirTurno={ops.abrirModalFondo}
                notasPendientes={notasTurno.estado.pendientes.length}
                textoNota={notasTurno.estado.pendientes[0]?.texto ?? null}
                facturasPendientes={facturacionPendiente.alertas}
                cobrosSinVenta={tieneCobrosMonitoreados ? cobrosPendientes : 0}
                pagos={operador.estado.rol === 'DUENO' ? pagosAvisos.avisos : []}
                teclaAbrir={teclaMapa('fondo_fijo', 'F')}
                onAbrirNotas={() => modales.abrirNotas()}
                onAbrirCobros={modales.abrirCobrosRecibidos}
              />
            {/snippet}
            <CajaTicket
              {items}
              {venta}
              cuerpo={abierta ? undefined : cajaCerrada}
              seleccionadoId={ticket.estado.seleccionManual ? ticket.estado.itemSeleccionadoId : null}
              enviando={ticket.estado.enviando}
              {teclaBorrar}
              teclaReimprimir={teclaMapa('reimprimir_ultimo', 'Alt+P')}
              {rubroDe}
              onSeleccionarItem={(id) => {
                ticket.seleccionarItem(id)
                enfocarCampo()
              }}
              onQuitarItem={(id) => void quitarFila(id)}
              onSumarItem={sumarRenglon}
              onRestarItem={restarRenglon}
              onReimprimir={() => void impresora.reimprimirUltimo()}
              onVerVenta={() => modales.abrirModalConsultarVentas()}
              ultimaVenta={abierta ? modales.ultimaVentaAviso : null}
            />
          </div>

          {#if busquedaAbierta}
            <PanelBusqueda
              bind:this={panelBusqueda}
              estado={buscador.estado}
              onEscribir={(texto) => buscador.escribir(texto)}
              onElegir={(i) => void busq.elegirResultadoPorIndice(i)}
              {verStock}
              onAlternarStock={alternarStock}
              teclaStock={teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'stock_articulo') : null}
              onCerrar={() => busq.cerrarBusqueda()}
              soloLectura={!abierta}
              onCrearProducto={operador.estado.rol === 'DUENO' ? crearDesdeBusqueda : null}
            />
          {/if}
        </div>

        {#if ticket.estado.venta?.nota}
          <!-- N3: la nota de la venta se ve acá y sale impresa al pie. -->
          <p class="mx-3 mb-2 flex shrink-0 items-center gap-2 text-control text-tinta-suave" data-testid="ticket-nota">
            <Icono nombre="nota" tamano={16} /><span class="min-w-0 truncate"><b class="text-tinta">Nota:</b> {ticket.estado.venta.nota}</span>
          </p>
        {/if}
        {@render avisos()}
        {#if descarteEspera.descartado !== null}
          <!-- C-En-espera: lo descartado se puede deshacer hasta el próximo producto. -->
          <div class="mx-3 mb-2.5 flex shrink-0 items-center gap-2.5 rounded-control border border-borde-control bg-fondo px-2.5 py-2 text-control" role="status" data-testid="aviso-descartado">
            <Icono nombre="cerrar" tamano={16} />
            <span class="min-w-0 flex-1"><b>Descartaste el ticket de las {descarteEspera.descartado.hora} ({formatearPantalla(descarteEspera.descartado.totalCentavos)}).</b>
              {#if descarteEspera.descartado.error}<span class="text-error">{descarteEspera.descartado.error}</span>{/if}</span>
            <Boton tamano="chico" sinFoco data-testid="deshacer-descartado" onclick={() => void descarteEspera.deshacer().then(() => enfocarCampo())}>Deshacer</Boton>
          </div>
        {/if}
        {#if teclasVisibles.estado.visible}
          <PanelTeclas teclas={teclasAlt} />
        {/if}
        <CajaAccionesTicket
          {venta}
          enviando={ticket.estado.enviando}
          apagadas={!abierta}
          {fiadoHabilitado}
          cantidadEspera={espera.estado.cantidad}
          {vencidoCliente}
          {teclaCliente}
          teclaEspera={teclaEsperaF3}
          teclaVerEspera={teclaEspera}
          teclaDescuento={teclaMapa('descuento', 'D')}
          teclaRecargo={teclaMapa('recargo', 'E')}
          onAsignarCliente={ops.abrirModalCliente}
          onEspera={alPulsarEspera}
          onVerEspera={ops.abrirEspera}
          onAjuste={ops.abrirModalAjuste}
          onCancelarTicket={() => void ops.iniciarCancelacionTicket()}
          onSenaEnvase={ops.abrirModalSenaEnvase}
          onNota={() => modales.abrirNotaTicket()}
          onVerVentas={() => modales.abrirModalConsultarVentas()}
          onReimprimirUltimo={() => void impresora.reimprimirUltimo()}
          onCobrarCuenta={() => void ops.abrirModalCobroCC()}
          onMenuCerrado={enfocarCampo}
        />

        <CajaCobrar
          {venta}
          enviando={ticket.estado.enviando}
          {teclaCobrar}
          {teclaFactura}
          onCobrar={() => void cobro.abrirModalCobro()}
          onAlternarFactura={() => void ops.alternarFacturaTicket()}
          sinCuit={sinCuit}
        />
      </section>

      {#if modales.cobrosRecibidosAbierto}
        <VentanaCobrosRecibidos
          bind:this={ventanaCobrosRef}
          cobros={cobrosRecibidos.estado.cobros}
          cuentas={cobrosRecibidos.estado.cuentas}
          resaltados={cobrosNuevos}
          pedidas={cobrosRecibidos.estado.pedidas}
          onFacturaPedida={cobrosRecibidos.seguirFactura}
          cargando={cobrosRecibidos.estado.cargando}
          actualizando={cobrosRecibidos.estado.actualizando}
          error={cobrosRecibidos.estado.error}
          onActualizar={() => void cobrosRecibidos.actualizar()}
          onRecargar={() => cobrosRecibidos.cargar()}
          onPregunta={(abierta) => (modales.cobrosPreguntaAbierta = abierta)}
          onVistos={cobrosRecibidos.marcarVistos}
          onCerrar={modales.cerrarCobrosRecibidos}
        />
      {:else}
        <CajaColumnaProductos
          datos={panel.estado.panel}
          mapa={teclado.estado.mapa}
          cargando={panel.estado.cargando}
          error={panel.estado.error}
          pestanaActiva={panel.estado.pestanaActiva}
          enviando={ticket.estado.enviando}
          apagada={!abierta}
          onSeleccionarPestana={(idx) => {
            panel.seleccionarPestana(idx)
            enfocarCampo()
          }}
          onElegirProducto={entrada.alElegirProductoPanel}
          onReintentar={() => void panel.cargar()}
          mostrarCobros={tieneCobrosMonitoreados}
          cobrosNuevos={cobrosNuevos.length}
          cobrosResaltados={cobrosRecibidos.estado.resaltados.length}
          cobrosDeshabilitado={modales.abierto}
          onAbrirCobros={modales.abrirCobrosRecibidos}
        />
      {/if}
    </div>
  {:else if turno.estado.carga === 'error'}
    <div class="flex flex-col items-center gap-3 p-6">
      {@render avisos()}
      <p class="m-0 text-pantalla font-extrabold">No se pudo saber si la caja está abierta.</p>
      <Boton sinFoco atajo="Enter" onclick={() => void turno.cargar()}>Reintentar</Boton>
    </div>
  {:else}
    <p class="mt-10 text-center text-panel text-tinta-suave" role="status">{cargaDemorada ? 'Cargando la caja…' : 'Cargando…'}</p>
  {/if}

  {#if teclaAyuda}<p class="sr-only" data-testid="pie-caja">{teclaAyuda} Ayuda</p>{/if}
</div>

{#if modales.notaTicketAbierta}
  <VentanaNotaTicket bind:this={notaTicketRef} notaActual={ticket.estado.venta?.nota ?? ''} onGuardar={guardarNotaTicket} onCerrar={() => modales.cerrarNotaTicket()} />
{/if}


{#if modales.fondoAbierto}
  <ModalFondoFijo
    bind:texto={ops.textoFondo}
    error={ops.errorFondo}
    enviando={turno.estado.enviando}
    onConfirmar={() => void ops.confirmarFondo()}
    onCancelar={ops.cerrarModalFondo}
    onEditar={() => (ops.errorFondo = null)}
  />
{/if}

{#if entrada.genericoPendiente !== null}
  <ModalGenericoImporte
    codigo={entrada.genericoPendiente}
    nombre={entrada.genericoNombre}
    multiplicador={ticket.estado.multiplicador}
    bind:texto={entrada.genericoTexto}
    error={entrada.genericoError}
    enviando={ticket.estado.enviando}
    onConfirmar={() => void entrada.confirmarGenerico()}
    onCancelar={entrada.cerrarModalGenerico}
    onEditar={() => (entrada.genericoError = null)}
  />
{/if}

{#if entrada.pesablePendiente !== null}
  <ModalPesable
    bind:this={modalPesableRef}
    producto={entrada.pesablePendiente}
    error={entrada.pesableError}
    enviando={ticket.estado.enviando}
    onConfirmar={(pedido) => void entrada.confirmarPesable(pedido)}
    onCancelar={entrada.cerrarModalPesable}
    onEditar={() => (entrada.pesableError = null)}
  />
{/if}

{#if entrada.modalRapidoAbierto}
  <ModalProductoRapido
    bind:this={modalRapidoRef}
    bind:codigo={entrada.rapidoCodigo}
    bind:nombre={entrada.rapidoNombre}
    bind:precioTexto={entrada.rapidoPrecio}
    bind:categoriaId={entrada.rapidoCategoriaId}
    bind:marca={entrada.rapidoMarca}
    bind:costoTexto={entrada.rapidoCosto}
    multiplicador={ticket.estado.multiplicador}
    conCosto={operador.estado.rol === 'DUENO'}
    categorias={entrada.categorias}
    cargandoCategorias={entrada.cargandoCategorias}
    error={entrada.rapidoError}
    enviando={ticket.estado.enviando}
    onConfirmar={() => void confirmarAlta()}
    onCancelar={entrada.cerrarModalRapido}
    onEditar={() => (entrada.rapidoError = null)}
  />
{/if}

{#if modales.consultorAbierto}
  <ModalConsultor
    bind:codigo={ops.consultorCodigo}
    producto={ops.consultorProducto}
    error={ops.consultorError}
    cargando={ops.consultorCargando}
    respuesta={ops.consultorRespuesta}
    puedeAgregar={conTurno}
    onAgregar={(cod, ficha) => {
      ops.cerrarConsultor()
      // Un pesable abre el recuadro de peso, como desde los rápidos.
      if (ficha.tipo === 'PESABLE') entrada.alElegirProductoPanel({ ...ficha, activo: true, posicion: 0, categoriaId: 0, fotoUrl: null })
      else void ticket.escanear(cod, 'teclado')
    }}
    onCerrar={ops.cerrarConsultor}
  />
{/if}

{#if esperaAbierta}
  <ModalEspera
    tickets={espera.estado.tickets}
    actual={ticketConProductos()}
    enActual={espera.enActual}
    seleccion={espera.estado.seleccion}
    editando={espera.estado.editando}
    senaActual={espera.senaActual}
    textoFila={espera.estado.textoFila}
    listaCargada={espera.estado.listaCargada}
    cargando={espera.estado.cargando}
    enviando={espera.estado.enviando || ops.operandoEspera}
    error={espera.estado.error}
    onReintentar={() => void espera.cargar()}
    onSeleccionar={(i) => espera.seleccionar(i)}
    onSeleccionarActual={espera.seleccionarActual}
    onEditarSena={espera.editarSena}
    onEscribirSena={espera.escribirSena}
    onRetomar={(id) => void ops.retomarTicket(id)}
    onConfirmar={() => void ops.confirmarEspera()}
    onCerrar={ops.cerrarEspera}
  />
{/if}

{#if modales.clienteAbierto}
  <ModalAsignarCliente
    bind:this={modalClienteRef}
    clienteActualId={ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    sinMarcar={clienteSinMarcar}
    enviando={ticket.estado.enviando}
    error={ops.clienteError}
    onAsignar={(id) => void ops.asignarClienteATicket(id).then(volverAlCobroFiado)}
    onCerrar={cerrarCliente}
  />
{/if}

{#if modales.cobroCCAbierto}
  <ModalCobroCC
    bind:this={modalCobroCCRef}
    cuentas={cobro.cuentas}
    clientePreseleccionadoId={modales.cobroCCEspera ?? ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    conEspera={modales.cobroCCEspera !== null}
    clientePreseleccionadoNombre={ticket.estado.venta?.cliente?.nombre ?? null}
    onCobrado={ops.alCobrarCC}
    onEnviandoChange={(v) => (modales.operandoCobroCC = v)}
    onSeguimosBuscando={(nombre) => modales.avisarBien({ titulo: `Seguimos buscando la transferencia de ${nombre}.`, texto: 'Te avisamos acá cuando llegue.' })}
    onCerrar={ops.cerrarModalCobroCC}
  />
{/if}

{#if cobro.abierto && ticket.estado.venta}
  <ModalCobro
    bind:this={modalCobroRef}
    totalFinalCentavos={ticket.estado.venta.totalFinalCentavos}
    pagosParciales={ticket.estado.venta.pagosParciales ?? []}
    cliente={ticket.estado.venta.cliente ?? null}
    fiadoEnabled={fiadoHabilitado}
    {controlarLotes}
    cuentas={cobro.cuentas}
    facturar={ticket.estado.venta.facturarManual === true}
    cuitsFacturables={ticket.estado.cuitsFactura}
    {impresionModo}
    {impresionDefault}
    enviando={ticket.estado.enviando || cobro.operandoQR}
    errorExterno={ticket.estado.error}
    codigoErrorExterno={cobro.codigoError}
    teclas={teclasCobro}
    onPasoChange={(p) => (cobro.paso = p)}
    onCampoTextoChange={(v) => (cobro.enCampoTexto = v)}
    onConfirmarCobro={cobro.alConfirmarCobro}
    onCancelar={cobro.cerrarModalCobro}
    onPartesDevueltas={() => cobro.leerCobroQR()}
    onDevuelto={(c) => modales.avisarBien({ titulo: `Se devolvieron ${formatearPantalla(c)}.`, texto: '', hecho: true })}
    onLimpiarError={() => ticket.limpiarError()}
    qrIntegrado={cobro.qrIntegrado}
    pointIntegrado={cobro.pointIntegrado}
    manualQR={cobro.manualQR}
    manualTransferencia={cobro.manualTransferencia}
    manualPoint={cobro.manualPoint}
    cargarAptitud={cargarAptitud}
    articulos={ticket.estado.venta.unidades ?? null}
    onFacturar={() => void ops.alternarFacturaTicket()}
    medioInicial={cobro.medioInicial}
    cuentaMedioInicial={cobro.cuentaInicial}
    debeDesde={debeDesdeCliente}
    onPedirQR={cobro.pedirQR}
    onPedirTransferencia={cobro.pedirTransferencia}
    onPedirPoint={cobro.pedirPoint}
    onSoltar={ticket.estado.cobrando ? () => void cobro.soltarCobro() : null}
  />
{/if}

{#if esperaQR && esperaQR.medio === 'TRANSFERENCIA' && botonesDe(esperaQR).length > 0}
  <EsperaTransferencia
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    anotado={cobro.anotadoEn(esperaQR)}
    pagados={ticket.estado.venta?.pagosParciales ?? []}
    cuenta={cobro.cuentas.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    enviando={cobro.operandoQR}
    tapada={transferenciaRepetida.abierta || ventanaPin.abierta}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onConfirmar={(id) => void cobro.confirmarTransferencia(id)}
    onOtroMedio={(m) => void cobro.abrirModalCobro(m)}
    onAtenderAOtro={() => void ops.atenderAOtro()}
    teclaAtender={teclaEsperaF3}
    avisa={cobrosRecibidos.avisaCuenta(esperaQR.cuentaCobroId)}
  />
{:else if esperaQR && esperaQR.medio === 'POINT' && botonesDe(esperaQR).length > 0}
  <EsperaPoint
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    anotado={cobro.anotadoEn(esperaQR)}
    pagados={ticket.estado.venta?.pagosParciales ?? []}
    cuenta={cobro.cuentas.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    cuentas={cobro.cuentas}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onOtroMedio={(m) => void cobro.abrirModalCobro(m)}
  />
{:else if esperaQR && botonesDe(esperaQR).length > 0}
  <EsperaQR
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    anotado={cobro.anotadoEn(esperaQR)}
    pagados={ticket.estado.venta?.pagosParciales ?? []}
    cuentas={cobro.cuentas}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onOtroMedio={(m) => void cobro.abrirModalCobro(m)}
  />
{/if}

{#if modales.cancelarAbierto}
  <ModalCancelarTicket
    bind:this={modalCancelarRef}
    articulos={ticket.estado.venta?.unidades ?? resumenArticulos(ticket.estado.venta?.items ?? []).articulos}
    totalCentavos={ticket.estado.venta?.totalFinalCentavos ?? 0}
    enviando={ticket.estado.enviando}
    errorExterno={ticket.estado.error}
    conPago={(ticket.estado.venta?.pagosParciales ?? []).length > 0}
    onConfirmar={ops.confirmarCancelacion}
    onCancelar={ops.cerrarModalCancelar}
    onLimpiarError={() => ticket.limpiarError()}
  />
{/if}

{#if modales.ayudaAbierta}
  <ModalAyuda
    {filas}
    {fijas}
    eliminadas={teclado.estado.config?.eliminadas ?? []}
    bloqueadas={teclado.estado.config?.bloqueadas ?? []}
    reservadas={teclado.estado.config?.reservadas ?? []}
    teclaCerrar={teclaAyuda ?? 'H'}
    onCerrar={() => (modales.ayudaAbierta = false)}
  />
{/if}

{#if modales.modalCaja === 'retiro' || modales.modalCaja === 'ingreso'}
  <!-- T-DIS-04 tanda 0: un solo modal con pestañas Retiro / Ingreso; R y Alt+I eligen la pestaña inicial. -->
  <ModalMovimientoCaja
    bind:this={modalCajaRef}
    tipoInicial={modales.modalCaja === 'retiro' ? 'RETIRO' : 'INGRESO'}
    onHecho={alAnotarMovimiento}
    onEnviandoChange={(v) => (modales.operandoCaja = v)}
    onCerrar={modales.cerrarModalCaja}
  />
{:else if modales.modalCaja === 'pago_proveedor'}
  <ModalPagoProveedor
    bind:this={modalCajaRef}
    onHecho={alAnotarMovimiento}
    onEnviandoChange={(v) => (modales.operandoCaja = v)}
    onCerrar={modales.cerrarModalCaja}
  />
{:else if modales.modalCaja === 'declaracion' || modales.modalCaja === 'cierre_z'}
  {#key modales.modalCaja}
    <ModalDeclaracion
      bind:this={modalCajaRef}
      modo={modales.modalCaja}
      onCerrado={ops.alCerrarZ}
      onYaCerrado={ops.alEncontrarTurnoCerrado}
      onVerTickets={() => {
        volverAlCierre = modales.modalCaja === 'cierre_z'
        modales.cerrarModalCaja()
        ops.abrirEspera()
      }}
      onVerCuenta={(id) => {
        modales.cerrarModalCaja()
        void ops.abrirModalCobroCC(id)
      }}
      onEnviandoChange={(v) => (modales.operandoCaja = v)}
      onCerrar={modales.cerrarModalCaja}
    />
  {/key}
{:else if modales.modalCaja === 'cierre_bloqueado'}
  <ModalCierreBloqueado bind:this={modalCajaRef} onCerrar={modales.cerrarModalCaja} />
{:else if modales.modalCaja === 'cierre_x'}
  <ModalCierreX bind:this={modalCajaRef} onImpreso={() => (modales.modalCaja = null)} onEnviandoChange={(v) => (modales.operandoCaja = v)} onCerrar={modales.cerrarModalCaja} />
{:else if modales.modalCaja === 'reimprimir_cierre'}
  <ModalReimprimirCierre
    bind:this={modalCajaRef}
    onReimpreso={() => (modales.modalCaja = null)}
    onEnviandoChange={(v) => (modales.operandoCaja = v)}
    onCerrar={modales.cerrarModalCaja}
  />
{/if}

{#if modales.modalAjuste !== null}
  <!-- T-DIS-04 tanda 0: un solo modal con pestañas Recargo / Descuento; E y D eligen la pestaña inicial. -->
  <ModalAjuste
    bind:this={modalAjusteRef}
    tipoInicial={modales.modalAjuste}
    itemSeleccionado={itemAjustableSeleccionado}
    totalCentavos={ticket.estado.venta?.totalFinalCentavos ?? 0}
    enviando={ticket.estado.enviando}
    errorExterno={ticket.estado.error}
    codigoErrorExterno={ticket.estado.codigoError}
    onConfirmar={ops.confirmarAjuste}
    onCancelar={ops.cerrarModalAjuste}
    onLimpiarError={() => ticket.limpiarError()}
  />
{/if}


{#if modales.consultarVentasAbierto}
  <ModalConsultarVentas
    bind:this={modalConsultarVentasRef}
    ventaInicial={ventaPedida ?? undefined}
    teclaReimprimir={teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'reimprimir_ultimo') ?? 'Alt+P') : 'Alt+P'}
    onEnviandoChange={(v) => (modales.operandoDevoluciones = v)}
    onCerrar={modales.cerrarModalConsultarVentas}
  />
{/if}

{#if modales.modalSenaEnvase !== null}
  {#key modales.modalSenaEnvase}
    <ModalSenaEnvase
      bind:this={modalSenaEnvaseRef}
      modo={modales.modalSenaEnvase}
      enviandoExterno={ticket.estado.enviando}
      errorExterno={ticket.estado.error}
      onAgregar={ops.confirmarAgregarSenaEnvase}
      onDevuelto={ops.alDevolverSenaEnvase}
      onEnviandoChange={(v) => (modales.operandoDevoluciones = v)}
      onCancelar={ops.cerrarModalSenaEnvase}
      onLimpiarError={() => ticket.limpiarError()}
    />
  {/key}
{/if}

{#if modales.informeAbierto}
  <ModalInformeVentas bind:this={modalInformeRef} onCerrar={modales.cerrarModalInforme} />
{/if}

{#if modales.operadorAbierto}
  <ModalOperador bind:this={modalOperadorRef} onCerrar={modales.cerrarOperador} />
{/if}

{#if modales.notasAbierto}
  <ModalNotas bind:this={modalNotasRef} onCerrar={modales.cerrarNotas} />
{/if}

{#if modales.devolucionesPartesAbierto}
  <ModalDevolucionesPartes cliente={clienteDevolucionPartes} lista={devolucionesSinResolver} onCambio={(l) => (devolucionesSinResolver = l)} onCerrar={modales.cerrarDevolucionesPartes} />
{/if}

{#if modales.avisosSaludAbierto}
  <ModalAvisos avisos={saludCaja.avisos} onCerrar={modales.cerrarAvisosSalud} />
{/if}

{#if transferenciaRepetida.pregunta}
  <VentanaTransferenciaRepetida pregunta={transferenciaRepetida.pregunta} onEsOtra={transferenciaRepetida.esOtra} onEsLaMisma={transferenciaRepetida.esLaMisma} />
{/if}

<!-- Ventanita del PIN del Dueño (T-DIS-04 tanda 0): encima de todo, mientras haya un pedido (stores/ventanaPin). -->
{#if ventanaPin.pedido && !ventanaPin.oculta}
  <VentanaPin
    bind:this={ventanaPinRef}
    pedido={ventanaPin.pedido}
    errorInicial={ventanaPin.errorDirecto}
    enviando={ventanaPin.enviando}
    onEnviandoChange={(v) => ventanaPin.fijarEnviando(v)}
    onTerminar={() => ventanaPin.terminar()}
    onCancelar={() => ventanaPin.cancelar()}
  />
{/if}

{#if modales.avisoLector}
  {#key modales.avisoLector.marca}
    <AvisoLector texto={modales.avisoLector.texto} marca={modales.avisoLector.marca} onCerrar={() => (modales.avisoLector = null)} />
  {/key}
{/if}

<style>
  /* Alt no mueve ni agranda nada (caja): la tecla de un botón o de una pestaña va montada sobre su borde, sin ocupar
     lugar. Los renglones de menú tienen el suyo reservado y quedan como están. */
  :global(.teclas-encima button:not([role='menuitem']):has(> kbd)) {
    position: relative;
  }
  :global(.teclas-encima button:not([role='menuitem']) > kbd) {
    position: absolute;
    top: -0.5rem;
    right: -0.25rem;
    z-index: 1;
    pointer-events: none;
  }
  /* Con dos teclas (Descuento o recargo), una en cada punta. */
  :global(.teclas-encima button:not([role='menuitem']) > kbd:has(+ kbd)) {
    right: auto;
    left: -0.25rem;
  }
</style>
