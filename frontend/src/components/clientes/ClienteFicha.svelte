<script lang="ts">
  // Cuenta del cliente (T-DIS-06 carril B; lienzo ClienteFicha): subpantalla #/clientes/<id> con miga, tarjetas
  // Debe / Límite / Le quedan, y los movimientos con el saldo corrido y el nº de ticket que calcula el backend
  // (`saldo_despues_centavos`, `venta_numero_ticket`). «Cobrar $…» abre el cobro de cuenta de la caja (todos los medios); WhatsApp es secundario
  // (el verde es solo de cobrar). RF-21, RF-44, RF-71, RN-22, Sección 11.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, MovimientoCC, ResultadoCobroCC } from '../../lib/clientesApi'
  import { columnasMovimiento, fechaHoraCorta, tarjetasCuenta, textoMovimiento } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { MENSAJE_SIN_TURNO_COBRO } from '../../lib/cobroCuentaVista'
  import { hrefGestion } from '../../lib/gestion'
  import { urlWhatsAppPago, urlWhatsAppRecordatorio } from '../../lib/whatsapp'
  import { turno } from '../../stores/turno.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ModalCobroCuenta from './ModalCobroCuenta.svelte'
  import { mensajeError } from './errores'

  interface Props {
    id: number
    clientesApi: ClienteClientesApi
  }
  let { id, clientesApi }: Props = $props()

  // Lienzo ClienteFicha: 130/1fr/120/120/120.
  const COLUMNAS = 'grid-cols-[8.125em_minmax(0,1fr)_7.5em_7.5em_7.5em]'

  let cliente = $state<Cliente | null>(null)
  let movimientos = $state<MovimientoCC[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let editando = $state(false)
  let cobrando = $state(false)
  let avisoTurno = $state<string | null>(null)
  let ultimoCobro = $state<ResultadoCobroCC | null>(null)

  const plazoGeneralDias = $derived(cliente !== null && cliente.plazoDias === null ? cliente.plazoEfectivoDias : null)
  const tarjetas = $derived(cliente ? tarjetasCuenta(cliente) : [])
  const turnoAbierto = $derived(turno.estado.carga === 'abierto')
  const debe = $derived(cliente !== null && cliente.saldoCentavos > 0)
  const urlSaldo = $derived(cliente && debe ? urlWhatsAppRecordatorio(cliente.telefono, cliente.nombre, cliente.saldoCentavos, cliente.antiguedad?.vencidoCentavos) : null)
  // Lienzo ClienteFicha: solo «Clientes › Movimientos de la cuenta» (relevamiento completo 43); el teléfono y el
  // DNI/CUIT se ven y se cambian en «Editar», como el lienzo, que no los muestra en la cuenta.
  const miga = [{ texto: 'Clientes', href: hrefGestion('clientes') }, { texto: 'Movimientos de la cuenta' }]
  const urlComprobante = $derived(
    ultimoCobro
      ? urlWhatsAppPago(ultimoCobro.cliente.telefono, ultimoCobro.cliente.nombre, ultimoCobro.pago.montoCentavos, ultimoCobro.saldoActualCentavos)
      : null,
  )

  async function cargar(): Promise<void> {
    try {
      // El cliente sale de GET /api/clientes/{id} (con antigüedad y plazo); los movimientos, de su propia ruta.
      const [r, c] = await Promise.all([clientesApi.listarMovimientos(id), clientesApi.obtener(id)])
      cliente = c
      movimientos = r.movimientos
      error = null
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  /** «Cobrar $…»: abre el mismo modal de la caja (Alt+W) con este cliente; sin turno avisa y no abre (RF-21, RN-22). */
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
  }

  onMount(() => {
    void turno.cargar()
    void cargar()
  })
</script>

<CabeceraGestion titulo={cliente?.nombre ?? 'Cuenta del cliente'} {miga}>
  {#snippet acciones()}
    {#if cliente}
      <button type="button" class="boton-gestion" onclick={() => (editando = true)}>Editar</button>
      {#if urlSaldo !== null}
        <a class="boton-gestion" href={urlSaldo} target="_blank" rel="noopener noreferrer">Enviar saldo por WhatsApp</a>
      {/if}
      {#if cliente.activo && debe}
        <button type="button" class="boton-gestion-cobrar" data-testid="cobrar-cuenta" onclick={() => void abrirCobro()}
          >Cobrar {formatearPantalla(cliente.saldoCentavos)}</button
        >
      {/if}
    {/if}
  {/snippet}
</CabeceraGestion>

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
        <a class="boton-fila border-current bg-transparent font-bold text-current" href={urlComprobante} target="_blank" rel="noopener noreferrer">Enviar comprobante por WhatsApp</a>
      {/if}
    {/snippet}
  </AvisoGestion>
{/if}
{#if cliente && !cliente.activo}
  <AvisoGestion tono="info" texto="Este cliente está dado de baja. Para volver a usarlo, tocá Editar y Reactivar." />
{:else if cliente && debe && turno.estado.carga === 'sin_turno'}
  <AvisoGestion tono="info" texto="Para cobrarle, primero abrí el turno en la caja." />
{/if}

{#if tarjetas.length > 0}
  <div class="grid shrink-0 {tarjetas.length === 3 ? 'grid-cols-3' : 'grid-cols-2'} gap-[0.75em]" data-testid="tarjetas-cuenta">
    {#each tarjetas as t (t.rotulo)}
      <TarjetaResumen rotulo={t.rotulo} cifra={t.cifra} tono={t.tono} />
    {/each}
  </div>
{/if}

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Movimiento' }, { texto: 'Compra', alinear: 'derecha' }, { texto: 'Pago', alinear: 'derecha' }, { texto: 'Saldo', alinear: 'derecha' }]}
  etiqueta="Movimientos de la cuenta"
  testid="tabla-movimientos"
  vacia={!cargando && movimientos.length === 0}
>
  {#each movimientos as m (m.id)}
    {@const col = columnasMovimiento(m)}
    <FilaGestion columnas={COLUMNAS} testid="movimiento-fila">
      <span role="cell" class="celda-gestion">{fechaHoraCorta(m.fechaHora)}</span>
      <span role="cell" class="celda-gestion">{textoMovimiento(m)}</span>
      <span role="cell" class="celda-gestion text-right">{col.compra}</span>
      <span role="cell" class="celda-gestion text-right">{col.pago}</span>
      <span role="cell" class="celda-gestion text-right">{col.saldo}</span>
    </FilaGestion>
  {/each}
  {#snippet vacio()}<EstadoVacio texto="Todavía no hay movimientos." testid="movimientos-vacio" />{/snippet}
</TablaGestion>

{#if editando && cliente}
  <ModalCliente
    {cliente}
    {clientesApi}
    {plazoGeneralDias}
    alGuardar={() => {
      editando = false
      void cargar()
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
