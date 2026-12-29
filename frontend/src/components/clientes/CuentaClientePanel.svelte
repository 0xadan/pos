<script lang="ts">
  // Ficha del cliente (L-Clientes, L-Cliente-de-baja, L-Sin-turno; RF-21, RF-44, RF-71, RF-86, RN-22): «WhatsApp»,
  // «Editar» y «Cobrar»; abajo los avisos, cuánto debe, su límite, lo más viejo y el último pago, los movimientos con el
  // saldo corrido que calcula el backend, sus datos y «Dar de baja el cliente». «Cobrar» abre el cobro de cuenta de la caja.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, FacturaCobroCC, MovimientoCC } from '../../lib/clientesApi'
  import type { FacturaNC } from '../../lib/comprobantesApi'
  import { MENSAJE_SIN_TURNO_ANULAR, MENSAJE_SIN_TURNO_COBRO } from '../../lib/cobroCuentaVista'
  import { avisoDeudaCorregida, diaMes, fechaHoraCorta, mesAnio, puedeAcreditar, textoDocumento, textoMovimiento } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { diaVisible } from '../../lib/fechaAR'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import { hrefGestion } from '../../lib/gestion'
  import { normalizarTelefonoAR } from '../../lib/whatsapp'
  import { operador } from '../../stores/operador.svelte'
  import { turno } from '../../stores/turno.svelte'
  import Aviso from '../base/Aviso.svelte'
  import BloqueFicha from '../base/BloqueFicha.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import VentanaNotaCreditoVenta from '../consultar/VentanaNotaCreditoVenta.svelte'
  import ModalAnularCobro from './ModalAnularCobro.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ModalCorregirDeuda from './ModalCorregirDeuda.svelte'
  import ModalCobroCuenta from './ModalCobroCuenta.svelte'
  import ModalEnviarSaldo from './ModalEnviarSaldo.svelte'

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
  /** La factura de un cobro de cuenta a la que se le hace la nota de crédito (RF-38, ADR 0109). */
  let notaDe = $state<FacturaNC | null>(null)
  /** «Nota de crédito pedida…», «Deuda inicial corregida…». */
  let avisoListo = $state<string | null>(null)
  let corrigiendo = $state(false)
  /** El cobro que se está anulando (ADR 0126). */
  let anulando = $state.raw<MovimientoCC | null>(null)
  /** El cobro anulado que se carga de nuevo. */
  let deNuevo = $state.raw<{ montoCentavos: number; aOtro: boolean } | null>(null)
  /** Cuánto de la deuda inicial ya se pagó; null mientras no llega la cuenta. */
  let deudaPagada = $state<number | null>(null)

  function abrirNota(f: FacturaCobroCC): void {
    if (f.comprobanteId === null) return
    avisoListo = null
    notaDe = { id: f.comprobanteId, puntoVenta: f.puntoVenta ?? 0, numero: f.numero, montoCentavos: f.montoCentavos, saldoCentavos: f.saldoCentavos ?? null, ncConCaeCentavos: f.saldoCentavos === undefined ? 0 : f.montoCentavos - f.saldoCentavos, medio: null }
  }
  let avisoTurno = $state<string | null>(null)
  let ultimoPagoServidor = $state<{ montoCentavos: number; fechaHora: string } | null>(null)

  const plazoGeneralDias = $derived(cliente !== null && cliente.plazoDias === null ? cliente.plazoEfectivoDias : null)
  const turnoAbierto = $derived(turno.estado.carga === 'abierto')
  const sinTurno = $derived(turno.estado.carga === 'sin_turno')
  const debe = $derived(cliente !== null && cliente.saldoCentavos > 0)
  const conTelefono = $derived(cliente !== null && normalizarTelefonoAR(cliente.telefono) !== null)
  const deudaInicial = $derived(cliente?.deudaInicialCentavos ?? 0)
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
        // El plazo está en «Datos»: acá no se repite.
        rotulo: 'Debe desde hace',
        cifra: conDeuda ? `${a.diasDeudaMasVieja} ${a.diasDeudaMasVieja === 1 ? 'día' : 'días'}` : '—',
        detalle: '',
        vencido: conDeuda && a.vencidoCentavos > 0 ? `${formatearPantalla(a.vencidoCentavos)} vencido` : undefined,
      },
      {
        rotulo: 'Último pago',
        cifra: ultimoPagoServidor ? formatearPantalla(Math.abs(ultimoPagoServidor.montoCentavos)) : '—',
        detalle: ultimoPagoServidor ? diaDelPago(ultimoPagoServidor.fechaHora) : 'todavía no pagó',
      },
    ]
  })

  const ficha = $derived(
    cliente
      ? [
          ['Teléfono', cliente.telefono?.trim() || '—'],
          ['Documento', textoDocumento(cliente.docNro)],
          ['Plazo', cliente.plazoEfectivoDias === null ? '—' : `${cliente.plazoEfectivoDias} días${cliente.plazoDias === null ? ' (el general)' : ''}`],
          ['Cliente desde', mesAnio(cliente.createdAt)],
        ]
      : [],
  )

  /** «Dar de baja el cliente»: con saldo (debe o a favor) no se puede; el backend lo frena igual. */
  /** «Hoy» o «el 12/12» (con el año si no es este). */
  function diaDelPago(iso: string): string {
    const dia = diaVisible(new Date(iso))
    return dia === 'Hoy' ? dia : `el ${dia || diaMes(iso)}`
  }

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
      ultimoPagoServidor = r.ultimoPago ?? null
      deudaPagada = r.deudaInicialPagadaCentavos ?? 0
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
    if (!(await leerTurno())) return
    if (!turnoAbierto) {
      avisoTurno = MENSAJE_SIN_TURNO_COBRO
      return
    }
    avisoTurno = null
    deNuevo = null
    cobrando = true
  }

  /** Otra pantalla pudo cerrar el turno desde que se abrió la ficha: se relee antes de tocar la caja. */
  async function leerTurno(): Promise<boolean> {
    if (turno.estado.carga === 'cargando') return false
    await turno.cargar()
    if (turno.estado.carga !== 'error') return true
    avisoTurno = 'No se pudo consultar el turno. Probá de nuevo.'
    return false
  }

  /** «Anular» un cobro: el descuento va al turno abierto; sin turno avisa y no abre (RF-21, RN-22, ADR 0126). */
  async function abrirAnular(m: MovimientoCC): Promise<void> {
    if (!(await leerTurno())) return
    if (!turnoAbierto) {
      avisoTurno = MENSAJE_SIN_TURNO_ANULAR
      return
    }
    avisoTurno = null
    avisoListo = null
    anulando = m
  }

  // El modal sigue abierto con el resultado (T-PC6-15); «Cerrar» lo cierra. La cuenta se relee ya.
  function alCobrar(): void {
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
    <EstadoVacio titulo="No encontramos ese cliente" texto="Puede que lo hayan borrado o que el enlace esté mal.">
      {#snippet accion()}
        <Boton href={hrefGestion('clientes')} data-testid="cliente-volver-lista">Volver a la lista</Boton>
      {/snippet}
    </EstadoVacio>
  </Panel>
{:else}
  <Panel etiqueta="Cuenta del cliente" class="flex-1" claseCuerpo="flex flex-col" testid="cuenta-cliente">
    <div class="flex min-h-11 shrink-0 flex-wrap items-center gap-2 border-b border-linea px-3 py-1">
      <h2 class="m-0 min-w-0 flex-1 truncate text-pantalla font-extrabold">{cliente?.nombre ?? 'Cuenta del cliente'}</h2>
      {#if cliente && cliente.activo}
        {#if debe}
          <Boton class="h-8!" disabled={!conTelefono} title={conTelefono ? undefined : 'No tiene teléfono cargado'} data-testid="enviar-saldo" onclick={() => (enviando = true)}>WhatsApp</Boton>
        {/if}
        <Boton class="h-8!" data-testid="cliente-editar" onclick={() => (editando = true)}>Editar</Boton>
        {#if debe}
          <Boton
            variante="principal"
            icono="efectivo"
            class="h-8! {sinTurno ? 'border-dashed! border-borde-control! bg-fondo! text-tinta-suave!' : ''}"
            aria-disabled={sinTurno ? 'true' : undefined}
            aria-label="Cobrar {formatearPantalla(cliente.saldoCentavos)}"
            data-testid="cobrar-cuenta"
            onclick={() => void abrirCobro()}>Cobrar</Boton
          >
        {/if}
      {:else if cliente}
        <Boton variante="principal" class="h-8!" disabled={reactivando} data-testid="cliente-reactivar" onclick={() => void reactivar()}>Reactivar</Boton>
      {/if}
    </div>

    <div class="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
      {#if error}
        <Aviso tipo="error" titulo={error} rol="alert" onCerrar={() => (error = null)} class="shrink-0" />
      {/if}
      {#if cliente && !cliente.activo}
        <Aviso
          tipo="apagado"
          titulo={cliente.deletedAt ? `Cliente dado de baja el ${diaMes(cliente.deletedAt)}.` : 'Cliente dado de baja.'}
          texto="No se le puede fiar. Sus movimientos se conservan."
          accion={{ texto: 'Reactivar', onclick: () => void reactivar() }}
          testid="aviso-de-baja"
          class="shrink-0"
        />
      {:else if cliente && ((debe && sinTurno) || avisoTurno)}
        <Aviso
          tipo="atencion"
          titulo={avisoTurno ?? MENSAJE_SIN_TURNO_COBRO}
          texto={avisoTurno && !sinTurno ? undefined : avisoTurno === MENSAJE_SIN_TURNO_ANULAR ? 'El descuento va a la caja abierta.' : 'Con la caja cerrada no se puede cobrar una deuda.'}
          accion={{ texto: 'Ir a la caja', href: '#/' }}
          testid="aviso-sin-turno"
          class="shrink-0"
        />
      {/if}

      {#if avisoListo}
        <Aviso tipo="listo" titulo={avisoListo} rol="status" onCerrar={() => (avisoListo = null)} class="shrink-0" />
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
                <span class="text-detalle font-bold text-azul">los últimos de {movimientos.length}</span>
              {/if}
            {/snippet}
            <!-- Una sola grilla para todos los renglones: con millones, importe y saldo se ensanchan parejos y cede el movimiento. -->
            <div role="table" aria-label="Movimientos" class="grid shrink-0 grid-cols-[6.25rem_minmax(0,1fr)_minmax(5.625rem,max-content)_minmax(5.625rem,max-content)] overflow-hidden rounded-control border border-linea text-control max-[1535px]:grid-cols-[6.25rem_minmax(0,1fr)_minmax(4.25rem,max-content)_minmax(4.25rem,max-content)] [&>[role=row]]:col-span-full [&>[role=row]]:grid [&>[role=row]]:grid-cols-subgrid [&>[role=row]]:gap-x-2.5" data-testid="tabla-movimientos">
              <div role="row" class="sobre-azul h-6.5 items-center bg-azul px-3 text-minimo font-bold text-white">
                <span role="columnheader">Fecha</span>
                <span role="columnheader" class="min-w-0">Movimiento</span>
                <span role="columnheader" class="text-right">Importe</span>
                <span role="columnheader" class="text-right">Saldo</span>
              </div>
              {#each movimientos.slice(0, visibles) as m (m.id)}
                <div role="row" class="min-h-9 items-center border-b border-linea-renglon px-3" data-testid="movimiento-fila">
                  <span role="cell" class="whitespace-nowrap" data-testid="movimiento-fecha">{fechaHoraCorta(m.fechaHora)}</span>
                  <span role="cell" class="min-w-0 {m.tipo === 'PAGO' ? '' : m.correccionDeudaInicial || m.anulacion ? 'py-1 wrap-anywhere' : 'truncate'}">
                    {#if m.tipo === 'PAGO' && m.anulacion}
                      <span class="flex min-w-0 items-center gap-2">
                        <Estado tono="apagado" texto="Anulado" class="shrink-0" />
                        <s class="min-w-0 truncate text-tinta-suave">{textoMovimiento(m)}</s>
                      </span>
                    {:else if m.tipo === 'PAGO'}
                      <span class="flex flex-wrap items-center gap-x-2 gap-y-1 py-1">
                        <Estado tono="listo" texto={textoMovimiento(m)} class="max-w-full min-w-0" />
                        {#if m.factura && puedeAcreditar(m.factura)}
                          <Boton tamano="chico" class="h-7! shrink-0" data-testid="nc-cobro-cuenta" onclick={() => m.factura && abrirNota(m.factura)}>Nota de crédito</Boton>
                        {/if}
                        <!-- De baja no se anula: primero se reactiva. -->
                        {#if cliente.activo && m.pagoId != null}
                          <Boton variante="peligro" tamano="chico" class="h-7! shrink-0" aria-label="Anular el cobro de {formatearPantalla(Math.abs(m.montoCentavos))} del {diaMes(m.fechaHora)}" data-testid="anular-cobro" onclick={() => void abrirAnular(m)}>Anular</Boton>
                        {/if}
                      </span>
                    {:else if m.tipo === 'AJUSTE' && m.montoCentavos < 0 && m.ventaId !== null}
                      <Estado tono="info" texto={textoMovimiento(m)} class="max-w-full" />
                    {:else}
                      {textoMovimiento(m)}
                    {/if}
                  </span>
                  <b role="cell" class="text-right whitespace-nowrap {m.tipo === 'PAGO' && m.anulacion ? 'text-tinta-suave line-through' : m.montoCentavos < 0 ? 'text-listo' : ''}">{m.montoCentavos < 0 ? '−' : '+'}{formatearPantalla(Math.abs(m.montoCentavos))}</b>
                  <span role="cell" class="text-right whitespace-nowrap">{m.saldoDespuesCentavos === undefined ? '' : formatearPantalla(m.saldoDespuesCentavos)}</span>
                </div>
              {:else}
                <p class="col-span-full m-0 px-3 py-3 text-tinta-suave" data-testid="movimientos-vacio">{cargando ? 'Cargando…' : 'Todavía no hay movimientos.'}</p>
              {/each}
            </div>
            {#if movimientos.length > visibles}
              <Boton tamano="chico" class="self-start" data-testid="mas-movimientos" onclick={() => (visibles += 20)}>Ver más movimientos</Boton>
            {/if}
          </BloqueFicha>

          <div class="flex w-75 shrink-0 flex-col gap-2 max-[1535px]:w-56 max-[1279px]:w-full">
            <BloqueFicha titulo="Datos">
              <div class="rounded-control border border-linea text-control" data-testid="datos-cliente">
                {#each ficha as [rotulo, valor] (rotulo)}
                  <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0">
                    <span class="min-w-0 flex-1 truncate">{rotulo}</span>
                    <b>{valor}</b>
                  </div>
                {/each}
                <div class="flex min-h-7.5 flex-wrap items-center justify-end gap-x-2 gap-y-1 px-2.5 py-1" data-testid="dato-deuda-inicial">
                  <span class="flex-1 whitespace-nowrap">Deuda inicial</span>
                  <b>{deudaInicial > 0 ? formatearPantalla(deudaInicial) : 'No tenía'}</b>
                  <!-- De baja no se corrige: primero se reactiva. -->
                  {#if cliente.activo}
                    <Boton tamano="chico" class="h-7!" disabled={deudaPagada === null} aria-label="Corregir la deuda inicial" data-testid="corregir-deuda-inicial" onclick={() => {
                      avisoListo = null
                      corrigiendo = true
                    }}>Corregir</Boton>
                  {/if}
                </div>
              </div>
            </BloqueFicha>
            <span class="flex-1"></span>
            <!-- Lienzo L-Sin-turno: la baja es solo del Dueño; al Cajero no se le muestra (el backend la rechaza). -->
            {#if cliente.activo && operador.estado.rol === 'DUENO'}
              <div class="flex justify-end border-t border-linea pt-2">
                <Boton variante="peligro" class="h-8!" data-testid="cliente-dar-de-baja" onclick={pedirBaja}>Dar de baja el cliente</Boton>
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
    {fiadoHabilitado}
    alGuardar={() => {
      editando = false
      void cargar()
      alCambiar()
    }}
    alCerrar={() => (editando = false)}
  />
{/if}
{#if corrigiendo && cliente}
  <ModalCorregirDeuda
    {cliente}
    {clientesApi}
    {fiadoHabilitado}
    pagadaCentavos={deudaPagada ?? 0}
    alReleer={async () => {
      await cargar()
      alCambiar()
    }}
    alCorregir={(nueva, yaRegistrado) => {
      corrigiendo = false
      avisoListo = avisoDeudaCorregida(nueva, yaRegistrado)
      void cargar()
      alCambiar()
    }}
    alCerrar={() => (corrigiendo = false)}
  />
{/if}
{#if anulando && cliente}
  <ModalAnularCobro
    {cliente}
    cobro={anulando}
    {clientesApi}
    alReleer={async () => {
      await cargar()
      alCambiar()
    }}
    alHacerNota={(f) => {
      anulando = null
      abrirNota(f)
    }}
    alCobrarDeNuevo={(montoCentavos, aOtro) => {
      anulando = null
      deNuevo = { montoCentavos, aOtro }
      cobrando = true
    }}
    alCerrar={() => (anulando = null)}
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
    <Aviso tipo="error" rol="alert" titulo="{cliente.nombre} {cliente.saldoCentavos > 0 ? 'debe' : 'tiene a favor'} {formatearPantalla(Math.abs(cliente.saldoCentavos))}." texto="Cobrale o ajustá la cuenta antes de darla de baja." />
    <p class="m-0 text-control text-tinta-suave">Con saldo a favor tampoco: primero hay que devolvérselo.</p>
    {#snippet pie()}
      <Boton variante="principal" data-foco-inicial onclick={() => (sinBaja = false)}>Volver</Boton>
    {/snippet}
  </Ventana>
{/if}
{#if notaDe && cliente}
  <VentanaNotaCreditoVenta
    cuenta={{ nombre: cliente.nombre }}
    facturas={[notaDe]}
    onListo={(m) => {
      notaDe = null
      avisoListo = m > 0 ? `Nota de crédito pedida por ${formatearPantalla(m)}.` : 'Nota de crédito pedida.'
      void cargar()
      alCambiar()
    }}
    onVolver={() => (notaDe = null)}
  />
{/if}
{#if enviando && cliente}
  <ModalEnviarSaldo cola={[cliente]} {comercio} onCerrar={() => (enviando = false)} />
{/if}
{#if cobrando && cliente}
  <ModalCobroCuenta
    {cliente}
    {deNuevo}
    {alCobrar}
    alCerrar={() => (cobrando = false)}
    alVerCuenta={() => {
      cobrando = false
      void cargar()
    }}
  />
{/if}
