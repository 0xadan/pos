<script lang="ts">
  // Láminas 04e «Cobrar»: un solo medio y por todo el total. El PIN se pide solo cuando corresponde.
  import type { Cliente } from '../../lib/clientesApi'
  import { calcularVueltoEfectivo } from '../../lib/cobro'
  import { centavosAEntrada } from '../../lib/dinero'
  import Barra from '../componentes/Barra.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import CuentaQueCobra from '../componentes/CuentaQueCobra.svelte'
  import Franja from '../componentes/Franja.svelte'
  import HojaPin from '../componentes/HojaPin.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { textoFallo } from '../lib/avisos'
  import { billetesPara, excesoDeLimite } from '../lib/cobroCelular'
  import { plata } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import { sinToqueTemprano } from '../lib/toqueTemprano'
  import type { Medio } from '../lib/ventaPendiente'
  import { QR_OCUPADO, type VentaCelular } from '../stores/venta.svelte'

  let { venta, rol, franja }: { venta: VentaCelular; rol: Rol; franja: 'conectado' | 'sin_red' } = $props()

  const total = $derived(venta.ticket?.totalFinalCentavos ?? 0)
  const transferencia = $derived(venta.cuentas.filter((c) => c.admiteTransferencia))
  // El QR no se cobra a mano desde el celular.
  const qr = $derived(venta.cuentas.filter((c) => c.admiteQr && c.buscaQr))
  const medios = $derived<{ id: Medio; texto: string }[]>([
    { id: 'EFECTIVO', texto: 'Efectivo' },
    ...(transferencia.length > 0 ? [{ id: 'TRANSFERENCIA' as const, texto: 'Transferencia' }] : []),
    ...(qr.length > 0 ? [{ id: 'QR' as const, texto: 'QR' }] : []),
    ...(venta.fiado ? [{ id: 'FIADO' as const, texto: 'Fiado' }] : []),
  ])

  // ── Efectivo ──
  let paga = $state('')
  const recibido = $derived(paga.trim() === '' ? total : leerMonto(paga))
  const vuelto = $derived(calcularVueltoEfectivo(total, recibido ?? 0))

  // ── Cuenta ──
  let cuentaElegida = $state<number | null>(null)
  const cuentas = $derived(venta.medio === 'QR' ? qr : transferencia)
  const cuenta = $derived(cuentas.find((c) => c.id === cuentaElegida) ?? cuentas[0])

  // ── Fiado ──
  let busqueda = $state('')
  let clientes = $state.raw<Cliente[] | null>(null)
  let errorClientes = $state<string | null>(null)
  let vuelta = 0
  const cliente = $derived(venta.ticket?.cliente ?? null)
  const exceso = $derived(cliente ? excesoDeLimite(cliente.saldoCentavos, total, cliente.limiteCentavos) : 0)
  let pidiendo = $state(false)

  $effect(() => {
    const q = busqueda.trim()
    const mia = ++vuelta
    errorClientes = null
    if (venta.medio !== 'FIADO' || q === '') {
      clientes = null
      return
    }
    const espera = setTimeout(async () => {
      try {
        const r = await venta.listarClientes(q)
        if (mia === vuelta) clientes = r
      } catch (e) {
        if (mia === vuelta) errorClientes = textoFallo(e)
      }
    }, 250)
    return () => clearTimeout(espera)
  })

  async function cobrar(): Promise<void> {
    if (venta.medio === 'FIADO') {
      if (exceso > 0) {
        pidiendo = true
        return
      }
      const r = await venta.cobrar()
      if (r && !r.ok && r.codigo === 'pin_requerido') pidiendo = true
      return
    }
    await venta.cobrar(venta.medio === 'EFECTIVO' ? { recibidoCentavos: recibido ?? undefined } : { cuentaId: cuenta?.id })
  }

  const listo = $derived(
    venta.medio === 'EFECTIVO' ? recibido !== null && vuelto.cubre : venta.medio === 'FIADO' ? cliente !== null : cuenta !== undefined,
  )
  const textoBoton = $derived(
    venta.medio === 'EFECTIVO'
      ? 'Cobrar'
      : venta.medio === 'TRANSFERENCIA'
        ? 'Cobrar con transferencia'
        : venta.medio === 'QR'
          ? 'Cobrar con QR'
          : 'Anotar en su cuenta',
  )
