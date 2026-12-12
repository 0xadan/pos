<script lang="ts">
  // Botón «Exportar a la balanza» (10.4, ADR 0028): visible, con mouse/táctil,
  // sin atajo. Un pedido por vez. T-PC4-01, tanda 3.
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { TEXTO_BOTON_EXPORTAR_PLU, mensajeExportacionPLU } from '../../lib/balanza'
  import type { ClienteProductos } from '../../lib/productosApi'

  let { productosApi }: { productosApi: ClienteProductos } = $props()

  let enVuelo = $state(false)
  let principal = $state('')
  let aviso = $state<string | null>(null)
  let error = $state('')

  async function exportar(): Promise<void> {
    if (enVuelo) return
    enVuelo = true
    principal = ''
    aviso = null
    error = ''
    try {
      const m = mensajeExportacionPLU(await productosApi.exportarPLU())
      principal = m.principal
      aviso = m.aviso
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enVuelo = false
    }
  }
</script>

<div class="mt-4 flex flex-wrap items-center gap-3">
  <button
    type="button"
    data-testid="exportar-plu"
    class="rounded-lg border border-slate-300 bg-white px-4 py-2 text-base font-semibold text-slate-800 hover:bg-slate-50 disabled:opacity-60"
    disabled={enVuelo}
    onclick={() => void exportar()}
  >
    {TEXTO_BOTON_EXPORTAR_PLU}
  </button>
  <div data-testid="exportar-plu-resultado" aria-live="polite" class="text-base">
    {#if principal}<p class="font-medium text-green-700">{principal}</p>{/if}
    {#if aviso}<p class="font-medium text-amber-700">{aviso}</p>{/if}
  </div>
  {#if error}
    <p class="rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">{error}</p>
  {/if}
</div>
