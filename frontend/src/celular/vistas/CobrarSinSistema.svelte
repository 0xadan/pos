<script lang="ts">
  // Láminas 04h «Cobrar»: el celular anota con qué se cobró. No comprueba ni manda ningún cobro.
  import { onMount } from 'svelte'
  import { calcularVueltoEfectivo } from '../../lib/cobro'
  import { centavosAEntrada } from '../../lib/dinero'
  import Barra from '../componentes/Barra.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import CuentaQueCobra from '../componentes/CuentaQueCobra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import Hoja from '../componentes/Hoja.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { billetesPara } from '../lib/cobroCelular'
  import { plano, type ClienteCopia } from '../lib/copia'
  import { plata } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import { SIN_SISTEMA } from '../lib/rutaSinSistema'
  import { sinToqueTemprano } from '../lib/toqueTemprano'
  import { CUOTAS, faltaEnPago, MARCAS, MEDIOS, NOMBRE_MEDIO, type MedioSinSistema, type Pago } from '../lib/ventaSinSistema'
  import type { SinSistema } from '../stores/sinSistema.svelte'

  let { venta, franja }: { venta: SinSistema; franja: 'conectado' | 'sin_red' } = $props()

  const MAX_CLIENTES = 30
  const PASOS = ['Ponelo en modo sin vincular', 'Tecleá el importe en el Point', 'Cobrá la tarjeta', 'Cuando vuelva el sistema, vinculalo de nuevo']

  // La hora de la venta es esta, no la de «Guardar» (RN-28.5).
  onMount(() => venta.empezarACobrar())

  const total = $derived(venta.ticket?.totalFinalCentavos ?? 0)
  const medios = $derived(MEDIOS.filter((m) => m === 'EFECTIVO' || (m === 'FIADO' ? venta.comoVende?.fiado === true : venta.cuentas(m).length > 0)))
  let medio = $state<MedioSinSistema>('EFECTIVO')

  let paga = $state('')
  const recibido = $derived(paga.trim() === '' ? total : leerMonto(paga))
  const vuelto = $derived(calcularVueltoEfectivo(total, recibido ?? 0))

  let cuentaElegida = $state<number | null>(null)
  const cuentas = $derived(venta.cuentas(medio))
  const cuenta = $derived(cuentas.find((c) => c.id === cuentaElegida) ?? cuentas[0])

  let marca = $state<string | null>(null)
  let cuotas = $state(1)
  let lote = $state('')
  let cupon = $state('')
  let verPasos = $state(false)

  let busqueda = $state('')
  let cliente = $state.raw<ClienteCopia | null>(null)
  const encontrados = $derived.by(() => {
    const palabras = plano(busqueda).split(/\s+/).filter(Boolean)
    if (palabras.length === 0) return null
    return venta.clientes().filter((c) => palabras.every((p) => plano(c.nombre).includes(p)))
  })
  const queda = $derived(cliente ? venta.queda(cliente) : null)
  const exceso = $derived(queda === null ? 0 : Math.max(0, total - queda))
  const leQueda = (c: ClienteCopia): string => {
    const q = venta.queda(c)
    return q === null ? 'Sin límite' : `Le quedan ${plata(q)}`
  }

  const pago = $derived<Pago>({
    medio,
    recibidoCentavos: recibido ?? undefined,
    cuenta,
    marca: marca ?? undefined,
    cuotas,
    lote,
    cupon,
    cliente: cliente ?? undefined,
  })
  const falta = $derived(faltaEnPago(pago, total))

  async function guardar(): Promise<void> {
    if (await venta.guardar(pago)) location.hash = SIN_SISTEMA
  }
</script>

