<script lang="ts">
  // El resultado de imprimir un cartel: «Impreso», «En cola» + «La impresora no responde.» o el error. Cada estado con
  // ícono y palabra. Solo presentación.
  import type { PieCartelEstado } from '../../lib/cartelesModal'
  import Aviso from '../base/Aviso.svelte'

  interface Props {
    pie: PieCartelEstado
  }
  let { pie }: Props = $props()
</script>

<div class="min-w-0 empty:hidden" data-testid="cartel-pie" aria-live="polite">
  {#if pie.tipo === 'impreso'}
    <Aviso tipo="listo" titulo="Impreso" testid="cartel-impreso" />
  {:else if pie.tipo === 'en_cola'}
    <Aviso tipo="atencion" titulo="En cola" texto={pie.mensaje} testid="cartel-en-cola" />
  {:else if pie.tipo === 'error'}
    <Aviso tipo="error" rol="alert" titulo={pie.mensaje} testid="cartel-error" />
  {/if}
</div>
