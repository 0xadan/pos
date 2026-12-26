<script lang="ts">
  // «Sacar con la webcam» (RF-56, dibujos ProductoFotoWebcam y ProductoFotoWebcamSinCamara): vista en vivo 4:3,
  // «Sacar» captura un JPEG y lo entrega (la ficha lo sube y cierra). Sin cámara o sin permiso: panel «!» con
  // «Reintentar» y «Subir foto». Al cerrar siempre se apaga la cámara. El <video> usa srcObject (CSP sin blob:).
  import { onDestroy, onMount, tick } from 'svelte'
  import { abrirCamara, capturarJPEG, detener } from '../../lib/webcam'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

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
  let dialogo = $state<HTMLDivElement>()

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
    } else {
      stream = r.stream
      estado = 'lista'
    }
    // «Reintentar» desaparece con el foco puesto: sin esto, Esc no llega a la ventana.
    await tick()
    if (document.activeElement === document.body) dialogo?.focus()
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

  onMount(() => void abrir())
  onDestroy(() => {
    destruido = true
    if (stream) detener(stream)
  })
</script>

<Ventana titulo="Sacar con la cámara" {onCerrar} tamano="max-w-155" testid="modal-webcam" bind:dialogo>
  {#if estado === 'sin_camara'}
    <div class="flex h-75 flex-col items-center justify-center gap-2 rounded-control border border-dashed border-borde-control bg-fondo" data-testid="webcam-sin-camara">
      <Icono nombre="atencion" tamano={30} class="text-atencion" />
      <b class="text-panel">No se encontró la cámara</b>
      <div class="flex gap-2">
        <Boton onclick={() => void abrir()}>Reintentar</Boton>
        <Boton onclick={onSubirArchivo}>Subir foto</Boton>
      </div>
    </div>
  {:else}
    <div class="flex h-75 items-center justify-center overflow-hidden rounded-control bg-azul-oscuro" aria-busy={estado === 'abriendo'}>
      {#if estado === 'lista'}
        <video bind:this={video} class="aspect-[4/3] h-full object-cover" autoplay muted playsinline aria-label="Vista de la cámara"></video>
      {/if}
    </div>
  {/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" disabled={estado !== 'lista' || sacando} data-testid="webcam-sacar" onclick={() => void sacar()}>Sacar</Boton>
  {/snippet}
</Ventana>
