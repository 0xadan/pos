<script lang="ts">
  // Anotar un pago a un proveedor (RF-43; T-PC6-03, dibujos PagoNuevo, PagoNuevoRepetido y PagoNuevoError). Modo MODAL
  // (el lector se ignora, RN-15). «Para» fijo, «Concepto», «Monto» con teclado numérico y «Vence». La clave de la
  // solicitud nace al abrir y se reusa en todo reintento del mismo modal (un 409 repetido, un corte de red): un modal
  // nuevo lleva clave nueva. No mueve la caja: el backend solo anota. Importes en centavos, sin float.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import { accionErrorPago } from '../../../lib/agendaVista'
  import type { ClienteAgenda } from '../../../lib/agendaApi'
  import { crearAudioWeb } from '../../../lib/audio'
  import { parsearCentavos } from '../../../lib/dinero'
  import { rotuloConImporte } from '../../../lib/modalesDinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../../../lib/tecladoNumerico'
  import { mensajeError } from '../errores'
  import CampoGrande from '../../marco/CampoGrande.svelte'
  import MarcoModal from '../../marco/MarcoModal.svelte'
  import TecladoNumerico from '../../marco/TecladoNumerico.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    proveedor: { id: number; nombre: string }
    alHecho: () => void
    alCerrar: () => void
  }
  let { agendaApi, proveedor, alHecho, alCerrar }: Props = $props()

  const audio = crearAudioWeb()
  const clave = crypto.randomUUID()

  let concepto = $state('')
  let monto = $state('')
  let vence = $state('')
  let enviando = $state(false)
  let errorConcepto = $state<string | null>(null)
  let errorMonto = $state<string | null>(null)
  let errorVence = $state<string | null>(null)
  let repetido = $state<string | null>(null)
  let errorGeneral = $state<string | null>(null)
  let campoConcepto: HTMLInputElement | undefined = $state()
  let campoMonto: HTMLInputElement | undefined = $state()

  const centavos = $derived(parsearCentavos(sinComaFinal(monto)))
  const rotulo = $derived(enviando ? 'Enviando…' : rotuloConImporte('Anotar', centavos !== null && centavos > 0 ? centavos : null))

  onMount(() => campoConcepto?.focus())

  function limpiar(): void {
    errorConcepto = errorMonto = errorVence = errorGeneral = null
    repetido = null
  }

  function alEscribirMonto(ev: Event): void {
    const c = ev.currentTarget as HTMLInputElement
    monto = entradaDesdeTexto(c.value)
    c.value = formatearEntrada(monto)
    limpiar()
  }

  function alTecla(t: TeclaNumerica): void {
    if (enviando) return
    monto = aplicarTeclaNumerica(monto, t)
    limpiar()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      if (!enviando) alCerrar()
    }
  }

  function campoDelError(mensaje: string): 'concepto' | 'monto' | 'vence' | null {
    const m = mensaje.toLowerCase()
    if (m.includes('fecha')) return 'vence'
    if (m.includes('monto')) return 'monto'
    if (m.includes('concepto')) return 'concepto'
    return null
  }

  async function anotar(aceptarRepetido: boolean): Promise<void> {
    if (enviando) return
    limpiar()
    if (concepto.trim() === '') {
      audio.error()
      errorConcepto = 'Escribí el concepto (hasta 120 letras).'
      campoConcepto?.focus()
      return
    }
    if (centavos === null || centavos <= 0) {
      audio.error()
      errorMonto = 'El monto tiene que ser mayor que cero.'
      campoMonto?.focus()
      return
    }
    enviando = true
    try {
      await agendaApi.crearPago({ claveSolicitud: clave, proveedorId: proveedor.id, concepto: concepto.trim(), montoCentavos: centavos, vence, aceptarRepetido })
      alHecho()
    } catch (e) {
      audio.error()
      if (e instanceof ErrorApi) {
        const accion = accionErrorPago(e.codigo)
        const campo = accion === 'campo' ? campoDelError(e.message) : null
        if (accion === 'cargar_igual') repetido = e.message
        else if (campo === 'vence') errorVence = e.message
        else if (campo === 'monto') errorMonto = e.message
        else if (campo === 'concepto') errorConcepto = e.message
        else errorGeneral = mensajeError(e)
      } else errorGeneral = mensajeError(e)
    } finally {
      enviando = false
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Anotar pago" onCerrar={alCerrar} cerrarDeshabilitado={enviando} tamano="h-[40em] max-w-[51.25em]" ariaCerrar="Cerrar" testid="modal-pago-nuevo">
  {#if repetido}
    <!-- El aviso va arriba, a todo el ancho del modal (dibujo PagoNuevoRepetido). -->
    <div class="flex min-h-[3.25em] shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo py-[0.1875em] pr-[0.5em] pl-[0.75em] text-aviso-texto" role="alert" data-testid="pago-repetido">
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
      <b class="min-w-0 flex-1 text-[0.9375em]">{repetido}</b>
      <button type="button" class="boton-fila border-current! font-bold text-inherit!" disabled={enviando} data-testid="pago-cargar-igual" onclick={() => void anotar(true)}>Cargar igual</button>
    </div>
  {/if}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
      <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
        <span class="text-[0.9375em] text-tinta-2">Para</span>
        <span class="min-w-0 flex-1 truncate text-[1.25em] font-bold" data-testid="pago-proveedor">{proveedor.nombre}</span>
      </div>
      <div class="flex flex-col">
        <label class="etiqueta-campo" for="pago-concepto">Concepto</label>
        <input
          id="pago-concepto"
          bind:this={campoConcepto}
          bind:value={concepto}
          oninput={limpiar}
          class="campo-chico px-[0.9em] {errorConcepto ? 'border-error!' : ''}"
          type="text"
          maxlength={120}
          autocomplete="off"
          spellcheck="false"
          aria-invalid={errorConcepto ? 'true' : undefined}
          data-testid="pago-concepto"
        />
        {#if errorConcepto}<span class="mt-[0.25em] text-[0.875em] font-semibold text-error" role="alert" data-testid="pago-error-concepto">✕ {errorConcepto}</span>{/if}
      </div>
      <CampoGrande
        id="pago-monto"
        etiqueta="Monto"
        valor={formatearEntrada(monto)}
        onInput={alEscribirMonto}
        bind:campo={campoMonto}
        invalido={errorMonto !== null}
        describedby="pago-error-monto"
        testid="pago-monto"
      />
      {#if errorMonto}<span class="text-[0.875em] font-semibold text-error" role="alert" id="pago-error-monto" data-testid="pago-error-monto">✕ {errorMonto}</span>{/if}
      <div class="flex flex-col">
        <label class="etiqueta-campo" for="pago-vence">Vence</label>
        <input
          id="pago-vence"
          bind:value={vence}
          oninput={limpiar}
          class="campo-chico px-[0.9em] [&::-webkit-calendar-picker-indicator]:hidden {errorVence ? 'border-error!' : ''}"
          type="date"
          aria-invalid={errorVence ? 'true' : undefined}
          data-testid="pago-vence"
        />
        {#if errorVence}<span class="mt-[0.25em] text-[0.875em] font-semibold text-error" role="alert" data-testid="pago-error-vence">✕ {errorVence}</span>{/if}
      </div>
      {#if errorGeneral}<p class="m-0 text-[0.9375em] font-semibold text-error" role="alert" data-testid="pago-error">{errorGeneral}</p>{/if}
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} />
  </div>

  {#snippet pie()}
    <button type="button" class="boton-primario" disabled={enviando} data-testid="pago-anotar" onclick={() => void anotar(false)}>{rotulo}</button>
  {/snippet}
</MarcoModal>
