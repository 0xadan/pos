<script lang="ts">
  // «Es por el pedido» de Cargar compra y de la revisión de la boleta (T-PC6-03). Ofrece los pedidos ENVIADOS del
  // proveedor; «Sin pedido» es el valor por defecto (nunca se preselecciona, aunque haya uno solo). Cambiar de proveedor
  // lo vuelve a «Sin pedido». `recargar` sube cuando el backend rechazó el pedido: se vuelve a pedir la lista y se
  // vuelve a «Sin pedido».
  import { textoOpcionPedido } from '../../lib/agendaVista'
  import type { ClienteReposicion, ResumenPedido } from '../../lib/reposicionApi'
  import ListaElegir from '../base/ListaElegir.svelte'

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
  // Arranca en el proveedor con el que se montó: volver a Cargar compra no pierde el pedido ya elegido.
  // svelte-ignore state_referenced_locally
  let anterior: number | null = proveedorId
  let falla = $state(false)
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
        if (mia !== vuelta) return
        lista = r
        falla = false
        // El pedido elegido ya no está entre los enviados (se cerró o se anuló): vuelve a «Sin pedido».
        if (valor !== null && !r.some((p) => p.id === valor)) valor = null
      },
      () => {
        if (mia !== vuelta) return
        lista = []
        falla = true
      },
    )
    if (recargar > 0) valor = null
  })

  /** «Pedido del 19/12». */
  const fechaDe = (r: ResumenPedido): string => textoOpcionPedido(r).split(' · ')[0]

  const sinProveedor = $derived(proveedorId === null)
  const sinPedidos = $derived(!sinProveedor && !falla && lista.length === 0)
  const deshabilitado = $derived(sinProveedor || sinPedidos || falla)
</script>

<div class="flex min-w-0 flex-col gap-0.75" data-testid="selector-pedido">
  <ListaElegir
    {id}
    rotulo="Es por el pedido"
    data-testid="compra-pedido"
    disabled={deshabilitado}
    value={valor === null ? '' : String(valor)}
    onchange={(v) => (valor = v === '' ? null : Number(v))}
  >
    {#if falla}
      <option value="">No se pudieron cargar</option>
    {:else if sinPedidos}
      <option value="">Sin pedidos enviados</option>
    {:else}
      <option value="">Sin pedido</option>
      {#each lista as r (r.id)}
        {@const texto = textoOpcionPedido(r)}
        <!-- La cantidad de productos solo desempata dos pedidos del mismo día. -->
        <option value={String(r.id)}>{lista.filter((o) => fechaDe(o) === fechaDe(r)).length > 1 ? texto : fechaDe(r)}</option>
      {/each}
    {/if}
  </ListaElegir>
  {#if falla}
    <span class="text-minimo font-semibold text-error" role="alert" data-testid="compra-pedido-falla">No se pudieron cargar los pedidos. La compra se guarda sin pedido.</span>
  {/if}
</div>
