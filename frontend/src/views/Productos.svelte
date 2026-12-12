<script lang="ts">
  // Pantalla de gestión de productos (RF-12, RF-13, RF-15, RF-40, CP-13,
  // sección 11). Pestañas Productos / Categorías y rubros / Aumento /
  // Etiquetas. Sin modos de la caja: la lectura del lector va al campo de
  // código de la pestaña abierta (alta → consulta del EAN; cola → agrega la
  // etiqueta; lista → busca el código). Plan T-PC1-20, tanda C.
  import { onMount } from 'svelte'
  import AumentoMasivo from '../components/productos/AumentoMasivo.svelte'
  import ExportarPLU from '../components/productos/ExportarPLU.svelte'
  import ColaEtiquetas from '../components/productos/ColaEtiquetas.svelte'
  import FormProducto from '../components/productos/FormProducto.svelte'
  import ListaProductos from '../components/productos/ListaProductos.svelte'
  import RubrosCategorias from '../components/productos/RubrosCategorias.svelte'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { crearClienteProductos, type Categoria, type Rubro } from '../lib/productosApi'
  import { crearClienteProveedores, type Proveedor } from '../lib/proveedores'
  import { conexion } from '../stores/conexion.svelte'
  import { api, sesion } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const productosApi = crearClienteProductos(api)
  const eanApi = crearClienteEAN(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const proveedoresApi = crearClienteProveedores(api)

  type Pestana = 'productos' | 'categorias' | 'aumento' | 'etiquetas'
  const PESTANAS: Array<{ id: Pestana; texto: string }> = [
    { id: 'productos', texto: 'Productos' },
    { id: 'categorias', texto: 'Categorías y rubros' },
    { id: 'aumento', texto: 'Aumento' },
    { id: 'etiquetas', texto: 'Etiquetas' },
  ]

  let pestana = $state<Pestana>('productos')
  let rubros = $state<Rubro[]>([])
  let categorias = $state<Categoria[]>([])
  let proveedores = $state<Proveedor[]>([])
  let errorGeneral = $state<string | null>(null)

  // Formulario: null = cerrado; 'nuevo' = alta; número = edición.
  let formAbierto = $state<'nuevo' | number | null>(null)
  let codigoInicial = $state('')
  let formClave = $state(0)

  let lista = $state<ReturnType<typeof ListaProductos>>()
  let form = $state<ReturnType<typeof FormProducto>>()
  let cola = $state<ReturnType<typeof ColaEtiquetas>>()

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargarListas(): Promise<void> {
    try {
      const [r, c, p] = await Promise.all([
        productosApi.listarRubros(),
        productosApi.listarCategorias(),
        proveedoresApi.listarActivos(),
      ])
      rubros = r
      categorias = c
      proveedores = p
      errorGeneral = null
    } catch (e) {
      errorGeneral = mensajeError(e)
    }
  }

  function abrirNuevo(codigo = ''): void {
    codigoInicial = codigo
    formAbierto = 'nuevo'
    formClave++
  }

  function abrir(id: number): void {
    codigoInicial = ''
    formAbierto = id
    formClave++
  }

  function cerrarForm(): void {
    formAbierto = null
    void lista?.recargar()
  }

  function alLeer(codigo: string): void {
    if (pestana === 'productos') {
      if (formAbierto !== null && form) form.recibirLectura(codigo)
      else lista?.buscarCodigo(codigo)
    } else if (pestana === 'etiquetas') {
      void cola?.agregarCodigo(codigo)
    }
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cargarListas()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => alLeer(codigo),
    })
  })
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <div class="flex items-center gap-4">
    <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
    <a class="rounded-lg border border-slate-300 px-3 py-1.5 text-sm font-medium text-slate-800 hover:bg-slate-50" href="#/">
      Volver a caja
    </a>
  </div>
  <IndicadorConexion estado={conexion.estado} />
</header>

<section class="mx-auto mt-6 max-w-6xl px-4 pb-12">
  <h1 class="text-3xl font-bold text-slate-900">Productos</h1>

  {#if errorGeneral}
    <p class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-base font-medium text-red-700" role="alert">{errorGeneral}</p>
  {/if}

  <ExportarPLU {productosApi} />

  <div class="mt-5 flex flex-wrap gap-2 border-b border-slate-200 pb-2" role="tablist" aria-label="Secciones de productos">
    {#each PESTANAS as p (p.id)}
      <button
        type="button"
        role="tab"
        aria-selected={pestana === p.id}
        class="rounded-lg px-4 py-2 text-base font-semibold {pestana === p.id
          ? 'bg-slate-900 text-white'
          : 'bg-white text-slate-700 hover:bg-slate-200'}"
        onclick={() => (pestana = p.id)}
      >
        {p.texto}
      </button>
    {/each}
  </div>

  {#if pestana === 'productos'}
    {#if formAbierto !== null}
      {#key formClave}
        <FormProducto
          bind:this={form}
          productoId={formAbierto === 'nuevo' ? null : formAbierto}
          {codigoInicial}
          {categorias}
          {proveedores}
          {productosApi}
          {eanApi}
          {etiquetasApi}
          alAbrir={abrir}
          alCerrar={cerrarForm}
        />
      {/key}
    {:else}
      <ListaProductos
        bind:this={lista}
        {productosApi}
        {rubros}
        {categorias}
        {proveedores}
        alAbrir={abrir}
        alNuevo={abrirNuevo}
      />
    {/if}
  {:else if pestana === 'categorias'}
    <RubrosCategorias {productosApi} {rubros} {categorias} alCambiar={cargarListas} />
  {:else if pestana === 'aumento'}
    <AumentoMasivo {productosApi} {rubros} {categorias} {proveedores} />
  {:else}
    <div class="mt-5">
      <ColaEtiquetas bind:this={cola} {etiquetasApi} />
    </div>
  {/if}
</section>
