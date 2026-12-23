<script lang="ts">
  // Cuenta del cliente en el panel de la derecha de Clientes (lienzo 00f4, CliCuentaPanel «cuenta» y «cobrado»; RF-21, RF-44, RF-71,
  // RN-22): arriba el avatar, el nombre, «teléfono · DNI», «Editar» y «Cobrar»; abajo el aviso de «Cobro registrado», las tarjetas
  // Debe / Límite de fiado / Le quedan, «Enviar el saldo por WhatsApp» y los movimientos con el saldo corrido que calcula el backend.
  // «Cobrar» abre el cobro de cuenta de la caja (todos los medios).
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, MovimientoCC, ResultadoCobroCC } from '../../lib/clientesApi'
  import { MENSAJE_SIN_TURNO_COBRO } from '../../lib/cobroCuentaVista'
  import { columnasMovimiento, fechaMovimiento, tarjetasCuenta, textoMovimiento } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { ErrorApi } from '../../lib/api'
  import { hrefGestion } from '../../lib/gestion'
  import { hoyAR } from '../compras/fecha'
  import { iniciales } from '../../lib/iniciales'
  import { urlWhatsAppPago, urlWhatsAppRecordatorio } from '../../lib/whatsapp'
  import { turno } from '../../stores/turno.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import PanelVacio from '../gestion/PanelVacio.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ModalCobroCuenta from './ModalCobroCuenta.svelte'
  import { mensajeError } from './errores'

  interface Props {
    id: number
    clientesApi: ClienteClientesApi
    /** Algo cambió en la cuenta (editó, cobró, reactivó): la pantalla recarga la lista. */
    alCambiar: () => void
    /** El cliente tal como está en la lista, para mostrarlo ya mientras llega su cuenta. */
    inicial?: Cliente | null
  }
  let { id, clientesApi, alCambiar, inicial = null }: Props = $props()

  const hoy = hoyAR()
  // Arranca con lo que ya trae la lista (nombre, saldo, límite): al pasar de un cliente a otro no se ve un panel vacío.
  // svelte-ignore state_referenced_locally
  let cliente = $state<Cliente | null>(inicial)
  let movimientos = $state<MovimientoCC[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  /** El cliente del enlace no existe (404): se muestra «No encontramos ese cliente». */
  let noExiste = $state(false)
  let reactivando = $state(false)
  let editando = $state(false)
  let cobrando = $state(false)
  let avisoTurno = $state<string | null>(null)
  let ultimoCobro = $state<ResultadoCobroCC | null>(null)

  const plazoGeneralDias = $derived(cliente !== null && cliente.plazoDias === null ? cliente.plazoEfectivoDias : null)
  const tarjetas = $derived(cliente ? tarjetasCuenta(cliente) : [])
  const turnoAbierto = $derived(turno.estado.carga === 'abierto')
  const debe = $derived(cliente !== null && cliente.saldoCentavos > 0)
  const urlSaldo = $derived(cliente && debe ? urlWhatsAppRecordatorio(cliente.telefono, cliente.nombre, cliente.saldoCentavos, cliente.antiguedad?.vencidoCentavos) : null)
  const urlComprobante = $derived(
    ultimoCobro ? urlWhatsAppPago(ultimoCobro.cliente.telefono, ultimoCobro.cliente.nombre, ultimoCobro.pago.montoCentavos, ultimoCobro.saldoActualCentavos) : null,
  )
  /** «28123456» → «28.123.456» (solo si son 7 u 8 dígitos; un CUIT u otro documento queda como está). */
  function puntosDni(d: string): string {
    return /^\d{7,8}$/.test(d) ? d.replace(/\B(?=(\d{3})+$)/g, '.') : d
  }
  const sub = $derived(cliente ? [cliente.telefono, cliente.docNro ? `DNI ${puntosDni(cliente.docNro)}` : null].filter((t) => t !== null && t !== '').join(' · ') || 'Sin teléfono' : '')

  async function cargar(): Promise<void> {
    try {
      const [r, c] = await Promise.all([clientesApi.listarMovimientos(id), clientesApi.obtener(id)])
      cliente = c
      movimientos = r.movimientos
      error = null
      noExiste = false
    } catch (e) {
      if (e instanceof ErrorApi && e.estado === 404 && cliente === null) noExiste = true
      else error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  /** «Cobrar»: abre el mismo modal de la caja (Alt+W) con este cliente; sin turno avisa y no abre (RF-21, RN-22). */
  async function abrirCobro(): Promise<void> {
    if (turno.estado.carga === 'cargando') return
    // Otra pantalla pudo cerrar el turno desde que se abrió la ficha: se relee antes de abrir el cobro.
    await turno.cargar()
    if (turno.estado.carga === 'error') {
      avisoTurno = 'No se pudo consultar el turno. Probá de nuevo.'
      return
    }
    if (!turnoAbierto) {
      avisoTurno = MENSAJE_SIN_TURNO_COBRO
      return
    }
    avisoTurno = null
    cobrando = true
  }

  // El modal sigue abierto con el resultado (T-PC6-15); «Cerrar» lo cierra. La cuenta se relee ya.
  function alCobrar(r: ResultadoCobroCC): void {
    ultimoCobro = r
    void cargar()
    alCambiar()
  }

  async function reactivar(): Promise<void> {
    if (reactivando) return
    reactivando = true
    try {
      await clientesApi.reactivar(id)
      await cargar()
      alCambiar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      reactivando = false
    }
  }

  onMount(() => {
    void turno.cargar()
    void cargar()
  })
</script>

{#if noExiste}
  <PanelVacio etiqueta="Cliente" titulo="No encontramos ese cliente" sub="Puede que lo hayan borrado o que el enlace esté mal." testid="cliente-no-existe">
    <a class="boton-gestion self-start" href={hrefGestion('clientes')} data-testid="cliente-volver-lista">Volver a la lista</a>
  </PanelVacio>
{:else}
<PanelFicha etiqueta="Cuenta del cliente" titulo={cliente?.nombre ?? 'Cuenta del cliente'} {sub} testid="cuenta-cliente">
  {#snippet icono()}
    {#if cliente}
      <span
        aria-hidden="true"
        class="flex size-[3.5em] flex-none items-center justify-center rounded-full text-[1.1875em] font-bold {debe ? 'bg-aviso-fondo text-aviso-texto' : 'bg-superficie-2 text-tinta-suave'}"
        >{iniciales(cliente.nombre)}</span
      >
    {/if}
  {/snippet}
  {#snippet acciones()}
    <a class="boton-gestion order-last flex !h-[2.75em] !w-[2.75em] items-center justify-center !px-0" href={hrefGestion('clientes')} aria-label="Cerrar la cuenta y volver al resumen" title="Volver al resumen" data-testid="cliente-cerrar">
      <svg aria-hidden="true" class="size-[1.125em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18" /></svg>
    </a>
    {#if cliente}
      <button type="button" class="boton-gestion !h-[2.75em]" data-testid="cliente-editar" onclick={() => (editando = true)}>Editar</button>
      {#if !cliente.activo}
        <button type="button" class="boton-gestion-primario !h-[2.75em]" data-testid="cliente-reactivar" disabled={reactivando} onclick={() => void reactivar()}>Reactivar</button>
      {:else if debe}
        <button type="button" class="boton-gestion-primario !h-[2.75em]" data-testid="cobrar-cuenta" aria-label="Cobrar {formatearPantalla(cliente.saldoCentavos)}" onclick={() => void abrirCobro()}>Cobrar</button>
      {/if}
    {/if}
  {/snippet}

  <div class="flex min-h-0 flex-1 flex-col gap-[0.75em] overflow-y-auto px-[1.125em] py-[0.875em]">
    {#if error}
      <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
    {/if}
    {#if avisoTurno}
      <AvisoGestion tono="aviso" texto={avisoTurno} onCerrar={() => (avisoTurno = null)} testid="aviso-sin-turno" />
    {/if}
    {#if ultimoCobro}
      <AvisoGestion
        tono="exito"
        titulo="Cobro registrado: {formatearPantalla(ultimoCobro.pago.montoCentavos)}"
        texto="Vuelto: {formatearPantalla(ultimoCobro.pago.vueltoCentavos)} · Nuevo saldo: {formatearPantalla(ultimoCobro.saldoActualCentavos)}"
        onCerrar={() => (ultimoCobro = null)}
        testid="aviso-cobro"
      >
        {#snippet accion()}
          {#if urlComprobante !== null}
            <a class="boton-fila border-current bg-transparent font-bold text-current" href={urlComprobante} target="_blank" rel="noopener noreferrer">Enviar comprobante</a>
          {/if}
        {/snippet}
      </AvisoGestion>
    {/if}
    {#if cliente && !cliente.activo}
      <AvisoGestion tono="info" texto="Este cliente está dado de baja. Para volver a usarlo, tocá Reactivar." />
    {:else if cliente && debe && turno.estado.carga === 'sin_turno'}
      <AvisoGestion tono="info" texto="Para cobrarle, primero abrí el turno en la caja." />
    {/if}

    {#if tarjetas.length > 0}
      <div class="grid shrink-0 {tarjetas.length === 3 ? 'grid-cols-3' : 'grid-cols-2'} gap-[0.625em]" data-testid="tarjetas-cuenta">
        {#each tarjetas as t (t.rotulo)}
          <TarjetaResumen rotulo={t.rotulo} cifra={t.cifra} tono={t.tono} />
        {/each}
      </div>
    {/if}

    {#if urlSaldo !== null}
      <a class="boton-gestion self-start !h-[2.75em]" href={urlSaldo} target="_blank" rel="noopener noreferrer" data-testid="enviar-saldo"><svg class="size-[1.25em]" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a8 8 0 0 1-11.6 7.1L3 21l1.9-5.4A8 8 0 1 1 21 12z"></path></svg>Enviar el saldo por WhatsApp</a>
    {/if}

    <h3 class="m-0 mt-[0.25em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Movimientos</h3>
    <div role="table" aria-label="Movimientos de la cuenta" class="flex-none overflow-hidden rounded-[0.75em] border border-borde" data-testid="tabla-movimientos">
      <div role="row" class="grid h-[2.25em] grid-cols-[3.75em_minmax(0,1fr)_5.25em_5.25em_5.75em] items-center gap-[0.5em] border-b border-borde bg-suave px-[0.875em] [&>*]:text-[0.75em] font-bold tracking-[0.05em] text-tinta-2 uppercase">
        <span role="columnheader">Fecha</span>
        <span role="columnheader">Movimiento</span>
        <span role="columnheader" class="text-right">Compra</span>
        <span role="columnheader" class="text-right">Pago</span>
        <span role="columnheader" class="text-right">Saldo</span>
      </div>
      {#each movimientos as m (m.id)}
        {@const col = columnasMovimiento(m)}
        <div role="row" class="num grid min-h-[2.75em] grid-cols-[3.75em_minmax(0,1fr)_5.25em_5.25em_5.75em] items-center gap-[0.5em] border-b border-superficie-2 px-[0.875em] [&>*]:text-[0.9375em] {m.montoCentavos < 0 && fechaMovimiento(m.fechaHora, hoy) === 'Hoy' ? 'bg-[#f2f7f4]' : ''}" data-testid="movimiento-fila">
          <span role="cell" class="text-tinta-2">{fechaMovimiento(m.fechaHora, hoy)}</span>
          <span role="cell" class="truncate">{textoMovimiento(m)}</span>
          <span role="cell" class="text-right">{col.compra}</span>
          <span role="cell" class="text-right font-semibold text-exito-texto">{col.pago}</span>
          <b role="cell" class="text-right">{col.saldo}</b>
        </div>
      {:else}
        <p class="m-0 px-[0.875em] py-[0.875em] text-tinta-2" data-testid="movimientos-vacio">{cargando ? 'Cargando…' : 'Todavía no hay movimientos.'}</p>
      {/each}
    </div>
  </div>
</PanelFicha>
{/if}

{#if editando && cliente}
  <ModalCliente
    {cliente}
    {clientesApi}
    {plazoGeneralDias}
    alGuardar={() => {
      editando = false
      void cargar()
      alCambiar()
    }}
    alCerrar={() => (editando = false)}
  />
{/if}
{#if cobrando && cliente}
  <ModalCobroCuenta
    {cliente}
    {alCobrar}
    alCerrar={() => (cobrando = false)}
    alVerCuenta={() => {
      cobrando = false
      void cargar()
    }}
  />
{/if}
