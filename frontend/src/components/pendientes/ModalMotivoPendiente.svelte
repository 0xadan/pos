<script lang="ts">
  // Pide el motivo (descartar, destrabar o liberar un número) antes del PIN. T-PC3-08, decisión 10.
  // Muestra el aviso de no escribir el documento del cliente. El lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { AVISO_MOTIVO, MOTIVO_MAX, validarMotivo } from '../../lib/pendientes'
  import { idDeEvento } from '../../teclado/mapa'

  let {
    titulo,
    detalle = '',
    motivoInicial = '',
    textoBoton = 'Seguir',
    alSeguir,
    alCancelar,
  }: {
    titulo: string
    detalle?: string
    motivoInicial?: string
    textoBoton?: string
    alSeguir: (motivo: string) => void
    alCancelar: () => void
  } = $props()

  const audio = crearAudioWeb()
  let campo: HTMLTextAreaElement | undefined = $state()
  // svelte-ignore state_referenced_locally
  let motivo = $state(motivoInicial)
  let error = $state('')

  onMount(() => campo?.focus())

  function seguir(ev: SubmitEvent): void {
    ev.preventDefault()
    const r = validarMotivo(motivo)
    if (!r.valido) {
      audio.error()
      error = r.mensaje
      return
    }
    alSeguir(r.motivo)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (idDeEvento(ev) === 'Esc') {
      ev.preventDefault()
      alCancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div class="w-full max-w-lg rounded-xl bg-white p-6 shadow-xl" role="dialog" aria-modal="true" aria-labelledby="titulo-motivo-pendiente" tabindex="-1">
    <h2 id="titulo-motivo-pendiente" class="text-2xl font-bold text-slate-900">{titulo}</h2>
    {#if detalle}<p class="mt-2 text-slate-700">{detalle}</p>{/if}
    <form onsubmit={seguir}>
      <label class="mt-4 block font-medium text-slate-700">
        Motivo
        <textarea
          bind:this={campo}
          bind:value={motivo}
          class="mt-1 min-h-24 w-full rounded-lg border border-slate-400 px-3 py-2"
          maxlength={MOTIVO_MAX + 50}
          data-testid="campo-motivo"
        ></textarea>
      </label>
      <p class="mt-1 text-sm text-slate-600" data-testid="aviso-motivo">{AVISO_MOTIVO}</p>
      {#if error}<p class="mt-2 font-medium text-red-700" role="alert">{error}</p>{/if}
      <div class="mt-6 flex justify-end gap-3">
        <button type="button" class="min-h-11 rounded-lg border border-slate-300 px-4 py-2 font-medium text-slate-800 hover:bg-slate-50" onclick={alCancelar}>Cancelar</button>
        <button type="submit" class="min-h-11 rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white" data-testid="motivo-seguir">{textoBoton}</button>
      </div>
    </form>
  </div>
</div>
