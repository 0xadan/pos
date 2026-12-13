<script lang="ts">
  // Panel del fiado (T-DIS-03, tanda 4): tarjeta del cliente y tres cifras (Debe hoy / Esta compra / Va a deber).
  // Solo presentación: las cifras salen de lib/cifrasFiado (centavos enteros, mismo «supera» que la validación)
  // y el backend valida igual. Sin botón «Cambiar» cliente (decisión del Dueño); el cliente se cambia con W.
  import { cifrasFiado } from '../../lib/cifrasFiado'
  import { formatearPantalla } from '../../lib/dinero'
  import CabeceraMedio from './CabeceraMedio.svelte'
  import CampoMontoMedio from './CampoMontoMedio.svelte'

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
  const caja = 'rounded-[0.75em] bg-fondo px-[1em] py-[0.875em]'
</script>

<div class="flex flex-col gap-[0.875em]" data-testid="cobro-fiado">
  <CabeceraMedio titulo="Fiado" {enMixto} {enviando} {onQuitar} />

  {#if cliente && cifras}
    <div class="flex items-center gap-[1em] rounded-[0.75em] border-[0.15625em] border-foco bg-seleccion py-[1em] pl-[1.25em] pr-[1em]" data-testid="cobro-fiado-cliente">
      <div class="flex h-[3em] w-[3em] flex-none items-center justify-center rounded-full bg-foco font-extrabold text-white" aria-hidden="true">{iniciales}</div>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[1.25em] font-bold text-tinta">{cliente.nombre}</div>
        <div class="text-[0.875em] text-tinta-2">Límite de fiado: {cifras.sinTope ? 'Sin tope' : formatearPantalla(cliente.limiteCentavos)}</div>
      </div>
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
    <div class="rounded-[0.75em] border border-error-borde bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" data-testid="cobro-alerta-limite">
      Supera el límite de fiado. Al confirmar se pedirá el PIN del Dueño.
    </div>
  {:else if cifras && cifras.leQuedanCentavos !== null}
    <div class="rounded-[0.75em] bg-exito-fondo px-[1em] py-[0.75em] text-exito-texto" data-testid="cobro-fiado-dentro">
      <b>✓ Dentro del límite.</b> Le quedan <span class="tabular-nums">{formatearPantalla(cifras.leQuedanCentavos)}</span>.
    </div>
  {:else if cifras?.sinTope}
    <div class="rounded-[0.75em] bg-fondo px-[1em] py-[0.75em] text-tinta-2" data-testid="cobro-fiado-sin-tope"><b>Sin tope</b> de fiado para este cliente.</div>
  {/if}
</div>
