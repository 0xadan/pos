<script lang="ts">
  // Vista de caja (T-PC1-09 apertura de turno; T-PC1-10 ticket en curso,
  // escaneo, multiplicador N*, genéricos 01–09, alta rápida CP-02, ↑/↓ y Supr;
  // T-PC1-11 modos de teclado, mapa de atajos, ayuda H y lector por velocidad;
  // T-PC1-13 resultados de la búsqueda A/M/B y consultor de precios V).
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import IndicadorModo from '../components/IndicadorModo.svelte'
  import ModalAyuda from '../components/ModalAyuda.svelte'
  import ModalConsultor from '../components/ModalConsultor.svelte'
  import ModalEspera from '../components/ModalEspera.svelte'
  import ModalFondoFijo from '../components/ModalFondoFijo.svelte'
  import ModalGenericoImporte from '../components/ModalGenericoImporte.svelte'
  import ModalPesable from '../components/ModalPesable.svelte'
  import ModalProductoRapido from '../components/ModalProductoRapido.svelte'
  import PanelBusqueda from '../components/PanelBusqueda.svelte'
  import PanelGenericos from '../components/PanelGenericos.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { mensajeConsultor, type FilaBusqueda, type OrigenConsulta, type ProductoConsultado, type TipoBusqueda } from '../lib/busqueda'
  import { crearColaSerial } from '../lib/colaSerial'
  import { formatearCantidadEntera, formatearKg, formatearPantalla, parsearCentavos, parsearMultiplicador } from '../lib/dinero'
  import type { ProductoPanel } from '../lib/panel'
  import type { CategoriaActiva, PedidoAgregarPesable } from '../lib/ticket'
  import { busqueda as buscador, clienteBusqueda } from '../stores/busqueda.svelte'
  import { conexion } from '../stores/conexion.svelte'
  import { espera } from '../stores/espera.svelte'
  import { panel } from '../stores/panel.svelte'
  import { sesion } from '../stores/sesion.svelte'
  import { clienteTicket, ticket } from '../stores/ticket.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { turno } from '../stores/turno.svelte'
  import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'
  import { accionCaja, esCaracterCodigoValido, filtrarEntradaCodigo, parsearEntradaCodigo, pestanaDeAccion } from '../teclado/caja'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { esDeRafaga, instalarLector } from '../teclado/lectorDom'
  import { accionPara, filasAyuda, filasFijas, idDeEvento, teclaDe } from '../teclado/mapa'
  import { AVISO_MODAL, type DestinoLectura, destinoLectura, entradaParaLectura, modoDe, type TipoModal } from '../teclado/modos'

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

  const audio = crearAudioWeb()

  const modalAbierto = $derived(
    modalFondoAbierto ||
      genericoPendiente !== null ||
      pesablePendiente !== null ||
      modalRapidoAbierto ||
      ayudaAbierta ||
      consultorAbierto ||
      esperaAbierta,
  )
  const tipoModal: TipoModal | null = $derived(
    modalRapidoAbierto
      ? 'campo_codigo'
      : consultorAbierto
        ? 'consultor'
        : pesablePendiente !== null
          ? 'pesable'
          : modalFondoAbierto || genericoPendiente !== null || ayudaAbierta || esperaAbierta
            ? 'ignorar'
            : null,
  )
  const modo = $derived(modoDe({ modal: tipoModal, busqueda: busquedaAbierta }))
  const teclaAyuda = $derived(teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'ayuda') : null)
  const teclaEspera = $derived(teclado.estado.mapa ? (teclaDe(teclado.estado.mapa, 'ver_espera') ?? 'Q') : 'Q')
  const filas = $derived(teclado.estado.config ? filasAyuda(teclado.estado.config.atajos, ACCIONES_IMPLEMENTADAS) : [])
  const fijas = $derived(teclado.estado.config ? filasFijas(teclado.estado.config.fijas) : [])
  const enviandoModal = $derived(turno.estado.enviando || ticket.estado.enviando || espera.estado.enviando || operandoEspera)
  const avisoActivo = $derived(avisoCaja ?? ticket.estado.aviso)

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

  onMount(() => {
    void turno.cargar()
    void teclado.cargar()
    if (turno.estado.carga === 'abierto') {
      void ticket.cargar()
      void panel.cargar()
      void espera.cargar()
    }
    return instalarLector<DestinoLectura>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      // El destino se fija con el modo en que arrancó la ráfaga: si su primera
      // letra abrió la Búsqueda o cerró la ayuda, la lectura entera va adonde
      // iba (hallazgo 1).
      contexto: () => destinoLectura({ modal: tipoModal, busqueda: busquedaAbierta, turno: turno.estado.carga }),
      alLeer,
    })
  })

  // Si el mapa no cargó, se reintenta cuando vuelve la conexión en vivo.
  let conexionPrevia = conexion.estado
  $effect(() => {
    const e = conexion.estado
    if (e === 'conectado' && conexionPrevia !== 'conectado' && teclado.estado.carga === 'error') void teclado.cargar()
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
    return modalFondoAbierto || genericoPendiente !== null || pesablePendiente !== null || modalRapidoAbierto || ayudaAbierta
  }

  /** Quita la letra de consultar_precio del principio de una lectura que abrió el consultor. */
  function sinTeclaConsultor(codigo: string): string {
    const tecla = teclado.estado.mapa ? teclaDe(teclado.estado.mapa, 'consultar_precio') : null
    if (tecla !== null && tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla) return codigo.slice(1)
    return codigo
  }

  // Destino de cada lectura según el modo en que arrancó (RN-15, CP-37, CP-38).
  function alLeer(codigo: string, d: DestinoLectura): void {
    // Protección ADR 0013: si la 1ª tecla de la ráfaga abrió Q o H, se ignora toda la lectura.
    if (esperaAbierta || ayudaAbierta) {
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
    if (d.tipo === 'campo_codigo') {
      // Mientras se confirma el alta, la lectura no se pierde en silencio (hallazgo 11).
      if (!modalRapidoAbierto || ticket.estado.enviando) {
        audio.error()
        mostrarAvisoLector(TXT_ESPERA)
        return
      }
      rapidoCodigo = codigo
      rapidoError = null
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

  function cancelarModalActivo(): void {
    if (ayudaAbierta) ayudaAbierta = false
    else if (consultorAbierto) cerrarConsultor()
    else if (esperaAbierta) cerrarEspera()
    else if (modalFondoAbierto) cerrarModalFondo()
    else if (genericoPendiente !== null) cerrarModalGenerico()
    else if (pesablePendiente !== null) cerrarModalPesable()
    else if (modalRapidoAbierto) cerrarModalRapido()
  }

  async function confirmarModalActivo(): Promise<void> {
    if (ayudaAbierta) ayudaAbierta = false
    else if (consultorAbierto) await consultarPrecio(consultorCodigo, 'teclado')
    else if (esperaAbierta) await retomarTicket()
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
    else if (accion === 'no_disponible') avisoCaja = TXT_NO_DISPONIBLE
  }
</script>

<svelte:window onkeydown={alTeclear} />

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
    <IndicadorModo {modo} />
  </div>
  <div class="flex items-center gap-4">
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

  {#if avisoActivo}
    <div class="mt-4" role="alert">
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
                  <tr
                    data-testid="ticket-item"
                    data-seleccionado={seleccionado ? 'true' : 'false'}
                    class="cursor-pointer border-b {seleccionado ? 'bg-amber-100 font-semibold' : 'hover:bg-slate-50'}"
                    onclick={() => {
                      ticket.seleccionarItem(it.id)
                      enfocarCampo()
                    }}
                  >
                    <td class="px-4 py-2.5">
                      {it.descripcion}
                      {#if it.unidadesPorPack > 1}
                        <span class="ml-1 text-sm font-normal text-slate-500">(pack ×{it.unidadesPorPack})</span>
                      {/if}
                    </td>
                    <td class="px-4 py-2.5 text-right">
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
                    <td class="px-4 py-2.5 text-right font-bold">{formatearPantalla(it.importeCentavos)}</td>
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
          </div>
        </div>

        <p class="mt-3 text-center text-sm text-slate-500">
          ↑ ↓ seleccionar línea · Supr borrar unidad · N* multiplicar · Alt+1..5 panel · Esc limpiar
        </p>
      </div>

      <div class="min-w-0">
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

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
