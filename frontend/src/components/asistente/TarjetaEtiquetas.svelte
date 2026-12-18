<script lang="ts">
  // Tarjeta del borrador «etiquetas» (RF-83; dibujo AsistenteBorradoresEtiquetasPedido): cuántas quedaron en la cola
  // y cuántas ya estaban pendientes. Solo se abre la cola; imprimir lo decide el Dueño ahí.
  import type { Borrador } from '../../lib/asistenteApi'

  interface Props {
    borrador: Extract<Borrador, { tipo: 'ETIQUETAS' }>
    onVerEtiquetas: () => void
  }
  let { borrador, onVerEtiquetas }: Props = $props()

  const n = $derived(borrador.etiquetaIds.length)
  const ya = $derived(borrador.yaEstaban.length)
</script>

<div class="flex min-h-[5em] w-full max-w-[49.75em] shrink-0 items-center gap-[0.75em] self-start rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[0.875em]" data-testid="asistente-borrador" data-tipo="ETIQUETAS">
  <div class="min-w-0 flex-1">
    <div class="text-[1.125em] font-bold">{n} {n === 1 ? 'etiqueta' : 'etiquetas'} en la cola</div>
    {#if ya > 0}
      <div class="text-[0.9375em] text-tinta-2">{ya} {ya === 1 ? 'ya estaba pendiente' : 'ya estaban pendientes'}</div>
    {/if}
  </div>
  <button type="button" class="h-[2.75em] shrink-0 rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave" data-testid="asistente-ver-etiquetas" onclick={onVerEtiquetas}>Ver en etiquetas</button>
</div>
