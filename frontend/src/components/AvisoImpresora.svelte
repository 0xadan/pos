<script lang="ts">
  // Avisos de la impresora, del cajón y de los impresos de caja (RF-39, RF-47, T-PC1-18) que llegan por /ws: uno
  // por objeto, así el del cajón no pisa al del ticket. No es un diálogo: no
  // toma el foco ni cambia el modo; se sigue escaneando y cobrando. Cada uno se
  // cierra con su botón o cuando llega un "ok" del mismo objeto.
  // T-PC1-17; revisión ronda 1.
  import type { AvisoImpresora, ObjetoImpresora } from '../lib/impresora'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'

  let {
    avisos,
    onCerrar,
  }: { avisos: Record<ObjetoImpresora, AvisoImpresora | null>; onCerrar: (objeto: ObjetoImpresora) => void } = $props()

  const lista = $derived([avisos.ticket, avisos.cajon, avisos.caja].filter((a): a is AvisoImpresora => a !== null))
</script>

{#if lista.length > 0}
  <div class="flex flex-col gap-2" data-testid="aviso-impresora">
    {#each lista as aviso (aviso.objeto)}
      <Aviso tipo={aviso.estado === 'descartado' ? 'error' : 'atencion'} rol="alert" testid="aviso-impresora-{aviso.objeto}" titulo={aviso.mensaje}>
        {#snippet acciones()}<Boton tamano="chico" sinFoco onclick={() => onCerrar(aviso.objeto)}>Cerrar</Boton>{/snippet}
      </Aviso>
    {/each}
  </div>
{/if}
