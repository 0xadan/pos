<script lang="ts">
  // Lámina 04e «Clientes y fiado»: de lectura; se cargan y se editan en la PC.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteClientesApi, type Cliente } from '../../lib/clientesApi'
  import { diaMesDeFecha, fechaEnAR } from '../../lib/fechaAR'
  import { restarDias } from '../../lib/periodo'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo } from '../lib/avisos'
  import { listaClientes } from '../lib/clientesCelular'
  import { plata } from '../lib/fichaCelular'

  let { api, franja }: { api: Api; franja: 'conectado' | 'sin_red' } = $props()

  let clientes = $state.raw<Cliente[] | null>(null)
  let error = $state<string | null>(null)
  let filtro = $state<'deben' | 'todos'>('deben')
  let busqueda = $state('')

  const plano = (t: string): string => t.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
  const deben = $derived(listaClientes(clientes ?? [], 'deben').length)
  const lista = $derived(listaClientes(clientes ?? [], filtro).filter((c) => plano(c.nombre).includes(plano(busqueda.trim()))))

  async function cargar(): Promise<void> {
    error = null
    try {
      clientes = await crearClienteClientesApi(api).listar()
    } catch (e) {
      error = textoFallo(e)
    }
  }
  onMount(() => void cargar())

  function detalle(c: Cliente): string {
    if (c.saldoCentavos <= 0) return 'No debe'
    const desde = c.antiguedad?.deudaMasViejaDesde
    if (!desde) return ''
    const dia = desde.length === 10 ? desde : fechaEnAR(new Date(desde))
    const hoy = fechaEnAR(new Date())
    return `Debe desde ${dia === hoy ? 'hoy' : dia === restarDias(hoy, 1) ? 'ayer' : `el ${diaMesDeFecha(dia)}`}`
  }
</script>

<Barra titulo="Clientes y fiado" atras={() => (location.hash = '#/mas')} />
<Franja estado={franja} />
<main class="cuerpo">
  <label class="campo">
    <span>Buscar</span>
    <span class="caja"><Icono nombre="buscar" /><input type="search" name="buscar-cliente" autocomplete="off" placeholder="Nombre del cliente" bind:value={busqueda} /></span>
  </label>
  <div class="chips" role="group" aria-label="Filtro">
    <button type="button" class="chip" aria-pressed={filtro === 'deben'} onclick={() => (filtro = 'deben')}>
      {#if filtro === 'deben'}<Icono nombre="tilde" />{/if}Deben · {deben}
    </button>
    <button type="button" class="chip" aria-pressed={filtro === 'todos'} onclick={() => (filtro = 'todos')}>
      {#if filtro === 'todos'}<Icono nombre="tilde" />{/if}Todos
    </button>
  </div>
  {#if error}
    <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
  {:else if clientes === null}
    <Esqueleto />
  {:else if lista.length === 0}
    <p class="nota">{busqueda.trim() !== '' ? 'No hay clientes con ese nombre.' : filtro === 'deben' ? 'Nadie debe.' : 'No hay clientes.'}</p>
  {:else}
    <div class="panel">
      {#each lista as c (c.id)}
        <a class="renglon" href="#/mas/clientes/{c.id}">
          <span class="t">
            <b>{c.nombre}</b>
            {#if c.saldoCentavos > c.limiteCentavos}<span class="sello aten"><Icono nombre="alerta" />Pasó su límite</span>{:else}<small>{detalle(c)}</small>{/if}
          </span>
          {#if c.saldoCentavos > 0}<span class="n">{plata(c.saldoCentavos)}</span>{/if}<Icono nombre="ir" clase="ir" />
        </a>
      {/each}
    </div>
  {/if}
</main>
