<script lang="ts">
  // Conflicto al destrabar: ARCA tiene otro comprobante con ese número. Muestra lo de ARCA y lo propio lado a lado
  // y deja liberar el número con motivo y PIN (decisión 11). Documentos enmascarados. T-PC3-08.
  import { onMount } from 'svelte'
  import { filasConflicto } from '../../lib/pendientes'
  import type { ConflictoArca } from '../../lib/pendientesApi'
  import { idDeEvento } from '../../teclado/mapa'

  let {
    conflicto,
    alLiberar,
    alCancelar,
  }: {
    conflicto: ConflictoArca
    alLiberar: () => void
    alCancelar: () => void
  } = $props()

  let liberar: HTMLButtonElement | undefined = $state()
  const filas = $derived(filasConflicto(conflicto.arca, conflicto.propio))

  onMount(() => liberar?.focus())

  function alTeclear(ev: KeyboardEvent): void {
    if (idDeEvento(ev) === 'Esc') {
      ev.preventDefault()
      alCancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div class="w-full max-w-2xl rounded-xl bg-white p-6 shadow-xl" role="dialog" aria-modal="true" aria-labelledby="titulo-conflicto-arca" tabindex="-1">
    <h2 id="titulo-conflicto-arca" class="text-2xl font-bold text-slate-900">ARCA tiene otro comprobante con ese número</h2>
    <p class="mt-2 text-slate-700">Compará los datos. Si no es el mismo, podés liberar el número para poder reenviar o descartar.</p>
    <table class="mt-4 w-full border-collapse text-base" data-testid="comparacion-conflicto">
      <thead>
        <tr class="border-b bg-slate-50 text-left text-sm font-semibold text-slate-600">
          <th class="px-3 py-2"></th>
          <th class="px-3 py-2">ARCA</th>
          <th class="px-3 py-2">Nuestro</th>
        </tr>
      </thead>
      <tbody>
        {#each filas as f (f.etiqueta)}
          <tr class="border-b" data-difiere={f.difiere ? 'si' : 'no'}>
            <th class="px-3 py-2 text-left font-medium text-slate-700">{f.etiqueta}</th>
            <td class="px-3 py-2 {f.difiere ? 'font-bold text-red-700' : ''}">{f.arca}</td>
            <td class="px-3 py-2 {f.difiere ? 'font-bold text-red-700' : ''}">{f.propio}</td>
          </tr>
        {/each}
      </tbody>
    </table>
    <div class="mt-6 flex justify-end gap-3">
      <button type="button" class="min-h-11 rounded-lg border border-slate-300 px-4 py-2 font-medium text-slate-800 hover:bg-slate-50" onclick={alCancelar}>Cancelar</button>
      <button
        bind:this={liberar}
        type="button"
        class="min-h-11 rounded-lg bg-red-700 px-4 py-2 font-semibold text-white"
        data-testid="liberar-numero"
        onclick={alLiberar}
      >
        Liberar el número
      </button>
    </div>
  </div>
</div>
