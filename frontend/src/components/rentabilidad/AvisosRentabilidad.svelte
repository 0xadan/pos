<script lang="ts">
  // Caja ámbar de avisos de comisión (RN-26; dibujo RentabilidadAvisos, guía §3.9): un renglón por `mensaje` del
  // backend y «Cargar comisiones», que lleva a Configuración › Cuentas de cobro. Igual en el mapa.
  import type { AvisoComision } from '../../lib/rentabilidadApi'

  interface Props {
    avisos: readonly AvisoComision[]
    onCargarComisiones: () => void
  }
  let { avisos, onCargarComisiones }: Props = $props()
</script>

{#if avisos.length > 0}
  <div
    role="status"
    class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-aviso-borde bg-aviso-fondo px-[0.875em] py-[0.625em] leading-[normal] text-aviso-texto"
    data-testid="rent-avisos"
  >
    <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-aviso font-black text-white">!</span>
    <div class="flex min-w-0 flex-1 flex-col gap-[0.125em] text-[0.9375em]">
      {#each avisos as a, i (`${i}-${a.cuentaCobroId}`)}
        <div data-testid="rent-aviso">{a.mensaje}</div>
      {/each}
    </div>
    <button
      type="button"
      class="h-[3.1429em] shrink-0 rounded-[0.5714em] border border-current bg-white px-[1em] text-[0.875em] font-bold whitespace-nowrap text-aviso-texto hover:bg-fondo"
      data-testid="rent-cargar-comisiones"
      onclick={onCargarComisiones}>Cargar comisiones</button
    >
  </div>
{/if}
