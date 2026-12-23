<script lang="ts">
  // Pantalla de gestión de productos (RF-12, RF-13, RF-15, RF-40, CP-13, sección 11) como el lienzo Productos y
  // los bocetos de T-DIS-06 (carril A; relevamiento b.1, b.2, b.10 y c.3). Subpantallas con miga en vez de
  // pestañas: lista (#/productos), ficha (#/productos/<id>), alta (#/productos/nuevo), Aumento masivo
  // (#/productos/aumento) y Categorías y rubros (#/productos/categorias, desde «Más») y Sinónimos de búsqueda (#/productos/sinonimos, desde «Más», RF-87). «Etiquetas · N» lleva a
  // «Etiquetas y carteles» (#/etiquetas, T-DIS-18). «Exportar a la balanza» va en «Más» y su resultado bajo la cabecera.
  // Sin modos de la caja: la lectura del lector va al campo de código de lo que está abierto (alta → consulta
  // del EAN; ficha → «Agregar código»; lista → busca el código). RN-15.
  // T-DIS-23 (RF-93): el Dueño ve las pestañas «Productos | Grupos de precio | Categorías y rubros» (#/productos, #/productos/grupos
  // y #/productos/categorias) y la ficha del grupo (#/productos/grupos/<id> y #/productos/grupos/nuevo); el Cajero no ve los grupos
  // (esas rutas son del Dueño). Lienzo 00f4: la lista, los grupos y los rubros van a la izquierda y su ficha en un panel a la
  // derecha, en la misma pantalla (`ListaConPanel`): #/productos/<id>, #/productos/nuevo, #/productos/grupos/<id> y
  // #/productos/categorias/<rubro | nuevo>. «Etiquetas», «Aumento masivo» y «Sinónimos» están en «Más».
  import { onMount, untrack } from 'svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import GruposSugeridos from '../components/productos/GruposSugeridos.svelte'
  import JuntarGrupoPanel from '../components/productos/JuntarGrupoPanel.svelte'
  import ParaRevisar from '../components/productos/ParaRevisar.svelte'
  import ListaConPanel from '../components/gestion/ListaConPanel.svelte'
  import MenuMas from '../components/gestion/MenuMas.svelte'
  import PanelVacio from '../components/gestion/PanelVacio.svelte'
  import AumentoMasivo from '../components/productos/AumentoMasivo.svelte'
  import ExportarPLU from '../components/productos/ExportarPLU.svelte'
  import FichaGrupoPrecio from '../components/productos/FichaGrupoPrecio.svelte'
  import FichaGenerico from '../components/productos/FichaGenerico.svelte'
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
  import { PENDIENTE } from '../lib/pendientesProductos'
  import { textoPestana, type ChipLista } from '../lib/productosVista'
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

  type Vista = 'lista' | 'nuevo' | 'ficha' | 'generico-nuevo' | 'aumento' | 'categorias' | 'sinonimos' | 'grupos' | 'grupo' | 'juntar'

  const parte = $derived(ruta.partes[0])
  /** RN-21: alta y Aumento masivo son del Dueño; sin cargar (rol null) se trata como Cajero. */
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')
  /** Ya cargó y no es el Dueño: las rutas #/productos/nuevo y /aumento vuelven a la lista. */
  const sinAlta = $derived(
    (!PENDIENTE.juntarGrupo && parte === 'juntar') ||
      (soloLectura && operador.estado.carga !== 'cargando' && (parte === 'nuevo' || parte === 'aumento' || parte === 'sinonimos' || parte === 'grupos' || parte === 'juntar' || (parte === 'genericos' && ruta.partes[1] === 'nuevo'))),
  )
  const vista = $derived<Vista>(
    parte === undefined || sinAlta
      ? 'lista'
      : parte === 'genericos'
        ? ruta.partes[1] === 'nuevo'
          ? 'generico-nuevo'
          : 'lista'
      : parte === 'grupos'
        ? ruta.partes[1] === undefined
          ? 'grupos'
          : ruta.partes[1] === 'nuevo' || /^[1-9][0-9]*$/.test(ruta.partes[1])
            ? 'grupo'
            : 'grupos'
        : parte === 'nuevo' || parte === 'aumento' || parte === 'categorias' || parte === 'sinonimos' || parte === 'juntar'
          ? parte
          : /^[1-9][0-9]*$/.test(parte)
            ? 'ficha'
            : 'lista',
  )
  const fichaId = $derived(vista === 'ficha' ? Number(parte) : null)
  /** Rubro abierto en «Categorías y rubros» (#/productos/categorias/<id | nuevo>); null = ninguno. */
  const rubroElegido = $derived<number | 'nuevo' | null>(
    vista !== 'categorias' || ruta.partes[1] === undefined ? null : ruta.partes[1] === 'nuevo' ? 'nuevo' : /^[1-9][0-9]*$/.test(ruta.partes[1]) ? Number(ruta.partes[1]) : null,
  )
  /** Ficha del grupo: su id, o null si es «nuevo». */
  const grupoId = $derived(vista === 'grupo' && ruta.partes[1] !== 'nuevo' ? Number(ruta.partes[1]) : null)

  /** Chip de la lista (Todos, Pesables, Genéricos, Dados de baja); #/productos/genericos entra con «Genéricos». */
  let chipLista = $state<ChipLista>('todos')
  $effect(() => {
    if (parte === 'genericos') untrack(() => (chipLista = 'genericos'))
  })
  /** Código propuesto para el genérico nuevo (#/productos/genericos/nuevo/<código>). */
  const codigoGenericoNuevo = $derived(vista === 'generico-nuevo' ? (ruta.partes[2] ?? '') : '')
  /** La ficha abierta es de un genérico (precio libre): va su ficha corta. null = todavía no se sabe. */
  let fichaEsGenerico = $state<boolean | null>(null)
  $effect(() => {
    const id = fichaId
    fichaEsGenerico = null
    if (id === null) return
    let vigente = true
    productosApi
      .ver(id)
      .then((p) => {
        if (vigente) fichaEsGenerico = p.tipo === 'PRECIO_LIBRE'
      })
      .catch(() => {
        if (vigente) fichaEsGenerico = false
      })
    return () => {
      vigente = false
    }
  })

  /** Productos tildados en «Elegir varios» (#/productos/juntar[/<id>-<id>…]). */
  let elegidosJuntar = $state<Producto[]>([])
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
  /** Sube cada vez que se entra a «nuevo»: la ficha en blanco se arma de nuevo y no queda el producto anterior. */
  let contadorNuevo = $state(0)
  let vistaAnterior: Vista | null = null
  const claveFicha = $derived(vista === 'nuevo' || (fichaId !== null && fichaId === recienCreado) ? `nuevo-${contadorNuevo}` : String(fichaId))
  // Entrar a «nuevo» desde cualquier lado (botón, enlace, hash) arma una ficha en blanco. Pasar de «nuevo» al producto recién
  // creado conserva la ficha (se ve «Producto guardado.»).
  $effect.pre(() => {
    const v = vista
    untrack(() => {
      if (v === 'nuevo' && vistaAnterior !== 'nuevo') {
        contadorNuevo++
        recienCreado = null
      }
      vistaAnterior = v
    })
  })
  /** Grupo recién creado: su ficha abre con «Grupo creado.». */
  let grupoRecienCreado = $state<number | null>(null)

  let listaProd = $state<ReturnType<typeof ListaProductos>>()
  let form = $state<ReturnType<typeof FormProducto>>()
  let fichaGrupo = $state<ReturnType<typeof FichaGrupoPrecio>>()
  let listaGrupos = $state<ReturnType<typeof ListaGruposPrecio>>()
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
    ...(soloLectura ? [] : [{ id: 'grupos' as const, nombre: textoPestana('Grupos de precio', totalGrupos) }]),
    { id: 'categorias' as const, nombre: 'Categorías y rubros' },
  ])

  function elegirPestana(p: 'productos' | 'grupos' | 'categorias'): void {
    irA(p === 'productos' ? hrefGestion('productos') : hrefGestion('productos', p === 'grupos' ? 'grupos' : 'categorias'))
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

  // Los grupos sugeridos abren «Elegir varios» con sus productos ya tildados (ids separados por guiones en la ruta).
  $effect(() => {
    if (vista !== 'juntar') return
    const ids = (ruta.partes[1] ?? '').split('-').filter((x) => /^[1-9][0-9]*$/.test(x)).map(Number)
    if (ids.length === 0) return
    let vigente = true
    void Promise.all(ids.map((i) => productosApi.ver(i).catch(() => null))).then((ps) => {
      if (vigente) elegidosJuntar = ps.filter((x): x is Producto => x !== null)
    })
    return () => {
      vigente = false
    }
  })
  $effect(() => {
    if (vista !== 'juntar') elegidosJuntar = []
  })

  // Las pestañas llevan la cantidad de grupos: se vuelve a contar al entrar a la lista (los grupos cambian en su ficha).
  $effect(() => {
    if ((vista === 'lista' || vista === 'grupos' || vista === 'nuevo' || vista === 'ficha' || vista === 'grupo' || vista === 'categorias') && !soloLectura) void contarGrupos()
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
    if (vista === 'nuevo') contadorNuevo++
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
    else if (vista === 'lista' || vista === 'juntar') listaProd?.buscarCodigo(codigo)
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
      ...(soloLectura ? [] : [{ id: 'aumento', texto: 'Aumento masivo', href: hrefGestion('productos', 'aumento') }]),
      { id: 'etiquetas', texto: 'Etiquetas para imprimir', detalle: pendientesEtiquetas > 0 ? String(pendientesEtiquetas) : undefined, href: hrefGestion('etiquetas'), testid: 'boton-etiquetas' },
      ...(soloLectura ? [] : [{ id: 'sinonimos', texto: 'Sinónimos de búsqueda', href: hrefGestion('productos', 'sinonimos') }]),
      { id: 'exportar', texto: TEXTO_BOTON_EXPORTAR_PLU, separador: true, deshabilitado: exportando, onElegir: () => void exportar?.exportar() },
    ]}
    testid="productos-mas"
  />
{/snippet}

{#snippet pestanas(elegida: 'productos' | 'grupos' | 'categorias')}
  <div class="w-[37.3333em] max-w-full min-w-0 shrink text-[0.9375em]">
    <Segmentado opciones={PESTANAS} elegido={elegida} etiqueta="Productos, grupos de precio y categorías" testid="pestanas-productos" onElegir={elegirPestana} />
  </div>
{/snippet}

{#snippet cabecera(elegida: 'productos' | 'grupos' | 'categorias')}
  <CabeceraGestion titulo="Productos" grande>
    {#snippet centro()}{@render pestanas(elegida)}{/snippet}
    {#snippet acciones()}
      {@render menuMas()}
      {#if elegida === 'grupos'}
        <a class="boton-gestion-primario" href={hrefGestion('productos', 'grupos', 'nuevo')}>+ Nuevo grupo</a>
      {:else if !soloLectura && chipLista === 'genericos'}
        <a class="boton-gestion-primario" href={hrefGestion('productos', 'genericos', 'nuevo')} data-testid="nuevo-generico">+ Nuevo genérico</a>
      {:else if !soloLectura}
        <a class="boton-gestion-primario" href={hrefGestion('productos', 'nuevo')} onclick={() => (codigoNuevo = '')}>+ Nuevo producto</a>
      {/if}
    {/snippet}
  </CabeceraGestion>
  <ExportarPLU bind:this={exportar} {productosApi} bind:enVuelo={exportando} />
{/snippet}

{#if vista === 'juntar'}
  {@render cabecera('productos')}
  <ListaConPanel testid="juntar-con-panel">
    {#snippet lista()}
      <ListaProductos bind:this={listaProd} {productosApi} {rubros} {categorias} {proveedores} modoJuntar bind:elegidos={elegidosJuntar} alNuevo={abrirNuevo} alContar={(n) => (total = n)} />
    {/snippet}
    {#snippet panel()}
      <JuntarGrupoPanel elegidos={elegidosJuntar} alCreado={(id) => irA(hrefGestion('productos', 'grupos', id))} />
    {/snippet}
  </ListaConPanel>
{:else if vista === 'lista' || vista === 'nuevo' || vista === 'ficha' || vista === 'generico-nuevo'}
  {@render cabecera('productos')}
  {#if errorGeneral}
    <AvisoGestion tono="error" texto={errorGeneral} />
  {/if}
  <ListaConPanel testid="productos-con-panel">
    {#snippet lista()}
      <ListaProductos
        bind:this={listaProd}
        {productosApi}
        {rubros}
        {categorias}
        {proveedores}
        elegidoId={fichaId}
        hayNuevo={vista === 'nuevo'}
        alAbrir={abrir}
        alNuevo={abrirNuevo}
        alContar={(n) => (total = n)}
        bind:chip={chipLista}
        alNuevoGenerico={(c) => irA(hrefGestion('productos', 'genericos', 'nuevo', c))}
      />
    {/snippet}
    {#snippet panel()}
      {#if vista === 'lista'}
        <PanelVacio etiqueta="Ficha del producto" titulo={chipLista === 'genericos' ? 'Tocá un genérico para verlo acá' : 'Tocá un producto para verlo acá'} testid="panel-vacio">
          {#if PENDIENTE.paraRevisar && chipLista !== 'genericos'}<ParaRevisar />{/if}
        </PanelVacio>
      {:else if vista === 'generico-nuevo' || (vista === 'ficha' && fichaEsGenerico === true)}
        {#key vista === 'generico-nuevo' ? `gen-nuevo-${codigoGenericoNuevo}` : `gen-${fichaId}`}
          <FichaGenerico
            productoId={vista === 'generico-nuevo' ? null : fichaId}
            codigoNuevo={codigoGenericoNuevo}
            {categorias}
            {rubros}
            {soloLectura}
            alCreado={(id) => {
              void listaProd?.recargar()
              irA(hrefGestion('productos', id))
            }}
            alGuardado={() => void listaProd?.recargar()}
            alBaja={() => {
              void listaProd?.recargar()
              irA(hrefGestion('productos', 'genericos'))
            }}
          />
        {/key}
      {:else if vista === 'ficha' && fichaEsGenerico === null}
        <PanelVacio etiqueta="Ficha del producto" titulo="Cargando…" testid="panel-cargando" />
      {:else}
        {#key claveFicha}
          <FormProducto
            bind:this={form}
            variante="panel"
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
            alGuardado={() => void listaProd?.recargar()}
          />
        {/key}
      {/if}
    {/snippet}
  </ListaConPanel>
{:else if vista === 'grupos' || vista === 'grupo'}
  {@render cabecera('grupos')}
  <ListaConPanel testid="grupos-con-panel">
    {#snippet lista()}
      <ListaGruposPrecio bind:this={listaGrupos} {gruposApi} elegidoId={grupoId} hayNuevo={vista === 'grupo' && grupoId === null} alContar={(n) => (totalGrupos = n)} />
    {/snippet}
    {#snippet panel()}
      {#if vista === 'grupos'}
        <PanelVacio etiqueta="Ficha del grupo" titulo="Tocá un grupo para verlo acá" testid="panel-vacio-grupo">
          {#if PENDIENTE.gruposSugeridos}<GruposSugeridos />{/if}
        </PanelVacio>
      {:else}
        {#key grupoId}
          <FichaGrupoPrecio
            bind:this={fichaGrupo}
            {grupoId}
            {gruposApi}
            {productosApi}
            alVolver={() => irA(hrefGestion('productos', 'grupos'))}
            alCrear={(id) => {
              grupoRecienCreado = id
              irA(hrefGestion('productos', 'grupos', id))
            }}
            recienCreado={grupoId !== null && grupoId === grupoRecienCreado}
            alGuardado={() => void listaGrupos?.recargar()}
          />
        {/key}
      {/if}
    {/snippet}
  </ListaConPanel>
{:else if vista === 'categorias'}
  {@render cabecera('categorias')}
  <RubrosCategorias {soloLectura} {productosApi} {rubros} {categorias} elegido={rubroElegido} alCambiar={cargarListas} alCrear={(id) => irA(hrefGestion('productos', 'categorias', id))} />
{:else if vista === 'sinonimos'}
  <Sinonimos {sinonimosApi} {categorias} {rubros} {tolerante} alVolver={aLaLista} />
{:else}
  <AumentoMasivo {productosApi} {rubros} {categorias} {proveedores} alVolver={aLaLista} alCambiarEtiquetas={() => void contarEtiquetas()} />
{/if}
