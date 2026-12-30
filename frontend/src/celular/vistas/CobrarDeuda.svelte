<script lang="ts">
  // Láminas 04e «Cobrar una deuda» y «Cobro hecho». Lo que se sabe del cobro manda sobre la dirección.
  import { onMount } from 'svelte'
  import type { Api } from '../../lib/api'
  import { crearClienteClientesApi, type Cliente } from '../../lib/clientesApi'
  import { centavosAEntrada } from '../../lib/dinero'
  import Barra from '../componentes/Barra.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import CuentaQueCobra from '../componentes/CuentaQueCobra.svelte'
  import DialogoRepetida from '../componentes/DialogoRepetida.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Franja from '../componentes/Franja.svelte'
  import HojaPin from '../componentes/HojaPin.svelte'
  import Icono from '../componentes/Icono.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { textoFallo } from '../lib/avisos'
  import { plata } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import { sinToqueTemprano } from '../lib/toqueTemprano'
  import { COBRO_ANTERIOR, type DeudaCelular, type MedioDeuda } from '../stores/deuda.svelte'
  import CorteCobro from './CorteCobro.svelte'
  import DeudaHecha from './DeudaHecha.svelte'
  import EsperaCobro from './EsperaCobro.svelte'

  let { api, deuda, id, rol, franja }: { api: Api; deuda: DeudaCelular; id: number; rol: Rol; franja: 'conectado' | 'sin_red' } = $props()

  const clientes = $derived(crearClienteClientesApi(api))
  let cliente = $state.raw<Cliente | null>(null)
  let errorCliente = $state<string | null>(null)
  let paga = $state('')
  let medio = $state<MedioDeuda>('EFECTIVO')
  let cuentaElegida = $state<number | null>(null)
  let queda = $state<number | null>(null)
  /** «Atrás» desde «Se cortó la conexión»: se vuelve a la cuenta. */
  const aLaCuenta = () => (location.hash = `#/mas/clientes/${id}`)

  const debe = $derived(cliente?.saldoCentavos ?? 0)
  const monto = $derived(leerMonto(paga))
  const valido = $derived(monto !== null && monto > 0 && monto <= debe)
  const transferencia = $derived(deuda.cuentas.filter((c) => c.admiteTransferencia))
  // El QR no se cobra a mano desde el celular.
  const qr = $derived(deuda.cuentas.filter((c) => c.admiteQr && c.buscaQr))
  const medios = $derived<{ id: MedioDeuda; texto: string }[]>([
    { id: 'EFECTIVO', texto: 'Efectivo' },
    ...(transferencia.length > 0 ? [{ id: 'TRANSFERENCIA' as const, texto: 'Transferencia' }] : []),
    ...(qr.length > 0 ? [{ id: 'QR' as const, texto: 'QR' }] : []),
  ])
  const cuentas = $derived(medio === 'QR' ? qr : transferencia)
  const cuenta = $derived(cuentas.find((c) => c.id === cuentaElegida) ?? cuentas[0])

  async function leerCliente(): Promise<void> {
    errorCliente = null
    try {
      cliente = await clientes.obtener(id)
    } catch (e) {
      errorCliente = textoFallo(e)
    }
  }

  /** La deuda pudo cambiar (un cobro anterior que ya había entrado): se vuelve a leer. */
  async function releer<T>(hacer: Promise<T>): Promise<T> {
    const r = await hacer
    if (deuda.fase === 'libre') {
      if (deuda.error === COBRO_ANTERIOR) paga = ''
      void leerCliente()
    }
    return r
  }

  // Lo que queda debiendo lo dice el servidor.
  let vuelta = 0
  $effect(() => {
    const [m, como] = [valido ? monto : null, medio]
    const mia = ++vuelta
    queda = null
    if (m === null) return
    const espera = setTimeout(async () => {
      try {
        const r = await clientes.previaCobroCC(id, m, como)
        if (mia === vuelta) queda = r.vaADeberCentavos
      } catch {
        // sin la vista previa se puede cobrar igual: el servidor valida
      }
    }, 250)
    return () => clearTimeout(espera)
  })

  onMount(() => {
    void leerCliente()
    void deuda.entrar(id)
    const volver = () => {
      if (document.visibilityState === 'visible') void deuda.entrar(id)
    }
    document.addEventListener('visibilitychange', volver)
    return () => {
      document.removeEventListener('visibilitychange', volver)
      deuda.salir()
    }
  })
</script>

