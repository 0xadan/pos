<script lang="ts">
  // Pantalla de gestión de productos (RF-12, RF-13, RF-15, RF-40, CP-13, sección 11) como el lienzo Productos y
  // los bocetos de T-DIS-06 (carril A; relevamiento b.1, b.2, b.10 y c.3). Subpantallas con miga en vez de
  // pestañas: lista (#/productos), ficha (#/productos/<id>), alta (#/productos/nuevo), Aumento masivo
  // (#/productos/aumento) y Categorías y rubros (#/productos/categorias, desde «Más») y Sinónimos de búsqueda (#/productos/sinonimos, desde «Más», RF-87). «Etiquetas · N» abre la
  // cola en un modal (#/productos/etiquetas). «Exportar a la balanza» va en «Más» y su resultado bajo la cabecera.
  // Sin modos de la caja: la lectura del lector va al campo de código de lo que está abierto (alta → consulta
  // del EAN; ficha → «Agregar código»; cola → agrega la etiqueta; lista → busca el código). RN-15.
  import { onMount } from 'svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import MenuMas from '../components/gestion/MenuMas.svelte'
  import AumentoMasivo from '../components/productos/AumentoMasivo.svelte'
  import ExportarPLU from '../components/productos/ExportarPLU.svelte'
  import FormProducto from '../components/productos/FormProducto.svelte'
  import ListaProductos from '../components/productos/ListaProductos.svelte'
  import ModalEtiquetas from '../components/ModalEtiquetas.svelte'
  import RubrosCategorias from '../components/productos/RubrosCategorias.svelte'
  import Sinonimos from '../components/sinonimos/Sinonimos.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { TEXTO_BOTON_EXPORTAR_PLU } from '../lib/balanza'
  import { crearClienteBusqueda } from '../lib/busqueda'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { hrefGestion } from '../lib/gestion'
  import { crearClienteProductos, type Categoria, type Producto, type Rubro } from '../lib/productosApi'
  import { textoBotonEtiquetas, textoCantidadProductos } from '../lib/productosVista'
  import { crearClienteSinonimos } from '../lib/sinonimosApi'
  import { crearClienteProveedores, type Proveedor } from '../lib/proveedores'
  import { operador } from '../stores/operador.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const productosApi = crearClienteProductos(api)
  const eanApi = crearClienteEAN(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const proveedoresApi = crearClienteProveedores(api)
  const busquedaApi = crearClienteBusqueda(api)
  const sinonimosApi = crearClienteSinonimos(api)
  const audio = crearAudioWeb()

  type Vista = 'lista' | 'etiquetas' | 'nuevo' | 'ficha' | 'aumento' | 'categorias' | 'sinonimos'

  const parte = $derived(ruta.partes[0])
  /** RN-21: alta y Aumento masivo son del Dueño; sin cargar (rol null) se trata como Cajero. */
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')
  /** Ya cargó y no es el Dueño: las rutas #/productos/nuevo y /aumento vuelven a la lista. */
  const sinAlta = $derived(soloLectura && operador.estado.carga !== 'cargando' && (parte === 'nuevo' || parte === 'aumento' || parte === 'sinonimos'))
  const vista = $derived<Vista>(
    parte === undefined || sinAlta
      ? 'lista'
      : parte === 'etiquetas' || parte === 'nuevo' || parte === 'aumento' || parte === 'categorias' || parte === 'sinonimos'
        ? parte
        : /^[1-9][0-9]*$/.test(parte)
          ? 'ficha'
          : 'lista',
  )
  const fichaId = $derived(vista === 'ficha' ? Number(parte) : null)

  let rubros = $state<Rubro[]>([])
  let categorias = $state<Categoria[]>([])
  let proveedores = $state<Proveedor[]>([])
  /** `busqueda.tolerante` de Opciones (RF-87); null hasta saberlo: la subpágina de sinónimos avisa si está apagada. */
  let tolerante = $state<boolean | null>(null)
  let errorGeneral = $state<string | null>(null)
  let total = $state<number | null>(null)
  let pendientesEtiquetas = $state(0)
  let exportando = $state(false)
  let codigoNuevo = $state('')
  /** Recién creado: la ruta pasa de «nuevo» a su id sin rearmar la ficha (se ve «Producto guardado.»). */
  let recienCreado = $state<number | null>(null)
  const claveFicha = $derived(vista === 'nuevo' || (fichaId !== null && fichaId === recienCreado) ? 'nuevo' : String(fichaId))

  let lista = $state<ReturnType<typeof ListaProductos>>()
  let form = $state<ReturnType<typeof FormProducto>>()
  let cola = $state<ReturnType<typeof ModalEtiquetas>>()
  let exportar = $state<ReturnType<typeof ExportarPLU>>()

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargarListas(): Promise<void> {
    try {
      const [r, c, p] = await Promise.all([productosApi.listarRubros(), productosApi.listarCategorias(), proveedoresApi.listarActivos()])
      rubros = r
      categorias = c
      proveedores = p
      errorGeneral = null
    } catch (e) {
      errorGeneral = mensajeError(e)
    }
  }

  async function cargarTolerante(): Promise<void> {
    try {
      const b = (await crearClienteConfiguracion(api).obtener()).flags.valores.busqueda as { tolerante?: unknown } | undefined
      tolerante = typeof b?.tolerante === 'boolean' ? b.tolerante : true
    } catch {
      // El aviso es informativo: sin dato no se muestra.
    }
  }

  async function contarEtiquetas(): Promise<void> {
    try {
      pendientesEtiquetas = (await etiquetasApi.pendientes()).length
    } catch {
      // El contador es informativo: si falla, queda el último.
    }
  }

  $effect(() => {
    if (vista === 'sinonimos') void cargarTolerante()
  })

  $effect(() => {
    if (sinAlta) irA(hrefGestion('productos'))
  })

  function aLaLista(): void {
    irA(hrefGestion('productos'))
  }

  function abrirNuevo(codigo = ''): void {
    codigoNuevo = codigo
    recienCreado = null
    irA(hrefGestion('productos', 'nuevo'))
  }

  function abrir(id: number): void {
    recienCreado = null
    irA(hrefGestion('productos', id))
  }

  function alCrear(p: Producto): void {
    recienCreado = p.id
    irA(hrefGestion('productos', p.id))
  }

  // RN-15: la lectura va al campo de código del alta o la ficha, a la cola de etiquetas o al buscador de la lista.
  // Con otro diálogo abierto encima (p. ej. «Quitar código») o en Aumento masivo y Categorías, se ignora con error.
  function hayOtroDialogo(): boolean {
    return [...document.querySelectorAll('[role="dialog"], [aria-modal="true"]')].some(
      (d) => d.closest('[data-testid="modal-etiquetas-gestion"]') === null,
    )
  }

  function alLeer(codigo: string): void {
    if (hayOtroDialogo()) audio.error()
    else if (vista === 'nuevo' || vista === 'ficha') form?.recibirLectura(codigo)
    else if (vista === 'etiquetas') void cola?.agregarCodigo(codigo).then((ok) => ok === false && audio.error())
    else if (vista === 'lista') lista?.buscarCodigo(codigo)
    else audio.error()
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    void cargarListas()
    void contarEtiquetas()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => alLeer(codigo),
    })
  })
