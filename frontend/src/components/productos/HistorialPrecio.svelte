<script lang="ts">
  // Historial de precios y costo de un producto (RF-13, RF-40): antes,
  // después y origen (manual, aumento masivo, importación…). Plan T-PC1-20,
  // tanda C.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Cambia después de guardar para releer. */
    version?: number
  }
  let { productoId, productosApi, version = 0 }: Props = $props()

  let cambios = $state<CambioPrecio[]>([])
  let error = $state<string | null>(null)

  const formatoFecha = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  })

  const ORIGENES: Record<string, string> = {
    MANUAL: 'A mano',
    AUMENTO_MASIVO: 'Aumento',
    IMPORTACION: 'Importación',
    COMPRA: 'Compra',
    BOLETA_IA: 'Boleta',
  }

  const CAMPOS: Record<CambioPrecio['campo'], string> = { PRECIO: 'Precio', PRECIO_KG: 'Precio por kg', COSTO: 'Costo' }

  function fecha(iso: string): string {
    const f = new Date(iso)
    return Number.isNaN(f.getTime()) ? iso : formatoFecha.format(f)
  }

  function importe(c: number | null): string {
    return c === null ? '—' : formatearPantalla(c)
  }

  $effect(() => {
    void version
    const pid = productoId
    let vigente = true
    productosApi
      .historial(pid)
      .then((hs) => {
        if (!vigente) return
        cambios = hs
        error = null
      })
      .catch((e: unknown) => {
        if (!vigente) return
        error = e instanceof ErrorApi ? (e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message) : MENSAJE_GENERICO
      })
    return () => {
      vigente = false
    }
  })
</script>

<div class="rounded-xl border border-slate-300 bg-white p-5 shadow">
  <h3 class="text-lg font-bold text-slate-900">Historial de precios</h3>
  {#if error}
    <p class="mt-2 rounded-lg bg-red-50 px-3 py-2 text-sm font-medium text-red-700" role="alert">{error}</p>
  {/if}
  <div class="mt-3 max-h-80 overflow-y-auto">
    <table class="w-full text-left text-sm">
      <thead class="text-slate-600">
        <tr>
          <th class="py-1 pr-2">Fecha</th>
          <th class="py-1 pr-2">Qué</th>
          <th class="py-1 pr-2 text-right">Antes</th>
          <th class="py-1 pr-2 text-right">Después</th>
          <th class="py-1">Origen</th>
        </tr>
      </thead>
      <tbody>
        {#each cambios as c (c.id)}
          <tr class="border-t border-slate-200">
            <td class="py-1 pr-2">{fecha(c.fechaHora)}</td>
            <td class="py-1 pr-2">{CAMPOS[c.campo]}</td>
            <td class="py-1 pr-2 text-right tabular-nums">{importe(c.valorAnteriorCentavos)}</td>
            <td class="py-1 pr-2 text-right font-semibold tabular-nums">{importe(c.valorNuevoCentavos)}</td>
            <td class="py-1">{ORIGENES[c.origen] ?? c.origen}</td>
          </tr>
        {:else}
          <tr><td class="py-2 text-slate-500" colspan="5">Sin cambios todavía.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</div>
