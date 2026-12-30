<script lang="ts">
  // La rendición y la foto de la boleta (CP-108; láminas 04 y 04m §3). No mueve la caja: el retiro lo anota el Dueño.
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { textoFallo, type Avisar } from '../lib/avisos'
  import { achicarFoto, cuantosProductos, rendicion, voyYo, type Compra } from '../lib/compra'
  import { plata } from '../lib/fichaCelular'
  import type { Compras } from '../stores/compras.svelte'

  let { compra, compras, franja, avisar, inicio }: { compra: Compra; compras: Compras; franja: 'conectado' | 'sin_red'; avisar: Avisar; inicio: string } = $props()

  /** Lo mismo que MaxFotosEncargo del servidor. */
  const MAX_FOTOS = 20
  const r = $derived(rendicion(compra))
  const propia = $derived(voyYo(compra))
  let archivo = $state<HTMLInputElement>()
  let guardando = $state(false)
  let terminando = $state(false)
  let error = $state<string | null>(null)

  async function sacar(e: Event & { currentTarget: HTMLInputElement }): Promise<void> {
    const foto = e.currentTarget.files?.[0]
    e.currentTarget.value = ''
    if (!foto) return
    guardando = true
    error = null
    try {
      await compras.sacarFoto(compra.id, await achicarFoto(foto))
    } catch (err) {
      error = textoFallo(err)
    } finally {
      guardando = false
    }
  }

  async function terminar(): Promise<void> {
    if (terminando) return
    terminando = true
    error = null
    try {
      await compras.terminar(compra.id)
      avisar(franja === 'sin_red' ? 'Compra terminada. Sube sola al volver la conexión' : 'Compra terminada')
      location.replace(inicio)
    } catch (err) {
      error = textoFallo(err)
      terminando = false
    }
  }
</script>

<Barra titulo="Terminar la compra" atras={() => history.back()} />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="panel datos" data-testid="rendicion">
    <div class="dato"><span>Gastaste</span><b class="mayor">{plata(r.gastado)}</b></div>
    {#if r.vuelto !== null}
      <div class="dato"><span>{propia ? 'Llevaste en efectivo' : 'Te dieron'}</span><b>{plata(compra.efectivo)}</b></div>
      {#if r.vuelto > 0}
        <div class="dato"><span>{propia ? 'Te sobró' : 'Tenés que devolver'}</span><b class="mayor">{plata(r.vuelto)}</b></div>
      {:else if r.vuelto === 0}
        <div class="dato"><span>No hay vuelto</span><b>{plata(0)}</b></div>
      {:else}
        <div class="dato"><span>{propia ? 'Pusiste de más' : 'Pusiste de tu plata'}</span><b class="mayor">{plata(-r.vuelto)}</b></div>
      {/if}
    {/if}
  </div>
  {#if r.vuelto !== null && r.vuelto < 0 && !propia}
    <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />{compra.mandadoPor} te debe {plata(-r.vuelto)}</b></div>
  {/if}
  <div class="panel datos">
    <div class="dato"><span>Llevaste</span><b>{cuantosProductos(r.llevados)}</b></div>
    <div class="dato"><span>Llevaste menos</span><b>{r.menos}</b></div>
    <div class="dato"><span>No había</span><b>{r.noHabia}</b></div>
    <div class="dato"><span>Estaban caros</span><b>{r.caros}</b></div>
    <div class="dato"><span>Reemplazos</span><b>{r.reemplazos}</b></div>
  </div>
  <h2 class="rotulo">Boleta</h2>
  <div class="panel">
    <div class="renglon">
      <Icono nombre="camara" />
      <span class="t">
        {#if compra.fotos === 0}<b>Sacá la foto de la boleta</b>{:else}<b>{compra.fotos === 1 ? '1 foto sacada' : `${compra.fotos} fotos sacadas`}</b><small>{compra.fotos === 1 ? 'Sube sola' : 'Suben solas'}</small>{/if}
      </span>
      <button type="button" class="btn texto" disabled={guardando || compra.fotos >= MAX_FOTOS} onclick={() => archivo?.click()}>{guardando ? 'Guardando…' : compra.fotos === 0 ? 'Sacar foto' : 'Sacar otra'}</button>
      <input bind:this={archivo} type="file" accept="image/*" capture="environment" hidden onchange={(e) => void sacar(e)} data-testid="foto-boleta" />
    </div>
  </div>
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn lleno principal crece" disabled={terminando || guardando} onclick={() => void terminar()}>Terminé la compra</button>
</div>
