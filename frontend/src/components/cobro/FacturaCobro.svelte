<script lang="ts">
  // Qué pasa con la factura de este cobro (lienzo K-Efectivo, K-Transferencia): una frase con ícono y, para efectivo y
  // fiado, la casilla «Pedir factura» (RN-04; la tecla C hace lo mismo, dentro y fuera del cobro).
  import Casilla from '../base/Casilla.svelte'
  import Icono from '../base/Icono.svelte'

  interface Props {
    estado: 'auto' | 'si' | 'parte' | 'no'
    titulo: string
    texto: string
    /** La factura no sale sola: al negocio le falta algo (se avisa con el ícono de atención). */
    pendiente?: boolean
    /** null: no se puede elegir (medio digital o sin quién lo haga). */
    pedir: { marcada: boolean; enviando: boolean; tecla?: string; testid?: string; onCambiar: () => void } | null
    testid?: string
  }
  const { estado, titulo, texto, pendiente = false, pedir, testid = 'cobro-factura' }: Props = $props()
  const si = $derived(estado !== 'no')
</script>

<div class="flex flex-wrap items-center gap-x-3.5 gap-y-1 text-control">
  <p class="m-0 flex min-w-0 flex-1 items-start gap-2" data-testid={testid} data-factura={pendiente ? 'pendiente' : estado}>
    <Icono nombre={pendiente ? 'atencion' : si ? 'listo' : 'info'} tamano={17} class={pendiente ? 'text-atencion' : si ? 'text-listo' : 'text-tinta-suave'} />
    <!-- eslint-disable-next-line svelte/no-useless-mustaches -- como texto, el espacio se pierde al compilar -->
    <span class="min-w-0">{#if titulo}<b>{titulo}</b>{' '}{/if}{texto}</span>
  </p>
  {#if pedir}
    <span class="flex shrink-0 items-center gap-2" role="presentation" onmousedown={(ev) => ev.preventDefault()}>
      <Casilla checked={pedir.marcada} disabled={pedir.enviando} tabindex={-1} data-testid={pedir.testid} onchange={pedir.onCambiar}>Pedir factura</Casilla>
      {#if pedir.tecla}<kbd class="tecla-alt">{pedir.tecla}</kbd>{/if}
    </span>
  {/if}
</div>
