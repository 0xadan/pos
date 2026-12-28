<script lang="ts">
  // Medio de pago del cobro (lienzo K-Efectivo): cinco botones pegados; el elegido en azul y con aria-pressed. El que
  // no se puede usar va con borde punteado y la palabra (sr-only, o a la vista «sin internet»); si tocarlo avisa qué
  // falta (sin cuenta, fiado apagado), sigue habilitado. No toman el foco (RN-15). Las teclas se ven con Alt.
  import type { ItemMedio } from '../../lib/listaMedios'
  import type { MedioPago } from '../../lib/cobro'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'
  // El espacio antes de un bloque se pierde al compilar: va como expresión.
  const ESPACIO = ' '

  interface Props {
    items: ItemMedio[]
    /** El QR con Mercado Pago no anda sin internet: se dice, pero se puede tocar (queda cargar a mano). */
    qrSinInternet?: boolean
    onTocar: (medio: MedioPago) => void
    testid?: string
  }
  const { items, qrSinInternet = false, onTocar, testid = 'cobro-selector' }: Props = $props()

  const ICONOS: Record<MedioPago, NombreIcono> = { EFECTIVO: 'efectivo', TRANSFERENCIA: 'transferencia', QR: 'qr', TARJETA: 'tarjeta', FIADO: 'fiado' }
</script>

<div role="group" aria-label="Medio de pago" class="flex shrink-0 pl-px" data-testid={testid}>
  {#each items as it (it.medio)}
    {@const sinRed = qrSinInternet && it.medio === 'QR'}
    {@const no = !it.elegido && (it.avisaAlTocar || sinRed || it.nota === 'Sin cuenta')}
    <button
      type="button"
      data-testid={it.testid}
      tabindex="-1"
      aria-pressed={it.elegido}
      disabled={it.deshabilitado && !it.avisaAlTocar}
      aria-disabled={it.avisaAlTocar ? 'true' : undefined}
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => onTocar(it.medio)}
      class="relative -ml-px inline-flex h-9.5 min-w-0 flex-auto cursor-pointer items-center justify-center gap-1.5 border px-2 text-control font-semibold whitespace-nowrap disabled:cursor-default disabled:opacity-45 {it.elegido
        ? 'z-1 border-azul bg-azul text-white'
        : no
          ? 'border-dashed border-borde-control bg-fondo text-tinta-suave'
          : 'border-borde-control bg-superficie text-tinta enabled:hover:bg-azul-muy-claro'}"
    >
      <Icono nombre={sinRed && !it.elegido ? 'sin-internet' : ICONOS[it.medio]} tamano={15} class="max-xl:hidden" />{it.etiqueta}{#if sinRed}{ESPACIO}· sin internet{/if}
      {#if it.nota}<span class="sr-only">{it.nota}</span>{/if}
      {#if it.atajo}<kbd class="tecla-alt">{it.atajo.replace('Alt+', '')}</kbd>{/if}
    </button>
  {/each}
</div>
