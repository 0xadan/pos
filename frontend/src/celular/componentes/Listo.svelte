<script lang="ts">
  // Lo que se hizo (lámina 04f): el título, una línea y, si hay algo más para hacer, un botón.
  import type { Snippet } from 'svelte'
  import Icono from './Icono.svelte'
  import PantallaSimple from './PantallaSimple.svelte'

  let {
    titulo,
    franja,
    texto,
    detalle = undefined,
    aviso = undefined,
    accion = undefined,
    volver = undefined,
  }: {
    titulo: string
    franja: 'conectado' | 'sin_red'
    texto: string
    detalle?: string
    aviso?: string
    accion?: Snippet
    volver?: () => void
  } = $props()
</script>

<PantallaSimple {titulo} {franja} {accion} {volver}>
  <div class="vacio" role="status">
    <span class="hecho"><Icono nombre="ok" /></span>
    <b>{texto}</b>
    {#if detalle}<p>{detalle}</p>{/if}
  </div>
  {#if aviso}<p class="nota" role="status">{aviso}</p>{/if}
</PantallaSimple>
