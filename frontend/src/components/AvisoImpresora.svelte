<script lang="ts">
  // Avisos de la impresora, del cajón y de los impresos de caja (RF-39, RF-47, T-PC1-18) que llegan por /ws: se guarda
  // uno por objeto, así el del cajón no pisa al del ticket, y se ven juntos en una sola franja (auditoría U-006),
  // el del cajón primero (lámina C-Errores). No es un diálogo: no toma el foco ni cambia el modo; se sigue escaneando
  // y cobrando. La ✕ la cierra, o se va cuando llega un "ok" de cada objeto. T-PC1-17; revisión ronda 1.
  import type { AvisoImpresora, ObjetoImpresora } from '../lib/impresora'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'

  let {
    avisos,
    onCerrar,
  }: { avisos: Record<ObjetoImpresora, AvisoImpresora | null>; onCerrar: (objeto: ObjetoImpresora) => void } = $props()

  const lista = $derived([avisos.cajon, avisos.ticket, avisos.caja].filter((a): a is AvisoImpresora => a !== null))
  const tipo = $derived(lista.some((a) => a.estado === 'descartado') ? 'error' : 'atencion')
</script>

{#if lista.length > 0}
  <div data-testid="aviso-impresora">
    <Aviso {tipo} rol="alert">
      {#each lista as aviso (aviso.objeto)}
        <b class="block" data-testid="aviso-impresora-{aviso.objeto}">{aviso.mensaje}</b>
      {/each}
      {#snippet acciones()}
        <Boton variante="fantasma" tamano="chico" sinFoco soloIcono icono="cerrar" nombre="Cerrar aviso" onclick={() => lista.map((a) => a.objeto).forEach(onCerrar)} />
      {/snippet}
    </Aviso>
  </div>
{/if}
