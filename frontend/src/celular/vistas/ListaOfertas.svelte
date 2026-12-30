<script lang="ts">
  // Lámina 04f §6 y §8: las ofertas que esperan al Dueño. En la vista común entran por Compras.
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import EsperaAlDueno from '../componentes/EsperaAlDueno.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import PestanasCompras from '../componentes/PestanasCompras.svelte'
  import { fechasOferta, nombreOferta, type OfertaCelular } from '../lib/ofertasCelular'

  let {
    ofertas,
    yo,
    comun,
    franja,
    error,
    reintentar,
  }: {
    /** null mientras carga. */
    ofertas: OfertaCelular[] | null
    /** Quién mira: la de otro dice quién la armó. */
    yo: string
    comun: boolean
    franja: 'conectado' | 'sin_red'
    error: string | null
    reintentar: () => void
  } = $props()

  const hacer = () => (location.hash = '#/ofertas/nueva')
</script>

{#snippet renglones()}
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={reintentar}>Probar de nuevo</button>
  {:else if ofertas === null}
    <Esqueleto />
  {:else if ofertas.length === 0}
    <div class="vacio"><Icono nombre="oferta" /><b>No armaste ninguna oferta</b></div>
  {:else}
    {#if !comun}<h2 class="rotulo">Mis ofertas · {ofertas.length}</h2>{/if}
    <div class="panel">
      {#each ofertas as o (o.id)}
        <a class="renglon" href="#/ofertas/{o.id}">
          <span class="t">
            <b>{nombreOferta(o)}</b>
            <small>{fechasOferta(o)}{o.armadaPor !== null && o.armadaPor !== yo ? ` · armada por ${o.armadaPor}` : ''}</small>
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
    <PestanasCompras actual="Ofertas" cuantos={ofertas?.length} />
    {@render renglones()}
    <button type="button" class="btn borde ancho" onclick={hacer}><Icono nombre="sumar" />Hacer una oferta</button>
  </main>
{:else}
  <PantallaSimple titulo="Ofertas" {franja}>
    <div class="botones-grandes">
      <BotonGrande icono="sumar" texto="Hacer una oferta" onclick={hacer} />
      <BotonGrande icono="imprimir" texto="Imprimir carteles" onclick={() => (location.hash = '#/imprimir/carteles')} />
    </div>
    {@render renglones()}
  </PantallaSimple>
{/if}
