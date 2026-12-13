<script lang="ts">
  // Monto de un tramo digital en cobro mixto (T-DIS-03, tanda 3). Conserva id, data-campo y la edición del modal.
  interface Props {
    id: string
    etiqueta: string
    valor: string
    onInput: (ev: Event) => void
  }
  const { id, etiqueta, valor, onInput }: Props = $props()
</script>

<div>
  <label class="block text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2" for={id}>{etiqueta}</label>
  <input
    {id}
    value={valor}
    data-campo="monto"
    oninput={onInput}
    class="mt-[0.375em] h-[3.25em] w-full rounded-[0.625em] border border-borde-fuerte bg-white px-[1em] text-right text-[1.5em] font-bold text-tinta"
    type="text"
    inputmode="decimal"
    autocomplete="off"
    spellcheck="false"
  />
</div>
