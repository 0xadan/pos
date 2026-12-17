<script lang="ts">
  // Avisos de la impresora, del cajón y de los impresos de caja (RF-39, RF-47, T-PC1-18) que llegan por /ws: uno
  // por objeto, así el del cajón no pisa al del ticket. No es un diálogo: no
  // toma el foco ni cambia el modo; se sigue escaneando y cobrando. Cada uno se
  // cierra con su botón o cuando llega un "ok" del mismo objeto.
  // T-PC1-17; revisión ronda 1.
  import type { AvisoImpresora, ObjetoImpresora } from '../lib/impresora'

  let {
    avisos,
    onCerrar,
  }: { avisos: Record<ObjetoImpresora, AvisoImpresora | null>; onCerrar: (objeto: ObjetoImpresora) => void } = $props()

  const lista = $derived([avisos.ticket, avisos.cajon, avisos.caja].filter((a): a is AvisoImpresora => a !== null))
</script>

{#if lista.length > 0}
  <div class="flex flex-col gap-[0.5em] font-caja" data-testid="aviso-impresora">
    {#each lista as aviso (aviso.objeto)}
      <div
        class="flex items-center justify-between gap-3 rounded-lg border px-4 py-3 {aviso.estado === 'descartado'
          ? 'border-error-borde bg-error-fondo text-error-texto'
          : 'border-aviso-borde bg-aviso-fondo text-aviso-texto'}"
        role="alert"
        data-testid="aviso-impresora-{aviso.objeto}"
      >
        <span class="text-lg font-semibold">{aviso.mensaje}</span>
        <button type="button" class="shrink-0 rounded-lg px-3 py-1.5 text-sm underline" tabindex="-1" onclick={() => onCerrar(aviso.objeto)}>Cerrar</button>
      </div>
    {/each}
  </div>
{/if}
