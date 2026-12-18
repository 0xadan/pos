<script lang="ts">
  // Compras a proveedor y proveedores (RF-65, RF-66, CP-32). Sin modos de la
  // caja: la lectura del lector solo llena un campo de código (RN-15), nunca
  // va al ticket. Plan T-PC1-21, tanda C.
  import { onMount } from 'svelte'
  import FormCompra from '../components/compras/FormCompra.svelte'
  import ListaCompras from '../components/compras/ListaCompras.svelte'
  import Proveedores from '../components/compras/Proveedores.svelte'
  import DetalleCompra from '../components/compras/DetalleCompra.svelte'
  import LeerBoleta from '../components/compras/LeerBoleta.svelte'
  import Reposicion from '../components/compras/reposicion/Reposicion.svelte'
  import { mensajeError } from '../components/compras/errores'
  import AvisoGestion from '../components/gestion/AvisoGestion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { destinoLectura, type PestanaCompras } from '../lib/compra'
  import { crearClienteBoleta } from '../lib/boletaApi'
  import { crearClienteCompras } from '../lib/comprasApi'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { crearClienteProductos, type Categoria } from '../lib/productosApi'
  import { crearClienteReposicion } from '../lib/reposicionApi'
  import { crearClienteProveedores, type FichaProveedor } from '../lib/proveedores'
  import { compraEnCurso, olvidarCompraGuardada, refrescarCompraSinUsar, reiniciarCompra } from '../stores/compra.svelte'
  import { compraIdDeRuta } from '../lib/comprasVista'
  import { pestanaDe } from '../lib/gestion'
  import { ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const comprasApi = crearClienteCompras(api)
  const boletaApi = crearClienteBoleta(api)
  const productosApi = crearClienteProductos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const eanApi = crearClienteEAN(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const reposicionApi = crearClienteReposicion(api)
  const audio = crearAudioWeb()

  refrescarCompraSinUsar()

  // T-DIS-06: subpantallas con miga (#/compras/nueva, #/compras/proveedores, #/compras/<id>) en vez de pestañas.
  const compraId = $derived(compraIdDeRuta(ruta.partes))
  const pestana = $derived<PestanaCompras>(compraId !== null ? 'compras' : pestanaDe(ruta.partes, ['compras', 'nueva', 'boleta', 'proveedores', 'reposicion'] as const, 'compras'))
  // Las alertas de la compra recién guardada se conservan mientras se vuelva a ella; con la lista (o cualquier otra
  // subpantalla de Compras) se pierden (AdD 1). Salir a «Cambiar precio» no pasa por acá: no limpia nada.
  $effect(() => {
    if (compraId === null) olvidarCompraGuardada()
  })
  let modalAbierto = $state(false)
  let proveedores = $state<FichaProveedor[]>([])
  let categorias = $state<Categoria[]>([])
  let errorGeneral = $state<string | null>(null)
  let form = $state<ReturnType<typeof FormCompra>>()
  let boleta = $state<ReturnType<typeof LeerBoleta>>()
  let reposicion = $state<ReturnType<typeof Reposicion>>()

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
    if ((p === 'nueva' || p === 'boleta') && pestanaPrevia !== null && pestanaPrevia !== p) void cargarListas()
    pestanaPrevia = p
  })

  function alLeer(codigo: string): void {
    const destino = destinoLectura({
      pestana,
      altaAbierta: pestana === 'boleta' ? (boleta?.altaAbierta() ?? false) : (form?.altaAbierta() ?? false),
      confirmacionAbierta: form?.confirmacionAbierta() ?? false,
      elegirProductoAbierto: boleta?.elegirProductoAbierto() ?? false,
      borradorAbierto: reposicion?.borradorAbierto() ?? false,
      modalAbierto: reposicion?.modalAbierto() ?? false,
    })
    if (destino === 'codigo_compra') form?.recibirLectura(codigo)
    else if (destino === 'alta_producto') {
      if (pestana === 'boleta') boleta?.recibirLecturaAlta(codigo)
      else form?.recibirLecturaAlta(codigo)
    } else if (destino === 'buscar_boleta') boleta?.recibirLectura(codigo)
    // Reposición: solo el buscador de un borrador abierto y sin modal (RN-15); la lista y los modales la ignoran.
    else if (destino === 'buscar_pedido') reposicion?.recibirLectura(codigo)
    // En lo demás de #/compras/boleta (subir, leyendo, revisión, «Editar línea») se ignora (RN-15).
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
    <DetalleCompra id={compraId} {comprasApi} {proveedores} />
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
    {productosApi}
    {eanApi}
    {etiquetasApi}
    alAbrirAlta={() => void cargarListas()}
  />
{:else if pestana === 'reposicion'}
  <Reposicion bind:this={reposicion} {reposicionApi} {productosApi} proveedores={proveedores} />
{:else}
  <Proveedores {proveedoresApi} alCambiar={() => void cargarListas()} />
{/if}
