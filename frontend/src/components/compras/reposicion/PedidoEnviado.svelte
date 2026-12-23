<script lang="ts">
  // Pedido enviado, de solo lectura (RF-90, CP-70; T-PC6-02, dibujos PedidoEnviado, PedidoEnviadoSinTelefono,
  // PedidoYaEnviado y PedidoNoEditable). Sin costos ni campos editables: el texto es el que se mandó.
  import { onDestroy } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import type { ClienteAgenda, ComparacionPedido as Comparacion } from '../../../lib/agendaApi'
  import { accionErrorPedido, textoCompraPedido, textoFaltantes } from '../../../lib/agendaVista'
  import { crearAudioWeb } from '../../../lib/audio'
  import { formatearPantalla } from '../../../lib/dinero'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos } from '../../../lib/productosApi'
  import { llegoPedido } from '../llegoPedido'
  import type { Pedido, TipoReposicion } from '../../../lib/reposicionApi'
  import { fechaFila, textoCantidad, textoPack } from '../../../lib/reposicionVista'
  import ComprasTabs from '../ComprasTabs.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import { mensajeError } from '../errores'
  import ComparacionPedido from './ComparacionPedido.svelte'
  import ModalCerrarPedido from './ModalCerrarPedido.svelte'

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

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_5.625em_6.25em_5em]'
  const audio = crearAudioWeb()
  let copiado = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  // Con un espacio antes, para que el texto leído sea «✓ Enviado 16/12 10:42 · Dueño».
  const fechaEnvio = $derived(` ${pedido.enviadoEn ? fechaFila({ enviadoEn: pedido.enviadoEn, createdAt: pedido.createdAt }) : ''}`)
  const fechaCierre = $derived(pedido.cerradoEn ? ` ${fechaFila({ enviadoEn: pedido.cerradoEn, createdAt: pedido.createdAt })}` : '')
  const texto = $derived(pedido.textoEnviado ?? pedido.textoVistaPrevia)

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

