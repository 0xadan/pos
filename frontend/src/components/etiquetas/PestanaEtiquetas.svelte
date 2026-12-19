<script lang="ts">
  // Pestaña «Etiquetas de góndola» de «Etiquetas y carteles» (T-DIS-18, propuesta 0061, RF-13, RF-15, RN-15; boceto 03).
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
  import { textoElegidos } from '../../lib/etiquetasPantalla'
  import { pngABase64, type ClienteModelosEtiqueta, type DatosEtiqueta, type EtiquetaConImagen, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { PAGINA_PRODUCTOS, type ClienteProductos, type Producto } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import { crearEstadoBusqueda } from '../../stores/busqueda.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'
  import ColumnaModelosEtiqueta from './ColumnaModelosEtiqueta.svelte'
  import FilaElegible from './FilaElegible.svelte'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    modelosApi: ClienteModelosEtiqueta
    productosApi: Pick<ClienteProductos, 'listar'>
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
  }

  // svelte-ignore state_referenced_locally
  const clienteNombres = busquedaApi ?? crearClienteBusqueda(api)
  const buscador = crearEstadoBusqueda({ buscar: (_tipo, texto) => clienteNombres.consultarNombre(texto) })
  buscador.abrir('articulo')
  const bus = buscador.estado

  let etiquetas = $state<Etiqueta[]>([])
  let destildadas = $state<number[]>([])
  let extras = $state<Extra[]>([])
  let todos = $state<Producto[]>([])
  let hayMas = $state(false)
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
    const aparte = extras.map((x): FilaProducto => ({ productoId: x.productoId, nombre: x.nombre, precio: x.precio, pesable: x.pesable }))
    const resto: FilaProducto[] = porNombre
      ? bus.resultados.map((f) => ({ productoId: f.productoId, nombre: f.nombre, precio: precioResultado(f), pesable: f.tipo === 'PESABLE', marca: f.marca }))
      : [...todos]
          .sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
          .map((p) => ({ productoId: p.id, nombre: p.nombre, precio: precioProducto(p), pesable: p.tipo === 'PESABLE' }))
    return [...aparte, ...resto.filter((f) => !enCola.has(f.productoId) && !enExtras.has(f.productoId))]
  })

  interface FilaProducto {
    productoId: number
    nombre: string
    precio: string
    pesable: boolean
    marca?: string | null
  }

  function precioProducto(p: Producto): string {
    const c = p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos
    return c === null ? 'Sin precio' : `${formatearPantalla(c)}${p.tipo === 'PESABLE' ? '/kg' : ''}`
  }

  // --- Lo elegido (pendientes tildados y después los sumados) para la vista previa y el fiambre ---
  const primero = $derived<{ etiquetaId?: number; productoId: number } | null>(
    tildadas[0] !== undefined ? { etiquetaId: tildadas[0].id, productoId: tildadas[0].productoId } : extras[0] !== undefined ? { productoId: extras[0].productoId } : null,
  )
  const claveVista = $derived(primero === null ? '' : primero.etiquetaId !== undefined ? `e${primero.etiquetaId}` : `p${primero.productoId}`)
  const hayPesable = $derived(tildadas.some((e) => e.pesable === true) || extras.some((x) => x.pesable))
  const clasica = $derived(modelos.find((m) => m.clasica))
  const elegido = $derived(modelos.find((m) => m.id === modeloId) ?? clasica)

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

  // Con un fiambre elegido, un modelo sin precio por kilo y cada 100 g vuelve a la clásica para todo el lote (D9).
  $effect(() => {
    const m = elegido
    if (m !== undefined && hayPesable && !m.clasica && !m.para_pesables && clasica !== undefined) {
      aviso = { titulo: `«${m.nombre}» no sirve para fiambres.`, resto: `Con un fiambre en la lista se imprime con «${clasica.nombre}».` }
      modeloId = clasica.id
    }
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

  async function cargarTodos(mas = false): Promise<void> {
    cargandoTodos = true
    errorTodos = false
    try {
      const desdeId = mas ? todos.reduce((m, p) => Math.max(m, p.id), 0) : undefined
      const pagina = await productosApi.listar(desdeId === undefined ? undefined : { desdeId })
      todos = mas ? [...todos, ...pagina] : pagina
      hayMas = pagina.length >= PAGINA_PRODUCTOS
    } catch {
      errorTodos = true
    } finally {
      cargandoTodos = false
    }
  }

  export function enfocarCampo(): void {
    campo?.focus()
  }

  /** Lectura del lector o código escrito + Enter: lo suma a la cola, tildado (RN-15). */
  export async function agregarCodigo(c: string): Promise<void> {
    if (trabajando || c.trim() === '') return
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
    if (enCola.has(f.productoId) || enExtras.has(f.productoId)) return
    extras = [...extras, { productoId: f.productoId, nombre: f.nombre, precio: f.precio, pesable: f.pesable }]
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
      sumarExtra({ productoId: f.productoId, nombre: f.nombre, precio: precioResultado(f), pesable: f.tipo === 'PESABLE' })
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

  /** Suma a la cola los productos tildados de «Todos los productos» y devuelve los ids de lo que se imprime. */
  async function idsParaImprimir(): Promise<number[]> {
    const ids = tildadas.map((e) => e.id)
    for (const x of [...extras]) {
      const e = await etiquetasApi.agregarProducto(x.productoId)
      ids.push(e.id)
      extras = extras.filter((y) => y.productoId !== x.productoId)
    }
    return ids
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
      const ids = await idsParaImprimir()
      const m = elegido
      if (m !== undefined && !m.clasica) await imprimirConModelo(ids, m)
      else {
        mostrarResultado(await etiquetasApi.imprimir(ids))
        await recargar()
      }
    } catch (e) {
      error = mensajeError(e)
      await recargar()
    } finally {
      trabajando = false
    }
  }

  /** «Quitar de la lista»: descarta de la cola las pendientes tildadas y destilda las sumadas. */
  async function quitarElegidas(): Promise<void> {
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
    campo?.focus()
  })
</script>

<div class="grid min-h-0 flex-1 grid-cols-[1fr_1.03fr] gap-[1em]" data-testid="pestana-etiquetas">
  <section class="flex min-h-0 flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" aria-label="Productos">
    <div class="shrink-0 p-[0.875em]">
      <Buscador bind:valor={codigo} bind:campo indicacion="Nombre o código" etiqueta="Buscar por nombre o código" testid="etiquetas-buscar" oninput={escribir} onkeydown={teclaCampo} />
    </div>
    <div class="flex shrink-0 items-center gap-[0.75em] border-y border-superficie-2 px-[1em] py-[0.375em]">
      <label class="flex flex-1 cursor-pointer items-center gap-[0.75em]">
        <input type="checkbox" class="size-[1.5em] accent-tinta" aria-label="Elegir todos" checked={nElegidos > 0 && destildadas.length === 0 && extras.length === 0} indeterminate={nElegidos > 0 && (destildadas.length > 0 || extras.length > 0)} onchange={alternarTodos} />
        <span class="font-bold" data-testid="etiquetas-elegidos">{textoElegidos(nElegidos)}</span>
      </label>
      <button type="button" class="boton-secundario font-bold" disabled={trabajando || nElegidos === 0} data-testid="etiquetas-quitar" onclick={() => void quitarElegidas()}>Quitar de la lista</button>
    </div>
    <ul class="min-h-0 flex-1 overflow-y-auto" aria-label="Etiquetas" data-testid="etiquetas-lista">
      {#if pendientesVisibles.length > 0}
        <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase" data-testid="etiquetas-pendientes-titulo">Pendientes de imprimir · {etiquetas.length}</li>
        {#each pendientesVisibles as e (e.id)}
          <FilaElegible
            tildada={!destildadas.includes(e.id)}
            onAlternar={() => alternar(e.id)}
            titulo={nombreEtiqueta(e)}
            detalle={e.precioAnteriorCentavos != null && e.origen !== 'ASISTENTE' ? `${textoMotivo(e.motivo)} · antes ${formatearPantalla(e.precioAnteriorCentavos)}` : textoMotivo(e.motivo)}
            nota={e.origen === 'ASISTENTE' ? 'La armó el asistente' : undefined}
            notaTestid="etiqueta-armada-asistente"
            chip="Pendiente"
            precio={e.precioCentavos != null ? formatearPantalla(e.precioCentavos) : ''}
            testid="etiqueta-pendiente"
            datos={{ 'data-producto': String(e.productoId) }}
          />
        {/each}
      {:else if cargando}
        <li class="px-[1em] py-[1em] text-tinta-2">Cargando…</li>
      {/if}
      {#if filasTodos.length > 0 || (porNombre && sinResultados)}
        <li class="bg-suave px-[1em] py-[0.5em] text-[0.75em] font-bold tracking-[0.08em] text-tinta-2 uppercase">{porNombre ? 'Resultados' : 'Todos los productos'}</li>
      {/if}
      {#each filasTodos as f (f.productoId)}
        <FilaElegible
          tildada={enExtras.has(f.productoId)}
          onAlternar={() => alternarExtra(f)}
          titulo={f.pesable ? `${f.nombre} (por kilo)` : f.nombre}
          detalle={f.marca ?? undefined}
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
      {:else if !porNombre && hayMas}
        <li class="px-[1em] py-[0.75em]"><button type="button" class="boton-secundario font-bold" disabled={cargandoTodos} data-testid="etiquetas-mas" onclick={() => void cargarTodos(true)}>Mostrar más</button></li>
      {:else if !porNombre && !cargando && !cargandoTodos && etiquetas.length === 0 && filasTodos.length === 0}
        <li class="px-[1em] py-[1.25em] text-tinta-2">No hay productos.</li>
      {/if}
    </ul>
  </section>

  <section class="flex min-h-0 flex-col gap-[0.75em] rounded-[1em] border border-borde bg-superficie p-[1em]" aria-label="Modelo y vista previa">
    <span class="shrink-0 text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">Modelo</span>
    <div class="flex min-h-0 flex-1 gap-[0.875em]">
      <ColumnaModelosEtiqueta {modelos} elegidoId={elegido?.id ?? modeloId} datos={datosVista} {hayPesable} deshabilitado={trabajando} onElegir={elegirModelo} />
      <div class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-[0.75em] rounded-[0.875em] bg-superficie-2 p-[0.75em]" data-testid="etiquetas-vista">
        {#if datosVista !== null && elegido !== undefined}
          <div class="flex w-full justify-center [&>*]:max-w-full">
            <VistaEtiquetaModelo svg={elegido.svg} alto={elegido.alto_px} datos={datosVista} />
          </div>
          <span class="num text-[0.9375em] text-tinta-2" data-testid="etiquetas-n-de">1 de {nElegidos}</span>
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
    {#if error}
      <p class="shrink-0 rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[1em] py-[0.625em] font-semibold text-aviso-texto" role="alert">! {error}</p>
    {/if}
    {#if ok}
      <p class="shrink-0 rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.625em] font-semibold text-exito-texto" role="status">✓ {ok}</p>
    {/if}
    <button type="button" class="boton-primario h-[3.5em] shrink-0 text-[1.125em]" disabled={trabajando || nElegidos === 0} data-testid="etiquetas-imprimir" onclick={() => void imprimirElegidas()}>{textoImprimirEtiquetas(nElegidos)}</button>
  </section>
</div>
