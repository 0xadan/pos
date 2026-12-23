<script lang="ts">
  // Tabla de Consultar ventas como el lienzo Ventas (T-DIS-04 carril D; RF-33, RF-47): Nº (4 dígitos), Hora, Medio,
  // Total y Factura (insignia con ícono y texto). La fila elegida, con fondo de selección y barra azul. Cada fila es
  // un botón con foco (P reimprime la de la fila con foco). Una venta devuelta o anulada lo dice en Medio. Solo vista.
  import { formatearPantalla } from '../../lib/dinero'
  import type { VentaResumen } from '../../lib/devolucionesApi'
  import { CLASE_TONO, insigniaEstadoVenta, insigniasFactura, numeroVenta, textoMedios } from '../../lib/ventasLista'

  let {
    ventas,
    cargando,
    seleccionadaId,
    tope,
    hoy,
    onElegir,
  }: {
    ventas: VentaResumen[]
    cargando: boolean
    seleccionadaId: number | null
    tope: number
    /** Hoy en AAAA-MM-DD (Buenos Aires): las ventas de otro día suman la fecha bajo la hora. */
    hoy: string
    onElegir: (id: number) => void
  } = $props()

  const zona = 'America/Argentina/Buenos_Aires'
  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: zona, hour: '2-digit', minute: '2-digit', hour12: false })
  const dia = new Intl.DateTimeFormat('en-CA', { timeZone: zona })
  const diaCorto = new Intl.DateTimeFormat('es-AR', { timeZone: zona, day: '2-digit', month: '2-digit' })

  const GRILLA = 'grid grid-cols-[4em_4em_minmax(0,1fr)_6.25em_9.375em] gap-[0.75em]'
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-[0.75em] border border-borde" data-testid="tabla-ventas">
  <div class="{GRILLA} border-b border-borde bg-suave px-[0.875em] py-[0.6em] font-bold uppercase text-tinta-2 [&>span]:text-[0.8125em] [&>span]:tracking-[0.04em]">
    <span>Nº</span><span>Hora</span><span>Medio</span><span class="text-right">Total</span><span>Factura</span>
  </div>
  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if cargando}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2">Cargando ventas…</p>
    {:else if ventas.length === 0}
      <p class="px-[1em] py-[1.5em] text-center text-tinta-2">No hay ventas para mostrar.</p>
    {:else}
      {#each ventas as v (v.id)}
        {@const elegida = v.id === seleccionadaId}
        {@const fs = insigniasFactura(v.factura, v.facturaOmitida)}
        {@const estado = insigniaEstadoVenta(v.estado)}
        {@const fecha = new Date(v.fechaHora)}
        <button
          type="button"
          data-testid="venta-fila"
          data-estado={v.estado}
          data-venta-id={v.id}
          data-numero={v.numeroTicket}
          aria-current={elegida ? 'true' : undefined}
          class="{GRILLA} num min-h-[calc(3.25em+1px)] w-full items-center border-b border-superficie-2 px-[0.875em] text-left outline-none focus-visible:outline-3 focus-visible:-outline-offset-3 focus-visible:outline-foco {elegida
            ? 'bg-seleccion shadow-[inset_0.25em_0_0_var(--color-foco)]'
            : 'hover:bg-suave'}"
          onclick={() => onElegir(v.id)}
        >
          <span class="truncate font-bold">{numeroVenta(v.numeroTicket)}</span>
          <span class="leading-tight">
            {hora.format(fecha)}
            {#if dia.format(fecha) !== hoy}<span class="block text-[0.8125em] text-tinta-2">{diaCorto.format(fecha)}</span>{/if}
          </span>
          <span class="flex min-w-0 items-center gap-[0.5em]">
            <span class="truncate">{textoMedios(v.medios)}</span>
            {#if estado}
              <span class="shrink-0 rounded-[0.5714em] bg-error-fondo px-[0.5714em] py-[0.2857em] text-[0.875em] font-bold text-error-texto">↩ {estado}</span>
            {/if}
          </span>
          <span class="truncate text-right font-bold {v.estado === 'Anulada' ? 'text-tinta-2 line-through' : ''}">{formatearPantalla(v.totalFinalCentavos)}</span>
          <span class="flex min-w-0 flex-wrap gap-[0.25em]">
            {#each fs as f (f.texto)}
              <span data-testid="venta-fila-factura" class="inline-flex truncate rounded-full px-[0.6769em] py-[0.2462em] text-[0.8125em] font-semibold {CLASE_TONO[f.tono]}">{f.texto}</span>
            {/each}
          </span>
        </button>
      {/each}
      {#if ventas.length >= tope}
        <p class="border-t border-aviso-borde bg-aviso-fondo px-[1em] py-[0.5em] text-[0.875em] text-aviso-texto">
          Se ven las {tope} más recientes. Buscá por número o achicá las fechas.
        </p>
      {/if}
    {/if}
  </div>
</div>
