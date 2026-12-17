<script lang="ts">
  // Lado izquierdo del pie del modal (lienzos CartelImpreso, CartelEnCola y los errores de CartelColaLlena,
  // CartelDesactualizado, CartelNoImprimible y CartelSinPermiso): «✓ Impreso», «! En cola» + «La impresora no
  // responde.» o el error con su círculo ✕. Solo presentación.
  import type { PieCartelEstado } from '../../lib/cartelesModal'

  interface Props {
    pie: PieCartelEstado
  }
  let { pie }: Props = $props()
</script>

<div class="flex min-w-0 flex-1 items-center gap-[0.75em]" data-testid="cartel-pie" aria-live="polite">
  {#if pie.tipo === 'impreso'}
    <span data-testid="cartel-impreso" class="inline-flex whitespace-nowrap rounded-[0.5333em] bg-exito-fondo px-[0.8em] py-[0.4em] text-[0.9375em] font-bold text-exito-texto">✓ Impreso</span>
  {:else if pie.tipo === 'en_cola'}
    <span data-testid="cartel-en-cola" class="inline-flex whitespace-nowrap rounded-[0.5333em] bg-aviso-fondo px-[0.8em] py-[0.4em] text-[0.9375em] font-bold text-aviso-texto">! En cola</span>
    <span class="text-[0.9375em] text-tinta-suave">{pie.mensaje}</span>
  {:else if pie.tipo === 'error'}
    <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
    <span data-testid="cartel-error" role="alert" class="text-[0.9375em] font-semibold text-error-texto">{pie.mensaje}</span>
  {/if}
</div>
