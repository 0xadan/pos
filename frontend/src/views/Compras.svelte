<script lang="ts">
  // Compras a proveedor y proveedores (RF-65, RF-66, CP-32). Sin modos de la
  // caja: la lectura del lector solo llena un campo de código (RN-15), nunca
  // va al ticket. Plan T-PC1-21, tanda C.
  import { onMount } from 'svelte'
  import FormCompra from '../components/compras/FormCompra.svelte'
  import ListaCompras from '../components/compras/ListaCompras.svelte'
  import Proveedores from '../components/compras/Proveedores.svelte'
  import ProveedorFicha from '../components/compras/ProveedorFicha.svelte'
  import DetalleCompra from '../components/compras/DetalleCompra.svelte'
  import LeerBoleta from '../components/compras/LeerBoleta.svelte'
  import Reposicion from '../components/compras/reposicion/Reposicion.svelte'
  import ListasCorredores from '../components/compras/ListasCorredores.svelte'
  import SubirLista from '../components/compras/SubirLista.svelte'
  import { mensajeError } from '../components/compras/errores'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { destinoLectura, type PestanaCompras } from '../lib/compra'
  import { crearClienteBoleta } from '../lib/boletaApi'
  import { crearClienteCompras } from '../lib/comprasApi'
  import { crearClienteListas } from '../lib/listasApi'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { crearClienteProductos, type Categoria } from '../lib/productosApi'
  import { crearClienteAgenda } from '../lib/agendaApi'
  import { crearClienteReposicion } from '../lib/reposicionApi'
  import { crearClienteProveedores, type FichaProveedor } from '../lib/proveedores'
  import { compraEnCurso, olvidarCompraGuardada, refrescarCompraSinUsar, reiniciarCompra } from '../stores/compra.svelte'
  import { compraIdDeRuta, lecturaIdDeRuta, subrutaListas } from '../lib/comprasVista'
  import { fichaProveedorDeRuta } from '../lib/proveedorFicha'
  import { hrefGestion, pestanaDe } from '../lib/gestion'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const comprasApi = crearClienteCompras(api)
  const boletaApi = crearClienteBoleta(api)
  const listasApi = crearClienteListas(api)
  const productosApi = crearClienteProductos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const eanApi = crearClienteEAN(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const reposicionApi = crearClienteReposicion(api)
  const agendaApi = crearClienteAgenda(api)
  const audio = crearAudioWeb()

  refrescarCompraSinUsar()

  // T-DIS-06: subpantallas con miga (#/compras/nueva, #/compras/proveedores, #/compras/<id>) en vez de pestañas.
  const compraId = $derived(compraIdDeRuta(ruta.partes))
  const pestana = $derived<PestanaCompras>(compraId !== null ? 'compras' : pestanaDe(ruta.partes, ['compras', 'nueva', 'boleta', 'proveedores', 'listas', 'reposicion'] as const, 'compras'))
  // Las alertas de la compra recién guardada se conservan mientras se vuelva a ella; con la lista (o cualquier otra
  // subpantalla de Compras) se pierden (AdD 1). Salir a «Cambiar precio» no pasa por acá: no limpia nada.
  $effect(() => {
    if (compraId === null) olvidarCompraGuardada()
  })
  const fichaProveedor = $derived(fichaProveedorDeRuta(ruta.partes))
  let modalAbierto = $state(false)
  let proveedores = $state<FichaProveedor[]>([])
  let categorias = $state<Categoria[]>([])
  let errorGeneral = $state<string | null>(null)
  let form = $state<ReturnType<typeof FormCompra>>()
  let boleta = $state<ReturnType<typeof LeerBoleta>>()
  let reposicion = $state<ReturnType<typeof Reposicion>>()
  let subirLista = $state<ReturnType<typeof SubirLista>>()

  const activos = $derived(proveedores.filter((p) => p.activo))

  async function cargarListas(): Promise<void> {
    try {
      const [p, c] = await Promise.all([proveedoresApi.listarFichas(true), productosApi.listarCategorias()])
      proveedores = p
      categorias = c
      errorGeneral = null
    } catch (e) {
      errorGeneral = mensajeError(e)
    }
  }

  // Al entrar a «Nueva compra» o «Leer boleta» (botón o ruta) se refrescan proveedores y categorías, como antes.
  let pestanaPrevia: PestanaCompras | null = null
  $effect(() => {
    const p = pestana
    if ((p === 'nueva' || p === 'boleta' || p === 'listas') && pestanaPrevia !== null && pestanaPrevia !== p) void cargarListas()
    pestanaPrevia = p
  })

  function alLeer(codigo: string): void {
    // En «Leer boleta» y en «Subir lista» la lectura solo llena «Elegir producto» o el alta (RN-15).
    const revision = (pestana === 'boleta' ? boleta : pestana === 'listas' ? subirLista : null) ?? null
    const destino = destinoLectura({
      pestana,
      altaAbierta: revision !== null ? revision.altaAbierta() : (form?.altaAbierta() ?? false),
      confirmacionAbierta: form?.confirmacionAbierta() ?? false,
      elegirProductoAbierto: revision?.elegirProductoAbierto() ?? false,
      borradorAbierto: reposicion?.borradorAbierto() ?? false,
      modalAbierto: reposicion?.modalAbierto() ?? false,
    })
    if (destino === 'codigo_compra') form?.recibirLectura(codigo)
    else if (destino === 'alta_producto') {
      if (revision !== null) revision.recibirLecturaAlta(codigo)
      else form?.recibirLecturaAlta(codigo)
    } else if (destino === 'buscar_boleta') revision?.recibirLectura(codigo)
    // Reposición: solo el buscador de un borrador abierto y sin modal (RN-15); la lista y los modales la ignoran.
    else if (destino === 'buscar_pedido') reposicion?.recibirLectura(codigo)
    // En lo demás de #/compras/boleta y #/compras/listas/subir (subir, leyendo, revisión, modales) se ignora (RN-15).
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

{#if errorGeneral}
  <AvisoGestion tono="error" texto={errorGeneral} onCerrar={() => (errorGeneral = null)} />
{/if}

{#if compraId !== null}
  {#key compraId}
    <DetalleCompra id={compraId} {comprasApi} {proveedores} {agendaApi} />
  {/key}
{:else if pestana === 'compras'}
  <ListaCompras {comprasApi} {proveedores} />
{:else if pestana === 'nueva'}
  <FormCompra
    bind:this={form}
    bind:borrador={compraEnCurso.borrador}
    bind:modalAbierto
    proveedores={activos}
    {categorias}
    {comprasApi}
    {reposicionApi}
    {productosApi}
    {eanApi}
    {etiquetasApi}
    alGuardar={reiniciarCompra}
    alAbrirAlta={() => void cargarListas()}
  />
{:else if pestana === 'boleta'}
  <LeerBoleta
    bind:this={boleta}
    proveedores={activos}
    {categorias}
    {boletaApi}
    {comprasApi}
    {reposicionApi}
    {productosApi}
    {eanApi}
    {etiquetasApi}
    alAbrirAlta={() => void cargarListas()}
    lecturaId={lecturaIdDeRuta(ruta.partes)}
  />
{:else if pestana === 'reposicion'}
  <Reposicion bind:this={reposicion} {reposicionApi} {productosApi} proveedores={proveedores} />
{:else if pestana === 'listas'}
  {#if subrutaListas(ruta.partes) === 'subir'}
    <SubirLista
      bind:this={subirLista}
      proveedores={activos}
      {categorias}
      {listasApi}
      {productosApi}
      {eanApi}
      {etiquetasApi}
      alAbrirAlta={() => void cargarListas()}
    />
  {:else}
    <ListasCorredores {listasApi} />
  {/if}
{:else if fichaProveedor !== null}
  {#key fichaProveedor}
    <ProveedorFicha
      id={fichaProveedor === 'nuevo' ? null : fichaProveedor}
      {proveedoresApi}
      {comprasApi}
      alGuardar={() => {
        void cargarListas()
        irA(hrefGestion('compras', 'proveedores'))
      }}
    />
  {/key}
{:else}
  <Proveedores {proveedoresApi} alCambiar={() => void cargarListas()} />
{/if}
