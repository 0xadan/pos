<script lang="ts">
  // Qué no coincide entre la boleta y lo que anotó quien compró (RF-78, RF-41; lámina Q-Boleta-contra-lo-respondido).
  // Solo si el pedido elegido se mandó al celular. No traba guardar.
  import { diferenciasConBoleta, type ClienteEncargo, type EncargoPC, type RenglonBoleta } from '../../lib/encargo'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    proveedorId: number | null
    pedidoId: number | null
    renglones: readonly RenglonBoleta[]
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    encargoApi: Pick<ClienteEncargo, 'ver'>
  }
  let { proveedorId, pedidoId, renglones, reposicionApi, encargoApi }: Props = $props()

  let encargo = $state.raw<EncargoPC | null>(null)
  let falla = $state(false)
  let reintento = $state(0)
  let consulta = 0

  // Solo se vuelve a pedir si cambian de verdad: la revisión de la boleta se reemplaza entera al recalcular.
  const elPedido = $derived(pedidoId)
  const elProveedor = $derived(proveedorId)

  $effect(() => {
    const mia = ++consulta
    void reintento
    encargo = null
    falla = false
    const id = elPedido
    const proveedor = elProveedor
    if (id === null || proveedor === null) return
    void traer(proveedor, id).then(
      (e) => {
        if (mia === consulta) encargo = e
      },
      () => {
        if (mia === consulta) falla = true
      },
    )
  })

  async function traer(proveedor: number, id: number): Promise<EncargoPC | null> {
    const p = (await reposicionApi.pedidos({ estado: 'ENVIADO', proveedorId: proveedor })).find((x) => x.id === id)
    return p?.encargo ? encargoApi.ver(id) : null
  }

  const diferencias = $derived(encargo === null || encargo.respondidos === 0 ? [] : diferenciasConBoleta(encargo, renglones))
</script>

{#if falla}
  <Aviso tipo="atencion" titulo="No se pudo comparar con lo que anotó quien compró." testid="encargo-diferencias-falla" accion={{ texto: 'Reintentar', onclick: () => reintento++ }} />
{:else if encargo !== null && encargo.respondidos > 0}
  {#if diferencias.length === 0}
    <Aviso tipo="listo" titulo="Coincide con lo que anotó {encargo.comprador}." testid="encargo-coincide" />
  {:else}
    <Aviso tipo="atencion" testid="encargo-diferencias">
      <b>{diferencias.length === 1 ? '1 diferencia' : `${diferencias.length} diferencias`} con lo que anotó {encargo.comprador}</b>
      <ul class="m-0 list-none p-0">
        {#each diferencias as d, i (i)}<li><b>{d.producto}:</b> {d.texto}</li>{/each}
      </ul>
    </Aviso>
  {/if}
{/if}
