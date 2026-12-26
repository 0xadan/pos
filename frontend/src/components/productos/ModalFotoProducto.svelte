<script lang="ts">
  // «Foto del producto» (RF-56, P-Foto): elegir de dónde sale la foto (archivo o cámara) o quitarla, verla antes de
  // guardar y pedir que se le quite el fondo con la IA. No llama a la API: «Guardar la foto» devuelve lo elegido.
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalWebcam from './ModalWebcam.svelte'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'

  export type EleccionFoto = { accion: 'subir'; foto: Blob; quitarFondo: boolean } | { accion: 'fondo' } | { accion: 'sugerida'; codigo: string } | { accion: 'quitar' }

  interface Props {
    fotoUrl: string | null
    /** La IA puede quitar el fondo (Dueño, producto guardado, sin tope y con fondo todavía). */
    puedeQuitarFondo: boolean
    /** Pide la foto sugerida del producto guardado (RF-12, ADR 0095); null = no se ofrece. */
    buscarSugerida?: (() => Promise<{ codigo: string; url: string }>) | null
    /** Abre con la foto sugerida ya elegida. */
    conSugerida?: boolean
    onGuardar: (e: EleccionFoto) => void
    onCerrar: () => void
  }
  let { fotoUrl, puedeQuitarFondo, buscarSugerida = null, conSugerida = false, onGuardar, onCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let elegida = $state<'subir' | 'camara' | 'sugerida' | 'quitar' | null>(conSugerida ? 'sugerida' : null)
  /** La sugerida se busca y se baja recién cuando se elige (RF-12). */
  let sugerida = $state<{ codigo: string; url: string } | null>(null)
  let avisoSugerida = $state<string | null>(null)
  let sugeridaVista = $state(false)
  let foto = $state<Blob | null>(null)
  let vista = $state<string | null>(null)
  let detalle = $state('')
  let quitarFondo = $state(false)
  let camara = $state(false)
  let entrada = $state<HTMLInputElement>()
  const sinInternet = typeof navigator !== 'undefined' && navigator.onLine === false

  function poner(b: Blob, nombre: string): void {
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
      sugerida = await buscarSugerida()
      avisoSugerida = null
    } catch (e) {
      avisoSugerida = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
    }
  }
  onMount(() => {
    if (conSugerida) void elegirSugerida()
  })
  const muestra = $derived(elegida === 'quitar' || elegida === 'sugerida' ? null : (vista ?? fotoUrl))
  const listo = $derived(
    elegida === 'quitar' ? fotoUrl !== null : elegida === 'sugerida' ? sugeridaVista : foto !== null || (quitarFondo && fotoUrl !== null),
  )

  function guardar(): void {
    if (elegida === 'quitar') onGuardar({ accion: 'quitar' })
    else if (elegida === 'sugerida') {
      if (sugerida !== null) onGuardar({ accion: 'sugerida', codigo: sugerida.codigo })
    }
    else if (foto !== null) onGuardar({ accion: 'subir', foto, quitarFondo: quitarFondo && !sinInternet })
    else if (quitarFondo) onGuardar({ accion: 'fondo' })
  }

  const OPCION = 'flex cursor-pointer flex-col gap-0.5 rounded-control border px-3 py-2 text-left disabled:cursor-default disabled:opacity-45'
  const clase = (si: boolean): string => `${OPCION} ${si ? 'border-azul bg-azul-claro shadow-[inset_0_0_0_1px_var(--color-azul)]' : 'border-borde-control bg-superficie enabled:hover:bg-azul-muy-claro'}`
</script>

<Ventana titulo="Foto del producto" {onCerrar} tamano="max-w-155" testid="modal-foto-producto">
  <div class="grid grid-cols-2 gap-4">
    <div class="flex min-w-0 flex-col gap-2">
      <button type="button" class={clase(elegida === 'subir')} aria-pressed={elegida === 'subir'} data-testid="foto-subir" data-foco-inicial onclick={() => entrada?.click()}>
        <b class="text-control">Subir un archivo</b><span class="text-detalle text-tinta-suave">JPG o PNG desde esta PC.</span>
      </button>
      <button type="button" class={clase(elegida === 'camara')} aria-pressed={elegida === 'camara'} data-testid="foto-webcam" onclick={() => (camara = true)}>
        <b class="text-control">Sacar con la cámara</b><span class="text-detalle text-tinta-suave">Usa la cámara web.</span>
      </button>
      {#if buscarSugerida !== null}
        <button type="button" class={clase(elegida === 'sugerida')} aria-pressed={elegida === 'sugerida'} data-testid="foto-opcion-sugerida" onclick={() => void elegirSugerida()}>
          <b class="text-control">Usar la foto sugerida</b><span class="text-detalle text-tinta-suave">De Open Food Facts, con su atribución.</span>
        </button>
      {/if}
      <button type="button" class={clase(elegida === 'quitar')} aria-pressed={elegida === 'quitar'} data-testid="foto-opcion-quitar" disabled={fotoUrl === null} onclick={() => (elegida = 'quitar')}>
        <b class="text-control">Quitar la foto</b><span class="text-detalle text-tinta-suave">El producto queda sin foto.</span>
      </button>
    </div>
    <div class="flex min-w-0 flex-col gap-2">
      <div class="flex h-52 flex-col items-center justify-center gap-2 overflow-hidden rounded-control border border-dashed border-borde-control bg-fondo text-detalle text-tinta-suave" data-testid="foto-previa">
        {#if elegida === 'sugerida'}
          {#if sugerida === null}
            <Icono nombre="imagen" tamano={30} /><span class="px-2 text-center" role="status">{avisoSugerida}</span>
          {:else}
            <img class="min-h-0 w-full flex-1 object-contain" src={sugerida.url} alt="Foto sugerida" draggable="false" data-testid="foto-sugerida-miniatura" onload={() => (sugeridaVista = true)} onerror={() => { sugerida = null; avisoSugerida = 'No pudimos cargar la foto sugerida.' }} />
          {/if}
        {:else if muestra !== null}
          <img class="min-h-0 w-full flex-1 object-contain" src={muestra} alt="Vista previa de la foto" draggable="false" />
          {#if vista !== null && elegida !== 'quitar'}<span class="pb-1">{detalle}</span>{/if}
        {:else}
          <Icono nombre="imagen" tamano={30} /><span>Sin foto</span>
        {/if}
      </div>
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
