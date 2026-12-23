<script lang="ts">
  // Totales y movimientos del turno como el lienzo del Cierre del turno (T-DIS-04 carril C; relevamiento §12 y
  // §20.1): dos tarjetas a la par. «Ventas por medio» igual en X, F2 y Z. La segunda depende de si ya se declaró:
  // con `esperadoCentavos` (F2 y Z, después de contar) es «Efectivo en el cajón» con «Debería haber»; sin él (X,
  // arqueo ciego, maestro §10) es «Movimientos del turno», sin suma. Se conservan aunque el lienzo no los dibuje
  // (decisión 4): ventas por cuenta, lotes de tarjeta, cobros de cuenta, gastos, devoluciones en efectivo y el
  // detalle de movimientos (RF-20, RN-22). Las tarjetas son como el lienzo; lo que no dibuja va en bloques
  // debajo, con el scroll del cuerpo del modal (relevamiento §12.5), nunca cortado dentro de una tarjeta. Solo muestra lo que calculó el backend; el total vendido es la suma
  // entera de los medios que llegaron. Sin style= (CSP).
  import type { Snippet } from 'svelte'
  import type { ResumenTurnoCaja, TipoMovimientoCaja } from '../lib/cajaApi'
  import { importeEgreso } from '../lib/cierre'
  import { formatearPantalla } from '../lib/dinero'

  let {
    resumen,
    esperadoCentavos = null,
    mostrarLotes = true,
    compacto = false,
    entre,
    extra,
  }: {
    resumen: ResumenTurnoCaja
    /** Efectivo esperado (RN-22) que ya calculó el backend; null en el X (arqueo ciego). */
    esperadoCentavos?: number | null
    /** El Z muestra los lotes en la conciliación: acá no se repiten. */
    mostrarLotes?: boolean
    /** Hay otra línea arriba (el aviso de salud del Z): las tarjetas miden lo que ocupan, sin el alto mínimo del lienzo. */
    compacto?: boolean
    /** Entre las tarjetas y los bloques de detalle (Declarado / Diferencia y la nota del modal). */
    entre?: Snippet
    /** Bloque propio del modal entre los de detalle (la conciliación de lotes del Z). */
    extra?: Snippet
  } = $props()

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

  // Orden y nombres del lienzo; los cinco siempre (como el impreso, con $0).
  const MEDIOS: ReadonlyArray<[string, string]> = [
    ['EFECTIVO', 'Efectivo'],
    ['TRANSFERENCIA', 'Transferencia'],
    ['QR', 'QR'],
    ['TARJETA', 'Tarjeta'],
    ['FIADO', 'Fiado'],
  ]
  const ROTULO_MOV: Readonly<Record<TipoMovimientoCaja, string>> = {
    INGRESO: 'Ingreso',
    RETIRO: 'Retiro',
    PAGO_PROVEEDOR: 'Pago',
    GASTO: 'Gasto',
  }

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

  // Sin bloques de detalle, las tarjetas miden como el lienzo; con bloques, se achican al contenido para que el
  // primero asome bajo la nota y se note que hay más con scroll.
  const hayBloques = $derived(
    (resumen.ventasPorCuenta?.length ?? 0) > 0 || (resumen.lotesTarjeta?.length ?? 0) > 0 || resumen.movimientos.length > 0,
  )
  const claseTarjeta = 'flex flex-col rounded-[0.75em] border border-borde bg-suave px-[1.25em] py-[0.875em]'
  const claseBloque = 'min-w-0 shrink-0 rounded-[0.75em] border border-borde bg-suave px-[1.25em] py-[0.875em]'
  const claseTitulo = 'mb-[0.4615em] text-[0.8125em] leading-none font-bold uppercase tracking-[0.05em] text-tinta-2'
  const claseFila = 'flex items-baseline justify-between gap-[1em] py-[0.3em] leading-[1.15]'
</script>

