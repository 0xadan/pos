<script lang="ts">
  // Las dos columnas de «Cómo va el turno» (Z-Cierre-X) y del paso 2 del cierre (Z-Cierre-Z): a la izquierda las
  // ventas por medio y por cuenta, a la derecha el efectivo del cajón. Sin `esperadoCentavos` es el X (arqueo ciego,
  // maestro §10): sin «Debería haber». Solo muestra lo que calculó el backend; el total vendido es la suma entera de
  // los medios que llegaron (RF-20, RN-22).
  import type { Snippet } from 'svelte'
  import type { ResumenTurnoCaja, TipoMovimientoCaja } from '../../lib/cajaApi'
  import { importeEgreso } from '../../lib/cierre'
  import { formatearPantalla } from '../../lib/dinero'

  let {
    resumen,
    esperadoCentavos = null,
    mostrarLotes = true,
    izquierda,
    derecha,
  }: {
    resumen: ResumenTurnoCaja
    /** Efectivo esperado (RN-22) del backend; null en el X. */
    esperadoCentavos?: number | null
    /** En el Z los lotes van en «Para revisar». */
    mostrarLotes?: boolean
    /** Debajo de las ventas. */
    izquierda?: Snippet
    /** Debajo del efectivo. */
    derecha?: Snippet
  } = $props()

  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })

  // Los cinco medios siempre (como el impreso, con $0).
  const MEDIOS: ReadonlyArray<[string, string]> = [
    ['EFECTIVO', 'Efectivo'],
    ['TRANSFERENCIA', 'Transferencia'],
    ['QR', 'QR'],
    ['TARJETA', 'Tarjeta'],
    ['FIADO', 'Fiado'],
  ]
  const ROTULO_MOV: Readonly<Record<TipoMovimientoCaja, string>> = { INGRESO: 'Ingreso', RETIRO: 'Retiro', PAGO_PROVEEDOR: 'Pago', GASTO: 'Gasto' }

  const lotes = $derived(resumen.lotesTarjeta ?? [])
  const cuentas = $derived(resumen.ventasPorCuenta ?? [])
  const medios = $derived.by(() => {
    const m = new Map(resumen.ventasPorMedio.map((v) => [v.medio, v.montoCentavos]))
    const filas = MEDIOS.map(([medio, nombre]) => ({ medio, nombre, montoCentavos: m.get(medio) ?? 0 }))
    for (const v of resumen.ventasPorMedio) {
      if (!MEDIOS.some(([medio]) => medio === v.medio)) filas.push({ medio: v.medio, nombre: v.medio, montoCentavos: v.montoCentavos })
    }
    return filas
  })
  const totalVendido = $derived(medios.reduce((s, v) => s + v.montoCentavos, 0))
  const efectivoVentas = $derived(medios[0].montoCentavos)
  const textoVentas = $derived(`${resumen.cantidadVentas} ${resumen.cantidadVentas === 1 ? 'venta' : 'ventas'}`)
  /** «6 cupones · lote 042»: lo único que el backend cuenta por medio. */
  const detalleTarjeta = $derived.by(() => {
    if (lotes.length === 0) return ''
    const n = lotes.reduce((s, l) => s + l.cantidadPagos, 0)
    return `${n} ${n === 1 ? 'cupón' : 'cupones'} · ${lotes.length === 1 ? 'lote' : 'lotes'} ${lotes.map((l) => l.lote).join(', ')}`
  })

  const TITULO = 'm-0 flex h-7.5 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul'
  const TABLA = 'shrink-0 rounded-control border border-linea text-control'
  const FILA = 'flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0'
</script>

