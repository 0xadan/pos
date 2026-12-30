<script lang="ts">
  // Láminas 04h «Pasar a la caja» (RN-28.4 a 28.9): mirar el lote, elegir lo que tiene dudas, pasarlo y decir cómo quedó.
  import { untrack } from 'svelte'
  import Barra from '../componentes/Barra.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import HojaCliente from '../componentes/HojaCliente.svelte'
  import HojaPin from '../componentes/HojaPin.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { horaDeInstante } from '../../lib/fechaAR'
  import { plata } from '../lib/fichaCelular'
  import { filasDe, SIN_FACTURA, type Fila, type Sello } from '../lib/pasarSinSistema'
  import { cuantasPorError, cuantasVentas, horaVenta, rangoDe } from '../lib/textoSinSistema'
  import { sinToqueTemprano } from '../lib/toqueTemprano'
  import { NOMBRE_MEDIO, resumenDe } from '../lib/ventaSinSistema'
  import type { SinSistema } from '../stores/sinSistema.svelte'

  let { venta, rol, franja, salir }: { venta: SinSistema; rol: Rol; franja: 'conectado' | 'sin_red'; salir: () => void } = $props()

  const vigentes = $derived(venta.guardadas.filter((v) => !v.por_error).reverse())
  const filas = $derived(filasDe(vigentes, venta.revision?.ventas ?? new Map(), venta.elegidos, venta.conReceptor))
  const hayAlgo = $derived(vigentes.length > 0 || venta.porError.length > 0)
  const soloPorError = $derived(vigentes.length === 0 && venta.porError.length > 0)
  const entran = $derived(filas.filter((f) => f.entra).length)
  const yaEstan = $derived(filas.some((f) => venta.revision?.ventas.get(f.venta.clave)?.estado === 'ya_pasada'))
  const totalPorError = $derived(venta.porError.reduce((s, v) => s + v.lote.total_centavos, 0))
  const r = $derived(venta.resultado)

  // Al abrir y al volver la conexión. No al cortarse en el medio: ahí se pasa de nuevo tal cual.
  $effect(() => {
    if (franja === 'conectado') untrack(() => void (venta.resultado === null && !venta.ocupado && venta.revisar()))
  })

  // Lo que se vio al final no vuelve a aparecer la próxima vez.
  $effect(() => () =>
    untrack(() => {
      if (venta.resultado !== null) venta.terminar()
    }),
  )

  let pidiendo = $state(false)
  const titulo = $derived(venta.seCorto ? 'Pasar de nuevo' : entran > 0 ? `Pasar ${cuantasVentas(entran)}` : soloPorError ? 'Informar a la caja' : 'Terminar')

  // ── Identificar al cliente (RN-09) ──
  let identificando = $state<string | null>(null)
  const delCliente = $derived(filas.find((f) => f.venta.clave === identificando))

  async function pasar(): Promise<void> {
    if (venta.revision?.pidePin ?? rol !== 'DUENO') {
      pidiendo = true
      return
    }
    const c = await venta.pasar()
    // La caja lo pide igual: cambió quién está adentro.
    if (!c.ok) pidiendo = true
  }

  async function conPin(pin: string | undefined) {
    const c = await venta.pasar(pin)
    if (c.ok) pidiendo = false
    return c
  }

  // ── Elegir el cobro ──
  let eligiendo = $state<string | null>(null)
  let opcion = $state<number | null | undefined>(undefined)
  const fila = $derived(filas.find((f) => f.venta.clave === eligiendo && f.cobros.length > 0))

  function abrir(f: Fila): void {
    eligiendo = f.venta.clave
    opcion = venta.elegidos.get(f.venta.clave)
  }
  function elegir(): void {
    if (eligiendo !== null && opcion !== undefined) venta.elegirCobro(eligiendo, opcion)
    eligiendo = null
  }
</script>

