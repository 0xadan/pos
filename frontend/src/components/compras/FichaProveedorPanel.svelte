<script lang="ts">
  // Ficha del proveedor en el panel de la derecha de Proveedores (lienzo 00f4, ProvFichaPanel; RF-66, RF-92). «ver»: arriba el
  // nombre y lo que se le debe (con enlace a la agenda de pagos), «Armar pedido» y «⋯» (dar de baja o reactivar); abajo los
  // datos, «Cómo pasa los precios», «Lo que le comprás» y «Últimas compras». «nuevo»: «Cancelar» y «Guardar proveedor».
  // Diferencias con el dibujo (a propósito): el nombre se edita también en «ver» y aparece «Guardar» cuando algo cambió, para
  // no perder esas dos funciones; «Cómo pasa los precios» sigue con «Otros %» (RF-92). «Pedido mínimo» se guarda aparte
  // (PUT …/pedido-minimo) y «Lo que le comprás» sale de las compras cargadas.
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
  import { fechaCorta, ultimasCompras } from '../../lib/proveedorFicha'
  import { PREFERENCIA_IMPUESTOS_DEFECTO, type ClienteProveedoresABM, type DatosProveedor, type FichaProveedor } from '../../lib/proveedores'
  import { centavosDePedidoMinimo, detalleProductoDeProveedor, stockProductoDeProveedor, subDeuda, textoPedidoMinimo, type DeudaProveedor } from '../../lib/proveedoresVista'
  import { irA } from '../../stores/ruta.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import MenuMas from '../gestion/MenuMas.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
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
  const minimoInicial = textoPedidoMinimo(proveedor?.pedidoMinimoCentavos ?? null)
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
  const ultimas = $derived(ultimasCompras(vivas, verTodas ? vivas.length : 3))
  const sub = $derived(subDeuda(deuda))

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

  const CAMPOS: Array<{ clave: 'telefono' | 'contacto' | 'diasVisita' | 'cuit'; texto: string; largo: number; indicacion: string; modo?: 'tel' | 'numeric' }> = [
    { clave: 'telefono', texto: 'Teléfono', largo: 40, indicacion: 'Para mandarle el pedido', modo: 'tel' },
    { clave: 'contacto', texto: 'Contacto', largo: 100, indicacion: 'Nombre de quien atiende' },
    { clave: 'diasVisita', texto: 'Días de visita', largo: 100, indicacion: 'Ej.: martes y viernes' },
    { clave: 'cuit', texto: 'CUIT (opcional)', largo: 13, indicacion: 'Solo números', modo: 'numeric' },
  ]

  // Salir con cambios (otra fila, otra pantalla, Esc) pregunta antes. Recién guardado o guardando, no.
  let guardado = false
  onMount(() => {
    void cargar()
    return anotarSinGuardar(() => cambiado && !guardado)
  })
</script>

