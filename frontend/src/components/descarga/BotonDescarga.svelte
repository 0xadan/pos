<script lang="ts">
  // Botón de descarga de un archivo del backend (paquete del contador, planillas CSV): baja con `fetch` (lib/descarga.ts),
  // guarda con un enlace temporal y recién ahí dice «✓ Descargado» un momento. Si falla, lo dice en el mismo botón
  // («No se pudo descargar · Reintentar») y avisa a quien lo usa. Un `<a download>` suelto no sabe si funcionó.
  import { onDestroy } from 'svelte'
  import { descargarArchivo, guardarArchivo } from '../../lib/descarga'
  import { crearMarcaDescarga } from '../../lib/informeControl'

  interface Props {
    /** Sin URL (sin datos, con error o cargando) el botón queda apagado. */
    url: string | null
    rotulo: string
    /** Nombre si el backend no manda Content-Disposition. */
    nombrePorDefecto: string
    clase: string
    claseHecho?: string
    claseApagado?: string
    testid: string
    deshabilitado?: boolean
    /** Dice «No se pudo descargar» en el mismo botón; apagado si la pantalla ya muestra su propio aviso. */
    avisarFallo?: boolean
    boton?: HTMLButtonElement
    alEmpezar?: () => void
    alFallar?: () => void
  }
  let {
    url,
    rotulo,
    nombrePorDefecto,
    clase,
    claseHecho = 'border-exito-borde bg-exito-fondo font-bold text-exito-texto hover:bg-exito-fondo',
    claseApagado = '',
    testid,
    deshabilitado = false,
    avisarFallo = true,
    boton = $bindable(),
    alEmpezar,
    alFallar,
  }: Props = $props()

  let descargando = $state(false)
  let descargado = $state(false)
  let fallo = $state(false)
  const marca = crearMarcaDescarga((d) => (descargado = d))
  onDestroy(() => marca.limpiar())

  // Otra URL (otro período, otro CUIT): la marca de la descarga anterior ya no vale.
  let urlPrevia: string | null = null
  $effect(() => {
    if (url !== urlPrevia) {
      urlPrevia = url
      marca.limpiar()
      fallo = false
    }
  })

  async function bajar(): Promise<void> {
    if (url === null || descargando) return
    descargando = true
    fallo = false
    marca.limpiar()
    alEmpezar?.()
    try {
      const { blob, nombre } = await descargarArchivo((u, i) => fetch(u, i), url, nombrePorDefecto)
      guardarArchivo(blob, nombre)
      marca.marcar()
    } catch {
      fallo = true
      alFallar?.()
    } finally {
      descargando = false
    }
  }

  const texto = $derived(
    descargando ? 'Descargando…' : descargado ? '✓ Descargado' : fallo && avisarFallo ? 'No se pudo descargar · Reintentar' : rotulo,
  )
  const apagado = $derived(url === null || deshabilitado)
</script>

<button
  bind:this={boton}
  type="button"
  class="{clase} {apagado ? claseApagado : ''} {descargado ? claseHecho : ''} {fallo && avisarFallo && !descargando ? 'border-error-borde bg-error-fondo font-bold text-error-texto hover:bg-error-fondo' : ''}"
  disabled={apagado || descargando}
  aria-live="polite"
  data-testid={testid}
  onclick={() => void bajar()}>{texto}</button
>
