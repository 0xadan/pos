<script lang="ts">
  // Tarjeta de Facturación pendiente (T-DIS-06 carril D; lienzo FacturacionPendiente, boceto PendienteEventos):
  // relleno 16×18, radio 12, blanca con borde, separación 16. Círculo de 40 px con el símbolo (900, 18 px, blanco
  // sobre el color de la familia: nunca solo el color), título 18/700, frase 15 del color del estado y, si hay,
  // una línea de datos 14 tinta-2. A la derecha, los botones de 48 (`.boton-gestion`). `detalle` se despliega
  // debajo, alineado con el texto (Ver detalle).
  import type { Snippet } from 'svelte'
  import type { EstadoTarjetaPendiente } from '../../lib/pendientes'

  interface Props {
    estado: EstadoTarjetaPendiente
    simbolo: string
    titulo: string
    /** Segunda línea (15 px). `tonoFrase`: del color del estado (comprobantes) o tinta-2 (eventos). */
    frase?: string
    tonoFrase?: 'estado' | 'neutro'
    testidFrase?: string
    /** Tercera línea (14 px tinta-2). */
    datos?: string
    acciones?: Snippet
    detalle?: Snippet
    /** El detalle se ve (Ver detalle). */
    detalleAbierto?: boolean
    testid?: string
    /** La que pidió la ruta (`#/facturacion-pendiente/<id>`): borde de foco. */
    elegida?: boolean
  }
  let { estado, simbolo, titulo, frase, tonoFrase = 'estado', testidFrase, datos, acciones, detalle, detalleAbierto = false, testid, elegida = false }: Props = $props()

  const CIRCULO: Record<EstadoTarjetaPendiente, string> = { aviso: 'bg-aviso', error: 'bg-error', info: 'bg-foco' }
  const FRASE: Record<EstadoTarjetaPendiente, string> = { aviso: 'text-aviso-texto', error: 'text-error-texto', info: 'text-info-texto' }
</script>

<li class="flex shrink-0 flex-col rounded-[0.75em] border {elegida ? 'border-foco ring-2 ring-foco' : 'border-borde'} bg-superficie px-[1.125em] py-[1em] leading-[normal]" data-testid={testid} data-estado={estado} data-elegida={elegida ? 'true' : undefined}>
  <div class="flex items-center gap-[1em]">
    <span
      aria-hidden="true"
      class="flex size-[2.2222em] shrink-0 items-center justify-center rounded-full text-[1.125em] font-black text-white {CIRCULO[estado]}"
      >{simbolo}</span
    >
    <div class="min-w-0 flex-1">
      <p class="m-0 text-[1.125em] font-bold tabular-nums">{titulo}</p>
      {#if frase}<p class="m-0 text-[0.9375em] {tonoFrase === 'estado' ? FRASE[estado] : 'text-tinta-2'}" data-testid={testidFrase}>{frase}</p>{/if}
      {#if datos}<p class="m-0 mt-[0.1429em] text-[0.875em] text-tinta-2 tabular-nums">{datos}</p>{/if}
    </div>
    {#if acciones}<div class="flex shrink-0 flex-wrap items-center justify-end gap-[1em]">{@render acciones()}</div>{/if}
  </div>
  {#if detalle && detalleAbierto}
    <div class="mt-[0.75em] pl-[3.5em]">{@render detalle()}</div>
  {/if}
</li>
