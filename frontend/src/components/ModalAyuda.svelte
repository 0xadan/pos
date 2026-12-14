<script lang="ts">
  // Ayuda de teclas (H; RF-27, sección 5) como el lienzo Ayuda (T-DIS-04 carril D): 1240×612 sin pie, cuatro
  // columnas por tema con el texto corto del catálogo (GET /api/caja/teclado, lib/ayudaColumnas). Manda el
  // catálogo, no el lienzo: las teclas de etapas posteriores se ven en gris con su etapa y no se ejecutan; las
  // fijas, las bloqueadas, las reservadas y las sin uso también se muestran. H, Esc o Alt+V la cierran (los
  // resuelve teclado/caja.ts). Toma el foco al abrir (lo tecleado no llega a otro campo) y lo devuelve al cerrar.
  import { onMount } from 'svelte'
  import { columnasAyuda } from '../lib/ayudaColumnas'
  import type { FilaAyuda, FilaFija } from '../teclado/mapa'
  import MarcoModal from './marco/MarcoModal.svelte'

  let {
    filas,
    fijas,
    eliminadas,
    bloqueadas,
    reservadas,
    onCerrar,
  }: {
    filas: FilaAyuda[]
    fijas: FilaFija[]
    eliminadas: string[]
    bloqueadas: string[]
    reservadas: string[]
    /** Tecla que la cierra (H); la resuelve la caja. */
    teclaCerrar: string
    /** ✕ del marco. Sin él (CajaPC todavía no lo pasa), la ✕ manda un Esc como el teclado. */
    onCerrar?: () => void
  } = $props()

  let cuerpo: HTMLDivElement | undefined = $state()
  const columnas = $derived(columnasAyuda(filas, fijas))
  // «No hacen nada» va en la columna más corta (en el catálogo actual, Turno y dinero).
  const masCorta = $derived(columnas.reduce((m, c, i) => (c.filas.length < columnas[m].filas.length ? i : m), 0))
  const sinUso = $derived(
    [
      { testid: 'ayuda-eliminadas', texto: 'Sin uso', teclas: eliminadas },
      { testid: 'ayuda-bloqueadas', texto: 'Bloqueadas', teclas: bloqueadas },
      { testid: 'ayuda-reservadas', texto: 'Reservadas', teclas: reservadas },
    ].filter((g) => g.teclas.length > 0),
  )

  function cerrar(): void {
    if (onCerrar) return onCerrar()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    cuerpo?.focus()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const CLASE_TECLA =
    'shrink-0 whitespace-nowrap rounded-[0.3846em] border border-borde-fuerte border-b-2 bg-white px-[0.5385em] py-[0.1538em] font-mono text-[0.8125em] font-semibold'
</script>

{#snippet columna(titulo: string, contenido: import('svelte').Snippet)}
  <div class="min-w-0">
    <h3 class="mb-[0.4615em] text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">{titulo}</h3>
    {@render contenido()}
  </div>
{/snippet}

<MarcoModal
  titulo="Teclas de la caja"
  idTitulo="titulo-ayuda"
  onCerrar={cerrar}
  tamano="h-[38.25em] max-w-[77.5em]"
  testid="modal-ayuda"
>
  <p class="text-[0.9375em] text-tinta-2">
    Son atajos: todo se puede hacer tocando la pantalla. Mantené Alt para verlas sobre cada botón. F6 y P hacen una
    cosa en la caja y otra dentro del cobro.
  </p>
  <div
    class="sin-aro grid min-h-0 flex-1 grid-cols-4 gap-[1.5em] overflow-y-auto outline-none"
    tabindex="-1"
    bind:this={cuerpo}
    data-testid="ayuda-cuerpo"
  >
    {#each columnas as c, i (c.tema)}
      {#snippet filasDe()}
        {#each c.filas as f (f.acciones.join() || `fija-${f.tecla}`)}
          <div
            data-testid={f.fija ? 'ayuda-fija' : 'ayuda-fila'}
            data-accion={f.acciones[0]}
            data-acciones={f.acciones.join(' ')}
            data-tecla={f.tecla}
            aria-disabled={f.disponible ? undefined : 'true'}
            class="flex h-[2.1333em] items-center justify-between gap-[0.5333em] text-[0.9375em] {f.disponible ? 'text-tinta' : 'text-tinta-3'}"
          >
            <span class="truncate">{f.texto}</span>
            <span class="{CLASE_TECLA} {f.disponible ? 'text-tinta-suave' : 'text-tinta-3'}">{f.tecla}</span>
          </div>
        {/each}
        {#if i === masCorta && sinUso.length > 0}
          <h3 class="mt-[1.0769em] mb-[0.4615em] text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2">No hacen nada</h3>
          {#each sinUso as g (g.testid)}
            <p data-testid={g.testid} title={g.teclas.join(', ')} class="h-[2.1333em] truncate leading-[2.1333em] text-[0.9375em] text-tinta-3">
              {g.texto}: {g.teclas.join(', ')}
            </p>
          {/each}
        {/if}
      {/snippet}
      {@render columna(c.titulo, filasDe)}
    {/each}
  </div>
</MarcoModal>
