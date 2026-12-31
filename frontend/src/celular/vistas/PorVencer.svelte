<script lang="ts">
  // Lámina 04q §3: lo vencido y lo que vence en 7 días (RF-36, RF-79). El Cajero lo recibe sin costos.
  import { onMount, untrack } from 'svelte'
  import type { Api } from '../../lib/api'
  import { fechaEnAR } from '../../lib/fechaAR'
  import { avisoVence } from '../../lib/vencimiento'
  import Barra from '../componentes/Barra.svelte'
  import ErrorReintento from '../componentes/ErrorReintento.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { alVolver } from '../lib/alVolver'
  import { textoFallo } from '../lib/avisos'
  import { pedirPorVencer, type PorVencer } from '../lib/inicioCelular'

  let { api, franja, volver }: { api: Api; franja: 'conectado' | 'sin_red'; volver: string } = $props()

  let lista = $state.raw<PorVencer[] | null>(null)
  let error = $state<string | null>(null)
  let hoy = $state(fechaEnAR(new Date()))

  async function cargar(): Promise<void> {
    error = null
    hoy = fechaEnAR(new Date())
    try {
      lista = await pedirPorVencer(api)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => alVolver(document, () => void cargar()))
  // Al abrir y al volver la conexión.
  const enLinea = $derived(franja === 'conectado')
  $effect(() => {
    void enLinea
    untrack(() => void cargar())
  })
</script>

<Barra titulo="Por vencer" atras={() => (location.hash = volver)} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if error}
    <ErrorReintento mensaje={error} probar={() => void cargar()} />
  {:else if lista === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <div class="vacio"><Icono nombre="calendario" /><b>Nada vence esta semana</b></div>
  {:else}
    <div class="panel">
      {#each lista as p (p.id)}
        {@const a = avisoVence(p.venceEl, hoy)}
        <a class="renglon" href={`#/productos/${p.id}`}>
          <Icono nombre="calendario" /><span class="t"><b>{p.nombre}</b><small class:vencido={a?.vencido}>{a?.texto}</small></span><Icono nombre="ir" clase="ir" />
        </a>
      {/each}
    </div>
  {/if}
</main>
