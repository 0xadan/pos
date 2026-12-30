<script lang="ts">
  // Lámina 04d «Productos»: busca por nombre o código mientras se escribe.
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fab from '../componentes/Fab.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import type { Catalogo, Renglon } from '../lib/fichaCelular'

  let {
    catalogo,
    franja,
    nuevo,
  }: {
    catalogo: Catalogo
    franja: 'conectado' | 'sin_red'
    nuevo: (previo: { codigo?: string; nombre?: string }) => void
  } = $props()

  const TANDA = 100
  let texto = $state('')
  let lista = $state.raw<Renglon[] | null>(null)
  let buscado = $state('')
  let error = $state<string | null>(null)
  let cuantos = $state(TANDA)
  let pedido = 0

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
    const espera = setTimeout(() => void cargar(q), q === '' ? 0 : 250)
    return () => clearTimeout(espera)
  })
</script>

<Barra titulo="Productos">
  {#snippet acciones()}
    <button type="button" class="btn-icono" aria-label="Producto nuevo" onclick={() => nuevo({})}><Icono nombre="sumar" /></button>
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
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />No se pudo cargar. Probá de nuevo.</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar(consulta)}>Probar de nuevo</button>
  {:else if lista === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <div class="vacio">
      <Icono nombre="buscar" /><b>{buscado === '' ? 'Todavía no hay productos' : `No hay productos con «${buscado}»`}</b>
      <button type="button" class="btn borde" onclick={() => nuevo(/^\d+$/.test(buscado) ? { codigo: buscado } : { nombre: buscado })}>
        <Icono nombre="sumar" />Cargarlo como nuevo
      </button>
    </div>
  {:else}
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
