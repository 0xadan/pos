<script lang="ts">
  // Agenda de pagos (lámina Q-Pagos; RF-43, RF-90, HU-14, propuestas 0067, 0077 y 0078). Los pendientes por cuándo vencen
  // (vencidos, hoy, próximos 7 días, más adelante), cada tramo con su total; a la derecha, los pedidos enviados que
  // faltan llegar y los últimos pagados, con «Deshacer». «Marcar pagado» y «Anular» van en el renglón elegido y piden
  // confirmación. La situación de cada pago la da el backend (día local AR). Solo Dueño.
  import { onMount } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import type { ClienteAgenda, PagoPendiente } from '../../../lib/agendaApi'
  import { accionErrorPago, diaMesDeInstante, fechaDiaMes, mezclarCerrados, textoSiguiente, tramosAgenda, type TramoAgenda } from '../../../lib/agendaVista'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, ResumenPedido } from '../../../lib/reposicionApi'
  import { pagosAvisos } from '../../../stores/pagosAvisos.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import ErrorCarga from '../../base/ErrorCarga.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import Cargando from '../../base/Cargando.svelte'
  import Icono from '../../base/Icono.svelte'
  import Menu from '../../base/Menu.svelte'
  import Panel from '../../base/Panel.svelte'
  import type { NombreIcono } from '../../base/iconos'
  import ComprasTabs from '../ComprasTabs.svelte'
  import ModalConfirmarPago from './ModalConfirmarPago.svelte'
  import ModalPagoNuevo from './ModalPagoNuevo.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    reposicionApi: ClienteReposicion
    proveedores: FichaProveedor[]
  }
  let { agendaApi, reposicionApi, proveedores }: Props = $props()

  const ULTIMOS = 4
  const TRAMOS: Record<TramoAgenda['id'], { icono: NombreIcono; color: string }> = {
    vencidos: { icono: 'atencion', color: 'text-error' },
    hoy: { icono: 'atencion', color: 'text-atencion' },
    semana: { icono: 'info', color: 'text-azul' },
    despues: { icono: 'reloj', color: 'text-apagado' },
  }

  let pedidos = $state<ResumenPedido[]>([])
  let pagos = $state<PagoPendiente[]>([])
  let pagados = $state<PagoPendiente[]>([])
  let cargado = $state(false)
  let leyendo = $state(false)
  let falloCarga = $state<string | null>(null)
  let aviso = $state<{ tono: 'listo' | 'atencion' | 'error'; texto: string } | null>(null)
  let anotando = $state(false)
  let confirmando = $state<{ variante: 'pagado' | 'anular' | 'deshacer'; pago: PagoPendiente } | null>(null)
  let errorConfirmar = $state<string | null>(null)
  let trabajando = $state(false)
  let elegidoId = $state<number | null>(null)
  let pagadoElegidoId = $state<number | null>(null)
  let consulta = 0

  const tramos = $derived(tramosAgenda(pagos))
  const activos = $derived(proveedores.filter((p) => p.activo))
  const total = $derived(pagos.reduce((s, p) => s + p.montoCentavos, 0))
  const elegido = $derived(pagos.some((p) => p.id === elegidoId) ? elegidoId : (tramos[0]?.pagos[0]?.id ?? null))
  const pagadoElegido = $derived(pagados.some((p) => p.id === pagadoElegidoId) ? pagadoElegidoId : (pagados[0]?.id ?? null))

  async function cargar(): Promise<void> {
    const mia = ++consulta
    leyendo = true
    try {
      const [p, g, c] = await Promise.all([
        reposicionApi.pedidos({ estado: 'ENVIADO', limite: 500 }),
        agendaApi.pagos({ estado: 'PENDIENTE', limite: 500 }),
        agendaApi.pagos({ estado: 'PAGADO', limite: 500 }),
      ])
      if (mia !== consulta) return
      pedidos = p
      pagos = g
      pagados = mezclarCerrados(c, [], ULTIMOS)
      falloCarga = null
      cargado = true
    } catch (e) {
      if (mia === consulta) falloCarga = mensajeError(e)
    } finally {
      if (mia === consulta) leyendo = false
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
      let texto: string
      if (variante === 'pagado') {
        const r = await agendaApi.pagado(pago.id)
        texto = r.siguiente ? `Pago marcado como pagado. ${textoSiguiente(r.siguiente.vence)}` : 'Pago marcado como pagado.'
      } else if (variante === 'deshacer') {
        const r = await agendaApi.reabrir(pago.id)
        elegidoId = r.id
        texto = 'El pago volvió a la lista de pendientes.'
      } else {
        await agendaApi.anularPago(pago.id)
        texto = 'Pago anulado.'
      }
      confirmando = null
      aviso = { tono: 'listo', texto }
      await recargarTodo()
    } catch (e) {
      if (e instanceof ErrorApi && accionErrorPago(e.codigo) === 'recargar') {
        // Ya lo cerró o reabrió otro: aviso ámbar con el mensaje del backend y la agenda al día.
        confirmando = null
        aviso = { tono: 'atencion', texto: e.message }
        await recargarTodo()
      } else {
        errorConfirmar = mensajeError(e)
      }
    } finally {
      trabajando = false
    }
  }

  /** «Compra A 0002-…» a partir del concepto que arma el backend; el entero queda al pasar el mouse. */
  function deDondeViene(p: PagoPendiente): string {
    if (p.compraId === null) return `Pago anotado a mano · ${p.concepto}`
    const n = / · factura (.+)$/.exec(p.concepto)
    return n === null ? p.concepto : `Compra ${n[1]}`
  }

  function abrirConfirmar(variante: 'pagado' | 'anular' | 'deshacer', pago: PagoPendiente): void {
    errorConfirmar = null
    confirmando = { variante, pago }
  }

  function alTeclearFila(ev: KeyboardEvent & { currentTarget: EventTarget }, elegir: () => void): void {
    if (ev.target === ev.currentTarget && (ev.key === 'Enter' || ev.key === ' ')) {
      ev.preventDefault()
      elegir()
    }
  }

  onMount(() => void cargar())
