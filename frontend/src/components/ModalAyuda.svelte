<script lang="ts">
  // Ayuda de teclas (H; RF-27, huecos 6 y 15), generada desde el mapa
  // vigente: las acciones que todavía no existen se ven deshabilitadas con
  // «Próximamente» o «Desde PC-x». H, Esc o Alt+V la cierran (lo resuelve la
  // caja con teclado/caja.ts). Muestra también las teclas fijas, las
  // bloqueadas y las reservadas que entrega la API. Toma el foco al abrir (el
  // cuerpo se desplaza con las flechas y lo tecleado no llega a otro campo) y
  // lo devuelve al cerrar (revisión ronda 1, hallazgos 2 y 6). T-PC1-11.
  import { onMount } from 'svelte'
  import type { FilaAyuda, FilaFija } from '../teclado/mapa'

  let {
    filas,
    fijas,
    eliminadas,
    bloqueadas,
    reservadas,
    teclaCerrar,
  }: {
    filas: FilaAyuda[]
    fijas: FilaFija[]
    eliminadas: string[]
    bloqueadas: string[]
    reservadas: string[]
    teclaCerrar: string
  } = $props()

  let cuerpo: HTMLDivElement | undefined = $state()

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    cuerpo?.focus()
    return () => {
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const GRUPOS: Array<{ modo: FilaAyuda['modo']; titulo: string }> = [
    { modo: 'escaneo', titulo: 'Caja (Escaneo)' },
    { modo: 'busqueda', titulo: 'Búsqueda' },
    { modo: 'cobro', titulo: 'Dentro del cobro' },
    { modo: 'global', titulo: 'En todas las pantallas' },
  ]
</script>

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div
    class="flex max-h-full w-full max-w-3xl flex-col rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-ayuda"
  >
    <div class="flex items-baseline justify-between gap-2">
      <h2 id="titulo-ayuda" class="text-2xl font-bold">Ayuda de teclas</h2>
      <span class="text-sm text-slate-500">{teclaCerrar} o Esc para cerrar</span>
    </div>
    <div class="mt-4 overflow-y-auto outline-none" tabindex="-1" bind:this={cuerpo} data-testid="ayuda-cuerpo">
      {#if fijas.length > 0}
        <h3 class="mt-3 text-sm font-semibold uppercase text-slate-500">Teclas fijas</h3>
        <table class="mt-1 w-full border-collapse text-base">
          <tbody>
            {#each fijas as f (f.tecla)}
              <tr data-testid="ayuda-fija" class="border-b">
                <td class="w-36 py-1.5 pr-3"><kbd class="rounded border border-slate-500 px-2 py-0.5 font-mono">{f.tecla}</kbd></td>
                <td class="py-1.5">{f.descripcion}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
      {#each GRUPOS as g (g.modo)}
        {@const delGrupo = filas.filter((f) => f.modo === g.modo)}
        {#if delGrupo.length > 0}
          <h3 class="mt-3 text-sm font-semibold uppercase text-slate-500">{g.titulo}</h3>
          <table class="mt-1 w-full border-collapse text-base">
            <tbody>
              {#each delGrupo as f (f.accion)}
                <tr
                  data-testid="ayuda-fila"
                  data-accion={f.accion}
                  class="border-b {f.disponible ? '' : 'text-slate-400'}"
                  aria-disabled={f.disponible ? undefined : 'true'}
                >
                  <td class="w-28 py-1.5 pr-3">
                    <kbd class="rounded border px-2 py-0.5 font-mono {f.disponible ? 'border-slate-500' : 'border-slate-300'}">{f.tecla}</kbd>
                  </td>
                  <td class="py-1.5">{f.descripcion}</td>
                  <td class="py-1.5 text-right text-sm">{f.nota ?? ''}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      {/each}
      {#if eliminadas.length > 0}
        <p class="mt-4 text-sm text-slate-500" data-testid="ayuda-eliminadas">
          Sin uso en este sistema: {eliminadas.join(', ')}.
        </p>
      {/if}
      {#if reservadas.length > 0}
        <p class="mt-2 text-sm text-slate-500" data-testid="ayuda-reservadas">
          Reservadas para más adelante: {reservadas.join(', ')}.
        </p>
      {/if}
      {#if bloqueadas.length > 0}
        <p class="mt-2 text-sm text-slate-500" data-testid="ayuda-bloqueadas">
          Bloqueadas (no hacen nada): {bloqueadas.join(', ')}.
        </p>
      {/if}
    </div>
  </div>
</div>
