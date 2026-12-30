<script lang="ts">
  // Lámina 04e «Cuenta de un cliente»: arriba lo que debe; abajo los últimos 20 movimientos.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteClientesApi, type ResultadoMovimientosCliente } from '../../lib/clientesApi'
  import { diaMesDeFecha, fechaEnAR, horaAR } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { nombreMovimiento } from '../lib/clientesCelular'
  import { plata } from '../lib/fichaCelular'

  let { api, id, franja }: { api: Api; id: number; franja: 'conectado' | 'sin_red' } = $props()

  let datos = $state.raw<ResultadoMovimientosCliente | null>(null)
  let error = $state<string | null>(null)

  const c = $derived(datos?.cliente)
  const debe = $derived(c?.saldoCentavos ?? 0)
  const movimientos = $derived(
    [...(datos?.movimientos ?? [])].sort((a, b) => b.fechaHora.localeCompare(a.fechaHora) || b.id - a.id).slice(0, 20),
  )

  async function cargar(): Promise<void> {
    error = null
    try {
      datos = await crearClienteClientesApi(api).listarMovimientos(id)
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  const cuando = (iso: string): string => `${diaMesDeFecha(fechaEnAR(new Date(iso)))} · ${horaAR(new Date(iso))}`
</script>

<Barra titulo={c?.nombre ?? 'Cliente'} atras={() => (location.hash = '#/mas/clientes')} />
<Franja estado={franja} />
{#if c}
  <div class="cuenta-fija">
    <div class="n"><span>{debe < 0 ? 'A favor' : 'Debe'}</span><b>{debe === 0 ? 'No debe.' : plata(Math.abs(debe))}</b></div>
    <progress class="avance" max={Math.max(1, c.limiteCentavos)} value={Math.max(0, Math.min(debe, c.limiteCentavos))} aria-label="Cuánto usó de su límite"></progress>
    <div class="n">
      <span>Límite {plata(c.limiteCentavos)}</span>
      {#if debe > c.limiteCentavos}
        <span class="estado aten"><Icono nombre="alerta" />Pasó su límite por {plata(debe - c.limiteCentavos)}</span>
      {:else}
        <span>Le quedan {plata(c.limiteCentavos - Math.max(0, debe))}</span>
      {/if}
    </div>
  </div>
{/if}
<main class="cuerpo">
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
  {:else if datos === null}
    <Esqueleto />
  {:else if movimientos.length === 0}
    <p class="nota">Sin movimientos.</p>
  {:else}
    <h2 class="rotulo primero">Movimientos</h2>
    <div class="panel">
      {#each movimientos as m (m.id)}
        <div class="renglon">
          <span class="t"><b>{nombreMovimiento(m)}</b><small>{cuando(m.fechaHora)}</small></span>
          <span class="n">{m.montoCentavos < 0 ? '−' : ''}{plata(Math.abs(m.montoCentavos))}</span>
        </div>
      {/each}
    </div>
  {/if}
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn lleno principal crece" disabled={debe <= 0 || franja === 'sin_red'} onclick={() => (location.hash = `#/mas/clientes/${id}/cobrar`)}>
    Cobrar la deuda
  </button>
</div>
