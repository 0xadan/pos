<script lang="ts">
  // Historial de precios y costo de un producto (RF-13, RF-40): antes, después y origen (manual, aumento
  // masivo, importación…). Como el lienzo ProductoFicha (T-DIS-06 carril A; relevamiento 2.5, LEEME-1 §5):
  // columna de 300 px, fecha «14/12 17:06» y «Qué · Origen» debajo; precio nuevo en negrita y «antes $…».
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'
  import { fechaHistorial } from '../../lib/productosVista'

  interface Props {
    productoId: number
    productosApi: ClienteProductos
    /** Cambia después de guardar para releer. */
    version?: number
  }
  let { productoId, productosApi, version = 0 }: Props = $props()

  let cambios = $state<CambioPrecio[]>([])
  let error = $state<string | null>(null)

  const ORIGENES: Record<string, string> = {
    MANUAL: 'A mano',
    AUMENTO_MASIVO: 'Aumento',
    IMPORTACION: 'Importación',
    COMPRA: 'Compra',
    BOLETA_IA: 'Boleta',
  }

  const CAMPOS: Record<CambioPrecio['campo'], string> = { PRECIO: 'Precio', PRECIO_KG: 'Precio por kg', COSTO: 'Costo' }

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

<section class="flex w-[18.75em] shrink-0 flex-col self-stretch rounded-[0.75em] border border-borde bg-superficie p-[1.25em] leading-[normal]" aria-labelledby="titulo-historial" data-testid="historial-precio">
  <h2 id="titulo-historial" class="etiqueta-campo">Historial de precios</h2>
  {#if error}
    <p class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
  <ul class="m-0 min-h-0 flex-1 list-none overflow-y-auto p-0" aria-labelledby="titulo-historial">
    {#each cambios as c (c.id)}
      <li class="flex items-start justify-between gap-[0.75em] border-b border-superficie-2 py-[0.625em] text-[0.9375em]" data-testid="historial-fila">
        <div class="min-w-0">
          <div class="num text-tinta-2">{fechaHistorial(c.fechaHora)}</div>
          <div class="text-[0.8667em] text-tinta-2">{CAMPOS[c.campo]} · {ORIGENES[c.origen] ?? c.origen}</div>
        </div>
        <div class="shrink-0 text-right">
          <div class="num font-bold">{importe(c.valorNuevoCentavos)}</div>
          {#if c.valorAnteriorCentavos !== null}<div class="num text-[0.8667em] text-tinta-2">antes {importe(c.valorAnteriorCentavos)}</div>{/if}
        </div>
      </li>
    {:else}
      <li class="nota-gestion py-[0.625em]">Sin cambios todavía.</li>
    {/each}
  </ul>
</section>
