<script lang="ts">
  // «Pagar solo una parte» del cobro mixto (RF-06; lienzo «Todas las pantallas y flujos», CobroQR,
  // CobroTransferencia, CobroTarjetaPoint): botón punteado chico al lado del importe a cobrar que abre un menú con
  // los otros medios (ADR 0028 ≥ 44 px por opción). Tocar fuera lo cierra. Solo presentación; no roba el foco
  // (RN-15).
  import type { MedioPago } from '../../lib/cobro'
  import { etiquetaSumar, testidSumar } from '../../lib/tramosCobro'

  interface Props {
    medios: MedioPago[]
    enviando: boolean
    fiadoEnabled: boolean
    onSumar: (m: MedioPago) => void
    /** En el pie el menú abre hacia arriba. */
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
  <div class="relative shrink-0" bind:this={raiz}>
    <button
      type="button"
      tabindex="-1"
      aria-expanded={abierto}
      aria-haspopup="true"
      title="Si paga una parte con otro medio, cambiá el importe"
      disabled={enviando}
      onmousedown={sinFoco}
      onclick={() => (abierto = !abierto)}
      data-testid="boton-pagar-una-parte"
      class="flex h-[2.9334em] items-center whitespace-nowrap rounded-[0.6em] border border-dashed border-borde-fuerte bg-suave px-[0.8em] text-[0.9375em] font-semibold text-tinta hover:bg-fondo disabled:opacity-60"
    >
      Pagar solo una parte
    </button>
    {#if abierto}
      <div
        class="absolute {enPie ? 'bottom-[calc(100%+0.5em)] left-0' : 'top-[calc(100%+0.5em)] right-0'} z-10 flex min-w-[16.25em] flex-col gap-[0.5em] rounded-[0.75em] border border-borde bg-white p-[0.5em] shadow-modal"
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