<PanelFicha etiqueta="Ficha del proveedor" titulo={id === null ? 'Nuevo proveedor' : campos.nombre || proveedor?.nombre || 'Proveedor'} testid="ficha-proveedor">
  {#snippet subCustom()}
    {#if id === null}
      <p class="m-0 mt-[0.125em] truncate text-[0.875em] text-tinta-2">Solo el nombre es obligatorio.</p>
    {:else}
      <p class="num m-0 mt-[0.125em] flex min-w-0 gap-[0.375em] text-[0.875em] {sub.urgente ? 'font-bold text-aviso-texto' : 'text-tinta-2'}" data-testid="proveedor-deuda-texto">
        <span class="min-w-0 truncate">{sub.texto.replace(' · ver agenda de pagos', '')}</span>{#if deuda && deuda.cantidad > 0}
          <a class="flex-none underline underline-offset-2" href={hrefGestion('compras', 'reposicion', 'agenda')}>ver agenda</a>{/if}
      </p>
    {/if}
  {/snippet}
  {#snippet acciones()}
    {#if id === null}
      <a class="boton-gestion !h-[2.75em]" href={hrefGestion('compras', 'proveedores')} data-testid="proveedor-cancelar">Cancelar</a>
      <button type="submit" form="form-proveedor" class="boton-gestion-primario !h-[2.75em]" disabled={ocupado} data-testid="proveedor-guardar">{ocupado ? 'Guardando…' : 'Guardar proveedor'}</button>
    {:else}
      {#if cambiado}
        <button type="button" class="boton-gestion !h-[2.75em]" disabled={ocupado} data-testid="proveedor-descartar" onclick={descartar}>Descartar</button>
        <button type="submit" form="form-proveedor" class="boton-gestion-primario !h-[2.75em]" disabled={ocupado} data-testid="proveedor-guardar">{ocupado ? 'Guardando…' : 'Guardar'}</button>
      {/if}
      {#if proveedor?.activo}
        <button type="button" class="boton-gestion !h-[2.75em]" data-testid="proveedor-cargar-compra" onclick={cargarCompra}>Cargar compra</button>
        <button type="button" class="boton-gestion !h-[2.75em]" disabled={armando} data-testid="proveedor-armar-pedido" onclick={alArmarPedido}>Armar pedido</button>
      {/if}
      <MenuMas
        soloIcono
        texto={proveedor?.activo ? 'Más acciones: dar de baja' : 'Más acciones: reactivar'}
        testid="proveedor-mas"
        items={[
          proveedor?.activo
            ? { id: 'baja', texto: 'Dar de baja', peligro: true, deshabilitado: ocupado, onElegir: () => (confirmandoBaja = true), testid: 'proveedor-baja' }
            : { id: 'alta', texto: 'Reactivar', deshabilitado: ocupado, onElegir: () => void bajaOReactivar(), testid: 'proveedor-reactivar' },
        ]}
      />
    {/if}
  {/snippet}

  <div class="flex min-h-0 flex-1 flex-col gap-[0.875em] overflow-y-auto px-[1.125em] py-[0.875em]">
    {#if error && !ubicado.selector}
      <AvisoGestion tono={error.startsWith('Pedido mínimo:') ? 'aviso' : 'error'} texto={error} onCerrar={() => (error = null)} testid="proveedor-error" />
    {/if}
    <form id="form-proveedor" class="grid grid-cols-2 gap-x-[0.75em] gap-y-[0.625em]" data-testid="form-proveedor" onsubmit={(ev) => void guardar(ev)}>
      <div class="col-span-2 min-w-0">
        <CampoGestion etiqueta="Nombre" para="prov-nombre">
          <input id="prov-nombre" class="campo-gestion !h-[2.8235em]" type="text" autocomplete="off" maxlength="100" placeholder="Ej.: Distribuidora Sur" bind:value={campos.nombre} />
        </CampoGestion>
      </div>
      {#each CAMPOS as c (c.clave)}
        <CampoGestion etiqueta={c.texto} para="prov-{c.clave}">
          <input
            id="prov-{c.clave}"
            class="campo-gestion !h-[2.8235em]"
            type="text"
            inputmode={c.modo}
            autocomplete="off"
            maxlength={c.largo}
            placeholder={c.indicacion}
            value={campos[c.clave] ?? ''}
            oninput={(ev) => (campos[c.clave] = ev.currentTarget.value)}
          />
        </CampoGestion>
      {/each}
      <div class="flex min-w-0 flex-col gap-[0.25em]" data-testid="proveedor-impuestos">
        <span class="etiqueta-campo m-0" id="prov-impuestos-rotulo">Sus precios traen el IVA</span>
        <SelectorImpuestosProveedor
          parte="segmento"
          bind:estado={costo}
          alCambiar={() => {
            if (origenImpuestos) error = null
          }}
        />
      </div>
      <CampoGestion etiqueta="Pedido mínimo (opcional)" para="prov-minimo">
        <input id="prov-minimo" class="campo-gestion !h-[2.8235em]" type="text" inputmode="numeric" autocomplete="off" placeholder="$" bind:value={minimo} />
      </CampoGestion>
      <div class="min-w-0">
        <SelectorImpuestosProveedor
          parte="otros"
          bind:estado={costo}
          error={ubicado.selector}
          alCambiar={() => {
            if (origenImpuestos) error = null
          }}
        />
      </div>
      <div class="min-w-0">
        <CampoGestion etiqueta="Notas (opcional)" para="prov-notas">
          <textarea id="prov-notas" class="campo-gestion !h-[2.8235em] resize-none py-[0.5em]" maxlength="500" value={campos.notas ?? ''} oninput={(ev) => (campos.notas = ev.currentTarget.value)}></textarea>
        </CampoGestion>
      </div>
    </form>

    {#if id !== null}
      <div class="flex items-baseline gap-[0.625em]">
        <h3 class="m-0 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Lo que le comprás{productos.length > 0 ? ` · ${productos.length}` : ''}</h3>
        <span class="text-[0.8125em] text-tinta-2">En ámbar, lo que se está por terminar</span>
      </div>
      {#if avisoProductos}
        <p class="m-0 text-[0.9375em] font-semibold text-error" role="alert" data-testid="proveedor-productos-aviso">✕ {avisoProductos}</p>
      {:else if productos.length === 0}
        <p class="m-0 text-[0.9375em] text-tinta-2" data-testid="proveedor-productos-vacio">Todavía no le cargaste compras.</p>
      {:else}
        <div class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde" data-testid="proveedor-productos">
          {#each productos as q (q.id)}
            <div class="flex min-h-[3.375em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] py-[0.375em] {q.porTerminar ? 'bg-aviso-fondo' : 'bg-superficie'}">
              <span class="flex min-w-0 flex-1 flex-col gap-[0.0625em]">
                <b class="truncate text-[0.9375em] leading-tight">{q.nombre}</b>
                <span class="num truncate text-[0.8125em] text-tinta-2">{detalleProductoDeProveedor(q, hoy)}</span>
              </span>
              <span class="num flex-none text-[0.875em] font-bold {q.porTerminar ? 'text-aviso-texto' : 'text-tinta-suave'}">{stockProductoDeProveedor(q.stockMilesimas)}</span>
            </div>
          {/each}
        </div>
      {/if}

      <div class="flex items-center gap-[0.625em]">
        <h3 class="m-0 flex-1 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">{verTodas ? 'Compras' : 'Últimas compras'}</h3>
        {#if vivas.length > 3}
          <button type="button" class="boton-fila" data-testid="proveedor-ver-todas" onclick={() => (verTodas = !verTodas)}>{verTodas ? 'Ver las últimas' : `Ver todas (${vivas.length})`}</button>
        {/if}
      </div>
      {#if errorCompras}
        <p class="m-0 text-[0.9375em] font-semibold text-error" role="alert">✕ {errorCompras}</p>
      {:else}
        <div role="table" aria-label="Últimas compras" class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde" data-testid="ultimas-compras">
          {#each ultimas as c (c.id)}
            <div
              role="row"
              tabindex="0"
              class="num grid min-h-[2.875em] cursor-pointer grid-cols-[4.75em_minmax(0,1fr)_6.875em] items-center gap-[0.625em] border-b border-superficie-2 px-[0.875em] text-[0.9375em] hover:bg-suave"
              data-testid="ultima-compra"
              aria-label="Compra del {fechaCorta(c.fecha)}"
              onclick={() => irA(hrefGestion('compras', c.id))}
              onkeydown={(ev) => {
                if (ev.key === 'Enter' && ev.target === ev.currentTarget) irA(hrefGestion('compras', c.id))
              }}
            >
              <span role="cell" class="text-tinta-2">{fechaCorta(c.fecha)}</span>
              <span role="cell" class="truncate text-tinta-2">{c.numeroComprobante ? `Factura ${c.numeroComprobante}` : 'Sin comprobante'}</span>
              <b role="cell" class="text-right">{formatearPantalla(c.totalCentavos)}</b>
            </div>
          {:else}
            <p class="m-0 px-[0.875em] py-[0.875em] text-tinta-2" data-testid="ultimas-compras-vacio">{cargandoCompras ? 'Cargando…' : 'Todavía no hay compras de este proveedor.'}</p>
          {/each}
        </div>
      {/if}
    {:else}
      <p class="m-0 rounded-[0.75em] bg-fondo p-[0.875em] text-[0.9375em] leading-[1.4] text-tinta-suave">Cuando le cargues la primera compra, acá vas a ver lo que le comprás y cada cuánto.</p>
    {/if}
  </div>
</PanelFicha>

{#if confirmandoBaja}
  <MarcoModal titulo="¿Dar de baja a {proveedor?.nombre ?? 'este proveedor'}?" onCerrar={() => (confirmandoBaja = false)} cerrarDeshabilitado={ocupado} tamano="h-auto max-w-[35em]" ariaCerrar="Volver a la ficha" testid="proveedor-baja-confirmar">
    <p class="m-0 text-[1.0625em]">Deja de aparecer al cargar compras y al armar pedidos. Sus compras y pagos quedan guardados, y lo podés reactivar cuando quieras.</p>
    {#snippet pie()}
      <button type="button" class="boton-secundario boton-60" data-foco-inicial disabled={ocupado} onclick={() => (confirmandoBaja = false)}>Volver</button>
      <button type="button" class="boton-peligro boton-18" data-testid="proveedor-baja-aceptar" disabled={ocupado} onclick={() => void bajaOReactivar()}>{ocupado ? 'Un momento…' : 'Dar de baja'}</button>
    {/snippet}
  </MarcoModal>
{/if}
