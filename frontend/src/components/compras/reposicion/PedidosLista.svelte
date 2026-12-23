<script lang="ts">
  // La lista de pedidos a proveedor (lámina Q-Pedido-borrador; RF-90): filtro por estado y hasta 500 pedidos sin
  // paginar. El listado del backend no trae el total ni la fecha de entrega: a la derecha va la cantidad de productos.
  import { onMount } from 'svelte'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { estadoDeChip, fechaFila, type ChipPedidos } from '../../../lib/reposicionVista'
  import Aviso from '../../base/Aviso.svelte'
  import Estado, { type TonoEstado } from '../../base/Estado.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import FilaBotones from '../../base/FilaBotones.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    reposicionApi: ClienteReposicion
    elegidoId: number | null
    onElegir: (id: number) => void
    /** Lo que quedó a la vista después de cargar (para abrir el primero). */
    onCargado: (pedidos: ResumenPedido[]) => void
  }
  let { reposicionApi, elegidoId, onElegir, onCargado }: Props = $props()

  const OPCIONES: readonly { id: ChipPedidos; nombre: string }[] = [
    { id: 'Todos', nombre: 'Todos' },
    { id: 'Borradores', nombre: 'Borradores' },
    { id: 'Enviados', nombre: 'Enviados' },
    { id: 'Recibidos', nombre: 'Recibidos' },
  ]

  let chip = $state<ChipPedidos>('Todos')
  let pedidos = $state<ResumenPedido[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  export async function recargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await reposicionApi.pedidos({ estado: estadoDeChip(chip), proveedorId: null, limite: 500 })
      if (mia !== consulta) return
      pedidos = r
      error = null
      onCargado(r)
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function estado(p: ResumenPedido): { tono: TonoEstado; texto: string } {
    const dia = (iso: string | null): string => fechaFila({ enviadoEn: iso, createdAt: p.createdAt }).slice(0, 5)
    if (p.estado === 'BORRADOR') return { tono: 'info', texto: `Borrador · ${dia(null)}` }
    if (p.estado === 'ENVIADO') return { tono: 'info', texto: `Enviado el ${dia(p.enviadoEn)}` }
    if (p.estado === 'RECIBIDO') return { tono: 'listo', texto: `Recibido el ${dia(p.cerradoEn)}` }
    return { tono: 'apagado', texto: `Anulado el ${dia(p.cerradoEn)}` }
  }

  onMount(() => void recargar())
</script>

<section class="flex shrink-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie max-lg:max-h-48 lg:w-60 2xl:w-82.5" aria-label="Pedidos" data-testid="tabla-pedidos">
  <div class="flex shrink-0 border-b border-linea px-2 py-2.5">
    <FilaBotones
      opciones={OPCIONES}
      elegido={chip}
      onElegir={(id) => {
        chip = id
        void recargar()
      }}
      etiqueta="Estado"
      variante="pildoras"
      class="gap-0.5!"
      testid="pedidos-estado"
    />
  </div>
  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if error}<div class="p-3"><Aviso tipo="error" titulo={error} rol="alert" accion={{ texto: 'Reintentar', onclick: () => void recargar() }} /></div>{/if}
    {#if !cargando && !error && pedidos.length === 0}
      <div class="p-3"><EstadoVacio titulo={chip === 'Todos' ? 'Todavía no hay pedidos.' : 'No hay pedidos con ese filtro.'} testid="pedidos-vacio" /></div>
    {/if}
    <ul class="m-0 flex list-none flex-col p-0">
      {#each pedidos as p (p.id)}
        {@const si = p.id === elegidoId}
        {@const e = estado(p)}
        <li class="flex">
          <button
            type="button"
            class="flex min-h-13 w-full cursor-pointer items-center gap-2 border-0 border-b border-solid border-linea-renglon px-3 py-1 text-left {si ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-transparent hover:bg-azul-muy-claro'}"
            aria-current={si ? 'true' : undefined}
            aria-label="Pedido a {p.proveedorNombre}"
            data-testid="pedido-fila"
            onclick={() => onElegir(p.id)}
          >
            <span class="min-w-0 flex-1">
              <span class="block truncate {si ? 'font-bold' : 'font-semibold'}">{p.proveedorNombre}</span>
              <Estado tono={e.tono} texto={e.texto} />
            </span>
            <span class="shrink-0 text-detalle text-tinta-suave">{p.cantidadItems === 1 ? '1 producto' : `${p.cantidadItems} productos`}</span>
          </button>
        </li>
      {/each}
    </ul>
  </div>
</section>
