<script lang="ts">
  // Lámina 04f «Comparar costos» (vista simple).
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Icono from '../componentes/Icono.svelte'
  import ListaCostos from '../componentes/ListaCostos.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { textoFallo } from '../lib/avisos'
  import { cargarCostos, type Costos } from '../lib/costosCelular'
  import { plata } from '../lib/fichaCelular'

  let { api, id, nombre, franja }: { api: Pick<Api, 'pedir'>; id: number; nombre: string; franja: 'conectado' | 'sin_red' } = $props()

  let costos = $state.raw<Costos | null>(null)
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      costos = await cargarCostos(api, id)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<PantallaSimple titulo="Comparar costos" {franja}>
  <p class="sobre">{nombre}</p>
  {#if costos}
    <div class="panel datos">
      <div class="dato grande"><span>Tu costo</span><b>{costos.costo === null ? 'Sin cargar' : plata(costos.costo)}</b></div>
    </div>
    {#if costos.cotizaciones.length === 0}
      <div class="vacio"><Icono nombre="lista" /><b>No hay listas de este producto</b></div>
    {:else}
      <h2 class="rotulo">En las listas</h2>
      <ListaCostos cotizaciones={costos.cotizaciones} />
    {/if}
    {#if costos.ultima}
      <h2 class="rotulo">Última compra</h2>
      <div class="panel">
        <div class="renglon">
          <span class="t"><b>{costos.ultima.proveedor}</b><small>{costos.ultima.fecha}</small></span><span class="n">{plata(costos.ultima.costo)}</span>
        </div>
      </div>
    {/if}
  {:else if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
  {:else}
    <Esqueleto />
  {/if}
</PantallaSimple>
