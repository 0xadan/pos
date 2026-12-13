<script lang="ts">
  // Vista de caja (T-PC1-09 apertura de turno; T-PC1-10 ticket en curso,
  // escaneo, multiplicador N*, genéricos 01–09, alta rápida CP-02, ↑/↓ y Supr;
  // T-PC1-11 modos de teclado, mapa de atajos, ayuda H y lector por velocidad;
  // T-PC1-13 resultados de la búsqueda A/M/B y consultor de precios V;
  // T-PC1-17 P reimprime el último ticket y aviso de la impresora que no bloquea;
  // T-PC1-18 R, Alt+I, Y, F2, X, Z y F6: movimientos y cierres de caja).
  // T-DIS-01: el estado y las operaciones viven en stores/ (cobroCaja, entradaCaja, modalesCaja,
  // operacionesCaja); acá quedan las instancias, los $effect, el foco, los oyentes y las refs.
  import { onMount } from 'svelte'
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
  import ModalCobro from '../components/ModalCobro.svelte'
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
  import ModalSenaEnvase from '../components/ModalSenaEnvase.svelte'
  import PanelBusqueda from '../components/PanelBusqueda.svelte'
  import PanelCobrosRecibidos from '../components/PanelCobrosRecibidos.svelte'
  import PanelGenericos from '../components/PanelGenericos.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { type FilaBusqueda, type TipoBusqueda } from '../lib/busqueda'
  import { crearClienteClientesApi, type ImpresionDefault, type ImpresionModo } from '../lib/clientesApi'
  import { crearClienteAptitud } from '../lib/aptitudApi'
  import { botonesDe, textoVentaCobrada } from '../lib/cobroQR'
  import { cobroQR } from '../stores/cobroQR.svelte'
  import { crearCobroCaja, type CobroCaja } from '../stores/cobroCaja.svelte'
  import { crearEntradaCaja, type EntradaCaja } from '../stores/entradaCaja.svelte'
  import { crearModalesCaja, type ModalesCaja } from '../stores/modalesCaja.svelte'
  import { crearOperacionesCaja, type OperacionesCaja } from '../stores/operacionesCaja.svelte'
  import { crearColaSerial } from '../lib/colaSerial'
  import { formatearCantidadEntera, formatearKg, formatearPantalla } from '../lib/dinero'
  import { puedeAbrirCobro } from '../lib/ticket'
  import { busqueda as buscador } from '../stores/busqueda.svelte'
  import { cobrosRecibidos } from '../stores/cobrosRecibidos.svelte'
  import { avisos, conexion } from '../stores/conexion.svelte'
  import { espera } from '../stores/espera.svelte'
  import { impresora } from '../stores/impresora.svelte'
  import { panel } from '../stores/panel.svelte'
  import { api, sesion } from '../stores/sesion.svelte'
  import { ticket } from '../stores/ticket.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { turno } from '../stores/turno.svelte'
  import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'
  import { accionCaja, pestanaDeAccion } from '../teclado/caja'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { esDeRafaga, instalarLector } from '../teclado/lectorDom'
  import { accionPara, filasAyuda, filasFijas, idDeEvento, teclaDe } from '../teclado/mapa'
  import { type DestinoLectura, destinoLectura, modoDe } from '../teclado/modos'
  import { crearDespachoCaja } from '../teclado/despachoCaja'
  import { decidirLectura, TXT_ESPERA } from '../lib/lecturaCaja'
  import { modalActivo } from '../lib/modalesCaja'

  const TXT_NO_DISPONIBLE = 'Todavía no está disponible.'
  // Cola de lecturas llena o alta rápida confirmándose (hallazgo 11).
  const TIPO_BUSQUEDA: Readonly<Record<string, TipoBusqueda>> = {
    buscar_articulo: 'articulo',
    buscar_nombre: 'nombre',
    buscar_referencia: 'referencia',
  }

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  // Estado del ticket en curso (T-PC1-10): el campo Código y sus refs viven acá (bind:this).
  let campoCodigo: HTMLInputElement | undefined = $state()
  let modalPesableRef: { confirmar(): void } | undefined = $state()

  // Modos de teclado (T-PC1-11). La búsqueda vive en stores/busqueda.svelte.ts (T-PC1-13).
  const busquedaAbierta = $derived(buscador.estado.tipo !== null)
  let panelBusqueda: { enfocar(): void } | undefined = $state()
  const esperaAbierta = $derived(espera.estado.abierto)

  // Clientes y cuenta corriente (T-PC1-15: W asignar cliente, Alt+W cobro CC).
  const clientesApi = crearClienteClientesApi(api)
  let fiadoHabilitado = $state(true)
  let impresionModo = $state<ImpresionModo>('preguntar')
  let impresionDefault = $state<ImpresionDefault>('no_imprimir')
  let modalClienteRef: { moverSeleccion(delta: -1 | 1): void; confirmar(): Promise<void> } | undefined = $state()
  let modalCobroCCRef: { confirmar(): Promise<void> } | undefined = $state()

  // Cobro en efectivo/fiado/manuales (Espacio) y cancelación F11 (T-PC1-16, T-PC1-23).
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
  let modalCancelarRef: { confirmar(): Promise<void> } | undefined = $state()

  // Movimientos y cierres de caja (T-PC1-18), ajustes, cajón, ventas, señas/envases (T-PC1-19) y etiquetas (T-PC1-20).
  let modalCajaRef: { confirmar(): Promise<void>; moverSeleccion?(delta: -1 | 1): void } | undefined = $state()
  let modalAjusteRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalAbrirCajonRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalInformeRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalConsultarVentasRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalSenaEnvaseRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalEtiquetasRef:
    | { agregarCodigo(c: string): Promise<void>; confirmar(): Promise<void>; descartarEnFoco(): Promise<void>; campoVacio(): boolean }
    | undefined = $state()
  let modalRapidoRef: { consultarEAN(codigo: string): Promise<void> } | undefined = $state()

  const audio = crearAudioWeb()

  // Los stores se crean en este orden; se leen entre sí de forma perezosa (callbacks).
  const modales: ModalesCaja = crearModalesCaja({
    audio,
    enfocarCampo: () => enfocarCampo(),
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
    fijarVentaAviso: (a) => (modales.ultimaVentaAviso = a),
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
  })

  const modo = $derived(modoDe({ modal: modales.tipo, busqueda: busquedaAbierta }))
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
      ops.operandoEspera ||
      modales.operandoCobroCC ||
      cobro.operandoQR ||
      modales.operandoCaja ||
      modales.operandoDevoluciones,
  )
  const avisoActivo = $derived(modales.avisoCaja ?? ticket.estado.aviso)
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
  const colaLecturas = crearColaSerial<string>(async (codigo) => {
    // Si hay otro envío en vuelo (Enter a mano, Supr), la lectura espera su turno.
    while (ticket.estado.enviando) await new Promise((r) => setTimeout(r, 10))
    await ticket.escanear(codigo, 'lector')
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
    cobro.cargarIntegrados()
  }

  onMount(() => {
    void turno.cargar()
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
    const desinstalarLector = instalarLector<DestinoLectura>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      // El destino se fija con el modo en que arrancó la ráfaga: si su primera
      // letra abrió la Búsqueda o cerró la ayuda, la lectura entera va adonde
      // iba (hallazgo 1).
      contexto: () => destinoLectura({ modal: modales.tipo, busqueda: busquedaAbierta, turno: turno.estado.carga }),
      alLeer,
    })
    return () => {
      desinstalarLector()
      cobrosRecibidos.fijarModalCobroAbierto(false)
    }
  })

  // No sonar ni interrumpir con avisos de cobros recibidos mientras hay un cobro abierto (CP-51).
  $effect(() => {
    cobrosRecibidos.fijarModalCobroAbierto(cobro.abierto || esperaQR !== null)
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
      if (!cobro.cuentasCargadas) cobro.cargarCuentasCobro()
      void cobrosRecibidos.cargar()
      cobro.leerCobroQR()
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
    if (ticket.estado.venta === null && !ticket.estado.enviando && (cobro.abierto || modales.cancelarAbierto)) {
      cobro.abierto = false
      cobro.paso = 'selector'
      modales.cancelarAbierto = false
    }
  })

  // Los $effect del cobro se crean acá (stores/cobroCaja), después de los de carga, conexión, foco
  // y espera, para conservar el orden de creación.
  cobro.crearEfectos()

  function enfocarCampo(): void {
    if (turno.estado.carga !== 'abierto' || modales.abierto) return
    if (busquedaAbierta) panelBusqueda?.enfocar()
    else campoCodigo?.focus()
  }

  /** Quita la letra de consultar_precio del principio de una lectura que abrió el consultor. */
  function sinTeclaConsultor(codigo: string): string {
    const tecla = teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'consultar_precio') : null
    if (tecla !== null && tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla) return codigo.slice(1)
    return codigo
  }

  // Destino de cada lectura según el modo en que arrancó (RN-15, CP-37, CP-38).
  function alLeer(codigo: string, d: DestinoLectura): void {
    // La decisión es pura (lib/lecturaCaja); acá se aplican el audio, los avisos y la cola.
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
    } else if (dec.tipo === 'etiquetas') {
      // Etiquetas Alt+E: la lectura agrega el producto a la cola, no al ticket (RN-15).
      void modalEtiquetasRef?.agregarCodigo(dec.codigo)
    } else if (dec.tipo === 'rapido') {
      entrada.rapidoCodigo = dec.codigo
      entrada.rapidoError = null
      void modalRapidoRef?.consultarEAN(dec.codigo)
    } else {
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
    if (modales.abierto || ops.operandoEspera || busquedaAbierta) return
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
      if (entrada.rechazarPesableSinPrecio(f.precioKgCentavos)) return
      cerrarBusqueda()
      entrada.abrirPesable(f)
      return
    }
    if (f.tipo === 'PRECIO_LIBRE') {
      if (f.codigoGenerico === null) {
        audio.error()
        return
      }
      cerrarBusqueda()
      entrada.abrirGenerico(f.codigoGenerico, f.nombre)
      return
    }
    const ok =
      f.codigoExacto && f.codigo !== null
        ? (await ticket.escanear(f.codigo, 'teclado')) === 'agregado'
        : await ticket.agregarProductoPanel(f.productoId)
    if (ok) cerrarBusqueda()
    enfocarCampo()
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

  function cancelarModalActivo(): void {
    switch (modalActivo(modales.estado, 'cancelar')) {
      case 'etiquetas': return modales.cerrarModalEtiquetas()
      case 'informe': return modales.cerrarModalInforme()
      case 'ajuste': return ops.cerrarModalAjuste()
      case 'cajon': return modales.cerrarModalCajon()
      case 'consultarVentas': return modales.cerrarModalConsultarVentas()
      case 'senaEnvase': return ops.cerrarModalSenaEnvase()
      case 'caja': return modales.cerrarModalCaja()
      case 'ayuda': modales.ayudaAbierta = false; return
      case 'consultor': return ops.cerrarConsultor()
      case 'espera': return ops.cerrarEspera()
      case 'cliente': return ops.cerrarModalCliente()
      case 'cobroCC': return ops.cerrarModalCobroCC()
      case 'esperaQR': return void cobro.accionQR(botonesDe(esperaQR!)[0] === 'cancelar' ? 'cancelar' : 'volver')
      case 'cobro': return cobro.cerrarModalCobro()
      case 'cancelar': return ops.cerrarModalCancelar()
      case 'fondo': return ops.cerrarModalFondo()
      case 'generico': return entrada.cerrarModalGenerico()
      case 'pesable': return entrada.cerrarModalPesable()
      case 'rapido': return entrada.cerrarModalRapido()
    }
  }

  async function confirmarModalActivo(): Promise<void> {
    switch (modalActivo(modales.estado, 'confirmar')) {
      case 'etiquetas': return await modalEtiquetasRef?.confirmar()
      case 'informe': return await modalInformeRef?.confirmar()
      case 'ajuste': return await modalAjusteRef?.confirmar()
      case 'cajon': return await modalAbrirCajonRef?.confirmar()
      case 'consultarVentas': return await modalConsultarVentasRef?.confirmar()
      case 'senaEnvase': return await modalSenaEnvaseRef?.confirmar()
      case 'caja': return await modalCajaRef?.confirmar()
      case 'ayuda': modales.ayudaAbierta = false; return
      case 'consultor': return await ops.consultarPrecio(ops.consultorCodigo, 'teclado')
      case 'espera': return await ops.retomarTicket()
      case 'cliente': return await modalClienteRef?.confirmar()
      case 'cobroCC': return await modalCobroCCRef?.confirmar()
      case 'cobro': return await modalCobroRef?.confirmar(false)
      case 'cancelar': return await modalCancelarRef?.confirmar()
      case 'fondo': return await ops.confirmarFondo()
      case 'generico': return await entrada.confirmarGenerico()
      case 'pesable': return modalPesableRef?.confirmar()
      case 'rapido': return await entrada.confirmarProductoRapido()
    }
  }

  function cerrarAvisoActivo(): void {
    modales.avisoCaja = null
    ticket.cerrarAviso()
    enfocarCampo()
  }

  // Tabla acción -> manejador (teclado/despachoCaja); cada acción tiene el suyo.
  const despachar = crearDespachoCaja({
    abrir_modal: () => ops.abrirModalFondo(),
    cancelar: () => cancelarModalActivo(),
    confirmar: () => void confirmarModalActivo(),
    reintentar: () => void turno.cargar(),
    cerrar_aviso: () => cerrarAvisoActivo(),
    subir: () => ticket.moverSeleccion(-1),
    bajar: () => ticket.moverSeleccion(1),
    suprimir: () => void ticket.suprimirSeleccionado(),
    enviar_codigo: () => void entrada.enviarCodigoActual(),
    limpiar_entrada: () => entrada.limpiarTodoEntrada(),
    abrir_busqueda: (ev) => abrirBusqueda(ev),
    cerrar_busqueda: () => cerrarBusqueda(),
    abrir_ayuda: () => (modales.ayudaAbierta = true),
    cambiar_pestana: (ev) => cambiarPestanaDesdeTecla(ev),
    abrir_consultor: () => ops.abrirConsultor(),
    elegir_resultado: () => void elegirResultado(),
    resultado_anterior: () => buscador.anterior(),
    resultado_siguiente: () => buscador.siguiente(),
    enviar_espera: () => void ops.pausarTicket(),
    ver_espera: () => ops.abrirEspera(),
    espera_anterior: () => espera.moverSeleccion(-1),
    espera_siguiente: () => espera.moverSeleccion(1),
    abrir_asignar_cliente: () => ops.abrirModalCliente(),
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
    billete_1000: () => modalCobroRef?.aplicarBillete('billete_1000'),
    billete_2000: () => modalCobroRef?.aplicarBillete('billete_2000'),
    billete_10000: () => modalCobroRef?.aplicarBillete('billete_10000'),
    billete_20000: () => modalCobroRef?.aplicarBillete('billete_20000'),
    justo: () => modalCobroRef?.aplicarBillete('justo'),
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
    abrir_etiquetas: () => modales.abrirModalEtiquetas(),
    abrir_informe_ventas: () => modales.abrirModalInforme(),
    descartar_etiqueta: () => void modalEtiquetasRef?.descartarEnFoco(),
    proveedor_anterior: () => modalCajaRef?.moverSeleccion?.(-1),
    cierre_anterior: () => modalCajaRef?.moverSeleccion?.(-1),
    proveedor_siguiente: () => modalCajaRef?.moverSeleccion?.(1),
    cierre_siguiente: () => modalCajaRef?.moverSeleccion?.(1),
    no_disponible: () => {
      if (cobro.abierto) modalCobroRef?.mostrarAviso(TXT_NO_DISPONIBLE)
      else modales.avisoCaja = TXT_NO_DISPONIBLE
    },
  })

  function alTeclear(ev: KeyboardEvent): void {
    const accion = accionCaja(ev, {
      turno: turno.estado.carga,
      modalAbierto: modales.abierto,
      enviando: enviandoModal,
      aviso: avisoActivo !== null,
      hayEntrada: entrada.entradaCodigo.trim().length > 0,
      tieneMultiplicador: ticket.estado.multiplicador > 1,
      hayInexistente: ticket.estado.codigoInexistente !== null || ticket.estado.error !== null,
      mapa: teclado.estado.mapa,
      busqueda: busquedaAbierta,
      ayudaAbierta: modales.ayudaAbierta,
      esperaAbierta,
      clienteAbierto: modales.clienteAbierto,
      cobroCCAbierto: modales.cobroCCAbierto,
      cobroAbierto: cobro.abierto,
      cobroPaso: cobro.paso,
      esperandoQR: esperaQR !== null,
      cancelarAbierto: modales.cancelarAbierto,
      ticketConItems: (ticket.estado.venta?.items.length ?? 0) > 0,
      pagoProveedorAbierto: modales.modalCaja === 'pago_proveedor',
      reimprimirCierreAbierto: modales.modalCaja === 'reimprimir_cierre',
      etiquetasAbierto: modales.etiquetasAbierto,
      etiquetasCampoVacio: modalEtiquetasRef?.campoVacio() ?? true,
      fiadoHabilitado,
      transferenciaHabilitada: cobro.transferenciaHabilitada,
      qrHabilitado: cobro.qrHabilitado,
      tarjetaHabilitada: cobro.tarjetaHabilitada,
      enCampoTexto: cobro.enCampoTexto,
      enRafaga: esDeRafaga(ev),
    })
    if (accion === 'ninguna') return
    ev.preventDefault()
    if (ops.operandoEspera && !modales.abierto) return
    despachar(accion, ev)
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
        onclick={ops.abrirEspera}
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
  <div class={modales.abierto ? 'fixed inset-x-0 top-0 z-40 mx-auto max-h-[40vh] max-w-3xl overflow-y-auto px-4' : ''}>
    {#each cobroQR.estado.pagados as p (p.ventaId)}
      <p class="mt-4 rounded-xl border-2 border-amber-500 bg-amber-100 px-5 py-3 text-lg font-bold text-amber-950" role="alert" data-testid="aviso-qr-pagado">
        {p.mensaje} (ticket #{p.numeroTicket})
      </p>
    {/each}
    {#each cobroQR.estado.sinVenta as p (p.intentoId)}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-sin-venta">
        <span>{p.mensaje} (ticket #{p.numeroTicket})</span>
        <button type="button" tabindex="-1" class="rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => void cobro.entenderPagoQR(p.intentoId)}>
          Entendido
        </button>
      </div>
    {/each}
    {#if cobro.noCobradoQR}
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border-2 border-red-500 bg-red-50 px-5 py-3 text-lg font-bold text-red-900" role="alert" data-testid="aviso-qr-no-cobrado">
        <span>{cobro.noCobradoQR}</span>
        <button type="button" tabindex="-1" class="rounded-lg border border-red-400 bg-white px-4 py-2" onmousedown={(ev) => ev.preventDefault()} onclick={() => (cobro.noCobradoQR = null)}>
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

    {#if modales.ultimaVentaAviso}
      <div
        class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-300 bg-emerald-50 px-5 py-3 text-emerald-950 shadow-sm"
        data-testid="aviso-ultima-venta"
        role="status"
      >
        <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1 text-lg">
          <span class="font-bold">{textoVentaCobrada(modales.ultimaVentaAviso.numeroTicket)}: {formatearPantalla(modales.ultimaVentaAviso.totalCentavos)}</span>
          {#if modales.ultimaVentaAviso.tuvoEfectivo}
            <span class="font-semibold">Vuelto: {formatearPantalla(modales.ultimaVentaAviso.vueltoCentavos)}</span>
          {/if}
          {#if modales.ultimaVentaAviso.imprimir !== null}
            <span class="text-sm text-emerald-800">{modales.ultimaVentaAviso.imprimir ? 'Con impresión' : 'Sin impresión'}</span>
          {/if}
        </div>
        <button
          type="button"
          class="rounded px-2.5 py-1 text-sm font-medium text-emerald-900 hover:bg-emerald-100"
          tabindex="-1"
          onclick={() => (modales.ultimaVentaAviso = null)}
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
              value={entrada.entradaCodigo}
              onkeydown={entrada.alTeclearCodigo}
              oninput={entrada.alEditarCodigo}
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
              disabled={modales.abierto || ops.operandoEspera || busquedaAbierta}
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
                  onclick={entrada.abrirModalRapido}
                >
                  Crear producto ahora
                </button>
                <button
                  type="button"
                  class="rounded-lg px-3 py-2 text-sm text-amber-800 underline"
                  tabindex="-1"
                  onclick={entrada.limpiarTodoEntrada}
                >
                  Descartar (Esc)
                </button>
              </div>
            </div>
          {/if}

          {#if ticket.estado.error && !modales.abierto}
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
                onclick={ops.abrirModalCliente}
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
            onclick={() => void ops.alternarFacturaTicket()}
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
          onclick={() => void cobro.abrirModalCobro()}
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
            onclick={() => ops.abrirModalSenaEnvase('agregar_sena')}
          >
            + Seña
          </button>
          <button
            type="button"
            data-testid="btn-rapido-envase"
            tabindex="-1"
            class="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={() => ops.abrirModalSenaEnvase('agregar_envase')}
          >
            + Envase
          </button>
          <button
            type="button"
            data-testid="btn-devolver-sena-envase"
            tabindex="-1"
            class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-sm font-semibold text-amber-900 hover:bg-amber-100 disabled:opacity-60"
            disabled={ticket.estado.enviando}
            onclick={() => ops.abrirModalSenaEnvase('devolver')}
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
              onclick={ops.abrirModalCliente}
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
              onclick={() => void ops.abrirModalCobroCC()}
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
            onclick={modales.abrirModalConsultarVentas}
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
          onElegirProducto={entrada.alElegirProductoPanel}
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
        onclick={ops.abrirModalFondo}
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
    categorias={entrada.categorias}
    cargandoCategorias={entrada.cargandoCategorias}
    error={entrada.rapidoError}
    enviando={ticket.estado.enviando}
    onConfirmar={() => void entrada.confirmarProductoRapido()}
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
    onConsultar={() => void ops.consultarPrecio(ops.consultorCodigo, 'teclado')}
    onCerrar={ops.cerrarConsultor}
  />
{/if}

{#if esperaAbierta}
  <ModalEspera
    tickets={espera.estado.tickets}
    seleccion={espera.estado.seleccion}
    cargando={espera.estado.cargando}
    enviando={espera.estado.enviando || ops.operandoEspera}
    error={espera.estado.error}
    onSeleccionar={(i) => espera.seleccionar(i)}
    onRetomar={(id) => void ops.retomarTicket(id)}
    onConfirmar={() => void ops.retomarTicket()}
    onCerrar={ops.cerrarEspera}
  />
{/if}

{#if modales.clienteAbierto}
  <ModalAsignarCliente
    bind:this={modalClienteRef}
    clienteActualId={ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    enviando={ticket.estado.enviando}
    error={ops.clienteError}
    onAsignar={(id) => void ops.asignarClienteATicket(id)}
    onCerrar={ops.cerrarModalCliente}
  />
{/if}

{#if modales.cobroCCAbierto}
  <ModalCobroCC
    bind:this={modalCobroCCRef}
    cuentas={cobro.cuentas}
    clientePreseleccionadoId={ticket.estado.venta?.cliente?.id ?? ticket.estado.venta?.clienteId ?? null}
    onCobrado={ops.alCobrarCC}
    onEnviandoChange={(v) => (modales.operandoCobroCC = v)}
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
    onLimpiarError={() => ticket.limpiarEntrada()}
    qrIntegrado={cobro.qrIntegrado}
    pointIntegrado={cobro.pointIntegrado}
    manualQR={cobro.manualQR}
    manualTransferencia={cobro.manualTransferencia}
    manualPoint={cobro.manualPoint}
    cargarAptitud={cargarAptitud}
    onPedirQR={cobro.pedirQR}
    onPedirTransferencia={cobro.pedirTransferencia}
    onPedirPoint={cobro.pedirPoint}
  />
{/if}

{#if esperaQR && esperaQR.medio === 'TRANSFERENCIA' && botonesDe(esperaQR).length > 0}
  <EsperaTransferencia
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    cuenta={cobro.cuentas.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onConfirmar={(id) => void cobro.confirmarTransferencia(id)}
  />
{:else if esperaQR && esperaQR.medio === 'POINT' && botonesDe(esperaQR).length > 0}
  <EsperaPoint
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    cuenta={cobro.cuentas.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
  />
{:else if esperaQR && botonesDe(esperaQR).length > 0}
  <EsperaQR cobro={esperaQR} restoCentavos={cobro.restoTrasTramo(esperaQR)} enviando={cobro.operandoQR} error={cobro.errorQR} onAccion={(b) => void cobro.accionQR(b)} />
{/if}

{#if modales.cancelarAbierto}
  <ModalCancelarTicket
    bind:this={modalCancelarRef}
    enviando={ticket.estado.enviando}
    errorExterno={ticket.estado.error}
    onConfirmar={ops.confirmarCancelacion}
    onCancelar={ops.cerrarModalCancelar}
    onLimpiarError={() => ticket.limpiarEntrada()}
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
  />
{/if}

{#if modales.modalCaja === 'retiro' || modales.modalCaja === 'ingreso'}
  {#key modales.modalCaja}
    <ModalMovimientoCaja
      bind:this={modalCajaRef}
      tipo={modales.modalCaja === 'retiro' ? 'RETIRO' : 'INGRESO'}
      onHecho={() => (modales.modalCaja = null)}
      onEnviandoChange={(v) => (modales.operandoCaja = v)}
      onCerrar={modales.cerrarModalCaja}
    />
  {/key}
{:else if modales.modalCaja === 'pago_proveedor'}
  <ModalPagoProveedor
    bind:this={modalCajaRef}
    onHecho={() => (modales.modalCaja = null)}
    onEnviandoChange={(v) => (modales.operandoCaja = v)}
    onCerrar={modales.cerrarModalCaja}
  />
{:else if modales.modalCaja === 'declaracion' || modales.modalCaja === 'cierre_z'}
  {#key modales.modalCaja}
    <ModalDeclaracion
      bind:this={modalCajaRef}
      modo={modales.modalCaja}
      onCerrado={ops.alCerrarZ}
      onEnviandoChange={(v) => (modales.operandoCaja = v)}
      onCerrar={modales.cerrarModalCaja}
    />
  {/key}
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
  {#key modales.modalAjuste}
    <ModalAjuste
      bind:this={modalAjusteRef}
      tipo={modales.modalAjuste}
      itemSeleccionado={itemAjustableSeleccionado}
      enviando={ticket.estado.enviando}
      errorExterno={ticket.estado.error}
      onConfirmar={ops.confirmarAjuste}
      onCancelar={ops.cerrarModalAjuste}
      onLimpiarError={() => ticket.limpiarEntrada()}
    />
  {/key}
{/if}

{#if modales.cajonAbierto}
  <ModalAbrirCajon
    bind:this={modalAbrirCajonRef}
    onAbierto={modales.alAbrirCajon}
    onEnviandoChange={(v) => (modales.operandoDevoluciones = v)}
    onCerrar={modales.cerrarModalCajon}
  />
{/if}

{#if modales.consultarVentasAbierto}
  <ModalConsultarVentas
    bind:this={modalConsultarVentasRef}
    teclaReimprimir={teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'reimprimir_ultimo') ?? 'P') : 'P'}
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
      onLimpiarError={() => ticket.limpiarEntrada()}
    />
  {/key}
{/if}

{#if modales.informeAbierto}
  <ModalInformeVentas bind:this={modalInformeRef} onCerrar={modales.cerrarModalInforme} />
{/if}

{#if modales.etiquetasAbierto}
  <ModalEtiquetas bind:this={modalEtiquetasRef} onCerrar={modales.cerrarModalEtiquetas} />
{/if}

{#if modales.avisoLector}
  {#key modales.avisoLector.marca}
    <AvisoLector texto={modales.avisoLector.texto} marca={modales.avisoLector.marca} onCerrar={() => (modales.avisoLector = null)} />
  {/key}
{/if}
