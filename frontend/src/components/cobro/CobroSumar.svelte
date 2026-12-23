<script lang="ts">
  // «Pagar solo una parte» / «Agregar otro pago» del cobro en partes (RF-06): botón punteado que abre la lista de los
  // otros medios. Tocar fuera la cierra. No roba el foco (RN-15).
  import type { MedioPago } from '../../lib/cobro'
  import { etiquetaSumar, testidSumar } from '../../lib/tramosCobro'
  import Boton from '../base/Boton.svelte'

  interface Props {
    medios: MedioPago[]
    enviando: boolean
    fiadoEnabled: boolean
    onSumar: (m: MedioPago) => void
    texto?: string
    /** Ocupa todo el ancho (columna de partes). */
    ancho?: boolean
  }
  const { medios, enviando, fiadoEnabled, onSumar, texto = 'Pagar solo una parte', ancho = false }: Props = $props()
  let abierto = $state(false)
  let raiz: HTMLDivElement | undefined = $state()

  function alTocarFuera(ev: PointerEvent): void {
    if (abierto && raiz && ev.target instanceof Node && !raiz.contains(ev.target)) abierto = false
  }
</script>

<svelte:window onpointerdown={alTocarFuera} />

{#if medios.length > 0}
  <div class="relative flex shrink-0 flex-col" bind:this={raiz}>
    <Boton
      variante="punteado"
      tamano={ancho ? 'codigo' : 'normal'}
      icono="mas"
      sinFoco
      class={ancho ? 'h-11!' : ''}
      aria-expanded={abierto}
      aria-haspopup="true"
      disabled={enviando}
      onclick={() => (abierto = !abierto)}
      data-testid="boton-pagar-una-parte">{texto}</Boton
    >
    {#if abierto}
      <div class="absolute top-full left-0 z-10 mt-1 flex min-w-60 flex-col gap-1 rounded-bloque border border-borde-control bg-superficie p-1.5" data-testid="menu-sumar-medio">
        {#each medios as m (m)}
          <Boton
            tamano="codigo"
            sinFoco
            data-testid={testidSumar(m)}
            disabled={enviando || (m === 'FIADO' && !fiadoEnabled)}
            onclick={() => {
              abierto = false
              onSumar(m)
            }}>{etiquetaSumar(m)}</Boton
          >
        {/each}
      </div>
    {/if}
  </div>
{/if}
