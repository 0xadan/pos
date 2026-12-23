<script lang="ts">
  // Exportar a la balanza (P-Balanza-e-importar; 10.4, ADR 0028, ADR 0088): arma el archivo de pesables para el programa
  // del fabricante. `exportar()` hace un pedido por vez; mientras está en vuelo, `enVuelo` es true. Lo puede hacer el
  // Cajero; la fecha de la última exportación la informa el backend solo al Dueño.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { MENSAJE_PLU_AL_DIA, mensajeExportacionPLU } from '../../lib/balanza'
  import type { ClienteProductos } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'

  let { productosApi, enVuelo = $bindable(false), class: clase = '' }: { productosApi: ClienteProductos; enVuelo?: boolean; class?: string } = $props()

  let principal = $state('')
  let aviso = $state<string | null>(null)
  let error = $state('')
  let pesables = $state<number | null>(null)
  let estado = $state<{ actualizada: string | null; productos: number; formato: string } | null>(null)

  const fecha = (iso: string): string =>
    new Date(iso).toLocaleString('es-AR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'America/Argentina/Buenos_Aires' }).replace(',', ' ·')

  async function cargarEstado(): Promise<void> {
    try {
      estado = await api.pedir<{ actualizada: string | null; productos: number; formato: string }>('GET', '/api/balanza/plu/estado')
    } catch {
      // Solo el Dueño lo ve: sin dato no se dibujan esos renglones.
      estado = null
    }
  }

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
      await cargarEstado()
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enVuelo = false
    }
  }

  onMount(() => {
    void cargarEstado()
    void productosApi.contar?.({ tipo: 'PESABLE' }).then(
      (n) => (pesables = n),
      () => undefined,
    )
  })
</script>

<Panel titulo="Exportar a la balanza" class={clase} claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  <p class="m-0 text-detalle text-tinta-suave">Arma el archivo de productos pesables para cargar en la balanza con el programa del fabricante.</p>
  {#if pesables !== null || estado !== null}
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control" data-testid="balanza-estado">
      {#if pesables !== null}
        <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3 last:border-b-0"><dt>Productos pesables</dt><dd class="m-0 font-bold">{pesables}</dd></div>
      {/if}
      {#if estado !== null}
        <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>En el archivo de la balanza</dt><dd class="m-0 font-bold">{estado.productos}</dd></div>
        <div class="flex h-7.5 items-center justify-between px-3"><dt>Última exportación</dt><dd class="m-0 font-bold">{estado.actualizada === null ? 'Todavía no' : fecha(estado.actualizada)}</dd></div>
      {/if}
    </dl>
  {/if}
  <div class="flex flex-col gap-2.5" data-testid="exportar-plu-resultado" aria-live="polite">
    {#if principal}
      <Aviso tipo={principal === MENSAJE_PLU_AL_DIA ? 'info' : 'listo'} texto={principal} onCerrar={() => (principal = '')} />
    {/if}
    {#if aviso}
      <Aviso tipo="atencion" texto={aviso} onCerrar={() => (aviso = null)} />
    {/if}
  </div>
  {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = '')} />{/if}
  <Boton variante="principal" tamano="codigo" class="self-end" data-testid="exportar-plu" disabled={enVuelo} onclick={() => void exportar()}>Exportar ahora</Boton>
</Panel>
