<script lang="ts">
  // Qué pasa con la factura de este cobro (lienzo K-Efectivo, K-Transferencia): una frase con ícono y, para efectivo y
  // fiado, «Hacer factura por esta venta» (RN-04; la tecla C de la caja hace lo mismo fuera del cobro).
  import Casilla from '../base/Casilla.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    estado: 'auto' | 'si' | 'parte' | 'no'
    titulo: string
    texto: string
    /** null: no se puede elegir (medio digital o sin quién lo haga). */
    pedir: { marcada: boolean; enviando: boolean; tecla: string; onCambiar: () => void } | null
  }
  const { estado, titulo, texto, pedir }: Props = $props()
  const si = $derived(estado !== 'no')
</script>

<div class="flex flex-wrap items-center gap-x-3.5 gap-y-1 text-control">
  <p class="m-0 flex min-w-0 flex-1 items-start gap-2" data-testid="cobro-factura" data-factura={estado}>
    <Icono nombre={si ? 'listo' : 'info'} tamano={17} class={si ? 'text-listo' : 'text-tinta-suave'} />
    <span class="min-w-0"><b>{titulo}</b> {texto}</span>
  </p>
  {#if pedir}
    <span class="flex shrink-0 items-center gap-2" role="presentation" onmousedown={(ev) => ev.preventDefault()}>
      <Casilla checked={pedir.marcada} disabled={pedir.enviando} tabindex={-1} onchange={pedir.onCambiar}>Hacer factura por esta venta</Casilla>
      <kbd class="tecla-alt">{pedir.tecla}</kbd>
    </span>
  {/if}
</div>
