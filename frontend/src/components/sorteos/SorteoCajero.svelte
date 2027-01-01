<script lang="ts">
  // «Ofertas» del Cajero (RN-21, RN-32; láminas P-Sorteo-cajero*): el sorteo en marcha, sin importes vendidos, costos
  // ni ganador. El backend ya no le manda esos datos.
  import { onDestroy, onMount } from 'svelte'
  import type { ClienteSorteosApi, SorteoEnMarcha } from '../../lib/sorteosApi'
  import { ERROR_SORTEO, SIN_SORTEO, estadoDeSorteo, panelElSorteo } from '../../lib/sorteosVista'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import CuponesSorteo from './CuponesSorteo.svelte'
  import Renglones from './Renglones.svelte'
  import TarjetasConteo from './TarjetasConteo.svelte'

  let { cliente }: { cliente: ClienteSorteosApi } = $props()

  let sorteo = $state.raw<SorteoEnMarcha | null>(null)
  let gratis = $state({ hoy: 0, tope: 0 })
  let cargado = $state(false)
  let error = $state(false)
  let ocupado = $state(false)
  let lectura = 0

  const panel = $derived(sorteo === null ? null : panelElSorteo(sorteo))

  async function cargar(): Promise<void> {
    const mia = ++lectura
    ocupado = true
    try {
      const m = await cliente.enMarcha()
      if (mia !== lectura) return
      sorteo = m.sorteo
      gratis = { hoy: m.gratisHoy, tope: m.gratisTope }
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

{#if error}
  <ErrorCarga mensaje={ERROR_SORTEO} {ocupado} onReintentar={() => void cargar()} />
{:else if !cargado}
  <Cargando class="p-4 text-center text-control" />
{:else if sorteo === null || panel === null}
  <Panel etiqueta="Sorteo">
    <EstadoVacio titulo={SIN_SORTEO} icono="precio" />
  </Panel>
{:else}
  <TarjetasConteo conteos={sorteo} />
  <div class="grid shrink-0 grid-cols-1 gap-3 min-[68.75rem]:min-h-0 min-[68.75rem]:flex-1 min-[68.75rem]:shrink min-[68.75rem]:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)]">
    {#key sorteo.id}
      <CuponesSorteo
        {cliente}
        sorteoId={sorteo.id}
        nombre={sorteo.nombre}
        rol="CAJERO"
        tope={sorteo.tope}
        estado={estadoDeSorteo('EN_MARCHA')}
        {gratis}
        hayGanador={false}
        onCambio={() => void cargar()}
      />
    {/key}
    <Panel titulo="El sorteo" class="min-h-0" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="sorteo-el-sorteo">
      <BloqueFicha titulo="Premio">
        <div class="rounded-control border border-linea">
          <table class="w-full border-collapse text-control" aria-label="Premio">
            <thead class="sobre-azul">
              <tr class="h-6.5 bg-azul text-minimo font-bold text-white">
                <th scope="col" class="px-2.5 text-left">Producto</th>
                <th scope="col" class="px-2.5 text-right">Cantidad</th>
              </tr>
            </thead>
            <tbody>
              <!-- Por índice: dos productos del premio pueden llamarse igual. -->
              {#each panel.premio as p, i (i)}
                <tr class="h-9 border-b border-linea-renglon last:border-b-0">
                  <td class="px-2.5">{p.nombre}</td>
                  <td class="num px-2.5 text-right font-bold">{p.cantidad}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </BloqueFicha>
      <BloqueFicha titulo="Cuándo"><Renglones filas={panel.cuando} /></BloqueFicha>
      <BloqueFicha titulo="Números"><Renglones filas={panel.numeros} /></BloqueFicha>
    </Panel>
  </div>
{/if}
