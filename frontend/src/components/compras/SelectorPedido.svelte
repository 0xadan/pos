<script lang="ts">
  // Cuarto campo «Pedido» de Cargar compra y de la revisión de la boleta (T-PC6-03, tanda 4; dibujos CompraNuevaPedido,
  // CompraNuevaPedidoLista, CompraNuevaSinPedidos, CompraNuevaPedidoCerrado y BoletaRevisionPedido). Ofrece los pedidos
  // ENVIADOS del proveedor; «Sin pedido» es el valor por defecto (nunca se preselecciona, aunque haya uno solo).
  // Cambiar de proveedor lo vuelve a «Sin pedido». `recargar` sube cuando el backend rechazó el pedido: se vuelve a
  // pedir la lista y se vuelve a «Sin pedido».
  import { textoOpcionPedido } from '../../lib/agendaVista'
  import type { ClienteReposicion, ResumenPedido } from '../../lib/reposicionApi'
  import Desplegable from '../gestion/Desplegable.svelte'

  interface Props {
    proveedorId: number | null
    /** Id del pedido elegido o null (= «Sin pedido»). */
    valor: number | null
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    recargar?: number
    id?: string
  }
  let { proveedorId, valor = $bindable(), reposicionApi, recargar = 0, id = 'compra-pedido' }: Props = $props()

  let lista = $state<ResumenPedido[]>([])
  let anterior: number | null = null
  let vuelta = 0

  $effect(() => {
    const prov = proveedorId
    void recargar
    if (anterior !== prov) valor = null
    anterior = prov
    const mia = ++vuelta
    if (prov === null) {
      lista = []
      return
    }
    reposicionApi.pedidos({ estado: 'ENVIADO', proveedorId: prov }).then(
      (r) => {
        if (mia === vuelta) lista = r
      },
      () => {
        if (mia === vuelta) lista = []
      },
    )
    if (recargar > 0) valor = null
  })

  const sinProveedor = $derived(proveedorId === null)
  const sinPedidos = $derived(!sinProveedor && lista.length === 0)
  const deshabilitado = $derived(sinProveedor || sinPedidos)
</script>

<div class="flex min-w-0 flex-col" data-testid="selector-pedido">
  <label class="etiqueta-campo" for={id}>Pedido</label>
  <Desplegable
    {id}
    testid="compra-pedido"
    {deshabilitado}
    valor={valor === null ? '' : String(valor)}
    onchange={(v) => (valor = v === '' ? null : Number(v))}
  >
    {#if sinPedidos}
      <option value="">Sin pedidos enviados</option>
    {:else}
      <option value="">Sin pedido</option>
      {#each lista as r (r.id)}
        <option value={String(r.id)}>{textoOpcionPedido(r)}</option>
      {/each}
    {/if}
  </Desplegable>
  {#if !deshabilitado}
    <span class="mt-[0.375em] text-[0.8125em] text-tinta-suave">Después de guardar no se puede cambiar.</span>
  {/if}
</div>
