<script lang="ts">
  // Lámina 04f §7 y §8: los pedidos que todavía no se mandaron.
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import EsperaAlDueno from '../componentes/EsperaAlDueno.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import PestanasCompras from '../componentes/PestanasCompras.svelte'
  import { plata } from '../lib/fichaCelular'
  import { textoProductos, type Resumen } from '../lib/pedidosCelular'

  let {
    pedidos,
    yo,
    comun,
    franja,
    error,
    reintentar,
  }: {
    pedidos: Resumen[] | null
    yo: string
    comun: boolean
    franja: 'conectado' | 'sin_red'
    error: string | null
    reintentar: () => void
  } = $props()

  const armar = () => (location.hash = '#/pedidos/nuevo')
</script>

{#snippet renglones()}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {:else if pedidos === null}
    <Esqueleto />
  {:else if pedidos.length === 0}
    <div class="vacio"><Icono nombre="camion" /><b>No armaste ningún pedido</b></div>
  {:else}
    {#if !comun}<h2 class="rotulo">Mis pedidos · {pedidos.length}</h2>{/if}
    <div class="panel">
      {#each pedidos as p (p.id)}
        <a class="renglon" href="#/pedidos/{p.id}">
          <span class="t">
            <b>{p.proveedor}</b>
            <small>{textoProductos(p.cantidad)}{p.total === null ? '' : ` · ${plata(p.total)}`}{p.armadoPor !== yo ? ` · armado por ${p.armadoPor}` : ''}</small>
            <EsperaAlDueno />
          </span>
          <Icono nombre="ir" clase="ir" />
        </a>
      {/each}
    </div>
  {/if}
{/snippet}

{#if comun}
  <Barra titulo="Compras" />
  <Franja estado={franja} />
  <main class="cuerpo">
    <PestanasCompras actual="Pedidos" cuantos={pedidos?.length} />
    {@render renglones()}
    <button type="button" class="btn borde ancho" onclick={armar}><Icono nombre="sumar" />Armar un pedido</button>
  </main>
{:else}
  <PantallaSimple titulo="Pedidos" {franja}>
    <div class="botones-grandes">
      <BotonGrande icono="sumar" texto="Armar un pedido" onclick={armar} />
      <BotonGrande icono="falta" texto="Ver los faltantes" onclick={() => (location.hash = '#/pedidos/faltantes')} />
    </div>
    {@render renglones()}
  </PantallaSimple>
{/if}
