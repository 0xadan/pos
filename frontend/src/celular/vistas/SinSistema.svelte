<script lang="ts">
  // Vender sin conexión con el local (RF-95, RN-28, láminas 04h): el ticket de la copia y sus pantallas.
  import { untrack } from 'svelte'
  import AvisoDuda from '../componentes/AvisoDuda.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import HojaRenglon from '../componentes/HojaRenglon.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Rol } from '../lib/apiCelular'
  import type { Avisar } from '../lib/avisos'
  import { cierraConAtras } from '../lib/atras'
  import { vigenciaNoAplica, type VendedorCopia } from '../lib/copia'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import type { ProductosCelular } from '../lib/productosCelular'
  import { SIN_SISTEMA } from '../lib/rutaSinSistema'
  import { cuantosProductos, detalleDe } from '../lib/ticketCelular'
  import type { SinSistema } from '../stores/sinSistema.svelte'
  import BuscarVender from './BuscarVender.svelte'
  import CobrarSinSistema from './CobrarSinSistema.svelte'
  import Escaner from './Escaner.svelte'
  import QuienVende from './QuienVende.svelte'
  import VentaGuardada from './VentaGuardada.svelte'
  import VentasGuardadas from './VentasGuardadas.svelte'

  let {
    venta,
    partes,
    rol,
    franja,
    hayCopia,
    catalogo,
    productos,
    avisar,
    elegirVendedor,
    salir,
    hayPendiente = false,
  }: {
    venta: SinSistema
    /** Lo que sigue a «#/sin-sistema». */
    partes: readonly string[]
    rol: Rol
    franja: 'conectado' | 'sin_red'
    hayCopia: boolean
    catalogo: Catalogo
    productos: ProductosCelular
    avisar: Avisar
    elegirVendedor: (v: VendedorCopia) => void
    salir: () => void
    hayPendiente?: boolean
  } = $props()

  // Al irse, la venta ya guardada no vuelve a aparecer.
  $effect(() => () => untrack(() => venta.otraVenta()))

  const items = $derived(venta.ticket?.items ?? [])
  const cuantos = $derived(items.filter((i) => i.tipo !== 'AJUSTE').length)
  const alTicket = () => (location.hash = SIN_SISTEMA)

  let abierto = $state<number | null>(null)
  const elegido = $derived(items.find((i) => i.id === abierto && i.tipo !== 'AJUSTE') ?? null)
  let cancelando = $state(false)
</script>

