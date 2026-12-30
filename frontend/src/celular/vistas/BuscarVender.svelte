<script lang="ts">
  // Lámina 04e «Vender · buscar un producto»: tocar un resultado lo suma y vuelve al ticket.
  import type { FilaBusqueda } from '../../lib/busqueda'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import HojaPeso from '../componentes/HojaPeso.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { precioVisible } from '../lib/fichaCelular'
  import type { VentaCelular } from '../stores/venta.svelte'

  let { venta, franja, nuevo }: { venta: VentaCelular; franja: 'conectado' | 'sin_red'; nuevo: (p: { codigo?: string; nombre?: string }) => void } = $props()

  let texto = $state('')
  let lista = $state.raw<FilaBusqueda[] | null>(null)
  let buscado = $state('')
  let error = $state<string | null>(null)
  let pesando = $state.raw<FilaBusqueda | null>(null)
  let pedido = 0

  $effect(() => {
    const q = texto.trim()
    const mio = ++pedido
    error = null
    if (q === '') {
      lista = null
      return
    }
    const espera = setTimeout(async () => {
      try {
        const r = await venta.buscar(q)
        if (mio !== pedido) return
        lista = r.resultados
        buscado = q
      } catch (e) {
        if (mio === pedido) error = textoFallo(e)
      }
    }, 250)
    return () => clearTimeout(espera)
  })

  const volver = () => (location.hash = '#/mas/vender')

  async function sumar(p: FilaBusqueda): Promise<void> {
    if (p.tipo === 'PESABLE' || p.tipo === 'PRECIO_LIBRE') {
      pesando = p
      return
    }
    if (await venta.agregar(p.productoId)) volver()
  }
</script>

<Barra titulo="Buscar un producto" atras={volver} />
<Franja estado={franja} />
<div class="buscador">
  <div class="caja">
    <Icono nombre="buscar" />
    <!-- svelte-ignore a11y_autofocus -->
    <input type="search" name="buscar" aria-label="Buscar por nombre o código" autocomplete="off" enterkeyhint="search" placeholder="Nombre o código" autofocus bind:value={texto} />
    {#if texto !== ''}<button type="button" class="btn-icono" aria-label="Borrar lo escrito" onclick={() => (texto = '')}><Icono nombre="cerrar" /></button>{/if}
  </div>
</div>
<main class="cuerpo">
  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
  {:else if texto.trim() === ''}
    <!-- nada todavía -->
  {:else if lista === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <div class="vacio">
      <Icono nombre="buscar" /><b>No hay productos con «{buscado}»</b>
      <button type="button" class="btn borde" onclick={() => nuevo(/^\d+$/.test(buscado) ? { codigo: buscado } : { nombre: buscado })}>
        <Icono nombre="sumar" />Cargarlo como nuevo
      </button>
    </div>
  {:else}
    <h2 class="rotulo primero">{lista.length === 1 ? '1 producto' : `${lista.length} productos`}</h2>
    <div class="panel">
      {#each lista as p (p.productoId)}
        <button type="button" class="renglon" aria-label={`Sumar ${p.nombre} al ticket`} disabled={venta.ocupado} onclick={() => void sumar(p)}>
          <span class="t"><b>{p.nombre}</b><small>{[p.codigo ?? p.codigoGenerico ?? p.plu, p.rubroNombre].filter(Boolean).join(' · ')}</small></span>
          <span class="n">{precioVisible({ pesable: p.tipo === 'PESABLE', precio: p.tipo === 'PESABLE' ? p.precioKgCentavos : p.tipo === 'NORMAL' ? p.precioVentaCentavos : null })}</span>
          <Icono nombre="sumar" />
        </button>
      {/each}
    </div>
  {/if}
</main>
{#if pesando}
  <HojaPeso
    producto={pesando}
    codigo={pesando.codigoGenerico ?? pesando.codigo ?? ''}
    {venta}
    cerrar={() => (pesando = null)}
    agregado={() => {
      pesando = null
      volver()
    }}
  />
{/if}
