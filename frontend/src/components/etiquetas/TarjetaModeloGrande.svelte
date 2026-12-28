<script lang="ts">
  // Tarjeta de «Mis modelos» (lámina P-Modelos), la misma para etiquetas y carteles: miniatura, nombre, de quién es,
  // «Se usa siempre» y los botones «Probar», «Usar siempre» y «Eliminar». Solo presentación.
  import type { Snippet } from 'svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'

  interface Props {
    nombre: string
    /** «Etiqueta · de fábrica», «Cartel · tuyo». */
    subtitulo: string
    /** Texto de ayuda al pasar el mouse (qué trae el modelo). */
    detalle?: string
    /** Es el que se usa siempre. */
    siempre: boolean
    deshabilitado?: boolean
    testid: string
    verboProbar?: string
    /** Sin esto no lleva el botón. */
    onUsarSiempre?: () => void
    verboSiempre?: string
    onProbar: () => void
    /** Sin esto no lleva «Eliminar». */
    onEliminar?: () => void
    children: Snippet
  }
  let { nombre, subtitulo, detalle, siempre, deshabilitado = false, testid, verboProbar = 'Probar', onUsarSiempre, verboSiempre = 'Usar siempre', onProbar, onEliminar, children }: Props = $props()
</script>

<div class="flex min-w-0 flex-col overflow-hidden rounded-bloque bg-superficie {siempre ? 'border-2 border-azul' : 'border border-linea'}" data-testid="{testid}-tarjeta" data-modelo={nombre} title={detalle}>
  <div class="flex h-21 flex-none items-center justify-center overflow-hidden border-b border-linea bg-fondo p-2">{@render children()}</div>
  <div class="flex flex-1 flex-col items-start gap-1 px-2.5 py-2">
    <b class="w-full truncate">{nombre}</b>
    <span class="w-full truncate text-minimo text-tinta-suave" data-testid="{testid}-descripcion">{subtitulo}</span>
    {#if siempre}<Estado tono="listo" texto="Se usa siempre" testid="{testid}-predeterminado" />{/if}
    <div class="flex flex-wrap gap-1.5">
      <Boton tamano="renglon" data-testid="{testid}-probar" disabled={deshabilitado} onclick={onProbar}>{verboProbar}</Boton>
      {#if onUsarSiempre}<Boton tamano="renglon" data-testid="{testid}-usar-siempre" disabled={deshabilitado} onclick={onUsarSiempre}>{verboSiempre}</Boton>{/if}
      {#if onEliminar}<Boton tamano="renglon" variante="peligro" aria-label="Eliminar «{nombre}»" data-testid="{testid}-eliminar" disabled={deshabilitado} onclick={onEliminar}>Eliminar</Boton>{/if}
    </div>
  </div>
</div>
