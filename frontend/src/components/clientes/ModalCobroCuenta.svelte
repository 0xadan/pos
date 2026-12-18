<script lang="ts">
  // Cobro de la cuenta en efectivo desde la cuenta del cliente (T-DIS-06 carril B, relevamiento 4.3; base lienzo
  // CobroCuenta, 860×620 con teclado numérico). Solo efectivo, como antes: los otros medios siguen en la caja con
  // Alt+W. Mismo POST /api/clientes/{id}/pagos; el backend valida la deuda y el turno. RF-71, RN-22, RNF-12.
  // Relevamiento completo: la disposición del modal de la caja (lado 37) con sus piezas (tarjeta, chips «Con»,
  // «Efectivo recibido» y «Vuelto», nota en el pie). En «Con» va solo el chip Efectivo, con el aviso de la caja al lado.
  import { esEstadoPanelCC, type PedidoGuardado } from '../../lib/cobroCuentaPendiente'
  import { onMount } from 'svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import type { Cliente, ClienteClientesApi, ResultadoCobroCC } from '../../lib/clientesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { vueltoTextoCC } from '../../lib/cobroCuentaVista'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../../lib/tecladoNumerico'
  import { crearFlujoCobroCC } from '../../stores/flujoCobroCC.svelte'
  import ChipsCC from '../cobrocc/ChipsCC.svelte'
  import PanelCobroCC from '../cobrocc/PanelCobroCC.svelte'
  import PiePanelCobroCC from '../cobrocc/PiePanelCobroCC.svelte'
  import RecibidoVueltoCC from '../cobrocc/RecibidoVueltoCC.svelte'
  import TarjetaClienteCC from '../cobrocc/TarjetaClienteCC.svelte'
  import CampoGrande from '../marco/CampoGrande.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import TecladoNumerico from '../marco/TecladoNumerico.svelte'

  interface Props {
    cliente: Cliente
    clientesApi: ClienteClientesApi
    alCobrar: (r: ResultadoCobroCC) => void
    alCerrar: () => void
    /** «Ver cuenta» tras el 409: la ficha se relee (ya está abierta). Sin definir, solo se cierra el modal. */
    alVerCuenta?: () => void
  }
  let { cliente, clientesApi, alCobrar, alCerrar, alVerCuenta }: Props = $props()

  // Cobro sin pagos dobles (T-PC6-15): solo efectivo, así que nunca pide PIN.
  const flujo = crearFlujoCobroCC({
    registrarPago: (id, p) => clientesApi.registrarPago(id, p),
    alCobrar: (r) => alCobrar(r),
    pedirPin: () => false,
    exigePin: () => false,
  })

  // svelte-ignore state_referenced_locally
  let monto = $state(cliente.saldoCentavos > 0 ? centavosAEntrada(cliente.saldoCentavos) : '')
  let recibido = $state('')
  let nota = $state('')
  let activo = $state<'monto' | 'recibido'>('monto')
  const enviando = $derived(flujo.cobrando)
  let error = $state<string | null>(null)
  let campoMonto = $state<HTMLInputElement>()

  const montoCentavos = $derived(monto === '' ? null : parsearCentavos(sinComaFinal(monto)))
  const recibidoCentavos = $derived(recibido === '' ? null : parsearCentavos(sinComaFinal(recibido)))

  /** Línea de estado bajo los campos: qué pasa si se cobra así. */
  const estado = $derived.by((): { tono: 'exito' | 'aviso' | 'error'; texto: string } | null => {
    if (montoCentavos === null || montoCentavos <= 0) return null
    if (montoCentavos > cliente.saldoCentavos) return { tono: 'error', texto: `No puede pasar la deuda (${formatearPantalla(cliente.saldoCentavos)}).` }
    if (recibidoCentavos !== null && recibidoCentavos < montoCentavos) return { tono: 'error', texto: 'Falta efectivo.' }
    const resto = cliente.saldoCentavos - montoCentavos
    // El vuelto va en su recuadro, como en la caja (Alt+W).
    return { tono: resto === 0 ? 'exito' : 'aviso', texto: resto === 0 ? '✓ Queda al día.' : `Le queda debiendo ${formatearPantalla(resto)}.` }
  })
  const vueltoTexto = $derived(vueltoTextoCC(montoCentavos, recibidoCentavos))
  const puede = $derived(estado !== null && estado.tono !== 'error' && !enviando)

  function alEscribir(ev: Event, cual: 'monto' | 'recibido'): void {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    if (cual === 'monto') monto = e
    else recibido = e
    error = null
    c.value = formatearEntrada(e)
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    if (activo === 'monto') monto = aplicarTeclaNumerica(monto, t)
    else recibido = aplicarTeclaNumerica(recibido, t)
    error = null
  }

  async function cobrar(): Promise<void> {
    if (!puede || montoCentavos === null) return
    error = null
    const pedido: PedidoGuardado = {
      montoCentavos,
      efectivoRecibidoCentavos: recibidoCentavos,
      nota: nota.trim() === '' ? null : nota.trim(),
      medio: 'EFECTIVO',
      cuentaCobroId: null,
      marcaTarjeta: null,
      cuotas: null,
      lote: null,
      cupon: null,
      receptor: null,
    }
    // La clave y el pendiente se guardan antes de enviar; un segundo toque con el cobro en curso no hace nada.
    await flujo.cobrar(cliente.id, pedido, cliente.nombre, 'Efectivo')
  }

  function verCuenta(): void {
    flujo.verCuenta()
    if (alVerCuenta) alVerCuenta()
    else alCerrar()
  }

  // El rechazo vuelve al formulario con su mensaje.
  $effect(() => {
    const m = flujo.mensaje
    if (flujo.estado !== 'formulario' || m === null) return
    error = m
    flujo.limpiarMensaje()
  })

  /** Enter: según el estado, cierra el hecho, reintenta o abre la cuenta; en el formulario cobra. */
  function confirmarConEnter(): void {
    switch (flujo.estado) {
      case 'registrado':
      case 'yaRegistrado':
        alCerrar()
        return
      case 'incierto':
        void flujo.reintentar()
        return
      case 'otrosDatos':
        verCuenta()
        return
      case 'revisando':
      case 'cobrando':
        return
      default:
        void cobrar()
    }
  }

  function alTeclearVentana(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!enviando) alCerrar()
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Enter' && !(ev.target instanceof HTMLButtonElement)) {
      ev.preventDefault()
      if (esDeRafaga(ev)) return // RN-15: la lectura del lector no confirma ni reintenta
      confirmarConEnter()
    }
  }

  onMount(() => {
    // Con un cobro sin resolver de este cliente: «Revisando» antes de dejar cobrar otro.
    if (flujo.hayPendiente(cliente.id)) void flujo.revisar(cliente.id)
    campoMonto?.focus()
    campoMonto?.select()
  })

  const TONO = { exito: 'text-exito-texto', aviso: 'text-aviso-texto', error: 'text-error' } as const
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo. -->
<svelte:window onkeydown={alTeclearVentana} />

