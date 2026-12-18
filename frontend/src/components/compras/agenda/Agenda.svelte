<script lang="ts">
  // Agenda de proveedores (RF-43, RF-90, HU-14; T-PC6-03, dibujos Agenda, AgendaVacia, AgendaNoCarga,
  // AgendaSinConexion y AgendaPagoCerrado). Por proveedor: teléfono y días de visita, los pedidos enviados abiertos y los
  // pagos pendientes. «Anotar pago» abre el modal; «Pagado» y «Anular» piden confirmación; «Armar pedido» abre el
  // borrador del proveedor, lo crea con lo sugerido o, sin sugeridos, abre un borrador vacío. La situación de cada
  // pago la da el backend (día local AR). Solo Dueño.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import type { ClienteAgenda, PagoPendiente } from '../../../lib/agendaApi'
  import { accionErrorPago, armarAgenda, fechaDiaMes, insigniaPago, lineaProveedor, textoOpcionPedido, type GrupoAgenda } from '../../../lib/agendaVista'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { borradorPorProveedor, cuerpoDesdeGrupo } from '../../../lib/reposicionVista'
  import { pagosAvisos } from '../../../stores/pagosAvisos.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'
  import ModalConfirmarPago from './ModalConfirmarPago.svelte'
  import ModalPagoNuevo from './ModalPagoNuevo.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    reposicionApi: ClienteReposicion
    proveedores: FichaProveedor[]
  }
  let { agendaApi, reposicionApi, proveedores }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5.625em_8.125em_9.375em_11.875em]'

  let pedidos = $state<ResumenPedido[]>([])
  let pagos = $state<PagoPendiente[]>([])
  let cargado = $state(false)
  let falloCarga = $state<string | null>(null)
  let aviso = $state<{ tono: 'aviso' | 'error'; texto: string } | null>(null)
  let anotarPara = $state<FichaProveedor | null>(null)
  let confirmando = $state<{ variante: 'pagado' | 'anular'; pago: PagoPendiente } | null>(null)
  let errorConfirmar = $state<string | null>(null)
  let trabajando = $state(false)
  let armando = $state(false)
  let consulta = 0

  const grupos = $derived<GrupoAgenda[]>(armarAgenda(proveedores, pedidos, pagos))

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
    anotarPara = null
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
      aviso = null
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

  async function armar(g: GrupoAgenda): Promise<void> {
    if (armando) return
    armando = true
    aviso = null
    const id = g.proveedor.id
    try {
      const borradores = await reposicionApi.pedidos({ estado: 'BORRADOR', proveedorId: id, limite: 500 })
      const existente = borradorPorProveedor(borradores, id)
      if (existente !== null) {
        irA(hrefGestion('compras', 'reposicion', 'pedidos', existente.id))
        return
      }
      const repo = await reposicionApi.reposicion({ dias: 7, proveedorId: id })
      const grupo = repo.grupos.find((x) => x.proveedorId === id)
      if (grupo !== undefined && grupo.items.length > 0) {
        const creado = await reposicionApi.crear(cuerpoDesdeGrupo(grupo))
        irA(hrefGestion('compras', 'reposicion', 'pedidos', creado.id))
      } else {
        irA(hrefGestion('compras', 'reposicion', 'pedidos', 'nuevo', id))
      }
    } catch (e) {
      aviso = { tono: 'error', texto: mensajeError(e) }
    } finally {
      armando = false
    }
  }

  onMount(() => void cargar())
</script>

