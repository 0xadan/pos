<script lang="ts">
  // «Descargar paquete del mes» (RF-89, CP-69; dibujos ConciliacionDescargando y ConciliacionDescargado): baja el ZIP
  // con fetch, lo guarda con `<a download>` y pasa a «Descargando…» y a «✓ Descargado». Si falla, avisa la pantalla.
  import { onDestroy } from 'svelte'
  import { descargarPaquete, urlPaquete } from '../../lib/conciliacionApi'
  import { crearMarcaDescarga } from '../../lib/informeControl'

  interface Props {
    mes: string
    cuit: string | null
    /** Sin mes válido o sin datos, apagado. */
    deshabilitado?: boolean
    alFallar: () => void
    alEmpezar?: () => void
  }
  let { mes, cuit, deshabilitado = false, alFallar, alEmpezar }: Props = $props()

  let descargando = $state(false)
  let descargado = $state(false)
  const marca = crearMarcaDescarga((d) => (descargado = d))
  onDestroy(() => marca.limpiar())

  async function bajar(): Promise<void> {
    if (descargando) return
    descargando = true
    marca.limpiar()
    alEmpezar?.()
    try {
      const { blob, nombre } = await descargarPaquete((u, i) => fetch(u, i), urlPaquete(mes, cuit ?? undefined))
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = nombre
      document.body.appendChild(a)
      a.click()
      a.remove()
      URL.revokeObjectURL(url)
      marca.marcar()
    } catch {
      alFallar()
    } finally {
      descargando = false
    }
  }
</script>

<button
  type="button"
  class="boton-gestion-primario {descargado ? '!border !border-exito-borde !bg-exito-fondo !text-exito-texto' : ''} disabled:!bg-superficie-2 disabled:!text-tinta-3"
  disabled={deshabilitado || descargando}
  aria-live="polite"
  data-testid="boton-paquete"
  onclick={() => void bajar()}>{descargando ? 'Descargando…' : descargado ? '✓ Descargado' : 'Descargar paquete del mes'}</button
>
