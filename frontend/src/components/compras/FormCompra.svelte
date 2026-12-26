<script lang="ts">
  // Cargar compra (RF-65, CP-32, RN-15; lienzo «desde cero» Q-Cargar-compra y Q-Factura-repetida): los productos a la
  // izquierda y, a la derecha, los impuestos de la boleta, el total y el pago. Sin la casilla «Actualizar el costo»: RF-65 lo actualiza siempre (6.7). El borrador vive en stores/compra para
  // no perderse al cambiar de pestaña ni al salir a la caja. Los importes son vista previa: el backend
  // calcula al guardar. Plan T-PC1-21, tanda C. T-PC5-09, tanda 4 (CompraNuevaAlertas, CompraGuardadaAlertas): vista
  // previa de las alertas de costo por línea (`revisar-costos`, sin «Cambiar precio») y, al guardar, la compra
  // guardada con sus alertas en el detalle.
  import { onMount, tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { esErrorDePedidoElegido } from '../../lib/agendaVista'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import SelectorPedido from './SelectorPedido.svelte'
  import {
    agregarLinea,
    aplicarFinales,
    aplicarPrecioFinal,
    armarLinea,
    cambiarIvaLinea,
    costoNetoUnitario,
    descuentoDe,
    desgloseBorrador,
    tienePrecioProveedor,
    esLaMismaCompra,
    ivaDeLinea,
    lineaConPrecioProveedor,
    lineasRevision,
    pedidoCompra,
    pedidoImpuestos,
    precioProveedorDe,
    quitarLinea,
    totalConDescuento,
    type Borrador,
    type CamposLinea,
    type LineaBorrador,
  } from '../../lib/compra'
  import { crearClienteCostoImpuestos, OPCIONES_IVA } from '../../lib/costoImpuestos'
  import { pbAEntrada, puedeSumarImpuestos } from '../../lib/formProducto'
  import {
    impuestosDesdePreferencia,
    lineaDeImpuestos,
    MENSAJE_NO_RECORDO,
    MENSAJE_OTROS,
    preferenciaDeImpuestos,
    type ImpuestosBoleta,
  } from '../../lib/impuestosBoleta'
  import { textoVariacion } from '../../lib/boletaVista'
  import type { ClienteCompras, Compra, RevisionCosto } from '../../lib/comprasApi'
  import { alertaVisible, alertasDesdeRevisiones, textoPrecioSugerido } from '../../lib/costoVista'
  import { costoUnitarioDePack, centavosAEntrada, formatearCantidadEntera, formatearPantalla, importeLinea, parsearCentavos } from '../../lib/dinero'
  import type { ClienteEAN } from '../../lib/ean'
  import type { Categoria, ClienteProductos, Producto } from '../../lib/productosApi'
  import { crearClienteProveedores, type FichaProveedor } from '../../lib/proveedores'
  import { hrefGestion } from '../../lib/gestion'
  import { textoCantidadCampo } from '../../lib/reposicionVista'
  import { fechaDiaMes } from '../../lib/comprasVista'
  import { compraPrecargada, recordarCompraGuardada, reiniciarCompra } from '../../stores/compra.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import FranjaImpuestos from '../costo/FranjaImpuestos.svelte'
  import PagoDeCompra from './PagoDeCompra.svelte'
  import { hoyAR } from './fecha'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import FormProducto from '../productos/FormProducto.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import { mensajeError } from './errores'
  import VenceDeCompra from './VenceDeCompra.svelte'
  import { guardarVencimientos } from '../../lib/vencimientosCompra'
  import { fechaVence } from '../../lib/vencimiento'

  interface Props {
    borrador: Borrador
    /** Hay un modal: la vista deja inerte el fondo. */
    modalAbierto?: boolean
    proveedores: FichaProveedor[]
    categorias: Categoria[]
    comprasApi: ClienteCompras
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    productosApi: ClienteProductos
    eanApi: ClienteEAN
    /** Arranca un borrador nuevo (compra guardada o descartada). */
    alGuardar: () => void
    alAbrirAlta: () => void
  }
  let {
    borrador = $bindable(),
    modalAbierto = $bindable(false),
    proveedores,
    categorias,
    comprasApi,
    reposicionApi,
    productosApi,
    eanApi,
    alGuardar,
    alAbrirAlta,
  }: Props = $props()

  const CAMPOS_VACIOS: CamposLinea = { modo: 'UNIDAD', cantidad: '', costo: '', unidadesPorPack: '' }

  let busqueda = $state('')
  let resultados = $state<Producto[]>([])
  let elegido = $state<Producto | null>(null)
  let campos = $state<CamposLinea>({ ...CAMPOS_VACIOS })
  let venceEl = $state('')
  let codigoDesconocido = $state<string | null>(null)
  let sinResultados = $state(false)
  let codigoAlta = $state<string | null>(null)
  // Número repetido (RF-65): vale mientras no se cambie el número ni el proveedor.
  let repetido = $state<{ mensaje: string; numero: string; proveedorId: number | null; otra: Compra | null } | null>(null)
  const repetidoVisible = $derived(repetido !== null && repetido.numero === borrador.numero && repetido.proveedorId === borrador.proveedorId ? repetido : null)
  // La última línea que se sumó queda resaltada.
  let ultimaId = $state<number | null>(null)
  // Avisos de costo que ya se mandaron «a después de guardar».
  let costoVisto = $state<number[]>([])
  let guardando = $state(false)
  // La clave ya se usó para otra compra: decide la persona.
  let conflicto = $state(false)
  // Producto creado en el alta cuyo código falló: se elige al cerrar.
  let creado: Producto | null = null
  let error = $state<string | null>(null)
  // Sube cuando el backend rechaza el pedido elegido: el selector recarga y vuelve a «Sin pedido».
  let fallaPedido = $state(0)
  let consulta = 0
  // Vista previa de las alertas de costo (HU-20): la revisión de cada producto de las líneas, por `producto_id`.
  let revisiones = $state<Record<number, RevisionCosto>>({})
  let pedidoRevision = 0
  // Un intento de guardar terminó sin respuesta: el próximo 200 puede ser la repetición de ese envío (AdD 2).
  let envioIncierto = false

  // Impuestos de la boleta (RF-92): el cálculo es del backend; el estado de «calculando» apaga Guardar y Agregar.
  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const puedeSumar = $derived(puedeSumarImpuestos(operador.estado.rol))
  let calculo = $state<{ fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }>({ fase: 'inactivo', mensaje: null })
  let pedidoCalculo = 0
  let agregando = $state(false)

  let campoBusqueda = $state<HTMLInputElement>()
  let campoCantidad = $state<HTMLInputElement>()
  let form = $state<ReturnType<typeof FormProducto>>()

  const total = $derived(totalConDescuento(borrador))
  const descuento = $derived(descuentoDe(borrador))
  const pesable = $derived(elegido?.tipo === 'PESABLE')
  const unitarioPack = $derived.by(() => {
    const costo = parsearCentavos(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })

  // Cuando cambian las líneas (productos o costos) se pide la revisión; las respuestas viejas se descartan y, si
  // falla, no se muestra nada (el backend vuelve a calcular las alertas al guardar).
  $effect(() => {
    const cuerpo = lineasRevision(borrador)
    const mia = ++pedidoRevision
    if (cuerpo === null) {
      revisiones = {}
      return
    }
    comprasApi.revisarCostos(cuerpo).then(
      (r) => {
        if (mia === pedidoRevision) revisiones = Object.fromEntries(r.revisiones.map((x) => [x.productoId, x]))
      },
      () => {
        if (mia === pedidoRevision) revisiones = {}
      },
    )
  })

  $effect(() => {
    modalAbierto = codigoAlta !== null || confirmandoPrecarga || confirmandoDescartar
    return () => (modalAbierto = false)
  })

  const sumando = $derived(puedeSumar && borrador.impuestos.modo === 'SUMAR')
  /** Lo que la franja de impuestos todavía no llevó a la compra (o no se entiende): no se guarda ni se agrega con eso. */
  let bloqueoImpuestos = $state<string | null>(null)
  const conDatos = $derived(borrador.lineas.length > 0 || borrador.numero !== '' || borrador.proveedorId !== null)
  let confirmandoDescartar = $state(false)
  const calculoPendiente = $derived(calculo.fase !== 'inactivo' || agregando)

  /**
   * Recalcula el costo final de todas las líneas desde el precio que pasó el proveedor (nunca desde el final), con el
   * IVA de la boleta o el de cada producto. Cada pedido lleva un número: una respuesta vieja se descarta.
   */
  async function recalcular(): Promise<void> {
    const mio = ++pedidoCalculo
    const b = $state.snapshot(borrador)
    if (b.impuestos.modo === 'FINAL') {
      borrador = aplicarPrecioFinal(b)
      calculo = { fase: 'inactivo', mensaje: null }
      return
    }
    const p = pedidoImpuestos(b)
    if (p === null) {
      calculo = { fase: 'inactivo', mensaje: null }
      return
    }
    calculo = { fase: 'calculando', mensaje: null }
    try {
      const r = await costoApi.calcular(p.lineas)
      if (mio !== pedidoCalculo) return
      borrador = aplicarFinales($state.snapshot(borrador), p.productoIds, r)
      calculo = { fase: 'inactivo', mensaje: null }
    } catch (e) {
      if (mio !== pedidoCalculo) return
      calculo = { fase: 'error', mensaje: mensajeError(e) }
    }
  }

  function elegirProveedor(v: string): void {
    borrador.proveedorId = v === '' ? null : Number(v)
    if (!puedeSumar) return
    const f = proveedores.find((p) => p.id === borrador.proveedorId) ?? null
    borrador.impuestos = impuestosDesdePreferencia(f === null ? null : { costoSinImpuestos: f.costoSinImpuestos, ivaPb: f.ivaPb, otrosImpuestosPb: f.otrosImpuestosPb })
    void recalcular()
  }

  function aplicarImpuestos(i: ImpuestosBoleta): void {
    borrador.impuestos = i
    void recalcular()
  }

  function elegirIva(productoId: number, v: string): void {
    borrador = cambiarIvaLinea($state.snapshot(borrador), productoId, Number(v))
    void recalcular()
  }

  async function enfocarBusqueda(): Promise<void> {
    await tick()
    campoBusqueda?.focus()
  }

  /** Línea que se está cambiando: sigue en la compra hasta tocar «Guardar cambio». */
  let editandoId = $state<number | null>(null)

  async function editarLinea(l: LineaBorrador): Promise<void> {
    if (guardando || agregando) return
    error = null
    try {
      await elegir(await productosApi.ver(l.productoId))
    } catch (e) {
      error = mensajeError(e)
      return
    }
    editandoId = l.productoId
    campos = {
      modo: l.modo,
      cantidad: l.modo === 'PACK' ? String(l.packs ?? 1) : textoCantidadCampo(l.cantidadMilesimas, l.pesable ? 'PESABLE' : 'NORMAL'),
      costo: centavosAEntrada(precioProveedorDe(l)),
      unidadesPorPack: l.modo === 'PACK' ? String(l.unidadesPorPack) : '',
    }
    venceEl = l.venceEl ?? ''
  }

  function cancelarEdicion(): void {
    error = null
    elegido = null
    editandoId = null
  }

  // Compra con datos ya puestos (pedido que llegó, corrección, ficha del proveedor). Si hay otra a medio cargar, se pregunta.
  let avisoPrecarga = $state<string | null>(null)
  let confirmandoPrecarga = $state(false)

  async function tomarPrecarga(): Promise<void> {
    const c = compraPrecargada.actual
    compraPrecargada.actual = null
    confirmandoPrecarga = false
    if (c === null) return
    const pedidoId = c.borrador.pedidoId
    borrador = c.borrador
    avisoPrecarga = c.aviso
    // El selector de pedido se vacía al cambiar de proveedor: el pedido se pone después.
    await tick()
    borrador.pedidoId = pedidoId
  }

  async function elegir(p: Producto): Promise<void> {
    editandoId = null
    elegido = p
    campos = { ...CAMPOS_VACIOS }
    venceEl = ''
    resultados = []
    busqueda = ''
    await tick()
    campoCantidad?.focus()
  }

  async function buscar(): Promise<void> {
    const t = busqueda.trim()
    if (t === '') return
    const mia = ++consulta
    error = null
    codigoDesconocido = null
    sinResultados = false
    resultados = []
    elegido = null
    editandoId = null
    try {
      const r = await productosApi.listar({ texto: t })
      if (mia !== consulta) return
      if (r.length === 1) await elegir(r[0])
      else if (r.length > 1) resultados = r.slice(0, 20)
      else if (/^[0-9]{4,}$/.test(t)) codigoDesconocido = t
      else sinResultados = true
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  export function recibirLectura(codigo: string): void {
    busqueda = codigo
    void buscar()
  }

  export function recibirLecturaAlta(codigo: string): void {
    form?.recibirLectura(codigo)
  }

  export function altaAbierta(): boolean {
    return codigoAlta !== null
  }

  export function confirmacionAbierta(): boolean {
    return confirmandoPrecarga || confirmandoDescartar
  }

  function abrirAlta(): void {
    alAbrirAlta()
    codigoAlta = codigoDesconocido ?? ''
  }

  async function cerrarAlta(): Promise<void> {
    const p = creado
    if (p !== null) {
      productoCreado(p)
      return
    }
    codigoAlta = null
    await enfocarBusqueda()
  }

  function productoCreado(p: Producto): void {
    creado = null
    codigoAlta = null
    codigoDesconocido = null
    void elegir(p)
  }

  /** Sin código, el alta queda abierta para mostrar el error. */
  function alCrearEnAlta(p: Producto, conCodigo: boolean): void {
    if (conCodigo) productoCreado(p)
    else creado = p
  }

  /** La compra que ya tiene ese número, para poder abrirla; si no se encuentra, el aviso sale sin el botón. */
  async function buscarRepetida(mensaje: string): Promise<void> {
    const numero = borrador.numero
    const proveedorId = borrador.proveedorId
    repetido = { mensaje, numero, proveedorId, otra: null }
    try {
      const lista = await comprasApi.listar({ proveedorId })
      const otra = lista.find((c) => c.numeroComprobante === numero.trim() && c.anulada !== true) ?? null
      if (repetido !== null && repetido.numero === numero) repetido.otra = otra
    } catch {
      // Sin la lista, queda el mensaje del backend.
    }
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (elegido === null || guardando) return
    if (bloqueoImpuestos !== null) {
      error = bloqueoImpuestos
      return
    }
    error = null
    const l = armarLinea(elegido, campos)
    if (!l.ok) {
      error = l.error
      return
    }
    // Lo tipeado es el precio que pasó el proveedor; la línea guarda el final que calcula el backend (RF-92).
    const tipeado = parsearCentavos(campos.costo) ?? 0
    const editada = borrador.lineas.find((x) => x.productoId === editandoId) ?? null
    const ivaPropioPb = editada?.ivaPropioPb ?? null
    let linea: LineaBorrador = { ...lineaConPrecioProveedor(l.linea, tipeado, tipeado), ivaPropioPb }
    if (puedeSumar && borrador.impuestos.modo === 'SUMAR') {
      const pedido = lineaDeImpuestos(borrador.impuestos, tipeado, ivaPropioPb)
      if (pedido === null) {
        error = MENSAJE_OTROS
        return
      }
      agregando = true
      try {
        const [res] = await costoApi.calcular([pedido])
        // Con el IVA que devolvió el backend ya se ve el desglose (subtotal, IVA y otros) sin recalcular.
        linea = { ...lineaConPrecioProveedor(l.linea, tipeado, res.finalCentavos), ivaProveedorCentavos: res.ivaCentavos, ivaPropioPb }
      } catch (e) {
        error = mensajeError(e)
        return
      } finally {
        agregando = false
      }
    }
    if (venceEl !== '') linea = { ...linea, venceEl }
    const lugar = borrador.lineas.findIndex((x) => x.productoId === editandoId)
    const r = agregarLinea(lugar < 0 ? borrador : quitarLinea(borrador, linea.productoId), linea)
    if (!r.ok) {
      error = r.error
      return
    }
    // La línea cambiada vuelve a su lugar.
    borrador = lugar < 0 ? r.borrador : { ...r.borrador, lineas: borrador.lineas.map((x, i) => (i === lugar ? linea : x)) }
    ultimaId = linea.productoId
    elegido = null
    editandoId = null
    await enfocarBusqueda()
  }

  async function guardar(aceptarRepetido = false): Promise<void> {
    if (guardando || calculoPendiente) return
    if (bloqueoImpuestos !== null) {
      error = bloqueoImpuestos
      return
    }
    error = null
    repetido = null
    conflicto = false
    // Un producto elegido o un cambio sin agregar no está en el borrador: guardar lo perdería (RF-65).
    if (elegido !== null) {
      error = editandoId !== null ? `Te falta guardar el cambio de ${elegido.nombre}.` : `Te falta agregar ${elegido.nombre}.`
      campoCantidad?.focus()
      return
    }
    const p = pedidoCompra(borrador, aceptarRepetido)
    if (!p.ok) {
      error = p.error
      return
    }
    guardando = true
    try {
      const enviado = $state.snapshot(borrador)
      const vistaPrevia = $state.snapshot(revisiones)
      const c = await comprasApi.registrar(p.pedido)
      // Comparar antes de reiniciar: si es otra, no se pierde nada.
      if (!esLaMismaCompra(enviado, c)) {
        conflicto = true
        return
      }
      // Un 200 de repetición trae `alertas_costo: []`: con un envío anterior sin respuesta, se arman con la vista previa.
      let alertasCosto = c.alertasCosto
      let alertasNoDisponibles = false
      if (alertasCosto.length === 0 && envioIncierto) {
        const d = alertasDesdeRevisiones(enviado.lineas.map((l) => vistaPrevia[l.productoId] ?? null))
        alertasCosto = d.alertas
        alertasNoDisponibles = d.noDisponibles
      }
      // «Recordarlo para <proveedor>» (RF-92): con la compra ya guardada; si falla, aviso suave y la compra no se toca.
      let avisoRecordar: string | null = null
      const pref = preferenciaDeImpuestos(enviado.impuestos)
      if (puedeSumar && enviado.impuestos.recordar && enviado.proveedorId !== null && pref !== null) {
        try {
          await proveedoresApi.guardarImpuestos(enviado.proveedorId, pref)
        } catch {
          avisoRecordar = MENSAJE_NO_RECORDO
        }
      }
      const avisoVence = await guardarVencimientos(
        enviado.lineas.flatMap((l) => (l.venceEl ? [{ productoId: l.productoId, nombre: l.descripcion, venceEl: l.venceEl }] : [])),
        (pid, fecha) => productosApi.cambiarVencimiento(pid, fecha),
      )
      recordarCompraGuardada({
        id: c.id,
        origen: 'mano',
        alertasCosto,
        avisoFoto: null,
        pesables: enviado.lineas.filter((l) => l.pesable === true).map((l) => l.productoId),
        alertasNoDisponibles,
        avisoRecordar,
        avisoVence,
      })
      limpiar()
      irA(hrefGestion('compras', c.id))
    } catch (e) {
      if (!(e instanceof ErrorApi) || e.codigo === 'sin_conexion' || e.estado >= 500) envioIncierto = true
      if (e instanceof ErrorApi && e.codigo === 'numero_repetido') {
        void buscarRepetida(e.message)
      } else if (e instanceof ErrorApi && esErrorDePedidoElegido(e.codigo, e.estado)) {
        error = e.message
        fallaPedido++
      } else error = mensajeError(e)
    } finally {
      guardando = false
    }
  }

  function limpiar(): void {
    alGuardar()
    avisoPrecarga = null
    elegido = null
    editandoId = null
    resultados = []
    codigoDesconocido = null
    conflicto = false
    ultimaId = null
    costoVisto = []
  }

  async function guardarComoNueva(): Promise<void> {
    borrador.claveSolicitud = crypto.randomUUID()
    envioIncierto = false
    await guardar()
  }

  async function descartar(): Promise<void> {
    limpiar()
    await enfocarBusqueda()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || ev.defaultPrevented) return
    if (codigoAlta !== null) void cerrarAlta()
    else return
    ev.preventDefault()
  }

  onMount(() => {
    campoBusqueda?.focus()
    if (compraPrecargada.actual === null) return
    if (borrador.lineas.length > 0) confirmandoPrecarga = true
    else void tomarPrecarga()
  })

  const nombreProveedor = $derived(proveedores.find((p) => p.id === borrador.proveedorId)?.nombre ?? '')
  const MODOS = [
    { id: 'UNIDAD', nombre: 'Por unidad' },
    { id: 'PACK', nombre: 'Por pack' },
  ] as const

  // Con menos de 1536 px no entran «Viene en» y «Son»: la cantidad lo dice todo junto.
  let ancho = $state(1920)
  const angosto = $derived(ancho < 1536)
  const columnas = $derived<readonly ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    ...(angosto ? [] : [{ id: 'viene', titulo: 'Viene en', ancho: 84 }]),
    { id: 'cantidad', titulo: 'Cantidad', ancho: angosto ? 84 : 64, derecha: true },
    ...(angosto ? [] : [{ id: 'son', titulo: 'Son', ancho: 50, derecha: true }]),
    { id: 'costo', titulo: 'Costo por unidad', ancho: angosto ? 100 : 112, derecha: true },
    ...(sumando ? [{ id: 'iva', titulo: 'IVA', ancho: 86 }] : []),
    { id: 'vence', titulo: 'Vence el', ancho: 84 },
    { id: 'alerta', titulo: 'Aviso de costo', ancho: angosto ? 134 : 140, tituloOculto: true },
    { id: 'importe', titulo: 'Importe', ancho: 92, derecha: true },
    { id: 'quitar', titulo: 'Quitar', ancho: 36, derecha: true, tituloOculto: true },
  ])

  function kg(l: LineaBorrador, milesimas: number): string {
    const t = formatearCantidadEntera(milesimas)
    return l.pesable && !t.endsWith('kg') ? `${t} kg` : t
  }

  /** Con impuestos por sumar, el renglón muestra el precio de la boleta sin ellos: así suman el subtotal (RF-92). */
  const costoRenglon = (l: LineaBorrador): number =>
    sumando && tienePrecioProveedor(l) ? costoNetoUnitario(l.modo, precioProveedorDe(l), l.unidadesPorPack) : l.costoUnitarioCentavos

  function porcentajeMargen(pb: number | null): string {
    return pb === null ? '' : `: ${Math.round(pb / 100)} %`
  }

  /** Subtotal, IVA y otros impuestos de la boleta cuando se le suman (RF-92). */
  const desglose = $derived(sumando ? desgloseBorrador(borrador) : null)
  /** «IVA 21 %» si todos los renglones van con la misma alícuota; mezcladas, «IVA». */
  const rotuloIva = $derived.by(() => {
    const ivas = new Set(borrador.lineas.map((l) => ivaDeLinea(borrador, l)))
    const pb = ivas.size === 1 ? [...ivas][0] : null
    return pb === null || pb === 0 ? 'IVA' : `IVA ${pbAEntrada(pb)} %`
  })

  /** El primer costo que sube y todavía no se vio: se avisa debajo de la tabla. */
  const avisoCosto = $derived.by(() => {
    for (const l of borrador.lineas) {
      const r = revisiones[l.productoId]
      if (r === undefined || !alertaVisible(r) || !r.alertaCosto || costoVisto.includes(l.productoId)) continue
      const v = textoVariacion(r.variacionPb)
      if (v === null) continue
      const u = l.pesable ? '/kg' : ''
      return {
        productoId: l.productoId,
        titulo: `${l.descripcion} ${v.charAt(0).toLowerCase()}${v.slice(1)} (de ${formatearPantalla(r.costoAnteriorCentavos)}${u} a ${formatearPantalla(r.costoNuevoCentavos)}${u}).`,
        texto: textoPrecioSugerido(r, l.pesable === true),
      }
    }
    return null
  })
</script>

<svelte:window onkeydown={alTeclear} bind:innerWidth={ancho} />

<ComprasTabs activa="compras">
  {#snippet acciones()}
    <!-- «Volver» no tira nada: lo cargado queda para seguir después. Tirarlo es «Descartar», que se confirma. -->
    <Boton tamano="encabezado" href={hrefGestion('compras')} data-testid="cancelar-compra">Volver a la lista</Boton>
  {/snippet}
</ComprasTabs>

<div inert={modalAbierto} class="flex min-h-0 flex-1 gap-3 text-texto max-[1279px]:flex-none max-[1279px]:flex-col">
  <Panel titulo="Cargar una compra" class="flex-1 max-[1279px]:flex-none" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#snippet acciones()}
      <Boton tamano="chico" class="h-8!" data-testid="descartar-compra" disabled={guardando || !conDatos} onclick={() => (confirmandoDescartar = true)}>Descartar</Boton>
    {/snippet}

    {#if conflicto}
      <Aviso tipo="error" rol="alert" titulo="Esa compra ya estaba guardada con otros datos. Revisala en Compras." texto="Si es otra compra, guardala como nueva; si no, descartá este borrador." class="flex-wrap">
        {#snippet acciones()}
          <Boton tamano="chico" disabled={guardando} onclick={() => void guardarComoNueva()}>Es otra compra: guardar como nueva</Boton>
          <Boton tamano="chico" disabled={guardando} onclick={() => void descartar()}>Descartar este borrador</Boton>
        {/snippet}
      </Aviso>
    {:else if repetidoVisible !== null}
      {@const otra = repetidoVisible.otra}
      <Aviso
        tipo="error"
        rol="alert"
        titulo={otra === null ? repetidoVisible.mensaje : `Ya cargaste la factura ${otra.numeroComprobante} de ${nombreProveedor}.`}
        texto={otra === null ? undefined : `Fue el ${fechaDiaMes(otra.fecha, hoyAR())} por ${formatearPantalla(otra.totalCentavos)}.`}
        testid="aviso-numero-repetido"
      >
        {#snippet acciones()}
          {#if otra !== null}<Boton tamano="chico" href={hrefGestion('compras', otra.id)}>Abrir esa compra</Boton>{/if}
        {/snippet}
      </Aviso>
    {:else if error}
      <Aviso tipo="error" rol="alert" titulo={error} onCerrar={() => (error = null)} />
    {:else if avisoPrecarga}
      <Aviso tipo="info" titulo={avisoPrecarga} testid="compra-precargada" onCerrar={() => (avisoPrecarga = null)} />
    {:else if conDatos}
      <Aviso tipo="info" titulo="Borrador guardado solo." texto="Si cerrás, lo encontrás acá cuando vuelvas." />
    {/if}

    <div class="grid shrink-0 grid-cols-[1.6fr_1fr_1fr_1.2fr] items-start gap-2 max-[1535px]:grid-cols-2">
      <ListaElegir id="compra-proveedor" rotulo="Proveedor" value={borrador.proveedorId === null ? '' : String(borrador.proveedorId)} onchange={elegirProveedor}>
        <option value="">Elegí uno</option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </ListaElegir>
      <Campo rotulo="N.º de factura" maxlength={40} bind:value={borrador.numero} />
      <Campo
        rotulo="Fecha"
        type="date"
        class="[&_input::-webkit-calendar-picker-indicator]:hidden"
        bind:value={borrador.fecha}
        onclick={(ev) => {
          try {
            ev.currentTarget.showPicker()
          } catch {
            // Sin calendario (navegador viejo o sin gesto): se escribe la fecha igual.
          }
        }}
      />
      <SelectorPedido proveedorId={borrador.proveedorId} bind:valor={borrador.pedidoId} {reposicionApi} recargar={fallaPedido} />
    </div>

    <h3 class="m-0 shrink-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Productos</h3>
    <div class="flex shrink-0 gap-2">
      <form
        class="flex min-w-0 flex-1"
        onsubmit={(ev) => {
          ev.preventDefault()
          void buscar()
        }}
      >
        <Buscador class="flex-1" bind:value={busqueda} bind:elemento={campoBusqueda} etiqueta="Código o nombre" placeholder="Escaneá o buscá un producto para sumarlo" data-testid="buscar-producto-compra" invalido={codigoDesconocido !== null} />
      </form>
      <Boton icono="mas" data-testid="compra-producto-nuevo" onclick={abrirAlta}>Producto nuevo</Boton>
    </div>

    {#if resultados.length > 0}
      <ul class="m-0 flex max-h-60 shrink-0 list-none flex-col overflow-y-auto rounded-control border border-linea p-0" aria-label="Productos encontrados">
        {#each resultados as p (p.id)}
          <li class="border-b border-linea-renglon">
            <button type="button" class="flex min-h-9 w-full cursor-pointer items-center border-0 bg-transparent px-3 text-left text-control hover:bg-azul-muy-claro" onclick={() => void elegir(p)}>{p.nombre}</button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if sinResultados}
      <Aviso tipo="atencion" titulo="No encontramos ese producto." onCerrar={() => (sinResultados = false)} />
    {/if}
    {#if codigoDesconocido !== null}
      <Aviso tipo="error" titulo="Ese código no existe." testid="aviso-codigo-inexistente" accion={{ texto: 'Crear producto', onclick: abrirAlta }} onCerrar={() => (codigoDesconocido = null)} />
    {/if}

    {#if elegido !== null}
      <form class="flex shrink-0 flex-col gap-2 rounded-control border border-azul bg-azul-muy-claro p-2.5" data-testid="linea-compra" onsubmit={(ev) => void agregar(ev)}>
        <div class="flex items-center gap-3">
          <p class="m-0 min-w-0 flex-1 truncate text-texto font-bold" data-testid="linea-nombre">{elegido.nombre}</p>
          {#if elegido.tipo === 'NORMAL'}
            <FilaBotones opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" semantica="pestanas" testid="modo-linea" />
          {/if}
        </div>
        <div class="flex flex-wrap items-end gap-2">
          <Campo class="min-w-24 flex-1" rotulo={campos.modo === 'PACK' ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'} derecha inputmode="decimal" bind:elemento={campoCantidad} bind:value={campos.cantidad} />
          {#if campos.modo === 'PACK'}
            <Campo class="min-w-32 flex-1" rotulo="Unidades por pack" derecha inputmode="numeric" bind:value={campos.unidadesPorPack} />
          {/if}
          <Campo class="min-w-36 flex-1" rotulo={campos.modo === 'PACK' ? 'Costo del pack' : pesable ? 'Costo por kg' : 'Costo unitario'} unidad="$" derecha inputmode="decimal" bind:value={campos.costo} />
          {#key elegido.id}<VenceDeCompra class="w-40" bind:valor={venceEl} actual={elegido.venceEl} />{/key}
          <Boton type="submit" data-testid="agregar-linea" disabled={calculoPendiente}>{agregando ? 'Calculando…' : editandoId !== null ? 'Guardar cambio' : 'Agregar'}</Boton>
          <Boton variante="fantasma" data-testid="cancelar-linea" onclick={cancelarEdicion}>Cancelar</Boton>
        </div>
        {#if campos.modo === 'PACK' && unitarioPack !== null && !sumando}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="costo-unitario">Cada unidad: {formatearPantalla(unitarioPack)}</p>
        {/if}
      </form>
    {/if}

    <Tabla
      class="shrink-0 [&_table]:min-w-150 [&_tbody_tr]:h-10"
      {columnas}
      filas={borrador.lineas}
      clave={(l) => l.productoId}
      etiqueta="Productos de la compra"
      testid="tabla-compra-nueva"
      testidFila={() => 'compra-linea'}
      elegida={editandoId ?? ultimaId}
    >
      {#snippet celda(l, col)}
        {@const rev = revisiones[l.productoId]}
        {@const u = l.pesable ? '/kg' : ''}
        {#if col.id === 'producto'}
          <button type="button" class="max-w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left font-[inherit] hover:underline" data-testid="linea-cambiar" aria-label="Cambiar {l.descripcion}" onclick={() => void editarLinea(l)}>{l.descripcion}</button>
        {:else if col.id === 'viene'}
          {l.modo === 'PACK' ? `Pack de ${l.unidadesPorPack}` : l.pesable ? 'Por kg' : 'Unidad'}
        {:else if col.id === 'cantidad'}
          <b>{l.modo === 'PACK' ? (angosto ? `${l.packs} × ${l.unidadesPorPack}` : l.packs) : kg(l, l.cantidadMilesimas)}</b>
        {:else if col.id === 'son'}
          {l.pesable ? kg(l, l.cantidadMilesimas) : `${formatearCantidadEntera(l.cantidadMilesimas)} u.`}
        {:else if col.id === 'costo'}
          <span data-testid="linea-costo">{formatearPantalla(costoRenglon(l))}{u}</span>
        {:else if col.id === 'iva'}
          <ListaElegir
            class="[&_select]:h-7! [&_select]:pr-5.5! [&_select]:pl-1.5! [&_select]:text-control! [&_svg]:right-1! {(l.ivaPropioPb ?? null) !== null ? '[&_select]:border-azul! [&_select]:font-bold! [&_select]:shadow-[inset_0_0_0_1px_var(--color-azul)]' : ''}"
            etiqueta="IVA de {l.descripcion}"
            data-testid="linea-iva"
            value={String(ivaDeLinea(borrador, l))}
            opciones={OPCIONES_IVA.map((o) => ({ id: String(o.pb), nombre: o.etiqueta }))}
            onchange={(v) => elegirIva(l.productoId, v)}
          />
        {:else if col.id === 'vence'}
          <span data-testid="linea-vence-fecha">{fechaVence(l.venceEl ?? null)}</span>
        {:else if col.id === 'alerta'}
          {#if rev !== undefined && alertaVisible(rev)}
            {@const variacion = rev.alertaCosto ? textoVariacion(rev.variacionPb) : null}
            <span class="flex min-w-0 flex-col">
              {#if variacion !== null}<Estado tono="atencion" texto={variacion} testid="linea-alerta-variacion" />{/if}
              {#if rev.margenBajo}<Estado tono="error" texto="Margen bajo{porcentajeMargen(rev.margenActualPb)}" testid="linea-margen-bajo" />{/if}
            </span>
          {/if}
        {:else if col.id === 'importe'}
          <b data-testid="linea-importe">{formatearPantalla(importeLinea(costoRenglon(l), l.cantidadMilesimas))}</b>
        {:else}
          <Boton
            tamano="renglon"
            soloIcono
            icono="cerrar"
            nombre="Quitar {l.descripcion}"
            onclick={() => {
              if (editandoId === l.productoId) cancelarEdicion()
              borrador = quitarLinea(borrador, l.productoId)
            }}
          />
        {/if}
      {/snippet}
      {#snippet vacio()}<EstadoVacio titulo="Escaneá o buscá un producto para sumarlo a la compra." class="border-0" />{/snippet}
    </Tabla>

    {#if avisoCosto !== null}
      <Aviso
        tipo="atencion"
        titulo={avisoCosto.titulo}
        texto={avisoCosto.texto}
        testid="aviso-alerta-costo"
        accion={{ texto: 'Ver después de guardar', onclick: () => (costoVisto = [...costoVisto, avisoCosto.productoId]) }}
      />
    {/if}
  </Panel>

  <Panel titulo="Totales y pago" class="w-95 shrink-0 max-[1365px]:w-75 max-[1279px]:w-full" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#if puedeSumar}
      <FranjaImpuestos impuestos={borrador.impuestos} proveedor={nombreProveedor === '' ? null : nombreProveedor} {calculo} alAplicar={aplicarImpuestos} alReintentar={() => void recalcular()} bind:bloqueo={bloqueoImpuestos} />
    {/if}
    <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
      {#if desglose !== null}
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
          <dt>Subtotal</dt>
          <dd class="m-0 font-bold" data-testid="compra-subtotal">{formatearPantalla(desglose.subtotalCentavos)}</dd>
        </div>
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
          <dt>{rotuloIva}{descuento ? ' (antes del descuento)' : ''}</dt>
          <dd class="m-0 font-bold" data-testid="compra-iva">{formatearPantalla(desglose.ivaCentavos)}</dd>
        </div>
        {#if desglose.percepcionesCentavos > 0}
          <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
            <dt>Otros impuestos {borrador.impuestos.otros.trim().replace('.', ',')} %{descuento ? ' (antes del descuento)' : ''}</dt>
            <dd class="m-0 font-bold" data-testid="compra-otros">{formatearPantalla(desglose.percepcionesCentavos)}</dd>
          </div>
        {/if}
      {/if}
      <div class="flex items-center justify-between gap-2 border-b border-linea-renglon px-2.5 py-1">
        <!-- Se resta del total ya con impuestos: si el papel lo trae sin IVA, hay que saberlo al tipearlo (RF-92). -->
        <dt data-testid="compra-descuento-rotulo">Descuento{sumando ? ' (sobre el total con impuestos)' : ''}</dt>
        <dd class="m-0 w-32">
          <Campo rotulo={sumando ? 'Descuento de la boleta, sobre el total con impuestos' : 'Descuento de la boleta'} rotuloOculto unidad="$" derecha inputmode="decimal" placeholder="0" invalido={descuento === null} data-testid="compra-descuento" bind:value={borrador.descuento} />
        </dd>
      </div>
      <div class="flex min-h-7.5 items-center justify-between gap-2 px-2.5 font-bold" data-testid="compra-total">
        <dt>Total de la boleta</dt>
        <dd class="m-0">{formatearPantalla(total)}</dd>
      </div>
    </dl>
    <PagoDeCompra bind:pago={borrador.pago} hoy={hoyAR()} />
    <span class="flex-1"></span>
    <Boton
      variante="principal"
      tamano="codigo"
      icono="listo"
      class="w-full shrink-0 disabled:border-dashed! disabled:border-borde-control! disabled:bg-fondo! disabled:text-tinta-suave! disabled:opacity-100!"
      data-testid="guardar-compra"
      disabled={guardando || borrador.lineas.length === 0 || calculoPendiente || repetidoVisible !== null}
      onclick={() => void guardar()}>{guardando ? 'Guardando…' : 'Guardar la compra'}</Boton
    >
    <p class="m-0 text-detalle text-tinta-suave">Guardar suma el stock y actualiza los costos. Los precios de venta no cambian solos.</p>
    {#if repetidoVisible !== null}
      <!-- La lámina deja «Guardar la compra» apagado; la salida para una factura que sí es otra queda acá, chica. -->
      <Boton variante="fantasma" tamano="chico" class="shrink-0 self-center" disabled={guardando} onclick={() => void guardar(true)}>Guardar igual</Boton>
    {/if}
  </Panel>
</div>

{#if codigoAlta !== null}
  <FormProducto
    bind:this={form}
    variante="modal"
    testid="modal-nuevo-producto"
    productoId={null}
    codigoInicial={codigoAlta}
    {categorias}
    {proveedores}
    {productosApi}
    {eanApi}
    textoVolver="Volver a la compra"
    alCrear={alCrearEnAlta}
    alAbrir={(id) =>
      void productosApi.ver(id).then(productoCreado, (e) => {
        codigoAlta = null
        error = mensajeError(e)
      })}
    alCerrar={() => void cerrarAlta()}
  />
{/if}

{#if confirmandoPrecarga}
  <ModalConfirmarSimple
    titulo="Tenés otra compra a medio cargar"
    texto="Si seguís, se borra lo que habías cargado en ella."
    detalle="Con «Volver» seguís con la que estaba y la nueva no se abre."
    verbo="Reemplazarla"
    peligro
    alConfirmar={() => void tomarPrecarga()}
    alCerrar={() => {
      compraPrecargada.actual = null
      confirmandoPrecarga = false
    }}
    testid="compra-reemplazar"
  />
{/if}

{#if confirmandoDescartar}
  <ModalConfirmarSimple
    titulo="¿Descartar esta compra?"
    texto="Se borra todo lo que cargaste y no se guarda nada."
    verbo="Descartar"
    peligro
    testid="descartar-compra-confirmar"
    alCerrar={() => (confirmandoDescartar = false)}
    alConfirmar={() => {
      confirmandoDescartar = false
      reiniciarCompra()
      irA(hrefGestion('compras'))
    }}
  />
{/if}
