<script lang="ts">
  // «Precios de venta para revisar» de una compra recién guardada (lienzo 64be, GestCompraGuardada; HU-20, HU-12, RF-72).
  // Una fila por producto con alerta: casilla (tildada), nombre con «Subió X%» o «Margen bajo», «Costo … · antes …»,
  // el precio de hoy → y el precio nuevo editable (arranca en el sugerido por el backend; la pantalla no calcula
  // porcentajes: «Subió X%» sale de `variacion_pb`). «Aplicar N precios» cambia los tildados de una vez.
  // Los que ya se aplicaron quedan marcados «✓ Precio cambiado» y no se vuelven a mandar; si falla, lo dice y no cambia
  // nada (el backend aplica todos o ninguno).
  import { textoVariacion } from '../../lib/boletaVista'
  import type { RevisionCosto } from '../../lib/comprasApi'
  import { textoCostoAlerta, textoPrecioVigente } from '../../lib/costoVista'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import type { ClienteCompras } from '../../lib/comprasApi'
  import { mensajeError } from './errores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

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
  }
  let { compraId, comprasApi, alertas, nombreDe, pesables, yaAplicados = [], alAplicados }: Props = $props()

  const CHIP = 'inline-flex flex-none rounded-[0.5714em] bg-aviso-fondo px-[0.6154em] py-[0.1538em] align-[0.15em] text-[0.8125em] font-bold whitespace-nowrap text-aviso-texto'

  function inicial(r: RevisionCosto): string {
    const p = r.precioSugeridoCentavos ?? r.precioVigenteCentavos
    return p === null ? '' : centavosAEntrada(p)
  }

  // svelte-ignore state_referenced_locally
  let tildados = $state<Record<number, boolean>>(Object.fromEntries(alertas.map((r) => [r.productoId, true])))
  // svelte-ignore state_referenced_locally
  let textos = $state<Record<number, string>>(Object.fromEntries(alertas.map((r) => [r.productoId, inicial(r)])))
  let aplicando = $state(false)
  let aviso = $state<string | null>(null)
  let hecho = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let aplicados = $state<Record<number, boolean>>(Object.fromEntries(yaAplicados.map((p) => [p, true])))

  const elegidas = $derived(alertas.filter((r) => tildados[r.productoId] === true && aplicados[r.productoId] !== true))

  function precioDe(r: RevisionCosto): number | null {
    return parsearCentavos((textos[r.productoId] ?? '').replace(/^\$\s*/, ''))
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

<section class="flex shrink-0 flex-col gap-[0.625em]" data-testid="alertas-costo" aria-label="Precios de venta para revisar">
  <div class="flex items-center justify-between gap-[0.75em]">
    <div class="etiqueta-campo m-0">Precios de venta para revisar · {alertas.length}</div>
    <button type="button" class="boton-gestion-primario" data-testid="aplicar-precios" disabled={aplicando || elegidas.length === 0} onclick={() => void aplicar()}>
      {elegidas.length === 1 ? 'Aplicar 1 precio' : `Aplicar ${elegidas.length} precios`}
    </button>
  </div>
  {#if aviso}
    <AvisoGestion tono="error" texto={aviso} testid="aplicar-precios-aviso" onCerrar={() => (aviso = null)} />
  {/if}
  {#if hecho}
    <AvisoGestion tono="exito" texto={hecho} testid="aplicar-precios-hecho" onCerrar={() => (hecho = null)} />
  {/if}
  {#each alertas as r (r.productoId)}
    {@const variacion = r.alertaCosto ? textoVariacion(r.variacionPb) : null}
    {@const pesable = pesables.includes(r.productoId)}
    <div class="flex shrink-0 items-center gap-[0.875em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.375em] leading-[normal]" data-testid="alerta-costo">
      <label class="flex size-[2.75em] flex-none cursor-pointer items-center justify-center">
        <input type="checkbox" class="casilla-marca m-0 size-[1.5em]" aria-label="Aplicar precio nuevo de {nombreDe(r.productoId)}" bind:checked={tildados[r.productoId]} disabled={aplicados[r.productoId] === true} />
      </label>
      <span class="flex min-w-0 flex-1 flex-col gap-[0.125em]">
        <span class="truncate text-[1.125em] font-bold">
          <span data-testid="alerta-nombre">{nombreDe(r.productoId)}</span>
          {#if variacion !== null}<span class={CHIP} data-testid="alerta-variacion">{variacion}</span>{/if}
          {#if r.margenBajo}<span class={CHIP} data-testid="alerta-margen-bajo">Margen bajo</span>{/if}
        </span>
        <span class="truncate text-[0.9375em] text-tinta-2 tabular-nums" data-testid="alerta-detalle">{textoCostoAlerta(r, pesable)}</span>
      </span>
      <span class="flex-none text-[0.9375em] whitespace-nowrap text-tinta-2 tabular-nums">{textoPrecioVigente(r, pesable)} →</span>
      <input
        inputmode="decimal"
        class="h-[3em] w-[8.125em] flex-none rounded-[0.625em] border-2 border-marca bg-superficie px-[0.75em] text-right text-[1.25em] font-extrabold tabular-nums"
        aria-label="Precio nuevo de {nombreDe(r.productoId)}"
        data-testid="alerta-precio"
        bind:value={textos[r.productoId]}
        disabled={aplicados[r.productoId] === true}
      />
      {#if aplicados[r.productoId] === true}
        <span class="flex-none text-[0.9375em] font-bold whitespace-nowrap text-exito" data-testid="alerta-aplicado">✓ Precio cambiado</span>
      {/if}
    </div>
  {/each}
</section>
