<script lang="ts">
  // Identificación del cliente para el comprobante (RN-09, ADR 0041): bloque-receptor y receptor-fijado.
  // T-DIS-03, tanda 4: solo presentación; los valores y la validación viven en ModalCobro (lib/cobro, lib/fiscalCobro).
  import { TIPOS_DOCUMENTO, type ReceptorCobro } from '../../lib/cobro'

  interface Props {
    /** Receptor ya guardado en la venta: se muestra y no se edita. */
    fijado: ReceptorCobro | null
    visible: boolean
    obligatorio: boolean
    enviando: boolean
    docTipo: 80 | 86 | 96
    docNro: string
    condicionIva: string
    condiciones: Array<{ id: number; descripcion: string }>
    /** Mensaje del documento mal escrito; null si es válido o está vacío. */
    errorDoc: string | null
    onAbrir: () => void
    onTipo: (tipo: 80 | 86 | 96) => void
    onNro: (nro: string) => void
    onCondicion: (id: string) => void
  }
  const { fijado, visible, obligatorio, enviando, docTipo, docNro, condicionIva, condiciones, errorDoc, onAbrir, onTipo, onNro, onCondicion }: Props = $props()

  const etiqueta = 'block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2'
  const campo = 'mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] text-tinta'
</script>

{#if fijado !== null}
  <p class="mt-[1em] rounded-[0.625em] bg-fondo px-[1em] py-[0.625em] font-medium text-tinta" data-testid="receptor-fijado">
    Cliente identificado: {TIPOS_DOCUMENTO.find((x) => x.tipo === fijado.docTipo)?.nombre ?? 'Documento'}
    {fijado.docNro}
  </p>
{:else if !visible}
  <button
    type="button"
    class="mt-[1em] inline-flex h-[3em] items-center rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] font-semibold text-tinta hover:bg-fondo"
    disabled={enviando}
    onclick={onAbrir}
  >
    Identificar cliente
  </button>
{:else}
  <fieldset class="mt-[1em] space-y-[0.75em] rounded-[0.75em] border border-borde bg-suave p-[1em]" data-testid="bloque-receptor">
    <legend class="px-[0.25em] font-bold text-tinta">Identificar cliente{obligatorio ? ' (obligatorio)' : ''}</legend>
    <div class="grid grid-cols-1 gap-[0.75em] sm:grid-cols-3">
      <label class="block">
        <span class={etiqueta}>Tipo de documento</span>
        <select class={campo} disabled={enviando} value={String(docTipo)} onchange={(ev) => onTipo(Number((ev.currentTarget as HTMLSelectElement).value) as 80 | 86 | 96)}>
          {#each TIPOS_DOCUMENTO as d (d.tipo)}
            <option value={String(d.tipo)}>{d.nombre}</option>
          {/each}
        </select>
      </label>
      <label class="block">
        <span class={etiqueta}>Número de documento</span>
        <input
          class={campo}
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
          data-texto-libre="true"
          disabled={enviando}
          value={docNro}
          oninput={(ev) => onNro((ev.currentTarget as HTMLInputElement).value)}
        />
      </label>
      <label class="block">
        <span class={etiqueta}>Condición frente al IVA</span>
        <select class={campo} disabled={enviando} value={condicionIva} onchange={(ev) => onCondicion((ev.currentTarget as HTMLSelectElement).value)}>
          {#each condiciones as c (c.id)}
            <option value={String(c.id)}>{c.descripcion}</option>
          {/each}
        </select>
      </label>
    </div>
    {#if errorDoc !== null}
      <p class="text-[0.9375em] font-medium text-error-texto" role="alert">{errorDoc}</p>
    {:else if obligatorio && docNro.trim() === ''}
      <p class="text-[0.9375em] text-tinta-2">Pedí DNI, CUIT o CUIL del cliente.</p>
    {/if}
  </fieldset>
{/if}
