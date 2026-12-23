<script lang="ts">
  // Historial de pagos cerrados (RF-43; «Ver todos los pagos» de Q-Pagos). Filtro «Todos», «Pagados» y «Anulados» y un
  // proveedor. «Todos» son dos consultas unidas (el backend filtra un estado). La columna «Usuario» es quien anotó el
  // pago: el contrato no trae el nombre de quien lo cerró. Un pagado se puede deshacer (propuesta 0078).
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import type { ClienteAgenda, PagoPendiente } from '../../../lib/agendaApi'
  import { accionErrorPago, mezclarCerrados, TOPE_CERRADOS } from '../../../lib/agendaVista'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Estado from '../../base/Estado.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import FilaBotones from '../../base/FilaBotones.svelte'
  import ListaElegir from '../../base/ListaElegir.svelte'
  import Panel from '../../base/Panel.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'
  import { pagosAvisos } from '../../../stores/pagosAvisos.svelte'
  import ComprasTabs from '../ComprasTabs.svelte'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import { fechaFila } from '../../../lib/reposicionVista'
  import ModalConfirmarPago from './ModalConfirmarPago.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    agendaApi: ClienteAgenda
    proveedores: FichaProveedor[]
  }
  let { agendaApi, proveedores }: Props = $props()

  type Chip = 'Todos' | 'Pagados' | 'Anulados'
  const OPCIONES: readonly { id: Chip; nombre: string }[] = [
    { id: 'Todos', nombre: 'Todos' },
    { id: 'Pagados', nombre: 'Pagados' },
    { id: 'Anulados', nombre: 'Anulados' },
  ]
  const COLUMNAS: ColumnaTabla[] = [
    { id: 'cerrado', titulo: 'Cerrado', ancho: 100 },
    { id: 'proveedor', titulo: 'Proveedor' },
    { id: 'concepto', titulo: 'Concepto' },
    { id: 'monto', titulo: 'Importe', ancho: 100, derecha: true },
    { id: 'estado', titulo: 'Estado', ancho: 90 },
    { id: 'usuario', titulo: 'Usuario', ancho: 90 },
    { id: 'accion', titulo: 'Acciones', ancho: 90, tituloOculto: true, derecha: true },
  ]

  let chip = $state<Chip>('Todos')
  let proveedorId = $state('')
  let pagos = $state<PagoPendiente[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let consulta = 0
  let aviso = $state<{ tono: 'listo' | 'atencion'; texto: string } | null>(null)
  let confirmando = $state<PagoPendiente | null>(null)
  let errorConfirmar = $state<string | null>(null)
  let trabajando = $state(false)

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

  async function deshacer(): Promise<void> {
    if (confirmando === null || trabajando) return
    trabajando = true
    errorConfirmar = null
    try {
      await agendaApi.reabrir(confirmando.id)
      confirmando = null
      aviso = { tono: 'listo', texto: 'El pago volvió a la lista de pendientes.' }
      await cargar()
      void pagosAvisos.cargar()
    } catch (e) {
      if (e instanceof ErrorApi && accionErrorPago(e.codigo) === 'recargar') {
        confirmando = null
        aviso = { tono: 'atencion', texto: e.message }
        await cargar()
      } else errorConfirmar = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  onMount(() => void cargar())
</script>

<div class="flex min-h-0 flex-1 flex-col gap-3 text-texto">
  <ComprasTabs activa="agenda">
    {#snippet acciones()}
      <Boton tamano="encabezado" href={hrefGestion('compras', 'reposicion', 'agenda')} data-testid="vistas-agenda-pendientes">Volver a Pagos</Boton>
    {/snippet}
  </ComprasTabs>

  {#if error}
    <Aviso tipo="error" titulo={error} rol="alert" testid="cerrados-error" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
  {/if}
  {#if aviso}<Aviso tipo={aviso.tono} titulo={aviso.texto} testid="agenda-aviso" onCerrar={() => (aviso = null)} />{/if}

  <Panel titulo="Pagos cerrados" class="min-h-0 flex-1" claseCuerpo="flex min-h-0 flex-col gap-2.5 p-3" testid="tabla-pagos-cerrados">
    {#snippet acciones()}
      <FilaBotones
        opciones={OPCIONES}
        elegido={chip}
        onElegir={(id) => {
          chip = id
          void cargar()
        }}
        etiqueta="Estado"
        variante="pildoras"
        testid="cerrados-estado"
      />
      <ListaElegir class="w-56" etiqueta="Proveedor" bind:value={proveedorId} data-testid="cerrados-proveedor" onchange={() => void cargar()}>
        <option value="">Todos los proveedores</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </ListaElegir>
    {/snippet}
    <Tabla columnas={COLUMNAS} filas={pagos} clave={(p) => p.id} etiqueta="Pagos cerrados" testidFila={() => 'cerrado-fila'} class="max-h-full">
      {#snippet celda(p, c)}
        {#if c.id === 'cerrado'}{cerrado(p)}
        {:else if c.id === 'proveedor'}<b>{p.proveedorNombre}</b>
        {:else if c.id === 'concepto'}{p.concepto}
        {:else if c.id === 'monto'}<b>{formatearPantalla(p.montoCentavos)}</b>
        {:else if c.id === 'estado'}
          {#if p.estado === 'PAGADO'}<Estado tono="listo" texto="Pagado" />{:else}<Estado tono="apagado" texto="Anulado" />{/if}
        {:else if c.id === 'usuario'}{p.usuarioNombre}
        {:else if p.estado === 'PAGADO'}
          <Boton tamano="renglon" data-testid="cerrado-deshacer" aria-label="Deshacer el pago de {p.concepto}" onclick={() => { errorConfirmar = null; confirmando = p }}>Deshacer</Boton>
        {/if}
      {/snippet}
      {#snippet vacio()}
        {#if !cargando && !error}<EstadoVacio titulo={filtrado ? 'No hay pagos cerrados con ese filtro.' : 'Todavía no hay pagos cerrados.'} testid="cerrados-vacio" />{/if}
      {/snippet}
    </Tabla>
  </Panel>
</div>

{#if confirmando}
  <ModalConfirmarPago variante="deshacer" pago={confirmando} ocupado={trabajando} error={errorConfirmar} alConfirmar={() => void deshacer()} alCerrar={() => (confirmando = null)} />
{/if}
