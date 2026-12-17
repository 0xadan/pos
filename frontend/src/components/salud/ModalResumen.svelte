<script lang="ts">
  // «Enviar resumen» (RF-58, CP-09; T-PC4-04, diseño Resumen / ResumenCopiado / ResumenError, GUIA-ALMACEN 2.3, 3.5, 3.8
  // y 3.10): 640×600 con el texto que arma el backend en un recuadro de dato. «Copiar» pasa un momento a «✓ Copiado»;
  // «Abrir WhatsApp» es un enlace (wa.me, sin teléfono) con aspecto de botón negro: nunca se abre solo. Mientras carga o si
  // falla, los dos botones quedan apagados; el error dice solo «No se pudo armar el resumen» + «Reintentar».
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearClienteSalud, type ResumenDiario } from '../../lib/saludApi'
  import { api } from '../../stores/sesion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    turnoId: number
    onCerrar: () => void
  }
  const { turnoId, onCerrar }: Props = $props()

  /** Cuánto dura «✓ Copiado». */
  const MS_COPIADO = 2000

  const salud = crearClienteSalud(api)
  const audio = crearAudioWeb()
  let dialogo: HTMLDivElement | undefined = $state()
  let resumen = $state<ResumenDiario | null>(null)
  let cargando = $state(true)
  let fallo = $state(false)
  let copiado = $state(false)
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let vivo = true

  async function cargar(): Promise<void> {
    cargando = true
    fallo = false
    try {
      const r = await salud.resumenDiario(turnoId)
      if (vivo) resumen = r
    } catch {
      if (vivo) fallo = true
    } finally {
      if (vivo) cargando = false
    }
  }

  async function copiar(): Promise<void> {
    if (resumen === null) return
    try {
      await navigator.clipboard.writeText(resumen.texto)
    } catch {
      // El diseño no dibuja un texto para esto: solo el sonido de error (el botón no cambia).
      audio.error()
      return
    }
    copiado = true
    clearTimeout(temporizador)
    temporizador = setTimeout(() => (copiado = false), MS_COPIADO)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      vivo = false
      clearTimeout(temporizador)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const listo = $derived(resumen !== null && !cargando && !fallo)
  const APAGADO = 'bg-superficie-2 text-tinta-3 opacity-100 border-0'
</script>

<MarcoModal
  titulo="Enviar resumen"
  idTitulo="titulo-resumen"
  tamano="h-[37.5em] max-w-[40em]"
  capa="encima"
  testid="modal-resumen"
  testidCerrar="modal-resumen-cerrar"
  ariaCerrar="Cerrar"
  bind:dialogo
  {onCerrar}
>
  {#if fallo}
    <div
      role="alert"
      data-testid="resumen-error"
      class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.875em] bg-fondo text-center"
    >
      <span aria-hidden="true" class="flex h-[2.1333em] w-[2.1333em] items-center justify-center rounded-full bg-error text-[1.875em] font-black text-white">✕</span>
      <div class="mt-[0.1667em] text-[1.5em] font-bold">No se pudo armar el resumen</div>
      <button
        type="button"
        tabindex="-1"
        data-testid="resumen-reintentar"
        class="mt-[0.8em] h-[3.2em] rounded-[0.6667em] border border-borde bg-white px-[1.2em] text-[0.9375em] font-semibold hover:bg-suave"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => void cargar()}>Reintentar</button
      >
    </div>
  {:else if resumen === null}
    <p class="flex min-h-0 flex-1 items-center justify-center rounded-[0.75em] bg-fondo text-tinta-2" role="status" data-testid="resumen-cargando">Armando el resumen…</p>
  {:else}
    <div
      class="min-h-0 flex-1 overflow-y-auto rounded-[0.75em] bg-fondo px-[1.125em] py-[1em] leading-[1.5] whitespace-pre-line tabular-nums"
      data-testid="resumen-texto"
    >{resumen.texto}</div>
  {/if}

  {#snippet pie()}
    <button
      type="button"
      tabindex="-1"
      data-testid="resumen-copiar"
      aria-live="polite"
      disabled={!listo}
      class="h-[3.5em] rounded-[0.625em] px-[1.25em] whitespace-nowrap {copiado
        ? 'border border-exito-borde bg-exito-fondo font-bold text-exito-texto'
        : listo
          ? 'border border-borde bg-white font-semibold text-tinta hover:bg-fondo'
          : `${APAGADO} font-semibold`}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void copiar()}>{#if copiado}✓ Copiado{:else}Copiar{/if}</button
    >
    {#if listo && resumen && resumen.urlWhatsapp !== ''}
      <a
        href={resumen.urlWhatsapp}
        target="_blank"
        rel="noopener"
        tabindex="-1"
        data-testid="resumen-whatsapp"
        class="boton-primario no-underline hover:text-white"
        onmousedown={(ev) => ev.preventDefault()}>Abrir WhatsApp</a
      >
    {:else}
      <span aria-disabled="true" data-testid="resumen-whatsapp" class="boton-primario {APAGADO}">Abrir WhatsApp</span>
    {/if}
  {/snippet}
</MarcoModal>
