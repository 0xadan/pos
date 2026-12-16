<script lang="ts">
  // «+ Pagar una parte con otro medio» del cobro mixto (RF-06; T-DIS-03 tanda 5, T-DIS-05 tanda 6): un solo
  // botón punteado (como el lienzo) que abre un menú flotante hacia arriba, sin achicar la lista de medios
  // (relevamiento 16.4, ADR 0028 ≥ 44 px). Tocar fuera lo cierra. Solo presentación; no roba el foco (RN-15).
  import type { MedioPago } from '../../lib/cobro'
  import { etiquetaSumar, testidSumar } from '../../lib/tramosCobro'

  interface Props {
    medios: MedioPago[]
    enviando: boolean
    fiadoEnabled: boolean
    onSumar: (m: MedioPago) => void
    /** En el pie (cuando la columna izquierda muestra «Ya pagado / Falta»): ancho propio. */
    enPie?: boolean
  }
  const { medios, enviando, fiadoEnabled, onSumar, enPie = false }: Props = $props()
  let abierto = $state(false)
  let raiz: HTMLDivElement | undefined = $state()
  const sinFoco = (ev: MouseEvent) => ev.preventDefault()

  function alTocarFuera(ev: PointerEvent): void {
    if (abierto && raiz && ev.target instanceof Node && !raiz.contains(ev.target)) abierto = false
  }
</script>

<svelte:window onpointerdown={alTocarFuera} />

{#if medios.length > 0}
  <div class="relative {enPie ? 'shrink-0' : ''}" bind:this={raiz}>
    <button
      type="button"
      tabindex="-1"
      aria-expanded={abierto}
      aria-haspopup="true"
      disabled={enviando}
      onmousedown={sinFoco}
      onclick={() => (abierto = !abierto)}
      class="h-[3.2em] rounded-[0.667em] border border-dashed border-borde-fuerte bg-white text-[0.9375em] font-semibold text-tinta-suave hover:bg-fondo disabled:opacity-60 {enPie ? 'max-w-[11em] px-[0.8em] leading-tight' : 'w-full whitespace-nowrap px-[0.4em]'}"
    >
      + Pagar una parte con otro medio
    </button>
    {#if abierto}
      <div
        class="absolute z-10 flex flex-col gap-[0.5em] rounded-[0.75em] border border-borde bg-white p-[0.5em] shadow-modal {enPie ? 'bottom-[calc(100%+0.5em)] left-0 min-w-[16.25em]' : 'bottom-0 left-[calc(100%+0.5em)] w-full'}"
        data-testid="menu-sumar-medio"
      >
        {#each medios as m (m)}
          <button
            type="button"
            data-testid={testidSumar(m)}
            tabindex="-1"
            disabled={enviando || (m === 'FIADO' && !fiadoEnabled)}
            onmousedown={sinFoco}
            onclick={() => { abierto = false; onSumar(m) }}
            class="h-[3em] rounded-[0.625em] border border-borde bg-white px-[0.75em] text-left text-[1em] font-semibold text-tinta hover:bg-fondo disabled:opacity-50"
          >
            {etiquetaSumar(m)}
          </button>
        {/each}
      </div>
    {/if}
  </div>
{/if}