{#snippet fila(nombre: string, importe: string, testid?: string, fuerte = false, testidImporte?: string)}
  <div class="{claseFila} {fuerte ? 'font-bold' : ''}" data-testid={testid}>
    <span class="min-w-0 truncate">{nombre}</span>
    <span class="shrink-0 tabular-nums" data-testid={testidImporte}>{importe}</span>
  </div>
{/snippet}

{#snippet movimientos()}
  {#if resumen.movimientos.length > 0}
    <section class={claseBloque} aria-label="Detalle de movimientos">
      <h3 class={claseTitulo}>Detalle de movimientos</h3>
      {#each resumen.movimientos as m (m.id)}
        <div class={claseFila} data-testid="cierre-movimiento">
          <span class="min-w-0 truncate">
            <span class="text-tinta-2">{hora.format(new Date(m.fechaHora))}</span>
            {ROTULO_MOV[m.tipo]}{#if m.tipo === 'PAGO_PROVEEDOR' && m.proveedorNombre}: {m.proveedorNombre}{:else if m.concepto}: {m.concepto}{/if}
          </span>
          <span class="shrink-0 tabular-nums">{formatearPantalla(m.montoCentavos)}</span>
        </div>
      {/each}
    </section>
  {/if}
{/snippet}

<div class="flex flex-col gap-[0.875em]" data-testid="resumen-cierre">
  <div class="grid shrink-0 grid-cols-2 gap-[1em] {hayBloques || compacto ? '' : 'min-h-[20.5em]'}">
    <section class={claseTarjeta} aria-label="Ventas por medio">
      <h3 class={claseTitulo}>Ventas por medio</h3>
      {#each medios as v (v.medio)}
        {@render fila(v.nombre, formatearPantalla(v.montoCentavos), `cierre-medio-${v.nombre}`)}
      {/each}
      {@render fila(`Total vendido · ${textoVentas}`, formatearPantalla(totalVendido), 'cierre-total-vendido', true)}
    </section>

    <section class={claseTarjeta} aria-label={esperadoCentavos === null ? 'Movimientos del turno' : 'Efectivo en el cajón'}>
      <h3 class={claseTitulo}>{esperadoCentavos === null ? 'Movimientos del turno' : 'Efectivo en el cajón'}</h3>
      {@render fila('Fondo fijo', formatearPantalla(resumen.fondoFijoCentavos))}
      {#if esperadoCentavos !== null}
        {@render fila('Efectivo de ventas', formatearPantalla(efectivoVentas))}
      {/if}
      <!-- En el X (relevamiento §20.1) se ven siempre; en F2 y Z, solo si hubo (la tarjeta del Z no crece). -->
      {#if esperadoCentavos === null || resumen.cobrosCcEfectivoCentavos !== 0}
        {@render fila('Deudas cobradas', formatearPantalla(resumen.cobrosCcEfectivoCentavos))}
      {/if}
      {@render fila('Retiros', importeEgreso(resumen.retirosCentavos))}
      {@render fila('Pagos a proveedores', importeEgreso(resumen.pagosProveedorCentavos))}
      {@render fila('Ingresos', formatearPantalla(resumen.ingresosCentavos))}
      {#if resumen.gastosCentavos !== 0}
        {@render fila('Gastos', importeEgreso(resumen.gastosCentavos))}
      {/if}
      {#if esperadoCentavos === null || resumen.devolucionesEfectivoCentavos !== 0}
        {@render fila('Devoluciones en efectivo', importeEgreso(resumen.devolucionesEfectivoCentavos))}
      {/if}
      {#if esperadoCentavos !== null}
        {@render fila('Debería haber', formatearPantalla(esperadoCentavos), undefined, true, 'declaracion-esperado')}
      {/if}
    </section>
  </div>

  {@render entre?.()}

  <p class="shrink-0 text-[0.875em] text-tinta-2 {compacto ? 'leading-[1.05]' : ''}" data-testid="cierre-turno-datos">
    Abrió {fechaHora.format(new Date(resumen.apertura))} · Hasta {fechaHora.format(new Date(resumen.hasta))} · {resumen.operador}
  </p>

  <!-- Lienzo 00f4: los bloques de detalle van en columnas, para que entren sin quedar cortados contra el pie. -->
  <div class="grid shrink-0 grid-cols-[repeat(auto-fit,minmax(15em,1fr))] gap-[0.875em]">
  {#if (resumen.ventasPorCuenta?.length ?? 0) > 0}
    <section class={claseBloque} data-testid="cierre-ventas-por-cuenta" aria-label="Por cuenta de cobro">
      <h3 class={claseTitulo}>Por cuenta de cobro</h3>
      {#each resumen.ventasPorCuenta ?? [] as vc (vc.cuentaCobroId)}
        {@render fila(vc.cuentaNombre, formatearPantalla(vc.montoCentavos), 'cierre-cuenta-fila')}
      {/each}
    </section>
  {/if}

  {#if mostrarLotes && (resumen.lotesTarjeta?.length ?? 0) > 0}
    <section class={claseBloque} data-testid="cierre-lotes-tarjeta" aria-label="Lotes de tarjeta">
      <h3 class={claseTitulo}>Lotes de tarjeta</h3>
      {#each resumen.lotesTarjeta ?? [] as lt (`${lt.cuentaCobroId}:${lt.lote}`)}
        {@render fila(`${lt.cuentaNombre} · Lote ${lt.lote} (${lt.cantidadPagos})`, formatearPantalla(lt.esperadoCentavos), 'cierre-lote-fila')}
      {/each}
    </section>
  {/if}
    {#if extra === undefined}{@render movimientos()}{/if}
  </div>

  {@render extra?.()}

  {#if extra !== undefined}{@render movimientos()}{/if}
</div>
