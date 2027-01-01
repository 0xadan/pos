<script lang="ts">
  // Vender (láminas 04e): el ticket de este celular y sus pantallas. Lo que se sabe del cobro manda sobre la dirección.
  import { onMount } from 'svelte'
  import { MOTIVOS_CANCELAR, motivoCancelacion, type MotivoCancelar } from '../../lib/cancelarTicket'
  import AvisoAMedias from '../componentes/AvisoAMedias.svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import HojaRenglon from '../componentes/HojaRenglon.svelte'
  import HojaPin from '../componentes/HojaPin.svelte'
  import DialogoRepetida from '../componentes/DialogoRepetida.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Rol } from '../lib/apiCelular'
  import type { Avisar } from '../lib/avisos'
  import { cierraConAtras } from '../lib/atras'
  import { plata, type Catalogo } from '../lib/fichaCelular'
  import type { ProductosCelular } from '../lib/productosCelular'
  import { cuantosProductos, detalleDe, renglonesCelular } from '../lib/ticketCelular'
  import { CANCELADA_PC, COBRADA_TARDE, type VentaCelular } from '../stores/venta.svelte'
  import BuscarVender from './BuscarVender.svelte'
  import Cobrar from './Cobrar.svelte'
  import CorteCobro from './CorteCobro.svelte'
  import Escaner from './Escaner.svelte'
  import EsperaCobro from './EsperaCobro.svelte'
  import VentaHecha from './VentaHecha.svelte'

  let {
    venta,
    sub,
    rol,
    franja,
    catalogo,
    productos,
    avisar,
    nuevo,
    sinSistema = undefined,
    volverAlTicket = undefined,
  }: {
    venta: VentaCelular
    /** Sin conexión y con datos guardados: empezar otra venta que se guarda en el celular (lámina 04h). */
    sinSistema?: () => void
    /** Hay un ticket sin sistema sin cobrar (lámina 04i). */
    volverAlTicket?: () => void
    sub: string | undefined
    rol: Rol
    franja: 'conectado' | 'sin_red'
    catalogo: Catalogo
    productos: ProductosCelular
    avisar: Avisar
    nuevo: (p: { codigo?: string; nombre?: string; fijo?: boolean }) => void
  } = $props()

  const items = $derived(venta.ticket ? renglonesCelular(venta.ticket) : [])
  const cuantos = $derived(items.filter((i) => i.tipo !== 'AJUSTE').length)
  const total = $derived(venta.ticket?.totalFinalCentavos ?? 0)
  /** «Atrás» desde «Se cortó la conexión»: se ve el ticket, sin «Cobrar». */
  let mirando = $state(false)

  let abierto = $state<number | null>(null)
  const elegido = $derived(items.find((i) => i.id === abierto) ?? null)

  let cancelando = $state(false)
  let motivo = $state<MotivoCancelar | null>(null)
  let otro = $state('')
  const pedidoCancelar = $derived(motivoCancelacion(motivo, otro))

  /** El aviso se dio por visto recién cuando está en el ticket. */
  function seVe(_nodo: Node, _aviso: string) {
    venta.avisoVisto()
    return { update: () => venta.avisoVisto() }
  }

  async function cancelar(): Promise<void> {
    if (!('motivo' in pedidoCancelar)) return
    await venta.cancelarVenta(pedidoCancelar.motivo)
    cancelando = false
    motivo = null
    otro = ''
  }

  $effect(() => {
    if (venta.fase !== 'corte') mirando = false
  })

  onMount(() => {
    void venta.entrar()
    const volver = () => {
      if (document.visibilityState === 'visible') void venta.entrar()
    }
    document.addEventListener('visibilitychange', volver)
    return () => document.removeEventListener('visibilitychange', volver)
  })
</script>

