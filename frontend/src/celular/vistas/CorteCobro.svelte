<script lang="ts">
  // Láminas 04e «Se cortó la conexión»: sin saberlo no hay forma de cobrar de nuevo.
  import { horaAR } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { plata } from '../lib/fichaCelular'
  import type { Medio } from '../lib/ventaPendiente'
  import type { Cortado } from '../lib/pantallaCobro'

  const DE_LA_VENTA = {
    noQuedo: 'La venta no quedó hecha',
    sigue: 'El ticket sigue como estaba.',
    noSabemos: 'No sabemos si la venta quedó hecha',
    dondeSeVe: 'No cobres de nuevo. Se ve en la caja, en Ventas.',
    comprobando: 'Comprobando si la venta quedó hecha…',
    volver: 'Ver el ticket',
  }

  let {
    venta,
    franja,
    verTicket,
    textos = DE_LA_VENTA,
    volver = (aCobrar: boolean) => (location.hash = aCobrar ? '#/mas/vender/cobrar' : '#/mas/vender'),
  }: {
    venta: Cortado
    franja: 'conectado' | 'sin_red'
    verTicket: () => void
    textos?: typeof DE_LA_VENTA
    volver?: (aCobrar: boolean) => void
  } = $props()

  const NOMBRES: Record<Medio, string> = { EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', FIADO: 'Fiado' }
  const quedo = $derived(venta.fase === 'no_quedo')

  function seguir(aCobrar: boolean): void {
    venta.seguir()
    volver(aCobrar)
  }
</script>

<Barra titulo={quedo ? textos.noQuedo : 'Se cortó la conexión'} atras={!quedo && venta.tarde ? verTicket : undefined} />
<Franja estado={franja} />
<main class="cuerpo">
  {#if quedo}
    <div class="caja-aviso info" role="status"><b><Icono nombre="aldia" />Volvió la conexión</b>{textos.sigue}</div>
  {:else if venta.tarde}
    <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />{textos.noSabemos}</b>{textos.dondeSeVe}</div>
  {:else}
    <div class="esperando" role="status"><span class="gira"></span><span class="t">{textos.comprobando}</span></div>
  {/if}
  {#if venta.intento}
    <div class="panel datos">
      <div class="dato"><span>Total</span><b>{plata(venta.intento.totalCentavos)}</b></div>
      <div class="dato"><span>Medio</span><b>{NOMBRES[venta.intento.medio]}</b></div>
      {#if venta.intento.hora}<div class="dato"><span>Hora</span><b>{horaAR(new Date(venta.intento.hora))}</b></div>{/if}
    </div>
  {/if}
</main>
{#if quedo}
  <div class="pie-fijo-app">
    <button type="button" class="btn texto" onclick={() => seguir(false)}>{textos.volver}</button>
    <button type="button" class="btn lleno principal crece" disabled={venta.ocupado} onclick={() => seguir(true)}>Cobrar de nuevo</button>
  </div>
{:else if venta.tarde}
  <div class="pie-fijo-app">
    <button type="button" class="btn lleno principal crece" disabled={venta.ocupado} onclick={() => void venta.comprobar()}>
      <Icono nombre="subir" />Comprobar de nuevo
    </button>
  </div>
{/if}
