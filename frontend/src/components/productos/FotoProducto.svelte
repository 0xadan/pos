<script lang="ts">
  // Columna «Foto» de la ficha del producto (RF-56; P-Productos y P-Producto-nuevo). Miniatura o «Sin foto»; sin foto,
  // «Subir» (archivo .jpg/.png) y «Cámara»; con foto, «Cambiar» (ventana «Foto del producto»), «Quitar fondo» (solo el
  // Dueño; manda la foto a Google) y «Quitar la foto» (con confirmación).
  // Quitar fondo espera hasta 45 s con los cuatro botones apagados y, al terminar, muestra Antes/Después, con «Volver a la anterior». La API no
  // dice si la foto ya no tiene fondo: «✓ Sin fondo» se fija tras un 200 o un 409 ya_sin_fondo y se pierde al salir
  // de la ficha. Los errores salen por `alAviso` (aviso de arriba de la ficha); el tope, en la tarjeta. El «Antes»
  // se copia como data: antes de pedir el cambio (la CSP no deja blob: ni sirve ?v=).
  // T-DIS-22 (RF-12, ADR 0080): en el alta, si una fuente de códigos trae foto, se ofrece como miniatura con «Usar esta
  // foto» (solo el Dueño); la miniatura es una ruta de este sistema (la baja el backend). Una foto que vino de una
  // fuente muestra de dónde salió y su licencia debajo.
  import { validarFotoProducto } from '../../lib/subidaVista'
  import { crearClienteFotos } from '../../lib/fotosApi'
  import {
    TEXTO_LINEA_GOOGLE,
    TEXTO_TOPE_FONDO,
    TEXTO_TOPE_FONDO_DETALLE,
    avisoDeErrorFoto,
    efectoError,
    estadoTarjetaFoto,
    ofrecerFotoSugerida,
    type AvisoFoto,
  } from '../../lib/fotoProducto'
  import { FUENTE_OFF, nombreFuente, textoAtribucion, type AtribucionFoto, type FotoSugerida } from '../../lib/ean'
  import { ErrorApi } from '../../lib/api'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import ModalAntesDespues from './ModalAntesDespues.svelte'
  import ModalFotoProducto, { type EleccionFoto } from './ModalFotoProducto.svelte'
  import ModalQuitarFoto from './ModalQuitarFoto.svelte'
  import ModalWebcam from './ModalWebcam.svelte'

  interface Props {
    /** null = alta: la foto elegida queda en memoria (`diferida`) y se sube justo después de crear el producto. */
    productoId: number | null
    fotoUrl: string | null
    esDueno: boolean
    /** La foto cambió (nueva ruta) o se quitó (null). `conservaAtribucion`: es la misma foto sin el fondo. */
    alCambiar: (fotoUrl: string | null, conservaAtribucion?: boolean, atribucionNueva?: AtribucionFoto | null) => void
    /** Aviso de arriba de la ficha (null lo cierra). */
    alAviso: (aviso: AvisoFoto | null) => void
    /** Alta (T-DIS-21): recibe la foto elegida (o null al quitarla) y su vista previa como `data:`. */
    alElegirDiferida?: (foto: Blob | null, vista: string | null) => void
    /** Alta (T-DIS-22): foto que sugiere una fuente de códigos para el código cargado; null si no hay. */
    sugerida?: FotoSugerida | null
    /** La sugerencia ya es la foto elegida (se baja al crear el producto). */
    sugeridaElegida?: boolean
    /** El Dueño tocó «Usar esta foto». */
    alUsarSugerida?: () => void
    /** De dónde salió la foto que se muestra (null = foto propia). */
    atribucion?: AtribucionFoto | null
    /** Nombre del producto, para el recuadro sin foto. */
    nombre?: string
  }
  let {
    productoId,
    fotoUrl,
    esDueno,
    alCambiar,
    alAviso,
    alElegirDiferida,
    sugerida = null,
    sugeridaElegida = false,
    alUsarSugerida,
    atribucion = null,
    nombre = '',
  }: Props = $props()

  /** Ventana «Foto del producto» abierta. */
  let cambiando = $state(false)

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
  /** Ruta de la foto con fondo, para «Volver a la anterior». */
  let urlAnterior: string | null = null
  let errorVolver = $state<string | null>(null)
  let entrada = $state<HTMLInputElement>()
  /** Miniatura sugerida que no cargó (la fuente no respondió): no se ofrece. */
  let sugeridaRota = $state<string | null>(null)

  const diferida = $derived(productoId === null)
  /** «Usar la foto sugerida» (ADR 0095): solo el Dueño, con el producto ya guardado. */
  const buscarSugerida = $derived(esDueno && productoId !== null ? () => fotos.buscarSugerida(productoId) : null)
  /** La ventana abre con «Usar la foto sugerida» ya elegida. */
  let conSugerida = $state(false)
  const base = $derived(estadoTarjetaFoto({ fotoUrl, esDueno, esperando, sinFondo, tope }))
  // «Quitar fondo» necesita el producto ya creado: en el alta no se ofrece.
  const est = $derived(
    diferida ? { ...base, quitarFondo: { ...base.quitarFondo, visible: false }, lineaGoogle: false, avisoTope: false } : base,
  )
  const mostrarImagen = $derived(fotoUrl !== null && urlRota !== fotoUrl)
  const ofrecerSugerida = $derived(
    diferida &&
      ofrecerFotoSugerida({
        haySugerida: sugerida !== null,
        esDueno,
        elegida: sugeridaElegida,
        rota: sugerida !== null && sugeridaRota === sugerida.url,
        esperando: esperando || ocupado,
      }),
  )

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
    const falla = validarFotoProducto(foto)
    if (falla !== null) return alAviso({ tono: 'error', texto: falla })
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
      const previa = fotoUrl
      const copia = await fotos.copiarComoDataURL(previa)
      esperando = true
      const r = await fotos.quitarFondo(productoId)
      sinFondo = true
      alCambiar(r.fotoUrl, true)
      if (copia !== null) {
        urlAnterior = previa
        errorVolver = null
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

  function cerrarAntesDespues(): void {
    antes = null
    despues = null
  }

  async function volverALaAnterior(): Promise<void> {
    if (productoId === null || despues === null || urlAnterior === null || ocupado) return
    ocupado = true
    errorVolver = null
    try {
      const r = await fotos.volver(productoId, despues, urlAnterior)
      sinFondo = false
      alCambiar(r.fotoUrl, true)
      cerrarAntesDespues()
    } catch (e) {
      errorVolver = avisoDeErrorFoto(e)?.texto ?? null
    } finally {
      ocupado = false
    }
  }

  async function alGuardarEnVentana(e: EleccionFoto): Promise<void> {
    cambiando = false
    if (e.accion === 'quitar') return confirmarQuitar()
    if (e.accion === 'fondo') return quitarFondo()
    if (e.accion === 'sugerida') return usarSugeridaGuardada(e.codigo, e.fuente)
    await subir(e.foto)
    if (e.quitarFondo) await quitarFondo()
  }

  async function usarSugeridaGuardada(codigo: string, fuente: string): Promise<void> {
    if (productoId === null || ocupado || esperando) return
    ocupado = true
    alAviso(null)
    try {
      const r = await fotos.usarSugerida(productoId, codigo, fuente)
      sinFondo = false
      alCambiar(r.fotoUrl, false, r.atribucion)
    } catch (e) {
      fallo(e)
    } finally {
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

<div class="flex min-w-0 flex-col gap-2.5 text-texto" data-testid="foto-producto">
  {#if mostrarImagen}
    <div class="flex h-52 items-center justify-center overflow-hidden rounded-control border border-borde-control bg-fondo">
      <img class="size-full object-contain" src={fotoUrl} alt="Foto del producto" draggable="false" data-testid="foto-miniatura" onerror={() => (urlRota = fotoUrl)} />
    </div>
  {:else if ofrecerSugerida && sugerida !== null}
    <div class="flex flex-col gap-2.5" data-testid="foto-sugerida">
      <div class="flex h-52 flex-col items-center justify-center gap-1 overflow-hidden rounded-control border border-azul bg-fondo p-1">
        <img class="min-h-0 w-full flex-1 object-contain" src={sugerida.url} alt="Foto sugerida" draggable="false" data-testid="foto-sugerida-miniatura" onerror={() => (sugeridaRota = sugerida?.url ?? null)} />
        <span class="text-detalle text-tinta-suave" data-testid="foto-sugerida-fuente">Foto sugerida · {nombreFuente(sugerida.fuente)}</span>
      </div>
    </div>
  {:else}
    <div class="flex h-52 flex-col items-center justify-center gap-2 rounded-control border border-dashed border-borde-control bg-fondo px-2 text-center text-detalle text-tinta-suave" data-testid="foto-vacia">
      <Icono nombre="imagen" tamano={30} />
      <span>Sin foto{nombre === '' ? '' : ` · ${nombre}`}</span>
    </div>
  {/if}

  {#if atribucion !== null && mostrarImagen}
    <p class="m-0 text-detalle text-tinta-suave" data-testid="foto-atribucion">
      Foto:
      {#if atribucion.enlace !== ''}
        <a class="font-semibold text-azul underline" href={atribucion.enlace} target="_blank" rel="noopener noreferrer">{nombreFuente(atribucion.fuente)}</a>{atribucion.licencia === '' ? '' : ` · ${atribucion.licencia}`}
      {:else}
        {textoAtribucion(atribucion)}
      {/if}
    </p>
  {/if}

  {#if est.espera}
    <Aviso tipo="info" titulo="Quitando el fondo…" texto="Puede tardar 45 segundos." testid="foto-esperando" />
  {/if}

  <!-- Aire justo: a 1920 los tres de «sin foto» entran en un renglón de la columna. -->
  <div class="flex flex-wrap gap-1.5">
    {#if ofrecerSugerida}
      <Boton data-testid="foto-usar-sugerida" onclick={() => alUsarSugerida?.()}>Usar esta foto</Boton>
    {/if}
    {#if fotoUrl === null}
      <Boton class="px-2!" data-testid="foto-subir" disabled={est.subir.deshabilitado} onclick={elegirArchivo}>Subir</Boton>
      <Boton class="px-2!" data-testid="foto-webcam" disabled={est.webcam.deshabilitado} onclick={() => (webcamAbierta = true)}>Cámara</Boton>
      {#if buscarSugerida !== null}
        <Boton class="px-2!" data-testid="foto-pedir-sugerida" disabled={est.subir.deshabilitado} onclick={() => { conSugerida = true; cambiando = true }}>Buscar en internet</Boton>
      {/if}
    {:else}
      <Boton data-testid="foto-cambiar" disabled={est.subir.deshabilitado} onclick={() => { conSugerida = false; cambiando = true }}>Cambiar</Boton>
      {#if est.quitarFondo.visible}
        <Boton data-testid="foto-quitar-fondo" disabled={est.quitarFondo.deshabilitado} title={est.lineaGoogle ? TEXTO_LINEA_GOOGLE : undefined} onclick={() => void quitarFondo()}>{est.quitarFondo.texto}</Boton>
      {/if}
      {#if est.quitar.visible}
        <Boton data-testid="foto-quitar" disabled={est.quitar.deshabilitado} onclick={() => (quitarAbierto = true)}>Quitar la foto</Boton>
      {/if}
    {/if}
  </div>
  {#if (ofrecerSugerida || sugeridaElegida) && sugerida?.fuente === FUENTE_OFF}
    <p class="m-0 text-detalle text-tinta-suave">La foto sugerida se guarda con el nombre de quien la subió a Open Food Facts.</p>
  {/if}
  {#if est.avisoTope}
    <Aviso tipo="atencion" titulo={TEXTO_TOPE_FONDO} texto={TEXTO_TOPE_FONDO_DETALLE} testid="foto-tope" />
  {/if}

  <input bind:this={entrada} type="file" accept=".jpg,.png" class="hidden" tabindex="-1" data-testid="foto-archivo" onchange={alElegirArchivo} />
</div>

{#if cambiando}
  <ModalFotoProducto {fotoUrl} {buscarSugerida} {conSugerida} puedeQuitarFondo={est.quitarFondo.visible && !est.quitarFondo.deshabilitado} onGuardar={(e) => void alGuardarEnVentana(e)} onCerrar={() => (cambiando = false)} />
{/if}
{#if webcamAbierta}
  <ModalWebcam onCapturar={subirDesdeWebcam} onSubirArchivo={subirDesdePanelSinCamara} onCerrar={() => (webcamAbierta = false)} />
{/if}
{#if quitarAbierto && fotoUrl !== null}
  <ModalQuitarFoto {fotoUrl} onConfirmar={() => void confirmarQuitar()} onCerrar={() => (quitarAbierto = false)} />
{/if}
{#if antes !== null && despues !== null}
  <ModalAntesDespues {antes} {despues} volviendo={ocupado} error={errorVolver} onVolver={() => void volverALaAnterior()} onCerrar={cerrarAntesDespues} />
{/if}