<MarcoModal
  titulo="Cobro de cuenta corriente"
  onCerrar={alCerrar}
  tamano="h-[38.75em] max-w-[56.25em]"
  ariaCerrar="Volver a la cuenta"
  testid="modal-cobro-cuenta"
  cerrarDeshabilitado={enviando}
  onkeydown={alTeclear}
>
  {#if esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null}
    <PanelCobroCC
      estado={flujo.estado}
      nombre={flujo.pendiente.nombre}
      montoCentavos={flujo.pendiente.pedido.montoCentavos}
      nombreMedio={flujo.pendiente.nombreMedio}
      resultado={flujo.resultado}
      aviso={flujo.avisoCaja}
    />
  {:else}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <TarjetaClienteCC nombre={cliente.nombre} deudaCentavos={cliente.saldoCentavos} deshabilitado={enviando} />
      <div onfocusin={() => (activo = 'monto')}>
        <CampoGrande id="cobro-cc-monto" etiqueta="Paga ahora" valor={formatearEntrada(monto)} onInput={(ev) => alEscribir(ev, 'monto')} bind:campo={campoMonto} />
      </div>
      <span class="shrink-0 text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Con</span>
      <div class="flex shrink-0 flex-wrap items-center gap-x-[0.875em] gap-y-[0.5em]">
        <ChipsCC etiqueta="Con" testid="cobro-cuenta-medio" opciones={[{ id: 'EFECTIVO', nombre: 'Efectivo' }]} elegido="EFECTIVO" deshabilitado={enviando} onElegir={() => {}} />
        <p class="m-0 text-[0.875em] text-tinta-3">Para otro medio, usá la caja (Alt+W).</p>
      </div>
      {#if estado}
        <p class="m-0 text-[0.9375em] font-bold {TONO[estado.tono]}" data-testid="cobro-cuenta-estado" role={estado.tono === 'error' ? 'alert' : 'status'}>{estado.texto}</p>
      {/if}
      {#if error}
        <p class="m-0 text-[0.9375em] font-semibold text-error" role="alert">✕ {error}</p>
      {/if}
      <RecibidoVueltoCC
        id="cobro-cc-recibido"
        valor={formatearEntrada(recibido)}
        activo={activo === 'recibido'}
        {vueltoTexto}
        onInput={(ev) => alEscribir(ev, 'recibido')}
        onFocus={() => (activo = 'recibido')}
      />
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} testid="teclado-cobro-cuenta" />
  </div>
  {/if}

  {#snippet pie()}
    {#if esEstadoPanelCC(flujo.estado) && flujo.pendiente !== null}
      <PiePanelCobroCC
        estado={flujo.estado}
        resultado={flujo.resultado}
        onReintentar={() => void flujo.reintentar()}
        onVerCuenta={verCuenta}
        onCerrar={alCerrar}
      />
    {:else}
    <input
      id="cobro-cc-nota"
      bind:value={nota}
      aria-label="Nota (opcional)"
      class="h-[3em] w-[22em] min-w-0 rounded-[0.625em] border border-borde bg-white px-[0.875em] text-tinta"
      type="text"
      autocomplete="off"
      maxlength="200"
      disabled={enviando}
      placeholder="Nota (opcional): ej. abono parcial"
    />
    <div class="flex-1"></div>
    <button
      type="button"
      data-testid="cobro-cuenta-confirmar"
      aria-label="Cobrar {montoCentavos !== null ? formatearPantalla(montoCentavos) : ''}"
      class="inline-flex h-[2.5em] items-center gap-[0.4167em] rounded-[0.5em] bg-cobrar px-[1.0833em] text-[1.5em] font-extrabold whitespace-nowrap text-white tabular-nums hover:bg-cobrar-oscuro disabled:opacity-60"
      disabled={!puede}
      onclick={() => void cobrar()}
    >
      {#if enviando}Cobrando…{:else}
        {montoCentavos !== null && montoCentavos > 0 ? formatearPantalla(montoCentavos) : '$0'}
        <svg class="size-[1em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"
          ><path d="M5 12l5 5L20 7"></path></svg
        >
      {/if}
    </button>
    {/if}
  {/snippet}
</MarcoModal>
