<script lang="ts">
  // «Descargar planilla» e «Imprimir» de los informes que la lámina dibuja y el backend todavía no atiende (ver
  // docs/tareas/BACKEND-PENDIENTE.md, «Fidelidad al lienzo»). Piden la ruta del contrato: con un 404 dicen «Todavía no
  // está disponible.»; cuando exista, bajan el CSV o imprimen.
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'

  interface Props {
    /** GET `${csv}?desde&hasta` (o sin consulta): la planilla. Sin valor, no hay botón. */
    csv?: string
    /** POST a esta ruta: imprimir. Sin valor, no hay botón. */
    imprimir?: string
    periodo: { desde: string; hasta: string }
    /** No hay nada para bajar ni imprimir. */
    apagado?: boolean
  }
  let { csv, imprimir, periodo, apagado = false }: Props = $props()

  const PENDIENTE = 'Todavía no está disponible.'
  let mensaje = $state('')
  let ocupado = $state(false)

  const consulta = (): string => `?${new URLSearchParams({ desde: periodo.desde, hasta: periodo.hasta })}`

  async function descargar(): Promise<void> {
    mensaje = ''
    ocupado = true
    try {
      const r = await fetch(`${csv}${consulta()}`, { credentials: 'same-origin' })
      if (!r.ok || !(r.headers.get('content-type') ?? '').includes('csv')) {
        mensaje = r.ok || r.status === 404 ? PENDIENTE : MENSAJE_GENERICO
        return
      }
      const enlace = document.createElement('a')
      enlace.href = URL.createObjectURL(await r.blob())
      enlace.download = /filename="?([^";]+)/.exec(r.headers.get('content-disposition') ?? '')?.[1] ?? 'informe.csv'
      enlace.click()
      URL.revokeObjectURL(enlace.href)
    } catch {
      mensaje = MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }

  async function mandarImprimir(): Promise<void> {
    mensaje = ''
    ocupado = true
    try {
      await api.pedir('POST', `${imprimir}${consulta()}`)
      mensaje = 'Informe impreso.'
    } catch (e) {
      mensaje = e instanceof ErrorApi ? (e.estado === 404 || e.estado === 405 ? PENDIENTE : e.message) : MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }
</script>

<div class="relative flex items-center gap-3">
  {#if csv}<Boton tamano="encabezado" disabled={ocupado || apagado} data-testid="informe-planilla" onclick={() => void descargar()}>Descargar planilla</Boton>{/if}
  {#if imprimir}<Boton tamano="encabezado" icono="impresora" disabled={ocupado || apagado} data-testid="informe-impresion" onclick={() => void mandarImprimir()}>Imprimir</Boton>{/if}
  {#if mensaje}<span role="status" class="absolute top-full right-0 z-10 mt-1 whitespace-nowrap rounded-control border border-borde-control bg-superficie px-3 py-1.5 text-control text-tinta-suave" data-testid="informe-pendiente">{mensaje}</span>{/if}
</div>
