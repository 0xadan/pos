<script lang="ts">
  // Pedido enviado, recibido o anulado, de solo lectura (lámina Q-Pedido-enviado; RF-90, CP-70). Sin campos editables:
  // lo pedido con el costo guardado al enviar (los enviados antes no lo tienen: «—»).
  // Si se mandó al celular (RF-78), va lo que respondió quien compra y, al lado, la compra o su rendición (PanelEncargo).
  import { onDestroy, untrack } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import type { ClienteAgenda, ComparacionPedido as Comparacion } from '../../../lib/agendaApi'
  import { accionErrorPedido, textoCompraPedido, textoFaltantes } from '../../../lib/agendaVista'
  import { crearAudioWeb } from '../../../lib/audio'
  import { formatearPantalla, importeLinea, precioElKilo } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import { llegoPedido } from '../llegoPedido'
  import { voyYo } from '../../../celular/lib/compra'
  import type { ItemPedido, Pedido, TipoReposicion } from '../../../lib/reposicionApi'
  import { fechaFila, textoCantidad } from '../../../lib/reposicionVista'
  import { irA } from '../../../stores/ruta.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'
  import type { ClienteEncargo, EncargoPC } from '../../../lib/encargo'
  import { cuandoVisible } from '../../../lib/fechaAR'
  import PanelEncargo from './PanelEncargo.svelte'
  import TablaEncargo from './TablaEncargo.svelte'
  import ComparacionPedido from './ComparacionPedido.svelte'
  import ModalCerrarPedido from './ModalCerrarPedido.svelte'
  import { textoFaltaron, type ClienteRecepcion, type RecepcionPC } from '../../../lib/recepcion'
  import Estado from '../../base/Estado.svelte'
  import FotosRemito from './FotosRemito.svelte'
  import { cantidadEnPacks, textoLlego, textoPacks } from './packs'

  interface Props {
    pedido: Pedido
    /** Aviso ámbar cuando se llegó acá por un 409 («Ese pedido ya fue enviado.»). */
    aviso?: string | null
    agendaApi: ClienteAgenda
    productosApi: Pick<ClienteProductos, 'ver'>
    /** Recarga el pedido (tras cerrarlo o ante un 409) y deja el aviso ámbar; null = sin aviso. */
    alRecargar: (p: Pedido | null, aviso: string | null) => void
    encargoApi: Pick<ClienteEncargo, 'ver' | 'hoja'>
    recepcionApi: ClienteRecepcion
    /** Quien compra respondió algo nuevo o terminó. */
    alAvanzar?: () => void
  }
  let { pedido, aviso = null, agendaApi, productosApi, alRecargar, encargoApi, recepcionApi, alAvanzar = () => {} }: Props = $props()
  let avisoCerrado = $state(false)
  let comparacion = $state<Comparacion | null>(null)
  let falloComparacion = $state<string | null>(null)
  let errorAccion = $state<string | null>(null)
  let modal = $state<'recibir' | 'anular' | null>(null)
  let ocupado = $state(false)
  let consulta = 0

  const tipos = $derived(new Map<number, TipoReposicion>(pedido.items.map((i) => [i.productoId, i.tipo])))
  const conCompras = $derived(comparacion !== null && comparacion.compras.length > 0)
  // Sin compras, el enviado conserva su tabla original; con compras (o ya recibido) va la comparación.
  const verComparacion = $derived(comparacion !== null && (conCompras || pedido.estado === 'RECIBIDO'))

  async function cargarComparacion(): Promise<void> {
    const mia = ++consulta
    if (pedido.estado !== 'ENVIADO' && pedido.estado !== 'RECIBIDO') {
      comparacion = null
      falloComparacion = null
      return
    }
    try {
      const c = await agendaApi.comparacion(pedido.id)
      if (mia !== consulta) return
      comparacion = c
      falloComparacion = null
    } catch (e) {
      if (mia !== consulta) return
      comparacion = null
      falloComparacion = mensajeError(e)
    }
  }

  let encargo = $state.raw<EncargoPC | null>(null)
  let falloEncargo = $state<string | null>(null)
  const CADA_MS = 15_000

  async function cargarEncargo(): Promise<void> {
    try {
      const e = await encargoApi.ver(pedido.id)
      const avanzo = encargo !== null && (e.respondidos !== encargo.respondidos || e.terminada !== encargo.terminada || e.hojas.length !== encargo.hojas.length)
      encargo = e
      falloEncargo = null
      if (avanzo) alAvanzar()
    } catch (e) {
      // Ya hay algo a la vista: queda lo último que se supo.
      if (encargo === null) falloEncargo = mensajeError(e)
    }
  }

  // Lo que responde se ve solo. Las fotos llegan después de «Terminé»: se sigue mientras esté enviado.
  $effect(() => {
    if (pedido.encargado !== true) return
    void pedido.id
    void untrack(cargarEncargo)
    const t = setInterval(() => {
      if (pedido.estado === 'ENVIADO' && !document.hidden) void cargarEncargo()
    }, CADA_MS)
    return () => clearInterval(t)
  })

  // Lo que se recibió con el celular y no se cargó (RF-98); marcado recibido, se sigue viendo qué faltó. Una compra
  // encargada no se recibe.
  let recibido = $state.raw<RecepcionPC | null>(null)
  let falloRecepcion = $state<string | null>(null)
  const recepcion = $derived(pedido.estado === 'ANULADO' ? null : (recibido?.recepcion ?? null))
  const llegado = $derived(new Map(recepcion?.renglones.map((r) => [r.productoId, r])))

  async function cargarRecepcion(): Promise<void> {
    const { id } = pedido
    try {
      const r = await recepcionApi.ver(id)
      if (id !== pedido.id) return
      recibido = r
      falloRecepcion = null
    } catch (e) {
      if (id === pedido.id) falloRecepcion = mensajeError(e)
    }
  }
  $effect(() => {
    if (pedido.encargado !== true && pedido.estado !== 'ANULADO') void cargarRecepcion()
  })

  // Un aviso nuevo (otro texto) se muestra aunque se haya cerrado el anterior.
  $effect(() => {
    void aviso
    avisoCerrado = false
  })

  $effect(() => {
    void pedido
    void cargarComparacion()
  })

  async function llego(): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorAccion = null
    try {
      // Lo último que anotó, aunque todavía no haya tocado consultar; sin respuesta, vale lo que ya se sabe.
      if (pedido.encargado === true) encargo = await encargoApi.ver(pedido.id).catch(() => encargo)
      // Lo recibido se vuelve a leer: pudo terminar de recibir recién. Si no se puede, no se abre con lo pedido.
      else recibido = await recepcionApi.ver(pedido.id)
      await llegoPedido(pedido, productosApi, encargo, recepcion)
    } catch (e) {
      errorAccion = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  async function cerrar(): Promise<void> {
    if (ocupado || modal === null) return
    const accion = modal
    ocupado = true
    errorAccion = null
    try {
      const p = accion === 'recibir' ? await agendaApi.recibido(pedido.id) : await agendaApi.anularPedido(pedido.id)
      modal = null
      alRecargar(p, null)
    } catch (e) {
      modal = null
      if (e instanceof ErrorApi) {
        const a = accionErrorPedido(e.codigo)
        // 409 por pedido ya cerrado o con compras: se recarga el pedido y la comparación, sin reintentar.
        if (a === 'recargar') {
          alRecargar(null, e.message)
          return
        }
        if (a === 'volver') {
          irA(hrefGestion('compras', 'reposicion', 'pedidos'))
          return
        }
      }
      errorAccion = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    { id: 'pediste', titulo: 'Pediste', ancho: 128 },
    ...(recepcion === null ? [] : [{ id: 'llego', titulo: 'Llegó', ancho: 160 }]),
    { id: 'costo', titulo: 'Último costo', ancho: 110, derecha: true },
    { id: 'estimado', titulo: 'Estimado', ancho: 110, derecha: true },
  ])
  function pediste(i: ItemPedido): string {
    const pack = i.tipo === 'PESABLE' ? 1 : i.unidadesPorPack
    if (i.tipo === 'PESABLE' && i.piezas !== undefined) return `${i.piezas} ${i.piezas === 1 ? 'pieza' : 'piezas'} · ${textoCantidad(i.cantidadMilesimas, i.tipo)}`
    if (i.tipo === 'PESABLE') return textoCantidad(i.cantidadMilesimas, i.tipo)
    if (!cantidadEnPacks(i.cantidadMilesimas, pack, i.tipo).enPacks) return textoPacks(i.cantidadMilesimas, pack, i.tipo)
    return `${textoPacks(i.cantidadMilesimas, pack, i.tipo)} · ${textoCantidad(i.cantidadMilesimas, i.tipo)} u.`
  }
  const costo = (i: ItemPedido): string => (i.ultimoCostoCentavos === null ? '—' : i.tipo === 'PESABLE' ? precioElKilo(i.ultimoCostoCentavos) : formatearPantalla(i.ultimoCostoCentavos))
  const estimado = (i: ItemPedido): string => (i.ultimoCostoCentavos === null || i.ultimoCostoCentavos === 0 ? '—' : formatearPantalla(importeLinea(i.ultimoCostoCentavos, i.cantidadMilesimas)))

  const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']
  /** «el martes 23/12» a partir de AAAA-MM-DD. */
  function diaLlega(iso: string): string {
    const [a, m, d] = iso.split('-').map(Number)
    return `el ${DIAS[new Date(Date.UTC(a!, m! - 1, d!)).getUTCDay()]} ${String(d).padStart(2, '0')}/${String(m).padStart(2, '0')}`
  }
  /** «por WhatsApp a Laura»; los enviados antes de guardar el medio no lo dicen. */
  const como = $derived.by(() => {
    const a = pedido.contactoEnvio ? ` a ${pedido.contactoEnvio}` : ''
    if (pedido.medioEnvio === 'WHATSAPP') return ` por WhatsApp${a}`
    if (pedido.medioEnvio === 'COPIADO') return ` copiando el texto${a}`
    return ''
  })

  /** Con la boleta sacada, lo primero es leerla. */
  const leerPrimero = $derived(encargo?.terminada === true && encargo.hojas.length > 0)
  /** «hoy 11:40», «ayer 11:40» o «el 28/12 11:40». */
  function cuando(iso: string): string {
    const t = cuandoVisible(new Date(iso))
    return /^\d/.test(t) ? `el ${t}` : t.charAt(0).toLowerCase() + t.slice(1)
  }

  const audio = crearAudioWeb()
  let copiado = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  const fecha = (iso: string | null): string => (iso ? fechaFila({ enviadoEn: iso, createdAt: pedido.createdAt }) : '')
  const texto = $derived(pedido.textoEnviado ?? pedido.textoVistaPrevia)
  const dia = $derived(fecha(pedido.enviadoEn || pedido.createdAt).slice(0, 5))

  async function copiar(): Promise<void> {
    try {
      await navigator.clipboard.writeText(texto)
      copiado = true
      if (timer !== null) clearTimeout(timer)
      timer = setTimeout(() => (copiado = false), 2000)
    } catch {
      audio.error()
    }
  }

  onDestroy(() => {
    if (timer !== null) clearTimeout(timer)
  })
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col gap-3 xl:flex-row">
<section class="flex min-h-64 min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" aria-label="Pedido a {pedido.proveedorNombre}">
  <header class="flex min-h-11 shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3 py-1">
    <h2 class="m-0 min-w-0 truncate text-panel font-extrabold">{pedido.proveedorNombre} · pedido{dia ? ` del ${dia}` : ''}</h2>
    {#if pedido.estado === 'ENVIADO'}
      <span class="ml-auto flex items-center gap-2">
      {#if !encargo?.terminada}<Boton variante="peligro" tamano="encabezado" disabled={conCompras || ocupado} data-testid="pedido-anular" onclick={() => (modal = 'anular')}>Anular</Boton>{/if}
      <Boton tamano="encabezado" disabled={ocupado} data-testid="pedido-recibido" onclick={() => (modal = 'recibir')}>Marcar recibido</Boton>
      <Boton variante={leerPrimero ? 'secundario' : 'principal'} tamano="encabezado" icono={leerPrimero ? undefined : 'listo'} disabled={ocupado || (pedido.encargado === true && encargo === null)} data-testid="pedido-llego" onclick={() => void llego()}>Llegó: cargar la compra</Boton>
      </span>
    {/if}
  </header>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-3">
    {#key aviso}
      {#if aviso && !avisoCerrado}<Aviso tipo="atencion" titulo={aviso} testid="pedido-aviso-enviado" onCerrar={() => (avisoCerrado = true)} />{/if}
    {/key}
    {#if errorAccion}<Aviso tipo="error" titulo={errorAccion} rol="alert" testid="pedido-error-accion" onCerrar={() => (errorAccion = null)} />{/if}
    {#if falloComparacion}
      <Aviso tipo="error" titulo={falloComparacion} rol="alert" testid="pedido-comparacion-falla" accion={{ texto: 'Reintentar', onclick: () => void cargarComparacion() }} />
    {/if}

    <Aviso tipo={pedido.estado === 'RECIBIDO' || recepcion !== null || (pedido.estado === 'ENVIADO' && encargo?.terminada) ? 'listo' : pedido.estado === 'ANULADO' ? 'apagado' : 'info'} testid="pedido-enviado-estado">
      {#if pedido.estado === 'RECIBIDO'}
        <b data-testid="pedido-insignia-estado">Recibido</b> <span class="text-tinta-suave">el {fecha(pedido.cerradoEn)}.</span>
      {:else if pedido.estado === 'ANULADO'}
        <b data-testid="pedido-insignia-estado">Anulado</b> <span class="text-tinta-suave">el {fecha(pedido.cerradoEn)}.</span>
      {:else if encargo?.terminadaEn}
        <b data-testid="pedido-insignia-estado">{voyYo(encargo) ? 'Terminaste' : `${encargo.comprador} terminó`} la compra {cuando(encargo.terminadaEn)}.</b>
        {#if comparacion !== null && !conCompras}<span class="text-tinta-suave">{encargo.hojas.length > 0 ? 'Falta leer la boleta para cargar los costos.' : 'Falta cargar la compra.'}</span>{/if}
      {:else if encargo}
        <b data-testid="pedido-insignia-estado">{voyYo(encargo) ? 'Lo tenés en tu celular' : `Lo tiene ${encargo.comprador} en el celular`} desde {cuando(encargo.mandadoEn)}.</b>
        <span class="text-tinta-suave">Respondió {encargo.respondidos} de {encargo.renglones.length}.</span>
      {:else if recepcion}
        <b data-testid="pedido-insignia-estado">Lo recibiste con el celular {cuando(recepcion.recibidaEn)}.</b>
        <span class="text-tinta-suave">{textoFaltaron(recepcion.faltaron)} Falta cargar la compra.</span>
      {:else}
        <b data-testid="pedido-insignia-estado">Enviado el {fecha(pedido.enviadoEn).slice(0, 5)}{como}.</b>
        <span class="text-tinta-suave">Ya no se puede cambiar.{pedido.llega ? ` Llega ${diaLlega(pedido.llega)}.` : ''}</span>
      {/if}
    </Aviso>
    {#if pedido.estado === 'ENVIADO' && conCompras}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="pedido-motivo-anular">No se puede anular: ya tiene compras cargadas.</p>
    {/if}

    {#if verComparacion && comparacion}
      <ComparacionPedido {comparacion} {tipos} {llegado} />
    {:else if encargo}
      <TablaEncargo {encargo} />
    {:else}
      <Tabla altoFila={40} {columnas} filas={pedido.items} clave={(i) => i.productoId} etiqueta="Productos del pedido" testid="pedido-items" testidFila={() => 'pedido-item'} class="shrink-0">
        {#snippet celda(i, c)}
          {#if c.id === 'producto'}{i.descripcion}{:else if c.id === 'pediste'}{pediste(i)}{:else if c.id === 'llego'}{@const r = llegado.get(i.productoId)}{#if r}<Estado {...textoLlego(r, i.tipo)} testid="pedido-llego-renglon" />{:else}—{/if}{:else if c.id === 'costo'}<span data-testid="pedido-costo">{costo(i)}</span>{:else}{estimado(i)}{/if}
        {/snippet}
      </Tabla>
      <div class="flex min-h-8 shrink-0 items-center justify-between gap-2.5 rounded-control border border-linea px-2.5">
        <b>Total estimado</b>
        <b class="font-extrabold" data-testid="pedido-total">{pedido.totalCostoEstimadoCentavos === null ? '—' : formatearPantalla(pedido.totalCostoEstimadoCentavos)}</b>
      </div>
    {/if}

    {#if comparacion && conCompras}
      <section class="shrink-0 rounded-control border border-linea px-3 py-1.5" aria-label="Compras" data-testid="pedido-compras">
        <h3 class="m-0 text-detalle font-bold text-azul">Compras</h3>
        {#each comparacion.compras as c (c.id)}
          <div class="flex min-h-7.5 items-center gap-2.5 border-b border-linea-renglon last:border-b-0" data-testid="pedido-compra">
            <span class="min-w-0 flex-1 truncate">{textoCompraPedido(c)}</span>
            <b>{formatearPantalla(c.totalCentavos)}</b>
          </div>
        {/each}
      </section>
    {/if}

    {#if recibido && recibido.fotos.length > 0}<FotosRemito pedidoId={pedido.id} fotos={recibido.fotos} />{/if}
    {#if falloRecepcion}
      <Aviso tipo="error" titulo={falloRecepcion} rol="alert" testid="pedido-recepcion-falla" accion={{ texto: 'Reintentar', onclick: () => void cargarRecepcion() }} />
    {/if}

    {#if falloEncargo}
      <Aviso tipo="error" titulo={falloEncargo} rol="alert" testid="encargo-falla" accion={{ texto: 'Reintentar', onclick: () => void cargarEncargo() }} />
    {/if}

    <!-- La lámina no muestra el texto mandado; quedan estos dos accesos chicos para volver a mandarlo. -->
    {#if pedido.encargado !== true}
    <div class="flex shrink-0 flex-wrap items-center gap-2">
      <Boton tamano="chico" data-testid="pedido-copiar" onclick={() => void copiar()}>{copiado ? 'Copiado' : 'Copiar el texto'}</Boton>
      {#if pedido.estado === 'ENVIADO' && pedido.urlWhatsapp}
        <Boton tamano="chico" href={pedido.urlWhatsapp} target="_blank" data-testid="pedido-abrir-whatsapp">Mandar por WhatsApp</Boton>
      {/if}
    </div>
    {/if}
  </div>
</section>
{#if encargo}<PanelEncargo {encargo} proveedorId={pedido.proveedorId} abierto={pedido.estado === 'ENVIADO'} {encargoApi} />{/if}
</div>

{#if modal}
  <ModalCerrarPedido modo={modal} faltantes={comparacion ? textoFaltantes(comparacion.renglones) : null} {ocupado} alConfirmar={() => void cerrar()} alCerrar={() => (modal = null)} />
{/if}