<CabeceraGestion titulo="Pedido a {pedido.proveedorNombre}">
  {#snippet acciones()}
    <button type="button" class="boton-gestion" data-testid="pedido-copiar" onclick={() => void copiar()}>{copiado ? '✓ Copiado' : 'Copiar texto'}</button>
    {#if pedido.estado !== 'ENVIADO'}
      <!-- Recibido y anulado: solo se copia el texto. -->
    {:else if pedido.urlWhatsapp}
      <a class="boton-gestion" href={pedido.urlWhatsapp} target="_blank" rel="noopener" data-testid="pedido-abrir-whatsapp">Abrir WhatsApp</a>
    {:else}
      <button type="button" class="boton-gestion" disabled>Sin teléfono</button>
    {/if}
    {#if pedido.estado === 'ENVIADO'}
      <button type="button" class="boton-gestion-primario" disabled={ocupado} data-testid="pedido-llego" onclick={() => void llego()}>Llegó: cargar compra</button>
    {/if}
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="reposicion" />

{#key aviso}
  {#if aviso && !avisoCerrado}<AvisoGestion tono="aviso" texto={aviso} testid="pedido-aviso-enviado" onCerrar={() => (avisoCerrado = true)} />{/if}
{/key}
{#if errorAccion}<AvisoGestion tono="error" texto={errorAccion} testid="pedido-error-accion" onCerrar={() => (errorAccion = null)} />{/if}
{#if falloComparacion}
  <AvisoGestion tono="error" texto={falloComparacion} testid="pedido-comparacion-falla">
    {#snippet accion()}
      <button type="button" class="boton-fila" onclick={() => void cargarComparacion()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{/if}

<div class="flex min-h-[2.75em] shrink-0 items-center gap-[0.75em] leading-[normal]" data-testid="pedido-enviado-estado">
  {#if pedido.estado === 'RECIBIDO'}
    <Insignia tono="exito" texto="✓ Recibido" testid="pedido-insignia-estado" />
    <span class="text-[1.0625em] tabular-nums">{fechaCierre}</span>
  {:else if pedido.estado === 'ANULADO'}
    <Insignia tono="neutra" texto="Anulado" testid="pedido-insignia-estado" />
    <span class="text-[1.0625em] tabular-nums">{fechaCierre}</span>
  {:else}
    <Insignia tono="exito" texto="✓ Enviado" testid="pedido-insignia-estado" />
    <span class="tabular-nums">{fechaEnvio} · {pedido.usuarioNombre}</span>
  {/if}
  <span class="flex-1"></span>
  {#if pedido.estado === 'ENVIADO'}
    <button type="button" class="boton-fila-peligro" disabled={conCompras || ocupado} data-testid="pedido-anular" onclick={() => (modal = 'anular')}>Anular pedido</button>
    <button type="button" class="boton-fila" disabled={ocupado} data-testid="pedido-recibido" onclick={() => (modal = 'recibir')}>Marcar recibido</button>
  {/if}
</div>

{#if pedido.estado === 'ENVIADO' && (conCompras || !pedido.urlWhatsapp)}
  <div class="-mt-[0.5em] flex shrink-0 flex-col gap-[0.125em] text-[0.9375em] text-tinta-2" data-testid="pedido-motivos-apagados">
    {#if conCompras}<span data-testid="pedido-motivo-anular">No se puede anular: ya tiene compras cargadas.</span>{/if}
    {#if !pedido.urlWhatsapp}<span data-testid="pedido-motivo-sin-telefono">El proveedor no tiene un teléfono válido: copiá el texto para mandárselo.</span>{/if}
  </div>
{/if}

<div class="flex min-h-0 flex-1 gap-[1em]">
  {#if verComparacion && comparacion}
    <ComparacionPedido {comparacion} {tipos} />
  {:else}
    <TablaGestion
      columnas={COLUMNAS}
      encabezados={[{ texto: 'Producto' }, { texto: 'Sugerido', alinear: 'derecha' }, { texto: 'Cantidad', alinear: 'derecha' }, { texto: 'Pack', alinear: 'derecha' }]}
      etiqueta="Productos del pedido"
      testid="pedido-items"
    >
      {#each pedido.items as i (i.productoId)}
        <FilaGestion columnas={COLUMNAS} testid="pedido-item">
          <span role="cell" class="celda-gestion truncate">{i.descripcion}</span>
          <span role="cell" class="celda-gestion text-right tabular-nums">{i.cantidadSugeridaMilesimas === null ? '—' : textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}</span>
          <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoCantidad(i.cantidadMilesimas, i.tipo)}</span>
          <span role="cell" class="celda-gestion text-right tabular-nums">{textoPack(i.unidadesPorPack, i.tipo)}</span>
        </FilaGestion>
      {/each}
    </TablaGestion>
  {/if}
  <div class="flex w-[21.125em] shrink-0 flex-col gap-[1em]">
    {#if comparacion && conCompras}
      <!-- Tarjeta propia, arriba de «Texto enviado» (dibujo PedidoEnviadoConCompras): renglones de 44 con línea. -->
      <section class="flex max-h-[50%] shrink-0 flex-col gap-[0.375em] overflow-y-auto rounded-[0.75em] border border-borde bg-superficie px-[1.25em] pt-[1.25em] pb-[0.75em] leading-[normal]" aria-label="Compras" data-testid="pedido-compras">
        <h2 class="etiqueta-campo m-0">Compras</h2>
        {#each comparacion.compras as c (c.id)}
          <div class="flex min-h-[2.75em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 tabular-nums" data-testid="pedido-compra">
            <span class="min-w-0 flex-1 truncate">{textoCompraPedido(c)}</span>
            <span class="font-bold">{formatearPantalla(c.totalCentavos)}</span>
          </div>
        {/each}
      </section>
    {/if}
    <section class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-hidden rounded-[0.75em] border border-borde bg-superficie p-[1.25em]" aria-label="Texto enviado">
      <h2 class="etiqueta-campo m-0">Texto enviado</h2>
      <div class="min-h-0 flex-1 overflow-y-auto rounded-[0.625em] bg-fondo px-[1.125em] py-[1em] leading-[1.5] whitespace-pre-line" data-testid="pedido-texto-enviado">{texto}</div>
    </section>
  </div>
</div>

{#if modal}
  <ModalCerrarPedido modo={modal} faltantes={comparacion ? textoFaltantes(comparacion.renglones) : null} {ocupado} alConfirmar={() => void cerrar()} alCerrar={() => (modal = null)} />
{/if}
