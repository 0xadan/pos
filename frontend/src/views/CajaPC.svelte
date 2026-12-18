<script lang="ts">
  // Vista de caja (T-PC1-09 apertura de turno; T-PC1-10 ticket en curso,
  // escaneo, multiplicador N*, genéricos 01–09, alta rápida CP-02, ↑/↓ y Supr;
  // T-PC1-11 modos de teclado, mapa de atajos, ayuda H y lector por velocidad;
  // T-PC1-13 resultados de la búsqueda A/M/B y consultor de precios V;
  // T-PC1-17 P reimprime el último ticket y aviso de la impresora que no bloquea;
  // T-PC1-18 R, Alt+I, Y, F2, X, Z y F6: movimientos y cierres de caja).
  // T-DIS-01: el estado y las operaciones viven en stores/ (cobroCaja, entradaCaja, modalesCaja,
  // operacionesCaja); acá quedan las instancias, los $effect, el foco, los oyentes y las refs.
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import { onDestroy, onMount, tick } from 'svelte'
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
  import ModalEtiquetas from '../components/ModalEtiquetas.svelte'
  import ModalOperador from '../components/caja/ModalOperador.svelte'
  import ModalNotas from '../components/caja/ModalNotas.svelte'
  import ModalAvisos from '../components/salud/ModalAvisos.svelte'
  import { saludCaja } from '../stores/saludCaja.svelte'
  import ModalInformeVentas from '../components/ModalInformeVentas.svelte'
  import ModalInformeControl from '../components/ModalInformeControl.svelte'
  import ModalRentabilidad from '../components/rentabilidad/ModalRentabilidad.svelte'
  import ModalMermas from '../components/mermas/ModalMermas.svelte'
  import ModalMermaBaja from '../components/mermas/ModalMermaBaja.svelte'
  import ModalAsistente from '../components/asistente/ModalAsistente.svelte'
  import { hrefSeccionConfiguracion } from '../lib/gestion'
  import ModalReimprimirCierre from '../components/ModalReimprimirCierre.svelte'
  import ModalSenaEnvase from '../components/ModalSenaEnvase.svelte'
  import VentanaPin from '../components/marco/VentanaPin.svelte'
  import PanelBusqueda from '../components/PanelBusqueda.svelte'
  import CajaColumnaProductos from '../components/caja/CajaColumnaProductos.svelte'
  import { decidirAlternarStock } from '../lib/stockFicha'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteClientesApi, type ImpresionDefault, type ImpresionModo } from '../lib/clientesApi'
  import { crearVencidoCaja } from '../lib/vencidoCaja'
  import { cerrarMenusCaja, menusCaja } from '../lib/menusCaja.svelte'
  import { quitarFilaCompleta, TXT_NO_SE_PUDO_QUITAR } from '../lib/quitarFila'
  import { crearClienteAptitud } from '../lib/aptitudApi'
  import { crearClienteDevoluciones } from '../lib/devolucionesApi'
  import { resumenArticulos } from '../lib/ticketResumen'
  import { botonesDe } from '../lib/cobroQR'
  import { textoSinCuenta } from '../lib/cobro'
  import { contarCobrosPendientes } from '../lib/cobrosRecibidos'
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
  import { espera } from '../stores/espera.svelte'
  import { impresora } from '../stores/impresora.svelte'
  import { panel } from '../stores/panel.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { api, sesion } from '../stores/sesion.svelte'
  import { ticket } from '../stores/ticket.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { teclasVisibles } from '../stores/teclasVisibles.svelte'
  import { turno } from '../stores/turno.svelte'
  import { operador } from '../stores/operador.svelte'
  import { notasTurno } from '../stores/notasTurno.svelte'
  import { facturacionPendiente } from '../stores/facturacionPendiente.svelte'
  import { pagosAvisos } from '../stores/pagosAvisos.svelte'
  import { pendientesMenu, presentacion } from '../lib/notasTurno'
  import { ventanaPin } from '../stores/ventanaPin.svelte'
  import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'
  import { accionCaja } from '../teclado/caja'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { esDeRafaga, instalarLector } from '../teclado/lectorDom'
  import { FILAS_MEDIO_COBRO, filasAyuda, filasFijas, teclaDe } from '../teclado/mapa'
  import { type DestinoLectura, destinoLectura, modoDe } from '../teclado/modos'
  import { crearDespachoCaja } from '../teclado/despachoCaja'
  import { decidirLectura, TXT_ESPERA } from '../lib/lecturaCaja'
  import { modalActivo } from '../lib/modalesCaja'
  import TarjetaCruzada from '../components/caja/TarjetaCruzada.svelte'
  import {
    claveAviso,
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
  const vencidoCaja = crearVencidoCaja({ obtener: (id) => clientesApi.obtener(id), alCambiar: (v) => (vencidoCliente = v) })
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
  let impresionModo = $state<ImpresionModo>('preguntar')
  let impresionDefault = $state<ImpresionDefault>('no_imprimir')
  let modalClienteRef: { moverSeleccion(delta: -1 | 1): void; confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalCobroCCRef: { confirmar(): Promise<void>; volverDelBuscador(): boolean } | undefined = $state()

  // Cobro en efectivo/fiado/manuales (Espacio) y cancelación F11 (T-PC1-16, T-PC1-23).
  const clienteAptitud = crearClienteAptitud(api)
  // T-PC3-09: recordatorio de recategorización (solo lectura; si falla, no se muestra y la caja sigue).
  let resumenTope = $state<ResumenTope | null>(null)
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
        aplicarBillete(a: 'billete_1000' | 'billete_2000' | 'billete_10000' | 'billete_20000' | 'justo'): void
        confirmar(forzarImprimir?: boolean): Promise<void>
        mostrarAviso(mensaje: string): void
      }
    | undefined = $state()

  // «Cambiar» del panel de fiado (T-DIS-05, tanda 6): cierra el cobro, abre «Asignar cliente» (W) y, al asignar
  // o al salir con Esc, vuelve a abrir el cobro con Fiado elegido. Sin backend nuevo: es el mismo camino que W.
  let volverAlFiado = false
  function cambiarClienteDesdeFiado(): void {
    cobro.cerrarModalCobro()
    if (cobro.abierto) return
    volverAlFiado = true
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

  // Movimientos y cierres de caja (T-PC1-18), ajustes, ventas, señas/envases (T-PC1-19) y etiquetas (T-PC1-20).
  // T-DIS-04 tanda 0: `volver()` (opcional) deja que un modal con pasos adentro (Devolución sobre Ventas, alta de
  // cliente o proveedor, conteo → resumen del Z) resuelva Esc / Alt+V: devuelve true si volvió a su paso anterior
  // y el modal sigue abierto. Sin `volver`, Esc cierra el modal como siempre.
  let modalCajaRef: { confirmar(): Promise<void>; moverSeleccion?(delta: -1 | 1): void; volver?(): boolean } | undefined = $state()
  let modalAjusteRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalInformeRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalInformeControlRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalRentabilidadRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalMermasRef: { confirmar(): Promise<void> } | undefined = $state()
  let modalMermaBajaRef: { confirmar(): Promise<void>; volver(): void; elegirPorCodigo(codigo: string): Promise<boolean> } | undefined = $state()
  let modalAsistenteRef: { confirmar(): void | Promise<void>; volver(): boolean } | undefined = $state()
  let modalConsultarVentasRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalSenaEnvaseRef: { confirmar(): Promise<void>; volver?(): boolean } | undefined = $state()
  let modalEtiquetasRef:
    | { agregarCodigo(c: string): Promise<boolean>; confirmar(): Promise<void>; descartarEnFoco(): Promise<void>; campoVacio(): boolean; volver?(): boolean }
    | undefined = $state()
  // Ventanita del PIN del Dueño (T-DIS-04 tanda 0): una sola, encima de todo; la abren G y los modales que piden PIN.
  let ventanaPinRef: { confirmar(): Promise<void> } | undefined = $state()
  // «Cambiar operador» (U; T-PC4-02): lista y PIN del elegido; Esc no cierra mientras espera la respuesta.
  let modalOperadorRef: { confirmar(): Promise<void>; volver(): boolean } | undefined = $state()
  // «Notas» (T-PC4-08; RF-91): lista y «Nueva nota» son un solo modal para la caja (bandera `notas`).
  let modalNotasRef: { confirmar(): Promise<void>; volver(): boolean } | undefined = $state()
  // Banda o botón, nunca los dos: con cliente asignado o la ✕ de este turno, la nota va al botón de la cabecera.
  const notasBanda = $derived(notasTurno.notasDeLaBanda)
  const vistaNotas = $derived(
    presentacion({ hayBanda: notasBanda.length > 0, cerradaConX: notasTurno.cerradaConX, conCliente: !!ticket.estado.venta?.cliente }),
  )
  const devolucionesApi = crearClienteDevoluciones(api)
  let modalRapidoRef: { consultarEAN(codigo: string): Promise<void> } | undefined = $state()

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

  const busq: BusquedaCaja = crearBusquedaCaja({
    audio,
    entrada,
    enfocarCampo: () => enfocarCampo(),
    bloqueado: () => modales.abierto || ops.operandoEspera,
  })

  const modo = $derived(modoDe({ modal: modales.tipo, busqueda: busquedaAbierta }))
  const teclaAyuda = $derived(teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'ayuda') : null)
  const teclaEspera = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'ver_espera') ?? 'Q') : 'Q')
  const teclaCliente = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'asignar_cliente') ?? 'W') : 'W')
  const teclaFactura = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'alternar_factura') ?? 'C') : 'C')
  const teclaEsperaF3 = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'enviar_espera') ?? 'F3') : 'F3')
  const teclaCobrar = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'cobrar') ?? 'Espacio') : 'Espacio')
  const teclaBorrar = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'borrar_item') ?? 'Supr') : 'Supr')
  const teclaCobroCC = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'cobro_cuenta_corriente') ?? 'Alt+W') : 'Alt+W')
  const teclaConsultarVentas = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'consultar_ventas') ?? 'Alt+T') : 'Alt+T')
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
  })
  const accionesHabilitadas = $derived(
    fiadoHabilitado
      ? ACCIONES_IMPLEMENTADAS
      : new Set([...ACCIONES_IMPLEMENTADAS].filter((a) => a !== 'asignar_cliente' && a !== 'cobro_cuenta_corriente')),
  )
  const filas = $derived(teclado.estado.config ? filasAyuda(teclado.estado.config.atajos, accionesHabilitadas) : [])
  const fijas = $derived(teclado.estado.config ? [...filasFijas(teclado.estado.config.fijas), ...FILAS_MEDIO_COBRO] : [])
  const enviandoModal = $derived(
    turno.estado.enviando || ticket.estado.enviando || espera.estado.enviando || ops.operandoEspera ||
      modales.operandoCobroCC || cobro.operandoQR || modales.operandoCaja || modales.operandoDevoluciones ||
      ventanaPin.enviando || notasTurno.estado.guardando,
  )
  const avisoActivo = $derived(modales.avisoCaja ?? ticket.estado.aviso)
  const tieneCobrosMonitoreados = $derived(cobrosRecibidos.estado.cuentas.some((c) => c.verCobros))
  const cobrosPendientes = $derived(contarCobrosPendientes(cobrosRecibidos.estado.cobros, cobrosRecibidos.estado.cuentas))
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
      cobrosRecibidos.fijarModalCobroAbierto(false)
    }
  })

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

  // Otra pantalla guardó la Configuración: se releen los features (T-PC1-24).
  let avisoPrevio = avisos.configuracion
  $effect(() => {
    if (avisos.configuracion === avisoPrevio) return
    avisoPrevio = avisos.configuracion
    cargarFeatures()
    void cobrosRecibidos.cargar()
  })

  // T-PC4-04: los avisos de salud se piden cada vez que el turno pasa a uno abierto (al cargar o al abrir con F).
  $effect(() => {
    saludCaja.alCambiarTurno(turno.estado.carga === 'abierto' ? (turno.estado.turno?.id ?? null) : null)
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
  const consultaAviso = crearConsultaAviso(() => cruzadaApi.aviso())
  let avisoCruzada = $state<AvisoCruzada | null>(null)
  let mostradasCruzada = $state<ReadonlySet<string>>(new Set())
  let cerradasCruzada = $state<ReadonlySet<string>>(new Set())
  let cruzadaBloqueada = $state(false)
  let generacionCruzada = 0
  const cobroOcupado = $derived(cobro.abierto || esperaQR !== null)
  const tarjetaCruzada = $derived.by(() => {
    const v = ticket.estado.venta
    return v !== null && tarjetaVisible(avisoCruzada, v.id, mostradasCruzada, cerradasCruzada, cobroOcupado) ? avisoCruzada : null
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
    const ventaId = v.id
    void consultaAviso.consultar().then(({ vigente, aviso }) => {
      if (!vigente || mia !== generacionCruzada) return
      avisoCruzada = aviso
      untrack(() => {
        if (!debeMarcarMostrado(aviso, ventaId, mostradasCruzada) || aviso === null) return
        mostradasCruzada = new Set([...mostradasCruzada, claveAviso(ventaId, aviso.ofertaId)])
        void cruzadaApi.mostrado(aviso.ofertaId).catch(() => {})
      })
    })
  })
  function cerrarCruzada(): void {
    const v = ticket.estado.venta
    if (v === null || avisoCruzada === null) return
    cerradasCruzada = new Set([...cerradasCruzada, claveAviso(v.id, avisoCruzada.ofertaId)])
  }
  function errorCruzada(e: unknown): void {
    ticket.estado.error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
  }
  // «Agregar»: al primer toque la tarjeta se oculta y queda bloqueada (AD-2).
  async function agregarCruzada(): Promise<void> {
    const v = ticket.estado.venta
    const a = avisoCruzada
    if (v === null || a === null || cruzadaBloqueada || ticket.estado.enviando) return
    cruzadaBloqueada = true
    cerrarCruzada()
    try {
      try {
        await cruzadaApi.aceptado(a.ofertaId)
      } catch (e) {
        errorCruzada(e)
        return
      }
      const c = a.complemento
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

  // T-DIS-02: el botón de «En espera» hace lo mismo que F3 (con ítems) o que Q (ticket vacío con tickets en espera).
  function alPulsarEspera(): void {
    if ((ticket.estado.venta?.items.length ?? 0) === 0 && espera.estado.cantidad > 0) ops.abrirEspera()
    else void ops.pausarTicket()
  }

  // T-DIS-02: la X de cada fila quita la fila entera: repite Supr (una unidad por vez) hasta que desaparece.
  async function quitarFila(id: number): Promise<void> {
    if (modales.abierto || ops.operandoEspera || ticket.estado.enviando) return
    ticket.seleccionarItem(id)
    const quitada = await quitarFilaCompleta({
      sigueFila: () => !!ticket.estado.venta?.items.some((i) => i.id === id),
      seleccionada: () => ticket.estado.itemSeleccionadoId === id,
      modalAbierto: () => modales.abierto,
      cambio: () => String(ticket.estado.venta?.items.find((i) => i.id === id)?.cantidadMilesimas ?? ''),
      enviando: () => ticket.estado.enviando,
      hayError: () => !!ticket.estado.error,
      suprimir: () => ticket.suprimirSeleccionado(),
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
      // Con «Carteles» abierto la lectura se ignora con sonido de error.
      void modalEtiquetasRef?.agregarCodigo(dec.codigo).then((ok) => {
        if (!ok) audio.error()
      })
    } else if (dec.tipo === 'mermaBaja') {
      // Mermas › Dar de baja: la lectura elige el producto (o la etiqueta de balanza, su peso); si no sirve, suena el error.
      void modalMermaBajaRef?.elegirPorCodigo(dec.codigo).then((ok) => {
        if (!ok) audio.error()
      })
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

  function cancelarModalActivo(): void {
    switch (modalActivo(modales.estado, 'cancelar')) {
      case 'pin': return ventanaPin.cancelar()
      case 'operador': return modalOperadorRef?.volver() ? undefined : modales.cerrarOperador()
      case 'notas': return modalNotasRef?.volver() ? undefined : modales.cerrarNotas()
      case 'avisosSalud': return modales.cerrarAvisosSalud()
      case 'etiquetas': return modalEtiquetasRef?.volver?.() ? undefined : modales.cerrarModalEtiquetas()
      case 'informeControl': return modales.cerrarInformeControl()
      case 'rentabilidad': return modales.cerrarRentabilidad()
      case 'asistente': return modalAsistenteRef?.volver() ? undefined : modales.cerrarAsistente()
      case 'mermaBaja': return modalMermaBajaRef?.volver()
      case 'mermas': return modales.cerrarMermas()
      case 'informe': return modalInformeRef?.volver?.() ? undefined : modales.cerrarModalInforme()
      case 'ajuste': return modalAjusteRef?.volver?.() ? undefined : ops.cerrarModalAjuste()
      case 'consultarVentas': return modalConsultarVentasRef?.volver?.() ? undefined : modales.cerrarModalConsultarVentas()
      case 'senaEnvase': return modalSenaEnvaseRef?.volver?.() ? undefined : ops.cerrarModalSenaEnvase()
      case 'caja': return modalCajaRef?.volver?.() ? undefined : modales.cerrarModalCaja()
      case 'ayuda': modales.ayudaAbierta = false; return
      case 'consultor': return ops.cerrarConsultor()
      case 'espera': return ops.cerrarEspera()
      case 'cliente': return modalClienteRef?.volver?.() ? undefined : cerrarCliente()
      case 'cobroCC': return modalCobroCCRef?.volverDelBuscador() ? undefined : ops.cerrarModalCobroCC()
      case 'esperaQR': return void cobro.accionQR(botonesDe(esperaQR!)[0] === 'cancelar' ? 'cancelar' : 'volver')
      case 'cobro': return cobro.cerrarModalCobro()
      case 'cancelar': return ops.cerrarModalCancelar()
      case 'fondo': return ops.cerrarModalFondo()
      case 'generico': return entrada.cerrarModalGenerico()
      case 'pesable': return entrada.cerrarModalPesable()
      case 'rapido': return entrada.cerrarModalRapido()
      case 'cobrosRecibidos': return modales.cerrarCobrosRecibidos()
    }
  }

  // T-PC5-06: «Cargar comisiones» del aviso de Rentabilidad cierra el modal y lleva a Configuración › Cuentas de cobro.
  function cargarComisionesDesdeRentabilidad(): void {
    modales.cerrarRentabilidad()
    window.location.hash = hrefSeccionConfiguracion('cuentas-de-cobro')
  }

  // T-PC5-10: «Ir a Configuración» del Asistente cierra el modal y lleva a Opciones (no hay sección de la IA; ver ESTADO.md).
  function irAConfiguracionDesdeAsistente(): void {
    modales.cerrarAsistente()
    window.location.hash = hrefSeccionConfiguracion('opciones')
  }

  // T-PC6-09: un botón de tarjeta del Asistente cierra el modal y va a la pantalla donde se revisa (compras, ofertas).
  function irDesdeAsistente(hash: string): void {
    modales.cerrarAsistente()
    window.location.hash = hash
  }

  async function confirmarModalActivo(): Promise<void> {
    switch (modalActivo(modales.estado, 'confirmar')) {
      case 'pin': return await ventanaPinRef?.confirmar()
      case 'operador': return await modalOperadorRef?.confirmar()
      case 'notas': return await modalNotasRef?.confirmar()
      case 'avisosSalud': return modales.cerrarAvisosSalud()
      case 'etiquetas': return await modalEtiquetasRef?.confirmar()
      case 'informeControl': return await modalInformeControlRef?.confirmar()
      case 'rentabilidad': return await modalRentabilidadRef?.confirmar()
      case 'asistente': return await modalAsistenteRef?.confirmar()
      case 'mermaBaja': return await modalMermaBajaRef?.confirmar()
      case 'mermas': return await modalMermasRef?.confirmar()
      case 'informe': return await modalInformeRef?.confirmar()
      case 'ajuste': return await modalAjusteRef?.confirmar()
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

  // Tabla acción -> manejador (teclado/despachoCaja); cada acción tiene el suyo.
  // RF-19: alterna la insignia del elegido; sin control en el elegido no hace nada.
  function alternarStock(): void {
    const f = buscador.estado.resultados[buscador.estado.seleccion]
    const d = decidirAlternarStock(f)
    if (d === 'alternar') verStock = !verStock
    else if (d === 'error') audio.error()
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
    enviar_codigo: () => void entrada.enviarCodigoActual(),
    limpiar_entrada: () => entrada.limpiarTodoEntrada(),
    abrir_busqueda: (ev) => busq.abrirBusqueda(ev),
    cerrar_busqueda: () => busq.cerrarBusqueda(),
    abrir_ayuda: () => (modales.ayudaAbierta = true),
    cambiar_pestana: (ev) => busq.cambiarPestanaDesdeTecla(ev),
    abrir_consultor: () => ops.abrirConsultor(),
    elegir_resultado: () => void busq.elegirResultado(),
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
    medio_anterior: () => modalCobroRef?.moverMedio(-1),
    medio_siguiente: () => modalCobroRef?.moverMedio(1),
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
    abrir_operador: () => modales.abrirOperador(),
    ver_stock: alternarStock,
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
    // Alt+2…5 en el cobro sin cuenta (o con el fiado apagado): el aviso dice qué falta; sin enlace (propuesta 0059).
    sin_cuenta_transferencia: () => modalCobroRef?.mostrarAviso(textoSinCuenta('TRANSFERENCIA')),
    sin_cuenta_qr: () => modalCobroRef?.mostrarAviso(textoSinCuenta('QR')),
    sin_cuenta_tarjeta: () => modalCobroRef?.mostrarAviso(textoSinCuenta('TARJETA')),
    fiado_apagado: () => modalCobroRef?.mostrarAviso(TXT_FIADO_APAGADO),
  })

  // Menús de la cabecera (T-DIS-02). Hacen lo mismo que el atajo: las funciones validan igual.
  const conTurno = $derived(turno.estado.carga === 'abierto')
  const conOSinTurno = $derived(turno.estado.carga === 'abierto' || turno.estado.carga === 'sin_turno')
  // Grupos, orden y textos cortos del lienzo (CajaCierres, T-DIS-05). «pide PIN» avisa lo que sí lo pide (RN-21).
  const gruposCaja = $derived<GrupoMenuCaja[]>([
    {
      titulo: 'Dinero de la caja',
      items: [
        { id: 'retiro', texto: 'Retiro', tecla: teclaMapa('retiro', 'R'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('retiro') },
        { id: 'ingreso', texto: 'Ingreso', tecla: teclaMapa('ingreso_valores', 'Alt+I'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('ingreso') },
        { id: 'pago-proveedor', texto: 'Pago a proveedor', tecla: teclaMapa('pago_proveedores', 'Y'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('pago_proveedor') },
        { id: 'abrir-cajon', texto: 'Abrir cajón', nota: 'pide PIN', tecla: teclaMapa('abrir_cajon', 'G'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalCajon() },
      ],
    },
    {
      titulo: 'Ventas',
      items: [
        { id: 'consultar-ventas', texto: 'Consultar ventas', tecla: teclaConsultarVentas, deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalConsultarVentas() },
        { id: 'reimprimir-ultimo', texto: 'Reimprimir último', tecla: teclaMapa('reimprimir_ultimo', 'Alt+P'), deshabilitado: !conOSinTurno, onElegir: () => void impresora.reimprimirUltimo() },
        ...(fiadoHabilitado
          ? [{ id: 'cobro-cuenta', texto: 'Cobro de cuenta', tecla: teclaCobroCC, deshabilitado: !conTurno, onElegir: () => void ops.abrirModalCobroCC() }]
          : []),
        { id: 'consultor', texto: 'Consultar precio', tecla: teclaMapa('consultar_precio', 'V'), onElegir: () => ops.abrirConsultor() },
      ],
    },
    {
      titulo: 'Turno',
      items: [
        {
          id: 'fondo-fijo',
          texto: 'Fondo fijo',
          tecla: teclaMapa('fondo_fijo', 'F'),
          deshabilitado: !conOSinTurno,
          // Con el turno abierto el backend no deja abrir otro: se avisa igual que su respuesta.
          onElegir: () => (conTurno ? (modales.avisoCaja = 'Ya hay un turno abierto.') : ops.abrirModalFondo()),
        },
        { id: 'declaracion', texto: 'Declaración', tecla: teclaMapa('declaracion_caja', 'F2'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('declaracion') },
        { id: 'cierre-x', texto: 'Cierre X', tecla: teclaMapa('cierre_x', 'X'), deshabilitado: !conTurno, onElegir: () => modales.abrirModalCaja('cierre_x') },
        {
          id: 'cierre-z',
          texto: 'Cierre Z',
          tecla: teclaMapa('cierre_z', 'Z'),
          deshabilitado: !conTurno,
          onElegir: () => ((ticket.estado.venta?.items.length ?? 0) > 0 ? ops.avisarTicketEnCurso() : modales.abrirModalCaja('cierre_z')),
        },
        // T-PC4-08: sin tecla; con y sin turno (la nota se deja al cerrar). La cuenta es el total de pendientes.
        { id: 'notas', texto: 'Notas', nota: pendientesMenu(notasTurno.estado.pendientes.length) || undefined, onElegir: () => modales.abrirNotas() },
      ],
    },
    {
      titulo: 'Otros',
      items: [
        { id: 'reimprimir-cierres', texto: 'Cierres', tecla: teclaMapa('reimprimir_cierres', 'F6'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalCaja('reimprimir_cierre') },
        { id: 'informe-ventas', texto: 'Informe de ventas', tecla: teclaMapa('reportes', 'Alt+Z'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalInforme() },
        // T-PC4-05 (RF-76, HU-19): sin tecla; solo Dueño (RN-21: la ruta está vedada al Cajero).
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'informe-control', texto: 'Informe de control', deshabilitado: !conOSinTurno, onElegir: () => modales.abrirInformeControl() }]),
        // T-PC5-06 (RF-22, RN-26, HU-12): sin tecla; solo Dueño (las rutas están vedadas al Cajero).
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'rentabilidad', texto: 'Rentabilidad', deshabilitado: !conOSinTurno, onElegir: () => modales.abrirRentabilidad() }]),
        // T-PC5-07 (RF-51, CP-15): sin tecla; solo Dueño (las rutas están vedadas al Cajero).
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'mermas', texto: 'Mermas y consumo', deshabilitado: !conOSinTurno, onElegir: () => modales.abrirMermas() }]),
        // T-PC5-10 (RF-82, RN-24, HU-23): sin tecla; solo Dueño; no necesita turno.
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'asistente', texto: 'Asistente', deshabilitado: false, onElegir: () => modales.abrirAsistente() }]),
        { id: 'etiquetas', texto: 'Etiquetas', tecla: teclaMapa('etiquetas', 'Alt+E'), deshabilitado: !conOSinTurno, onElegir: () => modales.abrirModalEtiquetas() },
        { id: 'ayuda', texto: 'Ayuda', tecla: teclaMapa('ayuda', 'H'), onElegir: () => (modales.ayudaAbierta = true) },
      ],
    },
  ])
  const gruposGestion: GrupoMenuCaja[] = $derived([
    {
      titulo: 'Gestión',
      items: [
        { id: 'clientes', texto: 'Clientes', href: '#/clientes' },
        { id: 'productos', texto: 'Productos', href: '#/productos' },
        // T-PC5-01 (RN-21): Ofertas está vedada al Cajero; sin tecla (decisión 1 del Dueño).
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'ofertas', texto: 'Ofertas', href: '#/ofertas' }]),
        // RN-21: Compras y proveedores están vedados al Cajero.
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'compras', texto: 'Compras', href: '#/compras' }]),
        // T-DIS-06, decisión 4 del Dueño: también desde el menú (además del aviso y el indicador).
        { id: 'cobros-recibidos', texto: 'Cobros recibidos', href: '#/cobros-recibidos' },
        { id: 'facturacion-pendiente', texto: 'Facturación pendiente', href: '#/facturacion-pendiente' },
        // T-PC5-08 (RF-89): la Conciliación del mes es solo del Dueño.
        ...(operador.estado.rol === 'CAJERO' ? [] : [{ id: 'conciliacion', texto: 'Conciliación', href: '#/conciliacion' }]),
        { id: 'configuracion', texto: 'Configuración', href: '#/configuracion' },
      ],
    },
    // Salieron de la pantalla de caja (T-DIS-05: el lienzo no tiene la fila de enlaces bajo la barra).
    {
      titulo: 'Ayuda',
      items: [
        { id: 'prueba-ram', texto: 'Prueba de memoria', href: '#/prueba-ram' },
        { id: 'prueba-teclas', texto: 'Prueba de teclas', href: '#/prueba-teclas' },
      ],
    },
  ])
  // Panel de teclas (lienzo CajaTeclas, T-DIS-05): las 15 acciones del lienzo y, al final, las de hoy que no
  // tienen otro lugar a la vista (elegir línea, multiplicar, buscar por referencia).
  const filasTeclas = $derived([
    { tecla: teclaMapa('retiro', 'R'), accion: 'Retiro' },
    { tecla: teclaMapa('ingreso_valores', 'Alt+I'), accion: 'Ingreso' },
    { tecla: teclaMapa('pago_proveedores', 'Y'), accion: 'Pago a proveedor' },
    { tecla: teclaMapa('cierre_x', 'X'), accion: 'Cierre X' },
    { tecla: teclaMapa('cierre_z', 'Z'), accion: 'Cierre Z' },
    { tecla: teclaMapa('declaracion_caja', 'F2'), accion: 'Declaración' },
    { tecla: teclaMapa('abrir_cajon', 'G'), accion: 'Abrir cajón' },
    { tecla: teclaMapa('reimprimir_ultimo', 'Alt+P'), accion: 'Reimprimir último' },
    { tecla: teclaMapa('consultar_precio', 'V'), accion: 'Consultar precio' },
    { tecla: teclaCobroCC, accion: 'Cobro de cuenta' },
    { tecla: teclaConsultarVentas, accion: 'Consultar ventas' },
    { tecla: teclaMapa('cancelar_ticket', 'F11'), accion: 'Cancelar ticket' },
    { tecla: teclaMapa('recargo', 'E'), accion: 'Recargo' },
    { tecla: teclaMapa('descuento', 'D'), accion: 'Descuento' },
    { tecla: teclaEspera, accion: 'Ver en espera' },
  ])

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
      cobroMedioCambiable: modalCobroRef?.medioCambiable() ?? false,
      enCampoTexto: cobro.enCampoTexto,
      enRafaga: esDeRafaga(ev),
      pinAbierto: ventanaPin.abierta,
    })
    if (accion === 'ninguna') return
    ev.preventDefault()
    if (ops.operandoEspera && !modales.abierto) return
    despachar(accion, ev)
  }