<CabeceraGestion titulo="Agenda de proveedores" miga={[{ texto: 'Compras', href: hrefGestion('compras') }, { texto: 'Reposición', href: hrefGestion('compras', 'reposicion') }]}>
  {#snippet acciones()}
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion')}>Volver a Reposición</a>
    <a class="boton-gestion" href={hrefGestion('compras', 'reposicion', 'agenda', 'cerrados')}>Pagos cerrados</a>
  {/snippet}
</CabeceraGestion>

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
    encabezados={[{ texto: 'Pedidos y pagos' }, { texto: 'Vence' }, { texto: 'Monto', alinear: 'derecha' }, { texto: 'Estado' }, { texto: '' }]}
    etiqueta="Agenda de proveedores"
    testid="tabla-agenda"
    vacia={cargado && grupos.length === 0}
  >
    {#each grupos as g (g.proveedor.id)}
      {@const linea = lineaProveedor(g.proveedor)}
      <div class="flex min-h-[3.5em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 bg-suave px-[1.125em]" data-testid="agenda-grupo" data-proveedor={g.proveedor.nombre}>
        <span class="truncate text-[1.125em] font-bold">{g.proveedor.nombre}</span>
        {#if linea.sinTelefono}<Insignia tono="neutra" texto="Sin teléfono" />{/if}
        {#if linea.texto !== ''}<span class="truncate text-[0.875em] text-tinta-2">{linea.texto}</span>{/if}
        <span class="flex-1"></span>
        <button type="button" class="boton-fila" data-testid="agenda-anotar" aria-label="Anotar pago de {g.proveedor.nombre}" disabled={!g.proveedor.activo} onclick={() => (anotarPara = g.proveedor)}>Anotar pago</button>
        <button type="button" class="boton-fila" data-testid="agenda-armar" aria-label="Armar pedido de {g.proveedor.nombre}" disabled={armando || !g.proveedor.activo} onclick={() => void armar(g)}>Armar pedido</button>
      </div>
      {#each g.pedidos as p (p.id)}
        <FilaGestion columnas={COLUMNAS} testid="agenda-pedido" etiqueta="Pedido a {g.proveedor.nombre}">
          <span role="cell" class="celda-gestion truncate">{textoOpcionPedido(p)}</span>
          <span role="cell" class="celda-gestion"></span>
          <span role="cell" class="celda-gestion"></span>
          <span role="cell" class="celda-gestion"><Insignia tono="exito" texto="✓ Enviado" /></span>
          <span role="cell" class="celda-gestion text-right">
            <button type="button" class="boton-fila" data-testid="agenda-ver-pedido" aria-label="Ver pedido a {g.proveedor.nombre}" onclick={() => irA(hrefGestion('compras', 'reposicion', 'pedidos', p.id))}>Ver pedido</button>
          </span>
        </FilaGestion>
      {/each}
      {#each g.pagos as pg (pg.id)}
        {@const ins = insigniaPago(pg.situacion)}
        <FilaGestion columnas={COLUMNAS} testid="agenda-pago" etiqueta="Pago a {g.proveedor.nombre}: {pg.concepto}" datos={{ 'data-pago': String(pg.id) }}>
          <span role="cell" class="celda-gestion truncate">{pg.concepto}</span>
          <span role="cell" class="celda-gestion tabular-nums">{fechaDiaMes(pg.vence)}</span>
          <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{formatearPantalla(pg.montoCentavos)}</span>
          <span role="cell" class="celda-gestion"><Insignia tono={ins.tono} texto={ins.texto} /></span>
          <span role="cell" class="celda-gestion flex justify-end gap-[0.5em]">
            <button type="button" class="boton-fila" data-testid="agenda-pagado" aria-label="Marcar pagado: {pg.concepto}" onclick={() => abrirConfirmar('pagado', pg)}>Pagado</button>
            <button type="button" class="boton-fila-peligro" data-testid="agenda-anular" aria-label="Anular pago: {pg.concepto}" onclick={() => abrirConfirmar('anular', pg)}>Anular</button>
          </span>
        </FilaGestion>
      {/each}
      {#if g.pedidos.length === 0 && g.pagos.length === 0}
        <div class="flex min-h-[3.5em] shrink-0 items-center border-b border-superficie-2 px-[1.125em] text-tinta-2" data-testid="agenda-grupo-vacio">Sin pedidos ni pagos.</div>
      {/if}
    {/each}
    {#snippet vacio()}
      <EstadoVacio texto="Todavía no hay proveedores." testid="agenda-vacia" />
    {/snippet}
  </TablaGestion>
{/if}

{#if anotarPara}
  <ModalPagoNuevo {agendaApi} proveedor={anotarPara} alHecho={alAnotado} alCerrar={() => (anotarPara = null)} />
{/if}

{#if confirmando}
  <ModalConfirmarPago variante={confirmando.variante} pago={confirmando.pago} ocupado={trabajando} error={errorConfirmar} alConfirmar={() => void confirmar()} alCerrar={() => (confirmando = null)} />
{/if}