{#snippet dato(nombre: string, importe: string, testid?: string, fuerte = false, testidImporte?: string)}
  <div class="{FILA} {fuerte ? 'font-bold' : ''}" data-testid={testid}>
    <span class="min-w-0 flex-1 truncate">{nombre}</span>
    <b data-testid={testidImporte}>{importe}</b>
  </div>
{/snippet}

<div class="flex flex-col gap-3" data-testid="resumen-cierre">
  <div class="grid grid-cols-1 items-start gap-4 md:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
    <div class="flex min-w-0 flex-col gap-2">
      <h3 class={TITULO}>Ventas por medio y por cuenta</h3>
      <div class={TABLA}>
        {#each medios as v (v.medio)}
          <div class={FILA} data-testid="cierre-medio-{v.nombre}">
            <span class="min-w-0 flex-1 truncate">{v.nombre}</span>
            <span class="w-37.5 shrink truncate text-detalle text-tinta-suave">{v.medio === 'TARJETA' ? detalleTarjeta : ''}</span>
            <b class="w-22.5 shrink-0 text-right">{formatearPantalla(v.montoCentavos)}</b>
          </div>
        {/each}
        <div class="flex min-h-8.5 items-center gap-2 px-2.5 font-extrabold" data-testid="cierre-total-vendido">
          <span class="flex-1">Total vendido · {textoVentas}</span>
          <span class="text-panel">{formatearPantalla(totalVendido)}</span>
        </div>
      </div>
      {#if cuentas.length > 0}
        <div class={TABLA} data-testid="cierre-ventas-por-cuenta" aria-label="Por cuenta de cobro" role="group">
          <div class="{FILA} text-detalle text-tinta-suave">Por cuenta de cobro</div>
          {#each cuentas as vc (vc.cuentaCobroId)}
            {@render dato(vc.cuentaNombre, formatearPantalla(vc.montoCentavos), 'cierre-cuenta-fila')}
          {/each}
        </div>
      {/if}
      {#if mostrarLotes && lotes.length > 0}
        <div class={TABLA} data-testid="cierre-lotes-tarjeta" aria-label="Lotes de tarjeta" role="group">
          <div class="{FILA} text-detalle text-tinta-suave">Lotes de tarjeta</div>
          {#each lotes as lt (`${lt.cuentaCobroId}:${lt.lote}`)}
            {@render dato(`${lt.cuentaNombre} · Lote ${lt.lote} (${lt.cantidadPagos})`, formatearPantalla(lt.esperadoCentavos), 'cierre-lote-fila')}
          {/each}
        </div>
      {/if}
      {@render izquierda?.()}
    </div>

    <div class="flex min-w-0 flex-col gap-2">
      <h3 class={TITULO}>{esperadoCentavos === null ? 'Movimientos del cajón' : 'Efectivo'}</h3>
      <div class={TABLA}>
        {@render dato('Efectivo inicial', formatearPantalla(resumen.fondoFijoCentavos))}
        {@render dato('Ventas en efectivo', formatearPantalla(efectivoVentas))}
        {#if resumen.cobrosCcEfectivoCentavos !== 0}
          {@render dato('Deudas cobradas', formatearPantalla(resumen.cobrosCcEfectivoCentavos))}
        {/if}
        {@render dato('Ingresos', formatearPantalla(resumen.ingresosCentavos))}
        {@render dato('Retiros', importeEgreso(resumen.retirosCentavos))}
        {@render dato('Pagos a proveedores', importeEgreso(resumen.pagosProveedorCentavos))}
        {#if resumen.gastosCentavos !== 0}
          {@render dato('Gastos', importeEgreso(resumen.gastosCentavos))}
        {/if}
        {@render dato('Devoluciones en efectivo', importeEgreso(resumen.devolucionesEfectivoCentavos))}
        {#if esperadoCentavos !== null}
          {@render dato('Debería haber', formatearPantalla(esperadoCentavos), undefined, true, 'declaracion-esperado')}
        {/if}
      </div>
      {@render derecha?.()}
    </div>
  </div>

  {#if resumen.movimientos.length > 0}
    <section class="flex shrink-0 flex-col gap-2" aria-label="Detalle de movimientos">
      <h3 class={TITULO}>Detalle de movimientos</h3>
      <div class={TABLA}>
        {#each resumen.movimientos as m (m.id)}
          <div class={FILA} data-testid="cierre-movimiento">
            <span class="min-w-0 flex-1 truncate">
              <span class="text-tinta-suave">{hora.format(new Date(m.fechaHora))}</span>
              {ROTULO_MOV[m.tipo]}{#if m.tipo === 'PAGO_PROVEEDOR' && m.proveedorNombre}: {m.proveedorNombre}{:else if m.concepto}: {m.concepto}{/if}
            </span>
            <b>{formatearPantalla(m.montoCentavos)}</b>
          </div>
        {/each}
      </div>
    </section>
  {/if}
</div>
