<script lang="ts">
  // «Cómo pasa los precios» de la ficha de proveedor (T-DIS-21, boceto 10-proveedor-pagina): segmentado
  // `Ya incluidos | + IVA 21 % | + IVA 10,5 %` y «+ Otros %». Mismo estado y mismas reglas que el resto (RF-92);
  // el cálculo lo hace el backend. Se llega con Tab y se toca (ADR 0028).
  import type { EstadoCosto } from '../../lib/costoImpuestos'
  import { elegirSegmento, escribirOtros, segmentoDe, SEGMENTOS_IMPUESTOS, type SegmentoImpuestos } from '../../lib/proveedorFicha'

  interface Props {
    estado: EstadoCosto
    error?: string | null
    alCambiar: () => void
    /** 'todo' (por defecto), solo el segmentado de IVA o solo el campo «Otros %» (ficha compacta, lienzo 00f4). */
    parte?: 'todo' | 'segmento' | 'otros'
  }
  let { estado = $bindable(), error = null, alCambiar, parte = 'todo' }: Props = $props()
  const marcado = $derived(segmentoDe(estado))

  function elegir(s: SegmentoImpuestos): void {
    estado = elegirSegmento(estado, s)
    alCambiar()
  }
</script>

<div class="flex flex-wrap items-end gap-[0.5em]">
  {#if parte !== 'otros'}
  <div class="flex gap-[0.25em] rounded-[0.75em] bg-superficie-2 p-[0.25em]" role="radiogroup" aria-label="Cómo viene el precio">
    {#each SEGMENTOS_IMPUESTOS as s (s.id)}
      <button
        type="button"
        role="radio"
        aria-checked={marcado === s.id}
        data-testid="prov-segmento-{s.id}"
        class="h-[2.5em] rounded-[0.5em] border-0 px-[0.875em] text-[0.9375em] leading-[normal] font-semibold whitespace-nowrap {marcado === s.id
          ? 'bg-superficie text-tinta shadow-[0_1px_2px_rgb(0_0_0/0.12)]'
          : 'bg-transparent text-tinta-suave hover:bg-white/60'}"
        onclick={() => elegir(s.id)}>{s.texto}</button
      >
    {/each}
  </div>
  {/if}
  {#if parte !== 'segmento'}
  {#if parte === 'todo'}<span class="text-[1.125em] font-bold" aria-hidden="true">+</span>{/if}
  <div class="flex flex-col">
    <label class="etiqueta-campo" for="prov-otros">Otros</label>
    <div
      class="flex h-[2.8em] w-[6.5em] items-center rounded-[0.75em] bg-superficie px-[0.75em] focus-within:border-foco focus-within:ring-4 focus-within:ring-foco-halo {error
        ? 'border-2 border-error'
        : 'border border-borde-fuerte'}"
    >
      <input
        id="prov-otros"
        data-testid="costo-otros"
        value={estado.otros}
        oninput={(ev) => {
          estado = escribirOtros(estado, ev.currentTarget.value)
          alCambiar()
        }}
        class="num sin-aro min-w-0 flex-1 border-0 bg-transparent p-0 text-right text-[1.0625em] outline-none"
        type="text"
        inputmode="decimal"
        autocomplete="off"
        maxlength="7"
        aria-invalid={error ? 'true' : undefined}
      />
      <span aria-hidden="true" class="num pl-[0.25em] text-[1.0625em]">%</span>
    </div>
  </div>
  {/if}
</div>
{#if error && parte !== 'segmento'}
  <p class="m-0 text-[0.875em] font-bold text-error" role="alert" data-testid="costo-error">✕ {error}</p>
{/if}
