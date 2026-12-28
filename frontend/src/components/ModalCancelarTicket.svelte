<script lang="ts">
  // «Cancelar el ticket» (F11; HU-17, RN-21), lienzo C-Cancelar: «Se borran los N artículos ($X).», motivo en
  // círculos «El cliente no lo lleva / Error de carga / Otro» sin ninguno elegido al abrir (decisión 9), y con «Otro»
  // un campo obligatorio para escribirlo (1–500 caracteres, queda en LOG_AUDITORIA). Los motivos también se eligen con 1, 2 y 3. Modo MODAL 'ignorar' (el
  // lector se ignora); el campo está blindado contra ráfagas con esDeRafaga.
  import { tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { MOTIVOS_CANCELAR, motivoCancelacion, type MotivoCancelar } from '../lib/cancelarTicket'
  import { esDeRafaga } from '../teclado/lectorDom'
  import { formatearPantalla } from '../lib/dinero'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Campo from './base/Campo.svelte'
  import Circulos from './base/Circulos.svelte'
  import Ventana from './base/Ventana.svelte'
  import ErrorCampo from './base/ErrorCampo.svelte'

  let {
    articulos = 0,
    totalCentavos = 0,
    enviando = false,
    errorExterno = null,
    conPago = false,
    onConfirmar,
    onCancelar,
    onLimpiarError,
  }: {
    /** Artículos y total del ticket para «Se borran los N artículos ($X).». */
    articulos?: number
    totalCentavos?: number
    enviando?: boolean
    errorExterno?: string | null
    /** El ticket tiene un pago cargado: antes de cancelar hay que quitarlo. */
    conPago?: boolean
    onConfirmar: (motivo: string) => Promise<void> | void
    onCancelar: () => void
    onLimpiarError?: () => void
  } = $props()

  const audio = crearAudioWeb()

  let dialogo: HTMLDivElement | undefined = $state()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let elegido = $state<MotivoCancelar | null>(null)
  let motivo = $state('')
  let errorLocal = $state<string | null>(null)

  const errorVisible = $derived(errorLocal ?? errorExterno)

  let enRafaga = false
  let candidatoPrevio: { motivo: string; errorLocal: string | null } | null = null
  let previoALaRafaga: { motivo: string; errorLocal: string | null } | null = null

  function capturar(): { motivo: string; errorLocal: string | null } {
    return { motivo, errorLocal }
  }

  async function elegir(id: MotivoCancelar): Promise<void> {
    if (enviando) return
    elegido = id
    errorLocal = null
    onLimpiarError?.()
    if (id === 'otro') {
      await tick()
      campoMotivo?.focus()
    }
  }

  function alTeclearModal(ev: KeyboardEvent): void {
    if (esDeRafaga(ev)) {
      if (!enRafaga) {
        enRafaga = true
        previoALaRafaga = candidatoPrevio ?? capturar()
      }
      return
    }
    if (ev.key !== 'Shift') {
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio =
        ev.key.length === 1 && !ev.ctrlKey && !ev.altKey && !ev.metaKey && !ev.repeat ? capturar() : null
    }
    // 1, 2 y 3 eligen la píldora (fuera del campo de «Otro», donde escriben).
    if (ev.target !== campoMotivo && !ev.ctrlKey && !ev.altKey && !ev.metaKey && /^[1-3]$/.test(ev.key)) {
      ev.preventDefault()
      void elegir(MOTIVOS_CANCELAR[Number(ev.key) - 1].id)
    }
  }

  function alEditar(ev: Event): void {
    const valor = (ev.currentTarget as HTMLInputElement).value
    if (enRafaga && previoALaRafaga !== null && !ev.isTrusted && valor === previoALaRafaga.motivo) {
      motivo = previoALaRafaga.motivo
      errorLocal = previoALaRafaga.errorLocal
      enRafaga = false
      previoALaRafaga = null
      candidatoPrevio = null
      return
    }
    motivo = valor
    errorLocal = null
    onLimpiarError?.()
  }

  export async function confirmar(): Promise<void> {
    if (enviando) return
    const r = motivoCancelacion(elegido, motivo)
    if ('error' in r) {
      audio.error()
      errorLocal = r.error
      if (elegido === 'otro') campoMotivo?.focus()
      return
    }
    errorLocal = null
    onLimpiarError?.()
    await onConfirmar(r.motivo)
  }
</script>

<Ventana
  titulo="Cancelar el ticket"
  onCerrar={onCancelar}
  idTitulo="titulo-cancelar-ticket"
  tamano="max-w-105"
  cerrarDeshabilitado={enviando}
  bind:dialogo
  testid="modal-cancelar-ticket"
  onkeydown={alTeclearModal}
>
  <!-- El foco arranca acá y no en un motivo: nada queda elegido al abrir (decisión 9). -->
  <p class="sin-aro outline-none m-0 text-control tabular-nums" tabindex="-1" data-foco-inicial>
    Se {articulos === 1 ? 'borra el' : 'borran los'} <b>{articulos === 1 ? 'artículo' : `${articulos} artículos`} ({formatearPantalla(totalCentavos)})</b>. No se
    puede deshacer.
  </p>
  <Circulos
    opciones={MOTIVOS_CANCELAR}
    {elegido}
    onElegir={(id) => void elegir(id)}
    rotulo="¿Por qué?"
    deshabilitado={enviando}
    testid="motivo-cancelar"
  />
  {#if elegido === 'otro'}
    <Campo
      id="campo-motivo-cancelar"
      rotulo="Motivo"
      placeholder="Contá qué pasó"
      value={motivo}
      oninput={alEditar}
      bind:elemento={campoMotivo}
    />
  {/if}
  {#if errorVisible}
    <ErrorCampo como="p">{errorVisible}</ErrorCampo>
  {/if}
  {#if conPago}
    <Aviso tipo="atencion" titulo="El ticket tiene un pago cargado." texto="Primero hay que quitarlo." testid="cancelar-con-pago" />
  {/if}
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onCancelar}>Seguir vendiendo</Boton>
    <Boton
      variante={elegido === null ? 'peligro' : 'peligro-lleno'}
      sinFoco
      disabled={enviando || elegido === null}
      onclick={() => void confirmar()}>{enviando ? 'Cancelando…' : 'Cancelar el ticket'}</Boton
    >
  {/snippet}
</Ventana>