</script>

<div class="flex min-h-0 flex-1 flex-col gap-3 text-texto" data-testid="agenda">
  <ComprasTabs activa="agenda">
    {#snippet acciones()}
      <Boton variante="principal" tamano="encabezado" icono="mas" data-testid="agenda-anotar" disabled={activos.length === 0} onclick={() => (anotando = true)}>Anotar un pago</Boton>
    {/snippet}
  </ComprasTabs>

  {#if aviso}
    <Aviso tipo={aviso.tono} titulo={aviso.texto} testid="agenda-aviso" onCerrar={() => (aviso = null)} />
  {/if}

  {#if falloCarga}
    <ErrorCarga mensaje="No se pudieron leer los pagos." texto={falloCarga} testid="agenda-no-carga" ocupado={leyendo} onReintentar={() => void recargarTodo()} />
  {:else}
  <div class="flex min-h-0 flex-1 flex-col gap-3 xl:flex-row">
    <Panel titulo="Lo que hay que pagar" class="min-h-64 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3" testid="tabla-agenda">
      {#snippet acciones()}
        {#if cargado}<span class="shrink-0 text-detalle text-tinta-suave" data-testid="agenda-total">En total {formatearPantalla(total)}</span>{/if}
      {/snippet}
      {#if !cargado}
        <Cargando class="p-4 text-center text-control" />
      {:else if tramos.length === 0}
        <EstadoVacio titulo="No hay pagos pendientes." testid="agenda-vacia" />
      {/if}
      {#each tramos as t (t.id)}
        <div class="shrink-0 rounded-control border border-linea" role="table" aria-label={t.titulo}>
          <div class="flex h-7.5 items-center gap-1 rounded-t-control border-b border-linea-renglon bg-azul-muy-claro px-3 text-detalle font-semibold {TRAMOS[t.id].color}" data-testid="agenda-tramo" data-tramo={t.id}>
            <Icono nombre={TRAMOS[t.id].icono} tamano={13} />{t.titulo} · {formatearPantalla(t.totalCentavos)}
          </div>
          {#each t.pagos as pg (pg.id)}
            {@const si = pg.id === elegido}
            <div
              role="row"
              tabindex="0"
              class="flex h-10 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 hover:bg-azul-muy-claro"
              data-testid="agenda-pago"
              data-pago={pg.id}
              aria-label="Pago a {pg.proveedorNombre}: {pg.concepto}"
              aria-selected={si}
              onclick={() => (elegidoId = pg.id)}
              onfocus={() => (elegidoId = pg.id)}
              onkeydown={(ev) => alTeclearFila(ev, () => (elegidoId = pg.id))}
            >
              <span role="cell" class="w-22.5 shrink-0">{pg.situacion === 'VENCE_HOY' ? 'Hoy' : pg.situacion === 'VENCE_MANANA' ? 'Mañana' : fechaDiaMes(pg.vence)}</span>
              <b role="cell" class="min-w-0 flex-1 truncate">{pg.proveedorNombre}</b>
              <span role="cell" class="w-55 min-w-0 truncate 2xl:w-70 text-detalle text-tinta-suave max-lg:hidden" title={pg.concepto}>{deDondeViene(pg)}{pg.repite ? ' · todos los meses' : ''}</span>
              <b role="cell" class="w-25 shrink-0 text-right">{formatearPantalla(pg.montoCentavos)}</b>
              <span role="cell" class="flex w-40 shrink-0 items-center justify-end gap-1.5">
                <Boton tamano="chico" data-testid="agenda-pagado" aria-label="Marcar pagado: {pg.concepto}" onclick={() => abrirConfirmar('pagado', pg)}>Marcar pagado</Boton>
                <Menu
                  texto="Más acciones: ver proveedor, anular"
                  soloIcono
                  icono="puntos"
                  tamano="chico"
                  alinear="derecha"
                  testid="agenda-mas-pago-{pg.id}"
                  items={[
                    { id: 'ficha', texto: 'Ver proveedor', href: hrefGestion('compras', 'proveedores', pg.proveedorId), testid: 'agenda-ver-ficha' },
                    { id: 'anular', texto: 'Anular pago', peligro: true, onElegir: () => abrirConfirmar('anular', pg), testid: 'agenda-anular' },
                  ]}
                />
              </span>
            </div>
          {/each}
        </div>
      {/each}
      {#if tramos.length > 0}
        <p class="m-0 text-detalle text-tinta-suave">«Marcar pagado» no mueve la caja: si la plata sale del cajón, usá «Pago a proveedor».</p>
      {/if}
    </Panel>

    <div class="flex shrink-0 flex-col gap-3 overflow-y-auto max-xl:max-h-80 xl:w-105">
      <Panel titulo="Pedidos por llegar" class="shrink-0" testid="agenda-pedidos">
        {#if !cargado}
          <Cargando class="text-detalle" />
        {:else if pedidos.length === 0}
          <p class="m-0 text-detalle text-tinta-suave">No hay pedidos enviados sin recibir.</p>
        {:else}
          <table class="w-full table-fixed border-collapse overflow-hidden rounded-control border border-linea" aria-label="Pedidos por llegar">
            <thead class="sobre-azul bg-azul text-minimo text-white">
              <tr class="h-7"><th class="w-20 pl-3 text-left">Llega</th><th class="px-1.25 text-left">Proveedor</th><th class="w-24 pr-3 text-right">Estimado</th></tr>
            </thead>
            <tbody>
              {#each pedidos as p (p.id)}
                <tr class="h-9 cursor-pointer border-b border-linea-renglon hover:bg-azul-muy-claro" data-testid="agenda-pedido" onclick={() => irA(hrefGestion('compras', 'reposicion', 'pedidos', p.id))}>
                  <td class="pl-3">{p.llega ? fechaDiaMes(p.llega) : '—'}</td>
                  <td class="truncate px-1.25">
                    <a class="text-tinta no-underline" data-testid="agenda-ver-pedido" aria-label="Ver pedido a {p.proveedorNombre}" href={hrefGestion('compras', 'reposicion', 'pedidos', p.id)}>{p.proveedorNombre}</a>
                  </td>
                  <td class="pr-3 text-right">{p.totalCostoEstimadoCentavos === undefined ? '—' : formatearPantalla(p.totalCostoEstimadoCentavos)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
        <p class="m-0 text-detalle text-tinta-suave">Todavía no son deuda: se suman cuando cargás la compra.</p>
      </Panel>

      <Panel titulo="Últimos pagados" class="shrink-0" testid="agenda-pagados">
        {#if !cargado}
          <Cargando class="text-detalle" />
        {:else if pagados.length === 0}
          <p class="m-0 text-detalle text-tinta-suave">Todavía no hay pagos marcados como pagados.</p>
        {:else}
          <table class="w-full table-fixed border-collapse overflow-hidden rounded-control border border-linea" aria-label="Últimos pagados">
            <thead class="sobre-azul bg-azul text-minimo text-white">
              <tr class="h-7"><th class="w-18 pl-3 text-left">Pagado</th><th class="px-1.25 text-left">A quién</th><th class="w-24 px-1.25 text-right">Importe</th><th class="w-28 pr-3"><span class="sr-only">Acciones</span></th></tr>
            </thead>
            <tbody>
              {#each pagados as p (p.id)}
                {@const si = p.id === pagadoElegido}
                <tr
                  class="h-9 cursor-pointer border-b border-linea-renglon {si ? 'bg-azul-claro font-bold' : 'hover:bg-azul-muy-claro'}"
                  tabindex="0"
                  data-testid="agenda-pagado-fila"
                  data-pago={p.id}
                  aria-selected={si}
                  onclick={() => (pagadoElegidoId = p.id)}
                  onfocus={() => (pagadoElegidoId = p.id)}
                >
                  <td class="pl-3 {si ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">{p.cerradoEn ? diaMesDeInstante(p.cerradoEn) : ''}</td>
                  <td class="truncate px-1.25" title="{p.proveedorNombre} · {p.concepto}">{p.proveedorNombre}</td>
                  <td class="px-1.25 text-right">{formatearPantalla(p.montoCentavos)}</td>
                  <td class="pr-2 text-right">
                    {#if si}<Boton tamano="renglon" data-testid="agenda-deshacer" aria-label="Deshacer el pago de {p.concepto}" onclick={() => abrirConfirmar('deshacer', p)}>Deshacer</Boton>{/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
        <div><Boton tamano="chico" href={hrefGestion('compras', 'reposicion', 'agenda', 'cerrados')} data-testid="agenda-ver-cerrados">Ver todos los pagos</Boton></div>
      </Panel>
    </div>
  </div>
  {/if}
</div>

{#if anotando}
  <ModalPagoNuevo {agendaApi} proveedores={activos} alHecho={alAnotado} alCerrar={() => (anotando = false)} />
{/if}

{#if confirmando}
  <ModalConfirmarPago variante={confirmando.variante} pago={confirmando.pago} ocupado={trabajando} error={errorConfirmar} alConfirmar={() => void confirmar()} alCerrar={() => (confirmando = null)} />
{/if}
