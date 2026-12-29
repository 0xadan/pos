<script lang="ts">
  // Pestaña «Para imprimir» (lámina P-Etiquetas y P-Etiquetas-falla; RF-13, RF-15, RN-15). Izquierda: la cola «En
  // la cola» con el buscador (por nombre o código), «Sumar por categoría…», la tabla con casillas y «Quitar» por
  // renglón. Derecha: «Cómo salen» (modelo, vista previa del renglón elegido e «Imprimir N etiquetas»).
  // La lectura del lector (RN-15) suma el código a la cola. Si la impresora falla, lo que no salió queda pendiente.
  // Las copias no existen en la API de la cola (cada etiqueta sale una vez): sin contador.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { crearClienteBusqueda, type ClienteBusqueda, type FilaBusqueda } from '../../lib/busqueda'
  import { esBusquedaPorNombre, precioResultado } from '../../lib/colaEtiquetasBusqueda'
  import { formatearPantalla } from '../../lib/dinero'
  import { destildadasAlMarcarTodas } from '../../lib/etiquetasPantalla'
  import { textoImprimirEtiquetas, type ClienteEtiquetas, type Etiqueta, type MotivoEtiqueta, type ResultadoImpresion } from '../../lib/etiquetasApi'
  import { etiquetaAPng } from '../../lib/etiquetaModeloRaster'
  import { pngABase64, sirvePara, soloPesables, type ClienteModelosEtiqueta, type DatosEtiqueta, type EtiquetaConImagen, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { PAGINA_PRODUCTOS, type Categoria, type ClienteProductos, type Producto } from '../../lib/productosApi'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { crearEstadoBusqueda } from '../../stores/busqueda.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    etiquetasApi: ClienteEtiquetas
    modelosApi: ClienteModelosEtiqueta
    productosApi: Pick<ClienteProductos, 'listar'> & Partial<Pick<ClienteProductos, 'listarCategorias'>>
    /** Búsqueda por nombre (T-DIS-14); sin él se usa el consultor de la sesión. */
    busquedaApi?: Pick<ClienteBusqueda, 'consultarNombre'>
    /** Productos que otra pantalla pidió (la ficha de un producto): se suman a la cola y quedan como lo único tildado. */
    productosPedidos?: readonly number[]
    /** Cantidad de pendientes cada vez que cambia la cola (el contador de la pestaña). */
    nPendientes?: number
  }
  let { etiquetasApi, modelosApi, productosApi, busquedaApi, productosPedidos = [], nPendientes = $bindable(0) }: Props = $props()

  const MOTIVOS: Record<MotivoEtiqueta, string> = {
    AUMENTO_MASIVO: 'Cambió el precio',
    PRECIO_MANUAL: 'Cambió el precio',
    PRODUCTO_NUEVO: 'Producto nuevo',
    MANUAL: 'La pediste vos',
  }

  // svelte-ignore state_referenced_locally
  const clienteNombres = busquedaApi ?? crearClienteBusqueda(api)
  const buscador = crearEstadoBusqueda({ buscar: (_tipo, texto) => clienteNombres.consultarNombre(texto) })
  buscador.abrir('articulo')
  const bus = buscador.estado

  let etiquetas = $state<Etiqueta[]>([])
  let destildadas = $state<number[]>([])
  /** El renglón que se ve en «Cómo salen». */
  let elegidaId = $state<number | null>(null)
  let categorias = $state<Categoria[]>([])
  let categoria = $state('')
  let confirmando = $state<{ ids: number[] } | null>(null)
  let codigo = $state('')
  let cargando = $state(true)
  let trabajando = $state(false)
  let error = $state<string | null>(null)
  /** No se pudo leer la cola: no se sabe qué hay, así que no se muestra ni se imprime. */
  let errorCarga = $state<string | null>(null)
  /** Lo que pidió otra pantalla todavía no se sumó (no se había podido leer la cola). */
  let pedidosPorAplicar = true
  /** La impresora cortó: lo que falta sigue en la cola y se ofrece mandarlo de nuevo. */
  let fallaImpresora = $state(false)
  let ok = $state<string | null>(null)
  let aviso = $state<{ titulo: string; resto: string } | null>(null)
  let campo = $state<HTMLInputElement>()
  let modelos = $state<ModeloConSvg[]>([])
  let modeloId = $state(0)
  let datosVista = $state<DatosEtiqueta | null>(null)
  /** Solo el Dueño puede preguntar por la impresora; sin respuesta no se muestra el renglón. */
  let impresora = $state<boolean | null>(null)
  let anchoLista = $state(0)

  const porNombre = $derived(esBusquedaPorNombre(codigo))
  const sinResultados = $derived(porNombre && bus.buscado && !bus.cargando && bus.error === null && bus.resultados.length === 0)
  const resultados = $derived(porNombre ? bus.resultados.filter((f) => f.tipo !== 'PRECIO_LIBRE') : [])

  const sinPrecio = (e: Etiqueta): boolean => e.precioCentavos === null
  const tildadas = $derived(etiquetas.filter((e) => !destildadas.includes(e.id) && !sinPrecio(e)))
  const seleccion = $derived(new Set(tildadas.map((e) => e.id)))
  const nElegidos = $derived(tildadas.length)
  const elegida = $derived(etiquetas.find((e) => e.id === elegidaId) ?? tildadas[0] ?? etiquetas[0])

  // Angosta (1024): «Por qué» se saca para que entre el nombre.
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    ...(anchoLista > 0 && anchoLista < 700 ? [] : [{ id: 'motivo', titulo: 'Por qué', ancho: 150 }]),
    { id: 'precio', titulo: 'Precio', ancho: anchoLista > 0 && anchoLista < 700 ? 190 : 210 },
    { id: 'quitar', titulo: 'Quitar', tituloOculto: true, derecha: true, ancho: 70 },
  ])

  const clasica = $derived(modelos.find((m) => m.clasica))
  const elegido = $derived(modelos.find((m) => m.id === modeloId) ?? clasica)
  /** A cuántas de las elegidas no les sirve el modelo: salen con la clásica (propuesta 0068). */
  const conClasica = $derived.by(() => {
    const m = elegido
    return m === undefined ? 0 : tildadas.filter((e) => !sirvePara(m, e.pesable === true)).length
  })
  /** Con qué modelo sale la que se está mirando. */
  const modeloVista = $derived(elegido !== undefined && datosVista !== null && !sirvePara(elegido, datosVista.pesable) ? clasica : elegido)
  /** Con «Oferta», cuántas de las elegidas no bajaron de precio (dirían OFERTA sin serlo). */
  const sinBajar = $derived(
    elegido?.fabrica === 'oferta'
      ? tildadas.filter((e) => e.pesable !== true && (e.precioAnteriorCentavos == null || e.precioCentavos == null || e.precioAnteriorCentavos <= e.precioCentavos)).length
      : 0,
  )

  let vuelta = 0
  const claveVista = $derived(elegida === undefined ? '' : `e${elegida.id}`)
  $effect(() => {
    const k = claveVista
    const mia = ++vuelta
    const e = untrack(() => elegida)
    if (k === '' || e === undefined) {
      datosVista = null
      return
    }
    modelosApi
      .datos([e.id])
      .then((l) => l[0] ?? null)
      .then(
        (d) => {
          if (mia === vuelta) datosVista = d
        },
        () => {
          if (mia === vuelta) datosVista = null
        },
      )
  })

  function limpiarAvisos(): void {
    error = null
    fallaImpresora = false
    ok = null
  }

  /** Los modelos activos, cada uno con su dibujo para la vista; arranca en el predeterminado. */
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
      errorCarga = null
    } catch (e) {
      errorCarga = mensajeError(e)
    } finally {
      cargando = false
    }
    // Lo que pidió otra pantalla va apenas la cola se lee bien, por el camino que sea (también al escanear).
    if (errorCarga === null && pedidosPorAplicar) await aplicarPedidos()
  }

  let releyendo = $state(false)
  async function reintentarCarga(): Promise<void> {
    if (releyendo) return
    releyendo = true
    await recargar()
    releyendo = false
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
    limpiarAvisos()
    try {
      const e = await etiquetasApi.agregarCodigo(c)
      codigo = ''
      buscador.escribir('')
      ok = `Agregada: ${e.nombre}.`
      await recargar()
      destildadas = destildadas.filter((id) => id !== e.id)
      elegidaId = e.id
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

  /** Suma a la cola el producto de un resultado de la búsqueda (o lo señala si ya está). */
  async function sumarProducto(f: FilaBusqueda): Promise<void> {
    if (trabajando) return
    if ((f.tipo === 'PESABLE' ? f.precioKgCentavos : f.precioVentaCentavos) === null) {
      error = `${f.nombre} no tiene precio: ponéselo para imprimir su etiqueta.`
      return
    }
    trabajando = true
    limpiarAvisos()
    try {
      const ya = etiquetas.find((e) => e.productoId === f.productoId)
      const e = ya ?? (await etiquetasApi.agregarProducto(f.productoId))
      codigo = ''
      buscador.escribir('')
      await recargar()
      destildadas = destildadas.filter((id) => id !== e.id)
      elegidaId = e.id
    } catch (e) {
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  /** «Sumar por categoría…»: todos los productos activos con precio de esa categoría que todavía no están. */
  async function sumarCategoria(id: string): Promise<void> {
    categoria = ''
    if (id === '' || trabajando) return
    trabajando = true
    limpiarAvisos()
    let sumadas = 0
    try {
      const juntos: Producto[] = []
      for (;;) {
        const desdeId = juntos.length > 0 ? juntos[juntos.length - 1].id : undefined
        const pagina = await productosApi.listar({ categoriaId: Number(id), ...(desdeId === undefined ? {} : { desdeId }) })
        juntos.push(...pagina)
        if (pagina.length < PAGINA_PRODUCTOS) break
      }
      const en = new Set(etiquetas.map((e) => e.productoId))
      for (const p of juntos) {
        if (p.tipo === 'PRECIO_LIBRE' || en.has(p.id) || (p.tipo === 'PESABLE' ? p.precioKgCentavos : p.precioVentaCentavos) === null) continue
        await etiquetasApi.agregarProducto(p.id)
        sumadas++
      }
      ok = sumadas === 0 ? 'No había nada más para sumar de esa categoría.' : sumadas === 1 ? 'Se sumó 1 etiqueta.' : `Se sumaron ${sumadas} etiquetas.`
    } catch (e) {
      error = mensajeError(e)
    } finally {
      await recargar()
      trabajando = false
    }
  }

  /** Enter: con solo dígitos suma ese código; con letras suma el resultado resaltado. */
  async function enviarCampo(): Promise<void> {
    if (codigo.trim() === '') return
    if (!porNombre) {
      await agregarCodigo(codigo)
      return
    }
    try {
      const f: FilaBusqueda | null = await buscador.elegir()
      if (f !== null) await sumarProducto(f)
    } catch (e) {
      error = mensajeError(e)
    }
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

  function marcar(id: number, marcada: boolean): void {
    const e = etiquetas.find((x) => x.id === id)
    if (e !== undefined && sinPrecio(e)) {
      error = `${e.nombre} no tiene precio: ponéselo para imprimir su etiqueta.`
      return
    }
    destildadas = marcada ? destildadas.filter((x) => x !== id) : [...destildadas, id]
    elegidaId = id
  }

  function marcarTodas(marcada: boolean): void {
    destildadas = destildadasAlMarcarTodas(etiquetas, destildadas, marcada)
  }

  function elegirModelo(valor: string): void {
    modeloId = Number(valor)
    aviso = null
  }

  /** El resultado de una impresión (clásica o con modelo): lo impreso sale de la cola y el resto queda pendiente. */
  function mostrarResultado(r: ResultadoImpresion, total: number): void {
    if (r.fallidaId !== null) {
      error = `${r.mensaje || 'La impresora no respondió.'} Se imprimieron ${r.impresas.length} de ${total}.`
      fallaImpresora = true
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
      mostrarResultado({ impresas: r.impresas, fallidaId: r.fallida_id, mensaje: r.mensaje }, ids.length)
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
      mostrarResultado(r, ids.length)
      aviso = { titulo: `El modelo «${m.nombre}» no se pudo armar.`, resto: 'Las etiquetas salieron con la clásica.' }
      await recargar()
    } catch (e) {
      error = mensajeError(e)
      await recargar()
    }
  }

  export async function imprimirElegidas(): Promise<void> {
    if (trabajando || errorCarga !== null) return
    if (nElegidos === 0) {
      error = 'No hay etiquetas elegidas.'
      return
    }
    trabajando = true
    limpiarAvisos()
    aviso = null
    try {
      const lista = tildadas.map((e) => ({ id: e.id, pesable: e.pesable === true }))
      const m = elegido
      const conModelo = m === undefined || m.clasica ? [] : lista.filter((x) => sirvePara(m, x.pesable)).map((x) => x.id)
      const resto = lista.map((x) => x.id).filter((id) => !conModelo.includes(id))
      if (m === undefined || conModelo.length === 0) {
        mostrarResultado(await etiquetasApi.imprimir(resto), resto.length)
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
            mostrarResultado(await etiquetasApi.imprimir(resto), resto.length)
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
      // P-Etiquetas-falla: después de imprimir (salga o falle) el buscador queda listo para seguir escaneando.
      await tick()
      campo?.focus()
    }
  }

  async function quitar(ids: number[]): Promise<void> {
    confirmando = null
    if (trabajando || ids.length === 0) return
    trabajando = true
    limpiarAvisos()
    try {
      for (const id of ids) await etiquetasApi.descartar(id)
      ok = ids.length === 1 ? 'Se quitó 1 etiqueta.' : `Se quitaron ${ids.length} etiquetas.`
    } catch (e) {
      error = mensajeError(e)
    } finally {
      await recargar()
      trabajando = false
    }
  }

  /** Productos que pidió otra pantalla: entran a la cola y quedan como lo único tildado. */
  async function aplicarPedidos(): Promise<void> {
    pedidosPorAplicar = false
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

  async function mirarImpresora(): Promise<void> {
    if (operador.estado.rol === 'CAJERO') return
    try {
      const r = await api.pedir<{ encontrada: boolean }>('GET', '/api/impresora/estado')
      impresora = r.encontrada === true
    } catch {
      impresora = null
    }
  }

  onMount(() => {
    void recargar()
    void cargarModelos()
    void mirarImpresora()
    void productosApi.listarCategorias?.().then(
      (l) => (categorias = l.filter((c) => c.activo).sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))),
      () => undefined,
    )
    campo?.focus()
  })
</script>

{#snippet celda(e: Etiqueta, c: ColumnaTabla)}
  {#if c.id === 'producto'}
    {e.nombre}
  {:else if c.id === 'motivo'}
    {MOTIVOS[e.motivo]}
    {#if e.origen === 'ASISTENTE'}<span class="block text-minimo text-tinta-suave" data-testid="etiqueta-armada-asistente">La armó el asistente</span>{/if}
  {:else if c.id === 'precio'}
    {#if sinPrecio(e)}
      <span class="inline-flex items-center gap-1 text-detalle font-semibold text-atencion"><Icono nombre="atencion" tamano={13} />Sin precio: no se imprime</span>
    {:else if e.precioCentavos != null}
      {e.precioAnteriorCentavos != null && e.origen !== 'ASISTENTE' && e.precioAnteriorCentavos !== e.precioCentavos ? `${formatearPantalla(e.precioAnteriorCentavos)} → ` : ''}{formatearPantalla(e.precioCentavos)}{e.pesable === true ? ' el kilo' : ''}
    {/if}
  {:else}
    <!-- El clic no tiene que elegir el renglón. -->
    <span class="flex justify-end">
      <Boton tamano="renglon" data-testid="etiqueta-quitar" aria-label="Quitar {e.nombre}" disabled={trabajando} onclick={(ev) => { ev.stopPropagation(); void quitar([e.id]) }}>Quitar</Boton>
    </span>
  {/if}
{/snippet}

<div class="flex min-h-0 flex-1 gap-3 text-texto" data-testid="pestana-etiquetas">
  <Panel titulo="En la cola" class="min-w-0 flex-[1.5]" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
    {#snippet acciones()}
      {#if etiquetas.length > 0 && errorCarga === null}
        <Boton tamano="encabezado" data-testid="etiquetas-quitar" disabled={trabajando} onclick={() => (confirmando = { ids: etiquetas.map((e) => e.id) })}>Vaciar la cola</Boton>
      {/if}
    {/snippet}
    {#if error}
      <Aviso tipo="error" rol="alert" testid="etiquetas-error" titulo={error} texto={fallaImpresora && nElegidos > 0 && errorCarga === null ? (nElegidos === 1 ? 'La que falta sigue en la cola.' : `Las ${nElegidos} que faltan siguen en la cola.`) : undefined} accion={fallaImpresora && nElegidos > 0 && errorCarga === null ? { texto: nElegidos === 1 ? 'Imprimir la que falta' : `Imprimir las ${nElegidos} que faltan`, onclick: () => void imprimirElegidas(), testid: 'etiquetas-reimprimir' } : undefined} />
    {/if}
    {#if ok}<Aviso tipo="listo" titulo={ok} onCerrar={() => (ok = null)} />{/if}
    <div class="flex items-center gap-2">
      <div class="relative min-w-0 flex-1">
        <Buscador bind:elemento={campo} value={codigo} etiqueta="Escaneá o buscá un producto para sumar su etiqueta" data-testid="etiquetas-buscar" oninput={(ev) => escribir(ev.currentTarget.value)} onkeydown={teclaCampo} />
        {#if codigo.trim() !== ''}
          <ul class="absolute top-full right-0 left-0 z-10 mt-1 max-h-80 overflow-y-auto rounded-control border border-borde-control bg-superficie" aria-label="Resultados" data-testid="etiquetas-resultados">
            {#if !porNombre}
              <li><button type="button" class="w-full cursor-pointer border-0 bg-transparent px-3 py-2 text-left font-semibold hover:bg-azul-muy-claro" disabled={trabajando} data-testid="etiquetas-sumar-codigo" onclick={() => void agregarCodigo(codigo)}>Sumar el código {codigo.trim()}</button></li>
            {/if}
            {#each resultados as f, i (f.productoId)}
              <li class="border-b border-linea-renglon last:border-b-0">
                <button type="button" class="flex w-full cursor-pointer items-center gap-2 border-0 px-3 py-2 text-left hover:bg-azul-muy-claro {i === bus.seleccion ? 'bg-azul-claro' : 'bg-transparent'}" disabled={trabajando} data-testid="etiqueta-producto" onclick={() => void sumarProducto(f)}>
                  <span class="min-w-0 flex-1 truncate">{f.nombre}{f.tipo === 'PESABLE' ? ' (por kilo)' : ''}{f.marca ? ` · ${f.marca}` : ''}</span>
                  <span class="num shrink-0 text-tinta-suave">{precioResultado(f)}</span>
                </button>
              </li>
            {/each}
            {#if bus.error}
              <li class="px-3 py-2 font-medium text-error" role="alert">{bus.error}</li>
            {:else if sinResultados}
              <li class="px-3 py-2 text-tinta-suave">No hay resultados.</li>
            {/if}
          </ul>
        {/if}
      </div>
      <div class="w-50 shrink-0 max-xl:w-42">
        <ListaElegir bind:value={categoria} etiqueta="Sumar por categoría" disabled={trabajando || categorias.length === 0} data-testid="etiquetas-categoria" onchange={(v) => void sumarCategoria(v)}>
          <option value="">Sumar por categoría…</option>
          {#each categorias as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
        </ListaElegir>
      </div>
    </div>
    <div class="flex min-h-0 flex-1 flex-col" bind:clientWidth={anchoLista}>
      {#if cargando}
        <Cargando />
      {:else if errorCarga !== null}
        <ErrorCarga mensaje="No se pudieron leer las etiquetas." texto={errorCarga} ocupado={releyendo} onReintentar={() => void reintentarCarga()} />
      {:else if etiquetas.length === 0}
        <EstadoVacio titulo="No hay etiquetas para imprimir." texto="Entran solas cuando cambia un precio o se crea un producto. También podés buscar o escanear uno." testid="etiquetas-vacio" />
      {:else}
        <Tabla altoFila={40} {columnas} filas={etiquetas} clave={(e) => e.id} {celda} etiqueta="Cola de etiquetas" elegida={elegida?.id ?? null} onElegir={(e) => (elegidaId = e.id)} {seleccion} onSeleccionar={marcar} onSeleccionarTodas={marcarTodas} marcables={etiquetas.filter((e) => !sinPrecio(e)).length} nombreFila={(e) => e.nombre} testid="etiquetas-lista" testidFila={() => 'etiqueta-pendiente'} />
      {/if}
    </div>
  </Panel>

  <Panel titulo="Cómo salen" class="w-105 shrink-0 max-xl:w-80" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
    <ListaElegir rotulo="Modelo" value={String(elegido?.id ?? '')} disabled={trabajando || modelos.length === 0} data-testid="etiquetas-modelo" onchange={elegirModelo}>
      {#each modelos as m (m.id)}<option value={String(m.id)}>{m.nombre}</option>{/each}
    </ListaElegir>
    <div class="flex shrink-0 items-center justify-center rounded-control border border-linea bg-fondo p-4.5" data-testid="etiquetas-vista">
      {#if datosVista !== null && modeloVista !== undefined}
        <div class="flex w-78 max-w-full justify-center border border-black bg-white text-[1.15rem]">
          <VistaEtiquetaModelo svg={modeloVista.svg} alto={modeloVista.alto_px} datos={datosVista} />
        </div>
      {:else}
        <span class="py-6 text-tinta-suave" data-testid="etiquetas-vista-vacia">Elegí una etiqueta para verla.</span>
      {/if}
    </div>
    {#if impresora !== null}
      <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
        <div class="flex h-7.5 items-center justify-between px-2.5">
          <dt>Impresora</dt>
          <dd class="m-0 inline-flex items-center gap-1 font-bold {impresora ? '' : 'text-atencion'}" data-testid="etiquetas-impresora">
            {#if !impresora}<Icono nombre="atencion" tamano={13} />{/if}{impresora ? 'Epson · lista' : 'Epson · no se encontró'}
          </dd>
        </div>
      </dl>
    {/if}
    <span class="min-h-0 flex-1"></span>
    {#if aviso}
      <Aviso tipo="atencion" titulo={aviso.titulo} texto={aviso.resto} testid="aviso-modelo-etiqueta" onCerrar={() => (aviso = null)} />
    {/if}
    {#if conClasica > 0 && elegido !== undefined && clasica !== undefined}
      <Aviso tipo="atencion" testid="etiquetas-con-clasica" titulo={`${conClasica === 1 ? '1 sale' : `${conClasica} salen`} con «${clasica.nombre}»:`} texto={`«${elegido.nombre}» ${soloPesables(elegido) ? 'es solo para productos por kilo' : 'no trae el precio por kilo'}.`} />
    {/if}
    {#if sinBajar > 0}
      <Aviso tipo="atencion" testid="etiquetas-oferta-sin-bajar" titulo={`${sinBajar === 1 ? '1 producto no bajó de precio' : `${sinBajar} productos no bajaron de precio`}: igual va a decir «OFERTA».`} />
    {/if}
    <Boton variante="principal" tamano="codigo" icono="impresora" class="w-full" disabled={trabajando || nElegidos === 0 || errorCarga !== null} data-testid="etiquetas-imprimir" onclick={() => void imprimirElegidas()}>{nElegidos === 0 ? 'Elegí qué imprimir' : textoImprimirEtiquetas(nElegidos)}</Boton>
  </Panel>
</div>

{#if confirmando}
  <ModalConfirmarSimple
    titulo="¿Vaciar la cola?"
    texto={confirmando.ids.length === 1 ? 'Se quita 1 etiqueta pendiente sin imprimirla.' : `Se quitan ${confirmando.ids.length} etiquetas pendientes sin imprimirlas.`}
    detalle="El precio nuevo queda igual en la caja, pero la góndola puede seguir con la etiqueta vieja."
    verbo="Quitar"
    peligro
    testid="modal-quitar-etiquetas"
    alCerrar={() => (confirmando = null)}
    alConfirmar={() => void quitar(confirmando?.ids ?? [])}
  />
{/if}
