<script lang="ts">
  // «Quedan afuera solos» de una oferta por categoría (láminas P-Oferta-categoria-*; RN-31, CP-135, T-NUE-159): cada
  // producto con su motivo y su cuenta, con desplazamiento propio y el encabezado fijo. «Sumarlo» lo pide la ficha;
  // acá solo va el estado del botón y el error de su renglón.
  import { tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { formatearConMenos, formatearPantalla } from '../../lib/dinero'
  import type { Participantes, ProductoAfuera } from '../../lib/ofertasApi'
  import { textoGanasEscalon, textoMargenPb } from '../../lib/ofertasVista'
  import { focoTrasSumar, puedeSumarse, textoCuentaAfuera,textoFechaSalida, textoMotivo } from '../../lib/participantesOferta'
  import Boton from '../base/Boton.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'

  interface Props {
    participantes: Participantes
    descuentoPb: number
    /** Con la oferta vigente y sin cambios: si no, no hay «Sumarlo». */
    sumable: boolean
    /** Un borrador no tiene fechas de salida. */
    conFechas: boolean
    /** Suma el producto; si falla, tira el error para dejarlo en su renglón. */
    alSumar: (productoId: number) => Promise<void>
  }
  let { participantes, descuentoPb, sumable, conFechas, alSumar }: Props = $props()

  let sumando = $state<number | null>(null)
  let error = $state<{ productoId: number; mensaje: string } | null>(null)
  let lista = $state<HTMLElement>()
  let encabezado = $state<HTMLElement>()

  /** Lo que el backend explica de por qué no entró; cualquier otra falla se reintenta. */
  const CON_MENSAJE = ['no_cumple', 'transicion_invalida', 'no_existe']

  async function sumar(productoId: number): Promise<void> {
    if (sumando !== null) return
    sumando = productoId
    error = null
    let falla: unknown = null
    try {
      await alSumar(productoId)
    } catch (e) {
      falla = e
      error = { productoId, mensaje: e instanceof ErrorApi && CON_MENSAJE.includes(e.codigo) ? e.message : 'Algo falló. Probá de nuevo.' }
    }
    sumando = null
    await tick()
    // Nunca al «Sumarlo» de al lado: un Enter repetido sumaría otro producto.
    if (focoTrasSumar(falla) === 'encabezado') encabezado?.focus()
    else lista?.querySelector<HTMLElement>(`[data-producto-id="${productoId}"] button`)?.focus()
  }

  function tono(a: ProductoAfuera): TonoEstado {
    if (puedeSumarse(a)) return 'info'
    return a.motivo === 'NO_LLEGA_AL_MARGEN' || a.motivo === 'NO_CUBRE_COMISION' ? 'error' : 'apagado'
  }
</script>

<div class="flex min-h-48 flex-1 flex-col gap-2.5">
  <h3 bind:this={encabezado} tabindex="-1" class="m-0 flex h-6 shrink-0 items-end justify-between gap-3 border-b border-linea pb-1 text-detalle font-bold text-azul">
    Quedan afuera solos<span class="font-medium whitespace-nowrap text-tinta-suave" data-testid="participantes-cuenta">{textoCuentaAfuera(participantes, !sumable)}</span>
  </h3>
  <div bind:this={lista} class="min-h-0 overflow-y-auto rounded-control border border-linea text-control" role="table" aria-label="Quedan afuera">
    <div role="row" class="sobre-azul sticky top-0 z-10 flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold whitespace-nowrap text-white">
      <span role="columnheader" class="min-w-0 flex-1 truncate">Producto y motivo</span>
      <span role="columnheader" class="w-17.5 shrink-0 text-right">Precio</span>
      <span role="columnheader" class="w-20 shrink-0 text-right">Con el {textoMargenPb(descuentoPb)}</span>
      <span role="columnheader" class="w-23 shrink-0 text-right">Costo</span>
      <span role="columnheader" class="w-33.5 shrink-0 text-right">Quedaría</span>
      <span role="columnheader" class="w-21.5 shrink-0"><span class="sr-only">Sumarlo</span></span>
    </div>
    {#each participantes.afuera as a (a.productoId)}
      {@const fecha = conFechas ? textoFechaSalida(a) : null}
      <div role="row" class="flex min-h-11.5 flex-wrap items-center gap-x-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0" data-testid="participante-afuera" data-producto-id={a.productoId}>
        <span role="cell" class="flex min-w-0 flex-1 flex-col items-start">
          <span class="max-w-full truncate" title={a.nombre}>{a.nombre}{a.porKilo ? ', el kilo' : ''}</span>
          <Estado tono={tono(a)} texto={textoMotivo(a)} testid="participante-motivo" />
        </span>
        <span role="cell" class="num w-17.5 shrink-0 text-right">{formatearPantalla(a.precioCentavos)}</span>
        <span role="cell" class="num w-20 shrink-0 text-right font-bold">{formatearPantalla(a.precioOfertaCentavos)}</span>
        <span role="cell" class="num flex w-23 shrink-0 flex-col items-end">
          {a.costoCentavos === null ? '—' : formatearPantalla(a.costoCentavos)}
          {#if a.costoEstimado && a.costoCentavos !== null}
            <span class="text-minimo text-tinta-suave">estimado</span>
          {:else if fecha !== null}
            <span class="text-minimo whitespace-nowrap text-atencion">{fecha}</span>
          {/if}
        </span>
        <span role="cell" class="num flex w-33.5 shrink-0 flex-col items-end whitespace-nowrap">
          {a.margenCentavos === null || a.costoEstimado ? '—' : textoGanasEscalon(a.margenCentavos, a.margenPb)}
          {#if a.motivo === 'NO_CUBRE_COMISION' && a.conComisionCentavos !== null}
            <span class="text-minimo text-error">comisión: {formatearConMenos(a.conComisionCentavos)}</span>
          {/if}
        </span>
        <span role="cell" class="flex w-21.5 shrink-0">
          {#if sumable && puedeSumarse(a)}
            <Boton tamano="renglon" disabled={sumando !== null} data-testid="participante-sumar" aria-label="Sumarlo: {a.nombre}" onclick={() => void sumar(a.productoId)}>Sumarlo</Boton>
          {/if}
        </span>
        {#if error?.productoId === a.productoId}<ErrorCampo class="w-full py-0.5" data-testid="participante-error">{error.mensaje}</ErrorCampo>{/if}
      </div>
    {:else}
      <p class="m-0 px-3 py-3 text-tinta-suave">Ninguno.</p>
    {/each}
  </div>
</div>
