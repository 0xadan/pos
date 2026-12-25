<script lang="ts">
  // «Es por el pedido» de Cargar compra y de la revisión de la boleta (T-PC6-03). Ofrece los pedidos ENVIADOS del
  // proveedor; «Sin pedido» es el valor por defecto (nunca se preselecciona, aunque haya uno solo). Cambiar de proveedor
  // lo vuelve a «Sin pedido». `recargar` sube cuando el backend rechazó el pedido: se vuelve a pedir la lista y se
  // vuelve a «Sin pedido».
  // Con `actual` es el de «Cambiar pedido» de una compra ya guardada (RF-90, propuesta 0136): los pedidos a la vista,
  // sin el de ahora, y nada elegido (`undefined`) hasta que se toca uno: «Sin pedido» también se elige a propósito.
  import { tick } from 'svelte'
  import { SIN_PEDIDO, opcionesCambioPedido, textoOpcionPedido } from '../../lib/agendaVista'
  import type { ClienteReposicion, ResumenPedido } from '../../lib/reposicionApi'
  import Aviso from '../base/Aviso.svelte'
  import Circulos from '../base/Circulos.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'

  interface Props {
    proveedorId: number | null
    /** Id del pedido elegido o null (= «Sin pedido»); undefined = sin elegir, solo con `actual`. */
    valor: number | null | undefined
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    recargar?: number
    id?: string
    /** El pedido que la compra ya guardada tiene hoy (null = ninguno). */
    actual?: number | null
    deshabilitado?: boolean
  }
  let { proveedorId, valor = $bindable(), reposicionApi, recargar = 0, id = 'compra-pedido', actual, deshabilitado: apagado = false }: Props = $props()

  let lista = $state<ResumenPedido[]>([])
  // Arranca en el proveedor con el que se montó: volver a Cargar compra no pierde el pedido ya elegido.
  // svelte-ignore state_referenced_locally
  let anterior: number | null = proveedorId
  let falla = $state(false)
  let cargada = $state(false)
  let reintento = $state(0)
  let vuelta = 0
  const nada = (): null | undefined => (actual === undefined ? null : undefined)

  $effect(() => {
    const prov = proveedorId
    void recargar
    void reintento
    if (anterior !== prov) valor = nada()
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
        cargada = true
        // El pedido elegido ya no está entre los enviados (se cerró o se anuló): vuelve a «Sin pedido».
        if (valor != null && !r.some((p) => p.id === valor)) valor = nada()
        void enfocarPrimera()
      },
      () => {
        if (mia !== vuelta) return
        lista = []
        falla = true
      },
    )
    if (recargar > 0) valor = nada()
  })

  let grupo = $state<HTMLElement>()
  /** Las opciones llegan con la ventana ya abierta (o después de un rechazo): el foco va a la primera, si nadie lo tomó. */
  async function enfocarPrimera(): Promise<void> {
    if (actual === undefined) return
    await tick()
    const foco = document.activeElement
    if (foco === null || foco === document.body || foco.getAttribute('role') === 'dialog') grupo?.querySelector('input')?.focus()
  }

  /** «Pedido del 19/12». */
  const fechaDe = (r: ResumenPedido): string => textoOpcionPedido(r).split(' · ')[0]

  const sinProveedor = $derived(proveedorId === null)
  const sinPedidos = $derived(!sinProveedor && !falla && lista.length === 0)
  const deshabilitado = $derived(sinProveedor || sinPedidos || falla)
  const opciones = $derived(actual === undefined ? [] : opcionesCambioPedido(lista, actual))
</script>

{#if actual !== undefined}
  {#if falla}
    <Aviso tipo="error" rol="alert" titulo="No se pudieron cargar los pedidos." testid="{id}-falla" accion={{ texto: 'Reintentar', onclick: () => (reintento += 1) }} />
  {:else if cargada}
    {#if !lista.some((p) => p.id !== actual)}
      <p class="m-0 text-control" data-testid="{id}-sin-otros">No hay otros pedidos enviados de este proveedor.</p>
    {/if}
    {#if opciones.length > 0}
      <div bind:this={grupo}>
        <Circulos
          {opciones}
          rotulo="Pasarla a"
          testid={id}
          deshabilitado={apagado}
          elegido={valor === undefined ? null : valor === null ? SIN_PEDIDO : String(valor)}
          onElegir={(v) => (valor = v === SIN_PEDIDO ? null : Number(v))}
        />
      </div>
    {/if}
  {/if}
{:else}
  <div class="flex min-w-0 flex-col gap-0.75" data-testid="selector-pedido">
    <ListaElegir
      {id}
      rotulo="Es por el pedido"
      data-testid="compra-pedido"
      disabled={deshabilitado}
      value={valor == null ? '' : String(valor)}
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
{/if}
