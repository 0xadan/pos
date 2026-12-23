<script lang="ts">
  // Identificación del cliente para el comprobante (RN-09, ADR 0041): bloque-receptor y receptor-fijado.
  // T-DIS-03, tanda 4: solo presentación; los valores y la validación viven en ModalCobro (lib/cobro, lib/fiscalCobro).
  import { TIPOS_DOCUMENTO, type ReceptorCobro } from '../../lib/cobro'
  import Segmentado from '../marco/Segmentado.svelte'
  import CondicionIva from './CondicionIva.svelte'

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

  const OPCIONES_DOC = TIPOS_DOCUMENTO.map((d) => ({ id: String(d.tipo), nombre: d.nombre }))
  const etiqueta = 'block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2'
  const campo = 'mt-[0.375em] h-[3em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[0.875em] text-[1.0625em] text-tinta'
</script>

{#if fijado !== null}
  <p class="rounded-[0.625em] bg-fondo px-[1em] py-[0.625em] font-medium text-tinta" data-testid="receptor-fijado">
    Cliente identificado: {TIPOS_DOCUMENTO.find((x) => x.tipo === fijado.docTipo)?.nombre ?? 'Documento'}
    {fijado.docNro}
  </p>
{:else if !visible}
  <button
    type="button"
    class="inline-flex h-[3em] items-center self-start rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] font-semibold text-tinta hover:bg-fondo"
    disabled={enviando}
    onclick={onAbrir}
  >
    Identificar cliente
  </button>
{:else}
  <fieldset class="space-y-[0.75em] rounded-[0.75em] border border-borde bg-suave p-[1em]" data-testid="bloque-receptor">
    <legend class="px-[0.25em] font-bold text-tinta">Datos del cliente para la factura{obligatorio ? ' (obligatorio)' : ''}</legend>
    <div class="grid grid-cols-[11.5em_minmax(0,1fr)] items-start gap-[0.75em]">
      <div>
        <span class={etiqueta}>Documento</span>
        <div class="mt-[0.375em]">
          <Segmentado opciones={OPCIONES_DOC} elegido={String(docTipo)} onElegir={(t) => onTipo(Number(t) as 80 | 86 | 96)} etiqueta="Tipo de documento" testid="receptor-doc-tipo" deshabilitado={enviando} compacto />
        </div>
      </div>
      <label class="block">
        <span class={etiqueta}>Número</span>
        <input
          class={campo}
          type="text"
          inputmode="numeric"
          autocomplete="off"
          spellcheck="false"
          data-texto-libre="true"
          aria-label="Número de documento"
          disabled={enviando}
          value={docNro}
          oninput={(ev) => onNro((ev.currentTarget as HTMLInputElement).value)}
        />
      </label>
    </div>
    <div>
      <span class={etiqueta}>¿Cómo factura él?</span>
      <div class="mt-[0.375em]">
        <CondicionIva {condiciones} valor={condicionIva} onElegir={onCondicion} deshabilitado={enviando} />
      </div>
    </div>
    {#if errorDoc !== null}
      <p class="text-[0.9375em] font-medium text-error-texto" role="alert">{errorDoc}</p>
    {:else if obligatorio && docNro.trim() === ''}
      <p class="text-[0.9375em] text-tinta-2">Pedí DNI, CUIT o CUIL del cliente.</p>
    {/if}
  </fieldset>
{/if}
