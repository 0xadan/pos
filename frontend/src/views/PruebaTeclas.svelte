<script lang="ts">
  // Pantalla de prueba #/prueba-teclas (CP-46, RNF-16): una fila por tecla
  // de teclado/teclasVerificar.ts que se tilda al recibir el keydown; las
  // que quedan pendientes nunca llegaron a la página. Los gestos táctiles se
  // tildan a mano (hueco 5a). Muestra la última tecla con key, code y
  // modificadores y el indicador de conexión. Ningún botón se queda con el
  // foco: si no, Enter y Espacio lo activarían. T-PC1-08 (b).
  import { onMount } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import { conexion } from '../stores/conexion.svelte'
  import { GESTOS, TECLAS, identificar } from '../teclado/teclasVerificar'

  const recibidas = new SvelteSet<string>()
  const gestos = new SvelteSet<string>()
  let ultima = $state('')

  const faltan = $derived(TECLAS.length - recibidas.size)

  function describir(ev: KeyboardEvent): string {
    const mods = [ev.ctrlKey && 'Ctrl', ev.altKey && 'Alt', ev.shiftKey && 'Shift', ev.metaKey && 'Meta'].filter(Boolean)
    const key = ev.key === ' ' ? 'Espacio' : ev.key
    return `key ${key} · code ${ev.code}${mods.length ? ` · ${mods.join('+')}` : ''}`
  }

  function soltarFoco(ev: Event): void {
    ;(ev.currentTarget as HTMLElement).blur()
  }

  function alternarGesto(ev: Event, id: string): void {
    soltarFoco(ev)
    if (gestos.has(id)) gestos.delete(id)
    else gestos.add(id)
  }

  function reiniciar(ev: Event): void {
    soltarFoco(ev)
    recibidas.clear()
    gestos.clear()
    ultima = ''
  }

  onMount(() => {
    const alTeclear = (ev: KeyboardEvent) => {
      ultima = describir(ev)
      const id = identificar(ev)
      if (id !== null) recibidas.add(id)
    }
    window.addEventListener('keydown', alTeclear)
    return () => window.removeEventListener('keydown', alTeclear)
  })
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <h1 class="text-lg font-semibold">Verificación de teclas</h1>
  <IndicadorConexion estado={conexion.estado} />
  <button type="button" class="rounded border px-3 py-1" tabindex="-1" onclick={reiniciar}>Empezar de nuevo</button>
</header>
<section class="mx-auto mt-4 max-w-5xl px-4 pb-8">
  <p class="text-slate-600">
    Apretá cada tecla de la lista. Las que quedan sin tildar no llegaron a la pantalla. Faltan
    <strong>{faltan}</strong> de {TECLAS.length}.
  </p>
  <p class="mt-2 rounded bg-white px-3 py-2 font-mono text-lg" data-testid="ultima-tecla">
    {ultima === '' ? 'Todavía no llegó ninguna tecla' : ultima}
  </p>

  <ul class="mt-4 grid grid-cols-2 gap-1 md:grid-cols-3">
    {#each TECLAS as t (t.id)}
      {@const ok = recibidas.has(t.id)}
      <li
        data-tecla={t.id}
        data-estado={ok ? 'recibida' : 'pendiente'}
        class="flex items-center gap-2 rounded px-2 py-1 {ok ? 'bg-green-100' : 'bg-white'}"
      >
        <span class="w-5 text-center" aria-hidden="true">{ok ? '✔' : '·'}</span>
        <kbd class="min-w-16 rounded border px-1 text-center font-semibold">{t.id}</kbd>
        <span class="text-sm text-slate-600">{t.descripcion}</span>
      </li>
    {/each}
  </ul>

  <h2 class="mt-6 text-lg font-semibold">Gestos (se tildan a mano)</h2>
  <ul class="mt-2 flex flex-col gap-1">
    {#each GESTOS as g (g.id)}
      {@const ok = gestos.has(g.id)}
      <li data-gesto={g.id} data-estado={ok ? 'recibida' : 'pendiente'}>
        <button
          type="button"
          tabindex="-1"
          class="w-full rounded px-2 py-1 text-left {ok ? 'bg-green-100' : 'bg-white'}"
          onclick={(ev) => alternarGesto(ev, g.id)}
        >
          {ok ? '✔' : '·'} {g.descripcion}
        </button>
      </li>
    {/each}
  </ul>
  <p class="mt-6"><a class="text-blue-700 underline" href="#/" tabindex="-1">Volver al inicio</a></p>
</section>