<Barra titulo="Cobrar" atras={() => (location.hash = SIN_SISTEMA)} />
<Franja estado={franja} precios />
<main class="cuerpo">
  <div class="placa"><small>Total</small><strong>{plata(total)}</strong>{#if medio === 'TARJETA'}<em>Tecleá este importe en la terminal</em>{/if}</div>
  <div class="opciones" role="group" aria-label="Medio de pago">
    {#each medios as m, n (m)}
      <button
        type="button"
        class={['btn', medio === m ? 'tonal' : 'borde', n === medios.length - 1 && medios.length % 2 === 1 && 'solo']}
        aria-pressed={medio === m}
        disabled={venta.ocupado}
        onclick={() => {
          medio = m
          venta.olvidarError()
        }}>{#if medio === m}<Icono nombre="tilde" />{/if}{NOMBRE_MEDIO[m]}</button
      >
    {/each}
  </div>

  {#if medio === 'EFECTIVO'}
    <label class="campo importe" class:mal={recibido !== null && !vuelto.cubre}>
      <span>Paga con</span>
      <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="paga-con" bind:value={paga} /></span>
      {#if recibido !== null && !vuelto.cubre}
        <span class="ayuda" role="alert"><Icono nombre="error" />Faltan {plata(total - recibido)}.</span>
      {:else if recibido === null}
        <span class="ayuda" role="alert"><Icono nombre="error" />Escribí un importe.</span>
      {/if}
    </label>
    <div class="chips" role="group" aria-label="Billetes">
      <button type="button" class="chip" aria-pressed={paga.trim() === ''} onclick={() => (paga = '')}>Justo</button>
      {#each billetesPara(total) as b (b)}
        <button type="button" class="chip" aria-pressed={recibido === b} onclick={() => (paga = centavosAEntrada(b))}>{plata(b)}</button>
      {/each}
    </div>
    <div class="panel datos"><div class="dato grande"><span>Vuelto</span><b>{vuelto.cubre ? plata(vuelto.vueltoCentavos) : ''}</b></div></div>
  {:else if medio === 'FIADO'}
    {#if cliente}
      <div class="panel">
        <div class="renglon">
          <Icono nombre="persona" /><span class="t"><b>{cliente.nombre}</b><small>{leQueda(cliente)}</small></span>
          <button type="button" class="btn texto" disabled={venta.ocupado} onclick={() => (cliente = null)}>Cambiar</button>
        </div>
      </div>
      {#if exceso > 0}
        <div class="caja-aviso aten" role="status">
          <b><Icono nombre="alerta" />Se pasa del límite por {plata(exceso)}</b>Se puede guardar. El Dueño lo autoriza al pasarla a la caja.
        </div>
      {/if}
    {:else}
      <label class="campo">
        <span>Cliente</span>
        <span class="caja"><Icono nombre="buscar" /><input type="search" name="cliente" autocomplete="off" bind:value={busqueda} /></span>
      </label>
      {#if encontrados !== null && encontrados.length === 0}
        <p class="nota">No hay clientes con ese nombre.</p>
      {:else if encontrados !== null}
        <div class="panel" role="radiogroup" aria-label="Clientes">
          {#each encontrados.slice(0, MAX_CLIENTES) as c (c.id)}
            <button type="button" class="renglon" role="radio" aria-checked="false" onclick={() => (cliente = c)}>
              <span class="t"><b>{c.nombre}</b><small>{leQueda(c)}</small></span>
            </button>
          {/each}
        </div>
      {/if}
    {/if}
  {:else}
    <CuentaQueCobra
      cuentas={cuentas.map((c) => ({ id: c.id, nombre: c.nombre, alias: medio === 'QR' ? 'QR impreso suelto' : null }))}
      elegida={cuenta && { id: cuenta.id, nombre: cuenta.nombre, alias: medio === 'QR' ? 'QR impreso suelto' : null }}
      ocupado={venta.ocupado}
      elegir={(id) => (cuentaElegida = id)}
    />
    {#if medio === 'TRANSFERENCIA'}
      <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />El celular no puede comprobar el pago</b>Mirá el comprobante en el celular del cliente.</div>
    {:else if medio === 'QR'}
      <div class="caja-aviso aten" role="status">
        <b><Icono nombre="alerta" />Usá el QR impreso suelto</b>El de la caja no cobra sin sistema. El celular no puede comprobar el pago.
      </div>
    {:else}
      <div class="chips baja" role="group" aria-label="Marca">
        {#each MARCAS as m (m)}<button type="button" class="chip" aria-pressed={marca === m} onclick={() => (marca = m)}>{m}</button>{/each}
      </div>
      <div class="chips baja" role="group" aria-label="Cuotas">
        <span class="rot" aria-hidden="true">Cuotas</span>
        {#each CUOTAS as c (c)}<button type="button" class="chip" aria-pressed={cuotas === c} onclick={() => (cuotas = c)}>{c}</button>{/each}
      </div>
      {#if venta.comoVende?.controlarLotes}
        <div class="dos">
          <label class="campo">
            <span>Lote (opcional)</span><span class="caja"><input type="text" inputmode="numeric" name="lote" autocomplete="off" maxlength="20" bind:value={lote} /></span>
          </label>
          <label class="campo">
            <span>Cupón (opcional)</span><span class="caja"><input type="text" inputmode="numeric" name="cupon" autocomplete="off" maxlength="20" bind:value={cupon} /></span>
          </label>
        </div>
        {#if marca !== null && falta}<p class="fallo" role="alert"><Icono nombre="error" />{falta}</p>{/if}
      {/if}
    {/if}
  {/if}

  {#if venta.error}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
</main>
<div class="pie-fijo-app">
  {#if medio === 'TARJETA'}<button type="button" class="btn texto" onclick={() => (verPasos = true)}>Pasos del Point</button>{/if}
  <button type="button" class="btn lleno principal crece" use:sinToqueTemprano disabled={venta.ocupado || falta !== null} onclick={() => void guardar()}>Guardar la venta</button>
</div>

{#if verPasos}
  <Hoja titulo="Pasos del Point" cerrar={() => (verPasos = false)}>
    <div class="panel">
      {#each PASOS as p, n (p)}<div class="renglon largo"><b class="num">{n + 1}</b><span class="t"><b>{p}</b></span></div>{/each}
    </div>
    {#snippet pie()}<button type="button" class="btn lleno principal" onclick={() => (verPasos = false)}>Entendido</button>{/snippet}
  </Hoja>
{/if}