{#if deuda.fase === 'hecha'}
  <DeudaHecha {deuda} {franja} listo={() => (location.hash = `#/mas/clientes/${deuda.hecha?.clienteId ?? id}`)} />
{:else if deuda.fase === 'espera'}
  <EsperaCobro venta={deuda} {franja} vuelve="La deuda queda como estaba." alCancelar={() => void leerCliente()} />
{:else if deuda.fase === 'corte' || deuda.fase === 'no_quedo'}
  <CorteCobro
    venta={deuda}
    {franja}
    verTicket={aLaCuenta}
    volver={(aCobrar) => (aCobrar ? void leerCliente() : aLaCuenta())}
    textos={{
      noQuedo: 'El cobro no quedó hecho',
      sigue: 'La deuda sigue como estaba.',
      noSabemos: 'No sabemos si el cobro quedó hecho',
      dondeSeVe: 'No cobres de nuevo. Se ve en la PC, en Clientes.',
      comprobando: 'Comprobando si el cobro quedó hecho…',
      volver: 'Ver la cuenta',
    }}
  />
{:else}
  <Barra titulo="Cobrar la deuda" atras={aLaCuenta} />
  <Franja estado={franja} />
  <main class="cuerpo">
    {#if errorCliente}
      <p class="fallo" role="alert"><Icono nombre="error" />{errorCliente}</p>
      <button type="button" class="btn borde ancho" onclick={() => void leerCliente()}>Probar de nuevo</button>
    {:else if !cliente}
      <Esqueleto />
    {:else}
      <div class="panel datos"><div class="dato"><span>{cliente.nombre} debe</span><b>{plata(debe)}</b></div></div>
      <label class="campo importe" class:mal={paga.trim() !== '' && !valido}>
        <span>Paga</span>
        <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="paga-deuda" bind:value={paga} /></span>
        {#if paga.trim() !== '' && !valido}
          <span class="ayuda" role="alert"><Icono nombre="error" />{monto !== null && monto > debe ? `Debe ${plata(debe)}.` : 'Escribí un importe.'}</span>
        {/if}
      </label>
      <div class="chips" role="group" aria-label="Importe">
        <button type="button" class="chip" aria-pressed={monto === debe} disabled={debe <= 0} onclick={() => (paga = centavosAEntrada(debe))}>Todo</button>
      </div>
      <div class="opciones" role="group" aria-label="Medio de pago">
        {#each medios as m (m.id)}
          <button type="button" class="btn {medio === m.id ? 'tonal' : 'borde'}" aria-pressed={medio === m.id} disabled={deuda.ocupado} onclick={() => (medio = m.id)}>
            {#if medio === m.id}<Icono nombre="tilde" />{/if}{m.texto}
          </button>
        {/each}
      </div>
      {#if medio !== 'EFECTIVO'}
        <CuentaQueCobra {cuentas} elegida={cuenta} ocupado={deuda.ocupado} elegir={(c) => (cuentaElegida = c)} />
      {/if}
      <div class="panel datos"><div class="dato grande"><span>Queda debiendo</span><b>{queda === null ? '' : plata(queda)}</b></div></div>
    {/if}
    {#if deuda.error}<p class="fallo" role="alert"><Icono nombre="error" />{deuda.error}</p>{/if}
  </main>
  <div class="pie-fijo-app">
    <button
      type="button"
      class="btn lleno principal crece"
      use:sinToqueTemprano
      disabled={deuda.ocupado || !valido || franja === 'sin_red' || (medio !== 'EFECTIVO' && !cuenta)}
      onclick={() => void releer(deuda.cobrar({ clienteId: id, montoCentavos: monto!, medio, cuentaId: cuenta?.id }))}
    >
      {#if deuda.ocupado}<span class="gira"></span>Cobrando…{:else}Cobrar{valido ? ` ${plata(monto!)}` : ''}{/if}
    </button>
  </div>
{/if}

{#if deuda.manual && (deuda.fase === 'libre' || deuda.fase === 'espera')}
  <HojaPin
    titulo="Cargar a mano"
    nota="Mirá el comprobante en el celular del cliente."
    boton="Cargar a mano"
    conPin={rol !== 'DUENO'}
    ocupado={deuda.ocupado}
    accion={(pin) => releer(deuda.cargarAMano(pin))}
    cerrar={() => deuda.cerrarAMano()}
  />
{/if}

{#if deuda.confirmaConPin && deuda.fase === 'espera'}
  <HojaPin
    titulo="Confirmar"
    nota="Esta transferencia puede ser de otro pago cargado a mano."
    boton="Confirmar"
    conPin
    ocupado={deuda.ocupado}
    accion={(pin) => deuda.confirmar(pin)}
    cerrar={() => deuda.cerrarPinConfirmar()}
  />
{/if}

{#if deuda.repetida}
  <DialogoRepetida {...deuda.repetida} responder={deuda.responderRepetida} />
{/if}
