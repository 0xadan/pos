<script lang="ts">
  // Tarjeta «Foto» de la ficha del producto (RF-56, T-PC5-04, tanda 1): como los dibujos Almacén ProductoFoto*.
  // Columna de 300 px arriba del historial. Miniatura o «Sin foto»; «Subir foto» (archivo .jpg/.png), «Sacar con la
  // webcam»; con foto, «Quitar fondo» (solo el Dueño; manda la foto a Google) y «Quitar foto» (con confirmación).
  // Quitar fondo espera hasta 45 s con los cuatro botones apagados y, al terminar, muestra Antes/Después. La API no
  // dice si la foto ya no tiene fondo: «✓ Sin fondo» se fija tras un 200 o un 409 ya_sin_fondo y se pierde al salir
  // de la ficha. Los errores salen por `alAviso` (aviso de arriba de la ficha); el tope, en la tarjeta. El «Antes»
  // se copia como data: antes de pedir el cambio (la CSP no deja blob: ni sirve ?v=).
  import { crearClienteFotos } from '../../lib/fotosApi'
  import {
    TEXTO_LINEA_GOOGLE,
    TEXTO_TOPE_FONDO,
    TEXTO_TOPE_FONDO_DETALLE,
    avisoDeErrorFoto,
    efectoError,
    estadoTarjetaFoto,
    type AvisoFoto,
  } from '../../lib/fotoProducto'
  import { ErrorApi } from '../../lib/api'
  import { api } from '../../stores/sesion.svelte'
  import ModalAntesDespues from './ModalAntesDespues.svelte'
  import ModalQuitarFoto from './ModalQuitarFoto.svelte'
  import ModalWebcam from './ModalWebcam.svelte'

  interface Props {
    /** null = alta: la foto elegida queda en memoria (`diferida`) y se sube justo después de crear el producto. */
    productoId: number | null
    fotoUrl: string | null
    esDueno: boolean
    /** La foto cambió (nueva ruta) o se quitó (null). */
    alCambiar: (fotoUrl: string | null) => void
    /** Aviso de arriba de la ficha (null lo cierra). */
    alAviso: (aviso: AvisoFoto | null) => void
    /** Alta (T-DIS-21): recibe la foto elegida (o null al quitarla) y su vista previa como `data:`. */
    alElegirDiferida?: (foto: Blob | null, vista: string | null) => void
  }
  let { productoId, fotoUrl, esDueno, alCambiar, alAviso, alElegirDiferida }: Props = $props()

  const fotos = crearClienteFotos(api)

  let esperando = $state(false)
  let ocupado = $state(false)
  let sinFondo = $state(false)
  let tope = $state(false)
  let urlRota = $state<string | null>(null)
  let webcamAbierta = $state(false)
  let quitarAbierto = $state(false)
  let antes = $state<string | null>(null)
  let despues = $state<string | null>(null)
  let entrada = $state<HTMLInputElement>()

  const diferida = $derived(productoId === null)
  const base = $derived(estadoTarjetaFoto({ fotoUrl, esDueno, esperando, sinFondo, tope }))
  // «Quitar fondo» necesita el producto ya creado: en el alta no se ofrece.
  const est = $derived(
    diferida ? { ...base, quitarFondo: { ...base.quitarFondo, visible: false }, lineaGoogle: false, avisoTope: false } : base,
  )
  const mostrarImagen = $derived(fotoUrl !== null && urlRota !== fotoUrl)

  function fallo(e: unknown): void {
    if (e instanceof ErrorApi) {
      const efecto = efectoError(e.codigo)
      if (efecto === 'sinFondo') sinFondo = true
      if (efecto === 'tope') tope = true
    }
    alAviso(avisoDeErrorFoto(e))
  }

  function leerComoDataURL(foto: Blob): Promise<string> {
    return new Promise((res, rej) => {
      const l = new FileReader()
      l.onload = () => res(String(l.result))
      l.onerror = () => rej(l.error)
      l.readAsDataURL(foto)
    })
  }

  async function subir(foto: Blob): Promise<void> {
    if (ocupado || esperando) return
    ocupado = true
    alAviso(null)
    try {
      if (productoId === null) {
        // La CSP no deja blob: en <img>: la vista previa va como data:.
        alElegirDiferida?.(foto, await leerComoDataURL(foto))
        return
      }
      const r = await fotos.subir(productoId, foto)
      sinFondo = false
      alCambiar(r.fotoUrl)
    } catch (e) {
      fallo(e)
    } finally {
      ocupado = false
    }
  }

  function alElegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const archivo = campo.files?.[0]
    campo.value = ''
    if (archivo) void subir(archivo)
  }

  function elegirArchivo(): void {
    entrada?.click()
  }

  function subirDesdeWebcam(foto: Blob): void {
    webcamAbierta = false
    void subir(foto)
  }

  function subirDesdePanelSinCamara(): void {
    webcamAbierta = false
    elegirArchivo()
  }

  async function quitarFondo(): Promise<void> {
    if (productoId === null || fotoUrl === null || ocupado || esperando || est.quitarFondo.deshabilitado) return
    ocupado = true
    alAviso(null)
    try {
      const copia = await fotos.copiarComoDataURL(fotoUrl)
      esperando = true
      const r = await fotos.quitarFondo(productoId)
      sinFondo = true
      alCambiar(r.fotoUrl)
      if (copia !== null) {
        antes = copia
        despues = r.fotoUrl
      }
    } catch (e) {
      fallo(e)
    } finally {
      esperando = false
      ocupado = false
    }
  }

  async function confirmarQuitar(): Promise<void> {
    quitarAbierto = false
    if (ocupado || esperando) return
    if (productoId === null) {
      alElegirDiferida?.(null, null)
      return
    }
    ocupado = true
    alAviso(null)
    try {
      await fotos.quitar(productoId)
      sinFondo = false
      alCambiar(null)
    } catch (e) {
      fallo(e)
    } finally {
      ocupado = false
    }
  }
