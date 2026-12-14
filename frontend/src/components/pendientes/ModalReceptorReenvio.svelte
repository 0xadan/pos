<script lang="ts">
  // Formulario del reenvío de un comprobante rechazado: receptor precargado y editable (en la nota de crédito no
  // se edita: es el de la factura, ADR 0044). T-PC3-08, decisión 4. El lector se ignora (RN-15).
  // T-DIS-06 carril D: boceto ModalReenviar (640×460, MarcoModal; campos de 56; «Reenviar · PIN» en el pie).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import { opcionesCondicion, validarReceptorReenvio } from '../../lib/pendientes'
  import type { ReceptorCompleto } from '../../lib/pendientesApi'
  import { esTeclaVolver } from '../../lib/volver'
  import MarcoModal from '../marco/MarcoModal.svelte'

  let {
    inicial,
    editable,
    resumen = '',
    alSeguir,
    alCancelar,
  }: {
    inicial: ReceptorCompleto | null
    editable: boolean
    /** «Factura C · $8.300 · venta 79» (20/700 arriba del texto). */
    resumen?: string
    /** Receptor corregido, o null si no se edita (nota de crédito). */
    alSeguir: (receptor: ReceptorCompleto | null) => void
    alCancelar: () => void
  } = $props()

  const audio = crearAudioWeb()
  const ID_FORM = 'form-receptor-reenvio'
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
    if (esTeclaVolver(ev)) {
      ev.preventDefault()
      alCancelar()
    }
  }

  // Campo de 56 (lienzo): `.campo-gestion` con el alto del boceto.
  const CAMPO = 'campo-gestion h-[3.2941em]'
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Reenviar a ARCA" onCerrar={alCancelar} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Cerrar" idTitulo="titulo-receptor-reenvio">
  {#if resumen}<p class="m-0 text-[1.25em] font-bold tabular-nums">{resumen}</p>{/if}
  {#if editable}
    <p class="m-0 text-[0.9375em] text-tinta-suave">Corregí los datos del cliente y reenviá.</p>
  {:else}
    <p class="m-0 text-[0.9375em] text-tinta-suave" data-testid="aviso-receptor-nc">En una nota de crédito el cliente es el mismo de la factura y no se cambia.</p>
  {/if}
  <form id={ID_FORM} class="flex flex-col gap-[0.875em]" onsubmit={seguir}>
    <div class="grid grid-cols-[13.75em_minmax(0,1fr)] items-start gap-[0.75em]">
      <div class="min-w-0">
        <label class="etiqueta-campo" for="reenvio-doc-tipo">Tipo de documento</label>
        <div class="relative">
          <select id="reenvio-doc-tipo" class="{CAMPO} appearance-none pr-[2.4706em]" bind:value={docTipo} disabled={!editable}>
            {#each TIPOS_DOCUMENTO as t (t.tipo)}
              <option value={String(t.tipo)}>{t.nombre}</option>
            {/each}
          </select>
          {@render chevron()}
        </div>
      </div>
      <div class="min-w-0">
        <label class="etiqueta-campo" for="reenvio-doc-nro">Número de documento</label>
        <input
          id="reenvio-doc-nro"
          bind:this={campo}
          bind:value={docNro}
          class="{CAMPO} tabular-nums"
          inputmode="numeric"
          autocomplete="off"
          aria-invalid={error ? 'true' : undefined}
          disabled={!editable}
        />
      </div>
    </div>
    <div>
      <label class="etiqueta-campo" for="reenvio-condicion">Condición frente al IVA</label>
      <div class="relative">
        <select id="reenvio-condicion" class="{CAMPO} appearance-none pr-[2.4706em]" bind:value={condicion} disabled={!editable}>
          {#each opcionesCondicion(Number(condicion)) as c (c.id)}
            <option value={String(c.id)}>{c.descripcion}</option>
          {/each}
        </select>
        {@render chevron()}
      </div>
    </div>
    {#if error}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert">{error}</p>{/if}
  </form>
  {#snippet pie()}
    <button type="submit" form={ID_FORM} class="boton-primario boton-18" data-testid="receptor-seguir">Reenviar · PIN</button>
  {/snippet}
</MarcoModal>

{#snippet chevron()}
  <svg
    class="pointer-events-none absolute top-1/2 right-[0.875em] size-[1.25em] -translate-y-1/2 text-tinta-2"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2.5"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
  >
{/snippet}
