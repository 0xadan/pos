<script lang="ts">
  // Botón grande de la vista simple. Con `marcado` es una opción de un grupo (`role="radio"`).
  import type { NombreIcono } from '../iconos'
  import Icono from './Icono.svelte'

  let {
    texto,
    detalle = undefined,
    icono = undefined,
    marcado = undefined,
    onclick,
  }: { texto: string; detalle?: string; icono?: NombreIcono; marcado?: boolean; onclick: () => void } = $props()
</script>

<button type="button" class="boton-grande" role={marcado === undefined ? undefined : 'radio'} aria-checked={marcado} {onclick}>
  {#if icono}<Icono nombre={icono} />{/if}
  <span class="t">{texto}{#if detalle}<small>{detalle}</small>{/if}</span>
  {#if marcado === undefined}<Icono nombre="ir" clase="ir" />{:else if marcado}<Icono nombre="tilde" clase="ir" />{/if}
</button>
