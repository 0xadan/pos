<script lang="ts">
  // Historial de precios de un producto (RF-13, RF-40). T-DIS-23 (boceto 01): un renglón por cambio de precio,
  // «12/12/26  $4.200 → $4.500», el más nuevo arriba; los cambios de costo no se listan. El origen (manual, aumento
  // masivo, importación…) queda como texto para lectores de pantalla.
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CambioPrecio, ClienteProductos } from '../../lib/productosApi'
  import { fechaCortaHistorial } from '../../lib/productosVista'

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

  /** Solo los cambios de precio (el costo no se muestra), del más nuevo al más viejo. */
  const filas = $derived(
    cambios
      .filter((c) => c.campo !== 'COSTO')
      .toSorted((a, b) => (a.fechaHora < b.fechaHora ? 1 : a.fechaHora > b.fechaHora ? -1 : b.id - a.id)),
  )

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

<section class="flex w-[18.75em] shrink-0 flex-col self-stretch rounded-[1em] border border-borde bg-superficie px-[1.125em] py-[0.875em] leading-[normal]" aria-labelledby="titulo-historial" data-testid="historial-precio">
  <h2 id="titulo-historial" class="etiqueta-campo">Historial de precios</h2>
  {#if error}
    <p class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}
  <ul class="m-0 min-h-0 flex-1 list-none overflow-y-auto p-0" aria-labelledby="titulo-historial">
    {#each filas as c (c.id)}
      <li class="num flex h-[2.9333em] shrink-0 items-center gap-[0.5em] border-t border-superficie-2 text-[0.9375em]" data-testid="historial-fila">
        <span class="flex-1 text-tinta-2">{fechaCortaHistorial(c.fechaHora)}</span>
        {#if c.valorAnteriorCentavos !== null}<span class="whitespace-nowrap text-tinta-2">{importe(c.valorAnteriorCentavos)} →</span>{/if}
        <b class="whitespace-nowrap">{importe(c.valorNuevoCentavos)}</b>
        <span class="sr-only">{ORIGENES[c.origen] ?? c.origen}</span>
      </li>
    {:else}
      <li class="nota-gestion border-t border-superficie-2 py-[0.625em]">Sin cambios todavía.</li>
    {/each}
  </ul>
</section>
