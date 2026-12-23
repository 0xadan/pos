<script lang="ts">
  // Tarjeta de «Modelos», la misma para las etiquetas y los carteles (propuesta 0068): miniatura, nombre con el tacho a la
  // derecha, qué trae, y abajo «Usar siempre» y «Probar». Solo presentación.
  import type { Snippet } from 'svelte'

  interface Props {
    nombre: string
    /** Texto de la marca si es el que se usa siempre. */
    siempre: string | null
    descripcion: string
    nota?: string
    verboProbar: string
    verboSiempre?: string
    deshabilitado?: boolean
    testid: string
    /** Sin esto no lleva el botón. */
    onUsarSiempre?: () => void
    onProbar: () => void
    /** Sin esto no lleva el tacho. */
    onEliminar?: () => void
    children: Snippet
  }
  let { nombre, siempre, descripcion, nota = '', verboProbar, verboSiempre = 'Usar siempre', deshabilitado = false, testid, onUsarSiempre, onProbar, onEliminar, children }: Props = $props()
</script>

<div class="flex flex-col overflow-hidden rounded-[1em] border border-borde bg-superficie" data-testid="{testid}-tarjeta" data-modelo={nombre}>
  <div class="flex h-[9em] flex-none items-center justify-center overflow-hidden bg-superficie-2 p-[0.5em]">{@render children()}</div>
  <div class="flex flex-1 flex-col gap-[0.5em] px-[0.875em] py-[0.75em]">
    <div class="min-w-0">
      <div class="flex min-h-[2.75em] items-center gap-[0.5em]">
        <b class="min-w-0 flex-1 truncate text-[1.0625em]">{nombre}</b>
        {#if onEliminar}
          <button type="button" class="boton-secundario size-[2.75em] flex-none !px-0" aria-label={`Eliminar «${nombre}»`} title="Eliminar" data-testid="{testid}-eliminar" disabled={deshabilitado} onclick={onEliminar}>
            <svg class="mx-auto size-[1.375em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3" /></svg>
          </button>
        {/if}
      </div>
      {#if siempre !== null}
        <span class="inline-block rounded-full bg-marca-tinte px-[0.625em] py-[0.125em] text-[0.8125em] font-bold text-marca" data-testid="{testid}-predeterminado">✓ {siempre}</span>
      {/if}
      <div class="mt-[0.25em] line-clamp-2 text-[0.8125em] leading-[1.35] text-tinta-2" data-testid="{testid}-descripcion">{descripcion}</div>
      {#if nota !== ''}<div class="text-[0.8125em] leading-[1.35] text-tinta-2">{nota}</div>{/if}
    </div>
    <div class="mt-auto flex gap-[0.5em]">
      {#if onUsarSiempre}
        <button type="button" class="boton-secundario flex-1 !px-[0.375em] font-semibold whitespace-nowrap" disabled={deshabilitado} data-testid="{testid}-usar-siempre" onclick={onUsarSiempre}>{verboSiempre}</button>
      {/if}
      <button type="button" class="boton-secundario flex-1 !px-[0.375em] font-semibold" disabled={deshabilitado} data-testid="{testid}-probar" onclick={onProbar}>{verboProbar}</button>
    </div>
  </div>
</div>
