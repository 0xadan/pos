<script lang="ts">
  // Historial de pagos cerrados (RF-43; T-PC6-03, dibujos PagosCerrados y PagosCerradosVacia). Chips «Todos»,
  // «Pagados» y «Anulados» y un proveedor. «Todos» son dos consultas unidas (el backend filtra un estado). La columna
  // «Usuario» es quien anotó el pago: el contrato no trae el nombre de quien lo cerró.
  import { onMount } from 'svelte'
  import type { ClienteAgenda, PagoPendiente } from '../../../lib/agendaApi'
  import { mezclarCerrados, TOPE_CERRADOS } from '../../../lib/agendaVista'
  import { formatearPantalla } from '../../../lib/dinero'
  import ComprasTabs from '../ComprasTabs.svelte'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import { fechaFila } from '../../../lib/reposicionVista'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import SubVistas from '../../gestion/SubVistas.svelte'
  import { hrefGestion } from '../../../lib/gestion'
  import Chips from '../../gestion/Chips.svelte'
  import Desplegable from '../../gestion/Desplegable.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    agendaApi: ClienteAgenda
    proveedores: FichaProveedor[]
  }
  let { agendaApi, proveedores }: Props = $props()

  type Chip = 'Todos' | 'Pagados' | 'Anulados'
  const OPCIONES: readonly { id: Chip; texto: string }[] = [
    { id: 'Todos', texto: 'Todos' },
    { id: 'Pagados', texto: 'Pagados' },
    { id: 'Anulados', texto: 'Anulados' },
  ]
  const COLUMNAS = 'grid-cols-[7.5em_minmax(0,1fr)_minmax(0,1.1fr)_7.5em_7.5em_6.875em]'

  let chip = $state<Chip>('Todos')
  let proveedorId = $state('')
  let pagos = $state<PagoPendiente[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0

  const filtrado = $derived(chip !== 'Todos' || proveedorId !== '')

  async function cargar(): Promise<void> {
    const mia = ++consulta
    const proveedor = proveedorId === '' ? null : Number(proveedorId)
    try {
      const pedir = (estado: 'PAGADO' | 'ANULADO') => agendaApi.pagos({ estado, proveedorId: proveedor, limite: TOPE_CERRADOS })
      const r = chip === 'Pagados' ? await pedir('PAGADO') : chip === 'Anulados' ? await pedir('ANULADO') : mezclarCerrados(...(await Promise.all([pedir('PAGADO'), pedir('ANULADO')])))
      if (mia !== consulta) return
      pagos = r
      error = null
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function cerrado(p: PagoPendiente): string {
    return p.cerradoEn === null ? '' : fechaFila({ enviadoEn: p.cerradoEn, createdAt: p.createdAt })
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <SubVistas items={[
      { id: 'pendientes' as const, texto: 'Por pagar', href: hrefGestion('compras', 'reposicion', 'agenda') },
      { id: 'cerrados' as const, texto: 'Pagos cerrados', href: hrefGestion('compras', 'reposicion', 'agenda', 'cerrados') },
    ]} activa="cerrados" etiqueta="Vistas de la agenda" testid="vistas-agenda" />
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="agenda" />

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
      testid="cerrados-estado"
    />
  </div>
  <span class="flex-1"></span>
  <div class="flex w-[18.75em] shrink-0 flex-col gap-[0.375em]">
    <label class="etiqueta-campo m-0" for="cerrados-proveedor">Proveedor</label>
    <Desplegable id="cerrados-proveedor" bind:valor={proveedorId} testid="cerrados-proveedor" onchange={() => void cargar()}>
      <option value="">Todos</option>
      {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
    </Desplegable>
  </div>
</div>

{#if error}
  <AvisoGestion tono="error" texto={error} testid="cerrados-error">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current! font-bold text-inherit!" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{/if}

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Cerrado' }, { texto: 'Proveedor' }, { texto: 'Concepto' }, { texto: 'Monto', alinear: 'derecha' }, { texto: 'Estado' }, { texto: 'Usuario' }]}
  etiqueta="Pagos cerrados"
  testid="tabla-pagos-cerrados"
  vacia={!cargando && !error && pagos.length === 0}
>
  {#each pagos as p (p.id)}
    <FilaGestion columnas={COLUMNAS} testid="cerrado-fila" etiqueta="Pago a {p.proveedorNombre}: {p.concepto}">
      <span role="cell" class="celda-gestion tabular-nums">{cerrado(p)}</span>
      <span role="cell" class="celda-gestion truncate text-[1.0625em] font-bold">{p.proveedorNombre}</span>
      <span role="cell" class="celda-gestion truncate">{p.concepto}</span>
      <span role="cell" class="celda-gestion text-right text-[1.125em] font-extrabold tabular-nums">{formatearPantalla(p.montoCentavos)}</span>
      <span role="cell" class="celda-gestion">
        {#if p.estado === 'PAGADO'}<Insignia tono="exito" texto="✓ Pagado" />{:else}<Insignia tono="neutra" texto="Anulado" />{/if}
      </span>
      <span role="cell" class="celda-gestion truncate">{p.usuarioNombre}</span>
    </FilaGestion>
  {/each}
  {#snippet vacio()}
    <EstadoVacio texto={filtrado ? 'No hay pagos cerrados con ese filtro.' : 'Todavía no hay pagos cerrados.'} testid="cerrados-vacio" />
  {/snippet}
</TablaGestion>
