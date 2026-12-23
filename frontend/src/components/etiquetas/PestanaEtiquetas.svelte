<script lang="ts">
  // Pestaña «Etiquetas» (T-DIS-18, propuesta 0061, RF-13, RF-15, RN-15; boceto 03).
  // Izquierda: buscador por nombre o código, «N elegidos», «Quitar de la lista», los pendientes de imprimir (la cola,
  // todos tildados) y todos los productos para tildar y sumar. Derecha: los modelos (la clásica y los del Dueño), la
  // vista previa del primer elegido e «Imprimir N etiquetas». Es la cola de T-PC1-20 y T-DIS-14: lo que se tilda de
  // «Todos los productos» entra a la cola al imprimir (POST /api/etiquetas) y sale con el mismo pedido de siempre.
  // La lectura del lector (RN-15) llena el buscador: un código se suma a la cola; las letras buscan por nombre.
  // Las copias no existen en la API de la cola (cada etiqueta sale una vez y deja de estar pendiente): sin contador.
  import { onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearClienteBusqueda, type ClienteBusqueda, type FilaBusqueda } from '../../lib/busqueda'
  import { esBusquedaPorNombre, precioResultado } from '../../lib/colaEtiquetasBusqueda'
  import { formatearPantalla } from '../../lib/dinero'
  import { nombreEtiqueta, textoImprimirEtiquetas, textoMotivo, type ClienteEtiquetas, type Etiqueta, type ResultadoImpresion } from '../../lib/etiquetasApi'
  import { etiquetaAPng } from '../../lib/etiquetaModeloRaster'
  import { medidaModelo, traeModelo } from '../../lib/etiquetaModeloMuestra'
  import { textoElegidasOfertas } from '../../lib/etiquetasPantalla'
  import { pngABase64, sirvePara, soloPesables, type ClienteModelosEtiqueta, type DatosEtiqueta, type EtiquetaConImagen, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { PAGINA_PRODUCTOS, type Categoria, type ClienteProductos, type FiltroProductos, type Producto } from '../../lib/productosApi'
  import { hrefGestion } from '../../lib/gestion'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { crearEstadoBusqueda } from '../../stores/busqueda.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'
  import ColumnaModelosEtiqueta from './ColumnaModelosEtiqueta.svelte'
  import FilaElegible from './FilaElegible.svelte'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    modelosApi: ClienteModelosEtiqueta
    productosApi: Pick<ClienteProductos, 'listar'> & Partial<Pick<ClienteProductos, 'listarCategorias'>>
    /** Búsqueda por nombre (T-DIS-14); sin él se usa el consultor de la sesión. */
    busquedaApi?: Pick<ClienteBusqueda, 'consultarNombre'>
    /** Productos que otra pantalla pidió tildar (la ficha de un producto): se suman a la cola y salen solos tildados. */
    productosPedidos?: readonly number[]
    /** Cantidad de pendientes cada vez que cambia la cola (el contador de la pestaña). */
    nPendientes?: number
  }
  let { etiquetasApi, modelosApi, productosApi, busquedaApi, productosPedidos = [], nPendientes = $bindable(0) }: Props = $props()

  /** Un producto tildado de «Todos los productos» que todavía no está en la cola. */
  interface Extra {
    productoId: number
    nombre: string
    precio: string
    pesable: boolean
    detalle?: string
  }

  const FILAS = 100
  const DIAS_RECIENTES = 7

  // svelte-ignore state_referenced_locally
  const clienteNombres = busquedaApi ?? crearClienteBusqueda(api)
  const buscador = crearEstadoBusqueda({ buscar: (_tipo, texto) => clienteNombres.consultarNombre(texto) })
  buscador.abrir('articulo')
  const bus = buscador.estado

  let etiquetas = $state<Etiqueta[]>([])
  let destildadas = $state<number[]>([])
  let extras = $state<Extra[]>([])
  let todos = $state<Producto[]>([])
  /** Qué se ve sin buscar: 'recientes' (cambiaron de precio en la semana), 'todos' o el id de una categoría. */
  let vista = $state('recientes')
  let categorias = $state<Categoria[]>([])
  /** Filas dibujadas: la lista viene entera y ordenada, y «Mostrar más» agrega al final. */
  let tope = $state(FILAS)
  let confirmandoQuitar = $state(false)
  let cargandoTodos = $state(true)
  let errorTodos = $state(false)
  let codigo = $state('')
  let cargando = $state(true)
  let trabajando = $state(false)
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let aviso = $state<{ titulo: string; resto: string } | null>(null)
  let campo = $state<HTMLInputElement>()
  let modelos = $state<ModeloConSvg[]>([])
  let modeloId = $state(0)
  let datosVista = $state<DatosEtiqueta | null>(null)

  const porNombre = $derived(esBusquedaPorNombre(codigo))
  const sinResultados = $derived(porNombre && bus.buscado && !bus.cargando && bus.error === null && bus.resultados.length === 0)

  const pendientesIds = $derived(etiquetas.map((e) => e.id))
  const tildadas = $derived(etiquetas.filter((e) => !destildadas.includes(e.id)))
  const nElegidos = $derived(tildadas.length + extras.length)
  const enCola = $derived(new Set(etiquetas.map((e) => e.productoId)))
  const enExtras = $derived(new Set(extras.map((x) => x.productoId)))

  // Con letras escritas, los pendientes se filtran por nombre y «Todos los productos» pasa a ser el resultado de la búsqueda.
  const texto = $derived(codigo.trim().toLocaleLowerCase('es'))
  const pendientesVisibles = $derived(porNombre ? etiquetas.filter((e) => e.nombre.toLocaleLowerCase('es').includes(texto)) : etiquetas)
  const filasTodos = $derived.by<FilaProducto[]>(() => {
    const aparte = extras.map((x): FilaProducto => ({ productoId: x.productoId, nombre: x.nombre, precio: x.precio, pesable: x.pesable, detalle: x.detalle }))
    const resto: FilaProducto[] = porNombre
      ? bus.resultados.filter((f) => f.tipo !== 'PRECIO_LIBRE').map((f) => ({ productoId: f.productoId, nombre: f.nombre, precio: precioResultado(f), pesable: f.tipo === 'PESABLE', detalle: detalleDe(f.marca, f.codigo), sinPrecio: (f.tipo === 'PESABLE' ? f.precioKgCentavos : f.precioVentaCentavos) === null }))
      : todos
          .filter((p) => p.tipo !== 'PRECIO_LIBRE')
          .sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
          .map((p) => ({ productoId: p.id, nombre: p.nombre, precio: precioProducto(p), pesable: p.tipo === 'PESABLE', detalle: detalleDe(p.marca, p.codigoPrincipal), sinPrecio: (p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos) === null }))
    return [...aparte, ...resto.filter((f) => !enCola.has(f.productoId) && !enExtras.has(f.productoId))]
  })

  interface FilaProducto {
    productoId: number
    nombre: string
    precio: string
    pesable: boolean
    /** Marca y código: distingue dos productos con el mismo nombre. */
    detalle?: string
    /** Sin precio no hay etiqueta: no se puede tildar. */
    sinPrecio?: boolean
  }

  function detalleDe(marca: string | null, codigo: string | null | undefined): string | undefined {
    return [marca, codigo].filter((x) => x != null && x !== '').join(' · ') || undefined
  }

  const filasVisibles = $derived(porNombre ? filasTodos : filasTodos.slice(0, Math.max(tope, extras.length)))
  /** Lo que tildaría «Tildar los N»: lo que se ve en la lista, con precio y todavía sin tildar. */
  const porTildar = $derived(filasVisibles.filter((f) => !f.sinPrecio && !enExtras.has(f.productoId)))
  const tituloLista = $derived(
    porNombre ? 'Resultados' : vista === 'recientes' ? 'Precios nuevos · última semana' : vista === 'todos' ? 'Todos los productos' : (categorias.find((c) => String(c.id) === vista)?.nombre ?? 'Productos'),
  )

  function precioProducto(p: Producto): string {
    const c = p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos
    return c === null ? 'Sin precio' : `${formatearPantalla(c)}${p.tipo === 'PESABLE' ? '/kg' : ''}`
  }

  // --- Lo elegido (pendientes tildados y después los sumados) para la vista previa y el fiambre ---
  /** Lo elegido en orden (pendientes tildados y después los sumados): la vista previa pasa de uno a otro con ‹ ›. */
  const elegidosVista = $derived<{ etiquetaId?: number; productoId: number }[]>([
    ...tildadas.map((e) => ({ etiquetaId: e.id, productoId: e.productoId })),
    ...extras.map((x) => ({ productoId: x.productoId })),
  ])
  let indiceVista = $state(0)
  const posVista = $derived(Math.min(indiceVista, Math.max(0, elegidosVista.length - 1)))
  /** Sin nada elegido, la vista previa muestra como ejemplo la primera fila con precio. */
  const ejemplo = $derived.by<{ etiquetaId?: number; productoId: number } | null>(() => {
    const p = pendientesVisibles[0]
    if (p !== undefined) return { etiquetaId: p.id, productoId: p.productoId }
    const f = filasVisibles.find((x) => !x.sinPrecio)
    return f === undefined ? null : { productoId: f.productoId }
  })
  const primero = $derived(elegidosVista[posVista] ?? ejemplo)
  const claveVista = $derived(primero === null ? '' : primero.etiquetaId !== undefined ? `e${primero.etiquetaId}` : `p${primero.productoId}`)
  const clasica = $derived(modelos.find((m) => m.clasica))
  const elegido = $derived(modelos.find((m) => m.id === modeloId) ?? clasica)
  const hayModelosParaElegir = $derived(modelos.length > 1)
  /** A cuántas de las elegidas no les sirve el modelo: salen con la clásica (propuesta 0068). */
  const conClasica = $derived.by(() => {
    const m = elegido
    if (m === undefined) return 0
    return tildadas.filter((e) => !sirvePara(m, e.pesable === true)).length + extras.filter((x) => !sirvePara(m, x.pesable)).length
  })
  /** Con qué modelo sale la que se está mirando. */
  const modeloVista = $derived(elegido !== undefined && datosVista !== null && !sirvePara(elegido, datosVista.pesable) ? clasica : elegido)
  /** «Clásica · 6 × 3 cm» y «Trae: nombre, código de barras, precio y fecha» bajo la vista previa (lienzo 00f4). */
  const detalleModelo = $derived.by(() => {
    const m = modeloVista
    if (m === undefined) return null
    return { nombre: m.nombre, medida: medidaModelo(m), trae: traeModelo(m) }
  })

  /** Con «Oferta», cuántas de las elegidas no bajaron de precio (dirían OFERTA sin serlo). */
  const sinBajar = $derived(
    elegido?.fabrica === 'oferta'
      ? extras.filter((x) => !x.pesable).length + tildadas.filter((e) => e.pesable !== true).filter((e) => e.precioAnteriorCentavos == null || e.precioCentavos == null || e.precioAnteriorCentavos <= e.precioCentavos).length
      : 0,
  )

  let vuelta = 0
  $effect(() => {
    const k = claveVista
    const mia = ++vuelta
    const p = untrack(() => primero)
    if (k === '' || p === null) {
      datosVista = null
      return
    }
    const pedido = p.etiquetaId !== undefined ? modelosApi.datos([p.etiquetaId]).then((l) => l[0] ?? null) : modelosApi.datosProducto(p.productoId)
    pedido.then(
      (d) => {
        if (mia === vuelta) datosVista = d
      },
      () => {
        if (mia === vuelta) datosVista = null
      },
    )
  })

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  /** Los modelos activos, cada uno con su dibujo para la miniatura; arranca en el predeterminado. */
  export async function cargarModelos(): Promise<void> {
    try {
      const lista: ModeloEtiqueta[] = await modelosApi.listar()
      modelos = await Promise.all(lista.map((m) => (m.clasica ? Promise.resolve({ ...m, svg: null }) : modelosApi.ver(m.id).catch(() => ({ ...m, svg: null })))))
      const inicial = lista.find((m) => m.predeterminado) ?? lista.find((m) => m.clasica)
      if (inicial !== undefined && !lista.some((m) => m.id === modeloId)) modeloId = inicial.id
    } catch {
      modelos = []
    }
  }

  export async function recargar(): Promise<void> {
    try {
      etiquetas = await etiquetasApi.pendientes()
      destildadas = destildadas.filter((id) => etiquetas.some((e) => e.id === id))
      nPendientes = etiquetas.length
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  let pedidoLista = 0
  /** Trae entera la vista elegida (de a 500 por pedido): así el orden alfabético es de verdad. */
  async function cargarTodos(): Promise<void> {
    const mio = ++pedidoLista
    const filtro: FiltroProductos =
      vista === 'recientes' ? { precioDesde: new Date(Date.now() - DIAS_RECIENTES * 86_400_000).toISOString() } : vista === 'todos' ? {} : { categoriaId: Number(vista) }
    cargandoTodos = true
    errorTodos = false
    todos = []
    tope = FILAS
    try {
      const juntos: Producto[] = []
      for (;;) {
        const desdeId = juntos.length > 0 ? juntos[juntos.length - 1].id : undefined
        const pagina = await productosApi.listar({ ...filtro, ...(desdeId === undefined ? {} : { desdeId }) })
        if (mio !== pedidoLista) return
        juntos.push(...pagina)
        if (pagina.length < PAGINA_PRODUCTOS) break
      }
      todos = juntos
    } catch {
      if (mio === pedidoLista) errorTodos = true
    } finally {
      if (mio === pedidoLista) cargandoTodos = false
    }
  }

  export function enfocarCampo(): void {
    campo?.focus()
  }

  /** Lectura del lector o código escrito + Enter: lo suma a la cola, tildado (RN-15). */
  /** Lecturas que llegaron mientras se imprimía, se quitaba o se sumaba otra: entran apenas termina (no se pierden). */
  let enEspera = $state<string[]>([])
  $effect(() => {
    if (trabajando || enEspera.length === 0) return
    untrack(() => {
      const [c, ...resto] = enEspera
      enEspera = resto
      void agregarCodigo(c)
    })
  })

  export async function agregarCodigo(c: string): Promise<void> {
    if (c.trim() === '') return
    if (trabajando) {
      enEspera = [...enEspera, c]
      return
    }
    trabajando = true
    error = null
    ok = null
    try {
      const e = await etiquetasApi.agregarCodigo(c)
      codigo = ''
      buscador.escribir('')
      ok = `Agregada: ${e.nombre}.`
      await recargar()
    } catch (e) {
      codigo = c.trim()
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  function escribir(v: string): void {
    codigo = v
    buscador.escribir(esBusquedaPorNombre(v) ? v : '')
  }

  function sumarExtra(f: FilaProducto): void {
    if (f.sinPrecio) {
      error = `${f.nombre} no tiene precio: ponéselo para imprimir su etiqueta.`
      return
    }
    if (enCola.has(f.productoId) || enExtras.has(f.productoId)) return
    extras = [...extras, { productoId: f.productoId, nombre: f.nombre, precio: f.precio, pesable: f.pesable, detalle: f.detalle }]
  }

  function alternarExtra(f: FilaProducto): void {
    if (enExtras.has(f.productoId)) extras = extras.filter((x) => x.productoId !== f.productoId)
    else sumarExtra(f)
  }

  function alternar(id: number): void {
    destildadas = destildadas.includes(id) ? destildadas.filter((x) => x !== id) : [...destildadas, id]
  }

  function alternarTodos(): void {
    if (nElegidos > 0) {
      destildadas = [...pendientesIds]
      extras = []
    } else destildadas = []
  }

  /** Enter: con solo dígitos suma ese código; con letras tilda el resultado resaltado. */
  async function enviarCampo(): Promise<void> {
    if (codigo.trim() === '') return
    if (!porNombre) {
      await agregarCodigo(codigo)
      return
    }
    try {
      const f: FilaBusqueda | null = await buscador.elegir()
      if (f === null) return
      sumarExtra({ productoId: f.productoId, nombre: f.nombre, precio: precioResultado(f), pesable: f.tipo === 'PESABLE', detalle: detalleDe(f.marca, f.codigo), sinPrecio: (f.tipo === 'PESABLE' ? f.precioKgCentavos : f.precioVentaCentavos) === null })
      codigo = ''
      buscador.escribir('')
    } catch (e) {
      error = mensajeError(e)
    }
  }

  /** Esc con una búsqueda escrita: la borra (devuelve true si usó la tecla). */
  export function limpiarBusqueda(): boolean {
    if (codigo === '') return false
    escribir('')
    return true
  }

  function teclaCampo(ev: KeyboardEvent): void {
    if (ev.key === 'Enter') {
      ev.preventDefault()
      void enviarCampo()
    } else if (porNombre && ev.key === 'ArrowDown') {
      ev.preventDefault()
      buscador.siguiente()
    } else if (porNombre && ev.key === 'ArrowUp') {
      ev.preventDefault()
      buscador.anterior()
    }
  }

  function elegirModelo(id: number): void {
    modeloId = id
    aviso = null
  }

  /** El resultado de una impresión (clásica o con modelo): lo impreso sale de la cola y el resto queda pendiente. */
  function mostrarResultado(r: ResultadoImpresion): void {
    if (r.fallidaId !== null) {
      error = `${r.mensaje || 'La impresora no respondió.'} Se imprimieron ${r.impresas.length}; el resto sigue en la cola.`
    } else {
      ok = r.impresas.length === 1 ? 'Se imprimió 1 etiqueta.' : `Se imprimieron ${r.impresas.length} etiquetas.`
    }
  }

  /**
   * Imprime con el modelo elegido (RF-15, T-PC6-21): datos del servidor → completar y rasterizar → imprimir-modelo.
   * Si el modelo no se pudo armar, nada salió todavía y se imprime con la clásica, con aviso. Un error del pedido
   * con modelo (también un tiempo agotado) no vuelve solo a la clásica: se vuelve a leer la cola antes (A3).
   */
  async function imprimirConModelo(ids: number[], m: ModeloEtiqueta): Promise<void> {
    let imagenes: EtiquetaConImagen[]
    try {
      const [datos, modelo] = await Promise.all([modelosApi.datos(ids), modelosApi.ver(m.id)])
      if (datos.length === 0) {
        await recargar()
        return
      }
      const svg = modelo.svg
      const alto = modelo.alto_px
      imagenes = []
      try {
        if (svg === null || alto === null) throw new Error('modelo sin dibujo')
        for (const d of datos) {
          if (d.etiqueta_id === undefined) throw new Error('dato sin etiqueta')
          imagenes.push({ id: d.etiqueta_id, version: d.version, png: pngABase64(await etiquetaAPng(svg, alto, d)) })
        }
      } catch {
        await imprimirClasicaPorFalla(ids, m)
        return
      }
    } catch (e) {
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'no_existe' || e.codigo === 'modelo_de_baja')) {
        await cargarModelos()
        if (clasica !== undefined) modeloId = clasica.id
      }
      await recargar()
      return
    }
    try {
      const r = await modelosApi.imprimirModelo(m.id, imagenes)
      mostrarResultado({ impresas: r.impresas, fallidaId: r.fallida_id, mensaje: r.mensaje })
      await recargar()
    } catch (e) {
      if (e instanceof ErrorApi && (e.codigo === 'imagen_invalida' || e.codigo === 'imagen_muy_grande')) {
        // El servidor revisa todo antes de mandar nada: no salió ninguna.
        await imprimirClasicaPorFalla(ids, m)
        return
      }
      error = mensajeError(e)
      if (e instanceof ErrorApi && (e.codigo === 'no_existe' || e.codigo === 'modelo_de_baja')) {
        await cargarModelos()
        if (clasica !== undefined) modeloId = clasica.id
      }
      await recargar()
    }
  }

  async function imprimirClasicaPorFalla(ids: number[], m: ModeloEtiqueta): Promise<void> {
    try {
      const r = await etiquetasApi.imprimir(ids)
      mostrarResultado(r)
      aviso = { titulo: `El modelo «${m.nombre}» no se pudo armar.`, resto: 'Las etiquetas salieron con la clásica.' }
      await recargar()
    } catch (e) {
      error = mensajeError(e)
      await recargar()
    }
  }

  /** Suma a la cola los productos tildados de «Todos los productos» y devuelve lo que se imprime. */
  async function paraImprimir(): Promise<{ id: number; pesable: boolean }[]> {
    const lista = tildadas.map((e) => ({ id: e.id, pesable: e.pesable === true }))
    for (const x of [...extras]) {
      const e = await etiquetasApi.agregarProducto(x.productoId)
      lista.push({ id: e.id, pesable: x.pesable })
      extras = extras.filter((y) => y.productoId !== x.productoId)
    }
    return lista
  }

  export async function imprimirElegidas(): Promise<void> {
    if (trabajando) return
    if (nElegidos === 0) {
      error = 'No hay etiquetas elegidas.'
      return
    }
    trabajando = true
    error = null
    ok = null
    aviso = null
    try {
      const lista = await paraImprimir()
      const m = elegido
      const conModelo = m === undefined || m.clasica ? [] : lista.filter((x) => sirvePara(m, x.pesable)).map((x) => x.id)
      const resto = lista.map((x) => x.id).filter((id) => !conModelo.includes(id))
      if (m === undefined || conModelo.length === 0) {
        mostrarResultado(await etiquetasApi.imprimir(resto))
        await recargar()
      } else {
        // El servidor acepta hasta 20 por pedido: va en tandas y corta en la primera que falle. Al final, las que no
        // llevan ese modelo salen con la clásica.
        let hechas = 0
        for (let i = 0; i < conModelo.length; i += 20) {
          ok = null
          await imprimirConModelo(conModelo.slice(i, i + 20), m)
          if (error !== null || aviso !== null) break
          hechas += Math.min(20, conModelo.length - i)
        }
        if (error === null && aviso === null) {
          if (resto.length > 0) {
            ok = null
            mostrarResultado(await etiquetasApi.imprimir(resto))
            await recargar()
          }
          if (error === null && lista.length > Math.min(20, conModelo.length)) ok = `Se imprimieron ${lista.length} etiquetas${resto.length > 0 ? `: ${conModelo.length} con «${m.nombre}» y ${resto.length} con la clásica` : ''}.`
          else if (error !== null) error = `Salieron ${hechas} con «${m.nombre}». ${error}`
        } else if (hechas > 0 || lista.length > Math.min(20, conModelo.length)) {
          error = `${error ?? 'Se cortó la tanda.'}${hechas > 0 ? ` Antes de eso salieron ${hechas}.` : ''} Lo que falta sigue en la lista.`
        }
      }
    } catch (e) {
      error = mensajeError(e)
      await recargar()
    } finally {
      trabajando = false
    }
  }

  /** «Quitar de la lista»: descarta de la cola las pendientes tildadas y destilda las sumadas. */
  function pedirQuitar(): void {
    // Lo sumado a mano solo se destilda; lo pendiente se pierde de la cola, así que se pregunta.
    if (tildadas.length > 0) confirmandoQuitar = true
    else void quitarElegidas()
  }

  async function quitarElegidas(): Promise<void> {
    confirmandoQuitar = false
    if (trabajando || nElegidos === 0) return
    const ids = tildadas.map((e) => e.id)
    trabajando = true
    error = null
    ok = null
    try {
      for (const id of ids) await etiquetasApi.descartar(id)
      const n = ids.length + extras.length
      extras = []
      ok = n === 1 ? 'Se quitó 1 etiqueta.' : `Se quitaron ${n} etiquetas.`
    } catch (e) {
      error = mensajeError(e)
    } finally {
      await recargar()
      trabajando = false
    }
  }

  /** Productos que pidió otra pantalla: entran a la cola y quedan como lo único tildado. */
  async function aplicarPedidos(): Promise<void> {
    const pedidos = [...productosPedidos]
    if (pedidos.length === 0) return
    const solicitados: number[] = []
    for (const id of pedidos) {
      const hecho = etiquetas.find((e) => e.productoId === id)
      if (hecho !== undefined) {
        solicitados.push(hecho.id)
        continue
      }
      try {
        solicitados.push((await etiquetasApi.agregarProducto(id)).id)
      } catch (e) {
        error = mensajeError(e)
      }
    }
    await recargar()
    destildadas = etiquetas.filter((e) => !solicitados.includes(e.id)).map((e) => e.id)
  }

  onMount(() => {
    void recargar().then(aplicarPedidos)
    void cargarModelos()
    void cargarTodos()
    void productosApi.listarCategorias?.().then(
      (l) => (categorias = l.filter((c) => c.activo).sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))),
      () => undefined,
    )
    campo?.focus()
  })