</script>

<svelte:window
  onkeydown={alTeclear}
  onkeydowncapture={(ev) => teclasVisibles.alPresionar(ev)}
  onkeyup={(ev) => teclasVisibles.alSoltar(ev)}
  onblur={() => teclasVisibles.alPerderFoco()}
/>

<div class="caja aro-foco flex h-screen flex-col bg-fondo font-caja text-tinta {teclasVisibles.estado.visible ? 'con-teclas' : 'sin-teclas'}">

<CajaCabecera
  nombre={sesion.dispositivo?.nombre ?? ''}
  {modo}
  conexion={conexion.estado}
  turno={turno.estado.carga === 'abierto' ? turno.estado.turno : null}
  teclasFijas={teclasVisibles.estado.fijo}
  teclasVisibles={teclasVisibles.estado.visible}
  {gruposCaja}
  {gruposGestion}
  operador={operador.operador}
  teclaOperador={teclaOperadorTexto}
  notas={vistaNotas === 'boton' ? notasBanda.length : 0}
  onAbrirNotas={() => modales.abrirNotas()}
  onCambiarOperador={() => modales.abrirOperador()}
  onSalirOperador={salirOperador}
  onAlternarTeclas={() => teclasVisibles.alternar()}
  onMenuCerrado={enfocarCampo}
