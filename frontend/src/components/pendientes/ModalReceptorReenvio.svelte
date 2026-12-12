<script lang="ts">
  // Formulario del reenvío de un comprobante rechazado: receptor precargado y editable (en la nota de crédito no
  // se edita: es el de la factura, ADR 0044). T-PC3-08, decisión 4. El lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { opcionesCondicion, validarReceptorReenvio } from '../../lib/pendientes'
  import type { ReceptorCompleto } from '../../lib/pendientesApi'
  import { idDeEvento } from '../../teclado/mapa'

  let {
    inicial,
    editable,
    alSeguir,
    alCancelar,
  }: {
    inicial: ReceptorCompleto | null
    editable: boolean
    /** Receptor corregido, o null si no se edita (nota de crédito). */
    alSeguir: (receptor: ReceptorCompleto | null) => void
    alCancelar: () => void
  } = $props()

  const audio = crearAudioWeb()
  let campo: HTMLInputElement | undefined = $state()
  // svelte-ignore state_referenced_locally
  let docTipo = $state(String(inicial?.docTipo ?? 96))
  // svelte-ignore state_referenced_locally
  let docNro = $state(inicial?.docNro ?? '')
  // svelte-ignore state_referenced_locally
  let condicion = $state(String(inicial?.condicionIva ?? 5))
  let error = $state('')

  onMount(() => campo?.focus())

  function seguir(ev: SubmitEvent): void {
    ev.preventDefault()
    if (!editable) {
      alSeguir(null)
      return
    }
    const r = validarReceptorReenvio(Number(docTipo) as 80 | 86 | 96, docNro, Number(condicion))
    if (!r.valido) {
      audio.error()
      error = r.mensaje
      return
    }
    alSeguir(r.receptor)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (idDeEvento(ev) === 'Esc') {
      ev.preventDefault()
      alCancelar()
    }
  }

  const CAMPO = 'mt-1 min-h-11 w-full rounded-lg border border-slate-400 bg-white px-3 text-base disabled:bg-slate-100 disabled:text-slate-500'
</script>

<svelte:window onkeydown={alTeclear} />

<div class="fixed inset-0 z-20 flex items-center justify-center bg-slate-900/50 p-4" role="presentation">
  <div class="w-full max-w-lg rounded-xl bg-white p-6 shadow-xl" role="dialog" aria-modal="true" aria-labelledby="titulo-receptor-reenvio" tabindex="-1">
    <h2 id="titulo-receptor-reenvio" class="text-2xl font-bold text-slate-900">Reenviar a ARCA</h2>
    {#if editable}
      <p class="mt-2 text-slate-700">Corregí los datos del cliente y reenviá.</p>
    {:else}
      <p class="mt-2 text-slate-700" data-testid="aviso-receptor-nc">En una nota de crédito el cliente es el mismo de la factura y no se cambia.</p>
    {/if}
    <form onsubmit={seguir}>
      <div class="mt-4 grid grid-cols-2 gap-3">
        <label class="block font-medium text-slate-700">
          Tipo de documento
          <select class={CAMPO} bind:value={docTipo} disabled={!editable}>
            {#each TIPOS_DOCUMENTO as t (t.tipo)}
              <option value={String(t.tipo)}>{t.nombre}</option>
            {/each}
          </select>
        </label>
        <label class="block font-medium text-slate-700">
          Número de documento
          <input bind:this={campo} bind:value={docNro} class={CAMPO} inputmode="numeric" autocomplete="off" disabled={!editable} />
        </label>
        <label class="col-span-2 block font-medium text-slate-700">
          Condición frente al IVA
          <select class={CAMPO} bind:value={condicion} disabled={!editable}>
            {#each opcionesCondicion(Number(condicion)) as c (c.id)}
              <option value={String(c.id)}>{c.descripcion}</option>
            {/each}
          </select>
        </label>
      </div>
      {#if error}<p class="mt-2 font-medium text-red-700" role="alert">{error}</p>{/if}
      <div class="mt-6 flex justify-end gap-3">
        <button type="button" class="min-h-11 rounded-lg border border-slate-300 px-4 py-2 font-medium text-slate-800 hover:bg-slate-50" onclick={alCancelar}>Cancelar</button>
        <button type="submit" class="min-h-11 rounded-lg bg-slate-900 px-4 py-2 font-semibold text-white" data-testid="receptor-seguir">Reenviar</button>
      </div>
    </form>
  </div>
</div>
