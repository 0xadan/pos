<script lang="ts">
  // Compras cargadas, con filtros por proveedor y fechas (RF-65). T-PC1-21.
  import { onMount } from 'svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { formatearPantalla } from '../../lib/dinero'
  import type { FichaProveedor } from '../../lib/proveedores'
  import DetalleCompra from './DetalleCompra.svelte'
  import { mensajeError } from './errores'
  import { fechaCorta } from './fecha'

  interface Props {
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
  }
  let { comprasApi, proveedores }: Props = $props()

  let compras = $state<Compra[]>([])
  let detalle = $state<Compra | null>(null)
  let proveedorId = $state('')
  let desde = $state('')
  let hasta = $state('')
  let error = $state<string | null>(null)
  let consulta = 0

  const nombre = (id: number) => proveedores.find((p) => p.id === id)?.nombre ?? ''

  async function cargar(): Promise<void> {
    const mia = ++consulta
    detalle = null
    try {
      const r = await comprasApi.listar({ desde, hasta, proveedorId: proveedorId === '' ? null : Number(proveedorId) })
      if (mia !== consulta) return
      compras = r
      error = null
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    }
  }

  async function ver(id: number): Promise<void> {
    try {
      detalle = await comprasApi.ver(id)
      error = null
    } catch (e) {
      error = mensajeError(e)
    }
  }

  onMount(() => void cargar())

  const claseCampo = 'mt-1 block rounded-lg border border-slate-400 bg-white px-3 py-2 text-base'
</script>

<div class="mt-5 rounded-xl border border-slate-300 bg-white p-6 shadow">
  <div class="flex flex-wrap gap-4 text-sm font-medium text-slate-700">
    <label>
      Filtrar por proveedor
      <select class={claseCampo} bind:value={proveedorId} onchange={() => void cargar()}>
        <option value="">Todos</option>
        {#each proveedores as p (p.id)}
          <option value={String(p.id)}>{p.nombre}</option>
        {/each}
      </select>
    </label>
    <label>Desde <input class={claseCampo} type="date" bind:value={desde} onchange={() => void cargar()} /></label>
    <label>Hasta <input class={claseCampo} type="date" bind:value={hasta} onchange={() => void cargar()} /></label>
  </div>

  {#if error}
    <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}

  {#if compras.length === 0}
    <p class="mt-4 text-slate-600">No hay compras para mostrar.</p>
  {:else}
    <table class="mt-4 w-full text-left">
      <thead class="text-sm text-slate-600">
        <tr><th>Fecha</th><th>Proveedor</th><th>Número</th><th>Total</th><th></th></tr>
      </thead>
      <tbody>
        {#each compras as c (c.id)}
          <tr class="border-t border-slate-200" data-testid="compra-fila">
            <td class="py-2">{fechaCorta(c.fecha)}</td>
            <td>{nombre(c.proveedorId)}</td>
            <td>{c.numeroComprobante ?? ''}</td>
            <td>{formatearPantalla(c.totalCentavos)}</td>
            <td class="text-right">
              <button
                type="button"
                class="rounded-lg border border-slate-300 px-3 py-1 text-sm font-semibold hover:bg-slate-50"
                onclick={() => void ver(c.id)}>Ver</button
              >
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

{#if detalle}
  <DetalleCompra compra={detalle} proveedor={nombre(detalle.proveedorId)} />
{/if}