</script>

{#if vista === 'lista' || vista === 'etiquetas'}
  <CabeceraGestion titulo="Productos" subtitulo={total === null ? undefined : textoCantidadProductos(total)}>
    {#snippet acciones()}
      <MenuMas
        items={[
          { id: 'categorias', texto: 'Categorías y rubros', href: hrefGestion('productos', 'categorias') },
          ...(soloLectura ? [] : [{ id: 'sinonimos', texto: 'Sinónimos de búsqueda', href: hrefGestion('productos', 'sinonimos') }]),
          { id: 'exportar', texto: TEXTO_BOTON_EXPORTAR_PLU, deshabilitado: exportando, onElegir: () => void exportar?.exportar() },
        ]}
        testid="productos-mas"
      />
      {#if !soloLectura}<a class="boton-gestion" href={hrefGestion('productos', 'aumento')}>Aumento masivo</a>{/if}
      <a class="boton-gestion" href={hrefGestion('productos', 'etiquetas')} data-testid="boton-etiquetas">{textoBotonEtiquetas(pendientesEtiquetas)}</a>
      {#if !soloLectura}<a class="boton-gestion-primario" href={hrefGestion('productos', 'nuevo')} onclick={() => (codigoNuevo = '')}>+ Nuevo producto</a>{/if}
    {/snippet}
  </CabeceraGestion>
  <ExportarPLU bind:this={exportar} {productosApi} bind:enVuelo={exportando} />
  {#if errorGeneral}
    <AvisoGestion tono="error" texto={errorGeneral} />
  {/if}
  <ListaProductos
    bind:this={lista}
    {productosApi}
    {busquedaApi}
    {rubros}
    {categorias}
    {proveedores}
    alAbrir={abrir}
    alNuevo={abrirNuevo}
    alContar={(n) => (total = n)}
  />
  {#if vista === 'etiquetas'}
    <ModalEtiquetas bind:this={cola} variante="gestion" {etiquetasApi} onCerrar={aLaLista} alCambiar={(n) => (pendientesEtiquetas = n)} />
  {/if}
{:else if vista === 'nuevo' || vista === 'ficha'}
  {#if errorGeneral}
    <AvisoGestion tono="error" texto={errorGeneral} />
  {/if}
  {#key claveFicha}
    <FormProducto
      bind:this={form}
      variante="pagina"
      productoId={fichaId}
      codigoInicial={vista === 'nuevo' ? codigoNuevo : ''}
      {categorias}
      {rubros}
      {proveedores}
      {productosApi}
      {eanApi}
      {etiquetasApi}
      alAbrir={abrir}
      alCerrar={aLaLista}
      {alCrear}
      alCambiarEtiquetas={() => void contarEtiquetas()}
    />
  {/key}
{:else if vista === 'categorias'}
  <RubrosCategorias {productosApi} {rubros} {categorias} alCambiar={cargarListas} alVolver={aLaLista} />
{:else if vista === 'sinonimos'}
  <Sinonimos {sinonimosApi} {categorias} {rubros} {tolerante} alVolver={aLaLista} />
{:else}
  <AumentoMasivo {productosApi} {rubros} {categorias} {proveedores} alVolver={aLaLista} alCambiarEtiquetas={() => void contarEtiquetas()} />
{/if}
