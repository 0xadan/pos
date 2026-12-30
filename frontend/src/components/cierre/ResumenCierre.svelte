<script lang="ts">
  // Las dos columnas de «Cómo va el turno» (Z-Cierre-X) y del paso 2 del cierre (Z-Cierre-Z): a la izquierda las
  // ventas por medio y por cuenta, a la derecha el efectivo del cajón. Sin `esperadoCentavos` es el X (arqueo ciego,
  // maestro §10): sin «Debería haber». Solo muestra lo que calculó el backend; el total vendido es la suma entera de
  // los medios que llegaron (RF-20, RN-22).
  import type { Snippet } from 'svelte'
  import type { ResumenTurnoCaja } from '../../lib/cajaApi'
  import { importeEgreso } from '../../lib/cierre'
  import { formatearPantalla } from '../../lib/dinero'

  let {
    resumen,
    esperadoCentavos = null,
    izquierda,
    derecha,
  }: {
    resumen: ResumenTurnoCaja
    /** Efectivo esperado (RN-22) del backend; null en el X. */
    esperadoCentavos?: number | null
    /** Debajo de las ventas. */
    izquierda?: Snippet
    /** Debajo del efectivo. */
    derecha?: Snippet
  } = $props()

  // Los cinco medios siempre (como el impreso, con $0); con cuenta, un renglón por cuenta.
  const MEDIOS: ReadonlyArray<[string, string]> = [
    ['EFECTIVO', 'Efectivo'],
    ['TRANSFERENCIA', 'Transferencia'],
    ['QR', 'QR'],
    ['TARJETA', 'Tarjeta'],
    ['FIADO', 'Fiado'],
  ]
  const ventas = (n: number) => `${n} ${n === 1 ? 'venta' : 'ventas'}`
  const medios = $derived.by(() => {
    const otros = resumen.ventasPorMedio.filter((v) => !MEDIOS.some(([m]) => m === v.medio)).map((v): [string, string] => [v.medio, v.medio])
    return [...MEDIOS, ...otros].flatMap(([medio, nombre]) => {
      const detalle = (resumen.ventasDetalle ?? []).filter((d) => d.medio === medio)
      if (detalle.length === 0) {
        const monto = resumen.ventasPorMedio.find((v) => v.medio === medio)?.montoCentavos ?? 0
        const cuantas = monto === 0 && resumen.ventasDetalle !== undefined ? ventas(0) : '—'
        return [{ medio, nombre, rotulo: nombre, cuantas, variosLotes: false, montoCentavos: monto }]
      }
      return detalle.map((d) => ({
        medio,
        nombre,
        rotulo: d.cuentaNombre === null ? nombre : `${nombre} · ${d.cuentaNombre}`,
        cuantas: d.lotes.length === 0 ? ventas(d.cantidadVentas) : `${ventas(d.cantidadVentas)} · ${d.lotes.length === 1 ? 'lote' : 'lotes'} ${d.lotes.join(', ')}`,
        variosLotes: d.lotes.length > 1,
        montoCentavos: d.montoCentavos,
      }))
    })
  })
  // Los cobros de cuenta en efectivo, hechos o anulados, van con el cajón, a la derecha.
  const rotuloCuenta = (c: { medio: string; cuentaNombre: string | null }) => `${MEDIOS.find(([m]) => m === c.medio)?.[1] ?? c.medio} · ${c.cuentaNombre ?? '—'}`
  const deudas = $derived(resumen.cobrosCcDigitales ?? [])
  const anulados = $derived(
    (resumen.cobrosCcAnulados ?? [])
      .filter((a) => a.medio !== 'EFECTIVO')
      .map((a) => ({ rotulo: rotuloCuenta(a), montoCentavos: a.montoCentavos })),
  )
  const totalVendido = $derived(resumen.ventasPorMedio.reduce((s, v) => s + v.montoCentavos, 0))
  const efectivoVentas = $derived(resumen.ventasPorMedio.find((v) => v.medio === 'EFECTIVO')?.montoCentavos ?? 0)

  const TITULO = 'm-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul'
  const TABLA = 'shrink-0 rounded-control border border-linea text-control'
  const FILA = 'flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0'
</script>

