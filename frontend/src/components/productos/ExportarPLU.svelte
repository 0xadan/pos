<script lang="ts">
  // «Exportar a la balanza» (10.4, ADR 0028) en el menú «Más» de Productos (T-DIS-06 carril A; relevamiento c.3;
  // bocetos ProductosExportarPLU y ProductosExportarPLUAlDia): el resultado va como aviso de una línea bajo la
  // cabecera (✓ verde «Listo: …», ! ámbar «N pesables sin precio por kilo…»; error en rojo), con ✕ para cerrarlo.
  // Un pedido por vez: mientras está en vuelo, `enVuelo` deshabilita el ítem del menú. T-PC4-01, tanda 3.
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { MENSAJE_PLU_AL_DIA, mensajeExportacionPLU } from '../../lib/balanza'
  import type { ClienteProductos } from '../../lib/productosApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  let { productosApi, enVuelo = $bindable(false) }: { productosApi: ClienteProductos; enVuelo?: boolean } = $props()

  let principal = $state('')
  let aviso = $state<string | null>(null)
  let error = $state('')

  export async function exportar(): Promise<void> {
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

<div class="contents" data-testid="exportar-plu-resultado" aria-live="polite">
  {#if principal}
    <AvisoGestion tono={principal === MENSAJE_PLU_AL_DIA ? 'info' : 'exito'} texto={principal} onCerrar={() => (principal = '')} />
  {/if}
  {#if aviso}
    <AvisoGestion tono="aviso" texto={aviso} onCerrar={() => (aviso = null)} />
  {/if}
</div>
{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = '')} />
{/if}