</script>

<section class="flex w-[18.75em] shrink-0 flex-col gap-[0.75em] rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]" aria-labelledby="titulo-foto" data-testid="foto-producto">
  <h2 id="titulo-foto" class="etiqueta-campo !-mb-[0.4615em]">Foto</h2>
  {#if mostrarImagen}
    <img
      class="h-[9.375em] w-full rounded-[0.75em] {sinFondo ? 'border border-borde bg-superficie object-contain' : 'object-cover'}"
      src={fotoUrl}
      alt="Foto del producto"
      draggable="false"
      data-testid="foto-miniatura"
      onerror={() => (urlRota = fotoUrl)}
    />
  {:else}
    <div class="flex h-[9.375em] w-full flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] bg-fondo text-tinta-2" data-testid="foto-vacia">
      <svg aria-hidden="true" class="size-[1.5em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="9" cy="9" r="1.5" /><path d="m21 15-4.5-4.5L6 21" />
      </svg>
      <span>Sin foto</span>
    </div>
  {/if}

  {#if est.espera}
    <div class="flex items-center gap-[0.625em] rounded-[0.75em] border border-info-borde bg-info-fondo px-[0.75em] py-[0.625em] text-info-texto" role="status" data-testid="foto-esperando">
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-foco pb-[0.2em] font-black text-white">…</span>
      <div class="min-w-0 text-[0.875em]"><div class="text-[1.0714em] font-bold">Quitando el fondo…</div><div>Puede tardar 45 segundos.</div></div>
    </div>
  {/if}

  <div class="flex flex-col gap-[0.5em]">
  <button type="button" class="boton-fila w-full" disabled={est.subir.deshabilitado} data-testid="foto-subir" onclick={elegirArchivo}>Subir foto</button>
  <button type="button" class="boton-fila w-full" disabled={est.webcam.deshabilitado} data-testid="foto-webcam" onclick={() => (webcamAbierta = true)}>Sacar con la webcam</button>
  {#if est.quitarFondo.visible || est.quitar.visible}
    <div class="grid grid-cols-2 gap-[0.5em]">
      {#if est.quitarFondo.visible}
        <button type="button" class="boton-fila" disabled={est.quitarFondo.deshabilitado} data-testid="foto-quitar-fondo" onclick={() => void quitarFondo()}>{est.quitarFondo.texto}</button>
      {/if}
      {#if est.quitar.visible}
        <button
          type="button"
          class="boton-fila-peligro {est.quitarFondo.visible ? '' : 'col-span-2'}"
          disabled={est.quitar.deshabilitado}
          data-testid="foto-quitar"
          onclick={() => (quitarAbierto = true)}>Quitar foto</button
        >
      {/if}
    </div>
  {/if}
  </div>
  {#if est.lineaGoogle}
    <p class="m-0 text-[0.875em] text-tinta-2" data-testid="foto-aviso-google">{TEXTO_LINEA_GOOGLE}</p>
  {/if}
  {#if est.avisoTope}
    <div class="flex items-start gap-[0.625em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.75em] py-[0.625em] text-aviso-texto" role="status" data-testid="foto-tope">
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
      <p class="m-0 min-w-0 text-[0.875em]"><b>{TEXTO_TOPE_FONDO}</b> {TEXTO_TOPE_FONDO_DETALLE}</p>
    </div>
  {/if}

  <input bind:this={entrada} type="file" accept=".jpg,.png" class="hidden" tabindex="-1" data-testid="foto-archivo" onchange={alElegirArchivo} />
</section>

{#if webcamAbierta}
  <ModalWebcam onCapturar={subirDesdeWebcam} onSubirArchivo={subirDesdePanelSinCamara} onCerrar={() => (webcamAbierta = false)} />
{/if}
{#if quitarAbierto && fotoUrl !== null}
  <ModalQuitarFoto {fotoUrl} onConfirmar={() => void confirmarQuitar()} onCerrar={() => (quitarAbierto = false)} />
{/if}
{#if antes !== null && despues !== null}
  <ModalAntesDespues {antes} {despues} onCerrar={() => { antes = null; despues = null }} />
{/if}
