<script lang="ts">
  // Lámina 04d «Compras»: los faltantes anotados. Sin costos ni importes.
  import { getContext } from 'svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fab from '../componentes/Fab.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PestanasCompras from '../componentes/PestanasCompras.svelte'

  let {
    faltantes,
    franja,
    error = null,
    reintentar = undefined,
    conPestanas = false,
  }: {
    /** Pedidos y Ofertas al lado (Dueño y Encargado). */
    conPestanas?: boolean
    /** null mientras carga. */
    faltantes: { productoId: number; nombre: string; detalle: string }[] | null
    franja: 'conectado' | 'sin_red'
    error?: string | null
    reintentar?: () => void
  } = $props()

  // En la vista simple no es «Compras» y no hay botón flotante: abajo están «Volver» e «Inicio».
  const enSimple = getContext<(() => boolean) | undefined>('celular-simple')
  const simple = $derived(enSimple?.() ?? false)

  const anotar = () => (location.hash = '#/productos')
</script>

<Barra titulo={simple ? 'Faltantes' : 'Compras'} />
<Franja estado={franja} />
<main class="cuerpo" class:con-fab={!simple}>
  {#if conPestanas}<PestanasCompras actual="Faltantes" cuantos={faltantes?.length} />{/if}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {:else if faltantes === null}
    <Esqueleto />
  {:else if faltantes.length === 0}
    <div class="vacio">
      <Icono nombre="falta" /><b>No hay faltantes anotados</b>
      <button type="button" class="btn borde" onclick={anotar}><Icono nombre="sumar" />Anotar un faltante</button>
    </div>
  {:else}
    {#if !conPestanas}<h2 class="rotulo primero">Faltantes · {faltantes.length}</h2>{/if}
    <div class="panel">
      {#each faltantes as f (f.productoId)}
        <a class="renglon" href="#/productos/{f.productoId}"><Icono nombre="falta" /><span class="t"><b>{f.nombre}</b><small>{f.detalle}</small></span><Icono nombre="ir" clase="ir" /></a>
      {/each}
    </div>
    <button type="button" class="btn borde ancho" onclick={anotar}><Icono nombre="sumar" />Anotar un faltante</button>
  {/if}
</main>
{#if !simple}<Fab ruta={conPestanas ? '#/escanear/mayorista' : undefined} />{/if}
