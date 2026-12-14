<script lang="ts">
  // «¿Cancelar el ticket?» (F11; HU-17, RN-21). Desde T-DIS-04 (carril A) es el lienzo Cancelar: marco común de
  // 640×460, «Se borran los N artículos ($X).», motivo en píldoras «El cliente no lo lleva / Error de carga /
  // Otro» sin ninguna elegida al abrir (decisión 9), y con «Otro» un campo obligatorio para escribirlo (1–500
  // caracteres, queda en LOG_AUDITORIA). Las píldoras también se eligen con 1, 2 y 3. Modo MODAL 'ignorar' (el
  // lector se ignora); el campo está blindado contra ráfagas con esDeRafaga.
  import { onMount, tick } from 'svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { fraseCancelar, MOTIVOS_CANCELAR, motivoCancelacion, type MotivoCancelar } from '../lib/cancelarTicket'
  import { esDeRafaga } from '../teclado/lectorDom'
  import MarcoModal from './marco/MarcoModal.svelte'
  import Pildoras from './marco/Pildoras.svelte'

  let {
    articulos = 0,
    totalCentavos = 0,
    enviando = false,
    errorExterno = null,
    onConfirmar,
    onCancelar,
    onLimpiarError,
  }: {
    /** Artículos y total del ticket para «Se borran los N artículos ($X).». */
    articulos?: number
    totalCentavos?: number
    enviando?: boolean
    errorExterno?: string | null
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

  onMount(() => {
    dialogo?.focus()
  })

  async function elegir(id: MotivoCancelar): Promise<void> {
    if (enviando) return
    elegido = id
    errorLocal = null
    onLimpiarError?.()
    if (id === 'otro') {
      await tick()
      campoMotivo?.focus()
    } else {
      dialogo?.focus()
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

<MarcoModal
  titulo="¿Cancelar el ticket?"
  onCerrar={onCancelar}
  idTitulo="titulo-cancelar-ticket"
  tamano="h-[28.75em] max-w-[40em]"
  cerrarDeshabilitado={enviando}
  bind:dialogo
  testid="modal-cancelar-ticket"
  onkeydown={alTeclearModal}
>
  <p class="text-[1.25em] font-bold leading-[normal] tabular-nums">{fraseCancelar(articulos, totalCentavos)}</p>
  <p class="etiqueta-campo mb-0" id="cancelar-por-que">¿Por qué?</p>
  <Pildoras opciones={MOTIVOS_CANCELAR} {elegido} onElegir={(id) => void elegir(id)} etiqueta="¿Por qué?" testid="motivo-cancelar" deshabilitado={enviando} />
  {#if elegido === 'otro'}
    <div class="flex flex-col">
      <label class="etiqueta-campo" for="campo-motivo-cancelar">Motivo</label>
      <input
        id="campo-motivo-cancelar"
        bind:this={campoMotivo}
        value={motivo}
        oninput={alEditar}
        class="campo-chico"
        type="text"
        autocomplete="off"
        spellcheck="false"
        placeholder="Contá qué pasó"
      />
    </div>
  {/if}
  {#if errorVisible}
    <p class="font-semibold text-error" role="alert">{errorVisible}</p>
  {/if}
  <div class="flex-1"></div>
  <p class="nota-modal">Queda registrado con el motivo.</p>
  {#snippet pie()}
    <button
      type="button"
      class="boton-peligro"
      tabindex="-1"
      disabled={enviando || elegido === null}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void confirmar()}>{enviando ? 'Cancelando…' : 'Cancelar ticket'}</button
    >
  {/snippet}
</MarcoModal>
