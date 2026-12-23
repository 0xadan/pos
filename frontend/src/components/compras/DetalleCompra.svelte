<script lang="ts">
  // Detalle de una compra (RF-65; T-DIS-06 carril B, boceto CompraDetalle): subpantalla #/compras/<id> con el
  // proveedor de título, la fecha y la factura debajo, la tabla de líneas y el total abajo. Los importes de cada
  // línea son vista previa con la misma aritmética entera que el backend; el total es el que guardó el backend.
  // Recién guardada (T-PC5-09, tandas 3 y 4; BoletaGuardada*, CompraGuardadaAlertas): suma el aviso de éxito (o el de la
  // foto), las alertas de costo y «kg» en los pesables, mientras se vuelva a la misma compra sin pasar por la lista.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ClienteAgenda, ComparacionPedido as Comparacion } from '../../lib/agendaApi'
  import { accionErrorPedido, diaMesDeInstante, textoFaltantes } from '../../lib/agendaVista'
  import type { ClienteProductos } from '../../lib/productosApi'
  import { compraParaCorregir } from '../../lib/compraPrecargada'
  import { irA } from '../../stores/ruta.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import type { TipoReposicion } from '../../lib/reposicionApi'
  import Insignia from '../gestion/Insignia.svelte'
  import { subtituloDetalle, textoPagoCompra } from '../../lib/comprasVista'
  import { hoyAR } from './fecha'
  import ComparacionPedido from './reposicion/ComparacionPedido.svelte'
  import ModalCerrarPedido from './reposicion/ModalCerrarPedido.svelte'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import { alertaVisible } from '../../lib/costoVista'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import ComprasTabs from './ComprasTabs.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import { anotarPreciosAplicados, compraEnCurso, compraGuardada, olvidarCompraGuardada, precargarCompra } from '../../stores/compra.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import { mensajeError } from './errores'
  import AlertasCosto from './AlertasCosto.svelte'
  import AvisoOfertasBajoPiso from './AvisoOfertasBajoPiso.svelte'

  interface Props {
    id: number
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
    productosApi: Pick<ClienteProductos, 'ver'>
    agendaApi: Pick<ClienteAgenda, 'comparacion' | 'recibido'>
  }
  let { id, comprasApi, proveedores, productosApi, agendaApi }: Props = $props()

  // Boceto CompraDetalle: 1fr/160/150/150.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_10em_9.375em_9.375em]'

  let compra = $state<Compra | null>(null)
  let error = $state<string | null>(null)

  // Solo si es la compra recién guardada; sin esos datos el detalle queda como siempre.
  const guardada = $derived(compraGuardada.actual?.id === id ? compraGuardada.actual : null)
  const alertas = $derived(guardada?.alertasCosto.filter(alertaVisible) ?? [])
  let cerrarExito = $state(false)
  let cerrarFoto = $state(false)
  let cerrarSinAlertas = $state(false)

  function cantidadDe(productoId: number, milesimas: number): string {
    const t = formatearCantidadEntera(milesimas)
    return guardada?.pesables.includes(productoId) === true && !t.endsWith('kg') ? `${t} kg` : t
  }

  const proveedor = $derived(compra ? (proveedores.find((p) => p.id === compra?.proveedorId)?.nombre ?? 'Compra') : 'Compra')

  // Pedido contra lo recibido (HU-14): con `pedidoId`, siempre, también al abrir la compra después. Si no carga, la
  // compra se ve igual (RF-43: la comparación nunca bloquea la compra).
  let comparacion = $state<Comparacion | null>(null)
  let falloComparacion = $state(false)
  let avisoPedido = $state<string | null>(null)
  let modalRecibir = $state(false)
  let ocupado = $state(false)
  let consulta = 0
  const tipos = $derived(new Map<number, TipoReposicion>((guardada?.pesables ?? []).map((pid) => [pid, 'PESABLE'])))

  async function cargarComparacion(pedidoId: number): Promise<void> {
    const mia = ++consulta
    falloComparacion = false
    try {
      const c = await agendaApi.comparacion(pedidoId)
      if (mia === consulta) comparacion = c
    } catch {
      if (mia === consulta) {
        comparacion = null
        falloComparacion = true
      }
    }
  }

  async function recibir(): Promise<void> {
    if (ocupado || compra?.pedidoId == null) return
    const pedidoId = compra.pedidoId
    ocupado = true
    avisoPedido = null
    try {
      await agendaApi.recibido(pedidoId)
    } catch (e) {
      if (e instanceof ErrorApi && accionErrorPedido(e.codigo) === 'recargar') avisoPedido = e.message
      else avisoPedido = mensajeError(e)
    } finally {
      modalRecibir = false
      ocupado = false
    }
    await cargarComparacion(pedidoId)
  }

  /** Recién guardada y sin faltantes: el pedido se cierra solo. Si falta algo, queda abierto con «Recibido». */
  let pedidoCerrado = $state(false)
  async function cerrarSiLlegoTodo(): Promise<void> {
    if (guardada === null || comparacion?.estado !== 'ENVIADO' || textoFaltantes(comparacion.renglones) !== null) return
    await recibir()
    pedidoCerrado = avisoPedido === null
  }

  // Anular o corregir una compra mal cargada (propuesta 0067). «Corregir» anula esta y abre otra con los mismos datos.
  let confirmando = $state<'anular' | 'corregir' | null>(null)
  let anulando = $state(false)

  function pedirCorregir(): void {
    error = null
    // Antes de anular nada: la compra a medio cargar no se pisa.
    if (compraEnCurso.borrador.lineas.length > 0) {
      error = 'Tenés otra compra a medio cargar. Guardala o descartala y volvé a corregir esta.'
      return
    }
    confirmando = 'corregir'
  }

  async function anular(): Promise<void> {
    if (anulando || compra === null || confirmando === null) return
    const corregir = confirmando === 'corregir'
    anulando = true
    error = null
    try {
      // Los datos de la nueva se arman antes de anular: si eso falla, la compra queda como estaba.
      const nueva = corregir ? await compraParaCorregir(compra, productosApi, hoyAR()) : null
      const anulada = await comprasApi.anular(compra.id)
      olvidarCompraGuardada()
      void pagosAvisos.cargar()
      if (nueva !== null) {
        precargarCompra(nueva)
        irA(hrefGestion('compras', 'nueva'))
        return
      }
      compra = anulada
    } catch (e) {
      error = mensajeError(e)
    } finally {
      confirmando = null
      anulando = false
    }
  }

  onMount(() => {
    comprasApi.ver(id).then(
      (c) => {
        compra = c
        if (c.pedidoId !== null) void cargarComparacion(c.pedidoId).then(cerrarSiLlegoTodo)
      },
      (e) => (error = mensajeError(e)),
    )
  })
