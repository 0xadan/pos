<script lang="ts">
  // Compras a proveedor y proveedores (RF-65, RF-66, CP-32). Sin modos de la
  // caja: la lectura del lector solo llena un campo de código (RN-15), nunca
  // va al ticket. Plan T-PC1-21, tanda C.
  import { onMount } from 'svelte'
  import FormCompra from '../components/compras/FormCompra.svelte'
  import ListaCompras from '../components/compras/ListaCompras.svelte'
  import Proveedores from '../components/compras/Proveedores.svelte'
  import { mensajeError } from '../components/compras/errores'
  import { crearAudioWeb } from '../lib/audio'
  import { destinoLectura, type PestanaCompras } from '../lib/compra'
  import { crearClienteCompras } from '../lib/comprasApi'
  import { crearClienteEAN } from '../lib/ean'
  import { crearClienteEtiquetas } from '../lib/etiquetasApi'
  import { crearClienteProductos, type Categoria } from '../lib/productosApi'
  import { crearClienteProveedores, type FichaProveedor } from '../lib/proveedores'
  import { compraEnCurso, refrescarCompraSinUsar, reiniciarCompra } from '../stores/compra.svelte'
  import { hrefGestion, pestanaDe } from '../lib/gestion'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const comprasApi = crearClienteCompras(api)
  const productosApi = crearClienteProductos(api)
  const proveedoresApi = crearClienteProveedores(api)
  const eanApi = crearClienteEAN(api)
  const etiquetasApi = crearClienteEtiquetas(api)
  const audio = crearAudioWeb()

  const PESTANAS: Array<{ id: PestanaCompras; texto: string }> = [
    { id: 'compras', texto: 'Compras' },
    { id: 'nueva', texto: 'Nueva compra' },
    { id: 'proveedores', texto: 'Proveedores' },
  ]

  refrescarCompraSinUsar()

  // T-DIS-06 tanda 0: cada pestaña es una subruta (#/compras/nueva, #/compras/proveedores); el carril B las rediseña.
  const pestana = $derived(pestanaDe(ruta.partes, PESTANAS.map((p) => p.id), 'compras'))
  let modalAbierto = $state(false)
  let proveedores = $state<FichaProveedor[]>([])
  let categorias = $state<Categoria[]>([])
  let errorGeneral = $state<string | null>(null)
  let form = $state<ReturnType<typeof FormCompra>>()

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

  function abrirPestana(id: PestanaCompras): void {
    irA(id === 'compras' ? hrefGestion('compras') : hrefGestion('compras', id))
  }

  // Al entrar a «Nueva compra» (botón o ruta) se refrescan proveedores y categorías, como antes.
  let pestanaPrevia: PestanaCompras | null = null
  $effect(() => {
    const p = pestana
    if (p === 'nueva' && pestanaPrevia !== null && pestanaPrevia !== 'nueva') void cargarListas()
    pestanaPrevia = p
  })

  function alLeer(codigo: string): void {
    const destino = destinoLectura({
      pestana,
      altaAbierta: form?.altaAbierta() ?? false,
      confirmacionAbierta: form?.confirmacionAbierta() ?? false,
    })
    if (destino === 'codigo_compra') form?.recibirLectura(codigo)
    else if (destino === 'alta_producto') form?.recibirLecturaAlta(codigo)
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

<section class="pb-[1.5em]">
  <h1 inert={modalAbierto} class="text-3xl font-bold text-slate-900">Compras</h1>

  {#if errorGeneral}
    <p class="mt-4 rounded-lg bg-red-50 px-4 py-3 text-base font-medium text-red-700" role="alert">{errorGeneral}</p>
  {/if}

  <div inert={modalAbierto} class="mt-5 flex flex-wrap gap-2 border-b border-slate-200 pb-2" role="tablist" aria-label="Secciones de compras">
    {#each PESTANAS as p (p.id)}
      <button
        type="button"
        role="tab"
        aria-selected={pestana === p.id}
        class="rounded-lg px-4 py-2 text-base font-semibold {pestana === p.id
          ? 'bg-slate-900 text-white'
          : 'bg-white text-slate-700 hover:bg-slate-200'}"
        onclick={() => abrirPestana(p.id)}
      >
        {p.texto}
      </button>
    {/each}
  </div>

  {#if pestana === 'compras'}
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
  {:else}
    <Proveedores {proveedoresApi} alCambiar={() => void cargarListas()} />
  {/if}
</section>