</script>

<div class="grid min-h-0 flex-1 grid-cols-[1fr_1.03fr] gap-[1em]" data-testid="pestana-etiquetas">
  <section class="flex min-h-0 flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" aria-label="Productos">
    <div class="flex shrink-0 gap-[0.75em] p-[0.875em]">
      <Buscador bind:valor={codigo} bind:campo indicacion="Nombre o código" etiqueta="Buscar por nombre o código" testid="etiquetas-buscar" oninput={escribir} onkeydown={teclaCampo} />
      <div class="w-[13em] shrink-0">
        <Desplegable bind:valor={vista} etiqueta="Qué productos mostrar" deshabilitado={porNombre} testid="etiquetas-vista-lista" onchange={() => void cargarTodos()}>
          <option value="recientes">Precios nuevos</option>
          <option value="todos">Todos los productos</option>
          {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </Desplegable>
      </div>
    </div>
    <div class="flex min-h-[3.75em] shrink-0 items-center gap-[0.75em] border-y border-superficie-2 px-[1em] py-[0.375em]">
      {#if nElegidos === 0 && etiquetas.length === 0}
        <!-- Sin pendientes ni nada tildado, la casilla «Elegir todos» y «0 elegidos» no dicen nada: va la indicación. -->
        <span class="flex-1 text-tinta-2" data-testid="etiquetas-elegidos">No hay etiquetas pendientes. Tildá las que quieras o escaneá un código.</span>
      {:else}
      <label class="flex flex-1 cursor-pointer items-center gap-[0.75em]">
        <input type="checkbox" class="casilla-marca m-0 size-[1.5em]" aria-label="Elegir todas" checked={nElegidos > 0 && destildadas.length === 0 && extras.length === 0} indeterminate={nElegidos > 0 && (destildadas.length > 0 || extras.length > 0)} onchange={alternarTodos} />
        <span class="font-bold" data-testid="etiquetas-elegidos">{textoElegidasOfertas(nElegidos)}</span>
      </label>
      <button type="button" class="boton-secundario font-bold" disabled={trabajando || nElegidos === 0} data-testid="etiquetas-quitar" onclick={pedirQuitar}>Quitar de la lista</button>
      {/if}
    </div>
    <ul class="min-h-0 flex-1 overflow-y-auto" aria-label="Etiquetas" data-testid="etiquetas-lista">
      {#if codigo.trim() !== '' && !porNombre}
        <li class="px-[1em] py-[0.75em]"><button type="button" class="boton-secundario font-bold" disabled={trabajando} data-testid="etiquetas-sumar-codigo" onclick={() => void agregarCodigo(codigo)}>Sumar el código {codigo.trim()}</button></li>
      {/if}
      {#if pendientesVisibles.length > 0}
        <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase" data-testid="etiquetas-pendientes-titulo">Pendientes de imprimir · {pendientesVisibles.length}</li>
        {#each pendientesVisibles as e (e.id)}
          <FilaElegible
            tildada={!destildadas.includes(e.id)}
            onAlternar={() => alternar(e.id)}
            titulo={nombreEtiqueta(e)}
            detalle={e.precioAnteriorCentavos != null && e.origen !== 'ASISTENTE' && e.precioCentavos != null ? `${textoMotivo(e.motivo)} · ${formatearPantalla(e.precioAnteriorCentavos)} → ${formatearPantalla(e.precioCentavos)}` : textoMotivo(e.motivo)}
            nota={e.origen === 'ASISTENTE' ? 'La armó el asistente' : undefined}
            notaTestid="etiqueta-armada-asistente"
            precio={e.precioCentavos != null ? `${formatearPantalla(e.precioCentavos)}${e.pesable === true ? '/kg' : ''}` : ''}
            testid="etiqueta-pendiente"
            datos={{ 'data-producto': String(e.productoId) }}
          />
        {/each}
      {:else if cargando}
        <li class="px-[1em] py-[1em] text-tinta-2">Cargando…</li>
      {/if}
      {#if filasVisibles.length > 0 || (porNombre && sinResultados)}
        <li class="flex min-h-[2.75em] items-center gap-[0.75em] bg-suave px-[1em]">
          <span class="flex-1 text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase" data-testid="etiquetas-titulo-lista">{tituloLista}</span>
          {#if porTildar.length > 1}<button type="button" class="min-h-[2.75em] px-[0.5em] font-bold text-marca" disabled={trabajando} data-testid="etiquetas-tildar-todas" onclick={() => porTildar.forEach(sumarExtra)}>Tildar los {porTildar.length}</button>{/if}
        </li>
      {/if}
      {#each filasVisibles as f (f.productoId)}
        <FilaElegible
          tildada={enExtras.has(f.productoId)}
          onAlternar={() => alternarExtra(f)}
          titulo={f.pesable ? `${f.nombre} (por kilo)` : f.nombre}
          detalle={f.detalle}
          deshabilitada={f.sinPrecio === true}
          enlace={f.sinPrecio && operador.estado.rol !== 'CAJERO' ? { texto: 'Ponerle precio', href: `${hrefGestion('productos')}/${f.productoId}` } : undefined}
          precio={f.precio}
          testid="etiqueta-producto"
          datos={{ 'data-producto': String(f.productoId) }}
        />
      {/each}
      {#if bus.error}
        <li class="px-[1em] py-[0.75em] font-medium text-error-texto" role="alert">{bus.error}</li>
      {:else if sinResultados}
        <li class="px-[1em] py-[0.75em] text-tinta-2">No hay resultados.</li>
      {/if}
      {#if errorTodos}
        <li class="flex items-center gap-[0.75em] px-[1em] py-[0.75em] text-error-texto" role="alert">
          No se pudieron cargar los productos.
          <button type="button" class="boton-secundario" onclick={() => void cargarTodos()}>Reintentar</button>
        </li>
      {:else if !porNombre && cargandoTodos && todos.length === 0}
        <li class="px-[1em] py-[0.75em] text-tinta-2">Cargando…</li>
      {:else if !porNombre && filasTodos.length > filasVisibles.length}
        <li class="px-[1em] py-[0.75em]"><button type="button" class="boton-secundario font-bold" data-testid="etiquetas-mas" onclick={() => (tope += FILAS)}>Mostrar más</button></li>
      {:else if !porNombre && !cargando && !cargandoTodos && filasTodos.length === 0}
        <li class="px-[1em] py-[1.25em] text-tinta-2">{vista === 'recientes' ? 'Ningún otro precio cambió esta semana. Buscá un producto o elegí una categoría.' : 'No hay más productos acá.'}</li>
      {/if}
    </ul>
  </section>

  <section class="flex min-h-0 flex-col gap-[0.75em] rounded-[1em] border border-borde bg-superficie p-[1em]" aria-label="Modelo y vista previa">
    <!-- Con un solo modelo (la clásica) no hay nada que elegir: la columna no se muestra y la vista previa ocupa todo. -->
    {#if hayModelosParaElegir}<span class="shrink-0 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Modelo</span>{/if}
    <div class="flex min-h-0 flex-1 gap-[0.875em]">
      {#if hayModelosParaElegir}<ColumnaModelosEtiqueta {modelos} elegidoId={elegido?.id ?? modeloId} datos={datosVista} deshabilitado={trabajando} onElegir={elegirModelo} />{/if}
      <div class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-[0.75em] rounded-[0.875em] bg-superficie-2 p-[0.75em]" data-testid="etiquetas-vista">
        {#if datosVista !== null && modeloVista !== undefined}
          <div class="flex w-full justify-center text-[1.3em]">
            <VistaEtiquetaModelo svg={modeloVista.svg} alto={modeloVista.alto_px} datos={datosVista} />
          </div>
          {#if nElegidos === 0}
            <span class="text-[0.9375em] font-bold text-tinta-2" data-testid="etiquetas-ejemplo">Ejemplo</span>
          {:else if nElegidos > 1}
          <div class="flex items-center gap-[0.5em]">
            <button type="button" class="boton-fila !size-[2.75em] !p-0 text-[1.25em]" aria-label="Etiqueta anterior" disabled={posVista === 0} data-testid="etiquetas-vista-anterior" onclick={() => (indiceVista = posVista - 1)}>‹</button>
            <span class="num min-w-[4.5em] text-center text-[0.9375em] font-bold text-tinta" data-testid="etiquetas-n-de">{posVista + 1} de {nElegidos}</span>
            <button type="button" class="boton-fila !size-[2.75em] !p-0 text-[1.25em]" aria-label="Etiqueta siguiente" disabled={posVista >= elegidosVista.length - 1} data-testid="etiquetas-vista-siguiente" onclick={() => (indiceVista = posVista + 1)}>›</button>
          </div>
          {/if}
          {#if detalleModelo !== null}
            <p class="m-0 text-center text-[0.9375em] leading-[1.4] text-tinta-2" data-testid="etiquetas-detalle-modelo">
              <b class="text-tinta">{detalleModelo.nombre}</b>{detalleModelo.medida ? ` · ${detalleModelo.medida}` : ''}<br />
              {detalleModelo.trae ? `Trae: ${detalleModelo.trae}` : ''}
            </p>
          {/if}
        {:else}
          <span class="text-tinta-2" data-testid="etiquetas-vista-vacia">Elegí una etiqueta para verla.</span>
        {/if}
      </div>
    </div>
    {#if aviso}
      <div class="flex min-h-[3.25em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo py-[0.25em] pr-[0.25em] pl-[0.75em] text-aviso-texto" role="status" data-testid="aviso-modelo-etiqueta">
        <span class="flex h-[1.75em] w-[1.75em] flex-none items-center justify-center rounded-full bg-aviso font-black text-white" aria-hidden="true">!</span>
        <span class="min-w-0 flex-1 py-[0.25em] pr-[0.5em] text-[0.9375em]"><b>{aviso.titulo}</b> {aviso.resto}</span>
        <button type="button" class="h-[2.75em] w-[2.75em] flex-none rounded-[0.5em] text-[1.125em]" aria-label="Cerrar aviso" onclick={() => (aviso = null)}>✕</button>
      </div>
    {/if}
    {#if conClasica > 0 && elegido !== undefined && clasica !== undefined}
      <p class="shrink-0 rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] text-[0.9375em] text-aviso-texto" role="status" data-testid="etiquetas-con-clasica">! <b>{conClasica === 1 ? '1 sale' : `${conClasica} salen`} con «{clasica.nombre}»:</b> «{elegido.nombre}» {soloPesables(elegido) ? 'es solo para productos por kilo' : 'no trae el precio por kilo'}.</p>
    {/if}
    {#if sinBajar > 0}
      <p class="shrink-0 rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="status" data-testid="etiquetas-oferta-sin-bajar">! {sinBajar === 1 ? '1 producto no bajó de precio' : `${sinBajar} productos no bajaron de precio`}: igual va a decir «OFERTA».</p>
    {/if}
    {#if error}
      <p class="shrink-0 rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="alert">! {error}</p>
    {/if}
    {#if ok}
      <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.625em] font-semibold text-exito-texto" role="status">✓ {ok}</p>
    {/if}
    <button type="button" class="boton-primario h-[3.5em] shrink-0 text-[1.125em]" disabled={trabajando || nElegidos === 0} data-testid="etiquetas-imprimir" onclick={() => void imprimirElegidas()}>{nElegidos === 0 ? 'Elegí qué imprimir' : textoImprimirEtiquetas(nElegidos)}</button>
  </section>
</div>

{#if confirmandoQuitar}
  <ModalConfirmarSimple
    titulo="¿Quitar de la lista?"
    texto={tildadas.length === 1 ? 'Se quita 1 etiqueta pendiente sin imprimirla.' : `Se quitan ${tildadas.length} etiquetas pendientes sin imprimirlas.`}
    detalle="El precio nuevo queda igual en la caja, pero la góndola puede seguir con la etiqueta vieja."
    verbo="Quitar"
    peligro
    testid="modal-quitar-etiquetas"
    alCerrar={() => (confirmandoQuitar = false)}
    alConfirmar={() => void quitarElegidas()}
  />
{/if}
