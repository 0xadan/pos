<script lang="ts">
  // Ficha del proveedor en el panel de la derecha de Proveedores (lienzo «desde cero» Q-Proveedores; RF-66, RF-92).
  // Cabecera: «Armar un pedido», «Cargar una compra» y, si algo cambió, «Guardar». Abajo, a la izquierda los datos y lo
  // que le comprás; a la derecha cuánto le debés, las últimas compras y el total por mes. Al final, dar de baja o
  // reactivar. «nuevo»: «Cancelar» y «Guardar proveedor». «Pedido mínimo» se guarda aparte (PUT …/pedido-minimo) y
  // «Lo que le comprás» sale de las compras cargadas.
  import { onMount } from 'svelte'
  import type { ClienteCompras, Compra } from '../../lib/comprasApi'
  import { otrosPbDeTexto, type EstadoCosto } from '../../lib/costoImpuestos'
  import { formatearPantalla } from '../../lib/dinero'
  import { pbAEntrada } from '../../lib/formProducto'
  import { hrefGestion } from '../../lib/gestion'
  import type { ProductoDeProveedor } from '../../lib/proveedores'
  import { hoyAR } from './fecha'
  import { MENSAJE_OTROS, ubicarErrorProveedor } from '../../lib/impuestosBoleta'
  import { compraDeProveedor } from '../../lib/compraPrecargada'
  import { puedeSumarImpuestos } from '../../lib/formProducto'
  import { precargarCompra } from '../../stores/compra.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { fechaDiaMes, resumenCompras } from '../../lib/comprasVista'
  import { ultimasCompras } from '../../lib/proveedorFicha'
  import { PREFERENCIA_IMPUESTOS_DEFECTO, type ClienteProveedoresABM, type DatosProveedor, type FichaProveedor } from '../../lib/proveedores'
  import { centavosDePedidoMinimo, stockProductoDeProveedor, textoPedidoMinimo, type DeudaProveedor } from '../../lib/proveedoresVista'
  import { irA } from '../../stores/ruta.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import { mensajeError } from './errores'
  import SelectorImpuestosProveedor from './SelectorImpuestosProveedor.svelte'

  interface Props {
    /** null: alta. */
    proveedor: FichaProveedor | null
    deuda?: DeudaProveedor
    proveedoresApi: ClienteProveedoresABM
    comprasApi: ClienteCompras
    /** Guardó (alta o cambios): la pantalla recarga la lista. */
    alGuardar: (nuevo: boolean) => void
    /** Dio de baja o reactivó (`activo`: cómo quedó). */
    alCambiarBaja: (activo: boolean) => void
    /** «Armar pedido»: la pantalla lo resuelve con el pedido del proveedor. */
    alArmarPedido: () => void
    armando?: boolean
  }
  let { proveedor, deuda, proveedoresApi, comprasApi, alGuardar, alCambiarBaja, alArmarPedido, armando = false }: Props = $props()

  // La pantalla re-crea el panel con `{#key}` al cambiar de proveedor: se lee al montar.
  // svelte-ignore state_referenced_locally
  const id = proveedor?.id ?? null
  // svelte-ignore state_referenced_locally
  let campos = $state<DatosProveedor>({
    nombre: proveedor?.nombre ?? '',
    cuit: proveedor?.cuit ?? null,
    telefono: proveedor?.telefono ?? null,
    contacto: proveedor?.contacto ?? null,
    diasVisita: proveedor?.diasVisita ?? null,
    notas: proveedor?.notas ?? null,
  })
  // svelte-ignore state_referenced_locally
  let costo = $state<EstadoCosto>({
    modo: proveedor?.costoSinImpuestos ? 'SUMAR' : 'FINAL',
    ivaPb: proveedor?.ivaPb ?? PREFERENCIA_IMPUESTOS_DEFECTO.ivaPb,
    otros: pbAEntrada(proveedor?.otrosImpuestosPb ?? 0),
    neto: '',
  })
  // svelte-ignore state_referenced_locally
  // El «$» lo pone la unidad del campo.
  const minimoInicial = textoPedidoMinimo(proveedor?.pedidoMinimoCentavos ?? null).replace('$', '')
  let minimo = $state(minimoInicial)
  const hoy = hoyAR()
  // svelte-ignore state_referenced_locally
  const inicial = JSON.stringify([campos, costo.modo, costo.ivaPb, costo.otros])
  const cambiado = $derived(JSON.stringify([campos, costo.modo, costo.ivaPb, costo.otros]) !== inicial || minimo !== minimoInicial)

  let compras = $state<Compra[]>([])
  let errorCompras = $state<string | null>(null)
  let cargandoCompras = $state(id !== null)
  let productos = $state<ProductoDeProveedor[]>([])
  let avisoProductos = $state<string | null>(null)
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let origenImpuestos = $state(false)
  const ubicado = $derived(ubicarErrorProveedor(error, origenImpuestos))
  const vivas = $derived(compras.filter((c) => !c.anulada))
  let verTodas = $state(false)
  const ultimas = $derived(ultimasCompras(vivas, verTodas ? vivas.length : 6))
  const FILAS_PRODUCTOS = 9
  let verProductos = $state(false)
  const productosVisibles = $derived(verProductos ? productos : productos.slice(0, FILAS_PRODUCTOS))

  const mesDe = (anio: number, mes: number): string => `${anio}-${String(mes).padStart(2, '0')}`
  const anio = Number(hoy.slice(0, 4))
  const mes = Number(hoy.slice(5, 7))
  const anterior = mes === 1 ? mesDe(anio - 1, 12) : mesDe(anio, mes - 1)
  const nombreMesAnterior = new Intl.DateTimeFormat('es-AR', { month: 'long', timeZone: 'UTC' }).format(new Date(`${anterior}-01T12:00:00Z`))
  const totalDe = (prefijo: string): number => resumenCompras(vivas.filter((c) => c.fecha.startsWith(prefijo))).totalCentavos

  const COLUMNAS_PRODUCTOS: readonly ColumnaTabla[] = [
    { id: 'producto', titulo: 'Producto' },
    { id: 'costo', titulo: 'Último costo', ancho: 100, derecha: true },
    { id: 'fecha', titulo: 'Última compra', ancho: 110 },
  ]
  const COLUMNAS_COMPRAS: readonly ColumnaTabla[] = [
    { id: 'fecha', titulo: 'Fecha', ancho: 60 },
    { id: 'factura', titulo: 'Factura' },
    { id: 'total', titulo: 'Total', ancho: 100, derecha: true },
  ]
  const BLOQUE = 'm-0 border-b border-linea pb-1 text-detalle font-bold text-azul'

  async function cargar(): Promise<void> {
    if (id === null) return
    try {
      compras = await comprasApi.listar({ proveedorId: id })
    } catch (e) {
      errorCompras = mensajeError(e)
    } finally {
      cargandoCompras = false
    }
    try {
      productos = await proveedoresApi.productos(id)
    } catch (e) {
      avisoProductos = mensajeError(e)
    }
  }

  async function guardar(ev?: SubmitEvent): Promise<void> {
    ev?.preventDefault()
    if (ocupado) return
    error = null
    origenImpuestos = false
    const otros = otrosPbDeTexto(costo.otros)
    if (costo.modo === 'SUMAR' && (otros === null || otros > 10_000)) {
      origenImpuestos = true
      error = MENSAJE_OTROS
      return
    }
    const min = centavosDePedidoMinimo(minimo)
    if (min === undefined) {
      error = 'El pedido mínimo tiene que ser un importe en pesos.'
      return
    }
    ocupado = true
    try {
      await proveedoresApi.guardar(id, {
        ...campos,
        impuestos: { costoSinImpuestos: costo.modo === 'SUMAR', ivaPb: costo.ivaPb, otrosImpuestosPb: otros ?? 0 },
      })
      if (id !== null && minimo !== minimoInicial) {
        try {
          await proveedoresApi.guardarPedidoMinimo(id, min)
        } catch (e) {
          // El proveedor ya quedó guardado: solo se avisa del mínimo.
          error = `Pedido mínimo: ${mensajeError(e)}`
          ocupado = false
          return
        }
      }
      guardado = true
      alGuardar(id === null)
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  function cargarCompra(): void {
    if (proveedor === null) return
    precargarCompra(compraDeProveedor(proveedor, puedeSumarImpuestos(operador.estado.rol), hoy))
    irA(hrefGestion('compras', 'nueva'))
  }

  /** Deja la ficha como estaba guardada. */
  function descartar(): void {
    campos = { nombre: proveedor?.nombre ?? '', cuit: proveedor?.cuit ?? null, telefono: proveedor?.telefono ?? null, contacto: proveedor?.contacto ?? null, diasVisita: proveedor?.diasVisita ?? null, notas: proveedor?.notas ?? null }
    costo = { modo: proveedor?.costoSinImpuestos ? 'SUMAR' : 'FINAL', ivaPb: proveedor?.ivaPb ?? PREFERENCIA_IMPUESTOS_DEFECTO.ivaPb, otros: pbAEntrada(proveedor?.otrosImpuestosPb ?? 0), neto: '' }
    minimo = minimoInicial
    error = null
  }

  // Dar de baja se confirma (deja de aparecer al cargar compras y pedidos); reactivar no.
  let confirmandoBaja = $state(false)

  async function bajaOReactivar(): Promise<void> {
    if (ocupado || id === null || proveedor === null) return
    ocupado = true
    error = null
    try {
      await (proveedor.activo ? proveedoresApi.baja(id) : proveedoresApi.reactivar(id))
      confirmandoBaja = false
      alCambiarBaja(!proveedor.activo)
    } catch (e) {
      confirmandoBaja = false
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }

  // Salir con cambios (otra fila, otra pantalla, Esc) pregunta antes. Recién guardado o guardando, no.
  let guardado = false
  onMount(() => {
    void cargar()
    return anotarSinGuardar(() => cambiado && !guardado)
  })
</script>

<Panel
  titulo={id === null ? 'Proveedor nuevo' : campos.nombre || proveedor?.nombre || 'Proveedor'}
  testid="ficha-proveedor"
  class="flex-1"
  claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3"
>
  {#snippet acciones()}
    {#if id === null}
      <Boton tamano="chico" class="h-8!" href={hrefGestion('compras', 'proveedores')} data-testid="proveedor-cancelar">Cancelar</Boton>
      <Boton type="submit" form="form-proveedor" variante="principal" tamano="chico" class="h-8!" icono="listo" disabled={ocupado} data-testid="proveedor-guardar">{ocupado ? 'Guardando…' : 'Guardar proveedor'}</Boton>
    {:else}
      {#if proveedor?.activo}
        <Boton tamano="chico" class="h-8!" disabled={armando} data-testid="proveedor-armar-pedido" onclick={alArmarPedido}>Armar un pedido</Boton>
        <Boton tamano="chico" class="h-8!" data-testid="proveedor-cargar-compra" onclick={cargarCompra}>Cargar una compra</Boton>
      {/if}
      {#if cambiado}
        <span class="flex items-center gap-1.5 text-detalle font-bold whitespace-nowrap text-atencion max-[1365px]:hidden" role="status"
          ><span aria-hidden="true" class="size-2 rounded-full bg-atencion"></span>Cambios sin guardar</span
        >
        <Boton variante="fantasma" tamano="chico" class="h-8!" disabled={ocupado} data-testid="proveedor-descartar" onclick={descartar}>Descartar</Boton>
        <Boton type="submit" form="form-proveedor" variante="principal" tamano="chico" class="h-8!" icono="listo" disabled={ocupado} data-testid="proveedor-guardar">{ocupado ? 'Guardando…' : 'Guardar'}</Boton>
      {/if}
    {/if}
  {/snippet}

  {#if error && !ubicado.selector}
    <Aviso tipo={error.startsWith('Pedido mínimo:') ? 'atencion' : 'error'} rol="alert" titulo={error} onCerrar={() => (error = null)} testid="proveedor-error" />
  {/if}

  <div class="flex min-h-0 flex-1 gap-3.5 max-[1279px]:flex-none max-[1279px]:flex-col">
    <div class="flex min-w-0 flex-1 flex-col gap-2.5">
      <h3 class={BLOQUE}>Datos</h3>
      <form id="form-proveedor" class="flex flex-col gap-2.5" data-testid="form-proveedor" onsubmit={(ev) => void guardar(ev)}>
        <div class="flex flex-wrap items-end gap-2">
          <Campo class="min-w-40 flex-[1.6]" rotulo="Nombre" maxlength={100} placeholder="Ej.: Distribuidora Sur" bind:value={campos.nombre} />
          <Campo class="min-w-32 flex-1" rotulo="CUIT" inputmode="numeric" maxlength={13} placeholder="Solo números" value={campos.cuit ?? ''} oninput={(ev) => (campos.cuit = ev.currentTarget.value)} />
        </div>
        <div class="flex flex-wrap items-end gap-2">
          <Campo class="min-w-32 flex-1" rotulo="Contacto" maxlength={100} placeholder="Quién atiende" value={campos.contacto ?? ''} oninput={(ev) => (campos.contacto = ev.currentTarget.value)} />
          <Campo class="min-w-32 flex-1" rotulo="WhatsApp" inputmode="tel" maxlength={40} placeholder="Para mandarle el pedido" value={campos.telefono ?? ''} oninput={(ev) => (campos.telefono = ev.currentTarget.value)} />
          <Campo class="min-w-32 flex-1" rotulo="Visita" maxlength={100} placeholder="Ej.: martes y viernes" value={campos.diasVisita ?? ''} oninput={(ev) => (campos.diasVisita = ev.currentTarget.value)} />
        </div>
        <div class="flex flex-wrap items-end gap-2" data-testid="proveedor-impuestos">
          <SelectorImpuestosProveedor
            bind:estado={costo}
            error={ubicado.selector}
            alCambiar={() => {
              if (origenImpuestos) error = null
            }}
          />
          <Campo class="min-w-32 flex-1" rotulo="Pedido mínimo" unidad="$" inputmode="numeric" bind:value={minimo} />
        </div>
        <Campo rotulo="Notas" maxlength={500} value={campos.notas ?? ''} oninput={(ev) => (campos.notas = ev.currentTarget.value)} />
      </form>

      {#if id !== null}
        <h3 class={BLOQUE}>Lo que le comprás{productos.length > 0 ? ` · ${productos.length} ${productos.length === 1 ? 'producto' : 'productos'}` : ''}</h3>
        {#if avisoProductos}
          <p class="m-0 text-control font-semibold text-error" role="alert" data-testid="proveedor-productos-aviso">✕ {avisoProductos}</p>
        {:else if productos.length === 0}
          <p class="m-0 text-control text-tinta-suave" data-testid="proveedor-productos-vacio">Todavía no le cargaste compras.</p>
        {:else}
          <Tabla class="shrink-0" columnas={COLUMNAS_PRODUCTOS} filas={productosVisibles} clave={(q) => q.id} etiqueta="Productos" testid="proveedor-productos">
            {#snippet celda(q, col)}
              {#if col.id === 'producto'}
                <span class="flex min-w-0 items-center gap-2">
                  <span class="truncate">{q.nombre}</span>
                  {#if q.porTerminar}<Estado tono="atencion" texto={stockProductoDeProveedor(q.stockMilesimas)} />{/if}
                </span>
              {:else if col.id === 'costo'}
                {formatearPantalla(q.costoCentavos)}
              {:else}
                {fechaDiaMes(q.ultimaCompra, hoy)}
              {/if}
            {/snippet}
          </Tabla>
          {#if productos.length > FILAS_PRODUCTOS}
            <Boton tamano="chico" class="self-start" onclick={() => (verProductos = !verProductos)}>{verProductos ? 'Ver menos' : `Ver los ${productos.length} productos`}</Boton>
          {/if}
        {/if}
      {/if}
    </div>

    {#if id !== null}
      <div class="flex w-90 shrink-0 flex-col gap-2.5 max-[1365px]:w-72 max-[1279px]:w-full">
        <h3 class={BLOQUE}>Cuánto le debés</h3>
        <div class="flex items-end justify-between gap-2 rounded-bloque border border-linea px-3 py-2" data-testid="proveedor-deuda-texto">
          <div class="min-w-0">
            <div class="text-detalle font-bold text-tinta-suave">
              {#if deuda && deuda.cantidad > 0}
                {deuda.cantidad === 1 ? '1 pago pendiente' : `${deuda.cantidad} pagos pendientes`}{deuda.situacion === 'VENCIDO' ? ' · vencido' : ''}
              {:else}
                Sin pagos pendientes
              {/if}
            </div>
            <div class="text-precio font-black tracking-[-0.03em] whitespace-nowrap">{formatearPantalla(deuda?.pendienteCentavos ?? 0)}</div>
          </div>
          {#if deuda && deuda.cantidad > 0}<Boton tamano="chico" href={hrefGestion('compras', 'reposicion', 'agenda')}>Ver pagos</Boton>{/if}
        </div>

        <h3 class={BLOQUE}>{verTodas ? 'Compras' : 'Últimas compras'}</h3>
        {#if errorCompras}
          <p class="m-0 text-control font-semibold text-error" role="alert">✕ {errorCompras}</p>
        {:else}
          <Tabla
            class="shrink-0"
            columnas={COLUMNAS_COMPRAS}
            filas={ultimas}
            clave={(c) => c.id}
            etiqueta="Últimas compras"
            testid="ultimas-compras"
            testidFila={() => 'ultima-compra'}
            onElegir={(c) => irA(hrefGestion('compras', c.id))}
          >
            {#snippet celda(c, col)}
              {#if col.id === 'fecha'}
                {fechaDiaMes(c.fecha, hoy)}
              {:else if col.id === 'factura'}
                {c.numeroComprobante ?? 'sin factura'}
              {:else}
                {formatearPantalla(c.totalCentavos)}
              {/if}
            {/snippet}
            {#snippet vacio()}
              <p class="m-0 text-control text-tinta-suave" data-testid="ultimas-compras-vacio">{cargandoCompras ? 'Cargando…' : 'Todavía no hay compras de este proveedor.'}</p>
            {/snippet}
          </Tabla>
          {#if vivas.length > 6}
            <Boton tamano="chico" class="self-start" data-testid="proveedor-ver-todas" onclick={() => (verTodas = !verTodas)}>{verTodas ? 'Ver las últimas' : `Ver todas (${vivas.length})`}</Boton>
          {/if}
          <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
            <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5">
              <dt>Comprado este mes</dt>
              <dd class="m-0 font-bold">{formatearPantalla(totalDe(hoy.slice(0, 7)))}</dd>
            </div>
            <div class="flex min-h-7.5 items-center justify-between gap-2 px-2.5">
              <dt>Comprado en {nombreMesAnterior}</dt>
              <dd class="m-0 font-bold">{formatearPantalla(totalDe(anterior))}</dd>
            </div>
          </dl>
        {/if}
        <span class="flex-1"></span>
        <div class="flex items-center justify-between gap-2 border-t border-linea pt-2">
          {#if proveedor?.activo}
            <span class="text-detalle text-tinta-suave">No borra sus compras.</span>
            <Boton variante="peligro" data-testid="proveedor-baja" disabled={ocupado} onclick={() => (confirmandoBaja = true)}>Dar de baja el proveedor</Boton>
          {:else}
            <span class="text-detalle text-tinta-suave">Está dado de baja.</span>
            <Boton data-testid="proveedor-reactivar" disabled={ocupado} onclick={() => void bajaOReactivar()}>Reactivar el proveedor</Boton>
          {/if}
        </div>
      </div>
    {:else}
      <p class="m-0 w-90 shrink-0 self-start rounded-bloque bg-fondo p-3 text-control text-tinta-suave max-[1279px]:w-full">Cuando le cargues la primera compra, acá vas a ver lo que le comprás y cuánto le debés.</p>
    {/if}
  </div>
</Panel>

{#if confirmandoBaja}
  <ModalConfirmarSimple
    titulo="¿Dar de baja a {proveedor?.nombre ?? 'este proveedor'}?"
    texto="Deja de aparecer al cargar compras y al armar pedidos."
    detalle="Sus compras y pagos quedan guardados, y lo podés reactivar cuando quieras."
    verbo={ocupado ? 'Un momento…' : 'Dar de baja'}
    {ocupado}
    testid="proveedor-baja-confirmar"
    alCerrar={() => (confirmandoBaja = false)}
    alConfirmar={() => void bajaOReactivar()}
  />
{/if}