{#snippet sellos(lista: Sello[])}
  {#each lista as s (s.texto)}
    <span class="sello {s.tono}"><Icono nombre={s.icono} />{s.texto}</span>{#if s.detalle}<small>{s.detalle}</small>{/if}
  {/each}
{/snippet}

{#snippet renglon(f: Fila)}
  <span class="t"><b>{horaVenta(f.venta.lote.hora)} · {NOMBRE_MEDIO[f.venta.lote.medio]}</b>{@render sellos(f.sellos)}</span><span class="n">{plata(f.venta.lote.total_centavos)}</span>
{/snippet}

{#snippet cliente(f: Fila)}
  {#if f.cliente !== null && f.cobros.length > 0}
    <button type="button" class="btn texto ancho" disabled={venta.ocupado} onclick={() => (identificando = f.venta.clave)}
      >{f.cliente === 'falta' ? 'Identificar al cliente' : 'Cambiar el cliente'}</button
    >
  {/if}
{/snippet}

{#if r}
  {@const entraron = resumenDe(r.entraron)}
  <Barra titulo="Listo" />
  <Franja estado={franja} />
  <main class="cuerpo">
    {#if r.entraron.length + r.yaEstaban.length > 0}<div class="hecho"><Icono nombre="ok" /></div>{/if}
    <div class="panel datos">
      {#if entraron.cantidad > 0 || (r.yaEstaban.length === 0 && !r.anuladas)}<div class="dato grande"><span>{entraron.cantidad === 1 ? 'Entró 1 venta' : `Entraron ${entraron.cantidad} ventas`}</span><b>{plata(entraron.totalCentavos)}</b></div>{/if}
      {#if r.yaEstaban.length > 0}<div class="dato"><span>{r.yaEstaban.length === 1 ? 'Ya estaba en la caja' : 'Ya estaban en la caja'}</span><b>{cuantasVentas(r.yaEstaban.length)}</b></div>{/if}
      {#if r.anuladas}<div class="dato"><span>Anotadas en la caja</span><b>{cuantasPorError(r.anuladas)}</b></div>{/if}
    </div>
    {#if r.esperan.length > 0}
      <h2 class="rotulo">{r.esperan.length === 1 ? 'Espera su cobro en Facturas' : 'Esperan su cobro en Facturas'}</h2>
      <div class="panel">
        {#each r.esperan as v (v.clave)}
          <div class="renglon"><span class="t"><b>{horaVenta(v.lote.hora)} · {NOMBRE_MEDIO[v.lote.medio]}</b></span><span class="n">{plata(v.lote.total_centavos)}</span></div>
        {/each}
      </div>
    {/if}
    {#if r.quedaron.length > 0}
      <h2 class="rotulo">{r.quedaron.length === 1 ? 'Quedó en el celular' : 'Quedaron en el celular'}</h2>
      <div class="panel">
        {#each r.quedaron as q (q.venta.clave)}
          <div class="renglon largo">
            <span class="t"><b>{horaVenta(q.venta.lote.hora)} · {NOMBRE_MEDIO[q.venta.lote.medio]}</b><small>{q.motivo}</small></span><span class="n">{plata(q.venta.lote.total_centavos)}</span>
          </div>
        {/each}
      </div>
    {/if}
    {#if [...r.entraron, ...r.yaEstaban].some((v) => v.lote.medio === 'TARJETA')}
      <div class="caja-aviso info" role="status"><b><Icono nombre="celular" />Vinculá de nuevo el Point</b>Se cobró con tarjeta sin sistema.</div>
    {/if}
  </main>
  <div class="pie-fijo-app">
    <button
      type="button"
      class="btn lleno principal crece"
      use:sinToqueTemprano
      onclick={() => {
        venta.terminar()
        salir()
      }}>Terminar</button
    >
  </div>
{:else}
  <Barra titulo="Pasar a la caja" atras={salir} />
  <Franja estado={franja} />
  <main class="cuerpo">
    {#if !hayAlgo}
      <div class="vacio"><Icono nombre="lista" /><b>No hay ventas para pasar</b></div>
    {:else if venta.cajaCerrada}
      <div class="vacio">
        <Icono nombre="apagado" /><b>La caja está cerrada</b>
        <p>El turno se abre desde la PC. {soloPorError ? 'Siguen guardadas.' : vigentes.length === 1 ? 'La venta sigue guardada.' : `Las ${vigentes.length} ventas siguen guardadas.`}</p>
        <button type="button" class="btn borde" disabled={venta.ocupado} onclick={() => void venta.revisar()}>Probar de nuevo</button>
      </div>
    {:else if venta.revision === null && !venta.seCorto && venta.errorPasar === null && venta.ocupado}
      <Esqueleto />
    {:else}
      {#if venta.seCorto}
        <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />Se cortó mientras pasaban</b>Probá de nuevo: lo que ya entró no se repite.</div>
      {/if}
      {#if venta.errorPasar}<p class="fallo" role="alert"><Icono nombre="error" />{venta.errorPasar}</p>{/if}
      {#if soloPorError}
        <div class="panel datos"><div class="dato grande"><span>{cuantasPorError(venta.porError.length)}</span><b>{plata(totalPorError)}</b></div></div>
        <div class="panel">
          {#each venta.porError as v (v.clave)}
            <div class="renglon largo tildado">
              <span class="t"><b>{horaVenta(v.lote.hora)} · {NOMBRE_MEDIO[v.lote.medio]}</b><span class="sello apagado"><Icono nombre="cerrar" />Por error</span></span><span class="n"
                >{plata(v.lote.total_centavos)}</span
              >
            </div>
          {/each}
        </div>
      {:else}
        <div class="panel datos">
          <div class="dato grande"><span>{rangoDe(venta.resumen)}</span><b>{plata(venta.resumen.totalCentavos)}</b></div>
          {#each venta.resumen.medios as m (m.medio)}<div class="dato"><span>{NOMBRE_MEDIO[m.medio]} · {m.cantidad}</span><b>{plata(m.totalCentavos)}</b></div>{/each}
        </div>
        <div class="panel">
          {#each filas as f (f.venta.clave)}
            {#if f.cobros.length > 0}
              <button type="button" class="renglon largo" disabled={venta.ocupado} onclick={() => abrir(f)}>{@render renglon(f)}<Icono nombre="ir" clase="ir" /></button>
            {:else if f.cliente !== null}
              <button type="button" class="renglon largo" disabled={venta.ocupado} onclick={() => (identificando = f.venta.clave)}>{@render renglon(f)}<Icono nombre="ir" clase="ir" /></button>
            {:else}
              <div class="renglon" class:largo={f.sellos.length > 0}>{@render renglon(f)}</div>
            {/if}
            {@render cliente(f)}
          {/each}
        </div>
        {#if venta.porError.length > 0}
          <div class="panel">
            <div class="renglon">
              <span class="t"><b>{cuantasPorError(venta.porError.length)}</b><small>No se {venta.porError.length === 1 ? 'pasa' : 'pasan'}</small></span>
              <span class="n tachado">{plata(totalPorError)}</span>
            </div>
          </div>
        {/if}
      {/if}
    {/if}
  </main>
  {#if hayAlgo && !venta.cajaCerrada}
    <div class="pie-fijo-app">
      {#if venta.revision === null && !venta.seCorto}
        <button type="button" class="btn lleno principal crece" disabled={venta.ocupado} onclick={() => void venta.revisar()}>
          {#if venta.ocupado}<span class="gira"></span>Mirando las ventas…{:else}Probar de nuevo{/if}
        </button>
      {:else}
        <button type="button" class="btn lleno principal crece" use:sinToqueTemprano disabled={venta.ocupado || (entran === 0 && !yaEstan && venta.porError.length === 0)} onclick={() => void pasar()}>
          {#if venta.ocupado}<span class="gira"></span>Pasando…{:else}{titulo}{/if}
        </button>
      {/if}
    </div>
  {/if}
{/if}

{#if fila}
  <Hoja titulo="¿Cuál es el cobro?" cerrar={() => (eligiendo = null)}>
    <p class="nota">Venta de las {horaVenta(fila.venta.lote.hora)} · {NOMBRE_MEDIO[fila.venta.lote.medio]} · {plata(fila.venta.lote.total_centavos)}</p>
    <div class="panel" role="radiogroup" aria-label="Cobros posibles">
      {#each fila.cobros as c (c.id)}
        <button type="button" class="renglon" class:elegido={opcion === c.id} role="radio" aria-checked={opcion === c.id} onclick={() => (opcion = c.id)}>
          <span class="t"
            ><b>{plata(c.monto_centavos)} · {horaDeInstante(c.fecha)}</b><small>{[c.nombre_pagador, c.facturado ? 'Ya tiene factura' : null].filter(Boolean).join(' · ')}</small></span
          >{#if opcion === c.id}<Icono nombre="tilde" />{/if}
        </button>
      {/each}
      <button type="button" class="renglon" class:elegido={opcion === null} role="radio" aria-checked={opcion === null} onclick={() => (opcion = null)}>
        <span class="t"><b>Ninguno de estos</b><small>{SIN_FACTURA}</small></span>{#if opcion === null}<Icono nombre="tilde" />{/if}
      </button>
    </div>
    {#snippet pie()}
      <button type="button" class="btn texto" onclick={() => (eligiendo = null)}>Cancelar</button>
      <button type="button" class="btn lleno principal" disabled={opcion === undefined} onclick={elegir}>Elegir</button>
    {/snippet}
  </Hoja>
{/if}

{#if delCliente && delCliente.cliente !== null}
  <HojaCliente
    nota={`Venta de las ${horaVenta(delCliente.venta.lote.hora)} · ${NOMBRE_MEDIO[delCliente.venta.lote.medio]} · ${plata(delCliente.venta.lote.total_centavos)}`}
    motivo={delCliente.motivoCliente}
    cerrar={() => (identificando = null)}
    guardar={(receptor) => {
      const clave = delCliente.venta.clave
      identificando = null
      void venta.ponerReceptor(clave, receptor)
    }}
  />
{/if}

{#if pidiendo && r === null}
  <HojaPin {titulo} boton={soloPorError ? 'Informar' : 'Pasar'} conPin ocupado={venta.ocupado} accion={conPin} cerrar={() => (pidiendo = false)} />
{/if}