{#snippet dato(nombre: string, importe: string, fuerte = false, testid?: string)}
  <div class="{FILA} {fuerte ? 'font-bold' : ''}">
    <span class="min-w-0 flex-1 truncate">{nombre}</span>
    <b data-testid={testid}>{importe}</b>
  </div>
{/snippet}

<div class="grid shrink-0 grid-cols-1 items-start gap-4 md:grid-cols-[minmax(0,1.25fr)_minmax(0,1fr)]" data-testid="resumen-cierre">
  <div class="flex min-w-0 flex-col gap-2">
    <h3 class={TITULO}>Ventas por medio y por cuenta</h3>
    <div class={TABLA}>
      {#each medios as v (v.rotulo)}
        <div class={FILA} data-testid="cierre-medio-{v.nombre}">
          <span class="min-w-0 flex-1 break-words">{v.rotulo}</span>
          <!-- «1 venta · lote 10» no se parte; con varios lotes la lista baja de renglón. -->
          <span class="shrink-0 text-detalle text-tinta-suave {v.variosLotes ? 'w-30' : 'min-w-30 whitespace-nowrap'}">{v.cuantas}</span>
          <b class="w-22.5 shrink-0 text-right">{formatearPantalla(v.montoCentavos)}</b>
        </div>
      {/each}
      <div class="flex min-h-8.5 items-center gap-2 px-2.5 font-extrabold" data-testid="cierre-total-vendido">
        <span class="flex-1">Total vendido · {ventas(resumen.cantidadVentas)}</span>
        <span class="text-panel">{formatearPantalla(totalVendido)}</span>
      </div>
    </div>
    {#if resumen.sinSistema}
      {@const s = resumen.sinSistema}
      <h3 class={TITULO}>Ventas sin sistema</h3>
      <div class={TABLA} data-testid="cierre-sin-sistema">
        {#each s.porMedio as m (m.medio)}
          {@render dato(MEDIOS.find(([x]) => x === m.medio)?.[1] ?? m.medio, formatearPantalla(m.montoCentavos))}
        {/each}
        {@render dato(s.cantidad === 1 ? '1 venta, ya sumada arriba' : `${s.cantidad} ventas, ya sumadas arriba`, formatearPantalla(s.montoCentavos), true)}
        {#if s.efectivoYaContadoCentavos > 0}
          {@render dato('Efectivo que ya se contó en el cierre anterior', formatearPantalla(s.efectivoYaContadoCentavos), false, 'cierre-ya-contado')}
        {/if}
      </div>
    {/if}
    {#if deudas.length > 0}
      <h3 class={TITULO}>Deudas cobradas</h3>
      <div class={TABLA} data-testid="cierre-deudas-cobradas">
        {#each deudas as d, i (i)}
          {@render dato(rotuloCuenta(d), formatearPantalla(d.montoCentavos))}
        {/each}
      </div>
    {/if}
    {#if anulados.length > 0}
      <h3 class={TITULO}>Cobros de cuenta anulados</h3>
      <div class={TABLA} data-testid="cierre-anulados">
        {#each anulados as a (a.rotulo)}
          {@render dato(a.rotulo, importeEgreso(a.montoCentavos))}
        {/each}
      </div>
    {/if}
    {@render izquierda?.()}
  </div>

  <div class="flex min-w-0 flex-col gap-2">
    <h3 class={TITULO}>Efectivo</h3>
    <div class={TABLA}>
      {@render dato('Efectivo inicial', formatearPantalla(resumen.fondoFijoCentavos))}
      {@render dato('Ventas en efectivo', formatearPantalla(efectivoVentas))}
      {#if resumen.cobrosCcEfectivoCentavos !== 0}
        {@render dato('Deudas cobradas', formatearPantalla(resumen.cobrosCcEfectivoCentavos))}
      {/if}
      {#if resumen.cobrosCcAnuladosEfectivoCentavos}
        {@render dato('Cobros de cuenta anulados', importeEgreso(resumen.cobrosCcAnuladosEfectivoCentavos), false, 'cierre-anulados-efectivo')}
      {/if}
      {@render dato('Ingresos', formatearPantalla(resumen.ingresosCentavos))}
      {@render dato('Retiros', importeEgreso(resumen.retirosCentavos))}
      {@render dato('Pagos a proveedores', importeEgreso(resumen.pagosProveedorCentavos))}
      {#if resumen.gastosCentavos !== 0}
        {@render dato('Gastos', importeEgreso(resumen.gastosCentavos))}
      {/if}
      {@render dato('Devoluciones en efectivo', importeEgreso(resumen.devolucionesEfectivoCentavos))}
      {#if esperadoCentavos !== null}
        {@render dato('Debería haber', formatearPantalla(esperadoCentavos), true, 'declaracion-esperado')}
      {/if}
    </div>
    {@render derecha?.()}
  </div>
</div>
