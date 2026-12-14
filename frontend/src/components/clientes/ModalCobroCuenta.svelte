<script lang="ts">
  // Cobro de la cuenta en efectivo desde la cuenta del cliente (T-DIS-06 carril B, relevamiento 4.3; base lienzo
  // CobroCuenta, 860×620 con teclado numérico). Solo efectivo, como antes: los otros medios siguen en la caja con
  // Alt+W. Mismo POST /api/clientes/{id}/pagos; el backend valida la deuda y el turno. RF-71, RN-22, RNF-12.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import type { Cliente, ClienteClientesApi, ResultadoCobroCC } from '../../lib/clientesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { iniciales } from '../../lib/iniciales'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { aplicarTeclaNumerica, type TeclaNumerica } from '../../lib/tecladoNumerico'
  import CampoGrande from '../marco/CampoGrande.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import TecladoNumerico from '../marco/TecladoNumerico.svelte'

  interface Props {
    cliente: Cliente
    clientesApi: ClienteClientesApi
    alCobrar: (r: ResultadoCobroCC) => void
    alCerrar: () => void
  }
  let { cliente, clientesApi, alCobrar, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let monto = $state(cliente.saldoCentavos > 0 ? centavosAEntrada(cliente.saldoCentavos) : '')
  let recibido = $state('')
  let nota = $state('')
  let activo = $state<'monto' | 'recibido'>('monto')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let campoMonto = $state<HTMLInputElement>()

  const montoCentavos = $derived(monto === '' ? null : parsearCentavos(sinComaFinal(monto)))
  const recibidoCentavos = $derived(recibido === '' ? null : parsearCentavos(sinComaFinal(recibido)))

  /** Línea de estado bajo los campos: qué pasa si se cobra así. */
  const estado = $derived.by((): { tono: 'exito' | 'aviso' | 'error'; texto: string } | null => {
    if (montoCentavos === null || montoCentavos <= 0) return null
    if (montoCentavos > cliente.saldoCentavos) return { tono: 'error', texto: `No puede pasar la deuda (${formatearPantalla(cliente.saldoCentavos)}).` }
    if (recibidoCentavos !== null && recibidoCentavos < montoCentavos) return { tono: 'error', texto: 'Falta efectivo.' }
    const vuelto = recibidoCentavos === null ? 0 : recibidoCentavos - montoCentavos
    const resto = cliente.saldoCentavos - montoCentavos
    const partes = [resto === 0 ? '✓ Queda al día.' : `Le queda debiendo ${formatearPantalla(resto)}.`]
    if (vuelto > 0) partes.push(`Vuelto: ${formatearPantalla(vuelto)}`)
    return { tono: resto === 0 ? 'exito' : 'aviso', texto: partes.join(' ') }
  })
  const puede = $derived(estado !== null && estado.tono !== 'error' && !enviando)

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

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
    enviando = true
    error = null
    try {
      const r = await clientesApi.registrarPago(cliente.id, {
        montoCentavos,
        efectivoRecibidoCentavos: recibidoCentavos,
        nota: nota.trim() === '' ? null : nota.trim(),
      })
      alCobrar(r)
    } catch (e) {
      error = mensaje(e)
    } finally {
      enviando = false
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
      void cobrar()
    }
  }

  onMount(() => {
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
  tamano="h-[38.75em] max-w-[53.75em]"
  ariaCerrar="Volver a la cuenta"
  testid="modal-cobro-cuenta"
  cerrarDeshabilitado={enviando}
  onkeydown={alTeclear}
>
  <div class="flex min-h-0 flex-1 gap-[1em]">
    <div class="flex min-w-0 flex-1 flex-col gap-[0.75em]">
      <div class="flex h-[5em] shrink-0 items-center gap-[0.875em] rounded-[0.75em] border-2 border-foco bg-seleccion px-[1em]">
        <span aria-hidden="true" class="flex size-[2.75em] shrink-0 items-center justify-center rounded-full bg-foco font-extrabold text-white">{iniciales(cliente.nombre)}</span>
        <div class="min-w-0">
          <div class="truncate text-[1.125em] font-bold">{cliente.nombre}</div>
          <div class="text-[0.9375em] font-bold text-aviso-texto">Debe {formatearPantalla(cliente.saldoCentavos)}</div>
        </div>
      </div>
      <div onfocusin={() => (activo = 'monto')}>
        <CampoGrande id="cobro-cc-monto" etiqueta="Paga ahora" valor={formatearEntrada(monto)} onInput={(ev) => alEscribir(ev, 'monto')} bind:campo={campoMonto} />
      </div>
      <div class="grid grid-cols-2 gap-[0.875em]">
        <div class="flex min-w-0 flex-col" onfocusin={() => (activo = 'recibido')}>
          <label class="etiqueta-campo" for="cobro-cc-recibido">Efectivo recibido</label>
          <input
            id="cobro-cc-recibido"
            value={formatearEntrada(recibido)}
            oninput={(ev) => alEscribir(ev, 'recibido')}
            class="campo-chico h-[2.8em] text-right tabular-nums"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            placeholder="Exacto"
          />
        </div>
        <div class="flex min-w-0 flex-col">
          <label class="etiqueta-campo" for="cobro-cc-nota">Nota (opcional)</label>
          <input id="cobro-cc-nota" bind:value={nota} class="campo-chico h-[2.8em]" type="text" autocomplete="off" maxlength="200" />
        </div>
      </div>
      {#if estado}
        <p class="m-0 text-[0.9375em] font-bold {TONO[estado.tono]}" data-testid="cobro-cuenta-estado" role={estado.tono === 'error' ? 'alert' : 'status'}>{estado.texto}</p>
      {/if}
      {#if error}
        <p class="m-0 text-[0.9375em] font-semibold text-error" role="alert">✕ {error}</p>
      {/if}
      <p class="nota-modal mt-auto">Solo efectivo. Para cobrar con otro medio, usá la caja (Alt+W).</p>
    </div>
    <TecladoNumerico onTecla={alTecla} deshabilitado={enviando} testid="teclado-cobro-cuenta" />
  </div>

  {#snippet pie()}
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
  {/snippet}
</MarcoModal>
