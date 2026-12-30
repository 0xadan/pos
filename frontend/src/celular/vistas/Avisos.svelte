<script lang="ts">
  // Lámina 04e «Avisos»: solo el Dueño; los mismos que en la PC.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteSalud, type Aviso } from '../../lib/saludApi'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { marcarVistos, separarAvisos } from '../lib/avisosVistos'

  let { api, almacen, franja }: { api: Api; almacen: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>; franja: 'conectado' | 'sin_red' } = $props()

  let avisos = $state.raw<{ sinVer: Aviso[]; vistos: Aviso[] } | null>(null)
  let error = $state<string | null>(null)

  async function cargar(): Promise<void> {
    error = null
    try {
      const todos = await crearClienteSalud(api).avisos()
      avisos = separarAvisos(todos, almacen)
      marcarVistos(todos, almacen)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())
</script>

<Barra titulo="Avisos" atras={() => (location.hash = '#/mas')} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
  {:else if avisos === null}
    <Esqueleto />
  {:else if avisos.sinVer.length + avisos.vistos.length === 0}
    <p class="nota">No hay avisos.</p>
  {:else}
    {#each [{ titulo: 'Sin ver', lista: avisos.sinVer }, { titulo: 'Vistos', lista: avisos.vistos }] as grupo (grupo.titulo)}
      {#if grupo.lista.length > 0}
        <h2 class="rotulo">{grupo.titulo}</h2>
        <div class="panel">
          {#each grupo.lista as a, i (i)}
            <div class="renglon largo">
              <Icono nombre={a.nivel === 'grave' ? 'error' : 'alerta'} clase={a.nivel} /><span class="t"><b>{a.texto}</b></span>
            </div>
          {/each}
        </div>
      {/if}
    {/each}
  {/if}
</main>
