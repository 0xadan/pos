<script lang="ts">
  // Detalle de una compra (RF-65; lienzo «desde cero» Q-Detalle): subpantalla #/compras/<id> con el proveedor y la
  // factura de título, los precios para revisar y lo que llegó a la izquierda, y el resumen a la derecha. Los importes de cada
  // línea son vista previa con la misma aritmética entera que el backend; el total es el que guardó el backend.
  // Recién guardada (T-PC5-09, tandas 3 y 4; BoletaGuardada*, CompraGuardadaAlertas): suma el aviso de éxito (o el de la
  // foto), las alertas de costo y «kg» en los pesables, mientras se vuelva a la misma compra sin pasar por la lista.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import type { ClienteAgenda, ComparacionPedido as Comparacion, RenglonComparacion } from '../../lib/agendaApi'
  import { accionErrorPedido, diaMesDeInstante, insigniaComparacion, textoCambioPedido, textoFaltantes, textoOpcionPedido } from '../../lib/agendaVista'
  import type { ClienteProductos } from '../../lib/productosApi'
  import { compraParaCorregir } from '../../lib/compraPrecargada'
  import { crearClienteCostoImpuestos } from '../../lib/costoImpuestos'
  import { api } from '../../stores/sesion.svelte'
  import { irA } from '../../stores/ruta.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import type { CambioPedidoCompra, ClienteCompras, Compra } from '../../lib/comprasApi'
  import type { ClienteReposicion, TipoReposicion } from '../../lib/reposicionApi'
  import { textoCantidad } from '../../lib/reposicionVista'
  import { textoPagoCompra } from '../../lib/comprasVista'
  import { fechaCorta, fechaDMHoraSinCero, hoyAR } from '../../lib/fechaAR'
  import ModalCambiarPedido from './ModalCambiarPedido.svelte'
  import ModalCerrarPedido from './reposicion/ModalCerrarPedido.svelte'
  import { formatearCantidadEntera, formatearPantalla, importeLinea, formatearRestado } from '../../lib/dinero'
  import { alertaVisible, hayPrecioParaRevisar } from '../../lib/costoVista'
  import { hrefGestion } from '../../lib/gestion'
  import type { FichaProveedor } from '../../lib/proveedores'
  import ComprasTabs from './ComprasTabs.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import { anotarPreciosAplicados, compraEnCurso, compraGuardada, olvidarCompraGuardada, precargarCompra } from '../../stores/compra.svelte'
  import { pagosAvisos } from '../../stores/pagosAvisos.svelte'
  import AlertasCosto from './AlertasCosto.svelte'
  import AvisoOfertasBajoPiso from './AvisoOfertasBajoPiso.svelte'

  interface Props {
    id: number
    comprasApi: ClienteCompras
    proveedores: FichaProveedor[]
    productosApi: Pick<ClienteProductos, 'ver'>
    agendaApi: Pick<ClienteAgenda, 'comparacion' | 'recibido'>
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
  }
  let { id, comprasApi, proveedores, productosApi, agendaApi, reposicionApi }: Props = $props()

  let compra = $state<Compra | null>(null)
  let error = $state<string | null>(null)

  // Solo si es la compra recién guardada; sin esos datos el detalle queda como siempre.
  const guardada = $derived(compraGuardada.actual?.id === id ? compraGuardada.actual : null)
  const alertas = $derived(guardada?.alertasCosto.filter((r) => alertaVisible(r) && hayPrecioParaRevisar(r)) ?? [])
  let cerrarExito = $state(false)
  let cerrarFoto = $state(false)
  let cerrarSinAlertas = $state(false)

  function cantidadDe(productoId: number, milesimas: number): string {
    const t = formatearCantidadEntera(milesimas)
    return guardada?.pesables.includes(productoId) === true && !t.endsWith('kg') ? `${t} kg` : t
  }

  let dejarPrecios = $state(false)
  const COLUMNAS_ITEMS: readonly ColumnaTabla[] = [
    { id: 'producto', titulo: 'Producto' },
    { id: 'cantidad', titulo: 'Cantidad', ancho: 150, derecha: true },
    { id: 'costo', titulo: 'Costo por unidad', ancho: 120, derecha: true },
    { id: 'importe', titulo: 'Importe', ancho: 100, derecha: true },
  ]
  const COLUMNAS_PEDIDO: readonly ColumnaTabla[] = [
    { id: 'producto', titulo: 'Producto' },
    { id: 'pediste', titulo: 'Pediste', ancho: 80, derecha: true },
    { id: 'llego', titulo: 'Llegó', ancho: 200 },
    { id: 'costo', titulo: 'Costo por unidad', ancho: 120, derecha: true },
    { id: 'importe', titulo: 'Importe', ancho: 100, derecha: true },
  ]
  const ROTULO = 'm-0 border-b border-linea pb-1 text-detalle font-bold text-azul'

  /** «IVA 21 %» solo si el importe lo confirma (centavos de redondeo por renglón); si hay varias tasas, «IVA». */
  function rotuloIva(c: Compra): string {
    const { subtotalCentavos: sub, ivaCentavos: iva } = c
    if (sub === undefined || iva === undefined) return 'IVA'
    const margen = 100 * Math.max(1, c.items.length)
    if (Math.abs(iva * 100 - sub * 21) <= margen * 2) return 'IVA 21 %'
    if (Math.abs(iva * 1000 - sub * 105) <= margen * 20) return 'IVA 10,5 %'
    return 'IVA'
  }

  const momento = (instante: string): string => fechaDMHoraSinCero(new Date(instante))
  // El costo y el importe que se ven son los de la boleta, sin impuestos, si la compra los sumó aparte (RF-92).
  type Item = Compra['items'][number]
  const costoDe = (it: Item): number => it.costoNetoUnitarioCentavos ?? it.costoUnitarioCentavos
  const importeDe = (it: Item): number => it.importeNetoCentavos ?? importeLinea(it.costoUnitarioCentavos, it.cantidadMilesimas)

  /** Solo los renglones que tienen un dato: una compra sin impuestos no muestra «Subtotal», «IVA» ni «Percepciones». */
  function resumen(c: Compra): { rotulo: string; valor: string }[] {
    const cargada = [c.usuarioNombre, c.cargadaEn === undefined ? undefined : momento(c.cargadaEn)].filter((t) => t !== undefined).join(' · ')
    const filas = cargada === '' ? [] : [{ rotulo: 'Cargada por', valor: cargada }]
    const importes: [string, number | undefined][] = [
      ['Subtotal', c.subtotalCentavos],
      [rotuloIva(c), c.ivaCentavos],
      ['Percepciones', c.percepcionesCentavos],
    ]
    for (const [rotulo, centavos] of importes) if (centavos !== undefined) filas.push({ rotulo, valor: formatearPantalla(centavos) })
    // T-NUE-99: el backend ya reparte el IVA y las percepciones después de la bonificación; la fila solo la informa.
    if (c.descuentoCentavos !== undefined) filas.push({ rotulo: 'Descuento (ya restado)', valor: formatearRestado(c.descuentoCentavos) })
    return filas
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
  const tipoDe = (pid: number): TipoReposicion => tipos.get(pid) ?? 'NORMAL'
  const itemDe = (pid: number) => compra?.items.find((i) => i.productoId === pid)
  // Con una sola compra del pedido, lo que llegó es esta compra: va en una sola tabla con sus costos. Con varias, la
  // comparación (acumulada) va aparte de los productos de esta.
  const unida = $derived(comparacion !== null && comparacion.compras.length <= 1)

  /** «48 u.»; el pesable ya lleva kg o g (lámina Q-Detalle). */
  const enUnidades = (m: number, tipo: Parameters<typeof textoCantidad>[1]): string => `${textoCantidad(m, tipo)}${tipo === 'PESABLE' ? '' : ' u.'}`

  function pedisteTexto(r: RenglonComparacion): string {
    return r.situacion === 'NO_PEDIDO' ? '—' : enUnidades(r.pedidoMilesimas, tipoDe(r.productoId))
  }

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

  // Cambiar el pedido de una compra ya guardada (RF-90, propuesta 0136). El servidor cierra y reabre los pedidos.
  let cambiandoPedido = $state(false)
  let avisoCambio = $state<string | null>(null)
  let botonCambiar = $state<HTMLElement>()
  const pedidoDeAhora = $derived(
    comparacion === null
      ? 'Sin pedido'
      : textoOpcionPedido({ enviadoEn: comparacion.enviadoEn, createdAt: '', cantidadItems: comparacion.renglones.filter((r) => r.situacion !== 'NO_PEDIDO').length }),
  )

  async function alCambiarPedido(r: CambioPedidoCompra): Promise<void> {
    cambiandoPedido = false
    compra = r.compra
    avisoCambio = textoCambioPedido(r)
    avisoPedido = null
    // «El pedido llegó completo» hablaba del pedido de antes.
    cerrarExito = true
    comparacion = null
    if (r.compra.pedidoId !== null) await cargarComparacion(r.compra.pedidoId)
    // El botón que abrió la ventana se volvió a dibujar: el foco vuelve a él.
    await tick()
    if (document.activeElement === document.body) botonCambiar?.focus()
  }

  function alEstarAnulada(mensaje: string): void {
    cambiandoPedido = false
    avisoCambio = null
    error = mensaje
    comprasApi.ver(id).then((c) => (compra = c), () => {})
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
      const nueva = corregir ? await compraParaCorregir(compra, productosApi, hoyAR(), crearClienteCostoImpuestos(api)) : null
      const anulada = await comprasApi.anular(compra.id)
      olvidarCompraGuardada()
      avisoCambio = null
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

<ComprasTabs activa="compras">
  {#snippet acciones()}
    {#if guardada !== null}
      {#if guardada.origen === 'boleta'}
        <Boton tamano="encabezado" data-testid="leer-otra-boleta" href={hrefGestion('compras', 'boleta')} onclick={olvidarCompraGuardada}>Leer otra boleta</Boton>
      {:else}
        <Boton tamano="encabezado" data-testid="cargar-otra" href={hrefGestion('compras', 'nueva')} onclick={olvidarCompraGuardada}>Cargar otra</Boton>
      {/if}
    {/if}
    <Boton tamano="encabezado" href={hrefGestion('compras')} data-testid="volver-a-compras">Volver a la lista</Boton>
  {/snippet}
</ComprasTabs>

{#if guardada !== null}
  {#if guardada.avisoFoto !== null && guardada.avisoFoto !== ''}
    {#if !cerrarFoto}
      <Aviso tipo="atencion" titulo={guardada.avisoFoto} testid="aviso-foto" onCerrar={() => (cerrarFoto = true)} class="shrink-0 text-texto" />
    {/if}
  {:else if !cerrarExito}
    <Aviso tipo="listo" titulo={pedidoCerrado ? 'Compra guardada. El pedido llegó completo y quedó como recibido.' : 'Compra guardada.'} testid="compra-guardada-aviso" onCerrar={() => (cerrarExito = true)} class="shrink-0 text-texto" />
  {/if}
  {#if guardada.avisoRecordar}
    <Aviso tipo="atencion" titulo={guardada.avisoRecordar} testid="aviso-recordar" class="shrink-0 text-texto" />
  {/if}
  {#if guardada.avisoVence}
    <Aviso tipo="atencion" titulo={guardada.avisoVence} testid="aviso-vencimientos" class="shrink-0 text-texto" />
  {/if}
  {#if guardada.alertasNoDisponibles && !cerrarSinAlertas}
    <Aviso tipo="atencion" titulo="No se pudieron mostrar las alertas de costo." testid="alertas-no-disponibles" onCerrar={() => (cerrarSinAlertas = true)} class="shrink-0 text-texto" />
  {/if}
{/if}

{#if avisoCambio}
  <Aviso tipo="listo" titulo={avisoCambio} testid="compra-pedido-cambiado" onCerrar={() => (avisoCambio = null)} class="shrink-0 text-texto" />
{/if}

{#if compra?.anulada}
  {@const cuando = compra.anuladaEn === undefined ? '' : ` el ${momento(compra.anuladaEn).slice(0, 5)}`}
  {@const quien = compra.anuladaPor === undefined ? '' : ` por ${compra.anuladaPor}`}
  <Aviso tipo="apagado" titulo="{cuando || quien ? `Anulada${cuando}${quien}` : 'Esta compra está anulada'}: no suma en los totales." testid="compra-anulada" class="shrink-0 text-texto" />
{/if}

{#if error}
  <Aviso tipo="error" rol="alert" titulo={error} class="shrink-0 text-texto" />
{/if}

{#if compra}
  {@const c = compra}
  {@const pago = c.pago != null && !c.anulada ? textoPagoCompra(c.pago, hoyAR()) : null}
  <div class="flex min-h-0 flex-1 gap-3 text-texto max-[1279px]:flex-none max-[1279px]:flex-col" data-testid="compra-detalle">
    <Panel titulo={c.numeroComprobante ? `${proveedor} · ${c.numeroComprobante}` : proveedor} class="flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      {#snippet acciones()}
        {#if c.anulada}
          <Estado tono="apagado" texto="Anulada" />
        {:else}
          {#if pago !== null && pago.tono !== 'sin-dato'}
            <Estado tono={pago.tono === 'pagada' ? 'listo' : pago.tono === 'vencida' ? 'error' : 'atencion'} texto={pago.texto.replace(/^[✓!] /, '')} testid="compra-detalle-pago" />
          {/if}
          <Boton tamano="chico" class="h-8!" data-testid="compra-corregir" disabled={anulando} onclick={pedirCorregir}>Corregir</Boton>
          <Boton variante="peligro" tamano="chico" class="h-8!" data-testid="compra-anular" disabled={anulando} onclick={() => (confirmando = 'anular')}>Anular</Boton>
        {/if}
      {/snippet}

      {#if alertas.length > 0 && !dejarPrecios}
        <AlertasCosto
          compraId={id}
          {comprasApi}
          {alertas}
          nombreDe={(pid) => itemDe(pid)?.descripcion ?? 'Producto'}
          pesables={guardada?.pesables ?? []}
          yaAplicados={guardada?.preciosAplicados ?? []}
          alAplicados={(ps) => anotarPreciosAplicados(id, ps)}
          alDejar={() => (dejarPrecios = true)}
        />
      {/if}
      {#if guardada !== null}<AvisoOfertasBajoPiso />{/if}

      {#if c.pedidoId !== null}
        <section class="flex shrink-0 flex-col gap-2.5" data-testid="compra-pedido-seccion" aria-label="Pedido contra lo recibido">
          {#if avisoPedido}
            <Aviso tipo="atencion" titulo={avisoPedido} testid="compra-pedido-aviso" onCerrar={() => (avisoPedido = null)} />
          {/if}
          <div class="flex min-h-8 items-center gap-2 border-b border-linea pb-1">
            <h3 class="m-0 text-detalle font-bold text-azul">{comparacion ? `Lo que llegó, contra el pedido del ${diaMesDeInstante(comparacion.enviadoEn ?? '')}` : 'Pedido contra lo recibido'}</h3>
            {#if comparacion}
              <Estado
                tono={comparacion.estado === 'ANULADO' ? 'apagado' : comparacion.estado === 'RECIBIDO' ? 'listo' : 'info'}
                texto={comparacion.estado === 'RECIBIDO' ? 'Recibido' : comparacion.estado === 'ANULADO' ? 'Anulado' : 'Enviado'}
                testid="compra-pedido-estado"
              />
              {#if !c.anulada}
                <Boton tamano="renglon" disabled={ocupado} data-testid="compra-cambiar-pedido" bind:elemento={botonCambiar} onclick={() => (cambiandoPedido = true)}>Cambiar pedido</Boton>
              {/if}
              <span class="flex-1"></span>
              {#if comparacion.estado === 'ENVIADO'}
                <Boton tamano="renglon" disabled={ocupado} data-testid="compra-pedido-recibido" onclick={() => (modalRecibir = true)}>Recibido</Boton>
              {/if}
            {/if}
          </div>
          {#if comparacion}
            {@const cmp = comparacion}
            <Tabla
              class="shrink-0 [&_table]:min-w-150"
              columnas={unida ? COLUMNAS_PEDIDO : COLUMNAS_PEDIDO.filter((x) => x.id !== 'costo' && x.id !== 'importe')}
              filas={cmp.renglones}
              clave={(r) => r.productoId}
              etiqueta="Pedido contra lo recibido"
              testid="pedido-comparacion"
              testidFila={() => 'comparacion-renglon'}
            >
              {#snippet celda(r, col)}
                {@const it = itemDe(r.productoId)}
                {#if col.id === 'producto'}
                  {r.descripcion}
                {:else if col.id === 'pediste'}
                  {pedisteTexto(r)}
                {:else if col.id === 'llego'}
                  {@const ins = insigniaComparacion(r, tipoDe(r.productoId))}
                  {@const llegado = enUnidades(r.recibidoMilesimas, tipoDe(r.productoId))}
                  {#if r.situacion === 'COMPLETO'}
                    {llegado}
                  {:else}
                    <Estado tono={ins.tono === 'error' ? 'error' : ins.tono === 'aviso' ? 'atencion' : 'info'} texto="{llegado} · {ins.texto.replace(/^[✓!✕] /, '').replace(/^Faltan/, 'faltan')}" />
                  {/if}
                {:else if col.id === 'costo'}
                  {it ? formatearPantalla(costoDe(it)) : '—'}
                {:else}
                  {it ? formatearPantalla(importeDe(it)) : '—'}
                {/if}
              {/snippet}
            </Tabla>
          {:else if falloComparacion}
            <Aviso
              tipo="error"
              titulo="Algo falló. Probá de nuevo."
              testid="compra-pedido-no-carga"
              accion={{ texto: 'Reintentar', testid: 'compra-pedido-reintentar', onclick: () => c.pedidoId != null && void cargarComparacion(c.pedidoId) }}
            />
          {/if}
        </section>
      {:else if !c.anulada}
        <section class="flex min-h-8 shrink-0 items-center gap-2 border-b border-linea pb-1" data-testid="compra-sin-pedido" aria-label="Pedido de la compra">
          <h3 class="m-0 text-detalle font-bold text-azul">Sin pedido</h3>
          <Boton tamano="renglon" data-testid="compra-elegir-pedido" bind:elemento={botonCambiar} onclick={() => (cambiandoPedido = true)}>Elegir pedido</Boton>
        </section>
      {/if}

      {#if !unida}
        <h3 class={ROTULO}>Productos</h3>
        <Tabla
          altoFila={40}
          class="shrink-0 [&_table]:min-w-130"
          columnas={COLUMNAS_ITEMS}
          filas={c.items}
          clave={(it) => it.productoId}
          etiqueta="Productos de la compra"
          testidFila={() => 'compra-detalle-linea'}
        >
          {#snippet celda(it, col)}
            {#if col.id === 'producto'}
              {it.descripcion}
            {:else if col.id === 'cantidad'}
              {cantidadDe(it.productoId, it.cantidadMilesimas)}{it.unidadesPorPack > 1 ? ` (packs de ${it.unidadesPorPack})` : ''}
            {:else if col.id === 'costo'}
              {formatearPantalla(costoDe(it))}
            {:else}
              {formatearPantalla(importeDe(it))}
            {/if}
          {/snippet}
        </Tabla>
      {/if}
    </Panel>

    <Panel titulo="Resumen" class="w-90 shrink-0 max-[1365px]:w-72 max-[1279px]:w-full" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
      <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
          <dt>Fecha</dt>
          <dd class="m-0 font-bold">{fechaCorta(c.fecha)}</dd>
        </div>
        {#each resumen(c) as r (r.rotulo)}
          <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
            <dt>{r.rotulo}</dt>
            <dd class="m-0 text-right font-bold">{r.valor}</dd>
          </div>
        {/each}
        <div class="flex min-h-7.5 items-center justify-between gap-2 px-2.5 font-bold">
          <dt>Total</dt>
          <dd class="m-0" data-testid="compra-detalle-total">{formatearPantalla(c.totalCentavos)}</dd>
        </div>
      </dl>
      {#if !c.anulada && c.pago?.estado === 'PENDIENTE'}
        <Boton tamano="codigo" class="w-full" href={hrefGestion('compras', 'reposicion', 'agenda')}>Anotar el pago</Boton>
      {/if}
    </Panel>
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

{#if cambiandoPedido && compra}
  <ModalCambiarPedido
    {compra}
    ahora={pedidoDeAhora}
    {comprasApi}
    {reposicionApi}
    alCambiar={(r) => void alCambiarPedido(r)}
    alAnulada={alEstarAnulada}
    alCerrar={() => (cambiandoPedido = false)}
  />
{/if}

{#if modalRecibir}
  <ModalCerrarPedido modo="recibir" faltantes={comparacion ? textoFaltantes(comparacion.renglones) : null} {ocupado} alConfirmar={() => void recibir()} alCerrar={() => (modalRecibir = false)} />
{/if}