</script>

<CabeceraGestion titulo={proveedor} subtitulo={compra ? subtituloDetalle(compra) : undefined}>
  {#snippet acciones()}
    {#if guardada !== null}
      {#if guardada.origen === 'boleta'}
        <a class="boton-gestion" data-testid="leer-otra-boleta" href={hrefGestion('compras', 'boleta')} onclick={olvidarCompraGuardada}>Leer otra boleta</a>
      {:else}
        <a class="boton-gestion" data-testid="cargar-otra" href={hrefGestion('compras', 'nueva')} onclick={olvidarCompraGuardada}>Cargar otra</a>
      {/if}
    {/if}
    {#if compra !== null && !compra.anulada}
      <button type="button" class="boton-gestion" data-testid="compra-corregir" disabled={anulando} onclick={pedirCorregir}>Corregir</button>
      <MenuMas
        soloIcono
        texto="Más acciones: anular la compra"
        testid="compra-mas"
        items={[{ id: 'anular', texto: 'Anular compra', peligro: true, deshabilitado: anulando, onElegir: () => (confirmando = 'anular'), testid: 'compra-anular' }]}
      />
    {/if}
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="compras" />

{#if guardada !== null}
  {#if guardada.avisoFoto !== null && guardada.avisoFoto !== ''}
    {#if !cerrarFoto}
      <AvisoGestion tono="aviso" texto={guardada.avisoFoto} testid="aviso-foto" onCerrar={() => (cerrarFoto = true)} />
    {/if}
  {:else if !cerrarExito}
    <AvisoGestion tono="exito" texto={pedidoCerrado ? 'Compra guardada. El pedido llegó completo y quedó como recibido.' : 'Compra guardada.'} testid="compra-guardada-aviso" onCerrar={() => (cerrarExito = true)} />
  {/if}
  {#if guardada.avisoRecordar}
    <AvisoGestion tono="aviso" texto={guardada.avisoRecordar} testid="aviso-recordar" />
  {/if}
  <AvisoOfertasBajoPiso />
  {#if guardada.alertasNoDisponibles && !cerrarSinAlertas}
    <AvisoGestion tono="aviso" texto="No se pudieron mostrar las alertas de costo." testid="alertas-no-disponibles" onCerrar={() => (cerrarSinAlertas = true)} />
  {/if}
{/if}

{#if compra?.anulada}
  <AvisoGestion tono="aviso" texto="Esta compra está anulada: no suma en los totales." testid="compra-anulada" />
{/if}

{#if error}
  <AvisoGestion tono="error" texto={error} />
{/if}

{#if compra}
  <div class="flex min-h-0 flex-1 flex-col gap-[1em]" data-testid="compra-detalle">
    {#if alertas.length > 0}
      <AlertasCosto
        compraId={id}
        {comprasApi}
        {alertas}
        nombreDe={(pid) => compra?.items.find((i) => i.productoId === pid)?.descripcion ?? 'Producto'}
        pesables={guardada?.pesables ?? []}
        yaAplicados={guardada?.preciosAplicados ?? []}
        alAplicados={(ps) => anotarPreciosAplicados(id, ps)}
      />
    {/if}
    {#if compra.pedidoId !== null}
      <section class="flex shrink-0 flex-col gap-[0.625em] leading-[normal]" data-testid="compra-pedido-seccion" aria-label="Pedido contra lo recibido">
        {#if avisoPedido}
          <AvisoGestion tono="aviso" texto={avisoPedido} testid="compra-pedido-aviso" onCerrar={() => (avisoPedido = null)} />
        {/if}
        {#if comparacion}
          {@const cmp = comparacion}
          <div class="flex min-h-[2.75em] items-center gap-[0.75em]">
            <h2 class="etiqueta-campo m-0">Pedido del {diaMesDeInstante(cmp.enviadoEn ?? '')} contra lo recibido</h2>
            {#if cmp.estado === 'RECIBIDO'}
              <Insignia tono="exito" texto="✓ Recibido" testid="compra-pedido-estado" />
            {:else if cmp.estado === 'ANULADO'}
              <Insignia tono="neutra" texto="Anulado" testid="compra-pedido-estado" />
            {:else}
              <Insignia tono="exito" texto="✓ Enviado" testid="compra-pedido-estado" />
            {/if}
            <span class="flex-1"></span>
            {#if cmp.estado === 'ENVIADO'}
              <button type="button" class="boton-fila" disabled={ocupado} data-testid="compra-pedido-recibido" onclick={() => (modalRecibir = true)}>Recibido</button>
            {/if}
          </div>
          <ComparacionPedido comparacion={cmp} {tipos} />
        {:else if falloComparacion}
          <div class="flex min-h-[2.75em] items-center gap-[0.75em]">
            <h2 class="etiqueta-campo m-0">Pedido contra lo recibido</h2>
          </div>
          <!-- Aviso de error con «Reintentar» (dibujo CompraGuardadaPedidoNoCarga). -->
          <AvisoGestion tono="error" texto="Algo falló. Probá de nuevo." testid="compra-pedido-no-carga">
            {#snippet accion()}
              <button type="button" class="boton-fila border-current! font-bold text-inherit!" data-testid="compra-pedido-reintentar" onclick={() => compra?.pedidoId != null && void cargarComparacion(compra.pedidoId)}>Reintentar</button>
            {/snippet}
          </AvisoGestion>
        {/if}
      </section>
    {/if}
    <TablaGestion
      columnas={COLUMNAS}
      encabezados={[{ texto: 'Producto' }, { texto: 'Cantidad', alinear: 'derecha' }, { texto: 'Costo unitario', alinear: 'derecha' }, { texto: 'Importe', alinear: 'derecha' }]}
      etiqueta="Productos de la compra"
    >
      {#each compra.items as it (it.productoId)}
        <FilaGestion columnas={COLUMNAS} testid="compra-detalle-linea">
          <span role="cell" class="celda-gestion">{it.descripcion}</span>
          <span role="cell" class="celda-gestion text-right"
            >{cantidadDe(it.productoId, it.cantidadMilesimas)}{it.unidadesPorPack > 1 ? ` (packs de ${it.unidadesPorPack})` : ''}</span
          >
          <span role="cell" class="celda-gestion text-right">{formatearPantalla(it.costoUnitarioCentavos)}</span>
          <span role="cell" class="celda-gestion text-right">{formatearPantalla(importeLinea(it.costoUnitarioCentavos, it.cantidadMilesimas))}</span>
        </FilaGestion>
      {/each}
    </TablaGestion>
    <div class="flex shrink-0 items-baseline justify-end gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]">
      {#if compra.pago != null && !compra.anulada}
        {@const pago = textoPagoCompra(compra.pago, hoyAR())}
        <span class="mr-auto flex items-baseline gap-[0.625em]" data-testid="compra-detalle-pago">
          <span class="font-bold">Pago</span>
          <span class={pago.tono === 'vencida' ? 'font-bold text-aviso-texto' : 'text-tinta-2'}>{pago.texto}</span>
          {#if compra.pago.estado === 'PENDIENTE'}
            <a class="text-[0.9375em] text-tinta-2 underline" href={hrefGestion('compras', 'reposicion', 'agenda')}>ver agenda de pagos</a>
          {/if}
        </span>
      {/if}
      <span class="text-[1.0625em] text-tinta-2">Total</span>
      <span class="text-[1.875em] font-extrabold tabular-nums" data-testid="compra-detalle-total">{formatearPantalla(compra.totalCentavos)}</span>
    </div>
  </div>
{/if}

{#if confirmando !== null}
  <ModalConfirmarSimple
    titulo={confirmando === 'corregir' ? '¿Corregir esta compra?' : '¿Anular esta compra?'}
    texto={confirmando === 'corregir' ? 'Se anula esta y se abre otra con los mismos datos, para que la corrijas y la guardes.' : 'No se puede deshacer.'}
    detalle="Los costos que cambió vuelven a los de antes, salvo que después los hayas cambiado de nuevo. Se saca el stock que sumó y se anula su pago pendiente. Los precios de venta no cambian{compra?.pago?.estado === 'PAGADA' ? ', y lo que ya pagaste queda como está' : ''}."
    verbo={anulando ? 'Un momento…' : confirmando === 'corregir' ? 'Anular y corregir' : 'Anular compra'}
    peligro
    ocupado={anulando}
    alConfirmar={() => void anular()}
    alCerrar={() => (confirmando = null)}
    testid="compra-anular-modal"
  />
{/if}

{#if modalRecibir}
  <ModalCerrarPedido modo="recibir" faltantes={comparacion ? textoFaltantes(comparacion.renglones) : null} {ocupado} alConfirmar={() => void recibir()} alCerrar={() => (modalRecibir = false)} />
{/if}
