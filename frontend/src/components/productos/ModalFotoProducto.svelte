<script lang="ts">
  // «Foto del producto» (RF-56, P-Foto): elegir de dónde sale la foto (archivo o cámara) o quitarla, verla antes de
  // guardar y pedir que se le quite el fondo con la IA. Una imagen copiada se pega con Ctrl+V (ADR 0135). No llama a la API: «Guardar la foto» devuelve lo elegido.
  import { validarFotoProducto } from '../../lib/subidaVista'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalWebcam from './ModalWebcam.svelte'
  import { onMount } from 'svelte'
  import { nombreFuente } from '../../lib/ean'
  import { moverEnFila } from '../../teclado/flechas'
  import type { OpcionFoto } from '../../lib/fotosApi'
  import { mensajeError } from '../../lib/api'

  export type EleccionFoto = { accion: 'subir'; foto: Blob; quitarFondo: boolean } | { accion: 'fondo' } | { accion: 'sugerida'; codigo: string; fuente: string } | { accion: 'quitar' }

  interface Props {
    fotoUrl: string | null
    /** La IA puede quitar el fondo (Dueño, producto guardado, sin tope y con fondo todavía). */
    puedeQuitarFondo: boolean
    /** Pide la foto sugerida del producto guardado (RF-12, ADR 0095); null = no se ofrece. */
    buscarSugerida?: (() => Promise<OpcionFoto[]>) | null
    /** Abre con la foto sugerida ya elegida. */
    conSugerida?: boolean
    onGuardar: (e: EleccionFoto) => void
    onCerrar: () => void
  }
  let { fotoUrl, puedeQuitarFondo, buscarSugerida = null, conSugerida = false, onGuardar, onCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let elegida = $state<'subir' | 'camara' | 'sugerida' | 'quitar' | null>(conSugerida ? 'sugerida' : null)
  /** La sugerida se busca y se baja recién cuando se elige (RF-12). */
  let opciones = $state<OpcionFoto[]>([])
  let sugerida = $state<OpcionFoto | null>(null)
  let avisoSugerida = $state<string | null>(null)
  let sugeridaVista = $state(false)
  let foto = $state<Blob | null>(null)
  let vista = $state<string | null>(null)
  let detalle = $state('')
  let quitarFondo = $state(false)
  let camara = $state(false)
  let entrada = $state<HTMLInputElement>()
  const sinInternet = typeof navigator !== 'undefined' && navigator.onLine === false

  let errorArchivo = $state<string | null>(null)
  function poner(b: Blob, nombre: string): void {
    errorArchivo = validarFotoProducto(b)
    if (errorArchivo !== null) {
      foto = vista = null
      return
    }
    foto = b
    detalle = `${nombre} · ${(b.size / 1_048_576).toFixed(1).replace('.', ',')} MB`
    const l = new FileReader()
    l.onload = () => (vista = String(l.result))
    l.readAsDataURL(b)
  }

  function alElegirArchivo(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    const archivo = campo.files?.[0]
    campo.value = ''
    if (!archivo) return
    elegida = 'subir'
    poner(archivo, archivo.name)
  }

  async function elegirSugerida(): Promise<void> {
    elegida = 'sugerida'
    if (buscarSugerida === null || sugerida !== null) return
    avisoSugerida = 'Buscando la foto…'
    try {
      opciones = await buscarSugerida()
      sugerida = opciones[0]
      avisoSugerida = null
    } catch (e) {
      avisoSugerida = mensajeError(e)
    }
  }
  onMount(() => {
    if (conSugerida) void elegirSugerida()
  })
  /** Ctrl+V con una imagen copiada (de una página o una captura). */
  function alPegar(ev: ClipboardEvent): void {
    const imagen = Array.from(ev.clipboardData?.files ?? []).find((f) => f.type === 'image/png' || f.type === 'image/jpeg')
    if (imagen === undefined || camara) return
    ev.preventDefault()
    elegida = 'subir'
    poner(imagen, 'imagen pegada')
  }
  const muestra = $derived(elegida === 'quitar' || elegida === 'sugerida' ? null : (vista ?? fotoUrl))
  const listo = $derived(
    elegida === 'quitar' ? fotoUrl !== null : elegida === 'sugerida' ? sugeridaVista : foto !== null || (quitarFondo && fotoUrl !== null),
  )

  function guardar(): void {
    if (elegida === 'quitar') onGuardar({ accion: 'quitar' })
    else if (elegida === 'sugerida') {
      if (sugerida !== null) onGuardar({ accion: 'sugerida', codigo: sugerida.codigo, fuente: sugerida.fuente })
    }
    else if (foto !== null) onGuardar({ accion: 'subir', foto, quitarFondo: quitarFondo && !sinInternet })
    else if (quitarFondo) onGuardar({ accion: 'fondo' })
  }

  const OPCION = 'flex cursor-pointer flex-col gap-0.5 rounded-control border px-3 py-2 text-left disabled:cursor-default disabled:opacity-45'
  const clase = (si: boolean): string => `${OPCION} ${si ? 'border-azul bg-azul-claro shadow-[inset_0_0_0_1px_var(--color-azul)]' : 'border-borde-control bg-superficie enabled:hover:bg-azul-muy-claro'}`
</script>

<svelte:window onpaste={alPegar} />

<Ventana titulo="Foto del producto" {onCerrar} tamano="max-w-155" testid="modal-foto-producto">
  <div class="grid grid-cols-2 gap-4">
    <div class="flex min-w-0 flex-col gap-2">
      <button type="button" class={clase(elegida === 'subir')} aria-pressed={elegida === 'subir'} data-testid="foto-subir" data-foco-inicial onclick={() => entrada?.click()}>
        <b class="text-control">Subir un archivo</b><span class="text-detalle text-tinta-suave">JPG o PNG. También podés pegar una imagen copiada con Ctrl+V.</span>
      </button>
      <button type="button" class={clase(elegida === 'camara')} aria-pressed={elegida === 'camara'} data-testid="foto-webcam" onclick={() => (camara = true)}>
        <b class="text-control">Sacar con la cámara</b><span class="text-detalle text-tinta-suave">Usa la cámara web.</span>
      </button>
      {#if buscarSugerida !== null}
        <button type="button" class={clase(elegida === 'sugerida')} aria-pressed={elegida === 'sugerida'} data-testid="foto-opcion-sugerida" onclick={() => void elegirSugerida()}>
          <b class="text-control">Buscar en internet</b><span class="text-detalle text-tinta-suave">Por el código de barras.</span>
        </button>
      {/if}
      <button type="button" class={clase(elegida === 'quitar')} aria-pressed={elegida === 'quitar'} data-testid="foto-opcion-quitar" disabled={fotoUrl === null} onclick={() => (elegida = 'quitar')}>
        <b class="text-control">Quitar la foto</b><span class="text-detalle text-tinta-suave">El producto queda sin foto.</span>
      </button>
    </div>
    <div class="flex min-w-0 flex-col gap-2">
      <div class="flex h-52 flex-col items-center justify-center gap-2 overflow-hidden rounded-control border border-linea bg-fondo text-detalle text-tinta-suave" data-testid="foto-previa">
        {#if elegida === 'sugerida'}
          {#if sugerida === null}
            <Icono nombre="imagen" tamano={30} /><span class="px-2 text-center" role="status">{avisoSugerida}</span>
          {:else}
            <img class="min-h-0 w-full flex-1 object-contain" src={sugerida.url} alt="Foto sugerida" draggable="false" data-testid="foto-sugerida-miniatura" onload={() => (sugeridaVista = true)} onerror={() => { opciones = opciones.filter((o) => o.url !== sugerida?.url); sugerida = opciones[0] ?? null; if (sugerida === null) avisoSugerida = 'No pudimos cargar la foto.' }} />
          {/if}
        {:else if muestra !== null}
          <img class="min-h-0 w-full flex-1 object-contain" src={muestra} alt="Vista previa de la foto" draggable="false" />
          {#if vista !== null && elegida !== 'quitar'}<span class="pb-1">{detalle}</span>{/if}
        {:else}
          <Icono nombre="imagen" tamano={30} /><span>Sin foto</span>
        {/if}
      </div>
      {#if elegida === 'sugerida' && opciones.length > 0}
        <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
        <div class="flex flex-wrap gap-1.5" role="group" aria-label="Fotos encontradas" onkeydown={moverEnFila}>
          {#each opciones as o (o.url)}
            <Boton tamano="renglon" aria-pressed={sugerida?.url === o.url} class={sugerida?.url === o.url ? 'border-azul bg-azul-claro' : ''} onclick={() => { if (sugerida?.url !== o.url) { sugeridaVista = false; sugerida = o } }}>{nombreFuente(o.fuente)}</Boton>
          {/each}
        </div>
      {/if}
      {#if errorArchivo !== null && elegida !== 'quitar' && elegida !== 'sugerida'}
        <Aviso tipo="error" rol="alert" titulo={errorArchivo} testid="foto-error-archivo" />
      {/if}
      {#if puedeQuitarFondo && elegida !== 'quitar' && elegida !== 'sugerida'}
        <Casilla bind:checked={quitarFondo} disabled={sinInternet} data-testid="foto-quitar-fondo-casilla">Quitar el fondo con IA <span class="text-detalle text-tinta-suave">· manda la foto a Gemini</span></Casilla>
        {#if sinInternet}<Aviso tipo="sin-internet" titulo="Sin internet no se puede quitar el fondo." texto="La foto se guarda igual." />{/if}
      {/if}
    </div>
  </div>
  <input bind:this={entrada} type="file" accept=".jpg,.png" class="hidden" tabindex="-1" data-testid="foto-archivo-ventana" onchange={alElegirArchivo} />
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" disabled={!listo} data-testid="foto-guardar" onclick={guardar}>Guardar la foto</Boton>
  {/snippet}
</Ventana>

{#if camara}
  <ModalWebcam
    onCapturar={(b) => {
      camara = false
      elegida = 'camara'
      poner(b, 'foto de la cámara')
    }}
    onSubirArchivo={() => {
      camara = false
      entrada?.click()
    }}
    onCerrar={() => (camara = false)}
  />
{/if}
