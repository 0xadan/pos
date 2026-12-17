<script lang="ts">
  // «Sacar con la webcam» (RF-56, dibujos ProductoFotoWebcam y ProductoFotoWebcamSinCamara): vista en vivo 4:3,
  // «Sacar» captura un JPEG y lo entrega (la ficha lo sube y cierra). Sin cámara o sin permiso: panel «!» con
  // «Reintentar» y «Subir foto». Al cerrar siempre se apaga la cámara. El <video> usa srcObject (CSP sin blob:).
  import { onDestroy, onMount } from 'svelte'
  import { abrirCamara, capturarJPEG, detener } from '../../lib/webcam'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    onCapturar: (foto: Blob) => void
    /** «Subir foto» del panel sin cámara: cierra este modal y abre el selector de archivos. */
    onSubirArchivo: () => void
    onCerrar: () => void
  }
  let { onCapturar, onSubirArchivo, onCerrar }: Props = $props()

  let estado = $state<'abriendo' | 'lista' | 'sin_camara'>('abriendo')
  let stream = $state<MediaStream | null>(null)
  let video = $state<HTMLVideoElement>()
  let sacando = $state(false)
  let destruido = false

  async function abrir(): Promise<void> {
    estado = 'abriendo'
    if (stream) detener(stream)
    stream = null
    const r = await abrirCamara()
    if (destruido) {
      if ('stream' in r) detener(r.stream)
      return
    }
    if ('error' in r) {
      estado = 'sin_camara'
      return
    }
    stream = r.stream
    estado = 'lista'
  }

  $effect(() => {
    if (video && stream) {
      video.srcObject = stream
      void video.play().catch(() => undefined)
    }
  })

  async function sacar(): Promise<void> {
    if (!video || sacando || estado !== 'lista') return
    sacando = true
    try {
      const foto = await capturarJPEG(video)
      if (foto !== null) onCapturar(foto)
    } finally {
      sacando = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || ev.repeat) return
    if (esTeclaVolver(ev)) {
      usarTecla(ev)
      onCerrar()
    }
  }

  onMount(() => void abrir())
  onDestroy(() => {
    destruido = true
    if (stream) detener(stream)
  })
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo="Sacar con la webcam"
  idTitulo="titulo-webcam"
  {onCerrar}
  ariaCerrar="Cerrar"
  tamano="h-[41.25em] max-w-[47.5em]"
  testid="modal-webcam"
  claseCuerpo="flex flex-col px-[1.5em] py-[1.25em]"
>
  {#if estado === 'sin_camara'}
    <div class="flex min-h-0 flex-1 flex-col items-center justify-center rounded-[0.875em] bg-fondo" data-testid="webcam-sin-camara">
      <span aria-hidden="true" class="mb-[0.4em] flex size-[2.1333em] items-center justify-center rounded-full bg-aviso text-[1.875em] font-black text-white">!</span>
      <p class="m-0 mb-[1.25em] text-[1.5em] font-bold">No se encontró la cámara</p>
      <div class="flex gap-[0.75em]">
        <button type="button" class="boton-fila !h-[3.2em] !rounded-[0.6667em] !px-[1.2em] !text-[0.9375em]" onclick={() => void abrir()}>Reintentar</button>
        <button type="button" class="boton-fila !h-[3.2em] !rounded-[0.6667em] !px-[1.2em] !text-[0.9375em]" onclick={onSubirArchivo}>Subir foto</button>
      </div>
    </div>
  {:else}
    <div class="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-[0.875em] bg-marca" aria-busy={estado === 'abriendo'}>
      {#if estado === 'lista'}
        <video bind:this={video} class="aspect-[4/3] h-full object-cover" autoplay muted playsinline aria-label="Vista de la cámara"></video>
      {/if}
    </div>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-primario disabled:!bg-superficie-2 disabled:!text-tinta-3 disabled:!opacity-100" disabled={estado !== 'lista' || sacando} data-testid="webcam-sacar" onclick={() => void sacar()}>Sacar</button>
  {/snippet}
</MarcoModal>
