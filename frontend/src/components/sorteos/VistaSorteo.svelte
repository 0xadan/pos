<script lang="ts">
  // Un sorteo del Dueño: lo lee y muestra el formulario (nuevo, borrador o «Editar») o el detalle por estado.
  import { onDestroy, onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ClienteProductos } from '../../lib/productosApi'
  import type { ClienteSorteosApi, FichaSorteo } from '../../lib/sorteosApi'
  import { ERROR_SORTEO, SORTEO_NO_EXISTE, hrefSorteos } from '../../lib/sorteosVista'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import DetalleSorteo from './DetalleSorteo.svelte'
  import FormularioSorteo from './FormularioSorteo.svelte'

  interface Props {
    cliente: ClienteSorteosApi
    productosApi: Pick<ClienteProductos, 'listar'>
    /** null: sorteo nuevo. */
    id: number | null
  }
  let { cliente, productosApi, id }: Props = $props()

  let ficha = $state.raw<FichaSorteo | null>(null)
  let error = $state(false)
  let noExiste = $state(false)
  let ocupado = $state(false)
  let editando = $state(false)
  /** El formulario se vuelve a armar después de guardar. */
  let version = $state(0)
  let formulario = $state<ReturnType<typeof FormularioSorteo>>()
  let lectura = 0

  const conFormulario = $derived(id === null || (ficha !== null && (ficha.situacion === 'BORRADOR' || editando)))

  /** Lectura del lector (RN-15): solo el formulario con el premio editable tiene campo de código. */
  export function leer(codigo: string): boolean {
    return formulario?.leer(codigo) ?? false
  }

  async function cargar(): Promise<void> {
    if (id === null) return
    const mia = ++lectura
    ocupado = true
    try {
      const f = await cliente.obtener(id)
      if (mia !== lectura) return
      ficha = f
      error = false
    } catch (e) {
      if (mia !== lectura) return
      if (e instanceof ErrorApi && e.estado === 404) noExiste = true
      else error = true
    } finally {
      if (mia === lectura) ocupado = false
    }
  }

  function alGuardar(guardado: FichaSorteo): void {
    if (id === null) {
      location.replace(hrefSorteos(guardado.id))
      return
    }
    ficha = guardado
    editando = false
    version++
  }

  onMount(() => void cargar())
  onDestroy(() => {
    lectura++
  })
</script>

{#if noExiste}
  <Panel etiqueta="Sorteo"><EstadoVacio titulo={SORTEO_NO_EXISTE} icono="precio" /></Panel>
{:else}
  {#if error}<ErrorCarga mensaje={ERROR_SORTEO} {ocupado} onReintentar={() => void cargar()} />{/if}
  {#if conFormulario}
    {#key version}
      <FormularioSorteo bind:this={formulario} {cliente} {productosApi} {ficha} onGuardado={alGuardar} />
    {/key}
  {:else if ficha !== null}
    <DetalleSorteo {cliente} {ficha} onCambio={cargar} onEditar={() => (editando = true)} />
  {:else if !error}
    <Cargando class="p-4 text-center text-control" />
  {/if}
{/if}
