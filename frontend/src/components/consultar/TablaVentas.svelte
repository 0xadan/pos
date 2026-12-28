<script lang="ts">
  // Tabla de «Ventas» como el lienzo C-Ventas (RF-33, RF-47): N.º, Hora, Medio y cliente, Total y Factura (ícono y
  // palabra). Cada fila es un botón con foco (Alt+P reimprime la que tiene el foco). Solo vista.
  import { formatearPantalla } from '../../lib/dinero'
  import type { FacturaVentaListado, VentaResumen } from '../../lib/devolucionesApi'
  import { horaVenta, mediosConMas, numeroVentaCorto } from '../../lib/ventasLista'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import { fechaDM2, fechaEnAR } from '../../lib/fechaAR'
  import Cargando from '../base/Cargando.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'

  let {
    ventas,
    cargando,
    fallo = false,
    onReintentar = () => {},
    seleccionadaId,
    tope,
    hoy,
    onElegir,
  }: {
    ventas: VentaResumen[]
    cargando: boolean
    /** La lista no se pudo leer: va el error con «Reintentar», nunca «No hay ventas». */
    fallo?: boolean
    onReintentar?: () => void
    seleccionadaId: number | null
    tope: number
    /** Hoy en AAAA-MM-DD (Buenos Aires): las ventas de otro día suman la fecha bajo la hora. */
    hoy: string
    onElegir: (id: number) => void
  } = $props()

  const diaCorto = (f: string) => fechaDM2(new Date(f))

  const FACTURA: Record<Exclude<FacturaVentaListado, 'SIN'>, { texto: string; tono: TonoEstado }> = {
    FACTURADA: { texto: 'Facturada', tono: 'listo' },
    EN_TRAMITE: { texto: 'En trámite', tono: 'espera' },
    REINTENTANDO: { texto: 'Reintentando', tono: 'atencion' },
    CON_ERROR: { texto: 'Con error', tono: 'error' },
    RECHAZADA: { texto: 'Rechazada', tono: 'error' },
  }

  const COLUMNAS = 'flex items-center gap-2 px-3'
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-control border border-linea" data-testid="tabla-ventas">
  <div class="{COLUMNAS} h-6.5 shrink-0 bg-azul text-minimo font-bold text-white">
    <span class="w-11 shrink-0">N.º</span><span class="w-10.5 shrink-0">Hora</span><span class="min-w-0 flex-1">Medio</span>
    <span class="w-25 shrink-0 text-right">Total</span><span class="w-30 shrink-0">Factura</span>
  </div>
  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if cargando}
      <Cargando texto="Cargando ventas…" class="px-3 py-4 text-center" />
    {:else if fallo}
      <ErrorCarga sinFoco class="m-2" mensaje="No se pudieron leer las ventas." testid="ventas-error-carga" {onReintentar} />
    {:else if ventas.length === 0}
      <EstadoVacio class="m-2" titulo="No hay ventas para mostrar." />
    {:else}
      {#each ventas as v (v.id)}
        {@const elegida = v.id === seleccionadaId}
        {@const otroDia = fechaEnAR(new Date(v.fechaHora)) !== hoy}
        {@const f = v.factura && v.factura !== 'SIN' ? FACTURA[v.factura] : null}
        <button
          type="button"
          data-testid="venta-fila"
          data-estado={v.estado}
          data-venta-id={v.id}
          data-numero={v.numeroTicket}
          aria-current={elegida ? 'true' : undefined}
          class="{COLUMNAS} min-h-9 w-full cursor-pointer border-0 border-b border-linea-renglon text-left text-texto tabular-nums {elegida
            ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]'
            : 'bg-superficie hover:bg-azul-muy-claro'}"
          onclick={() => onElegir(v.id)}
        >
          <span class="w-11 shrink-0 truncate">{numeroVentaCorto(v.numeroTicket)}</span>
          <span class="w-10.5 shrink-0 leading-tight font-normal text-tinta-suave">
            {horaVenta(v.fechaHora)}{#if otroDia}<span class="block text-minimo">{diaCorto(v.fechaHora)}</span>{/if}
          </span>
          <span class="min-w-0 flex-1 truncate text-control">{mediosConMas(v.medios)}{v.clienteNombre ? ` · ${v.clienteNombre}` : ''}</span>
          <b class="w-25 shrink-0 text-right {v.estado === 'Anulada' ? 'text-tinta-suave line-through' : ''}">{formatearPantalla(v.totalFinalCentavos)}</b>
          <span class="flex w-30 shrink-0 flex-col items-start">
            {#if v.estado !== 'Confirmada'}
              <Estado tono="apagado" texto={v.estado === 'Anulada' ? 'Anulada' : 'Devolución parcial'} />
            {/if}
            {#if f}
              <span data-testid="venta-fila-factura"><Estado tono={f.tono} texto={f.texto} /></span>
            {:else if v.facturaOmitida}
              <span data-testid="venta-fila-factura"><Estado tono="atencion" texto="Sin facturar (omitida)" /></span>
            {:else if v.estado === 'Confirmada'}
              <span data-testid="venta-fila-factura" class="text-detalle font-semibold text-tinta-suave">Sin factura</span>
            {/if}
            {#if f && v.facturaOmitida}
              <Estado tono="atencion" texto="Sin facturar (omitida)" />
            {/if}
          </span>
        </button>
      {/each}
      {#if ventas.length >= tope}
        <p class="m-0 px-3 py-2 text-detalle text-tinta-suave">Se ven las {tope} más recientes. Buscá por número o achicá las fechas.</p>
      {/if}
    {/if}
  </div>
</div>
