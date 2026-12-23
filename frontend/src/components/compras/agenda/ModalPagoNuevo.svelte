<script lang="ts">
  // Anotar un pago a un proveedor (RF-43; T-PC6-03, dibujos PagoNuevo, PagoNuevoRepetido y PagoNuevoError). Modo MODAL
  // (el lector se ignora, RN-15). «Para» (el proveedor), «Concepto», «Monto» con teclado numérico y «Vence». La clave de la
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
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CampoGrande from '../../marco/CampoGrande.svelte'
  import Desplegable from '../../gestion/Desplegable.svelte'
  import MarcoModal from '../../marco/MarcoModal.svelte'
  import TecladoNumerico from '../../marco/TecladoNumerico.svelte'

  interface Props {
    agendaApi: ClienteAgenda
    proveedores: ReadonlyArray<{ id: number; nombre: string }>
    alHecho: () => void
    alCerrar: () => void
  }
  let { agendaApi, proveedores, alHecho, alCerrar }: Props = $props()

  const audio = crearAudioWeb()
  const clave = crypto.randomUUID()

  let proveedorId = $state('')
  let errorProveedor = $state<string | null>(null)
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

  onMount(() => document.getElementById('pago-para')?.focus())

  function limpiar(): void {
    errorProveedor = errorConcepto = errorMonto = errorVence = errorGeneral = null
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
    if (proveedorId === '') {
      audio.error()
      errorProveedor = 'Elegí el proveedor.'
      document.getElementById('pago-para')?.focus()
      return
    }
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
    if (vence === '') {
      audio.error()
      errorVence = 'Elegí cuándo vence.'
      return
    }
    enviando = true
    try {
      await agendaApi.crearPago({ claveSolicitud: clave, proveedorId: Number(proveedorId), concepto: concepto.trim(), montoCentavos: centavos, vence, aceptarRepetido })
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

<MarcoModal titulo="Anotar pago" onCerrar={alCerrar} cerrarDeshabilitado={enviando} tamano="h-[42em] max-w-[51.25em]" ariaCerrar="Cerrar" testid="modal-pago-nuevo" alinearPie="libre">
  {#if repetido}
    <!-- El aviso va arriba, a todo el ancho del modal (dibujo PagoNuevoRepetido). -->
    <AvisoGestion tono="aviso" texto={repetido} testid="pago-repetido">
      {#snippet accion()}
        <button type="button" class="boton-fila border-current! font-bold text-inherit!" disabled={enviando} data-testid="pago-cargar-igual" onclick={() => void anotar(true)}>Cargar igual</button>
      {/snippet}
    </AvisoGestion>
  {/if}
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.875em]">
      <div class="flex flex-col">
        <label class="etiqueta-campo" for="pago-para">Para</label>
        <Desplegable id="pago-para" modal bind:valor={proveedorId} invalido={errorProveedor !== null} testid="pago-proveedor" onchange={limpiar}>
          <option value="">Elegí el proveedor</option>
          {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
        </Desplegable>
        {#if errorProveedor}<span class="mt-[0.25em] text-[0.875em] font-semibold text-error" role="alert" data-testid="pago-error-proveedor">✕ {errorProveedor}</span>{/if}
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
    <button type="button" class="boton-secundario" disabled={enviando} data-testid="pago-cancelar" onclick={alCerrar}>Cancelar</button>
    <span class="flex-1"></span>
    <button type="button" class="boton-primario" disabled={enviando} data-testid="pago-anotar" onclick={() => void anotar(false)}>{rotulo}</button>
  {/snippet}
</MarcoModal>
