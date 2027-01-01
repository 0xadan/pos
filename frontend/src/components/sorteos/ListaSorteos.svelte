<script lang="ts">
  // Lista de sorteos del Dueño (RF-100; láminas P-Sorteos, -vacio, -error-carga y -lista-larga): las tarjetas del que
  // está en marcha, el buscador con los filtros y la tabla.
  import { onDestroy, onMount } from 'svelte'
  import type { ClienteSorteosApi, FilaSorteo } from '../../lib/sorteosApi'
  import {
    ERROR_LISTA,
    FILTROS_SORTEO,
    LISTA_VACIA,
    LISTA_VACIA_AYUDA,
    filaLista,
    filtrarSorteos,
    hrefSorteos,
    tarjetasLista,
  } from '../../lib/sorteosVista'
  import { hoyAR } from '../../lib/fechaAR'
  import Buscador from '../base/Buscador.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'
  import type { ColumnaTabla } from '../base/tabla'

  let { cliente }: { cliente: ClienteSorteosApi } = $props()

  const COLUMNAS: readonly ColumnaTabla[] = [
    { id: 'nombre', titulo: 'Sorteo' },
    { id: 'estado', titulo: 'Estado', ancho: 150 },
    { id: 'compras', titulo: 'Compras', ancho: 110 },
    { id: 'seSortea', titulo: 'Se sortea', ancho: 80 },
    { id: 'numeros', titulo: 'Números', ancho: 70, derecha: true },
    { id: 'premio', titulo: 'Premio', ancho: 100, derecha: true },
    { id: 'ganador', titulo: 'Ganador', ancho: 80, derecha: true },
  ]

  let filas = $state.raw<FilaSorteo[]>([])
  let cargado = $state(false)
  let error = $state(false)
  let ocupado = $state(false)
  let busqueda = $state('')
  let filtro = $state('Todos')
  let lectura = 0

  const visibles = $derived(filtrarSorteos(filas, filtro, busqueda))
  const tarjetas = $derived(tarjetasLista(filas, hoyAR()))
  const elegida = $derived(visibles[0]?.id ?? null)

  async function cargar(): Promise<void> {
    const mia = ++lectura
    ocupado = true
    try {
      const l = await cliente.listar()
      if (mia !== lectura) return
      filas = l
      cargado = true
      error = false
    } catch {
      if (mia === lectura) error = true
    } finally {
      if (mia === lectura) ocupado = false
    }
  }

  onMount(() => void cargar())
  onDestroy(() => {
    lectura++
  })
</script>

{#if !error && tarjetas.length > 0}
  <div class="grid shrink-0 grid-cols-1 gap-3 min-[48rem]:grid-cols-3">
    {#each tarjetas as t (t.rotulo)}
      <TarjetaNumero rotulo={t.rotulo} valor={t.valor}>
        {#if t.nota}<Estado tono="espera" icono="reloj" texto={t.nota} />{/if}
      </TarjetaNumero>
    {/each}
  </div>
{/if}

<Panel etiqueta="Sorteos" class="min-h-96 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3">
  <div class="flex shrink-0 flex-wrap items-center gap-2.5">
    <Buscador bind:value={busqueda} etiqueta="Buscar un sorteo" class="min-w-60 flex-1" />
    <FilaBotones
      etiqueta="Filtro de sorteos"
      variante="pildoras"
      opciones={FILTROS_SORTEO.map((f) => ({ id: f, nombre: f }))}
      elegido={filtro}
      onElegir={(id) => (filtro = id)}
    />
  </div>
  {#if error}
    <ErrorCarga mensaje={ERROR_LISTA} {ocupado} onReintentar={() => void cargar()} />
  {:else if !cargado}
    <Cargando class="p-4 text-center text-control" />
  {:else if filas.length === 0}
    <EstadoVacio titulo={LISTA_VACIA} texto={LISTA_VACIA_AYUDA} icono="precio" class="my-auto" />
  {:else}
    <Tabla
      etiqueta="Sorteos"
      columnas={COLUMNAS}
      filas={visibles}
      clave={(f: FilaSorteo) => f.id}
      {elegida}
      onElegir={(f: FilaSorteo) => location.assign(hrefSorteos(f.id))}
      testidFila={() => 'sorteo-fila'}
      altoFila={40}
    >
      {#snippet celda(f: FilaSorteo, c: ColumnaTabla)}
        {@const v = filaLista(f)}
        {#if c.id === 'estado'}
          <Estado tono={v.estado.tono} texto={v.estado.texto} icono={v.estado.icono} />
        {:else if c.id === 'nombre'}
          <span title={v.nombre}>{v.nombre}</span>
        {:else}
          <span class="num">{v[c.id as 'compras' | 'seSortea' | 'numeros' | 'premio' | 'ganador']}</span>
        {/if}
      {/snippet}
      {#snippet vacio()}<EstadoVacio titulo="Ningún sorteo con esa búsqueda." />{/snippet}
    </Tabla>
  {/if}
</Panel>