/>

{#if teclasVisibles.estado.visible}
  <PanelTeclas filas={filasTeclas} />
{/if}

<section
  class="mx-auto flex min-h-0 w-full flex-1 flex-col px-[1em] {turno.estado.carga === 'abierto'
    ? 'overflow-hidden py-[1em]'
    : 'max-w-4xl overflow-y-auto pt-4 pb-10'}"
>
  {#if teclado.estado.carga === 'error'}
    <div class="mt-4 flex items-center justify-between gap-3 rounded-lg bg-error-fondo px-4 py-3 text-error-texto" role="alert">
      <span class="text-lg font-medium">{teclado.estado.error}</span>
      <button type="button" class="rounded-lg px-3 py-2 underline" tabindex="-1" onclick={() => void teclado.cargar()}>Reintentar</button>
    </div>
  {/if}

  <!-- Con el turno abierto el aviso va dentro de la columna del ticket, bajo el campo (lienzo, T-DIS-05). -->
  {#snippet avisos(sinMargen: boolean)}
    <CajaAvisos
      {sinMargen}
      modalAbierto={modales.abierto}
      codigoInexistente={ticket.estado.codigoInexistente}
      avisosImpresora={impresora.estado.avisos}
      qrPagados={cobroQR.estado.pagados}
      qrSinVenta={cobroQR.estado.sinVenta}
      qrNoCobrado={cobro.noCobradoQR}
      {resumenTope}
      turnoId={turno.estado.turno?.id ?? null}
      mensajeReimpresion={impresora.estado.mensaje}
      avisoCaja={avisoActivo}
      sinPermiso={operador.estado.sinPermiso}
      nota={vistaNotas === 'banda' ? { notas: notasBanda, error: notasTurno.estado.errorMarcar } : null}
      avisosSalud={saludCaja.avisos}
      onVerAvisosSalud={() => modales.abrirAvisosSalud()}
      onCerrarSalud={() => { saludCaja.descartar(); enfocarCampo() }}
      onHechaNota={(id) => void notasTurno.marcar(id)}
      onVerNotas={() => modales.abrirNotas()}
      onCerrarNota={() => notasTurno.cerrarBanda()}
      onCerrarErrorNota={() => notasTurno.limpiarErrorMarcar()}
      onCambiarOperador={() => modales.abrirOperador()}
      onCerrarSinPermiso={() => { operador.cerrarSinPermiso(); enfocarCampo() }}
      onCrearProducto={entrada.abrirModalRapido}
      onDescartarCodigo={entrada.limpiarTodoEntrada}
      onCerrarImpresora={(objeto) => impresora.cerrarAviso(objeto)}
      onEntendidoQR={(id) => void cobro.entenderPagoQR(id)}
      onCerrarNoCobrado={() => (cobro.noCobradoQR = null)}
      onCerrarAvisoCaja={cerrarAvisoActivo}
    />
  {/snippet}
  {#if turno.estado.carga !== 'abierto'}{@render avisos(false)}{/if}

  {#if turno.estado.carga === 'abierto' && turno.estado.turno}
    {@const venta = ticket.estado.venta}
    {@const items = venta?.items ?? []}

    <div class="grid min-h-0 flex-1 grid-cols-1 gap-[1em] md:grid-cols-[minmax(0,1fr)_34.25em]">
      <CajaColumnaProductos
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
        mostrarCobros={tieneCobrosMonitoreados}
        {cobrosPendientes}
        cobrosResaltados={cobrosRecibidos.estado.resaltados.length}
        cobrosDeshabilitado={modales.abierto}
        onAbrirCobros={modales.abrirCobrosRecibidos}
      >
        {#snippet cabecera()}
        <!-- Fila del campo y «Buscar»: la búsqueda se superpone a la celda del campo (PanelBusqueda). -->
        <div class="relative grid shrink-0 grid-cols-[minmax(0,1fr)_auto] gap-x-[0.5em]">
          <label class="sr-only" for="campo-codigo">Código</label>
          <div
            class="relative col-start-1 row-start-1 flex min-h-[4em] min-w-0 items-center gap-[0.75em] rounded-[12px] border-[2.5px] bg-superficie px-[1em] {busquedaAbierta
              ? 'invisible'
              : ''} {ticket.estado.codigoInexistente !== null
              ? 'border-error shadow-[0_0_0_4px_var(--color-error-halo)]'
              : 'border-foco shadow-[0_0_0_4px_var(--color-foco-halo)]'}"
            data-testid="campo-codigo-caja"
            data-error={ticket.estado.codigoInexistente !== null ? 'true' : 'false'}
          >
            <span class="text-[0.8em] font-bold uppercase tracking-[0.05em] text-tinta-2" aria-hidden="true">Código</span>
            <div class="relative min-w-0 flex-1">
              {#if ticket.estado.multiplicador > 1}
                <span
                  class="absolute top-1/2 left-[0.5em] z-10 -translate-y-1/2 rounded-[8px] bg-tinta px-[0.6em] py-[0.15em] text-[1.25em] font-bold text-white"
                  data-testid="multiplicador-activo"
                >
                  {ticket.estado.multiplicador}×
                </span>
              {/if}
              <input
                id="campo-codigo"
                bind:this={campoCodigo}
                value={entrada.entradaCodigo}
                onkeydown={entrada.alTeclearCodigo}
                oninput={entrada.alEditarCodigo}
                class="sin-aro h-[2.4em] w-full min-w-0 border-0 bg-transparent text-[1.5em] outline-none focus:outline-none {ticket.estado.codigoInexistente !== null
                  ? 'placeholder:text-tinta'
                  : 'placeholder:text-tinta-3'} {ticket.estado.multiplicador > 1 ? 'pl-[2.6em]' : ''}"
                type="text"
                inputmode="decimal"
                autocomplete="off"
                spellcheck="false"
                placeholder={ticket.estado.codigoInexistente ?? 'Escaneá o escribí un código'}
              />
            </div>
          </div>
          <button
            type="button"
            class="col-start-2 row-start-1 flex min-h-[4em] shrink-0 items-center gap-[0.5em] rounded-[12px] border border-borde bg-superficie px-[1.1em] font-semibold text-tinta {busquedaAbierta ? '' : 'hover:bg-superficie-2'} disabled:cursor-not-allowed disabled:opacity-40"
            data-testid="boton-buscar-nombre"
            tabindex="-1"
            disabled={modales.abierto || ops.operandoEspera}
            onmousedown={(ev) => ev.preventDefault()}
            onclick={busq.abrirBusquedaPorNombre}
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><circle cx="11" cy="11" r="7"></circle><path d="M20 20l-4-4"></path></svg>
            <span>Buscar</span>
            <kbd>{teclaMapa('buscar_articulo', 'A')}</kbd>
          </button>

          {#if busquedaAbierta}
            <PanelBusqueda
              bind:this={panelBusqueda}
              estado={buscador.estado}
              onEscribir={(texto) => buscador.escribir(texto)}
              onElegir={(i) => void busq.elegirResultadoPorIndice(i)}
              {verStock}
              onAlternarStock={alternarStock}
            />
          {/if}
        </div>

        {#if ticket.estado.error && !modales.abierto && !operador.estado.sinPermiso}
          <AvisoGestion tono="error" texto={ticket.estado.error} testid="aviso-ticket-error" />
        {/if}

        {@render avisos(true)}
        {/snippet}
        {#snippet cruzada()}
          {#if tarjetaCruzada !== null}
            <TarjetaCruzada texto={tarjetaCruzada.texto} bloqueada={cruzadaBloqueada} onAgregar={() => void agregarCruzada()} onCerrar={cerrarCruzada} />
          {/if}
        {/snippet}
      </CajaColumnaProductos>

      <div class="flex min-h-0 min-w-0 flex-col">
        <div class="flex min-h-0 flex-1 flex-col">
          <CajaTicket
            {items}
            {venta}
            seleccionadoId={ticket.estado.seleccionManual ? ticket.estado.itemSeleccionadoId : null}
            enviando={ticket.estado.enviando}
            {teclaCliente}
            {teclaBorrar}
            {vencidoCliente}
            onCambiarCliente={ops.abrirModalCliente}
            onSeleccionarItem={(id) => {
              ticket.seleccionarItem(id)
              enfocarCampo()
            }}
            onQuitarItem={(id) => void quitarFila(id)}
            onSumarItem={(id) => {
              if (modales.abierto || ops.operandoEspera) return
              void ticket.sumarItem(id).then(() => enfocarCampo())
            }}
            onRestarItem={(id) => {
              // Igual que Supr: una unidad menos y, con una sola, quita la fila (D6).
              if (modales.abierto || ops.operandoEspera) return
              ticket.seleccionarItem(id)
              void ticket.suprimirSeleccionado().then(() => enfocarCampo())
            }}
            ultimaVenta={modales.ultimaVentaAviso}
            onReimprimirUltima={() => void impresora.reimprimirUltimo()}
            teclaReimprimir={teclaMapa('reimprimir_ultimo', 'Alt+P')}
          />
        </div>

        <CajaAccionesTicket
          {venta}
          enviando={ticket.estado.enviando}
          {fiadoHabilitado}
          cantidadEspera={espera.estado.cantidad}
          {teclaCliente}
          {teclaFactura}
          teclaEspera={teclaEsperaF3}
          teclaVerEspera={teclaEspera}
          onAlternarFactura={() => void ops.alternarFacturaTicket()}
          onAsignarCliente={ops.abrirModalCliente}
          onEspera={alPulsarEspera}
          onVerEspera={ops.abrirEspera}
          onAjuste={ops.abrirModalAjuste}
          onCancelarTicket={() => void ops.iniciarCancelacionTicket()}
          onSenaEnvase={ops.abrirModalSenaEnvase}
          onMenuCerrado={enfocarCampo}
        />

        <CajaCobrar {venta} enviando={ticket.estado.enviando} {teclaCobrar} onCobrar={() => void cobro.abrirModalCobro()} />
      </div>
    </div>
  {:else if turno.estado.carga === 'sin_turno'}
    <CajaSinTurno
      mostrarCobros={tieneCobrosMonitoreados}
      cobros={cobrosRecibidos.estado.cobros}
      cuentas={cobrosRecibidos.estado.cuentas}
      resaltados={cobrosRecibidos.estado.resaltados}
      cargando={cobrosRecibidos.estado.cargando}
      actualizando={cobrosRecibidos.estado.actualizando}
      error={cobrosRecibidos.estado.error}
      onAbrirTurno={ops.abrirModalFondo}
      onActualizar={() => void cobrosRecibidos.actualizar()}
      notasPendientes={notasTurno.estado.pendientes.length}
      facturasPendientes={facturacionPendiente.alertas}
      pagosPorVencer={operador.estado.rol === 'DUENO' ? pagosAvisos.cantidad : 0}
      onAbrirNotas={() => modales.abrirNotas()}
    />
  {:else if turno.estado.carga === 'error'}
    <div class="mt-10 text-center">
      <p class="text-xl text-error">No se pudo saber si la caja está abierta.</p>
      <button type="button" class="mt-4 rounded-lg px-4 py-3 text-lg underline" tabindex="-1" onclick={() => void turno.cargar()}>
        Reintentar (Enter)
      </button>
    </div>
  {:else}
    <p class="mt-10 text-center text-lg text-tinta-2">Cargando…</p>
  {/if}

  <!-- El lienzo no dibuja la fila «H Ayuda · Pruebas»: la ayuda está en «Caja y cierres» y las pruebas en Gestión. -->
  {#if teclaAyuda}<p class="sr-only" data-testid="pie-caja">{teclaAyuda} Ayuda</p>{/if}
</section>
</div>

{#if modales.cobrosRecibidosAbierto}
  <VentanaCobrosRecibidos
    cobros={cobrosRecibidos.estado.cobros}
    cuentas={cobrosRecibidos.estado.cuentas}
    resaltados={cobrosRecibidos.estado.resaltados}
    cargando={cobrosRecibidos.estado.cargando}
    actualizando={cobrosRecibidos.estado.actualizando}
    error={cobrosRecibidos.estado.error}
    onActualizar={() => void cobrosRecibidos.actualizar()}
    onRecargar={() => cobrosRecibidos.cargar()}
    onCerrar={modales.cerrarCobrosRecibidos}
  />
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
    hayTicketActual={(ticket.estado.venta?.items.length ?? 0) > 0}
    onGuardarActual={() =>
      // Guarda el ticket en curso (como F3) y deja el modal abierto con la lista al día (T-DIS-04, integración).
      void ops.pausarTicket().then(() => (espera.estado.abierto ? espera.cargar() : undefined))}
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
    onAsignar={(id) => void ops.asignarClienteATicket(id).then(volverAlCobroFiado)}
    onCerrar={cerrarCliente}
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
    onOtroMedio={() => void cobro.abrirModalCobro()}
  />
{:else if esperaQR && esperaQR.medio === 'POINT' && botonesDe(esperaQR).length > 0}
  <EsperaPoint
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    cuenta={cobro.cuentas.find((c) => c.id === esperaQR.cuentaCobroId) ?? null}
    cuentas={cobro.cuentas}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onOtroMedio={() => void cobro.abrirModalCobro()}
  />
{:else if esperaQR && botonesDe(esperaQR).length > 0}
  <EsperaQR
    cobro={esperaQR}
    restoCentavos={cobro.restoTrasTramo(esperaQR)}
    cuentas={cobro.cuentas}
    enviando={cobro.operandoQR}
    error={cobro.errorQR}
    onAccion={(b) => void cobro.accionQR(b)}
    onOtroMedio={() => void cobro.abrirModalCobro()}
  />
{/if}

{#if modales.cancelarAbierto}
  <ModalCancelarTicket
    bind:this={modalCancelarRef}
    articulos={resumenArticulos(ticket.estado.venta?.items ?? []).articulos}
    totalCentavos={ticket.estado.venta?.totalFinalCentavos ?? 0}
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
    onCerrar={() => (modales.ayudaAbierta = false)}
  />
{/if}

{#if modales.modalCaja === 'retiro' || modales.modalCaja === 'ingreso'}
  <!-- T-DIS-04 tanda 0: un solo modal con pestañas Retiro / Ingreso; R y Alt+I eligen la pestaña inicial. -->
  <ModalMovimientoCaja
    bind:this={modalCajaRef}
    tipoInicial={modales.modalCaja === 'retiro' ? 'RETIRO' : 'INGRESO'}
    onHecho={() => (modales.modalCaja = null)}
    onEnviandoChange={(v) => (modales.operandoCaja = v)}
    onCerrar={modales.cerrarModalCaja}
  />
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
    onLimpiarError={() => ticket.limpiarEntrada()}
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
      onLimpiarError={() => ticket.limpiarEntrada()}
    />
  {/key}
{/if}

{#if modales.informeAbierto}
  <ModalInformeVentas bind:this={modalInformeRef} onCerrar={modales.cerrarModalInforme} />
{/if}

{#if modales.informeControlAbierto}
  <ModalInformeControl bind:this={modalInformeControlRef} onCerrar={modales.cerrarInformeControl} />
{/if}

{#if modales.rentabilidadAbierto}
  <ModalRentabilidad
    bind:this={modalRentabilidadRef}
    onCerrar={modales.cerrarRentabilidad}
    onCargarComisiones={cargarComisionesDesdeRentabilidad}
  />
{/if}

{#if modales.mermasAbierto}
  <ModalMermas
    bind:this={modalMermasRef}
    onCerrar={modales.cerrarMermas}
    onDarDeBaja={modales.abrirMermaBaja}
    destacadoId={modales.mermasDestacado}
    onHecha={modales.soltarMermasDestacado}
  />
{/if}

{#if modales.mermaBajaAbierta}
  <ModalMermaBaja bind:this={modalMermaBajaRef} onVolver={() => modales.volverAlListado()} onHecha={(baja) => modales.volverAlListado(baja.id)} />
{/if}

{#if modales.asistenteAbierto}
  <ModalAsistente bind:this={modalAsistenteRef} onCerrar={modales.cerrarAsistente} onIrAConfiguracion={irAConfiguracionDesdeAsistente} onVerEtiquetas={() => { modales.cerrarAsistente(); modales.abrirModalEtiquetas() }} onIr={irDesdeAsistente} />
{/if}

{#if modales.operadorAbierto}
  <ModalOperador bind:this={modalOperadorRef} onCerrar={modales.cerrarOperador} />
{/if}

{#if modales.notasAbierto}
  <ModalNotas bind:this={modalNotasRef} onCerrar={modales.cerrarNotas} />
{/if}

{#if modales.avisosSaludAbierto}
  <ModalAvisos avisos={saludCaja.avisos} onCerrar={modales.cerrarAvisosSalud} />
{/if}

{#if modales.etiquetasAbierto}
  <ModalEtiquetas bind:this={modalEtiquetasRef} onCerrar={modales.cerrarModalEtiquetas} />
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
