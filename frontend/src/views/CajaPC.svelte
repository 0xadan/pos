<script lang="ts">
  // Vista de caja (T-PC1-09 apertura de turno; T-PC1-10 ticket en curso,
  // escaneo, multiplicador N*, genéricos 01–09, alta rápida CP-02, ↑/↓ y Supr;
  // T-PC1-11 modos de teclado, mapa de atajos, ayuda H y lector por velocidad;
  // T-PC1-13 resultados de la búsqueda A/M/B y consultor de precios V;
  // T-PC1-17 P reimprime el último ticket y aviso de la impresora que no bloquea;
  // T-PC1-18 R, Alt+I, Y, F2, X, Z y F6: movimientos y cierres de caja).
  import { onMount, untrack } from 'svelte'
  import AvisoImpresora from '../components/AvisoImpresora.svelte'
  import AvisoTope from '../components/AvisoTope.svelte'
  import { crearClienteTope, type ResumenTope } from '../lib/topeApi'
  import AvisoLector from '../components/AvisoLector.svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import IndicadorFacturacion from '../components/IndicadorFacturacion.svelte'
  import IndicadorModo from '../components/IndicadorModo.svelte'
  import ModalAbrirCajon from '../components/ModalAbrirCajon.svelte'
  import ModalAjuste from '../components/ModalAjuste.svelte'
  import ModalAsignarCliente from '../components/ModalAsignarCliente.svelte'
  import ModalAyuda from '../components/ModalAyuda.svelte'
  import ModalCancelarTicket from '../components/ModalCancelarTicket.svelte'
  import EsperaPoint from '../components/EsperaPoint.svelte'
  import EsperaQR from '../components/EsperaQR.svelte'
  import EsperaTransferencia from '../components/EsperaTransferencia.svelte'
  import ModalCobro, { type PasoCobro } from '../components/ModalCobro.svelte'
  import ModalCobroCC from '../components/ModalCobroCC.svelte'
  import ModalCierreX from '../components/ModalCierreX.svelte'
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
  import ModalEtiquetas from '../components/ModalEtiquetas.svelte'
  import ModalInformeVentas from '../components/ModalInformeVentas.svelte'
  import ModalReimprimirCierre from '../components/ModalReimprimirCierre.svelte'
  import ModalSenaEnvase, { type ModoModalSenaEnvase } from '../components/ModalSenaEnvase.svelte'
  import PanelBusqueda from '../components/PanelBusqueda.svelte'
  import PanelCobrosRecibidos from '../components/PanelCobrosRecibidos.svelte'
  import PanelGenericos from '../components/PanelGenericos.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import type { ResultadoCierreZ } from '../lib/cajaApi'
  import { TXT_Z_CON_TICKET, textoTicketsEnEspera } from '../lib/cierre'
  import type { ResultadoDevolucion } from '../lib/devolucionesApi'
  import { mensajeConsultor, type FilaBusqueda, type OrigenConsulta, type ProductoConsultado, type TipoBusqueda } from '../lib/busqueda'
  import { crearClienteClientesApi, type ImpresionDefault, type ImpresionModo } from '../lib/clientesApi'
  import { avisoCobroCCAnotado, cuentasParaMedio, mensajeErrorFiscal } from '../lib/cobro'
  import { crearClienteAptitud } from '../lib/aptitudApi'
  import {
    botonesDe,
    crearClienteCobroQR,
    reaperturaParcial,
    ventaCerrada,
    textoVentaCobrada,
    type BotonQR,
    type CobroQR,
    type PedidoPoint,
    type PedidoQR,
  } from '../lib/cobroQR'
  import { cobroQR } from '../stores/cobroQR.svelte'
  import { crearColaSerial } from '../lib/colaSerial'
  import { crearClienteCuentas, type CuentaCobro } from '../lib/cuentasApi'
  import { formatearCantidadEntera, formatearKg, formatearPantalla, parsearCentavos, parsearMultiplicador } from '../lib/dinero'
  import type { ProductoPanel } from '../lib/panel'
  import {
    puedeAbrirCobro,
    avisoReaperturaFallida,
    type CategoriaActiva,
    type PedidoAgregarAjuste,
    type PedidoAgregarPesable,
    type PedidoAgregarSenaEnvase,
    type PedidoCobrar,
    type TipoAjuste,
  } from '../lib/ticket'
  import { busqueda as buscador, clienteBusqueda } from '../stores/busqueda.svelte'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { espera } from '../stores/espera.svelte'
  import { impresora } from '../stores/impresora.svelte'
  import { panel } from '../stores/panel.svelte'
  import { api, sesion } from '../stores/sesion.svelte'
  import { clienteTicket, ticket } from '../stores/ticket.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { turno } from '../stores/turno.svelte'
  import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'
  import { accionCaja, esCaracterCodigoValido, filtrarEntradaCodigo, parsearEntradaCodigo, pestanaDeAccion } from '../teclado/caja'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { esDeRafaga, instalarLector } from '../teclado/lectorDom'
  import { accionPara, filasAyuda, filasFijas, idDeEvento, teclaDe } from '../teclado/mapa'
  import { AVISO_COBRO, AVISO_MODAL, type DestinoLectura, destinoLectura, entradaParaLectura, modoDe, tipoModalCobro, type TipoModal } from '../teclado/modos'

  const TXT_ILEGIBLE = 'Ingresá un importe válido'
  const TXT_NO_DISPONIBLE = 'Todavía no está disponible.'
  // Cola de lecturas llena o alta rápida confirmándose (hallazgo 11).
  const TXT_ESPERA = 'Esperá un momento y volvé a escanear.'
  const TIPO_BUSQUEDA: Readonly<Record<string, TipoBusqueda>> = {
    buscar_articulo: 'articulo',
    buscar_nombre: 'nombre',
    buscar_referencia: 'referencia',
  }
  const PATRON_MULT_PARCIAL = /^([0-9]+)\*$/

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  // Estado de apertura de turno (T-PC1-09).
  let modalFondoAbierto = $state(false)
  let textoFondo = $state('')
  let errorFondo: string | null = $state(null)
  // Aviso de caja: «La caja ya está abierta.» (T-PC1-09) o «Todavía no está disponible.» (T-PC1-11).
  let avisoCaja: string | null = $state(null)

  // Estado del ticket en curso y modales de escaneo (T-PC1-10).
  let campoCodigo: HTMLInputElement | undefined = $state()
  let entradaCodigo = $state('')

  let genericoPendiente: string | null = $state(null)
  let genericoNombre: string | null = $state(null)
  let genericoTexto = $state('')
  let genericoError: string | null = $state(null)

  let pesablePendiente: {
    productoId: number
    nombre: string
    plu: number | null
    precioKgCentavos: number
    rubroNombre: string
  } | null = $state(null)
  let pesableError: string | null = $state(null)
  let modalPesableRef: { confirmar(): void } | undefined = $state()

  let modalRapidoAbierto = $state(false)
  let rapidoCodigo = $state('')
  let rapidoNombre = $state('')
  let rapidoPrecio = $state('')
  let rapidoCategoriaId: number | null = $state(null)
  let rapidoMarca = $state('')
  let rapidoCosto = $state('')
  let rapidoError: string | null = $state(null)
  let categorias = $state<CategoriaActiva[]>([])
  let cargandoCategorias = $state(false)

  // Modos de teclado (T-PC1-11). La búsqueda vive en stores/busqueda.svelte.ts (T-PC1-13).
  const busquedaAbierta = $derived(buscador.estado.tipo !== null)
  let panelBusqueda: { enfocar(): void } | undefined = $state()
  let ayudaAbierta = $state(false)
  const esperaAbierta = $derived(espera.estado.abierto)
  let operandoEspera = $state(false)
  let avisoLector: { texto: string; marca: number } | null = $state(null)
  let marcaAviso = 0

  // Consultor de precios V (T-PC1-13, RF-30): no toca el ticket.
  let consultorAbierto = $state(false)
  let consultorCodigo = $state('')
  let consultorProducto: ProductoConsultado | null = $state(null)
  let consultorError: string | null = $state(null)
  let consultorCargando = $state(false)
  let consultorRespuesta: { codigo: string; marca: number } | null = $state(null)
  let consultaVigente = 0

  // Clientes y cuenta corriente (T-PC1-15: W asignar cliente, Alt+W cobro CC).
  const clientesApi = crearClienteClientesApi(api)
  let fiadoHabilitado = $state(true)
  let impresionModo = $state<ImpresionModo>('preguntar')
  let impresionDefault = $state<ImpresionDefault>('no_imprimir')
  let clienteAbierto = $state(false)
  let clienteError: string | null = $state(null)
  let modalClienteRef: { moverSeleccion(delta: -1 | 1): void; confirmar(): Promise<void> } | undefined = $state()
  let cobroCCAbierto = $state(false)
  let operandoCobroCC = $state(false)
  let modalCobroCCRef: { confirmar(): Promise<void> } | undefined = $state()

  // Cobro en efectivo/fiado/manuales (Espacio) y cancelación F11 (T-PC1-16, T-PC1-23).
  const cuentasApi = crearClienteCuentas(api)
  const clienteQR = crearClienteCobroQR(api)
  const clienteAptitud = crearClienteAptitud(api)
  // T-PC3-09: recordatorio de recategorización (solo lectura; si falla, no se muestra y la caja sigue).
  let resumenTope = $state<ResumenTope | null>(null)
  onMount(() => {
    void crearClienteTope(api).resumen().then((r) => (resumenTope = r), () => {})
  })
  // T-PC3-05: sin conexión o con error el cobro sigue (el backend valida igual al confirmar).
  async function cargarAptitud() {
    try {
      return await clienteAptitud.cargar()
    } catch {
      return null
    }
  }
  let cuentasCobro = $state<CuentaCobro[]>([])
  let cuentasCargadas = false
  const transferenciaHabilitada = $derived(cuentasParaMedio(cuentasCobro, 'TRANSFERENCIA').length > 0)
  const qrHabilitado = $derived(cuentasParaMedio(cuentasCobro, 'QR').length > 0)
  const tarjetaHabilitada = $derived(cuentasParaMedio(cuentasCobro, 'TARJETA').length > 0)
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
  let modalCobroRef:
    | {
        elegirEfectivo(): void
        elegirTransferencia(): void
        elegirQr(): void
        elegirTarjeta(): void
        elegirFiado(): void
        aplicarBillete(a: 'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000' | 'justo'): void
        confirmar(forzarImprimir?: boolean): Promise<void>
        mostrarAviso(mensaje: string): void
      }
    | undefined = $state()
  let cancelarAbierto = $state(false)
  let modalCancelarRef: { confirmar(): Promise<void> } | undefined = $state()
  let ultimaVentaAviso = $state<{
    numeroTicket: number | null
    totalCentavos: number
    vueltoCentavos: number
    tuvoEfectivo: boolean
    imprimir: boolean | null
  } | null>(null)

  // Movimientos y cierres de caja (T-PC1-18): un modal por vez.
  type ModalCaja = 'retiro' | 'ingreso' | 'pago_proveedor' | 'declaracion' | 'cierre_z' | 'cierre_x' | 'reimprimir_cierre'
  let modalCaja = $state<ModalCaja | null>(null)
  let operandoCaja = $state(false)
  let modalCajaRef: { confirmar(): Promise<void>; moverSeleccion?(delta: -1 | 1): void } | undefined = $state()

  // Ajustes E/D, abrir cajón G, consultar ventas Alt+T y señas/envases (T-PC1-19).
  let modalAjuste = $state<TipoAjuste | null>(null)
  let modalAjusteRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalAbrirCajonAbierto = $state(false)
  let modalAbrirCajonRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalInformeAbierto = $state(false)
  let modalInformeRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalConsultarVentasAbierto = $state(false)
  let modalConsultarVentasRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalSenaEnvase = $state<ModoModalSenaEnvase | null>(null)
  let modalSenaEnvaseRef: { confirmar(): Promise<void> } | undefined = $state()
  let operandoDevoluciones = $state(false)

  // Cola de etiquetas Alt+E (T-PC1-20, RF-13, RF-15): modal 'campo_codigo'.
  let modalEtiquetasAbierto = $state(false)
  let modalEtiquetasRef:
    | { agregarCodigo(c: string): Promise<void>; confirmar(): Promise<void>; descartarEnFoco(): Promise<void>; campoVacio(): boolean }
    | undefined = $state()
  let modalRapidoRef: { consultarEAN(codigo: string): Promise<void> } | undefined = $state()

  const audio = crearAudioWeb()

  const modalAbierto = $derived(
    modalFondoAbierto ||
      genericoPendiente !== null ||
      pesablePendiente !== null ||
      modalRapidoAbierto ||
      ayudaAbierta ||
      consultorAbierto ||
      esperaAbierta ||
      clienteAbierto ||
      cobroCCAbierto ||
      cobroAbierto ||
      reabriendoCobro ||
      esperaQR !== null ||
      cancelarAbierto ||
      modalCaja !== null ||
      modalAjuste !== null ||
      modalAbrirCajonAbierto ||
      modalConsultarVentasAbierto ||
      modalSenaEnvase !== null ||
      modalInformeAbierto ||
      modalEtiquetasAbierto,
  )
  const tipoModal: TipoModal | null = $derived(
    modalRapidoAbierto || modalEtiquetasAbierto
      ? 'campo_codigo'
      : consultorAbierto
        ? 'consultor'
        : pesablePendiente !== null
          ? 'pesable'
          : tipoModalCobro({ cobroAbierto, esperaQR: esperaQR !== null, reabriendo: reabriendoCobro }) !== null
            ? 'cobro'
            : modalFondoAbierto ||
                genericoPendiente !== null ||
                ayudaAbierta ||
                esperaAbierta ||
                clienteAbierto ||
                cobroCCAbierto ||
                cancelarAbierto ||
                modalCaja !== null ||
                modalAjuste !== null ||
                modalAbrirCajonAbierto ||
                modalConsultarVentasAbierto ||
                modalInformeAbierto ||
                modalSenaEnvase !== null
              ? 'ignorar'
              : null,
  )
  const modo = $derived(modoDe({ modal: tipoModal, busqueda: busquedaAbierta }))
  const teclaAyuda = $derived(teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'ayuda') : null)
  const teclaEspera = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'ver_espera') ?? 'Q') : 'Q')
  const teclaCliente = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'asignar_cliente') ?? 'W') : 'W')
  const teclaCobroCC = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'cobro_cuenta_corriente') ?? 'Alt+W') : 'Alt+W')
  const teclaConsultarVentas = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'consultar_ventas') ?? 'Alt+T') : 'Alt+T')
  const teclasCobro = $derived({
    billete1000: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'billete_1000') ?? 'F5') : 'F5',
    billete2000: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'billete_2000') ?? 'F6') : 'F6',
    billete10000: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'billete_10000') ?? 'F7') : 'F7',
    billete20000: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'billete_20000') ?? 'F8') : 'F8',
    justo: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'justo') ?? 'J') : 'J',
    confirmarImprimir: teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'confirmar_imprimir') ?? 'P') : 'P',
  })
  const accionesHabilitadas = $derived(
    fiadoHabilitado
      ? ACCIONES_IMPLEMENTADAS
      : new Set([...ACCIONES_IMPLEMENTADAS].filter((a) => a !== 'asignar_cliente' && a !== 'cobro_cuenta_corriente')),
  )
  const filas = $derived(teclado.estado.config ? filasAyuda(teclado.estado.config.atajos, accionesHabilitadas) : [])
  const fijas = $derived(teclado.estado.config ? filasFijas(teclado.estado.config.fijas) : [])
  const enviandoModal = $derived(
    turno.estado.enviando ||
      ticket.estado.enviando ||
      espera.estado.enviando ||
      operandoEspera ||
      operandoCobroCC ||
      operandoQR ||
      operandoCaja ||
      operandoDevoluciones,
  )
  const avisoActivo = $derived(avisoCaja ?? ticket.estado.aviso)
  const tieneCobrosMonitoreados = $derived(cobrosRecibidos.estado.cuentas.some((c) => c.verCobros))
  const itemAjustableSeleccionado = $derived.by(() => {
    const v = ticket.estado.venta
    if (!v || ticket.estado.itemSeleccionadoId === null) return null
    const it = v.items.find((i) => i.id === ticket.estado.itemSeleccionadoId)
    if (!it || it.tipo === 'AJUSTE') return null
    return { id: it.id, descripcion: it.descripcion }
  })

  // T-PC1-17: el resultado de P (RF-47) se va solo; cada P nuevo reinicia la cuenta.
  const DURACION_MENSAJE_REIMPRESION_MS = 5000
  $effect(() => {
    if (impresora.estado.mensaje === null) return
    const t = setTimeout(() => impresora.cerrarMensaje(), DURACION_MENSAJE_REIMPRESION_MS)
    return () => clearTimeout(t)
  })

  const itemDestacado = $derived.by(() => {
    const v = ticket.estado.venta
    if (!v || v.items.length === 0) return null
    return v.items.find((i) => i.id === v.ultimoItemId) ?? v.items[v.items.length - 1]
  })

  // Lecturas del lector en orden, de a una, sin perderse (hueco 11).
  const colaLecturas = crearColaSerial<string>(async (entrada) => {
    // Si hay otro envío en vuelo (Enter a mano, Supr), la lectura espera su turno.
    while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
    await ticket.escanear(entrada, 'lector')
  })

  function cargarFeatures(): void {
    void clientesApi
      .obtenerFeatures()
      .then((f) => {
        fiadoHabilitado = f.fiadoEnabled
        impresionModo = f.impresionModo
        impresionDefault = f.impresionDefault
      })
      .catch(() => {})
    void clienteQR
      .integrado()
      .then((v) => (qrIntegrado = v))
      .catch(() => {})
    void clienteQR
      .pointIntegrado()
      .then((v) => (pointIntegrado = v))
      .catch(() => {})
  }

  function leerCobroQR(): void {
    const pedidaEn = cobroQR.version()
    void clienteQR
      .ver()
      .then((r) => cobroQR.leido(r, pedidaEn))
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

  onMount(() => {
    void turno.cargar()
    void teclado.cargar()
    cargarFeatures()
    cargarCuentasCobro()
    void cobrosRecibidos.cargar()
    leerCobroQR()
    if (turno.estado.carga === 'abierto') {
      void ticket.cargar()
      void panel.cargar()
      void espera.cargar()
    }
    const desinstalarLector = instalarLector<DestinoLectura>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      // El destino se fija con el modo en que arrancó la ráfaga: si su primera
      // letra abrió la Búsqueda o cerró la ayuda, la lectura entera va adonde
      // iba (hallazgo 1).
      contexto: () => destinoLectura({ modal: tipoModal, busqueda: busquedaAbierta, turno: turno.estado.carga }),
      alLeer,
    })
    return () => {
      desinstalarLector()
      cobrosRecibidos.fijarModalCobroAbierto(false)
    }
  })

  // No sonar ni interrumpir con avisos de cobros recibidos mientras hay un cobro abierto (CP-51).
  $effect(() => {
    cobrosRecibidos.fijarModalCobroAbierto(cobroAbierto || esperaQR !== null)
  })

  // Otra pantalla guardó la Configuración: se releen los features (T-PC1-24).
  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    cargarFeatures()
    void cobrosRecibidos.cargar()
  })

  // Al volver la conexión en vivo se releen los features y lo que no cargó.
  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado') {
      if (teclado.estado.carga === 'error') void teclado.cargar()
      cargarFeatures()
      if (!cuentasCargadas) cargarCuentasCobro()
      void cobrosRecibidos.cargar()
      leerCobroQR()
    }
    conexionPrevia = e
  })

  // Sin modal, el foco vive en Buscar (Búsqueda abierta) o en Código (hallazgo 3).
  $effect(() => {
    if (turno.estado.carga === 'abierto' && !modalAbierto) {
      if (busquedaAbierta) panelBusqueda?.enfocar()
      else campoCodigo?.focus()
    }
  })

  // Sin turno no hay búsqueda (exige turno en el backend).
  $effect(() => {
    if (turno.estado.carga !== 'abierto' && buscador.estado.tipo !== null) buscador.cerrar()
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
    if (ticket.estado.venta === null && !ticket.estado.enviando && (cobroAbierto || cancelarAbierto)) {
      cobroAbierto = false
      cobroPaso = 'selector'
      cancelarAbierto = false
    }
  })

  function enfocarCampo(): void {
    if (turno.estado.carga !== 'abierto' || modalAbierto) return
    if (busquedaAbierta) panelBusqueda?.enfocar()
    else campoCodigo?.focus()
  }

  function mostrarAvisoLector(texto: string): void {
    avisoLector = { texto, marca: ++marcaAviso }
  }

  /** Hay otro modal además del consultor (el consultor se abre solo desde Escaneo, sin modal). */
  function modalAbiertoSinConsultor(): boolean {
    return (
      modalFondoAbierto ||
      genericoPendiente !== null ||
      pesablePendiente !== null ||
      modalRapidoAbierto ||
      ayudaAbierta ||
      esperaAbierta ||
      clienteAbierto ||
      cobroCCAbierto ||
      cobroAbierto ||
      esperaQR !== null ||
      cancelarAbierto ||
      modalCaja !== null ||
      modalAjuste !== null ||
      modalAbrirCajonAbierto ||
      modalConsultarVentasAbierto ||
      modalSenaEnvase !== null ||
      modalInformeAbierto ||
      modalEtiquetasAbierto
    )
  }

  /** Quita la letra de consultar_precio del principio de una lectura que abrió el consultor. */
  function sinTeclaConsultor(codigo: string): string {
    const tecla = teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'consultar_precio') : null
    if (tecla !== null && tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla) return codigo.slice(1)
    return codigo
  }

  // Destino de cada lectura según el modo en que arrancó (RN-15, CP-37, CP-38).
  function alLeer(codigo: string, d: DestinoLectura): void {
    // Protección ADR 0013: si la 1ª tecla de la ráfaga abrió cobro, Q, H, W, Alt+W o F11, se ignora toda la lectura.
    if (cobroAbierto || esperaQR !== null) {
      audio.error()
      mostrarAvisoLector(AVISO_COBRO)
      return
    }
    if (
      esperaAbierta ||
      ayudaAbierta ||
      clienteAbierto ||
      cobroCCAbierto ||
      cancelarAbierto ||
      modalCaja !== null ||
      modalAjuste !== null ||
      modalAbrirCajonAbierto ||
      modalConsultarVentasAbierto ||
      modalInformeAbierto ||
      modalSenaEnvase !== null
    ) {
      audio.error()
      mostrarAvisoLector(AVISO_MODAL)
      return
    }
    // Consultor V: la lectura llena su campo y consulta sola (RF-30, RN-15).
    // Si la ráfaga arrancó fuera del consultor y ahora está abierto, su primera
    // tecla fue la que lo abrió (V a menos de lector_umbral_ms de la lectura,
    // límite de ADR 0013): la lectura va al consultor sin esa letra.
    if (consultorAbierto && (d.tipo === 'campo_codigo' || !modalAbiertoSinConsultor())) {
      const lectura = d.tipo === 'campo_codigo' ? codigo : sinTeclaConsultor(codigo)
      consultorCodigo = lectura
      void consultarPrecio(lectura, 'lector')
      return
    }
    // Etiquetas Alt+E: la lectura agrega el producto a la cola, no al ticket (RN-15).
    if (modalEtiquetasAbierto && d.tipo === 'campo_codigo') {
      void modalEtiquetasRef?.agregarCodigo(codigo)
      return
    }
    if (d.tipo === 'campo_codigo') {
      // Mientras se confirma el alta, la lectura no se pierde en silencio (hallazgo 11).
      if (!modalRapidoAbierto || ticket.estado.enviando) {
        audio.error()
        mostrarAvisoLector(TXT_ESPERA)
        return
      }
      rapidoCodigo = codigo
      rapidoError = null
      void modalRapidoRef?.consultarEAN(codigo)
      return
    }
    if (d.tipo === 'ignorar') {
      audio.error()
      mostrarAvisoLector(d.aviso)
      return
    }
    if (operandoEspera || espera.estado.enviando) {
      audio.error()
      mostrarAvisoLector(TXT_ESPERA)
      return
    }
    // Al ticket: reemplaza lo tecleado a mano (conserva N*) y se lleva el
    // multiplicador fijado (hallazgo 9); en Búsqueda, la búsqueda sigue abierta.
    const entrada = entradaParaLectura(busquedaAbierta ? '' : entradaCodigo, codigo, ticket.estado.multiplicador)
    if (!busquedaAbierta) {
      entradaCodigo = ''
      if (campoCodigo) campoCodigo.value = ''
    }
    if (entrada.includes('*')) ticket.tomarMultiplicador()
    if (!colaLecturas.encolar(entrada)) {
      audio.error()
      mostrarAvisoLector(TXT_ESPERA)
    }
  }

  function abrirBusqueda(ev: KeyboardEvent): void {
    const mapa = teclado.estado.mapa
    const acc = mapa ? accionPara(mapa, idDeEvento(ev), 'escaneo') : null
    const tipo = acc ? TIPO_BUSQUEDA[acc] : undefined
    if (tipo === undefined) return
    buscador.abrir(tipo)
  }

  function cerrarBusqueda(): void {
    buscador.cerrar()
  }

  // Botón «Buscar por nombre» (ADR 0028): abre la misma búsqueda por nombre
  // que la tecla M, para usarla sin teclado.
  function abrirBusquedaPorNombre(): void {
    if (modalAbierto || operandoEspera || busquedaAbierta) return
    buscador.abrir('nombre')
  }

  // Enter en Búsqueda (RF-01, RF-27): espera la búsqueda pendiente y agrega la
  // fila resaltada. Sin resultados: sonido de error, la búsqueda sigue y no se
  // ofrece alta rápida.
  async function elegirResultado(): Promise<void> {
    const habiaError = buscador.estado.error !== null
    const fila = await buscador.elegir()
    if (fila === null) {
      // Esc mientras esperaba la respuesta: no es un error (revisión F4).
      if (buscador.estado.tipo === null) return
      // Enter con la búsqueda en error la relanza; si volvió con filas, se ven.
      if (habiaError && buscador.estado.error === null && buscador.estado.resultados.length > 0) return
      audio.error()
      return
    }
    await agregarFila(fila)
  }

  async function elegirResultadoPorIndice(indice: number): Promise<void> {
    buscador.seleccionar(indice)
    const fila = buscador.estado.resultados[indice]
    if (fila !== undefined) await agregarFila(fila)
  }

  /**
   * Agrega una fila de la búsqueda (hueco 10 y 11). NORMAL: si se agrega, la
   * búsqueda se cierra; si falla, queda abierta con el error. Con el código
   * exacto de un pack, va como un código tecleado (RF-34). PESABLE y
   * PRECIO_LIBRE cierran la búsqueda y abren su recuadro. El N* pendiente se
   * conserva (RF-60).
   */
  async function agregarFila(f: FilaBusqueda): Promise<void> {
    if (ticket.estado.enviando) return
    if (f.tipo === 'PESABLE') {
      if (ticket.estado.multiplicador > 1) {
        ticket.rechazarMultiplicadorPesable()
        return
      }
      if (f.precioKgCentavos === null || f.precioKgCentavos <= 0) {
        audio.error()
        avisoCaja = 'Ese pesable no tiene precio por kilo cargado.'
        return
      }
      cerrarBusqueda()
      pesablePendiente = {
        productoId: f.productoId,
        nombre: f.nombre,
        plu: f.plu,
        precioKgCentavos: f.precioKgCentavos,
        rubroNombre: f.rubroNombre,
      }
      pesableError = null
      return
    }
    if (f.tipo === 'PRECIO_LIBRE') {
      if (f.codigoGenerico === null) {
        audio.error()
        return
      }
      cerrarBusqueda()
      genericoPendiente = f.codigoGenerico
      genericoNombre = f.nombre
      genericoTexto = ''
      genericoError = null
      return
    }
    const ok =
      f.codigoExacto && f.codigo !== null
        ? (await ticket.escanear(f.codigo, 'teclado')) === 'agregado'
        : await ticket.agregarProductoPanel(f.productoId)
    if (ok) cerrarBusqueda()
    enfocarCampo()
  }

  function abrirConsultor(): void {
    consultaVigente++
    consultorCodigo = ''
    consultorProducto = null
    consultorError = null
    consultorCargando = false
    consultorRespuesta = null
    consultorAbierto = true
  }

  function cerrarConsultor(): void {
    consultaVigente++
    consultorAbierto = false
    consultorCargando = false
  }

  async function consultarPrecio(codigo: string, origen: OrigenConsulta): Promise<void> {
    const mia = ++consultaVigente
    consultorCargando = true
    consultorError = null
    consultorProducto = null
    try {
      const p = await clienteBusqueda.consultarPrecio(codigo, origen)
      if (mia !== consultaVigente) return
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

  function abrirModalFondo(): void {
    textoFondo = ''
    errorFondo = null
    avisoCaja = null
    modalFondoAbierto = true
  }

  function cerrarModalFondo(): void {
    if (turno.estado.enviando) return
    modalFondoAbierto = false
    errorFondo = null
  }

  async function confirmarFondo(): Promise<void> {
    if (turno.estado.enviando) return
    const centavos = parsearCentavos(textoFondo)
    if (centavos === null) {
      errorFondo = TXT_ILEGIBLE
      return
    }
    errorFondo = null
    try {
      await turno.abrir(centavos)
      modalFondoAbierto = false
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'turno_abierto') {
        avisoCaja = e.message
        modalFondoAbierto = false
      } else if (e instanceof ErrorApi) {
        errorFondo = e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
      } else {
        errorFondo = MENSAJE_GENERICO
      }
    }
  }

  async function enviarCodigoActual(): Promise<void> {
    const entrada = entradaCodigo.trim()
    if (entrada === '' || ticket.estado.enviando) return
    const parsed = parsearEntradaCodigo(entrada)
    if (parsed !== null && (parsed.esGenerico || parsed.esPLU)) {
      const res = await ticket.consultarCodigo(entrada)
      if (res.tipo === 'generico') {
        genericoPendiente = res.producto.codigoGenerico ?? parsed.codigo
        genericoNombre = res.producto.nombre
        genericoTexto = ''
        genericoError = null
        entradaCodigo = ''
      } else if (res.tipo === 'pesable') {
        if (res.producto.precioKgCentavos === null || res.producto.precioKgCentavos <= 0) {
          audio.error()
          avisoCaja = 'Ese pesable no tiene precio por kilo cargado.'
        } else {
          pesablePendiente = {
            productoId: res.producto.productoId,
            nombre: res.producto.nombre,
            plu: res.producto.plu,
            precioKgCentavos: res.producto.precioKgCentavos,
            rubroNombre: res.producto.rubroNombre,
          }
          pesableError = null
        }
        entradaCodigo = ''
      } else if (res.tipo === 'aviso' || res.tipo === 'error') {
        entradaCodigo = ''
      }
      return
    }

    const res = await ticket.escanear(entrada, 'teclado')
    if (res === 'pedir_importe' && parsed !== null) {
      genericoPendiente = parsed.codigo
      genericoNombre = null
      genericoTexto = ''
      genericoError = null
      entradaCodigo = ''
    } else if (res === 'agregado' || res === 'inexistente' || res === 'aviso') {
      entradaCodigo = ''
    }
  }

  function cerrarModalGenerico(): void {
    if (ticket.estado.enviando) return
    genericoPendiente = null
    genericoNombre = null
    genericoError = null
  }

  async function confirmarGenerico(): Promise<void> {
    if (genericoPendiente === null || ticket.estado.enviando) return
    const centavos = parsearCentavos(genericoTexto)
    if (centavos === null || centavos <= 0) {
      genericoError = 'Ingresá un importe mayor a $0.'
      return
    }
    genericoError = null
    const res = await ticket.escanear(genericoPendiente, 'teclado', centavos)
    if (res === 'agregado') {
      genericoPendiente = null
      genericoNombre = null
      genericoTexto = ''
    } else if (res === 'inexistente') {
      genericoPendiente = null
      genericoNombre = null
      genericoTexto = ''
    } else {
      genericoError = ticket.estado.error ?? ticket.estado.aviso ?? MENSAJE_GENERICO
    }
  }

  function cerrarModalPesable(): void {
    if (ticket.estado.enviando) return
    pesablePendiente = null
    pesableError = null
  }

  async function confirmarPesable(pedido: PedidoAgregarPesable): Promise<void> {
    if (ticket.estado.enviando) return
    pesableError = null
    const ok = await ticket.agregarPesable(pedido)
    if (ok) {
      pesablePendiente = null
      pesableError = null
    } else {
      pesableError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  function alElegirProductoPanel(prod: ProductoPanel): void {
    if (!prod.activo || ticket.estado.enviando) return
    if (prod.tipo === 'PESABLE') {
      if (ticket.estado.multiplicador > 1) {
        ticket.rechazarMultiplicadorPesable()
        enfocarCampo()
        return
      }
      if (prod.precioKgCentavos === null || prod.precioKgCentavos <= 0) {
        audio.error()
        avisoCaja = 'Ese pesable no tiene precio por kilo cargado.'
        enfocarCampo()
        return
      }
      pesablePendiente = {
        productoId: prod.productoId,
        nombre: prod.nombre,
        plu: prod.plu,
        precioKgCentavos: prod.precioKgCentavos,
        rubroNombre: prod.rubroNombre,
      }
      pesableError = null
      return
    }
    if (prod.tipo === 'PRECIO_LIBRE') {
      if (prod.codigoGenerico === null) return
      genericoPendiente = prod.codigoGenerico
      genericoNombre = prod.nombre
      genericoTexto = ''
      genericoError = null
      return
    }
    void ticket.agregarProductoPanel(prod.productoId).finally(() => enfocarCampo())
  }

  function cambiarPestanaDesdeTecla(ev: KeyboardEvent): void {
    const mapa = teclado.estado.mapa
    const acc = mapa ? accionPara(mapa, idDeEvento(ev), 'escaneo') : null
    const idx = acc ? pestanaDeAccion(acc) : null
    if (idx !== null) {
      panel.seleccionarPestana(idx)
      enfocarCampo()
    }
  }

  async function cargarCategoriasParaRapido(): Promise<void> {
    if (categorias.length > 0 || cargandoCategorias) return
    cargandoCategorias = true
    try {
      categorias = await clienteTicket.listarCategoriasActivas()
      const general = categorias.find((c) => c.nombre.toLowerCase() === 'general') ?? categorias[0]
      if (rapidoCategoriaId === null && general) {
        rapidoCategoriaId = general.id
      }
    } catch (e) {
      rapidoError = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    } finally {
      cargandoCategorias = false
    }
  }

  function abrirModalRapido(): void {
    rapidoCodigo = ticket.estado.codigoInexistente ?? ''
    rapidoNombre = ''
    rapidoPrecio = ''
    rapidoMarca = ''
    rapidoCosto = ''
    rapidoError = null
    const general = categorias.find((c) => c.nombre.toLowerCase() === 'general') ?? categorias[0]
    rapidoCategoriaId = general ? general.id : null
    modalRapidoAbierto = true
    void cargarCategoriasParaRapido()
  }

  function cerrarModalRapido(): void {
    if (ticket.estado.enviando) return
    modalRapidoAbierto = false
    rapidoError = null
  }

  async function confirmarProductoRapido(): Promise<void> {
    if (ticket.estado.enviando) return
    const codigo = rapidoCodigo.trim()
    if (codigo === '') {
      rapidoError = 'Ingresá un código válido.'
      return
    }
    const nombre = rapidoNombre.trim()
    if (nombre === '') {
      rapidoError = 'Ingresá el nombre del producto.'
      return
    }
    const precioCentavos = parsearCentavos(rapidoPrecio)
    if (precioCentavos === null || precioCentavos <= 0) {
      rapidoError = 'Ingresá un precio mayor a $0.'
      return
    }
    if (rapidoCategoriaId === null) {
      rapidoError = 'Elegí una categoría.'
      return
    }
    let costoCentavos = 0
    if (rapidoCosto.trim() !== '') {
      const c = parsearCentavos(rapidoCosto)
      if (c === null) {
        rapidoError = 'Ingresá un costo válido.'
        return
      }
      costoCentavos = c
    }
    rapidoError = null
    const ok = await ticket.crearProductoRapido({
      codigo,
      nombre,
      precioVentaCentavos: precioCentavos,
      categoriaId: rapidoCategoriaId,
      marca: rapidoMarca.trim() === '' ? null : rapidoMarca.trim(),
      costoCentavos,
    })
    if (ok) {
      modalRapidoAbierto = false
      rapidoError = null
    } else {
      rapidoError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  function abrirEspera(): void {
    if (operandoEspera || espera.estado.enviando) return
    avisoCaja = null
    void espera.abrir()
  }

  function cerrarEspera(): void {
    if (operandoEspera || espera.estado.enviando) return
    espera.cerrar()
  }

  async function pausarTicket(): Promise<void> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    operandoEspera = true
    avisoCaja = null
    try {
      await colaLecturas.esperar()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      const ok = await espera.pausar()
      if (ok) {
        entradaCodigo = ''
        if (campoCodigo) campoCodigo.value = ''
        ticket.limpiarEntrada()
        ticket.cerrarAviso()
        avisoCaja = null
        enfocarCampo()
      } else if (espera.estado.error) {
        avisoCaja = espera.estado.error
      }
    } finally {
      operandoEspera = false
    }
  }

  async function retomarTicket(id?: number): Promise<void> {
    if (operandoEspera || espera.estado.enviando || turno.estado.enviando) return
    operandoEspera = true
    try {
      await colaLecturas.esperar()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      while (espera.estado.cargando && espera.estado.abierto) await new Promise((r) => setTimeout(r, 10))
      if (!espera.estado.abierto) return
      const ok = id === undefined ? await espera.retomarSeleccionado() : await espera.retomar(id)
      if (ok) {
        entradaCodigo = ''
        if (campoCodigo) campoCodigo.value = ''
        ticket.limpiarEntrada()
        ticket.cerrarAviso()
        avisoCaja = null
        enfocarCampo()
      }
    } finally {
      operandoEspera = false
    }
  }

  function abrirModalCliente(): void {
    if (modalAbierto) return
    avisoCaja = null
    clienteError = null
    clienteAbierto = true
  }

  function cerrarModalCliente(): void {
    if (ticket.estado.enviando) return
    clienteAbierto = false
    clienteError = null
    ticket.limpiarEntrada()
  }

  async function asignarClienteATicket(clienteId: number | null): Promise<void> {
    if (ticket.estado.enviando) return
    clienteError = null
    const ok = await ticket.asignarCliente(clienteId)
    if (ok) {
      clienteAbierto = false
      clienteError = null
    } else {
      clienteError = ticket.estado.error ?? MENSAJE_GENERICO
    }
  }

  async function abrirModalCobroCC(): Promise<void> {
    if (modalAbierto) return
    avisoCaja = null
    try {
      cuentasCobro = await cuentasApi.listar()
      cuentasCargadas = true
    } catch {
      // Sin red se mantienen las cuentas ya cargadas: el efectivo anda igual.
    }
    cobroCCAbierto = true
  }

  function cerrarModalCobroCC(): void {
    if (operandoCobroCC) return
    cobroCCAbierto = false
  }

  // RF-10: tecla C y botón «Ticket / Factura». El backend es quien decide (CUIT listo, ticket abierto).
  async function alternarFacturaTicket(): Promise<void> {
    if (ticket.estado.venta === null) {
      avisoCaja = 'Escaneá algo antes de marcar la factura.'
      return
    }
    avisoCaja = null
    await ticket.alternarFactura()
  }

  let abriendoCobro = false

  async function abrirModalCobro(): Promise<void> {
    if (abriendoCobro || operandoEspera || modalAbierto) return
    abriendoCobro = true
    try {
      await colaLecturas.esperar()
      while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
      if (modalAbierto) return
      const v = ticket.estado.venta
      // Tras recargar la página la marca sigue, pero los CUIT no: se piden de nuevo (es idempotente).
      if (v?.facturarManual === true && ticket.estado.cuitsFactura.length === 0) await ticket.alternarFactura(true)
      if (v === null || v.items.length === 0) {
        audio.error()
        avisoCaja = 'Agregá al menos un producto antes de cobrar.'
        return
      }
      if (!puedeAbrirCobro(v)) {
        audio.error()
        avisoCaja = 'Esta venta tiene un cobro en curso.'
        return
      }
      avisoCaja = null
      ultimaVentaAviso = null
      try {
        cuentasCobro = await cuentasApi.listar()
        cuentasCargadas = true
      } catch {
        // Si falla la recarga rápida, mantiene las cuentas ya cargadas (offline).
      }
      if (modalAbierto) return
      cobroPaso = 'selector'
      cobroEnCampoTexto = false
      manualQR = null
      manualTransferencia = null
      manualPoint = null
      noCobradoQR = null
      cobroAbierto = true
    } finally {
      abriendoCobro = false
    }
  }

  function cerrarModalCobro(): void {
    if (ticket.estado.enviando || operandoQR) return
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    ultimoCodigoQR = null
    ticket.limpiarEntrada()
  }

  async function alConfirmarCobro(pedido: PedidoCobrar): Promise<boolean> {
    const totalPrevio = ticket.estado.venta?.totalFinalCentavos ?? 0
    const res = await ticket.cobrar(pedido)
    if (res === null) return false
    ultimaVentaAviso = {
      numeroTicket: res.venta.numeroTicket,
      totalCentavos: res.venta.totalFinalCentavos || totalPrevio,
      vueltoCentavos: res.vueltoCentavos,
      tuvoEfectivo: res.pagos.some((p) => p.medio === 'EFECTIVO'),
      imprimir: res.imprimir,
    }
    cobroAbierto = false
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    entradaCodigo = ''
    if (campoCodigo) campoCodigo.value = ''
    campoCodigo?.focus()
    return true
  }

  // T-PC3-05: código del último error de apertura QR/Point/transferencia; el modal de cobro reacciona al código.
  let ultimoCodigoQR = $state<string | null>(null)
  const codigoErrorCobro = $derived(ticket.estado.codigoError ?? ultimoCodigoQR)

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

  async function accionQR(b: BotonQR): Promise<void> {
    const c = cobroQR.estado.cobro
    if (c === null || operandoQR) return
    errorQR = null
    if (b === 'volver') {
      cobroQR.cerrar()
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
    if (b === 'cancelar' || b === 'manual') cerradoPorCajero = `${c.ventaId}-${c.numero}`
    try {
      const r = await clienteQR[b]()
      if (b === 'manual') {
        if (r.estado === 'Aprobado') {
          if (cobroQR.estado.cobro !== null) cobroQR.respuesta(r)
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
    }
  }

  function avisarCobradaQR(c: CobroQR): void {
    const v = ticketDelQR?.ventaId === c.ventaId ? ticketDelQR : null
    audio.ok()
    ultimaVentaAviso = {
      numeroTicket: v?.numeroTicket ?? null,
      // En un cobro mixto el aviso lleva el total de la venta, no el del último tramo.
      totalCentavos: v?.conParciales ? v.totalCentavos + c.recargoCentavos : c.montoCentavos,
      vueltoCentavos: 0,
      tuvoEfectivo: false,
      imprimir: null,
    }
    ticket.establecerVenta(null)
    entradaCodigo = ''
    void ticket.cargar()
  }

  // El número de ticket se guarda mientras dura la espera.
  let ticketDelQR: { ventaId: number; numeroTicket: number; totalCentavos: number; conParciales: boolean } | null = null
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
  let marcaCobro = ''
  let cobroPrevio: CobroQR | null = null
  $effect(() => {
    const c = esperaQR
    const marca = c === null ? '' : `${c.ventaId}-${c.numero}-${c.estado}`
    if (marca === marcaCobro) return
    marcaCobro = marca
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
      if (c.estado === 'Aprobado' && !ventaCerrada(c)) {
        // Un tramo aprobado que deja resto: se vuelve al cobro por el restante (RF-06).
        cobroPrevio = null
        cobroQR.cerrar()
        if (reaperturaParcial(c).reabrir) void reabrirCobroParcial()
        else void ticket.cargar()
      } else if (c.estado === 'Aprobado') {
        cobroPrevio = null
        avisarCobradaQR(c)
        cobroQR.cerrar()
      } else if (c.estado === 'Cancelado') {
        cobroPrevio = null
        cobroQR.cerrar()
        void ticket.cargar()
        if (cerradoPorCajero !== `${c.ventaId}-${c.numero}`) {
          audio.error()
          noCobradoQR = `No se cobró: ${c.mensaje || 'El cobro se canceló.'}`
        }
      } else if (botonesDe(c).includes('volver')) {
        audio.error()
        void ticket.cargar()
      }
    })
  })

  // Suena cuando aparece una transferencia candidata nueva (RF-08).
  // La primera vez que se ve un cobro (p. ej. tras F5) las candidatas ya guardadas no suenan.
  let candidatasVistas: string[] = []
  let cobroVisto = ''
  $effect(() => {
    const c = esperaQR
    untrack(() => {
      if (c === null || c.medio !== 'TRANSFERENCIA') {
        candidatasVistas = []
        cobroVisto = ''
        return
      }
      const claves = c.candidatas.map((k) => `${c.ventaId}-${c.numero}-${k.id}`)
      if (cobroVisto !== `${c.ventaId}-${c.numero}`) {
        cobroVisto = `${c.ventaId}-${c.numero}`
        candidatasVistas = claves
        return
      }
      const nuevas = claves.filter((k) => !candidatasVistas.includes(k))
      if (nuevas.length > 0) {
        candidatasVistas = [...candidatasVistas, ...nuevas]
        audio.ok()
      }
    })
  })

  // Cada aviso de pago suena una vez (D1, D6).
  $effect(() => {
    void cobroQR.estado
    untrack(() => {
      if (cobroQR.hayAvisosNuevos()) audio.error()
    })
  })

  async function entenderPagoQR(intentoId: number): Promise<void> {
    try {
      cobroQR.entendido(await clienteQR.entendido(intentoId))
    } catch (e) {
      audio.error()
      avisoCaja = textoDeError(e)
    }
  }

  // Lo que queda por cobrar después del tramo en espera (aritmética entera).
  function restoTrasTramo(c: CobroQR): number {
    const v = ticket.estado.venta
    if (v === null || v.id !== c.ventaId) return 0
    const falta = v.restanteCentavos ?? v.totalFinalCentavos
    return Math.max(0, falta - (c.montoCentavos - c.recargoCentavos))
  }

  async function reabrirCobroParcial(): Promise<void> {
    // Modal de cobro desde el primer instante: la lectura se ignora (RN-15).
    reabriendoCobro = true
    try {
      await ticket.cargar()
      try {
        cuentasCobro = await cuentasApi.listar()
      } catch {
        // Sin red se sigue con las cuentas ya cargadas.
      }
      let v = ticket.estado.venta
      if (v === null || !puedeAbrirCobro(v)) {
        await ticket.cargar()
        v = ticket.estado.venta
      }
      if (cobroAbierto) return
      if (v === null || !puedeAbrirCobro(v)) {
        audio.error()
        avisoCaja = avisoReaperturaFallida(v)
        return
      }
      abrirModalCobroParcial()
    } finally {
      reabriendoCobro = false
    }
  }

  function abrirModalCobroParcial(): void {
    avisoCaja = null
    ultimaVentaAviso = null
    manualQR = null
    manualTransferencia = null
    manualPoint = null
    noCobradoQR = null
    cobroPaso = 'selector'
    cobroEnCampoTexto = false
    cobroAbierto = true
  }

  async function revisarCierre(c: CobroQR): Promise<void> {
    await ticket.cargar()
    if (ticket.estado.venta === null && ticket.estado.error === null) avisarCobradaQR(c)
  }

  async function iniciarCancelacionTicket(): Promise<void> {
    if (abriendoCobro || ticket.estado.enviando || operandoEspera) return
    await colaLecturas.esperar()
    while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
    if (modalAbierto) return
    const v = ticket.estado.venta
    if (v === null) {
      audio.error()
      avisoCaja = 'No hay un ticket en curso para cancelar.'
      return
    }
    if (v.items.length === 0) {
      const cancelada = await ticket.cancelar()
      if (cancelada !== null) {
        entradaCodigo = ''
        if (campoCodigo) campoCodigo.value = ''
        avisoCaja = 'Ticket cancelado.'
        enfocarCampo()
      }
      return
    }
    if ((v.pagosParciales ?? []).some((p) => p.pasadoManual !== true)) {
      // Con una parte cobrada no se cancela: el backend explica cómo seguir.
      await ticket.cancelar()
      if (ticket.estado.error !== null) {
        avisoCaja = ticket.estado.error
        ticket.limpiarEntrada()
      }
      return
    }
    avisoCaja = null
    ticket.limpiarEntrada()
    cancelarAbierto = true
  }

  function cerrarModalCancelar(): void {
    if (ticket.estado.enviando) return
    cancelarAbierto = false
    ticket.limpiarEntrada()
  }

  async function confirmarCancelacion(motivo: string): Promise<void> {
    const cancelada = await ticket.cancelar(motivo)
    if (cancelada !== null) {
      cancelarAbierto = false
      entradaCodigo = ''
      if (campoCodigo) campoCodigo.value = ''
      avisoCaja = 'Ticket cancelado.'
      campoCodigo?.focus()
    }
  }

  function abrirModalCaja(m: ModalCaja): void {
    if (modalAbierto) return
    avisoCaja = null
    modalCaja = m
  }

  function cerrarModalCaja(): void {
    if (operandoCaja) return
    modalCaja = null
  }

  // Z (RF-20, CP-45): la caja queda sin turno; los tickets en espera pasan al siguiente.
  function alCerrarZ(r: ResultadoCierreZ): void {
    modalCaja = null
    operandoCaja = false
    entradaCodigo = ''
    if (campoCodigo) campoCodigo.value = ''
    ultimaVentaAviso = null
    void turno.cargar()
    avisoCaja = textoTicketsEnEspera(r.ticketsEnEspera)
  }

  function avisarTicketEnCurso(): void {
    audio.error()
    avisoCaja = TXT_Z_CON_TICKET
  }

  function abrirModalAjuste(tipo: TipoAjuste): void {
    if (modalAbierto) return
    const v = ticket.estado.venta
    if (v === null || !v.items.some((i) => i.tipo !== 'AJUSTE')) {
      audio.error()
      avisoCaja = 'Agregá al menos un producto antes de aplicar un ajuste.'
      return
    }
    avisoCaja = null
    ticket.limpiarEntrada()
    modalAjuste = tipo
  }

  function cerrarModalAjuste(): void {
    if (ticket.estado.enviando) return
    modalAjuste = null
    ticket.limpiarEntrada()
  }

  async function confirmarAjuste(pedido: PedidoAgregarAjuste): Promise<void> {
    const ok = await ticket.agregarAjuste(pedido)
    if (ok) {
      modalAjuste = null
      enfocarCampo()
    }
  }

  function abrirModalCajon(): void {
    if (modalAbierto) return
    avisoCaja = null
    modalAbrirCajonAbierto = true
  }

  function cerrarModalCajon(): void {
    if (operandoDevoluciones) return
    modalAbrirCajonAbierto = false
  }

  function alAbrirCajon(): void {
    modalAbrirCajonAbierto = false
    operandoDevoluciones = false
    avisoCaja = 'Cajón abierto.'
    enfocarCampo()
  }

  function abrirModalConsultarVentas(): void {
    if (modalAbierto) return
    avisoCaja = null
    modalConsultarVentasAbierto = true
  }

  function cerrarModalConsultarVentas(): void {
    if (operandoDevoluciones) return
    modalConsultarVentasAbierto = false
  }

  function abrirModalInforme(): void {
    if (modalAbierto) return
    avisoCaja = null
    modalInformeAbierto = true
  }

  function cerrarModalInforme(): void {
    modalInformeAbierto = false
    enfocarCampo()
  }

  function abrirModalEtiquetas(): void {
    if (modalAbierto) return
    avisoCaja = null
    modalEtiquetasAbierto = true
  }

  function cerrarModalEtiquetas(): void {
    modalEtiquetasAbierto = false
    enfocarCampo()
  }

  function abrirModalSenaEnvase(m: ModoModalSenaEnvase): void {
    if (modalAbierto) return
    avisoCaja = null
    ticket.limpiarEntrada()
    modalSenaEnvase = m
  }

  function cerrarModalSenaEnvase(): void {
    if (ticket.estado.enviando || operandoDevoluciones) return
    modalSenaEnvase = null
    ticket.limpiarEntrada()
  }

  async function confirmarAgregarSenaEnvase(pedido: PedidoAgregarSenaEnvase): Promise<void> {
    const ok = await ticket.agregarSenaEnvase(pedido)
    if (ok) {
      modalSenaEnvase = null
      enfocarCampo()
    }
  }

  function alDevolverSenaEnvase(res: ResultadoDevolucion): void {
    modalSenaEnvase = null
    operandoDevoluciones = false
    const etiqueta = res.devolucion.tipo === 'SENA' ? 'Seña devuelta' : 'Envase devuelto'
    avisoCaja = `${etiqueta}: ${formatearPantalla(res.devolucion.montoCentavos)}.`
    enfocarCampo()
  }

  function cancelarModalActivo(): void {
    if (modalEtiquetasAbierto) cerrarModalEtiquetas()
    else if (modalInformeAbierto) cerrarModalInforme()
    else if (modalAjuste !== null) cerrarModalAjuste()
    else if (modalAbrirCajonAbierto) cerrarModalCajon()
    else if (modalConsultarVentasAbierto) cerrarModalConsultarVentas()
    else if (modalSenaEnvase !== null) cerrarModalSenaEnvase()
    else if (modalCaja !== null) cerrarModalCaja()
    else if (ayudaAbierta) ayudaAbierta = false
    else if (consultorAbierto) cerrarConsultor()
    else if (esperaAbierta) cerrarEspera()
    else if (clienteAbierto) cerrarModalCliente()
    else if (cobroCCAbierto) cerrarModalCobroCC()
    else if (esperaQR !== null) void accionQR(botonesDe(esperaQR)[0] === 'cancelar' ? 'cancelar' : 'volver')
    else if (cobroAbierto) cerrarModalCobro()
    else if (cancelarAbierto) cerrarModalCancelar()
    else if (modalFondoAbierto) cerrarModalFondo()
    else if (genericoPendiente !== null) cerrarModalGenerico()
    else if (pesablePendiente !== null) cerrarModalPesable()
    else if (modalRapidoAbierto) cerrarModalRapido()
  }

  async function confirmarModalActivo(): Promise<void> {
    if (modalEtiquetasAbierto) await modalEtiquetasRef?.confirmar()
    else if (modalInformeAbierto) await modalInformeRef?.confirmar()
    else if (modalAjuste !== null) await modalAjusteRef?.confirmar()
    else if (modalAbrirCajonAbierto) await modalAbrirCajonRef?.confirmar()
    else if (modalConsultarVentasAbierto) await modalConsultarVentasRef?.confirmar()
    else if (modalSenaEnvase !== null) await modalSenaEnvaseRef?.confirmar()
    else if (modalCaja !== null) await modalCajaRef?.confirmar()
    else if (ayudaAbierta) ayudaAbierta = false
    else if (consultorAbierto) await consultarPrecio(consultorCodigo, 'teclado')
    else if (esperaAbierta) await retomarTicket()
    else if (clienteAbierto) await modalClienteRef?.confirmar()
    else if (cobroCCAbierto) await modalCobroCCRef?.confirmar()
    else if (cobroAbierto) await modalCobroRef?.confirmar(false)
    else if (cancelarAbierto) await modalCancelarRef?.confirmar()
    else if (modalFondoAbierto) await confirmarFondo()
    else if (genericoPendiente !== null) await confirmarGenerico()
    else if (pesablePendiente !== null) modalPesableRef?.confirmar()
    else if (modalRapidoAbierto) await confirmarProductoRapido()
  }

  function cerrarAvisoActivo(): void {
    avisoCaja = null
    ticket.cerrarAviso()
    enfocarCampo()
  }

  function limpiarTodoEntrada(): void {
    entradaCodigo = ''
    ticket.limpiarEntrada()
    enfocarCampo()
  }

  function alTeclearCodigo(ev: KeyboardEvent): void {
    if (!ev.ctrlKey && !ev.altKey && !ev.metaKey && ev.key.length === 1 && !esCaracterCodigoValido(ev.key)) {
      ev.preventDefault()
    }
  }

  function alEditarCodigo(ev: Event): void {
    const input = ev.currentTarget as HTMLInputElement
    const filtrado = filtrarEntradaCodigo(input.value)
    const multMatch = PATRON_MULT_PARCIAL.exec(filtrado)
    if (multMatch !== null) {
      const mult = parsearMultiplicador(multMatch[1])
      if (mult !== null) {
        ticket.fijarMultiplicador(mult)
        entradaCodigo = ''
        input.value = ''
        return
      }
    }
    entradaCodigo = filtrado
    if (input.value !== filtrado) input.value = filtrado
  }

  function alTeclear(ev: KeyboardEvent): void {
    const accion = accionCaja(ev, {
      turno: turno.estado.carga,
      modalAbierto,
      enviando: enviandoModal,
      aviso: avisoActivo !== null,
      hayEntrada: entradaCodigo.trim().length > 0,
      tieneMultiplicador: ticket.estado.multiplicador > 1,
      hayInexistente: ticket.estado.codigoInexistente !== null || ticket.estado.error !== null,
      mapa: teclado.estado.mapa,
      busqueda: busquedaAbierta,
      ayudaAbierta,
      esperaAbierta,
      clienteAbierto,
      cobroCCAbierto,
      cobroAbierto,
      cobroPaso,
      esperandoQR: esperaQR !== null,
      cancelarAbierto,
      ticketConItems: (ticket.estado.venta?.items.length ?? 0) > 0,
      pagoProveedorAbierto: modalCaja === 'pago_proveedor',
      reimprimirCierreAbierto: modalCaja === 'reimprimir_cierre',
      etiquetasAbierto: modalEtiquetasAbierto,
      etiquetasCampoVacio: modalEtiquetasRef?.campoVacio() ?? true,
      fiadoHabilitado,
      transferenciaHabilitada,
      qrHabilitado,
      tarjetaHabilitada,
      enCampoTexto: cobroEnCampoTexto,
      enRafaga: esDeRafaga(ev),
    })
    if (accion === 'ninguna') return
    ev.preventDefault()
    if (operandoEspera && !modalAbierto) return
    if (accion === 'abrir_modal') abrirModalFondo()
    else if (accion === 'cancelar') cancelarModalActivo()
    else if (accion === 'confirmar') void confirmarModalActivo()
    else if (accion === 'reintentar') void turno.cargar()
    else if (accion === 'cerrar_aviso') cerrarAvisoActivo()
    else if (accion === 'subir') ticket.moverSeleccion(-1)
    else if (accion === 'bajar') ticket.moverSeleccion(1)
    else if (accion === 'suprimir') void ticket.suprimirSeleccionado()
    else if (accion === 'enviar_codigo') void enviarCodigoActual()
    else if (accion === 'limpiar_entrada') limpiarTodoEntrada()
    else if (accion === 'abrir_busqueda') abrirBusqueda(ev)
    else if (accion === 'cerrar_busqueda') cerrarBusqueda()
    else if (accion === 'abrir_ayuda') ayudaAbierta = true
    else if (accion === 'cambiar_pestana') cambiarPestanaDesdeTecla(ev)
    else if (accion === 'abrir_consultor') abrirConsultor()
    else if (accion === 'elegir_resultado') void elegirResultado()
    else if (accion === 'resultado_anterior') buscador.anterior()
    else if (accion === 'resultado_siguiente') buscador.siguiente()
    else if (accion === 'enviar_espera') void pausarTicket()
    else if (accion === 'ver_espera') abrirEspera()
    else if (accion === 'espera_anterior') espera.moverSeleccion(-1)
    else if (accion === 'espera_siguiente') espera.moverSeleccion(1)
    else if (accion === 'abrir_asignar_cliente') abrirModalCliente()
    else if (accion === 'abrir_cobro_cc') void abrirModalCobroCC()
    else if (accion === 'cliente_anterior') modalClienteRef?.moverSeleccion(-1)
    else if (accion === 'cliente_siguiente') modalClienteRef?.moverSeleccion(1)
    else if (accion === 'abrir_cobro') void abrirModalCobro()
    else if (accion === 'cancelar_ticket') void iniciarCancelacionTicket()
    else if (accion === 'alternar_factura') void alternarFacturaTicket()
    else if (accion === 'elegir_efectivo') modalCobroRef?.elegirEfectivo()
    else if (accion === 'elegir_transferencia') modalCobroRef?.elegirTransferencia()
    else if (accion === 'elegir_qr') modalCobroRef?.elegirQr()
    else if (accion === 'elegir_tarjeta') modalCobroRef?.elegirTarjeta()
    else if (accion === 'elegir_fiado') modalCobroRef?.elegirFiado()
    else if (
      accion === 'billete_1000' ||
      accion === 'billete_2000' ||
      accion === 'billete_10000' ||
      accion === 'billete_20000' ||
      accion === 'justo'
    ) {
      modalCobroRef?.aplicarBillete(accion)
    } else if (accion === 'confirmar_imprimir') void modalCobroRef?.confirmar(true)
    else if (accion === 'reimprimir_ultimo') void impresora.reimprimirUltimo()
    else if (accion === 'abrir_retiro') abrirModalCaja('retiro')
    else if (accion === 'abrir_ingreso') abrirModalCaja('ingreso')
    else if (accion === 'abrir_pago_proveedor') abrirModalCaja('pago_proveedor')
    else if (accion === 'abrir_declaracion') abrirModalCaja('declaracion')
    else if (accion === 'abrir_cierre_x') abrirModalCaja('cierre_x')
    else if (accion === 'abrir_cierre_z') abrirModalCaja('cierre_z')
    else if (accion === 'avisar_ticket_en_curso') avisarTicketEnCurso()
    else if (accion === 'abrir_reimprimir_cierre') abrirModalCaja('reimprimir_cierre')
    else if (accion === 'abrir_recargo') abrirModalAjuste('RECARGO')
    else if (accion === 'abrir_descuento') abrirModalAjuste('DESCUENTO')
    else if (accion === 'abrir_cajon') abrirModalCajon()
    else if (accion === 'abrir_consultar_ventas') abrirModalConsultarVentas()
    else if (accion === 'abrir_etiquetas') abrirModalEtiquetas()
    else if (accion === 'abrir_informe_ventas') abrirModalInforme()
    else if (accion === 'descartar_etiqueta') void modalEtiquetasRef?.descartarEnFoco()
    else if (accion === 'proveedor_anterior' || accion === 'cierre_anterior') modalCajaRef?.moverSeleccion?.(-1)
    else if (accion === 'proveedor_siguiente' || accion === 'cierre_siguiente') modalCajaRef?.moverSeleccion?.(1)
    else if (accion === 'no_disponible') {
      if (cobroAbierto) modalCobroRef?.mostrarAviso(TXT_NO_DISPONIBLE)
      else avisoCaja = TXT_NO_DISPONIBLE
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
    <IndicadorModo {modo} />
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/clientes"
      tabindex="-1"
    >
      Clientes
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/productos"
      tabindex="-1"
    >
      Productos
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/compras"
      tabindex="-1"
    >
      Compras
    </a>
    <a
      class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50"
      href="#/configuracion"
      tabindex="-1"
    >
      Configuración
    </a>
  </div>
  <div class="flex items-center gap-4">
    <IndicadorFacturacion />
    {#if turno.estado.carga === 'abierto' && espera.estado.cantidad > 0}
      <button
        type="button"
        class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm font-semibold text-amber-900 hover:bg-amber-100"
        tabindex="-1"
        data-testid="indicador-espera"
        onclick={abrirEspera}
      >
        En espera: {espera.estado.cantidad} ({teclaEspera})
      </button>
    {/if}
    <IndicadorConexion estado={conexion.estado} />
  </div>
</header>

<section class="mx-auto mt-6 px-4 pb-10 {turno.estado.carga === 'abierto' ? 'max-w-7xl' : 'max-w-4xl'}">
  <h1 class="text-center text-3xl font-bold">Caja</h1>

  {#if teclado.estado.carga === 'error'}
    <div class="mt-4 flex items-center justify-between gap-3 rounded-lg bg-red-50 px-4 py-3 text-red-800" role="alert">
      <span class="text-lg font-medium">{teclado.estado.error}</span>
      <button type="button" class="rounded-lg px-3 py-2 underline" tabindex="-1" onclick={() => void teclado.cargar()}>Reintentar</button>
    </div>
  {/if}

  <AvisoImpresora avisos={impresora.estado.avisos} onCerrar={(objeto) => impresora.cerrarAviso(objeto)} />
  <AvisoTope resumen={resumenTope} turnoId={turno.estado.turno?.id ?? null} />

  {#if impresora.estado.mensaje}
    <div
      class="mt-4 rounded-lg px-4 py-3 text-lg font-medium {impresora.estado.mensaje.error
        ? 'bg-red-50 text-red-800'
        : 'bg-sky-50 text-sky-900'}"
      role="status"
      data-testid="mensaje-reimpresion"
    >{impresora.estado.mensaje.texto}</div>
  {/if}

  {#if avisoActivo}
    <div class="mt-4" role="alert" data-testid="aviso-caja">
      <button
        type="button"
        class="w-full rounded-lg bg-amber-50 px-4 py-3 text-lg font-medium text-amber-800"
        tabindex="-1"
        onclick={cerrarAvisoActivo}
      >
        {avisoActivo} <span class="text-base font-normal text-amber-700">Cerrar (Esc)</span>
      </button>
    </div>
  {/if}

  <!-- Con un modal abierto, los avisos del QR quedan por encima. -->
  <div class={modalAbierto ? 'fixed inset-x-0 top-0 z-40 mx-auto max-h-[40vh] max-w-3xl overflow-y-auto px-4' : ''}>
    {#each cobroQR.estado.pagados as p (p.ventaId)}
      <p class="mt-4 rounded-xl border-2 border-amber-500 bg-amber-100 px-5 py-3 text-lg font-bold text-amber-950" role="alert" data-testid="aviso-qr-pagado">
        {p.mensaje} (ticket #{p.numeroTicket})
      </p>
    {/each}
    {#each cobroQR.estado.sinVenta as p (p.intentoId)}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-sin-venta">
        <span>{p.mensaje} (ticket #{p.numeroTicket})</span>
        <button type="button" tabindex="-1" class="rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => void entenderPagoQR(p.intentoId)}>
          Entendido
        </button>
      </div>
    {/each}
    {#if noCobradoQR}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-no-cobrado">
        <span>{noCobradoQR}</span>
        <button type="button" tabindex="-1" class="rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => (noCobradoQR = null)}>
          Cerrar
        </button>
      </div>
    {/if}
  </div>

  {#if turno.estado.carga === 'abierto' && turno.estado.turno}
    {@const t = turno.estado.turno}
    {@const venta = ticket.estado.venta}
    {@const items = venta?.items ?? []}

    <dl
      class="mt-4 grid grid-cols-2 gap-x-6 gap-y-2 rounded-xl bg-white px-5 py-3 text-sm shadow sm:grid-cols-4"
      data-testid="resumen-turno"
    >
      <div>
        <dt class="text-slate-500">Fondo fijo</dt>
        <dd class="text-lg font-bold">{formatearPantalla(t.fondoFijoCentavos)}</dd>
      </div>
      <div>
        <dt class="text-slate-500">Apertura</dt>
        <dd class="font-medium">{fechaHora.format(new Date(t.apertura))}</dd>
      </div>
      <div>
        <dt class="text-slate-500">Abrió</dt>
        <dd class="font-medium">{t.usuario.nombre}</dd>
      </div>
      <div>
        <dt class="text-slate-500">Pantalla</dt>
        <dd class="font-medium">{t.dispositivo.nombre}</dd>
      </div>
    </dl>

    {#if ultimaVentaAviso}
      <div
        class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-300 bg-emerald-50 px-5 py-3 text-emerald-950 shadow-sm"
        data-testid="aviso-ultima-venta"
        role="status"
      >
        <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-lg">
          <span class="font-bold">{textoVentaCobrada(ultimaVentaAviso.numeroTicket)}: {formatearPantalla(ultimaVentaAviso.totalCentavos)}</span>
          {#if ultimaVentaAviso.tuvoEfectivo}
            <span class="font-semibold">Vuelto: {formatearPantalla(ultimaVentaAviso.vueltoCentavos)}</span>
          {/if}
          {#if ultimaVentaAviso.imprimir !== null}
            <span class="text-sm text-emerald-800">{ultimaVentaAviso.imprimir ? 'Con impresión' : 'Sin impresión'}</span>
          {/if}
        </div>
        <button
          type="button"
          class="rounded px-2.5 py-1 text-sm font-medium text-emerald-900 hover:bg-emerald-100"
          tabindex="-1"
          onclick={() => (ultimaVentaAviso = null)}
        >
          Cerrar
        </button>
      </div>
    {/if}

    <div class="mt-4 grid grid-cols-1 items-start gap-6 md:grid-cols-[minmax(0,1fr)_24rem]">
      <div class="min-w-0">
        {#if busquedaAbierta}
          <PanelBusqueda
            bind:this={panelBusqueda}
            estado={buscador.estado}
            onEscribir={(texto) => buscador.escribir(texto)}
            onElegir={(i) => void elegirResultadoPorIndice(i)}
          />
        {/if}

        <div class="{busquedaAbierta ? 'mt-4' : ''} rounded-xl bg-white p-4 shadow">
          <label class="block text-sm font-medium text-slate-700" for="campo-codigo">Código</label>
          <div class="mt-1 flex items-center gap-3">
            {#if ticket.estado.multiplicador > 1}
              <span class="rounded-lg bg-slate-900 px-3 py-2 text-xl font-bold text-white" data-testid="multiplicador-activo">
                {ticket.estado.multiplicador}×
              </span>
            {/if}
            <input
              id="campo-codigo"
              bind:this={campoCodigo}
              value={entradaCodigo}
              onkeydown={alTeclearCodigo}
              oninput={alEditarCodigo}
              class="w-full rounded-lg border border-slate-400 px-4 py-3 text-2xl tracking-wide"
              type="text"
              inputmode="decimal"
              autocomplete="off"
              spellcheck="false"
              placeholder="Escaneá o ingresá un código (ej: 3*779..., 02 o 101)"
            />
            <button
              type="button"
              class="min-h-11 shrink-0 rounded-lg bg-slate-900 px-4 py-2 text-base font-semibold text-white disabled:opacity-40"
              data-testid="boton-buscar-nombre"
              tabindex="-1"
              disabled={modalAbierto || operandoEspera || busquedaAbierta}
              onclick={abrirBusquedaPorNombre}
            >
              Buscar por nombre
            </button>
          </div>

          {#if ticket.estado.codigoInexistente}
            <div class="mt-3 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900">
              <p class="text-lg font-medium">
                Ese código no existe.
                <span class="font-mono text-base font-normal">({ticket.estado.codigoInexistente})</span>
              </p>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="rounded-lg bg-slate-900 px-4 py-2 text-base font-semibold text-white"
                  tabindex="-1"
                  onclick={abrirModalRapido}
                >
                  Crear producto ahora
                </button>
                <button
                  type="button"
                  class="rounded-lg px-3 py-2 text-sm text-amber-800 underline"
                  tabindex="-1"
                  onclick={limpiarTodoEntrada}
                >
                  Descartar (Esc)
                </button>
              </div>
            </div>
          {/if}

          {#if ticket.estado.error && !modalAbierto}
            <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">
              {ticket.estado.error}
            </p>
          {/if}
        </div>

        {#if venta?.cliente}
          {@const cli = venta.cliente}
          <div class="mt-4 rounded-xl border border-slate-300 bg-white px-4 py-3 shadow" data-testid="cliente-ticket">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <span class="text-sm font-medium text-slate-500">Cliente:</span>
                <span class="ml-1 text-lg font-bold text-slate-900">{cli.nombre}</span>
              </div>
              <button
                type="button"
                class="rounded border border-slate-300 px-2.5 py-1 text-sm font-medium text-slate-700 hover:bg-slate-50"
                tabindex="-1"
                onclick={abrirModalCliente}
              >
                Cambiar ({teclaCliente})
              </button>
            </div>
            {#if cli.saldoCentavos > 0}
              <div
                class="mt-2 rounded-lg border px-3 py-2 text-base font-semibold {cli.estadoDeuda === 'limite_superado'
                  ? 'border-red-400 bg-red-50 text-red-900'
                  : 'border-amber-400 bg-amber-50 text-amber-900'}"
                data-testid="aviso-deuda-cliente"
                data-estado-deuda={cli.estadoDeuda}
              >
                {#if cli.estadoDeuda === 'limite_superado'}
                  Límite de fiado superado · Deuda actual: {formatearPantalla(cli.saldoCentavos)}
                  {#if cli.limiteCentavos > 0}
                    (límite {formatearPantalla(cli.limiteCentavos)})
                  {/if}
                {:else}
                  Deuda en cuenta corriente: {formatearPantalla(cli.saldoCentavos)}
                  {#if cli.limiteCentavos > 0}
                    (límite {formatearPantalla(cli.limiteCentavos)})
                  {/if}
                {/if}
              </div>
            {/if}
          </div>
        {/if}

        <div class="mt-4 rounded-xl bg-slate-900 px-5 py-4 text-white shadow" data-testid="item-destacado">
          {#if itemDestacado}
            <div class="flex items-baseline justify-between gap-4">
              <div class="min-w-0">
                <p class="truncate text-2xl font-bold">{itemDestacado.descripcion}</p>
                <p class="mt-0.5 text-base text-slate-300">
                  {#if itemDestacado.tipo === 'PESABLE'}
                    {formatearKg(itemDestacado.cantidadMilesimas)} · {formatearPantalla(itemDestacado.precioUnitarioCentavos)}/kg
                  {:else}
                    x{formatearCantidadEntera(itemDestacado.cantidadMilesimas)} · {formatearPantalla(itemDestacado.precioUnitarioCentavos)}
                  {/if}
                </p>
              </div>
              <p class="shrink-0 text-3xl font-extrabold">{formatearPantalla(itemDestacado.importeCentavos)}</p>
            </div>
          {:else}
            <p class="text-lg text-slate-300">Ticket vacío. Escaneá o escribí un código para empezar.</p>
          {/if}
        </div>

        <div class="mt-4 overflow-hidden rounded-xl bg-white shadow">
          <table class="w-full border-collapse text-lg" data-testid="ticket-lista">
            <thead>
              <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
                <th class="px-4 py-2">Artículo</th>
                <th class="px-4 py-2 text-right">Cant.</th>
                <th class="px-4 py-2 text-right">Precio</th>
                <th class="px-4 py-2 text-right">Subtotal</th>
              </tr>
            </thead>
            <tbody>
              {#if items.length === 0}
                <tr>
                  <td colspan="4" class="px-4 py-6 text-center text-slate-500">Todavía no hay ítems en este ticket.</td>
                </tr>
              {:else}
                {#each items as it (it.id)}
                  {@const seleccionado = it.id === ticket.estado.itemSeleccionadoId}
                  {@const pesable = it.tipo === 'PESABLE'}
                  <tr
                    data-testid="ticket-item"
                    data-tipo={it.tipo}
                    data-seleccionado={seleccionado ? 'true' : 'false'}
                    class="cursor-pointer border-b {seleccionado ? 'bg-amber-100 font-semibold' : 'hover:bg-slate-50'}"
                    onclick={() => {
                      ticket.seleccionarItem(it.id)
                      enfocarCampo()
                    }}
                  >
                    <td class="px-4 py-2.5 {pesable ? 'max-w-0 text-3xl font-semibold' : ''}">
                      <span class={pesable ? 'line-clamp-2 break-words' : ''}>{it.descripcion}</span>
                      {#if it.unidadesPorPack > 1}
                        <span class="ml-1 text-sm font-normal text-slate-500">(pack ×{it.unidadesPorPack})</span>
                      {/if}
                      {#if it.tipo === 'AJUSTE'}
                        <span class="ml-1.5 rounded bg-slate-200 px-1.5 py-0.5 text-xs font-semibold text-slate-700">AJUSTE</span>
                      {:else if it.tipo === 'SENA'}
                        <span class="ml-1.5 rounded bg-sky-100 px-1.5 py-0.5 text-xs font-semibold text-sky-800">SEÑA</span>
                      {:else if it.tipo === 'ENVASE'}
                        <span class="ml-1.5 rounded bg-emerald-100 px-1.5 py-0.5 text-xs font-semibold text-emerald-800">ENVASE</span>
                      {/if}
                    </td>
                    <td class="px-4 py-2.5 text-right {pesable ? 'whitespace-nowrap text-3xl font-semibold' : ''}">
                      {#if it.tipo === 'PESABLE'}
                        {formatearKg(it.cantidadMilesimas)}
                      {:else}
                        x{formatearCantidadEntera(it.cantidadMilesimas)}
                      {/if}
                    </td>
                    <td class="px-4 py-2.5 text-right text-slate-600">
                      {#if it.tipo === 'PESABLE'}
                        {formatearPantalla(it.precioUnitarioCentavos)}/kg
                      {:else}
                        {formatearPantalla(it.precioUnitarioCentavos)}
                      {/if}
                    </td>
                    <td class="px-4 py-2.5 text-right font-bold {pesable ? 'whitespace-nowrap text-2xl' : ''}">{formatearPantalla(it.importeCentavos)}</td>
                  </tr>
                {/each}
              {/if}
            </tbody>
          </table>

          <div class="flex flex-wrap items-center justify-between gap-4 border-t bg-slate-50 px-5 py-4">
            <p class="text-lg font-medium text-slate-700">
              Unidades: <span class="font-bold text-slate-900" data-testid="contador-unidades">{venta?.unidades ?? 0}</span>
            </p>
            <p class="text-2xl font-bold text-slate-900">
              Total: <span class="text-3xl font-extrabold" data-testid="ticket-total">{formatearPantalla(venta?.totalFinalCentavos ?? 0)}</span>
            </p>
            {#if venta && (venta.pagosParciales ?? []).some((p) => p.pasadoManual !== true) && (venta.restanteCentavos ?? 0) > 0}
              <p class="w-full text-right text-lg font-semibold text-emerald-800">
                Falta cobrar: <span class="text-2xl font-extrabold" data-testid="ticket-restante">{formatearPantalla(venta.restanteCentavos ?? 0)}</span>
              </p>
            {/if}
          </div>
        </div>

        <div class="mt-3 flex items-center gap-3">
          <button
            type="button"
            data-testid="boton-factura"
            tabindex="-1"
            aria-pressed={venta?.facturarManual === true}
            class="min-h-11 rounded-xl border px-4 py-2 text-lg font-semibold disabled:opacity-50 {venta?.facturarManual === true
              ? 'border-violet-700 bg-violet-700 text-white hover:bg-violet-800'
              : 'border-slate-300 bg-white text-slate-800 hover:bg-slate-50'}"
            disabled={venta === null || ticket.estado.enviando}
            onclick={() => void alternarFacturaTicket()}
          >
            Ticket / Factura (C)
          </button>
          {#if venta?.facturarManual === true}
            <span
              class="rounded-lg bg-violet-100 px-3 py-1.5 text-lg font-bold text-violet-900"
              data-testid="ticket-factura-marca"
            >
              Factura
            </span>
          {/if}
        </div>

        <button
          type="button"
          data-testid="boton-cobrar"
          tabindex="-1"
          class="mt-3 w-full rounded-xl bg-emerald-700 px-5 py-4 text-2xl font-bold text-white hover:bg-emerald-800 disabled:opacity-50"
          disabled={!puedeAbrirCobro(venta) || ticket.estado.enviando}
          onclick={() => void abrirModalCobro()}
        >
          Cobrar (Espacio)
        </button>

        <div class="mt-3 flex flex-wrap items-center gap-2">
          <button
            type="button"
            data-testid="btn-rapido-sena"
            tabindex="-1"
            class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={() => abrirModalSenaEnvase('agregar_sena')}
          >
            + Seña
          </button>
          <button
            type="button"
            data-testid="btn-rapido-envase"
            tabindex="-1"
            class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={() => abrirModalSenaEnvase('agregar_envase')}
          >
            + Envase
          </button>
          <button
            type="button"
            data-testid="btn-devolver-sena-envase"
            tabindex="-1"
            class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm font-semibold text-amber-900 hover:bg-amber-100 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={() => abrirModalSenaEnvase('devolver')}
          >
            Devolver seña/envase
          </button>
        </div>

        <!-- Corrección C2 de PC-3 (ADR 0028): entradas táctiles a W (sin cliente previo), Alt+W y Alt+T. -->
        <div class="mt-3 flex flex-wrap items-center gap-2">
          {#if fiadoHabilitado && !venta?.cliente}
            <button
              type="button"
              data-testid="boton-asignar-cliente"
              tabindex="-1"
              class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
              disabled={ticket.estado.enviando}
              onclick={abrirModalCliente}
            >
              Asignar cliente ({teclaCliente})
            </button>
          {/if}
          {#if fiadoHabilitado}
            <button
              type="button"
              data-testid="boton-cobro-cc"
              tabindex="-1"
              class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
              disabled={ticket.estado.enviando}
              onclick={() => void abrirModalCobroCC()}
            >
              Cobro de cuenta ({teclaCobroCC})
            </button>
          {/if}
          <button
            type="button"
            data-testid="boton-consultar-ventas"
            tabindex="-1"
            class="min-h-11 rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={abrirModalConsultarVentas}
          >
            Consultar ventas ({teclaConsultarVentas})
          </button>
        </div>

        <p class="mt-3 text-center text-sm text-slate-500">
          ↑ ↓ seleccionar línea · Supr borrar unidad · N* multiplicar · E recargo · D descuento · Espacio cobrar · C factura · F11 cancelar · Alt+T ventas · G cajón · Esc limpiar
        </p>
      </div>

      <div class="min-w-0 space-y-4">
        <PanelGenericos
          datos={panel.estado.panel}
          mapa={teclado.estado.mapa}
          cargando={panel.estado.cargando}
          error={panel.estado.error}
          pestanaActiva={panel.estado.pestanaActiva}
          enviando={ticket.estado.enviando}
          onSeleccionarPestana={(idx) => {
            panel.seleccionarPestana(idx)
            enfocarCampo()
          }}
          onElegirProducto={alElegirProductoPanel}
          onReintentar={() => void panel.cargar()}
        />
        {#if tieneCobrosMonitoreados}
          <PanelCobrosRecibidos
            cobros={cobrosRecibidos.estado.cobros}
            cuentas={cobrosRecibidos.estado.cuentas}
            resaltados={cobrosRecibidos.estado.resaltados}
            cargando={cobrosRecibidos.estado.cargando}
            actualizando={cobrosRecibidos.estado.actualizando}
            error={cobrosRecibidos.estado.error}
            onActualizar={() => void cobrosRecibidos.actualizar()}
            onDespuesDeAccion={enfocarCampo}
          />
        {/if}
      </div>
    </div>
  {:else if turno.estado.carga === 'sin_turno'}
    <div class="mt-10 text-center">
      <p class="text-2xl">Sin turno abierto</p>
      <button
        type="button"
        class="mt-6 rounded-lg bg-slate-900 px-6 py-4 text-xl font-semibold text-white"
        tabindex="-1"
        onclick={abrirModalFondo}
      >
        Abrir turno (F)
      </button>
    </div>
    {#if tieneCobrosMonitoreados}
      <div class="mx-auto mt-8 max-w-md text-left">
        <PanelCobrosRecibidos
          cobros={cobrosRecibidos.estado.cobros}
          cuentas={cobrosRecibidos.estado.cuentas}
          resaltados={cobrosRecibidos.estado.resaltados}
          cargando={cobrosRecibidos.estado.cargando}
          actualizando={cobrosRecibidos.estado.actualizando}
          error={cobrosRecibidos.estado.error}
          onActualizar={() => void cobrosRecibidos.actualizar()}
        />
      </div>
    {/if}
  {:else if turno.estado.carga === 'error'}
    <div class="mt-10 text-center">
      <p class="text-xl text-red-700">No se pudo saber si la caja está abierta.</p>
      <button type="button" class="mt-4 rounded-lg px-4 py-3 text-lg underline" tabindex="-1" onclick={() => void turno.cargar()}>
        Reintentar (Enter)
      </button>
    </div>
  {:else}
    <p class="mt-10 text-center text-lg text-slate-600">Cargando…</p>
  {/if}

  {#if teclaAyuda}
    <p class="mt-6 text-center text-base font-medium text-slate-700" data-testid="pie-caja">{teclaAyuda} Ayuda</p>
  {/if}

  <nav class="mt-10 flex justify-center gap-6 text-slate-600">
    <a class="underline" href="#/prueba-ram" tabindex="-1">Prueba de memoria</a>
    <a class="underline" href="#/prueba-teclas" tabindex="-1">Prueba de teclas</a>
  </nav>
</section>

{#if modalFondoAbierto}
  <ModalFondoFijo
    bind:texto={textoFondo}
    error={errorFondo}
    enviando={turno.estado.enviando}
    onConfirmar={() => void confirmarFondo()}
    onCancelar={cerrarModalFondo}
    onEditar={() => (errorFondo = null)}
  />
{/if}

{#if genericoPendiente !== null}
  <ModalGenericoImporte
    codigo={genericoPendiente}
    nombre={genericoNombre}
    multiplicador={ticket.estado.multiplicador}
    bind:texto={genericoTexto}
    error={genericoError}
    enviando={ticket.estado.enviando}
    onConfirmar={() => void confirmarGenerico()}
    onCancelar={cerrarModalGenerico}
    onEditar={() => (genericoError = null)}
  />
{/if}

{#if pesablePendiente !== null}
  <ModalPesable
    bind:this={modalPesableRef}
    producto={pesablePendiente}
    error={pesableError}
    enviando={ticket.estado.enviando}
    onConfirmar={(pedido) => void confirmarPesable(pedido)}
    onCancelar={cerrarModalPesable}
    onEditar={() => (pesableError = null)}
  />
{/if}

{#if modalRapidoAbierto}
  <ModalProductoRapido
    bind:this={modalRapidoRef}
    bind:codigo={rapidoCodigo}
    bind:nombre={rapidoNombre}
    bind:precioTexto={rapidoPrecio}
    bind:categoriaId={rapidoCategoriaId}
    bind:marca={rapidoMarca}
    bind:costoTexto={rapidoCosto}
    multiplicador={ticket.estado.multiplicador}
    categorias={categorias}
    cargandoCategorias={cargandoCategorias}
    error={rapidoError}
    enviando={ticket.estado.enviando}
    onConfirmar={() => void confirmarProductoRapido()}
    onCancelar={cerrarModalRapido}
    onEditar={() => (rapidoError = null)}
  />
{/if}

{#if consultorAbierto}
  <ModalConsultor
    bind:codigo={consultorCodigo}
    producto={consultorProducto}
    error={consultorError}
    cargando={consultorCargando}
    respuesta={consultorRespuesta}
    onConsultar={() => void consultarPrecio(consultorCodigo, 'teclado')}
    onCerrar={cerrarConsultor}
  />
{/if}

{#if esperaAbierta}
  <ModalEspera
    tickets={espera.estado.tickets}
    seleccion={espera.estado.seleccion}
    cargando={espera.estado.cargando}
    enviando={espera.estado.enviando || operandoEspera}
    error={espera.estado.error}
    onSeleccionar={(i) => espera.seleccionar(i)}
    onRetomar={(id) => void retomarTicket(id)}
    onConfirmar={() => void retomarTicket()}
    onCerrar={cerrarEspera}
  />
{/if}

{#if clienteAbierto}
  <ModalAsignarCliente
    bind:this={modalClienteRef}
    clienteActualId={ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    enviando={ticket.estado.enviando}
    error={clienteError}
    onAsignar={(id) => void asignarClienteATicket(id)}
    onCerrar={cerrarModalCliente}
  />
{/if}

{#if cobroCCAbierto}
  <ModalCobroCC
    bind:this={modalCobroCCRef}
    cuentas={cuentasCobro}
    clientePreseleccionadoId={ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    onCobrado={async (res) => {
      await ticket.refrescarSiCliente(res.cliente.id)
      const aviso = avisoCobroCCAnotado(res.pago.medio)
      if (aviso !== null) avisoCaja = aviso
    }}
    onEnviandoChange={(v) => (operandoCobroCC = v)}
    onCerrar={cerrarModalCobroCC}
  />
{/if}

{#if cobroAbierto && ticket.estado.venta}
  <ModalCobro
    bind:this={modalCobroRef}
    totalFinalCentavos={ticket.estado.venta.totalFinalCentavos}
    pagosParciales={ticket.estado.venta.pagosParciales ?? []}
    cliente={ticket.estado.venta.cliente ?? null}
    fiadoEnabled={fiadoHabilitado}
    cuentas={cuentasCobro}
    facturar={ticket.estado.venta.facturarManual === true}
    cuitsFacturables={ticket.estado.cuitsFactura}
    {impresionModo}
    {impresionDefault}
    enviando={ticket.estado.enviando || operandoQR}
    errorExterno={ticket.estado.error}
    codigoErrorExterno={codigoErrorCobro}
    teclas={teclasCobro}
    onPasoChange={(p) => (cobroPaso = p)}
    onCampoTextoChange={(v) => (cobroEnCampoTexto = v)}
    onConfirmarCobro={alConfirmarCobro}
    onCancelar={cerrarModalCobro}
    onLimpiarError={() => ticket.limpiarEntrada()}
    {qrIntegrado}
    {pointIntegrado}
    {manualQR}
    {manualTransferencia}
    {manualPoint}
    cargarAptitud={cargarAptitud}
    onPedirQR={pedirQR}
    onPedirTransferencia={pedirTransferencia}
    onPedirPoint={pedirPoint}
  />
{/if}

{#if esperaQR && esperaQR.medio === 'TRANSFERENCIA' && botonesDe(esperaQR).length > 0}
  <EsperaTransferencia
    cobro={esperaQR}
    restoCentavos={restoTrasTramo(esperaQR)}
    cuenta={cuentasCobro.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    enviando={operandoQR}
    error={errorQR}
    onAccion={(b) => void accionQR(b)}
    onConfirmar={(id) => void confirmarTransferencia(id)}
  />
{:else if esperaQR && esperaQR.medio === 'POINT' && botonesDe(esperaQR).length > 0}
  <EsperaPoint
    cobro={esperaQR}
    restoCentavos={restoTrasTramo(esperaQR)}
    cuenta={cuentasCobro.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    enviando={operandoQR}
    error={errorQR}
    onAccion={(b) => void accionQR(b)}
  />
{:else if esperaQR && botonesDe(esperaQR).length > 0}
  <EsperaQR cobro={esperaQR} restoCentavos={restoTrasTramo(esperaQR)} enviando={operandoQR} error={errorQR} onAccion={(b) => void accionQR(b)} />
{/if}

{#if cancelarAbierto}
  <ModalCancelarTicket
    bind:this={modalCancelarRef}
    enviando={ticket.estado.enviando}
    errorExterno={ticket.estado.error}
    onConfirmar={confirmarCancelacion}
    onCancelar={cerrarModalCancelar}
    onLimpiarError={() => ticket.limpiarEntrada()}
  />
{/if}

{#if ayudaAbierta}
  <ModalAyuda
    {filas}
    {fijas}
    eliminadas={teclado.estado.config?.eliminadas ?? []}
    bloqueadas={teclado.estado.config?.bloqueadas ?? []}
    reservadas={teclado.estado.config?.reservadas ?? []}
    teclaCerrar={teclaAyuda ?? 'H'}
  />
{/if}

{#if modalCaja === 'retiro' || modalCaja === 'ingreso'}
  {#key modalCaja}
    <ModalMovimientoCaja
      bind:this={modalCajaRef}
      tipo={modalCaja === 'retiro' ? 'RETIRO' : 'INGRESO'}
      onHecho={() => (modalCaja = null)}
      onEnviandoChange={(v) => (operandoCaja = v)}
      onCerrar={cerrarModalCaja}
    />
  {/key}
{:else if modalCaja === 'pago_proveedor'}
  <ModalPagoProveedor
    bind:this={modalCajaRef}
    onHecho={() => (modalCaja = null)}
    onEnviandoChange={(v) => (operandoCaja = v)}
    onCerrar={cerrarModalCaja}
  />
{:else if modalCaja === 'declaracion' || modalCaja === 'cierre_z'}
  {#key modalCaja}
    <ModalDeclaracion
      bind:this={modalCajaRef}
      modo={modalCaja}
      onCerrado={alCerrarZ}
      onEnviandoChange={(v) => (operandoCaja = v)}
      onCerrar={cerrarModalCaja}
    />
  {/key}
{:else if modalCaja === 'cierre_x'}
  <ModalCierreX bind:this={modalCajaRef} onImpreso={() => (modalCaja = null)} onEnviandoChange={(v) => (operandoCaja = v)} onCerrar={cerrarModalCaja} />
{:else if modalCaja === 'reimprimir_cierre'}
  <ModalReimprimirCierre
    bind:this={modalCajaRef}
    onReimpreso={() => (modalCaja = null)}
    onEnviandoChange={(v) => (operandoCaja = v)}
    onCerrar={cerrarModalCaja}
  />
{/if}

{#if modalAjuste !== null}
  {#key modalAjuste}
    <ModalAjuste
      bind:this={modalAjusteRef}
      tipo={modalAjuste}
      itemSeleccionado={itemAjustableSeleccionado}
      enviando={ticket.estado.enviando}
      errorExterno={ticket.estado.error}
      onConfirmar={confirmarAjuste}
      onCancelar={cerrarModalAjuste}
      onLimpiarError={() => ticket.limpiarEntrada()}
    />
  {/key}
{/if}

{#if modalAbrirCajonAbierto}
  <ModalAbrirCajon
    bind:this={modalAbrirCajonRef}
    onAbierto={alAbrirCajon}
    onEnviandoChange={(v) => (operandoDevoluciones = v)}
    onCerrar={cerrarModalCajon}
  />
{/if}

{#if modalConsultarVentasAbierto}
  <ModalConsultarVentas
    bind:this={modalConsultarVentasRef}
    teclaReimprimir={teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'reimprimir_ultimo') ?? 'P') : 'P'}
    onEnviandoChange={(v) => (operandoDevoluciones = v)}
    onCerrar={cerrarModalConsultarVentas}
  />
{/if}

{#if modalSenaEnvase !== null}
  {#key modalSenaEnvase}
    <ModalSenaEnvase
      bind:this={modalSenaEnvaseRef}
      modo={modalSenaEnvase}
      enviandoExterno={ticket.estado.enviando}
      errorExterno={ticket.estado.error}
      onAgregar={confirmarAgregarSenaEnvase}
      onDevuelto={alDevolverSenaEnvase}
      onEnviandoChange={(v) => (operandoDevoluciones = v)}
      onCancelar={cerrarModalSenaEnvase}
      onLimpiarError={() => ticket.limpiarEntrada()}
    />
  {/key}
{/if}

{#if modalInformeAbierto}
  <ModalInformeVentas bind:this={modalInformeRef} onCerrar={cerrarModalInforme} />
{/if}

{#if modalEtiquetasAbierto}
  <ModalEtiquetas bind:this={modalEtiquetasRef} onCerrar={cerrarModalEtiquetas} />
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
