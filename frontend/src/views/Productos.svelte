<script lang="ts">
  // Productos (RF-12, RF-13, RF-40; lienzo «desde cero», P-Productos): encabezado con pestañas y, debajo, la lista a la
  // izquierda y la ficha a la derecha (#/productos, #/productos/<id>, #/productos/nuevo). Las demás pestañas son
  // subrutas: grupos, aumento, categorias, genericos, sinonimos y balanza. El Cajero ve solo «Productos» y «Categorías
  // y rubros» (RN-21). RN-15: la lectura del lector va al campo de código de lo que está abierto (alta → consulta del
  // EAN; ficha → «Otro código o pack»; lista → busca el código y, si existe, lo abre).
  import { onMount, untrack } from 'svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import AumentoMasivo from '../components/productos/AumentoMasivo.svelte'
  import BalanzaImportar from '../components/productos/BalanzaImportar.svelte'
  import Genericos from '../components/productos/Genericos.svelte'
  import MovimientosStock from '../components/productos/MovimientosStock.svelte'
  import ModalGrupoNuevo from '../components/productos/ModalGrupoNuevo.svelte'
  import FichaGrupoPrecio from '../components/productos/FichaGrupoPrecio.svelte'
  import FichaGenerico from '../components/productos/FichaGenerico.svelte'
  import ModalOperador from '../components/caja/ModalOperador.svelte'
  import FormProducto, { type GuardadoParcial } from '../components/productos/FormProducto.svelte'
  import HistorialPrecio from '../components/productos/HistorialPrecio.svelte'
  import ListaGruposPrecio from '../components/productos/ListaGruposPrecio.svelte'
  import FotosInternet from '../components/productos/FotosInternet.svelte'
  import ListaProductos from '../components/productos/ListaProductos.svelte'
  import RubrosCategorias from '../components/productos/RubrosCategorias.svelte'
  import Sinonimos from '../components/sinonimos/Sinonimos.svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteConfiguracion } from '../lib/configuracionApi'
  import { crearClienteEAN } from '../lib/ean'
  import { hrefGestion } from '../lib/gestion'
  import { crearClienteGruposPrecio, type GrupoSugerido } from '../lib/gruposPrecioApi'
  import { crearClienteProductos, type Categoria, type Producto, type Rubro } from '../lib/productosApi'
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
  const proveedoresApi = crearClienteProveedores(api)
  const sinonimosApi = crearClienteSinonimos(api)
  const gruposApi = crearClienteGruposPrecio(api)
  const audio = crearAudioWeb()

  type Vista = 'lista' | 'nuevo' | 'ficha' | 'historial' | 'movimientos' | 'genericos' | 'aumento' | 'categorias' | 'sinonimos' | 'balanza' | 'grupos' | 'grupo' | 'fotos'

  const parte = $derived(ruta.partes[0])
  /** RN-21: alta y Aumento masivo son del Dueño; sin cargar (rol null) se trata como Cajero. */
  const soloLectura = $derived(operador.estado.rol !== 'DUENO')
  /** Ya cargó y no es el Dueño: las rutas #/productos/nuevo y /aumento vuelven a la lista. */
  const sinAlta = $derived(
    (soloLectura && operador.estado.carga !== 'cargando' && (parte === 'nuevo' || parte === 'fotos' || parte === 'aumento' || parte === 'sinonimos' || parte === 'grupos' || parte === 'juntar' || (parte === 'genericos' && ruta.partes[1] === 'nuevo'))),
  )
  const vista = $derived<Vista>(
    parte === undefined || sinAlta
      ? 'lista'
      : parte === 'genericos'
        ? 'genericos'
        : parte === 'juntar'
          ? 'grupos'
          : parte === 'grupos'
            ? /^[1-9][0-9]*$/.test(ruta.partes[1] ?? '')
              ? 'grupo'
              : 'grupos'
            : parte === 'nuevo' || parte === 'fotos' || parte === 'aumento' || parte === 'categorias' || parte === 'sinonimos' || parte === 'balanza'
              ? parte
              : /^[1-9][0-9]*$/.test(parte)
                ? (ruta.partes[1] === 'historial' || ruta.partes[1] === 'movimientos') && !soloLectura
                  ? ruta.partes[1]
                  : 'ficha'
                : 'lista',
  )
  const fichaId = $derived(vista === 'ficha' ? Number(parte) : null)
  /** Rubro abierto en «Categorías y rubros» (#/productos/categorias/<id | nuevo>); null = ninguno. */
  const rubroElegido = $derived<number | 'nuevo' | null>(
    vista !== 'categorias' || ruta.partes[1] === undefined ? null : ruta.partes[1] === 'nuevo' ? 'nuevo' : /^[1-9][0-9]*$/.test(ruta.partes[1]) ? Number(ruta.partes[1]) : null,
  )
  const grupoId = $derived(vista === 'grupo' ? Number(ruta.partes[1]) : null)
  /** «Grupo nuevo»: #/productos/grupos/nuevo, o #/productos/juntar[/<id>-<id>…] con productos ya elegidos. */
  const grupoNuevo = $derived(vista === 'grupos' && (parte === 'juntar' || ruta.partes[1] === 'nuevo'))
  const idsJuntar = $derived(parte === 'juntar' ? (ruta.partes[1] ?? '').split('-').filter((x) => /^[1-9][0-9]*$/.test(x)).map(Number) : [])
  /** Sugerido que se está armando (lo trae la lista de grupos). */
  let sugerido = $state<GrupoSugerido | null>(null)
  $effect(() => {
    if (!grupoNuevo) sugerido = null
  })
  function crearSugerido(s: GrupoSugerido): void {
    sugerido = s
    irA(hrefGestion('productos', 'grupos', 'nuevo'))
  }
  let modalGrupo = $state<ReturnType<typeof ModalGrupoNuevo>>()
  let rubrosCategorias = $state<ReturnType<typeof RubrosCategorias>>()

  /** Chip de la lista (Todos, Pesables, Genéricos, Dados de baja). */
  let chipLista = $state<ChipLista>('todos')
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

  let nombreHistorial = $state('')
  $effect(() => {
    if (vista !== 'historial') return
    const id = Number(parte)
    nombreHistorial = ''
    void productosApi.ver(id).then(
      (p) => (nombreHistorial = p.nombre),
      () => {},
    )
  })

  let rubros = $state<Rubro[]>([])
  let categorias = $state<Categoria[]>([])
  let proveedores = $state<Proveedor[]>([])
  /** `busqueda.tolerante` de Opciones (RF-87); null hasta saberlo: la subpágina de sinónimos avisa si está apagada. */
  let tolerante = $state<boolean | null>(null)
  let errorGeneral = $state<string | null>(null)
  let total = $state<number | null>(null)
  /** Cantidad de grupos de precio (pestaña y subtítulo); null hasta saberla o si no es el Dueño. */
  let totalGrupos = $state<number | null>(null)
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

  async function contarProductos(): Promise<void> {
    if (!productosApi.contar) return
    try {
      const [todos, genericos] = await Promise.all([productosApi.contar({}), productosApi.contar({ tipo: 'PRECIO_LIBRE' })])
      total ??= todos - genericos
    } catch {
      // Informativo, como el de grupos.
    }
  }

  async function contarGrupos(): Promise<void> {
    try {
      totalGrupos = (await gruposApi.listar()).length
    } catch {
      // El contador es informativo: sin dato, las pestañas llevan solo el nombre.
    }
  }

  type Pestana = 'productos' | 'grupos' | 'aumento' | 'categorias' | 'genericos' | 'sinonimos' | 'balanza'

  const PESTANAS = $derived.by(() => {
    const con = (id: Pestana, nombre: string, ...partes: string[]) => ({ id, nombre, href: hrefGestion('productos', ...partes), testid: `pestana-${id}` })
    const dueno = !soloLectura
    return [
      con('productos', textoPestana('Productos', total)),
      ...(dueno ? [con('grupos', textoPestana('Grupos de precio', totalGrupos), 'grupos'), con('aumento', 'Aumentar precios', 'aumento')] : []),
      con('categorias', 'Categorías y rubros', 'categorias'),
      ...(dueno ? [con('genericos', 'Genéricos', 'genericos'), con('sinonimos', 'Sinónimos', 'sinonimos')] : []),
      ...(dueno ? [con('balanza', 'Balanza e importar', 'balanza')] : []),
    ]
  })
  const pestana = $derived<Pestana>(
    vista === 'grupos' || vista === 'grupo'
      ? 'grupos'
      : vista === 'aumento' || vista === 'categorias' || vista === 'sinonimos' || vista === 'balanza' || vista === 'genericos'
        ? vista
        : 'productos',
  )

  $effect(() => {
    if (vista === 'sinonimos') void cargarTolerante()
  })

  // Las pestañas llevan la cantidad de grupos: se vuelve a contar al cambiar de sección (los grupos cambian en su ficha).
  $effect(() => {
    void vista
    if (!soloLectura) void contarGrupos()
    // Sin la lista montada (otra pestaña), la cantidad de «Productos» se cuenta acá: igual que la lista, sin genéricos.
    if (untrack(() => total) === null) void contarProductos()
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

  // Guardado a medias (P-Guardado-parcial): vive acá porque el alta se vuelve a montar como ficha del producto creado.
  let parcial = $state<GuardadoParcial | null>(null)
  let parcialDe: number | null = null
  let versionFicha = $state(0)
  let cambiandoUsuario = $state(false)

  function alParcial(p: GuardadoParcial | null, recargarFicha = false): void {
    parcial = p
    parcialDe = fichaId
    if (recargarFicha) versionFicha++
  }

  $effect(() => {
    const f = fichaId
    untrack(() => {
      if (parcial !== null && f !== parcialDe) parcial = null
    })
  })

  function alCrear(p: Producto): void {
    if (parcial !== null) parcialDe = p.id
    recienCreado = p.id
    void listaProd?.mostrarNuevo(p)
    irA(hrefGestion('productos', p.id))
  }

  // RN-15: la lectura va al campo de código del alta o la ficha, o al buscador de la lista.
  // Con otro diálogo abierto encima (p. ej. «Quitar código») o en Aumento masivo y Categorías, se ignora con error.
  function hayOtroDialogo(): boolean {
    return document.querySelector('[role="dialog"], [aria-modal="true"]') !== null
  }

  function alLeer(codigo: string): void {
    if (vista === 'grupo' && !hayOtroDialogo() && fichaGrupo?.recibirLectura(codigo)) return
    if (grupoNuevo && modalGrupo) {
      modalGrupo.recibirLectura(codigo)
      return
    }
    if (hayOtroDialogo()) audio.error()
    else if (vista === 'nuevo' || vista === 'ficha') form?.recibirLectura(codigo)
    else if (vista === 'lista') listaProd?.buscarCodigo(codigo)
    else audio.error()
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

{#snippet encabezado()}
<EncabezadoPantalla titulo="Productos" testid="cabecera-gestion" class="-mx-3 -mt-3 text-texto">
  {#snippet pestanas()}
    {#if vista !== 'historial' && vista !== 'movimientos'}
    <Pestanas pestanas={PESTANAS} elegida={pestana} etiqueta="Secciones de Productos" testid="pestanas-productos" />
    {/if}
  {/snippet}
  {#snippet acciones()}
    {#if soloLectura || vista === 'historial' || vista === 'movimientos'}
      <!-- El Cajero no crea (RN-21). -->
    {:else if pestana === 'grupos'}
      <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('productos', 'grupos', 'nuevo')}>Grupo nuevo</Boton>
    {:else if pestana === 'categorias'}
      <Boton variante="principal" tamano="encabezado" icono="mas" data-testid="categoria-nueva" onclick={() => rubrosCategorias?.nuevaCategoria()}>Categoría nueva</Boton>
    {:else if pestana === 'genericos'}
      <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('productos', 'genericos', 'nuevo')} data-testid="nuevo-generico">Genérico nuevo</Boton>
    {:else if pestana === 'productos'}
      {#if vista !== 'fotos'}<Boton tamano="encabezado" icono="imagen" href={hrefGestion('productos', 'fotos')} data-testid="ir-fotos" title="Buscar fotos"><span class="max-[1439px]:sr-only">Buscar fotos</span></Boton>{/if}
      <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('productos', 'nuevo')} onclick={() => (codigoNuevo = '')}>Producto nuevo</Boton>
    {/if}
  {/snippet}
</EncabezadoPantalla>
{/snippet}

{#if vista !== 'balanza'}{@render encabezado()}{/if}

{#if vista === 'lista' || vista === 'nuevo' || vista === 'ficha'}
  {#if errorGeneral}
    <Aviso tipo="error" titulo={errorGeneral} rol="alert" />
  {/if}
  {#if parcial !== null}
    <Aviso
      tipo="atencion"
      titulo={parcial.titulo}
      texto={parcial.texto}
      testid={parcial.testid}
      accion={parcial.reintentar ? { texto: parcial.reintentar.texto, onclick: parcial.reintentar.accion } : undefined}
    />
  {/if}
  {#if soloLectura && operador.estado.carga !== 'cargando'}
    <Aviso
      tipo="info"
      testid="aviso-cajero"
      titulo="Estás como cajero: podés ver los productos, cambiar la fecha de vencimiento e imprimir la etiqueta."
      texto="Para cambiar precios entrá como Dueño."
      accion={{ texto: 'Cambiar de usuario', onclick: () => (cambiandoUsuario = true) }}
    />
  {/if}
  {#if cambiandoUsuario}<ModalOperador onCerrar={() => (cambiandoUsuario = false)} />{/if}
  <div class="flex min-h-0 flex-1 gap-3" data-testid="productos-con-panel">
      <ListaProductos
        bind:this={listaProd}
        {productosApi}
        {rubros}
        {categorias}
        {proveedores}
        elegidoId={fichaId}
        alAbrir={abrir}
        alNuevo={abrirNuevo}
        alContar={(n) => (total = n)}
        alCambiarVarios={(ids) => {
          // La ficha abierta se vuelve a leer: guardarla con la categoría de antes desharía el cambio.
          if (fichaId !== null && ids.includes(fichaId)) versionFicha++
        }}
        bind:chip={chipLista}
      >
    <div class="flex min-h-0 min-w-0 flex-1 flex-col">
      {#if vista === 'lista'}
        <section class="flex min-h-0 flex-1 flex-col items-center justify-center rounded-bloque border border-linea bg-superficie p-6 text-texto" aria-label="Ficha del producto" data-testid="panel-vacio">
          <EstadoVacio
            icono="buscar"
            class="w-full max-w-115 border-0"
            titulo={chipLista === 'genericos' ? 'Elegí un genérico de la lista' : 'Elegí un producto de la lista'}
            texto={soloLectura ? 'O escaneá un código para abrirlo.' : 'O escaneá un código: si existe se abre, y si no, te ofrece crearlo.'}
          />
        </section>
      {:else if vista === 'ficha' && fichaEsGenerico === true && fichaId !== recienCreado}
        {#key fichaId}
          <FichaGenerico
            productoId={fichaId}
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
      <!-- El recién creado no pasa por «Cargando…»: eso desmontaba la ficha y se perdía «Producto guardado.». -->
      {:else if vista === 'ficha' && fichaEsGenerico === null && fichaId !== recienCreado}
        <section class="flex min-h-0 flex-1 items-center justify-center rounded-bloque border border-linea bg-superficie text-control text-tinta-suave" aria-label="Ficha del producto" data-testid="panel-cargando">Cargando…</section>
      {:else}
        {#key `${claveFicha}-${versionFicha}`}
          <FormProducto
            {alParcial}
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
    </div>
      </ListaProductos>
  </div>
{:else if vista === 'fotos'}
  <FotosInternet />
{:else if vista === 'historial'}
  <HistorialPrecio completo productoId={Number(parte)} {productosApi} nombre={nombreHistorial} soloPrecio={soloLectura} />
{:else if vista === 'movimientos'}
  {#key parte}<MovimientosStock productoId={Number(parte)} />{/key}
{:else if vista === 'grupos' || vista === 'grupo'}
  <div class="flex min-h-0 flex-1 gap-3" data-testid="grupos-con-panel">
    <ListaGruposPrecio bind:this={listaGrupos} {gruposApi} elegidoId={grupoId} alContar={(n) => (totalGrupos = n)} alCrearSugerido={crearSugerido} />
    {#if grupoId === null}
      <section class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center rounded-bloque border border-linea bg-superficie p-6" aria-label="Ficha del grupo" data-testid="panel-vacio-grupo">
        <EstadoVacio class="w-full max-w-115" titulo="Tocá un grupo para verlo acá" texto="Los productos de un grupo comparten precio y costo." />
      </section>
    {:else}
      {#key grupoId}
        <FichaGrupoPrecio
          bind:this={fichaGrupo}
          {grupoId}
          {gruposApi}
          {productosApi}
          alVolver={() => irA(hrefGestion('productos', 'grupos'))}
          recienCreado={grupoId === grupoRecienCreado}
          alGuardado={() => void listaGrupos?.recargar()}
        />
      {/key}
    {/if}
  </div>
  {#if grupoNuevo}
    <ModalGrupoNuevo
      bind:this={modalGrupo}
      {gruposApi}
      {productosApi}
      idsIniciales={sugerido?.productoIds ?? idsJuntar}
      nombreInicial={sugerido?.nombre ?? ''}
      onCerrar={() => irA(hrefGestion('productos', 'grupos'))}
      onCreado={(id) => {
        grupoRecienCreado = id
        void listaGrupos?.recargar()
        irA(hrefGestion('productos', 'grupos', id))
      }}
    />
  {/if}
{:else if vista === 'genericos'}
  <Genericos
    {categorias}
    {rubros}
    {soloLectura}
    elegidoId={/^[1-9][0-9]*$/.test(ruta.partes[1] ?? '') ? Number(ruta.partes[1]) : null}
    nuevo={ruta.partes[1] === 'nuevo' && !soloLectura}
    codigoNuevo={ruta.partes[2] ?? ''}
  />
{:else if vista === 'categorias'}
  <RubrosCategorias bind:this={rubrosCategorias} {soloLectura} {productosApi} {rubros} {categorias} elegido={rubroElegido} alCambiar={cargarListas} alCrear={(id) => irA(hrefGestion('productos', 'categorias', id))} />
{:else if vista === 'balanza'}
  <BalanzaImportar {productosApi} {soloLectura} {encabezado} />
{:else if vista === 'sinonimos'}
  <Sinonimos {sinonimosApi} {categorias} {rubros} {tolerante} />
{:else}
  <AumentoMasivo {productosApi} {rubros} {categorias} {proveedores} alCambiarEtiquetas={() => {}} />
{/if}
