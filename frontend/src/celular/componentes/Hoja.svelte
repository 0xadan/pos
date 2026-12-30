<script lang="ts">
  // Hoja que sube desde abajo. «modal»: con velo y el «Atrás» del teléfono la cierra; sin velo, la cámara sigue viva atrás.
  import { onMount, type Snippet } from 'svelte'
  import { atraparAtras } from '../lib/atras'
  import Icono from './Icono.svelte'

  let {
    titulo,
    cerrar,
    modal = true,
    baja = false,
    rotuloCerrar = 'Cerrar',
    apilado = false,
    children,
    pie = undefined,
  }: {
    titulo: string
    cerrar: () => void
    modal?: boolean
    baja?: boolean
    rotuloCerrar?: string
    apilado?: boolean
    children: Snippet
    pie?: Snippet
  } = $props()

  const id = $props.id()
  onMount(() => (modal ? atraparAtras(() => cerrar()) : undefined))
  const enfocar = (nodo: HTMLElement) => {
    if (!nodo.contains(document.activeElement)) nodo.focus()
  }
</script>

{#if modal}<div class="velo" role="presentation" onclick={cerrar}></div>{/if}
<div class="hoja" class:baja role="dialog" aria-modal={modal} aria-labelledby={id} tabindex="-1" use:enfocar onkeydown={(e) => e.key === 'Escape' && cerrar()}>
  <div class="asa"></div>
  <div class="cabeza">
    <h2 {id}>{titulo}</h2>
    <button type="button" class="btn-icono" aria-label={rotuloCerrar} onclick={cerrar}><Icono nombre="cerrar" /></button>
  </div>
  <div class="contenido">{@render children()}</div>
  {#if pie}<div class="pie" class:apilado>{@render pie()}</div>{/if}
</div>
