<script lang="ts">
  // Lámina 04d «Productos»: busca por nombre o código mientras se escribe.
  import ComprasEnInicio from '../componentes/ComprasEnInicio.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fab from '../componentes/Fab.svelte'
  import Franja from '../componentes/Franja.svelte'
  import AvisoDuda from '../componentes/AvisoDuda.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import type { Compra } from '../lib/compra'
  import type { Catalogo, Renglon } from '../lib/fichaCelular'
  import { preciosDeCopia } from '../lib/textoCopia'

  let {
    catalogo,
    franja,
    nuevo,
    volver = undefined,
    vender = undefined,
    enDuda = false,
    compras = [],
  }: {
    catalogo: Catalogo
    franja: 'conectado' | 'sin_red'
    nuevo: (previo: { codigo?: string; nombre?: string }) => void
    /** Consultando sin haber entrado: a dónde se vuelve. */
    volver?: () => void
    /** Consultando sin nadie adentro (lámina 04h). */
    vender?: () => void
    /** Un cobro en línea del que no se sabe (lámina 04i). */
    enDuda?: boolean
    /** Consultando sin nadie adentro: la compra encargada sigue (RF-78). */
    compras?: readonly Compra[]
  } = $props()

  const TANDA = 100
  let texto = $state('')
  let lista = $state.raw<Renglon[] | null>(null)
  let buscado = $state('')
  let error = $state<string | null>(null)
  let cuantos = $state(TANDA)
  let pedido = 0

  const sinRed = $derived(franja === 'sin_red')
  /** Hay conexión pero la PC no contestó a tiempo: la franja dice «Al día» y la lista es la guardada. */
  const deCopia = $derived(sinRed ? undefined : lista?.[0]?.deCopia)
  const consulta = $derived(texto.trim().length >= 2 ? texto.trim() : '')

  async function cargar(q: string): Promise<void> {
    const mio = ++pedido
    error = null
    try {
      const r = await catalogo.listar(q)
      if (mio !== pedido) return
      lista = r
      buscado = q
      cuantos = TANDA
    } catch (e) {
      if (mio === pedido) error = textoFallo(e)
    }
  }

  $effect(() => {
    const q = consulta
    // Al cortarse o volver la conexión cambia de dónde sale la lista.
    void franja
    const espera = setTimeout(() => void cargar(q), q === '' ? 0 : 250)
    return () => clearTimeout(espera)
  })
</script>

<Barra titulo="Productos" atras={volver}>
  {#snippet acciones()}
    {#if !sinRed}<button type="button" class="btn-icono" aria-label="Producto nuevo" onclick={() => nuevo({})}><Icono nombre="sumar" /></button>{/if}
  {/snippet}
</Barra>
<Franja estado={franja} />
<div class="buscador">
  <div class="caja">
    <Icono nombre="buscar" />
    <input type="search" name="buscar" aria-label="Buscar por nombre o código" autocomplete="off" enterkeyhint="search" placeholder="Nombre o código" bind:value={texto} />
    {#if texto !== ''}<button type="button" class="btn-icono" aria-label="Borrar lo escrito" onclick={() => (texto = '')}><Icono nombre="cerrar" /></button>{/if}
  </div>
</div>
<main class="cuerpo con-fab">
  <ComprasEnInicio {compras} />
  {#if enDuda}<AvisoDuda />{/if}
  {#if vender && !enDuda}<button type="button" class="btn tonal ancho" onclick={vender}><Icono nombre="cobro" />Vender</button>{/if}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />No se pudo cargar. Probá de nuevo.</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar(consulta)}>Probar de nuevo</button>
  {:else if lista === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <div class="vacio">
      <Icono nombre="buscar" /><b>{buscado === '' ? 'Todavía no hay productos' : `No hay productos con «${buscado}»`}</b>
      {#if !sinRed}
        <button type="button" class="btn borde" onclick={() => nuevo(/^\d+$/.test(buscado) ? { codigo: buscado } : { nombre: buscado })}>
          <Icono nombre="sumar" />Cargarlo como nuevo
        </button>
      {/if}
    </div>
  {:else}
    {#if deCopia}
      <p class="nota" role="status">La PC no contestó. {preciosDeCopia(deCopia)}.</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar(consulta)}>Probar de nuevo</button>
    {/if}
    <h2 class="rotulo primero">{lista.length === 1 ? '1 producto' : `${lista.length} productos`}</h2>
    <div class="panel">
      {#each lista.slice(0, cuantos) as p (p.id)}
        <button type="button" class="renglon" onclick={() => (location.hash = `#/productos/${p.id}`)}>
          <span class="t"><b>{p.nombre}</b><small>{p.detalle}</small></span><span class="n">{p.precio}</span><Icono nombre="ir" clase="ir" />
        </button>
      {/each}
    </div>
    {#if lista.length > cuantos}<button type="button" class="btn borde ancho" onclick={() => (cuantos += TANDA)}>Mostrar más</button>{/if}
  {/if}
</main>
<Fab />
