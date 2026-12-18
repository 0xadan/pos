<script lang="ts">
  // Historial de pedidos a proveedor (RF-90; T-PC6-02, dibujos Pedidos y PedidosVacia). Chips por estado, proveedor y
  // hasta 500 pedidos sin paginar. «Ver» abre el enviado; «Editar», el borrador.
  import { onMount } from 'svelte'
  import { hrefGestion } from '../../../lib/gestion'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { estadoDeChip, fechaFila, type ChipPedidos } from '../../../lib/reposicionVista'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import Chips from '../../gestion/Chips.svelte'
  import Desplegable from '../../gestion/Desplegable.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    reposicionApi: ClienteReposicion
    proveedores: FichaProveedor[]
  }
  let { reposicionApi, proveedores }: Props = $props()

  const OPCIONES: readonly { id: ChipPedidos; texto: string }[] = [
    { id: 'Todos', texto: 'Todos' },
    { id: 'Borradores', texto: 'Borradores' },
    { id: 'Enviados', texto: 'Enviados' },
    { id: 'Recibidos', texto: 'Recibidos' },
    { id: 'Anulados', texto: 'Anulados' },
  ]
  const COLUMNAS = 'grid-cols-[7.5em_minmax(0,1fr)_6.25em_8em_9em_5em]'

  let chip = $state<ChipPedidos>('Todos')
  let proveedorId = $state('')
  let pedidos = $state<ResumenPedido[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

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

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Pedidos" miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Reposición', href: hrefGestion('compras', 'reposicion') }]}>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion')}>Volver a Reposición</a>
  {/snippet}
</CabeceraGestion>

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
  vacia={!cargando && pedidos.length === 0}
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
      <span role="cell" class="celda-gestion text-right">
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
    <EstadoVacio texto="Todavía no hay pedidos." testid="pedidos-vacio" />
  {/snippet}
</TablaGestion>
