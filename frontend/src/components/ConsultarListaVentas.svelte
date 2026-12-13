<script lang="ts">
  // Lista de ventas del modal Consultar ventas (RF-33, HU-17). El filtro y la selección viven en el padre.
  import { textoEstadoVenta, type VentaResumen } from '../lib/devolucionesApi'
  import { formatearPantalla } from '../lib/dinero'

  let {
    ventas,
    cargando,
    seleccionadaId,
    tope,
    formatoFecha,
    onElegir,
  }: {
    ventas: VentaResumen[]
    cargando: boolean
    seleccionadaId: number | null
    tope: number
    formatoFecha: (iso: string) => string
    onElegir: (id: number) => void
  } = $props()
</script>

<div class="flex min-h-0 flex-col overflow-hidden rounded-lg border border-slate-200">
  <div class="border-b bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-600">Ventas</div>
  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if cargando}
      <p class="px-4 py-6 text-center text-slate-500">Cargando ventas…</p>
    {:else if ventas.length === 0}
      <p class="px-4 py-6 text-center text-slate-600">No hay ventas para mostrar.</p>
    {:else}
      <ul class="divide-y divide-slate-100">
        {#each ventas as v (v.id)}
          {@const seleccionada = v.id === seleccionadaId}
          <li>
            <button
              type="button"
              data-testid="venta-fila"
              data-estado={v.estado}
              data-venta-id={v.id}
              class="w-full px-3 py-2.5 text-left transition {seleccionada ? 'bg-amber-100' : 'hover:bg-slate-50'}"
              onclick={() => onElegir(v.id)}
            >
              <div class="flex items-baseline justify-between gap-2">
                <span class="font-bold text-slate-900">Ticket #{v.numeroTicket}</span>
                <span class="font-bold text-slate-900">{formatearPantalla(v.totalFinalCentavos)}</span>
              </div>
              <div class="mt-0.5 flex items-center justify-between gap-2 text-xs text-slate-600">
                <span>{formatoFecha(v.fechaHora)}</span>
                <span class="rounded bg-slate-200 px-1.5 py-0.5 font-medium text-slate-800">{textoEstadoVenta(v.estado)}</span>
              </div>
              {#if v.clienteNombre}
                <p class="mt-0.5 truncate text-xs text-slate-600">Cliente: {v.clienteNombre}</p>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
      {#if ventas.length >= tope}
        <p class="border-t bg-amber-50 px-3 py-2 text-sm text-amber-900">
          Se ven las {tope} más recientes. Buscá por número o achicá las fechas.
        </p>
      {/if}
    {/if}
  </div>
</div>
