<script module lang="ts">
  const fecha = (iso: string): string =>
    new Date(iso).toLocaleString('es-AR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'America/Argentina/Buenos_Aires' }).replace(',', ' ·')

  /** U-049: el archivo puede haberse escrito vacío sin que nadie exportara nada. */
  export function textoUltimaExportacion(e: { actualizada: string | null; productos: number }): string {
    return e.actualizada === null || e.productos === 0 ? 'Todavía no se exportó' : fecha(e.actualizada)
  }
</script>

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
  import Ventana from '../base/Ventana.svelte'
  import { hrefGestion } from '../../lib/gestion'

  let { productosApi, enVuelo = $bindable(false), class: clase = '' }: { productosApi: ClienteProductos; enVuelo?: boolean; class?: string } = $props()

  interface EstadoPLU {
    actualizada: string | null
    productos: number
    formato: string
    /** T-NUE-30: del catálogo de hoy; ausentes en un servidor viejo. */
    pesables?: number
    con_plu?: number
    sin_precio?: number
    productos_sin_precio?: { id: number; nombre: string; plu: number | null }[]
  }

  let principal = $state('')
  let detalle = $state<string | null>(null)
  let viendoSinPrecio = $state(false)
  let aviso = $state<string | null>(null)
  let error = $state('')
  let estado = $state<EstadoPLU | null>(null)
  const sinPrecio = $derived(estado?.productos_sin_precio ?? [])

  async function cargarEstado(): Promise<void> {
    try {
      estado = await api.pedir<EstadoPLU>('GET', '/api/balanza/plu/estado')
    } catch {
      // Solo el Dueño lo ve: sin dato no se dibujan esos renglones.
      estado = null
    }
  }

  export async function exportar(): Promise<void> {
    if (enVuelo) return
    enVuelo = true
    principal = ''
    detalle = null
    aviso = null
    error = ''
    try {
      const m = mensajeExportacionPLU(await productosApi.exportarPLU())
      principal = m.principal
      detalle = m.detalle
      await cargarEstado()
      // Con el renglón «Sin precio» a la vista no se repite el aviso (el Cajero no lo ve).
      aviso = estado?.sin_precio === undefined ? m.aviso : null
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enVuelo = false
    }
  }

  onMount(() => void cargarEstado())
</script>

<Panel titulo="Exportar a la balanza" class={clase} claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  <p class="m-0 text-detalle text-tinta-suave">Arma el archivo de productos pesables para cargar en la balanza con el programa del fabricante.</p>
  {#if estado !== null}
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control" data-testid="balanza-estado">
      {#if estado.pesables !== undefined}
        <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Productos pesables</dt><dd class="m-0 font-bold">{estado.pesables}</dd></div>
        <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Con código de balanza (PLU)</dt><dd class="m-0 font-bold">{estado.con_plu}</dd></div>
        <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Sin precio: no se exportan</dt><dd class="m-0 font-bold {estado.sin_precio ? 'text-atencion' : ''}">{estado.sin_precio}</dd></div>
      {/if}
      <div class="flex h-7.5 items-center justify-between px-3"><dt>Última exportación</dt><dd class="m-0 font-bold">{textoUltimaExportacion(estado)}</dd></div>
    </dl>
  {/if}
  <div class="flex flex-col gap-2.5" data-testid="exportar-plu-resultado" aria-live="polite">
    {#if principal}
      <Aviso tipo={principal === MENSAJE_PLU_AL_DIA ? 'info' : 'listo'} titulo={detalle === null ? undefined : principal} texto={detalle ?? principal} />
    {/if}
    {#if aviso}
      <Aviso tipo="atencion" texto={aviso} onCerrar={() => (aviso = null)} />
    {/if}
  </div>
  {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = '')} />{/if}
  <div class="flex shrink-0 items-center justify-between gap-2">
    {#if sinPrecio.length > 0}
      <Boton tamano="codigo" data-testid="balanza-ver-sin-precio" onclick={() => (viendoSinPrecio = true)}>{sinPrecio.length === 1 ? 'Ver el que no tiene precio' : `Ver los ${sinPrecio.length} sin precio`}</Boton>
    {/if}
    <Boton variante="principal" tamano="codigo" class="ml-auto" data-testid="exportar-plu" disabled={enVuelo} onclick={() => void exportar()}>Exportar ahora</Boton>
  </div>
</Panel>

{#if viendoSinPrecio}
  <Ventana titulo="Pesables sin precio" onCerrar={() => (viendoSinPrecio = false)} testid="modal-sin-precio">
    <ul class="m-0 max-h-80 list-none overflow-y-auto rounded-control border border-linea p-0">
      {#each sinPrecio as p (p.id)}
        <li class="flex h-9 items-center justify-between gap-2 border-b border-linea-renglon px-3 text-control last:border-b-0">
          <a class="min-w-0 truncate text-tinta" href={hrefGestion('productos', p.id)}>{p.nombre}</a>
          <span class="shrink-0 text-tinta-suave">{p.plu === null ? 'sin PLU' : `PLU ${p.plu}`}</span>
        </li>
      {/each}
    </ul>
    {#snippet pie()}
      <Boton tamano="codigo" data-foco-inicial onclick={() => (viendoSinPrecio = false)}>Volver</Boton>
    {/snippet}
  </Ventana>
{/if}
