<script lang="ts">
  // Historial de pedidos a proveedor (RF-90; T-PC6-02, dibujos Pedidos y PedidosVacia). Chips por estado, proveedor y
  // hasta 500 pedidos sin paginar. «Ver» abre el enviado; «Editar», el borrador.
  import { onMount } from 'svelte'
  import ComprasTabs from '../ComprasTabs.svelte'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import { llegoPedido } from '../llegoPedido'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { estadoDeChip, fechaFila, type ChipPedidos } from '../../../lib/reposicionVista'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import SubVistas from '../../gestion/SubVistas.svelte'
  import Chips from '../../gestion/Chips.svelte'
  import Desplegable from '../../gestion/Desplegable.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: Pick<ClienteProductos, 'ver'>
    proveedores: FichaProveedor[]
  }
  let { reposicionApi, productosApi, proveedores }: Props = $props()

  const OPCIONES: readonly { id: ChipPedidos; texto: string }[] = [
    { id: 'Todos', texto: 'Todos' },
    { id: 'Borradores', texto: 'Borradores' },
    { id: 'Enviados', texto: 'Enviados' },
    { id: 'Recibidos', texto: 'Recibidos' },
    { id: 'Anulados', texto: 'Anulados' },
  ]
  const COLUMNAS = 'grid-cols-[7.5em_minmax(0,1fr)_6.25em_8em_9em_11em]'

  let chip = $state<ChipPedidos>('Todos')
  let proveedorId = $state('')
  let pedidos = $state<ResumenPedido[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  const filtrado = $derived(chip !== 'Todos' || proveedorId !== '')

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await reposicionApi.pedidos({ estado: estadoDeChip(chip), proveedorId: proveedorId === '' ? null : Number(proveedorId), limite: 500 })
      if (mia !== consulta) return
      pedidos = r
      error = null
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function abrir(id: number): void {
    irA(hrefGestion('compras', 'reposicion', 'pedidos', id))
  }

  let abriendo = $state(false)
  async function llego(id: number): Promise<void> {
    if (abriendo) return
    abriendo = true
    try {
      await llegoPedido(await reposicionApi.pedido(id), productosApi)
    } catch (e) {
      error = mensajeError(e)
    } finally {
      abriendo = false
    }
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <SubVistas items={[
      { id: 'sugerido' as const, texto: 'Para reponer', href: hrefGestion('compras', 'reposicion') },
      { id: 'pedidos' as const, texto: 'Pedidos', href: hrefGestion('compras', 'reposicion', 'pedidos') },
    ]} activa="pedidos" etiqueta="Vistas de reposición" testid="vistas-reposicion" />
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="reposicion" />

<div class="flex shrink-0 items-end gap-[1em]">
  <div class="flex min-h-[3.25em] items-center">
    <Chips
      opciones={OPCIONES}
      elegido={chip}
      onElegir={(id) => {
        chip = id
        void cargar()
      }}
      etiqueta="Estado"
      testid="pedidos-estado"
    />
  </div>
  <span class="flex-1"></span>
  <div class="flex w-[18.75em] shrink-0 flex-col gap-[0.375em]">
    <label class="etiqueta-campo m-0" for="pedidos-proveedor">Proveedor</label>
    <Desplegable id="pedidos-proveedor" bind:valor={proveedorId} testid="pedidos-proveedor" onchange={() => void cargar()}>
      <option value="">Todos</option>
      {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
    </Desplegable>
  </div>
</div>

{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Proveedor' }, { texto: 'Productos', alinear: 'derecha' }, { texto: 'Usuario' }, { texto: 'Estado' }, { texto: '' }]}
  etiqueta="Pedidos"
  testid="tabla-pedidos"
  vacia={!cargando && !error && pedidos.length === 0}
>
  {#each pedidos as p (p.id)}
    <FilaGestion columnas={COLUMNAS} testid="pedido-fila" etiqueta="Pedido a {p.proveedorNombre}" onElegir={() => abrir(p.id)}>
      <span role="cell" class="celda-gestion tabular-nums">{fechaFila(p)}</span>
      <span role="cell" class="celda-gestion truncate font-bold">{p.proveedorNombre}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{p.cantidadItems}</span>
      <span role="cell" class="celda-gestion truncate">{p.usuarioNombre}</span>
      <span role="cell" class="celda-gestion">
        {#if p.estado === 'ENVIADO'}<Insignia tono="exito" texto="✓ Enviado" />{:else if p.estado === 'BORRADOR'}<Insignia tono="neutra" texto="Borrador" />{:else}{#if p.estado === 'RECIBIDO'}<Insignia tono="exito" texto="✓ Recibido" />{:else}<Insignia tono="neutra" texto="Anulado" />{/if}{/if}
      </span>
      <span role="cell" class="flex items-center justify-end gap-[0.5em]">
        {#if p.estado === 'ENVIADO'}
          <button
            type="button"
            class="boton-fila"
            data-testid="pedido-llego"
            disabled={abriendo}
            aria-label="Llegó el pedido de {p.proveedorNombre}: cargar la compra"
            onclick={(ev) => {
              ev.stopPropagation()
              void llego(p.id)
            }}>Llegó</button
          >
        {/if}
        <button
          type="button"
          class="boton-fila"
          aria-label="{p.estado === 'BORRADOR' ? 'Editar' : 'Ver'} pedido a {p.proveedorNombre}"
          onclick={(ev) => {
            ev.stopPropagation()
            abrir(p.id)
          }}>{p.estado === 'BORRADOR' ? 'Editar' : 'Ver'}</button
        >
      </span>
    </FilaGestion>
  {/each}
  {#snippet vacio()}
    <EstadoVacio texto={filtrado ? 'No hay pedidos con ese filtro.' : 'Todavía no hay pedidos.'} testid="pedidos-vacio" />
  {/snippet}
</TablaGestion>
