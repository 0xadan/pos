<script lang="ts">
  // Láminas 04e «Esperando la transferencia» y «Esperando el pago con QR». Atrás no cancela: pregunta.
  import { onMount } from 'svelte'
  import { horaAR } from '../../lib/fechaAR'
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { atraparAtras, cierraConAtras } from '../lib/atras'
  import { plata } from '../lib/fichaCelular'
  import type { Esperado } from '../lib/pantallaCobro'

  let {
    venta,
    franja,
    vuelve = 'La venta vuelve al ticket.',
    alCancelar = () => (location.hash = '#/mas/vender'),
  }: { venta: Esperado; franja: 'conectado' | 'sin_red'; vuelve?: string; alCancelar?: () => void } = $props()

  const cobro = $derived(venta.cobro)
  const transferencia = $derived((cobro?.medio ?? venta.intento?.medio) === 'TRANSFERENCIA')
  const total = $derived(cobro?.montoCentavos ?? venta.intento?.totalCentavos ?? 0)
  const candidatas = $derived(cobro?.candidatas ?? [])
  const alias = $derived(venta.cuentas.find((c) => c.id === (cobro?.cuentaCobroId ?? venta.intento?.cuentaId))?.alias ?? null)
  let ahora = $state(Date.now())
  const hasta = $derived(cobro === null ? null : new Date((transferencia ? cobro.ventanaHasta : null) ?? cobro.venceEn))
  const vencida = $derived(transferencia && hasta !== null && ahora > hasta.getTime())
  let preguntando = $state(false)

  onMount(() => {
    const reloj = setInterval(() => (ahora = Date.now()), 1000)
    const soltar = atraparAtras(() => (preguntando = true))
    return () => {
      clearInterval(reloj)
      soltar()
    }
  })

  async function cancelar(): Promise<void> {
    await venta.cancelarCobro()
    preguntando = false
    if (venta.fase === 'libre') alCancelar()
  }
</script>

<Barra titulo={transferencia ? 'Esperando la transferencia' : 'Esperando el pago con QR'} />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="placa">
    <small>{transferencia ? 'Que transfiera justo' : 'Que escanee el QR de la caja'}</small><strong>{plata(total)}</strong>
  </div>
  {#if transferencia && alias}
    <div class="panel datos"><div class="dato grande"><span>Alias</span><b>{alias}</b></div></div>
  {/if}
  {#if candidatas.length > 0}
    <h2 class="rotulo" id="r-llegaron">{candidatas.length === 1 ? 'Llegó' : `Llegaron ${candidatas.length}. ¿Cuál es?`}</h2>
    <div class="panel" role="radiogroup" aria-labelledby="r-llegaron">
      {#each candidatas as c (c.id)}
        <button
          type="button"
          class="renglon"
          class:elegido={venta.elegida === c.id}
          role="radio"
          aria-checked={venta.elegida === c.id}
          onclick={() => (venta.elegida = c.id)}
        >
          <span class="t"><b>{plata(c.montoCentavos)}</b><small>{[c.nombrePagador, horaAR(new Date(c.creado))].filter(Boolean).join(' · ')}</small></span>
          {#if venta.elegida === c.id}<Icono nombre="tilde" />{/if}
        </button>
      {/each}
    </div>
  {:else}
    <div class="esperando" role="status">
      {#if vencida}
        <span class="t">No apareció.</span>
      {:else}
        <span class="gira"></span>
        <span class="t">{hasta === null ? 'Esperando…' : `${transferencia ? 'Buscando hasta las' : 'Vence a las'} ${horaAR(hasta)}`}</span>
        <button type="button" class="btn borde" disabled={venta.ocupado} onclick={() => void venta.revisar()}>Revisar ahora</button>
      {/if}
    </div>
    {#if transferencia && cobro}
      <button type="button" class="btn borde ancho" disabled={venta.ocupado} onclick={() => venta.abrirAMano(cobro.cuentaCobroId)}>Ya pagó: cargar a mano</button>
    {/if}
  {/if}
  {#if cobro?.mensaje && (cobro.revisarPago || cobro.sinConexion)}<p class="fallo" role="alert"><Icono nombre="alerta" />{cobro.mensaje}</p>{/if}
  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn texto peligro-texto" class:crece={candidatas.length === 0} disabled={venta.ocupado} onclick={() => (preguntando = true)}>
    Cancelar el cobro
  </button>
  {#if candidatas.length > 0}
    <button type="button" class="btn lleno principal crece" disabled={venta.ocupado || venta.elegida === null} onclick={() => void venta.confirmar()}>Confirmar</button>
  {/if}
</div>

{#if preguntando}
  <div class="velo" role="presentation"></div>
  <!-- El «Atrás» del teléfono cierra la pregunta sin cancelar nada. -->
  <div
    class="dialogo"
    role="alertdialog"
    aria-modal="true"
    aria-labelledby="h-cancelar-cobro"
    use:cierraConAtras={() => {
      if (!venta.ocupado) preguntando = false
    }}
  >
    <h2 id="h-cancelar-cobro">¿Cancelar el cobro?</h2>
    <p>{vuelve}</p>
    <div class="acciones">
      <button type="button" class="btn texto" disabled={venta.ocupado} onclick={() => (preguntando = false)}>Seguir esperando</button>
      <button type="button" class="btn peligro" disabled={venta.ocupado} onclick={() => void cancelar()}>{venta.ocupado ? 'Cancelando…' : 'Cancelar el cobro'}</button>
    </div>
  </div>
{/if}
