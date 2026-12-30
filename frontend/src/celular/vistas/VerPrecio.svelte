<script lang="ts">
  // Vista simple «Ver un precio» (lámina 04f §2). Las direcciones: #/precio[/camara|/buscar|/no/<código>].
  import BuscarProducto from '../componentes/BuscarProducto.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import type { Catalogo } from '../lib/fichaCelular'

  let {
    partes,
    franja,
    catalogo,
    nuevo,
  }: {
    partes: string[]
    franja: 'conectado' | 'sin_red'
    catalogo: Catalogo
    nuevo: (previo: { codigo: string; fijo: boolean }) => void
  } = $props()

  const codigo = $derived(partes[1] === 'no' ? decodeURIComponent(partes[2] ?? '') : null)
</script>

{#if codigo !== null}
  <PantallaSimple titulo="Ver un precio" {franja}>
    <div class="vacio"><Icono nombre="buscar" /><b>{franja === 'sin_red' ? 'No está en los datos de este celular' : 'Este producto no está cargado'}</b><p>Código {codigo}</p></div>
    {#snippet accion()}
      {#if franja !== 'sin_red'}<button type="button" class="btn lleno principal ancho" onclick={() => nuevo({ codigo, fijo: true })}><Icono nombre="sumar" />Cargarlo ahora</button>{/if}
    {/snippet}
  </PantallaSimple>
{:else}
  <BuscarProducto
    titulo="Ver un precio"
    {franja}
    {catalogo}
    paso={partes[1] === 'camara' ? 'camara' : partes[1] === 'buscar' ? 'buscar' : 'elegir'}
    ir={(p) => (location.hash = `#/precio/${p}`)}
    elegido={(id) => (location.hash = `#/productos/${id}`)}
    noEsta={(c) => (location.hash = `#/precio/no/${encodeURIComponent(c)}`)}
  />
{/if}
