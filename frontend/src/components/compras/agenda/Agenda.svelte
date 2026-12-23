<script lang="ts">
  // Agenda de pagos (RF-43, RF-90, HU-14; T-PC6-03, propuesta 0067). Los pagos pendientes por cuándo vencen (vencidos, hoy,
  // próximos 7 días, más adelante), cada tramo con su total; al final, los pedidos enviados que faltan llegar. «Anotar
  // pago» (arriba) elige ahí el proveedor. «Pagado» y «Anular» piden confirmación. La situación de cada pago la da el
  // backend (día local AR). Solo Dueño.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import type { ClienteAgenda, PagoPendiente } from '../../../lib/agendaApi'
  import { accionErrorPago, fechaDiaMes, insigniaPago, textoOpcionPedido, tramosAgenda } from '../../../lib/agendaVista'
  import { formatearPantalla } from '../../../lib/dinero'
  import ComprasTabs from '../ComprasTabs.svelte'
  import { hrefGestion } from '../../../lib/gestion'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { pagosAvisos } from '../../../stores/pagosAvisos.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import SubVistas from '../../gestion/SubVistas.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'
  import ModalConfirmarPago from './ModalConfirmarPago.svelte'
  import MenuMas from '../../gestion/MenuMas.svelte'
  import ModalPagoNuevo from './ModalPagoNuevo.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    reposicionApi: ClienteReposicion
    proveedores: FichaProveedor[]
  }
  let { agendaApi, reposicionApi, proveedores }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)_5.625em_8.125em_9.375em_11.875em]'

  let pedidos = $state<ResumenPedido[]>([])
  let pagos = $state<PagoPendiente[]>([])
  let cargado = $state(false)
  let falloCarga = $state<string | null>(null)
  let aviso = $state<{ tono: 'exito' | 'aviso' | 'error'; texto: string } | null>(null)
  let anotando = $state(false)
  let confirmando = $state<{ variante: 'pagado' | 'anular'; pago: PagoPendiente } | null>(null)
  let errorConfirmar = $state<string | null>(null)
  let trabajando = $state(false)
  let consulta = 0

  const tramos = $derived(tramosAgenda(pagos))
  const activos = $derived(proveedores.filter((p) => p.activo))

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const [p, g] = await Promise.all([reposicionApi.pedidos({ estado: 'ENVIADO', limite: 500 }), agendaApi.pagos({ estado: 'PENDIENTE', limite: 500 })])
      if (mia !== consulta) return
      pedidos = p
      pagos = g
      falloCarga = null
      cargado = true
    } catch (e) {
      if (mia === consulta) falloCarga = mensajeError(e)
    }
  }

  async function recargarTodo(): Promise<void> {
    await cargar()
    void pagosAvisos.cargar()
  }

  function alAnotado(): void {
    anotando = false
    aviso = null
    void recargarTodo()
  }

  async function confirmar(): Promise<void> {
    if (confirmando === null || trabajando) return
    const { variante, pago } = confirmando
    trabajando = true
    errorConfirmar = null
    try {
      if (variante === 'pagado') await agendaApi.pagado(pago.id)
      else await agendaApi.anularPago(pago.id)
      confirmando = null
      aviso = { tono: 'exito', texto: variante === 'pagado' ? 'Pago marcado como pagado.' : 'Pago anulado.' }
      await recargarTodo()
    } catch (e) {
      if (e instanceof ErrorApi && accionErrorPago(e.codigo) === 'recargar') {
        // Ya lo cerró otro: aviso ámbar con el mensaje del backend y la agenda al día.
        confirmando = null
        aviso = { tono: 'aviso', texto: e.message }
        await recargarTodo()
      } else {
        errorConfirmar = mensajeError(e)
      }
    } finally {
      trabajando = false
    }
  }

  function abrirConfirmar(variante: 'pagado' | 'anular', pago: PagoPendiente): void {
    errorConfirmar = null
    confirmando = { variante, pago }
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <SubVistas items={[
      { id: 'pendientes' as const, texto: 'Por pagar', href: hrefGestion('compras', 'reposicion', 'agenda') },
      { id: 'cerrados' as const, texto: 'Pagos cerrados', href: hrefGestion('compras', 'reposicion', 'agenda', 'cerrados') },
    ]} activa="pendientes" etiqueta="Vistas de la agenda" testid="vistas-agenda" />
    <button type="button" class="boton-gestion-primario" data-testid="agenda-anotar" disabled={activos.length === 0} onclick={() => (anotando = true)}>+ Anotar pago</button>
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="agenda" />

{#if falloCarga}
  <AvisoGestion tono="error" texto={falloCarga} testid="agenda-no-carga">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current! font-bold text-inherit!" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{/if}

{#if aviso}
  <AvisoGestion tono={aviso.tono} texto={aviso.texto} onCerrar={() => (aviso = null)} testid="agenda-aviso" />
{/if}

{#if cargado || !falloCarga}
  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[{ texto: 'Proveedor' }, { texto: 'Concepto' }, { texto: 'Vence' }, { texto: 'Monto', alinear: 'derecha' }, { texto: 'Estado' }, { texto: '' }]}
    etiqueta="Agenda de pagos"
    testid="tabla-agenda"
    vacia={cargado && tramos.length === 0 && pedidos.length === 0}
  >
    {#each tramos as t (t.id)}
      <div class="flex min-h-[3em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 px-[1.125em] {t.id === 'vencidos' ? 'bg-error-fondo text-error-texto' : 'bg-suave'}" data-testid="agenda-tramo" data-tramo={t.id}>
        <span class="text-[1.125em] font-bold">{t.titulo}</span>
        <span class="text-[0.875em] tabular-nums {t.id === 'vencidos' ? '' : 'text-tinta-2'}">{t.pagos.length === 1 ? '1 pago' : `${t.pagos.length} pagos`}</span>
        <span class="flex-1"></span>
        <span class="text-[1.125em] font-extrabold tabular-nums">{formatearPantalla(t.totalCentavos)}</span>
      </div>
      {#each t.pagos as pg (pg.id)}
        {@const ins = insigniaPago(pg.situacion)}
        <FilaGestion columnas={COLUMNAS} testid="agenda-pago" etiqueta="Pago a {pg.proveedorNombre}: {pg.concepto}" datos={{ 'data-pago': String(pg.id) }}>
          <span role="cell" class="celda-gestion truncate font-bold">{pg.proveedorNombre}</span>
          <span role="cell" class="celda-gestion truncate text-tinta-2">{pg.concepto}</span>
          <span role="cell" class="celda-gestion tabular-nums">{fechaDiaMes(pg.vence)}</span>
          <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{formatearPantalla(pg.montoCentavos)}</span>
          <span role="cell" class="celda-gestion"><Insignia tono={ins.tono} texto={ins.texto} /></span>
          <span role="cell" class="flex items-center justify-end gap-[0.5em]">
            <button type="button" class="boton-fila" data-testid="agenda-pagado" aria-label="Marcar pagado: {pg.concepto}" onclick={() => abrirConfirmar('pagado', pg)}>Pagado</button>
            <MenuMas
              soloIcono
              texto="Más acciones: ver proveedor, anular"
              testid="agenda-mas-pago-{pg.id}"
              items={[
                { id: 'ficha', texto: 'Ver proveedor', href: hrefGestion('compras', 'proveedores', pg.proveedorId), testid: 'agenda-ver-ficha' },
                { id: 'anular', texto: 'Anular pago', peligro: true, onElegir: () => abrirConfirmar('anular', pg), testid: 'agenda-anular' },
              ]}
            />
          </span>
        </FilaGestion>
      {/each}
    {/each}
    {#if pedidos.length > 0}
      <div class="flex min-h-[3em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 bg-suave px-[1.125em]" data-testid="agenda-pedidos">
        <span class="text-[1.125em] font-bold">Pedidos por llegar</span>
        <span class="text-[0.875em] text-tinta-2 tabular-nums">{pedidos.length === 1 ? '1 pedido' : `${pedidos.length} pedidos`}</span>
      </div>
      {#each pedidos as p (p.id)}
        <FilaGestion columnas={COLUMNAS} testid="agenda-pedido" etiqueta="Pedido a {p.proveedorNombre}">
          <span role="cell" class="celda-gestion truncate font-bold">{p.proveedorNombre}</span>
          <span role="cell" class="celda-gestion truncate text-tinta-2">{textoOpcionPedido(p)}</span>
          <span role="cell" class="celda-gestion"></span>
          <span role="cell" class="celda-gestion"></span>
          <span role="cell" class="celda-gestion"><Insignia tono="exito" texto="✓ Enviado" /></span>
          <span role="cell" class="celda-gestion text-right">
            <button type="button" class="boton-fila" data-testid="agenda-ver-pedido" aria-label="Ver pedido a {p.proveedorNombre}" onclick={() => irA(hrefGestion('compras', 'reposicion', 'pedidos', p.id))}>Ver pedido</button>
          </span>
        </FilaGestion>
      {/each}
    {/if}
    {#snippet vacio()}
      <EstadoVacio icono="check" texto="No hay pagos pendientes ni pedidos por llegar." testid="agenda-vacia" />
    {/snippet}
  </TablaGestion>
{/if}

{#if anotando}
  <ModalPagoNuevo {agendaApi} proveedores={activos} alHecho={alAnotado} alCerrar={() => (anotando = false)} />
{/if}

{#if confirmando}
  <ModalConfirmarPago variante={confirmando.variante} pago={confirmando.pago} ocupado={trabajando} error={errorConfirmar} alConfirmar={() => void confirmar()} alCerrar={() => (confirmando = null)} />
{/if}
