<script lang="ts">
  // Ficha del cliente (L-Clientes, L-Cliente-de-baja, L-Sin-turno; RF-21, RF-44, RF-71, RF-86, RN-22): «WhatsApp»,
  // «Editar» y «Cobrar»; abajo los avisos, cuánto debe, su límite, lo más viejo y el último pago, los movimientos con el
  // saldo corrido que calcula el backend, sus datos y «Dar de baja el cliente». «Cobrar» abre el cobro de cuenta de la caja.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, MovimientoCC, ResultadoCobroCC } from '../../lib/clientesApi'
  import { MENSAJE_SIN_TURNO_COBRO } from '../../lib/cobroCuentaVista'
  import { diaMes, fechaHoraCorta, mesAnio, textoDocumento, textoMovimiento } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { ErrorApi } from '../../lib/api'
  import { hrefGestion } from '../../lib/gestion'
  import { normalizarTelefonoAR, urlWhatsAppPago } from '../../lib/whatsapp'
  import { turno } from '../../stores/turno.svelte'
  import Aviso from '../base/Aviso.svelte'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ModalCobroCuenta from './ModalCobroCuenta.svelte'
  import ModalEnviarSaldo from './ModalEnviarSaldo.svelte'
  import { mensajeError } from './errores'

  interface Props {
    id: number
    clientesApi: ClienteClientesApi
    comercio: string
    fiadoHabilitado: boolean
    /** Algo cambió en la cuenta (editó, cobró, reactivó): la pantalla recarga la lista. */
    alCambiar: () => void
    /** El cliente tal como está en la lista, para mostrarlo ya mientras llega su cuenta. */
    inicial?: Cliente | null
  }
  let { id, clientesApi, comercio, fiadoHabilitado, alCambiar, inicial = null }: Props = $props()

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
  const turnoAbierto = $derived(turno.estado.carga === 'abierto')
  const sinTurno = $derived(turno.estado.carga === 'sin_turno')
  const debe = $derived(cliente !== null && cliente.saldoCentavos > 0)
  const conTelefono = $derived(cliente !== null && normalizarTelefonoAR(cliente.telefono) !== null)
  const urlComprobante = $derived(
    ultimoCobro ? urlWhatsAppPago(ultimoCobro.cliente.telefono, ultimoCobro.cliente.nombre, ultimoCobro.pago.montoCentavos, ultimoCobro.saldoActualCentavos) : null,
  )
  const ultimoPago = $derived(movimientos.find((m) => m.tipo === 'PAGO') ?? null)
  let visibles = $state(9)
  let enviando = $state(false)
  let confirmandoBaja = $state(false)
  let sinBaja = $state(false)
  let bajando = $state(false)

  interface Dato {
    rotulo: string
    cifra: string
    detalle: string
    vencido?: string
  }
  const datos = $derived.by((): Dato[] => {
    const c = cliente
    if (c === null) return []
    const quedan = c.limiteCentavos - Math.max(c.saldoCentavos, 0)
    const a = c.antiguedad
    const conDeuda = a !== null && a.diasDeudaMasVieja >= 0 && c.saldoCentavos > 0
    return [
      {
        rotulo: 'Límite de fiado',
        cifra: c.limiteCentavos > 0 ? formatearPantalla(c.limiteCentavos) : 'Sin tope',
        detalle: !c.activo
          ? 'no se le puede fiar'
          : c.limiteCentavos <= 0
            ? 'no tiene tope'
            : quedan >= 0
              ? `le quedan ${formatearPantalla(quedan)}`
              : `lo pasó por ${formatearPantalla(-quedan)}`,
      },
      {
        rotulo: 'Lo más viejo',
        cifra: conDeuda ? `${a.diasDeudaMasVieja} ${a.diasDeudaMasVieja === 1 ? 'día' : 'días'}` : '—',
        detalle: c.plazoEfectivoDias === null ? '' : `plazo de ${c.plazoEfectivoDias} días`,
        vencido: conDeuda && a.vencidoCentavos > 0 ? `${formatearPantalla(a.vencidoCentavos)} vencido` : undefined,
      },
      {
        rotulo: 'Último pago',
        cifra: ultimoPago ? formatearPantalla(-ultimoPago.montoCentavos) : '—',
        detalle: ultimoPago ? `el ${diaMes(ultimoPago.fechaHora)}` : 'todavía no pagó',
      },
    ]
  })

  const ficha = $derived(
    cliente
      ? [
          ['Teléfono', cliente.telefono?.trim() || '—'],
          ['Documento', textoDocumento(cliente.docNro)],
          ['Plazo para pagar', cliente.plazoEfectivoDias === null ? '—' : `${cliente.plazoEfectivoDias} días${cliente.plazoDias === null ? ' (el general)' : ''}`],
          ['Cliente desde', mesAnio(cliente.createdAt)],
        ]
      : [],
  )

  /** «Dar de baja el cliente»: con saldo (debe o a favor) no se puede; el backend lo frena igual. */
  function pedirBaja(): void {
    if (cliente === null) return
    if (cliente.saldoCentavos !== 0) sinBaja = true
    else confirmandoBaja = true
  }

  async function darDeBaja(): Promise<void> {
    if (bajando) return
    bajando = true
    try {
      await clientesApi.darDeBaja(id)
      await cargar()
      alCambiar()
    } catch (e) {
      error = mensajeError(e)
    } finally {
      bajando = false
      confirmandoBaja = false
    }
  }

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
  <Panel etiqueta="Cliente" class="flex-1" testid="cliente-no-existe">
    <EstadoVacio titulo="No encontramos ese cliente" texto="Puede que lo hayan borrado o que el enlace esté mal." class="border-0!">
      {#snippet accion()}
        <Boton href={hrefGestion('clientes')} data-testid="cliente-volver-lista">Volver a la lista</Boton>
      {/snippet}
    </EstadoVacio>
  </Panel>
{:else}
  <Panel etiqueta="Cuenta del cliente" class="flex-1" claseCuerpo="flex flex-col" testid="cuenta-cliente">
    <div class="flex min-h-11 shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3 py-1">
      <h2 class="m-0 min-w-0 flex-1 truncate text-panel font-extrabold">{cliente?.nombre ?? 'Cuenta del cliente'}</h2>
      {#if cliente && cliente.activo}
        {#if debe}
          <Boton class="h-8!" disabled={!conTelefono} title={conTelefono ? undefined : 'No tiene teléfono cargado'} data-testid="enviar-saldo" onclick={() => (enviando = true)}>WhatsApp</Boton>
        {/if}
        <Boton class="h-8!" disabled={!fiadoHabilitado} data-testid="cliente-editar" onclick={() => (editando = true)}>Editar</Boton>
        {#if debe}
          <Boton
            variante="principal"
            icono="efectivo"
            class="h-8! {sinTurno ? 'border-dashed! border-borde-control! bg-fondo! text-tinta-suave!' : ''}"
            disabled={!fiadoHabilitado}
            aria-disabled={sinTurno ? 'true' : undefined}
            aria-label="Cobrar {formatearPantalla(cliente.saldoCentavos)}"
            data-testid="cobrar-cuenta"
            onclick={() => void abrirCobro()}>Cobrar</Boton
          >
        {/if}
      {:else if cliente}
        <Boton variante="principal" class="h-8!" disabled={reactivando || !fiadoHabilitado} data-testid="cliente-reactivar" onclick={() => void reactivar()}>Reactivar</Boton>
      {/if}
    </div>

    <div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
      {#if error}
        <Aviso tipo="error" titulo={error} rol="alert" onCerrar={() => (error = null)} class="shrink-0" />
      {/if}
      {#if ultimoCobro}
        <Aviso
          tipo="listo"
          titulo="Cobro registrado: {formatearPantalla(ultimoCobro.pago.montoCentavos)}"
          texto="Vuelto: {formatearPantalla(ultimoCobro.pago.vueltoCentavos)} · Nuevo saldo: {formatearPantalla(ultimoCobro.saldoActualCentavos)}"
          onCerrar={() => (ultimoCobro = null)}
          testid="aviso-cobro"
          class="shrink-0"
        >
          {#snippet acciones()}
            {#if urlComprobante !== null}
              <Boton tamano="chico" href={urlComprobante} target="_blank">Enviar comprobante</Boton>
            {/if}
          {/snippet}
        </Aviso>
      {/if}
      {#if cliente && !cliente.activo}
        <Aviso
          tipo="apagado"
          titulo={cliente.deletedAt ? `Cliente dado de baja el ${diaMes(cliente.deletedAt)}.` : 'Cliente dado de baja.'}
          texto="No se le puede fiar. Sus movimientos se conservan."
          accion={fiadoHabilitado ? { texto: 'Reactivar', onclick: () => void reactivar() } : undefined}
          testid="aviso-de-baja"
          class="shrink-0"
        />
      {:else if cliente && debe && (sinTurno || avisoTurno)}
        <Aviso
          tipo="atencion"
          titulo={avisoTurno ?? MENSAJE_SIN_TURNO_COBRO}
          texto={avisoTurno && !sinTurno ? undefined : 'Con la caja cerrada no se puede cobrar una deuda.'}
          accion={{ texto: 'Ir a la caja', href: '#/' }}
          testid="aviso-sin-turno"
          class="shrink-0"
        />
      {/if}

      {#if cliente}
        <div class="grid shrink-0 grid-cols-[1.2fr_1fr_1fr_1fr] gap-2.5 max-[1279px]:grid-cols-2" data-testid="tarjetas-cuenta">
          <div class="rounded-control border-2 border-azul px-3 py-1.75">
            <div class="text-minimo font-bold text-tinta-suave">{cliente.saldoCentavos < 0 ? 'A favor' : 'Debe'}</div>
            <div class="text-precio leading-[1.1] font-black tracking-[-0.03em]">{formatearPantalla(Math.abs(cliente.saldoCentavos))}</div>
          </div>
          {#each datos as d (d.rotulo)}
            <div class="rounded-control border border-linea px-3 py-2">
              <div class="text-minimo font-bold text-tinta-suave">{d.rotulo}</div>
              <div class="text-pantalla font-extrabold">{d.cifra}</div>
              <div class="text-minimo text-tinta-suave">{d.detalle}</div>
              {#if d.vencido}<Estado tono="error" texto={d.vencido} />{/if}
            </div>
          {/each}
        </div>

        <div class="flex min-h-0 flex-1 gap-3.5 max-[1279px]:flex-none max-[1279px]:flex-col">
          <BloqueFicha titulo="Movimientos" class="min-w-0 flex-1">
            {#snippet acciones()}
              {#if movimientos.length > visibles}
                <span class="font-medium">los últimos de {movimientos.length}</span>
              {/if}
            {/snippet}
            <div role="table" aria-label="Movimientos" class="shrink-0 overflow-hidden rounded-control border border-linea text-control" data-testid="tabla-movimientos">
              <div role="row" class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white">
                <span role="columnheader" class="w-25 shrink-0">Fecha</span>
                <span role="columnheader" class="min-w-0 flex-1">Movimiento</span>
                <span role="columnheader" class="w-22.5 shrink-0 text-right">Importe</span>
                <span role="columnheader" class="w-22.5 shrink-0 text-right">Saldo</span>
              </div>
              {#each movimientos.slice(0, visibles) as m (m.id)}
                <div role="row" class="flex h-9 items-center gap-2.5 border-b border-linea-renglon px-3" data-testid="movimiento-fila">
                  <span role="cell" class="w-25 shrink-0 truncate">{fechaHoraCorta(m.fechaHora)}</span>
                  <span role="cell" class="min-w-0 flex-1 truncate">
                    {#if m.tipo === 'PAGO'}
                      <Estado tono="listo" texto={textoMovimiento(m)} class="max-w-full" />
                    {:else if m.tipo === 'AJUSTE' && m.montoCentavos < 0 && m.ventaId !== null}
                      <Estado tono="info" texto={textoMovimiento(m)} class="max-w-full" />
                    {:else}
                      {textoMovimiento(m)}
                    {/if}
                  </span>
                  <b role="cell" class="w-22.5 shrink-0 text-right {m.montoCentavos < 0 ? 'text-listo' : ''}">{m.montoCentavos < 0 ? '−' : '+'}{formatearPantalla(Math.abs(m.montoCentavos))}</b>
                  <span role="cell" class="w-22.5 shrink-0 text-right">{m.saldoDespuesCentavos === undefined ? '' : formatearPantalla(m.saldoDespuesCentavos)}</span>
                </div>
              {:else}
                <p class="m-0 px-3 py-3 text-tinta-suave" data-testid="movimientos-vacio">{cargando ? 'Cargando…' : 'Todavía no hay movimientos.'}</p>
              {/each}
            </div>
            {#if movimientos.length > visibles}
              <Boton tamano="chico" class="self-start" data-testid="mas-movimientos" onclick={() => (visibles += 20)}>Ver más movimientos</Boton>
            {/if}
          </BloqueFicha>

          <div class="flex w-75 shrink-0 flex-col gap-2 max-[1279px]:w-full">
            <BloqueFicha titulo="Datos">
              <div class="rounded-control border border-linea text-control" data-testid="datos-cliente">
                {#each ficha as [rotulo, valor] (rotulo)}
                  <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0">
                    <span class="min-w-0 flex-1 truncate">{rotulo}</span>
                    <b>{valor}</b>
                  </div>
                {/each}
              </div>
            </BloqueFicha>
            <span class="flex-1"></span>
            {#if cliente.activo}
              <div class="flex justify-end border-t border-linea pt-2">
                <Boton variante="peligro" class="h-8!" disabled={!fiadoHabilitado} data-testid="cliente-dar-de-baja" onclick={pedirBaja}>Dar de baja el cliente</Boton>
              </div>
            {/if}
          </div>
        </div>
      {/if}
    </div>
  </Panel>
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
{#if confirmandoBaja && cliente}
  <ModalConfirmarSimple
    titulo="¿Dar de baja a este cliente?"
    texto={cliente.nombre}
    detalle="Deja de aparecer en la caja. Después lo podés reactivar."
    verbo="Dar de baja"
    peligro
    ocupado={bajando}
    testid="modal-baja-cliente"
    alCerrar={() => (confirmandoBaja = false)}
    alConfirmar={() => void darDeBaja()}
  />
{/if}
{#if sinBaja && cliente}
  <Ventana titulo="No se puede dar de baja" onCerrar={() => (sinBaja = false)} testid="modal-sin-baja">
    <Aviso tipo="error" rol="alert" titulo="{cliente.nombre} {cliente.saldoCentavos > 0 ? 'debe' : 'tiene a favor'} {formatearPantalla(Math.abs(cliente.saldoCentavos))}." texto="Cobrale o ajustá la cuenta antes de darlo de baja." />
    <p class="m-0 text-control text-tinta-suave">Con saldo a favor tampoco: primero hay que devolvérselo.</p>
    {#snippet pie()}
      <Boton variante="principal" data-foco-inicial onclick={() => (sinBaja = false)}>Volver</Boton>
    {/snippet}
  </Ventana>
{/if}
{#if enviando && cliente}
  <ModalEnviarSaldo cola={[cliente]} {comercio} onCerrar={() => (enviando = false)} />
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
