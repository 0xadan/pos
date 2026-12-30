<script lang="ts">
  // Láminas 04h «Ventas guardadas» y «Una venta guardada». Nada se borra: lo cargado por error se tacha.
  import Barra from '../componentes/Barra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { cierraConAtras } from '../lib/atras'
  import { plata } from '../lib/fichaCelular'
  import { SIN_SISTEMA } from '../lib/rutaSinSistema'
  import { conQue, cuantasVentas, horaVenta } from '../lib/textoSinSistema'
  import { detalleDe } from '../lib/ticketCelular'
  import { itemDe, NOMBRE_MEDIO } from '../lib/ventaSinSistema'
  import type { SinSistema } from '../stores/sinSistema.svelte'

  let { venta, clave, franja, volver }: { venta: SinSistema; clave: string | undefined; franja: 'conectado' | 'sin_red'; volver: () => void } = $props()

  const v = $derived(clave ? venta.guardadas.find((x) => x.clave === clave) : undefined)
  const items = $derived(v ? v.lote.renglones.map(itemDe) : [])
  const alaLista = () => (location.hash = `${SIN_SISTEMA}/guardadas`)
  let preguntando = $state(false)

  async function marcar(): Promise<void> {
    const bien = v !== undefined && (await venta.marcarPorError(v.clave))
    preguntando = false
    if (bien) alaLista()
  }
</script>

{#if v}
  <Barra
    titulo={`Venta de las ${horaVenta(v.lote.hora)}`}
    atras={() => {
      venta.olvidarError()
      alaLista()
    }}
  />
  <Franja estado={franja} precios />
  <main class="cuerpo">
    {#if v.por_error}<div><span class="sello apagado"><Icono nombre="cerrar" />Por error</span></div>{/if}
    <div class="panel datos">
      <div class="dato"><span>Vendió</span><b>{v.vendedor}{v.lote.sin_comprobar ? ' · sin PIN' : ''}</b></div>
      {#if v.lote.medio === 'EFECTIVO'}
        <div class="dato"><span>Pagó en efectivo</span><b>{plata(v.lote.recibido_centavos ?? v.lote.total_centavos)}</b></div>
      {:else}
        <div class="dato"><span>{NOMBRE_MEDIO[v.lote.medio]}</span><b>{conQue(v)}</b></div>
      {/if}
    </div>
    <div class="panel">
      {#each items as i (i.id)}
        <div class="renglon">
          {#if i.tipo === 'AJUSTE'}<Icono nombre="oferta" />{/if}
          <span class="t"><b>{i.descripcion}</b>{#if i.tipo !== 'AJUSTE'}<small>{detalleDe(i)}</small>{/if}</span><span class="n">{plata(i.importeCentavos)}</span>
        </div>
      {/each}
    </div>
    <div class="panel datos"><div class="dato grande"><span>Total</span><b>{plata(v.lote.total_centavos)}</b></div></div>
    {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
    {#if !v.por_error}<button type="button" class="btn texto peligro-texto ancho" onclick={() => (preguntando = true)}>Marcar como cargada por error</button>{/if}
  </main>
  {#if preguntando}
    <div class="velo" role="presentation"></div>
    <div class="dialogo" role="alertdialog" aria-modal="true" aria-labelledby="h-por-error" use:cierraConAtras={() => (preguntando = false)}>
      <h2 id="h-por-error">¿Marcar como cargada por error?</h2>
      <p>No suma ni se pasa a la caja. Queda en la lista, tachada.</p>
      <div class="acciones">
        <button type="button" class="btn texto" onclick={() => (preguntando = false)}>Volver</button>
        <button type="button" class="btn peligro" disabled={venta.ocupado} onclick={() => void marcar()}>Marcar</button>
      </div>
    </div>
  {/if}
{:else}
  <Barra titulo="Ventas guardadas" atras={volver} />
  <Franja estado={franja} precios />
  <main class="cuerpo">
    {#if venta.guardadas.length === 0}
      <div class="vacio"><Icono nombre="lista" /><b>No hay ventas guardadas</b></div>
    {:else}
      <div class="panel datos"><div class="dato grande"><span>{cuantasVentas(venta.resumen.cantidad)}</span><b>{plata(venta.resumen.totalCentavos)}</b></div></div>
      <div class="panel">
        {#each venta.guardadas as g (g.clave)}
          <a class="renglon" class:tildado={g.por_error} href={`${SIN_SISTEMA}/guardadas/${g.clave}`}>
            <span class="t"
              ><b>{horaVenta(g.lote.hora)} · {NOMBRE_MEDIO[g.lote.medio]}</b>{#if g.por_error}<span class="sello apagado"><Icono nombre="cerrar" />Por error</span
                >{:else}<small>{g.vendedor}</small>{/if}</span
            ><span class="n">{plata(g.lote.total_centavos)}</span><Icono nombre="ir" clase="ir" />
          </a>
        {/each}
      </div>
    {/if}
  </main>
{/if}
