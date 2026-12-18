<script lang="ts">
  // Fila de las listas de «Etiquetas y carteles» (boceto 03 y 04): casilla, nombre con su detalle en gris debajo, chip
  // opcional («Pendiente») y precio a la derecha. Toda la fila tilda. Solo presentación.
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    tildada: boolean
    onAlternar: () => void
    titulo: string
    detalle?: string
    /** Segunda línea en gris debajo del detalle (p. ej. «La armó el asistente»). */
    nota?: string
    notaTestid?: string
    chip?: string
    precio?: string
    deshabilitada?: boolean
    testid?: string
    datos?: Record<string, string>
  }
  let { tildada, onAlternar, titulo, detalle, nota, notaTestid, chip, precio, deshabilitada = false, testid, datos = {} }: Props = $props()
</script>

<li class="border-b border-superficie-2 has-[input:focus-visible]:outline-3 has-[input:focus-visible]:-outline-offset-3 has-[input:focus-visible]:outline-foco" data-testid={testid} {...datos}>
  <label class="flex min-h-[3.375em] cursor-pointer items-center gap-[0.875em] px-[1em] py-[0.375em]">
    <input type="checkbox" class="size-[1.5em] shrink-0 accent-tinta" checked={tildada} disabled={deshabilitada} aria-label={`Elegir ${titulo}`} onchange={onAlternar} />
    <span class="flex min-w-0 flex-1 flex-col leading-[1.25]">
      <span class="truncate text-[1.0625em] font-semibold">{titulo}</span>
      {#if detalle}<span class="truncate text-[0.875em] text-tinta-2">{detalle}</span>{/if}
      {#if nota}<span class="truncate text-[0.8125em] text-tinta-2" data-testid={notaTestid}>{nota}</span>{/if}
    </span>
    {#if chip}<Insignia tono="aviso" texto={chip} />{/if}
    {#if precio}<span class="num min-w-[5em] shrink-0 text-right text-[1.0625em] font-bold">{precio}</span>{/if}
  </label>
</li>
