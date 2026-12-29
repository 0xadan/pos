<script lang="ts">
  // «Precios para revisar» de una compra recién guardada (lienzo Q-Detalle; HU-20, HU-12, RF-72). Una fila por producto
  // con alerta: casilla (tildada si el sugerido supera el precio de hoy), nombre, costo de antes → de ahora, precio de hoy,
  // sugerido (editable: arranca en el que calcula el backend) y margen de hoy → el que deja el precio escrito.
  // «Aplicar N precios» cambia
  // los tildados de una vez. Los que ya se aplicaron quedan marcados y no se vuelven a mandar; si falla, lo dice y no
  // cambia nada (el backend aplica todos o ninguno).
  import { mensajeError } from '../../lib/api'
  import type { ClienteCompras, RevisionCosto } from '../../lib/comprasApi'
  import { margenConPrecio, sugeridoSube, textoPrecioVigente } from '../../lib/costoVista'
  import { centavosAEntrada, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { entradaCanonica, importeVisible } from '../../lib/formProducto'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'

  interface Props {
    compraId: number
    comprasApi: Pick<ClienteCompras, 'aplicarPrecios'>
    alertas: RevisionCosto[]
    /** El nombre sale de los renglones de la compra, por `producto_id`. */
    nombreDe: (productoId: number) => string
    /** `producto_id` de los pesables: llevan «/kg». */
    pesables: number[]
    /** Productos con el precio ya aplicado antes (al volver a la compra): no se ofrecen de nuevo. */
    yaAplicados?: number[]
    alAplicados?: (productos: number[]) => void
    /** «Dejar los precios como están». */
    alDejar?: () => void
  }
  let { compraId, comprasApi, alertas, nombreDe, pesables, yaAplicados = [], alAplicados, alDejar }: Props = $props()

  const COLUMNAS: readonly ColumnaTabla[] = [
    { id: 'marca', titulo: 'Aplicar', ancho: 32, tituloOculto: true },
    { id: 'producto', titulo: 'Producto' },
    { id: 'costo', titulo: 'Costo', ancho: 150 },
    { id: 'hoy', titulo: 'Precio hoy', ancho: 90, derecha: true },
    { id: 'sugerido', titulo: 'Sugerido', ancho: 90, derecha: true },
    { id: 'margen', titulo: 'Margen', ancho: 124 },
  ]

  function inicial(r: RevisionCosto): string {
    const p = r.precioSugeridoCentavos
    return p === null ? '' : importeVisible(centavosAEntrada(p))
  }

  // svelte-ignore state_referenced_locally
  let tildados = $state<Record<number, boolean>>(Object.fromEntries(alertas.map((r) => [r.productoId, sugeridoSube(r)])))
  // svelte-ignore state_referenced_locally
  let textos = $state<Record<number, string>>(Object.fromEntries(alertas.map((r) => [r.productoId, inicial(r)])))
  let aplicando = $state(false)
  let aviso = $state<string | null>(null)
  let hecho = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let aplicados = $state<Record<number, boolean>>(Object.fromEntries(yaAplicados.map((p) => [p, true])))

  const elegidas = $derived(alertas.filter((r) => tildados[r.productoId] === true && aplicados[r.productoId] !== true))

  function precioDe(r: RevisionCosto): number | null {
    // Acepta los miles con punto, como se muestra («1.495»).
    const entrada = entradaCanonica((textos[r.productoId] ?? '').replace(/^\$\s*/, ''))
    return entrada === null ? null : parsearCentavos(entrada)
  }

  /** «21 %» en el par de → ; solo (sin sugerido), con un decimal: «31,6 %». */
  function porcentaje(pb: number, decimal = false): string {
    return `${String(Math.round(pb / (decimal ? 10 : 100)) / (decimal ? 10 : 1)).replace('.', ',')} %`
  }

  async function aplicar(): Promise<void> {
    if (aplicando || elegidas.length === 0) return
    const precios: { productoId: number; precioCentavos: number }[] = []
    for (const r of elegidas) {
      const p = precioDe(r)
      if (p === null || p === 0) {
        aviso = `Revisá el precio de ${nombreDe(r.productoId)}.`
        return
      }
      precios.push({ productoId: r.productoId, precioCentavos: p })
    }
    aplicando = true
    aviso = null
    hecho = null
    try {
      const { cambiados } = await comprasApi.aplicarPrecios(compraId, precios)
      for (const p of precios) aplicados[p.productoId] = true
      alAplicados?.(precios.map((p) => p.productoId))
      hecho = cambiados === 1 ? 'Se cambió 1 precio.' : `Se cambiaron ${cambiados} precios.`
    } catch (e) {
      aviso = mensajeError(e)
    } finally {
      aplicando = false
    }
  }
</script>

<section class="flex shrink-0 flex-col gap-2.5 text-texto" data-testid="alertas-costo" aria-label="Precios de venta para revisar">
  <h3 class="m-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Precios para revisar · {alertas.length}</h3>
  {#if aviso}
    <Aviso tipo="error" titulo={aviso} rol="alert" testid="aplicar-precios-aviso" onCerrar={() => (aviso = null)} />
  {/if}
  {#if hecho}
    <Aviso tipo="listo" titulo={hecho} testid="aplicar-precios-hecho" onCerrar={() => (hecho = null)} />
  {/if}
  <Tabla
    class="[&_table]:min-w-170 [&_tbody_tr]:h-10"
    columnas={COLUMNAS}
    filas={alertas}
    clave={(r) => r.productoId}
    etiqueta="Precios para revisar"
    testidFila={() => 'alerta-costo'}
  >
    {#snippet celda(r, col)}
      {@const pesable = pesables.includes(r.productoId)}
      {@const kg = pesable ? '/kg' : ''}
      {#if col.id === 'marca'}
        <Casilla etiqueta="Aplicar precio nuevo de {nombreDe(r.productoId)}" bind:checked={tildados[r.productoId]} disabled={aplicados[r.productoId] === true} />
      {:else if col.id === 'producto'}
        <span class="flex min-w-0 items-center gap-2">
          <span class="truncate" data-testid="alerta-nombre">{nombreDe(r.productoId)}</span>
          {#if aplicados[r.productoId] === true}<Estado tono="listo" texto="Precio cambiado" testid="alerta-aplicado" />{/if}
        </span>
      {:else if col.id === 'costo'}
        <span data-testid="alerta-detalle">
          {#if r.costoAnteriorCentavos === r.costoNuevoCentavos}
            {formatearPantalla(r.costoNuevoCentavos)}{kg} (igual)
          {:else}
            {formatearPantalla(r.costoAnteriorCentavos)}{kg} → {formatearPantalla(r.costoNuevoCentavos)}{kg}
          {/if}
        </span>
      {:else if col.id === 'hoy'}
        {textoPrecioVigente(r, pesable)}
      {:else if col.id === 'sugerido'}
        <label class="flex h-7 items-center gap-0.5 rounded-control border border-borde-control px-1.5 font-bold {aplicados[r.productoId] === true ? 'bg-fondo' : 'bg-superficie'}">
          <span aria-hidden="true">$</span>
          <input
            inputmode="decimal"
            class="w-full min-w-0 border-0 bg-transparent p-0 text-right font-bold"
            aria-label="Precio nuevo de {nombreDe(r.productoId)}"
            data-testid="alerta-precio"
            placeholder="—"
            oninput={() => (tildados[r.productoId] = true)}
            bind:value={textos[r.productoId]}
            disabled={aplicados[r.productoId] === true}
          />
        </label>
      {:else}
        {@const nuevo = margenConPrecio(r, precioDe(r))}
        <span data-testid="alerta-margen">
          {#if r.precioSugeridoCentavos === null && nuevo === null}
            {r.margenActualPb === null ? '—' : porcentaje(r.margenActualPb, true)}
          {:else}
            {r.margenActualPb === null ? '—' : porcentaje(r.margenActualPb)} → {nuevo === null ? '—' : porcentaje(nuevo)}
          {/if}
        </span>
      {/if}
    {/snippet}
  </Tabla>
  <div class="flex flex-wrap items-center gap-2">
    <p class="m-0 text-detalle text-tinta-suave">Se aplican todos los marcados o ninguno. Van a la cola de etiquetas.</p>
    <span class="flex-1"></span>
    {#if alDejar}<Boton tamano="encabezado" data-testid="dejar-precios" onclick={alDejar}>Dejar los precios como están</Boton>{/if}
    <Boton variante="principal" tamano="encabezado" icono="listo" data-testid="aplicar-precios" disabled={aplicando || elegidas.length === 0} onclick={() => void aplicar()}>
      {elegidas.length === 0 ? 'Aplicar precios' : elegidas.length === 1 ? 'Aplicar 1 precio' : `Aplicar ${elegidas.length} precios`}
    </Boton>
  </div>
</section>
