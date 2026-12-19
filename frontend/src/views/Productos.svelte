<script lang="ts">
  // Pantalla de gestión de productos (RF-12, RF-13, RF-15, RF-40, CP-13, sección 11) como el lienzo Productos y
  // los bocetos de T-DIS-06 (carril A; relevamiento b.1, b.2, b.10 y c.3). Subpantallas con miga en vez de
  // pestañas: lista (#/productos), ficha (#/productos/<id>), alta (#/productos/nuevo), Aumento masivo
  // (#/productos/aumento) y Categorías y rubros (#/productos/categorias, desde «Más») y Sinónimos de búsqueda (#/productos/sinonimos, desde «Más», RF-87). «Etiquetas · N» lleva a
  // «Etiquetas y carteles» (#/etiquetas, T-DIS-18). «Exportar a la balanza» va en «Más» y su resultado bajo la cabecera.
  // Sin modos de la caja: la lectura del lector va al campo de código de lo que está abierto (alta → consulta
  // del EAN; ficha → «Agregar código»; lista → busca el código). RN-15.
  // T-DIS-23 (RF-93): el Dueño ve las pestañas «Productos | Grupos de precio» (#/productos y #/productos/grupos) y la ficha
  // del grupo (#/productos/grupos/<id> y #/productos/grupos/nuevo); el Cajero no (las rutas de grupos son del Dueño).
  import { onMount } from 'svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import MenuMas from '../components/gestion/MenuMas.svelte'
  import AumentoMasivo from '../components/productos/AumentoMasivo.svelte'
  import ExportarPLU from '../components/productos/ExportarPLU.svelte'
  import FichaGrupoPrecio from '../components/productos/FichaGrupoPrecio.svelte'
  import FormProducto from '../components/productos/FormProducto.svelte'
  import ListaGruposPrecio from '../components/productos/ListaGruposPrecio.svelte'
  import ListaProductos from '../components/productos/ListaProductos.svelte'
  import RubrosCategorias from '../components/productos/RubrosCategorias.svelte'
  import Segmentado from '../components/marco/Segmentado.svelte'
  import Sinonimos from '../components/sinonimos/Sinonimos.svelte'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { TEXTO_BOTON_EXPORTAR_PLU } from '../lib/balanza'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { hrefGestion } from '../lib/gestion'
  import { crearClienteGruposPrecio } from '../lib/gruposPrecioApi'
  import { crearClienteProductos, type Categoria, type Producto, type Rubro } from '../lib/productosApi'
  import { subtituloProductos, textoBotonEtiquetas, textoPestana } from '../lib/productosVista'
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
  const sinonimosApi = crearClienteSinonimos(api)
  const gruposApi = crearClienteGruposPrecio(api)
  const audio = crearAudioWeb()

  type Vista = 'lista' | 'nuevo' | 'ficha' | 'aumento' | 'categorias' | 'sinonimos' | 'grupos' | 'grupo'

  const parte = $derived(ruta.partes[0])
  /** RN-21: alta y Aumento masivo son del Dueño; sin cargar (rol null) se trata como Cajero. */
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')
  /** Ya cargó y no es el Dueño: las rutas #/productos/nuevo y /aumento vuelven a la lista. */
  const sinAlta = $derived(soloLectura && operador.estado.carga !== 'cargando' && (parte === 'nuevo' || parte === 'aumento' || parte === 'sinonimos' || parte === 'grupos'))
  const vista = $derived<Vista>(
    parte === undefined || sinAlta
      ? 'lista'
      : parte === 'grupos'
        ? ruta.partes[1] === undefined
          ? 'grupos'
          : ruta.partes[1] === 'nuevo' || /^[1-9][0-9]*$/.test(ruta.partes[1])
            ? 'grupo'
            : 'grupos'
        : parte === 'nuevo' || parte === 'aumento' || parte === 'categorias' || parte === 'sinonimos'
          ? parte
          : /^[1-9][0-9]*$/.test(parte)
            ? 'ficha'
            : 'lista',
  )
  const fichaId = $derived(vista === 'ficha' ? Number(parte) : null)
  /** Ficha del grupo: su id, o null si es «nuevo». */
  const grupoId = $derived(vista === 'grupo' && ruta.partes[1] !== 'nuevo' ? Number(ruta.partes[1]) : null)

  let rubros = $state<Rubro[]>([])
  let categorias = $state<Categoria[]>([])
  let proveedores = $state<Proveedor[]>([])
  /** `busqueda.tolerante` de Opciones (RF-87); null hasta saberlo: la subpágina de sinónimos avisa si está apagada. */
  let tolerante = $state<boolean | null>(null)
  let errorGeneral = $state<string | null>(null)
  let total = $state<number | null>(null)
  /** Cantidad de grupos de precio (pestaña y subtítulo); null hasta saberla o si no es el Dueño. */
  let totalGrupos = $state<number | null>(null)
  let pendientesEtiquetas = $state(0)
  let exportando = $state(false)
  let codigoNuevo = $state('')
  /** Recién creado: la ruta pasa de «nuevo» a su id sin rearmar la ficha (se ve «Producto guardado.»). */
  let recienCreado = $state<number | null>(null)
  const claveFicha = $derived(vista === 'nuevo' || (fichaId !== null && fichaId === recienCreado) ? 'nuevo' : String(fichaId))

  let lista = $state<ReturnType<typeof ListaProductos>>()
  let form = $state<ReturnType<typeof FormProducto>>()
  let fichaGrupo = $state<ReturnType<typeof FichaGrupoPrecio>>()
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

  async function contarGrupos(): Promise<void> {
    try {
      totalGrupos = (await gruposApi.listar()).length
    } catch {
      // El contador es informativo: sin dato, las pestañas llevan solo el nombre.
    }
  }

  const PESTANAS = $derived([
    { id: 'productos' as const, nombre: textoPestana('Productos', total) },
    { id: 'grupos' as const, nombre: textoPestana('Grupos de precio', totalGrupos) },
  ])

  function elegirPestana(p: 'productos' | 'grupos'): void {
    irA(p === 'productos' ? hrefGestion('productos') : hrefGestion('productos', 'grupos'))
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

  // Las pestañas llevan la cantidad de grupos: se vuelve a contar al entrar a la lista (los grupos cambian en su ficha).
  $effect(() => {
    if ((vista === 'lista' || vista === 'grupos') && !soloLectura) void contarGrupos()
  })

  // El enlace viejo #/productos/etiquetas lleva a la pantalla nueva (T-DIS-18).
  $effect(() => {
    if (parte === 'etiquetas') irA(hrefGestion('etiquetas'))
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

  // RN-15: la lectura va al campo de código del alta o la ficha, o al buscador de la lista.
  // Con otro diálogo abierto encima (p. ej. «Quitar código») o en Aumento masivo y Categorías, se ignora con error.
  function hayOtroDialogo(): boolean {
    return document.querySelector('[role="dialog"], [aria-modal="true"]') !== null
  }

  function alLeer(codigo: string): void {
    if (vista === 'grupo' && fichaGrupo?.recibirLectura(codigo)) return
    if (hayOtroDialogo()) audio.error()
    else if (vista === 'nuevo' || vista === 'ficha') form?.recibirLectura(codigo)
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

{#snippet menuMas()}
  <MenuMas
    items={[
      { id: 'categorias', texto: 'Categorías y rubros', href: hrefGestion('productos', 'categorias') },
      ...(soloLectura ? [] : [{ id: 'sinonimos', texto: 'Sinónimos de búsqueda', href: hrefGestion('productos', 'sinonimos') }]),
      { id: 'exportar', texto: TEXTO_BOTON_EXPORTAR_PLU, deshabilitado: exportando, onElegir: () => void exportar?.exportar() },
    ]}
    testid="productos-mas"
  />
  {#if !soloLectura}<a class="boton-gestion" href={hrefGestion('productos', 'aumento')}>Aumento masivo</a>{/if}
  <a class="boton-gestion" href={hrefGestion('etiquetas')} data-testid="boton-etiquetas">{textoBotonEtiquetas(pendientesEtiquetas)}</a>
{/snippet}

{#snippet pestanas(elegida: 'productos' | 'grupos')}
  {#if !soloLectura}
    <div class="w-[27.5em] shrink-0 text-[0.9375em]">
      <Segmentado opciones={PESTANAS} elegido={elegida} etiqueta="Productos y grupos de precio" testid="pestanas-productos" onElegir={elegirPestana} />
    </div>
  {/if}
{/snippet}

{#if vista === 'lista'}
  <CabeceraGestion titulo="Productos" subtitulo={total === null ? undefined : subtituloProductos(total, soloLectura ? null : totalGrupos)}>
    {#snippet acciones()}
      {@render menuMas()}
      {#if !soloLectura}<a class="boton-gestion-primario" href={hrefGestion('productos', 'nuevo')} onclick={() => (codigoNuevo = '')}>+ Nuevo producto</a>{/if}
    {/snippet}
  </CabeceraGestion>
  {@render pestanas('productos')}
  <ExportarPLU bind:this={exportar} {productosApi} bind:enVuelo={exportando} />
  {#if errorGeneral}
    <AvisoGestion tono="error" texto={errorGeneral} />
  {/if}
  <ListaProductos
    bind:this={lista}
    {productosApi}
    {rubros}
    {categorias}
    {proveedores}
    alAbrir={abrir}
    alNuevo={abrirNuevo}
    alContar={(n) => (total = n)}
  />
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
      alAbrir={abrir}
      alCerrar={aLaLista}
      {alCrear}
    />
  {/key}
{:else if vista === 'grupos'}
  <CabeceraGestion titulo="Productos" subtitulo={total === null ? undefined : subtituloProductos(total, totalGrupos)}>
    {#snippet acciones()}
      {@render menuMas()}
      <a class="boton-gestion-primario" href={hrefGestion('productos', 'grupos', 'nuevo')}>+ Nuevo grupo</a>
    {/snippet}
  </CabeceraGestion>
  {@render pestanas('grupos')}
  <ExportarPLU bind:this={exportar} {productosApi} bind:enVuelo={exportando} />
  <ListaGruposPrecio {gruposApi} alAbrir={(id) => irA(hrefGestion('productos', 'grupos', id))} alContar={(n) => (totalGrupos = n)} />
{:else if vista === 'grupo'}
  {#key grupoId}
    <FichaGrupoPrecio
      bind:this={fichaGrupo}
      {grupoId}
      {gruposApi}
      {productosApi}
      alVolver={() => irA(hrefGestion('productos', 'grupos'))}
      alCrear={(id) => irA(hrefGestion('productos', 'grupos', id))}
    />
  {/key}
{:else if vista === 'categorias'}
  <RubrosCategorias {productosApi} {rubros} {categorias} alCambiar={cargarListas} alVolver={aLaLista} />
{:else if vista === 'sinonimos'}
  <Sinonimos {sinonimosApi} {categorias} {rubros} {tolerante} alVolver={aLaLista} />
{:else}
  <AumentoMasivo {productosApi} {rubros} {categorias} {proveedores} alVolver={aLaLista} alCambiarEtiquetas={() => void contarEtiquetas()} />
{/if}
