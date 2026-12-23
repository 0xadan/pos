<script lang="ts">
  // Pedido enviado, recibido o anulado, de solo lectura (lámina Q-Pedido-enviado; RF-90, CP-70). Sin campos editables:
  // el texto es el que se mandó. El backend no guarda costos desde que se envía, así que no hay costo ni estimado.
  import { onDestroy } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import type { ClienteAgenda, ComparacionPedido as Comparacion } from '../../../lib/agendaApi'
  import { accionErrorPedido, textoCompraPedido, textoFaltantes } from '../../../lib/agendaVista'
  import { crearAudioWeb } from '../../../lib/audio'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import { llegoPedido } from '../llegoPedido'
  import type { ItemPedido, Pedido, TipoReposicion } from '../../../lib/reposicionApi'
  import { fechaFila, textoCantidad } from '../../../lib/reposicionVista'
  import { irA } from '../../../stores/ruta.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'
  import { mensajeError } from '../errores'
  import ComparacionPedido from './ComparacionPedido.svelte'
  import ModalCerrarPedido from './ModalCerrarPedido.svelte'
  import { cantidadEnPacks, textoPacks } from './packs'

  interface Props {
    pedido: Pedido
    /** Aviso ámbar cuando se llegó acá por un 409 («Ese pedido ya fue enviado.»). */
    aviso?: string | null
    agendaApi: ClienteAgenda
    productosApi: Pick<ClienteProductos, 'ver'>
    /** Recarga el pedido (tras cerrarlo o ante un 409) y deja el aviso ámbar; null = sin aviso. */
    alRecargar: (p: Pedido | null, aviso: string | null) => void
  }
  let { pedido, aviso = null, agendaApi, productosApi, alRecargar }: Props = $props()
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
      await llegoPedido(pedido, productosApi)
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

  const COLUMNAS: ColumnaTabla[] = [
    { id: 'producto', titulo: 'Producto' },
    { id: 'pediste', titulo: 'Pediste', ancho: 160 },
  ]
  function pediste(i: ItemPedido): string {
    const pack = i.tipo === 'PESABLE' ? 1 : i.unidadesPorPack
    if (!cantidadEnPacks(i.cantidadMilesimas, pack, i.tipo).enPacks) return textoPacks(i.cantidadMilesimas, pack, i.tipo)
    return `${textoPacks(i.cantidadMilesimas, pack, i.tipo)} · ${textoCantidad(i.cantidadMilesimas, i.tipo)} u.`
  }

  const audio = crearAudioWeb()
  let copiado = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  const fecha = (iso: string | null): string => (iso ? fechaFila({ enviadoEn: iso, createdAt: pedido.createdAt }) : '')
  const texto = $derived(pedido.textoEnviado ?? pedido.textoVistaPrevia)
  const dia = $derived(fecha(pedido.enviadoEn).slice(0, 5))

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

<section class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" aria-label="Pedido a {pedido.proveedorNombre}">
  <header class="flex min-h-11 shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3 py-1">
    <h2 class="m-0 min-w-0 truncate text-panel font-extrabold">{pedido.proveedorNombre} · pedido{dia ? ` del ${dia}` : ''}</h2>
    <span class="flex-1"></span>
    {#if pedido.estado === 'ENVIADO'}
      <Boton variante="peligro" tamano="encabezado" disabled={conCompras || ocupado} data-testid="pedido-anular" onclick={() => (modal = 'anular')}>Anular</Boton>
      <Boton tamano="encabezado" disabled={ocupado} data-testid="pedido-recibido" onclick={() => (modal = 'recibir')}>Marcar recibido</Boton>
      <Boton variante="principal" tamano="encabezado" icono="listo" disabled={ocupado} data-testid="pedido-llego" onclick={() => void llego()}>Llegó: cargar la compra</Boton>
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

    <Aviso tipo={pedido.estado === 'RECIBIDO' ? 'listo' : pedido.estado === 'ANULADO' ? 'apagado' : 'info'} testid="pedido-enviado-estado">
      {#if pedido.estado === 'RECIBIDO'}
        <b data-testid="pedido-insignia-estado">Recibido</b> <span class="text-tinta-suave">el {fecha(pedido.cerradoEn)}.</span>
      {:else if pedido.estado === 'ANULADO'}
        <b data-testid="pedido-insignia-estado">Anulado</b> <span class="text-tinta-suave">el {fecha(pedido.cerradoEn)}.</span>
      {:else}
        <b data-testid="pedido-insignia-estado">Enviado el {fecha(pedido.enviadoEn)} por {pedido.usuarioNombre}.</b> <span class="text-tinta-suave">Ya no se puede cambiar.</span>
      {/if}
    </Aviso>
    {#if pedido.estado === 'ENVIADO' && conCompras}
      <p class="m-0 text-detalle text-tinta-suave" data-testid="pedido-motivo-anular">No se puede anular: ya tiene compras cargadas.</p>
    {/if}

    {#if verComparacion && comparacion}
      <ComparacionPedido {comparacion} {tipos} />
    {:else}
      <Tabla columnas={COLUMNAS} filas={pedido.items} clave={(i) => i.productoId} etiqueta="Productos del pedido" testid="pedido-items" testidFila={() => 'pedido-item'} class="shrink-0">
        {#snippet celda(i, c)}
          {#if c.id === 'producto'}{i.descripcion}{:else}{pediste(i)}{/if}
        {/snippet}
      </Tabla>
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

    {#if pedido.estado === 'ENVIADO'}
      <p class="m-0 text-detalle text-tinta-suave">«Llegó: cargar la compra» abre la compra con estos renglones ya puestos, para corregir lo que vino distinto. «Marcar recibido» lo cierra sin cargar compra.</p>
    {/if}

    <section class="shrink-0" aria-label="Lo que le mandaste">
      <div class="flex items-center gap-2 border-b border-linea pb-1">
        <h3 class="m-0 text-detalle font-bold text-azul">Lo que le mandaste</h3>
        <span class="flex-1"></span>
        <Boton tamano="chico" data-testid="pedido-copiar" onclick={() => void copiar()}>{copiado ? 'Copiado' : 'Copiar el texto'}</Boton>
        {#if pedido.estado === 'ENVIADO'}
          {#if pedido.urlWhatsapp}
            <Boton tamano="chico" href={pedido.urlWhatsapp} target="_blank" data-testid="pedido-abrir-whatsapp">Abrir WhatsApp</Boton>
          {:else}
            <Boton tamano="chico" disabled>Sin teléfono</Boton>
          {/if}
        {/if}
      </div>
      {#if pedido.estado === 'ENVIADO' && !pedido.urlWhatsapp}
        <p class="m-0 mt-1.5 text-detalle text-tinta-suave" data-testid="pedido-motivo-sin-telefono">El proveedor no tiene un teléfono válido: copiá el texto para mandárselo.</p>
      {/if}
      <div class="mt-1.5 rounded-control border border-linea bg-fondo px-3 py-2.5 whitespace-pre-line" data-testid="pedido-texto-enviado">{texto}</div>
    </section>
  </div>
</section>

{#if modal}
  <ModalCerrarPedido modo={modal} faltantes={comparacion ? textoFaltantes(comparacion.renglones) : null} {ocupado} alConfirmar={() => void cerrar()} alCerrar={() => (modal = null)} />
{/if}