</script>

<Barra titulo="Cobrar" atras={() => (location.hash = '#/mas/vender')} />
<Franja estado={franja} />
<main class="cuerpo">
  <div class="placa"><small>Total</small><strong>{plata(total)}</strong></div>
  <div class="opciones" role="group" aria-label="Medio de pago">
    {#each medios as m (m.id)}
      <button
        type="button"
        class="btn {venta.medio === m.id ? 'tonal' : 'borde'}"
        aria-pressed={venta.medio === m.id}
        disabled={venta.ocupado}
        onclick={() => (venta.medio = m.id)}
      >
        {#if venta.medio === m.id}<Icono nombre="tilde" />{/if}{m.texto}
      </button>
    {/each}
  </div>

  {#if venta.medio === 'EFECTIVO'}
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
  {:else if venta.medio === 'TRANSFERENCIA' || venta.medio === 'QR'}
    {#if venta.error === QR_OCUPADO && venta.medio === 'QR'}
      <div class="caja-aviso aten" role="status"><b><Icono nombre="alerta" />{QR_OCUPADO}</b>Esperá o elegí otro medio.</div>
    {/if}
    <CuentaQueCobra {cuentas} elegida={cuenta} ocupado={venta.ocupado} elegir={(id) => (cuentaElegida = id)} />
  {:else if cliente}
    <div class="panel">
      <div class="renglon">
        <Icono nombre="persona" /><span class="t"><b>{cliente.nombre}</b></span>
        <button type="button" class="btn texto" disabled={venta.ocupado} onclick={() => void venta.cliente(null)}>Cambiar</button>
      </div>
    </div>
    <div class="panel datos">
      <div class="dato"><span>Debe</span><b>{plata(cliente.saldoCentavos)}</b></div>
      <div class="dato grande"><span>Con esta venta</span><b>{plata(cliente.saldoCentavos + total)}</b></div>
      <div class="dato"><span>Límite</span><b>{plata(cliente.limiteCentavos)}</b></div>
    </div>
  {:else}
    <label class="campo">
      <span>Cliente</span>
      <span class="caja"><Icono nombre="buscar" /><input type="search" name="cliente" autocomplete="off" bind:value={busqueda} /></span>
    </label>
    {#if errorClientes}<p class="fallo" role="alert"><Icono nombre="error" />{errorClientes}</p>{/if}
    {#if clientes !== null && clientes.length === 0}
      <p class="nota">No hay clientes con ese nombre.</p>
    {:else if clientes !== null}
      <div class="panel" role="radiogroup" aria-label="Clientes">
        {#each clientes as c (c.id)}
          <button type="button" class="renglon" role="radio" aria-checked="false" disabled={venta.ocupado} onclick={() => void venta.cliente(c.id)}>
            <span class="t"
              ><b>{c.nombre}</b><small>{c.saldoCentavos > 0 ? `Debe ${plata(c.saldoCentavos)}` : 'No debe'} · límite {plata(c.limiteCentavos)}</small></span
            >
          </button>
        {/each}
      </div>
    {/if}
  {/if}

  {#if venta.error && venta.error !== QR_OCUPADO}<p class="fallo" role="alert"><Icono nombre="error" />{venta.error}</p>{/if}
</main>
<div class="pie-fijo-app">
  <button
    type="button"
    class="btn lleno principal crece"
    use:sinToqueTemprano
    disabled={venta.ocupado || !listo || franja === 'sin_red' || venta.pendiente() !== null}
    onclick={() => void cobrar()}
  >
    {#if venta.ocupado}<span class="gira"></span>Cobrando…{:else}{textoBoton}{/if}
  </button>
</div>

{#if pidiendo && cliente}
  <HojaPin
    titulo={exceso > 0 ? `Pasa su límite por ${plata(exceso)}` : 'Anotar en su cuenta'}
    boton="Anotar igual"
    conPin={rol !== 'DUENO'}
    ocupado={venta.ocupado}
    accion={(pin) => venta.cobrar({ pin })}
    cerrar={() => (pidiendo = false)}
  />
{/if}
