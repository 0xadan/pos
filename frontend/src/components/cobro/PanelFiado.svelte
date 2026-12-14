<script lang="ts">
  // Panel del fiado (T-DIS-03, tanda 4): tarjeta del cliente y tres cifras (Debe hoy / Esta compra / Va a deber).
  // Solo presentación: las cifras salen de lib/cifrasFiado (centavos enteros, mismo «supera» que la validación)
  // y el backend valida igual. T-DIS-05 (tanda 6): como el lienzo CobroFiado (rótulo «Cliente», «Límite $X» y
  // botón «Cambiar», que abre «Asignar cliente» por la acción que pone la caja en el contexto; en mixto no va).
  import { cifrasFiado } from '../../lib/cifrasFiado'
  import { formatearPantalla } from '../../lib/dinero'
  import CampoMontoMedio from './CampoMontoMedio.svelte'
  import { tomarCambiarClienteFiado } from './contextoFiado'

  interface Props {
    tramoId: number | string
    cliente: { nombre: string; saldoCentavos: number; limiteCentavos: number } | null
    /** Monto fiado del tramo en centavos (null si el campo todavía no es válido). */
    montoCentavos: number | null
    /** Monto del tramo como texto (solo en mixto). */
    monto: string
    enMixto: boolean
    enviando: boolean
    onMontoInput: (ev: Event) => void
    onQuitar: () => void
  }
  const { tramoId, cliente, montoCentavos, monto, enMixto, enviando, onMontoInput, onQuitar }: Props = $props()

  const cifras = $derived(cliente === null ? null : cifrasFiado(cliente, montoCentavos ?? 0))
  const iniciales = $derived(
    (cliente?.nombre ?? '')
      .split(/\s+/)
      .filter((p) => p !== '')
      .slice(0, 2)
      .map((p) => Array.from(p)[0].toUpperCase())
      .join(''),
  )
  const cambiarCliente = tomarCambiarClienteFiado()
  const caja = 'rounded-[0.75em] bg-fondo px-[1em] py-[0.875em]'
  // Bandas de 15 px (lienzo): padding 12/16 px y separación 10 px, en em del propio texto.
  const banda = 'flex items-center gap-[0.6667em] rounded-[0.8em] px-[1.0667em] py-[0.8em] text-[0.9375em]'
</script>

<div class="flex flex-col gap-[0.875em] leading-[normal]" data-testid="cobro-fiado">
  <div class="flex items-center justify-between">
    <span class="text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">Cliente</span>
    {#if enMixto}
      <button
        type="button"
        tabindex="-1"
        disabled={enviando}
        onmousedown={(ev) => ev.preventDefault()}
        onclick={onQuitar}
        class="inline-flex h-[3em] items-center px-[1em] text-[1em] font-medium text-tinta-2 underline hover:text-tinta"
      >
        Quitar
      </button>
    {/if}
  </div>

  {#if cliente && cifras}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border-[0.15625em] border-foco bg-seleccion py-[1em] pl-[1.25em] pr-[1em]" data-testid="cobro-fiado-cliente">
      <div class="flex h-[3em] w-[3em] flex-none items-center justify-center rounded-full bg-foco font-extrabold text-white" aria-hidden="true">{iniciales}</div>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[1.25em] font-bold text-tinta">{cliente.nombre}</div>
        <div class="text-[0.875em] tabular-nums text-tinta-2">{cifras.sinTope ? 'Sin tope' : `Límite ${formatearPantalla(cliente.limiteCentavos)}`}</div>
      </div>
      {#if cambiarCliente && !enMixto}
        <button
          type="button"
          tabindex="-1"
          disabled={enviando}
          onmousedown={(ev) => ev.preventDefault()}
          onclick={cambiarCliente}
          class="h-[3em] flex-none rounded-[0.625em] border border-borde bg-white px-[1em] text-[1em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
        >
          Cambiar
        </button>
      {/if}
    </div>

    <dl class="grid grid-cols-3 gap-[0.5em]">
      <div class={caja}>
        <dt class="text-[0.875em] text-tinta-2">Debe hoy</dt>
        <dd class="text-[1.625em] font-extrabold tabular-nums text-tinta" data-testid="cobro-fiado-debe-hoy">{formatearPantalla(cifras.debeHoyCentavos)}</dd>
      </div>
      <div class={caja}>
        <dt class="text-[0.875em] text-tinta-2">Esta compra</dt>
        <dd class="text-[1.625em] font-extrabold tabular-nums text-tinta" data-testid="cobro-fiado-esta-compra">+ {formatearPantalla(cifras.estaCompraCentavos)}</dd>
      </div>
      <div class="rounded-[0.75em] px-[1em] py-[0.875em] {cifras.supera ? 'bg-error-fondo' : 'bg-aviso-fondo'}">
        <dt class="text-[0.875em] {cifras.supera ? 'text-error-texto' : 'text-aviso-texto'}">Va a deber</dt>
        <dd class="text-[1.625em] font-extrabold tabular-nums {cifras.supera ? 'text-error-texto' : 'text-aviso-texto'}" data-testid="cobro-fiado-va-a-deber">{formatearPantalla(cifras.vaADeberCentavos)}</dd>
      </div>
    </dl>
  {/if}

  {#if enMixto}
    <CampoMontoMedio id="cobro-monto-fiado-{tramoId}" etiqueta="Monto fiado" valor={monto} onInput={onMontoInput} />
  {/if}

  {#if cifras?.supera}
    <div class="{banda} border border-error-borde bg-error-fondo font-semibold text-error-texto" data-testid="cobro-alerta-limite">
      Supera el límite de fiado. Al confirmar se pedirá el PIN del Dueño.
    </div>
  {:else if cifras && cifras.leQuedanCentavos !== null}
    <div class="{banda} bg-exito-fondo text-exito-texto" data-testid="cobro-fiado-dentro">
      <b>✓ Dentro del límite.</b> <span class="tabular-nums">Le quedan {formatearPantalla(cifras.leQuedanCentavos)}.</span>
    </div>
  {:else if cifras?.sinTope}
    <div class="{banda} bg-fondo text-tinta-2" data-testid="cobro-fiado-sin-tope"><span><b>Sin tope</b> de fiado para este cliente.</span></div>
  {/if}
</div>
