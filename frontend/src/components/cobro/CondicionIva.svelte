<script lang="ts">
  // «¿Cómo factura él?» del lienzo 00f4: tres botones (Consumidor final, Monotributo, Responsable inscripto) y, solo si el
  // backend ofrece más condiciones, un campo «Otra condición» al lado. El dato es el mismo: el id de la condición frente al IVA.
  import { repartirCondiciones } from '../../lib/cobro'
  import Segmentado from '../marco/Segmentado.svelte'

  interface Props {
    condiciones: ReadonlyArray<{ id: number; descripcion: string }>
    /** Id elegido, como texto. */
    valor: string
    onElegir: (id: string) => void
    deshabilitado?: boolean
  }
  const { condiciones, valor, onElegir, deshabilitado = false }: Props = $props()

  const reparto = $derived(repartirCondiciones(condiciones))
  const enBoton = $derived(reparto.botones.some((b) => b.id === valor))
</script>

<div class="flex flex-wrap items-center gap-[0.5em]">
  <div class="min-w-0 flex-1">
    <Segmentado opciones={reparto.botones} elegido={enBoton ? valor : ''} {onElegir} etiqueta="Condición frente al IVA" testid="receptor-condicion" {deshabilitado} compacto />
  </div>
  {#if reparto.otras.length > 0}
    <select
      class="h-[2.75em] min-h-[44px] rounded-[0.625em] border border-borde-fuerte bg-white px-[0.75em] text-[0.9375em] {enBoton ? 'text-tinta-2' : 'font-bold text-tinta'}"
      aria-label="Otra condición frente al IVA"
      data-testid="receptor-condicion-otra"
      disabled={deshabilitado}
      value={enBoton ? '' : valor}
      onchange={(ev) => {
        const v = (ev.currentTarget as HTMLSelectElement).value
        if (v !== '') onElegir(v)
      }}
    >
      <option value="">Otra condición</option>
      {#each reparto.otras as o (o.id)}
        <option value={o.id}>{o.nombre}</option>
      {/each}
    </select>
  {/if}
</div>
