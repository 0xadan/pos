<script lang="ts">
  // Totales y movimientos del turno, compartido por el Cierre X, F2 y el Cierre
  // Z (RF-20, RN-22, propuesta 0010). Solo muestra lo que calculó el backend;
  // no tiene el efectivo esperado (arqueo ciego: lo agrega el modal del F2/Z
  // después de declarar). Plan T-PC1-18, tanda 3.
  import type { ResumenTurnoCaja, TipoMovimientoCaja } from '../lib/cajaApi'
  import { formatearPantalla } from '../lib/dinero'

  let { resumen }: { resumen: ResumenTurnoCaja } = $props()

  const hora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  const ROTULO_MEDIO: Readonly<Record<string, string>> = {
    EFECTIVO: 'Ventas en efectivo',
    FIADO: 'Ventas fiado',
    TRANSFERENCIA: 'Ventas por transferencia',
    QR: 'Ventas con QR',
    TARJETA: 'Ventas con tarjeta',
  }
  const ROTULO_MOV: Readonly<Record<TipoMovimientoCaja, string>> = {
    INGRESO: 'Ingreso',
    RETIRO: 'Retiro',
    PAGO_PROVEEDOR: 'Pago',
    GASTO: 'Gasto',
  }

  function rotuloMedio(medio: string): string {
    return ROTULO_MEDIO[medio] ?? `Ventas ${medio.toLowerCase()}`
  }

  const medios = $derived.by(() => {
    const m = new Map(resumen.ventasPorMedio.map((v) => [v.medio, v.montoCentavos]))
    // Efectivo y fiado siempre (como el impreso); los demás, si vinieron.
    const filas = [
      { medio: 'EFECTIVO', montoCentavos: m.get('EFECTIVO') ?? 0 },
      { medio: 'FIADO', montoCentavos: m.get('FIADO') ?? 0 },
    ]
    for (const v of resumen.ventasPorMedio) {
      if (v.medio !== 'EFECTIVO' && v.medio !== 'FIADO') filas.push(v)
    }
    return filas
  })
</script>

<div class="rounded-lg border border-slate-200" data-testid="resumen-cierre">
  <dl class="grid grid-cols-[1fr_auto] gap-x-6 gap-y-1.5 px-4 py-3 text-base">
    <dt class="text-slate-600">Apertura</dt>
    <dd class="text-right">{fechaHora.format(new Date(resumen.apertura))}</dd>
    <dt class="text-slate-600">Hasta</dt>
    <dd class="text-right">{fechaHora.format(new Date(resumen.hasta))}</dd>
    <dt class="text-slate-600">Operador</dt>
    <dd class="text-right">{resumen.operador}</dd>
    <dt class="text-slate-600">Fondo fijo</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.fondoFijoCentavos)}</dd>
    <dt class="text-slate-600">Cantidad de ventas</dt>
    <dd class="text-right">{resumen.cantidadVentas}</dd>
    {#each medios as v (v.medio)}
      <dt class="text-slate-600">{rotuloMedio(v.medio)}</dt>
      <dd class="text-right font-semibold">{formatearPantalla(v.montoCentavos)}</dd>
    {/each}
    <dt class="text-slate-600">Cobros de cuenta corriente</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.cobrosCcEfectivoCentavos)}</dd>
    <dt class="text-slate-600">Ingresos</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.ingresosCentavos)}</dd>
    <dt class="text-slate-600">Retiros</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.retirosCentavos)}</dd>
    <dt class="text-slate-600">Pagos a proveedores</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.pagosProveedorCentavos)}</dd>
    {#if resumen.gastosCentavos !== 0}
      <dt class="text-slate-600">Gastos</dt>
      <dd class="text-right font-semibold">{formatearPantalla(resumen.gastosCentavos)}</dd>
    {/if}
    <dt class="text-slate-600">Devoluciones en efectivo</dt>
    <dd class="text-right font-semibold">{formatearPantalla(resumen.devolucionesEfectivoCentavos)}</dd>
  </dl>

  {#if (resumen.ventasPorCuenta?.length ?? 0) > 0}
    <div class="border-t border-slate-200 px-4 py-3" data-testid="cierre-ventas-por-cuenta">
      <p class="text-sm font-semibold text-slate-700">Ventas por cuenta</p>
      <ul class="mt-1 space-y-1">
        {#each resumen.ventasPorCuenta ?? [] as vc (vc.cuentaCobroId)}
          <li class="flex items-baseline justify-between gap-4 text-base" data-testid="cierre-cuenta-fila">
            <span class="min-w-0 truncate text-slate-700">{vc.cuentaNombre}</span>
            <span class="shrink-0 font-semibold">{formatearPantalla(vc.montoCentavos)}</span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  {#if (resumen.lotesTarjeta?.length ?? 0) > 0}
    <div class="border-t border-slate-200 px-4 py-3" data-testid="cierre-lotes-tarjeta">
      <p class="text-sm font-semibold text-slate-700">Lotes de tarjeta</p>
      <ul class="mt-1 space-y-1">
        {#each resumen.lotesTarjeta ?? [] as lt (`${lt.cuentaCobroId}:${lt.lote}`)}
          <li class="flex items-baseline justify-between gap-4 text-base" data-testid="cierre-lote-fila">
            <span class="min-w-0 truncate text-slate-700">{lt.cuentaNombre} · Lote {lt.lote} ({lt.cantidadPagos})</span>
            <span class="shrink-0 font-semibold">{formatearPantalla(lt.esperadoCentavos)}</span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  {#if resumen.movimientos.length > 0}
    <div class="border-t border-slate-200 px-4 py-3">
      <p class="text-sm font-semibold text-slate-700">Movimientos</p>
      <ul class="mt-1 space-y-1">
        {#each resumen.movimientos as m (m.id)}
          <li class="flex items-baseline justify-between gap-4 text-base" data-testid="cierre-movimiento">
            <span class="min-w-0 truncate">
              <span class="text-slate-500">{hora.format(new Date(m.fechaHora))}</span>
              {ROTULO_MOV[m.tipo]}{#if m.tipo === 'PAGO_PROVEEDOR' && m.proveedorNombre}: {m.proveedorNombre}{:else if m.concepto}: {m.concepto}{/if}
            </span>
            <span class="shrink-0 font-semibold">{formatearPantalla(m.montoCentavos)}</span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}
</div>