{#if venta.fase === 'hecha'}
  <VentaHecha {venta} {franja} />
{:else if venta.fase === 'espera'}
  <EsperaCobro {venta} {franja} />
{:else if venta.fase === 'no_quedo' || (venta.fase === 'corte' && !mirando)}
  <CorteCobro {venta} {franja} verTicket={() => (mirando = true)} />
{:else if sub === 'cobrar' && items.length > 0 && !mirando}
  <Cobrar {venta} {rol} {franja} />
{:else if sub === 'buscar' && !mirando}
  <BuscarVender {venta} {franja} {nuevo} volver={() => (location.hash = '#/mas/vender')} />
{:else if sub === 'escanear' && !mirando}
  <Escaner modoInicial="Consultar" {venta} {rol} {catalogo} {productos} {avisar} {nuevo} />
{:else}
  <Barra titulo="Vender" atras={() => (location.hash = '#/mas')}>
    {#snippet acciones()}
      {#if items.length > 0 && venta.fase === 'libre'}
        <button type="button" class="btn-icono" aria-label="Cancelar la venta" onclick={() => (cancelando = true)}><Icono nombre="basura" /></button>
      {/if}
    {/snippet}
  </Barra>
  <Franja estado={franja} />
  <main class="cuerpo">
    {#if volverAlTicket}<AvisoAMedias volver={volverAlTicket} />{/if}
    {#if venta.aviso === CANCELADA_PC}
      <div class="caja-aviso apagado" role="status" use:seVe={venta.aviso}><b><Icono nombre="apagado" />{venta.aviso}</b></div>
    {/if}
    {#if venta.aviso === COBRADA_TARDE}
      <div class="caja-aviso info" role="status" use:seVe={venta.aviso}><b><Icono nombre="aldia" />{venta.aviso}</b></div>
    {/if}
    {#if mirando}
      <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />No sabemos si la venta quedó hecha</b>No cobres de nuevo. Se ve en la caja, en Ventas.</div>
      <button type="button" class="btn borde ancho" onclick={() => (mirando = false)}><Icono nombre="subir" />Comprobar de nuevo</button>
    {/if}
    {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
    <!-- Un cobro en duda no ofrece vender de nuevo: podría cobrarse dos veces. -->
    {#if sinSistema && !volverAlTicket && franja === 'sin_red' && items.length > 0 && venta.fase === 'libre' && venta.pendiente() === null}
      <button type="button" class="btn tonal ancho" onclick={sinSistema}><Icono nombre="cobro" />Vender sin sistema</button>
    {/if}
    {#if !venta.turnoAbierto}
      <div class="vacio"><Icono nombre="apagado" /><b>La caja está cerrada</b><p>El turno se abre desde la PC.</p></div>
    {:else if items.length > 0}
      <div class="panel">
        {#each items as i (i.id)}
          {#if i.ofertaTipo === 'MONTO' && i.detalle !== undefined}
            <div class="renglon"><Icono nombre="oferta" /><span class="t"><b>{i.descripcion}</b><small>{detalleDe(i)}</small></span><span class="n">{plata(i.importeCentavos)}</span></div>
          {:else if i.tipo === 'AJUSTE'}
            <div class="renglon"><span class="t"><b>{i.descripcion}</b></span><span class="n">{plata(i.importeCentavos)}</span></div>
          {:else}
            <button type="button" class="renglon" disabled={mirando} onclick={() => (abierto = i.id)}>
              <span class="t"><b>{i.descripcion}</b><small>{detalleDe(i)}</small></span><span class="n">{plata(i.importeCentavos)}</span><Icono nombre="ir" clase="ir" />
            </button>
          {/if}
        {/each}
      </div>
    {:else if !venta.cargado}
      <Esqueleto />
    {:else if franja === 'sin_red'}
      <div class="vacio">
        <Icono nombre="sinred" /><b>Para vender hace falta conexión con el local</b>
        <button type="button" class="btn borde" onclick={() => (location.hash = '#/productos')}><Icono nombre="buscar" />Consultar precios</button>
      </div>
    {:else}
      <div class="vacio"><Icono nombre="escanear" /><b>Escaneá o buscá un producto</b></div>
    {/if}
  </main>
  {#if venta.turnoAbierto && (franja !== 'sin_red' || items.length > 0)}
    <div class="pie-fijo-app">
      <button type="button" class="btn tonal crece" disabled={mirando} onclick={() => (location.hash = '#/mas/vender/escanear')}><Icono nombre="escanear" />Escanear</button>
      <button type="button" class="btn borde crece" disabled={mirando} onclick={() => (location.hash = '#/mas/vender/buscar')}><Icono nombre="buscar" />Buscar</button>
    </div>
    <div class="pie-fijo-app">
      <span class="t">{cuantos === 0 ? 'Total' : `Total · ${cuantosProductos(cuantos)}`}<b>{plata(total)}</b></span>
      <button
        type="button"
        class="btn lleno principal"
        disabled={items.length === 0 || venta.ocupado || venta.fase !== 'libre' || franja === 'sin_red' || venta.pendiente() !== null}
        onclick={() => (location.hash = '#/mas/vender/cobrar')}>Cobrar</button
      >
    </div>
  {/if}
{/if}

{#if elegido && venta.fase === 'libre'}
  <HojaRenglon item={elegido} {venta} cerrar={() => (abierto = null)} />
{/if}

{#if cancelando}
  <div class="velo" role="presentation"></div>
  <div class="dialogo" role="alertdialog" aria-modal="true" aria-labelledby="h-cancelar-venta" use:cierraConAtras={() => (cancelando = false)}>
    <h2 id="h-cancelar-venta">¿Cancelar la venta?</h2>
    <p>{cuantos === 1 ? 'Se borra 1 producto.' : `Se borran los ${cuantos} productos.`}</p>
    <div class="panel" role="radiogroup" aria-label="Motivo">
      {#each MOTIVOS_CANCELAR as m (m.id)}
        <button type="button" class="renglon" class:elegido={motivo === m.id} role="radio" aria-checked={motivo === m.id} onclick={() => (motivo = m.id)}>
          <span class="t"><b>{m.nombre}</b></span>{#if motivo === m.id}<Icono nombre="tilde" />{/if}
        </button>
      {/each}
    </div>
    {#if motivo === 'otro'}
      <label class="campo"><span>Motivo</span><span class="caja"><input type="text" name="motivo" autocomplete="off" maxlength="500" bind:value={otro} /></span></label>
    {/if}
    <div class="acciones">
      <button type="button" class="btn texto" onclick={() => (cancelando = false)}>Seguir vendiendo</button>
      <button type="button" class="btn peligro" disabled={venta.ocupado || !('motivo' in pedidoCancelar)} onclick={() => void cancelar()}>Cancelar la venta</button>
    </div>
  </div>
{/if}

{#if venta.manual && (venta.fase === 'libre' || venta.fase === 'espera')}
  <HojaPin
    titulo="Cargar a mano"
    nota="Mirá el comprobante en el celular del cliente."
    boton="Cargar a mano"
    conPin={rol !== 'DUENO'}
    ocupado={venta.ocupado}
    accion={(pin) => venta.cargarAMano(pin)}
    cerrar={() => venta.cerrarAMano()}
  />
{/if}

{#if venta.confirmaConPin && venta.fase === 'espera'}
  <HojaPin
    titulo="Confirmar"
    nota="Esta transferencia puede ser de otro pago cargado a mano."
    boton="Confirmar"
    conPin
    ocupado={venta.ocupado}
    accion={(pin) => venta.confirmar(pin)}
    cerrar={() => venta.cerrarPinConfirmar()}
  />
{/if}

{#if venta.repetida}
  <DialogoRepetida {...venta.repetida} responder={venta.responderRepetida} />
{/if}