{#if partes[0] === 'guardadas'}
  <VentasGuardadas {venta} clave={partes[1]} {franja} volver={() => (venta.hecha || venta.ticket ? alTicket() : salir())} />
{:else if venta.hecha}
  <VentaGuardada {venta} {franja} />
{:else if !hayCopia && items.length === 0}
  <Barra titulo="Vender" atras={salir} />
  <Franja estado={franja} />
  <main class="cuerpo"><div class="vacio"><Icono nombre="sinred" /><b>Para vender hace falta conexión con el local</b></div></main>
{:else if venta.vendedor === null || partes[0] === 'quien'}
  <QuienVende
    vendedores={venta.vendedores}
    {franja}
    elegir={(v) => {
      elegirVendedor(v)
      alTicket()
    }}
    volver={() => (venta.vendedor === null ? salir() : alTicket())}
  />
{:else if partes[0] === 'cobrar' && items.length > 0}
  <CobrarSinSistema {venta} {franja} />
{:else if partes[0] === 'buscar'}
  <BuscarVender {venta} {franja} precios volver={alTicket} />
{:else if partes[0] === 'escanear'}
  <Escaner modoInicial="Consultar" {venta} ticketEn={SIN_SISTEMA} {rol} {catalogo} {productos} {avisar} />
{:else}
  <Barra titulo="Vender" atras={salir}>
    {#snippet acciones()}
      {#if items.length > 0}
        <button type="button" class="btn-icono" aria-label="Cancelar la venta" onclick={() => (cancelando = true)}><Icono nombre="basura" /></button>
      {/if}
    {/snippet}
  </Barra>
  <Franja estado={franja} precios preciosDe={items.length > 0 ? venta.preciosDe : null} />
  <main class="cuerpo">
    {#if hayPendiente}<AvisoDuda />{/if}
    {#if franja === 'conectado'}
      <div class="caja-aviso info" role="status">
        <b><Icono nombre="aldia" />Volvió la conexión</b>Terminá esta venta: se guarda en el celular y después la pasás a la caja.
      </div>
    {/if}
    {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
    <div class="panel">
      <div class="renglon">
        <Icono nombre="persona" /><span class="t"><b>Vende {venta.vendedor.nombre}</b>{#if venta.vendedor.sinComprobar}<small>Sin PIN</small>{/if}</span>
        <button type="button" class="btn texto" onclick={() => (location.hash = `${SIN_SISTEMA}/quien`)}>Cambiar</button>
      </div>
    </div>
    {#if items.length > 0}
      <div class="panel">
        {#each items as i (i.id)}
          {#if i.tipo === 'AJUSTE'}
            <div class="renglon">
              <Icono nombre="oferta" /><span class="t"><b>{i.descripcion}</b><small>{items.find((x) => x.id === i.itemAjustadoId)?.descripcion ?? ''}</small></span>
              <span class="n">{plata(i.importeCentavos)}</span>
            </div>
          {:else}
            <button type="button" class="renglon" onclick={() => (abierto = i.id)}>
              <span class="t"><b>{i.descripcion}</b><small>{detalleDe(i)}</small></span><span class="n">{plata(i.importeCentavos)}</span><Icono nombre="ir" clase="ir" />
            </button>
          {/if}
        {/each}
      </div>
    {:else}
      <div class="vacio"><Icono nombre="escanear" /><b>Escaneá o buscá un producto</b></div>
    {/if}
    {#if venta.noAplican.length > 0}
      <h2 class="rotulo primero">Sin sistema no se aplican estas ofertas</h2>
      <div class="panel" data-testid="no-aplican">
        {#each venta.noAplican as o (o.id)}
          <div class="renglon largo" data-testid="no-aplican-oferta">
            <Icono nombre="oferta" /><span class="t"><b>{o.titulo}</b><small>{vigenciaNoAplica(o)}</small></span>
          </div>
        {/each}
      </div>
    {/if}
  </main>
  <div class="pie-fijo-app">
    <button type="button" class="btn tonal crece" onclick={() => (location.hash = `${SIN_SISTEMA}/escanear`)}><Icono nombre="escanear" />Escanear</button>
    <button type="button" class="btn borde crece" onclick={() => (location.hash = `${SIN_SISTEMA}/buscar`)}><Icono nombre="buscar" />Buscar</button>
  </div>
  <div class="pie-fijo-app piso">
    <span class="t">{cuantos === 0 ? 'Total' : `Total · ${cuantosProductos(cuantos)}`}<b class="mayor">{plata(venta.ticket?.totalFinalCentavos ?? 0)}</b></span>
    <button type="button" class="btn lleno principal" disabled={items.length === 0} onclick={() => (location.hash = `${SIN_SISTEMA}/cobrar`)}>Cobrar</button>
  </div>
  {#if elegido}<HojaRenglon item={elegido} {venta} cerrar={() => (abierto = null)} />{/if}
  {#if cancelando}
    <div class="velo" role="presentation"></div>
    <div class="dialogo" role="alertdialog" aria-modal="true" aria-labelledby="h-cancelar-sin" use:cierraConAtras={() => (cancelando = false)}>
      <h2 id="h-cancelar-sin">¿Cancelar la venta?</h2>
      <p>{cuantos === 1 ? 'Se borra 1 producto.' : `Se borran los ${cuantos} productos.`}</p>
      <div class="acciones">
        <button type="button" class="btn texto" onclick={() => (cancelando = false)}>Seguir vendiendo</button>
        <button
          type="button"
          class="btn peligro"
          onclick={() => {
            venta.cancelar()
            cancelando = false
          }}>Cancelar la venta</button
        >
      </div>
    </div>
  {/if}
{/if}
