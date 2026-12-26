<script lang="ts">
  // «Sus precios vienen» de la ficha de proveedor (RF-92; lienzo Q-Proveedores): la lista (con IVA incluido, o sin IVA
  // para sumarle 21 % o 10,5 %) y «Otros impuestos» en %. Mismo estado y mismas reglas que el resto; el cálculo lo
  // hace el backend. Son dos columnas sueltas para que entren en la fila de la ficha.
  import type { EstadoCosto } from '../../lib/costoImpuestos'
  import { elegirSegmento, escribirOtros, segmentoDe, type SegmentoImpuestos } from '../../lib/proveedorFicha'
  import Campo from '../base/Campo.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'

  interface Props {
    estado: EstadoCosto
    error?: string | null
    alCambiar: () => void
  }
  let { estado = $bindable(), error = null, alCambiar }: Props = $props()

  const marcado = $derived(segmentoDe(estado))
  const opciones = $derived([
    { id: 'incluidos', nombre: 'Con IVA incluido' },
    { id: 'iva21', nombre: 'Sin IVA (21 %)' },
    { id: 'iva105', nombre: 'Sin IVA (10,5 %)' },
    // Guardado como «solo otros impuestos»: se muestra sin poder elegirlo.
    ...(marcado === null ? [{ id: 'otros', nombre: 'Solo otros impuestos', deshabilitado: true }] : []),
  ])

  function elegir(s: string): void {
    if (s === 'otros') return
    estado = elegirSegmento(estado, s as SegmentoImpuestos)
    alCambiar()
  }
</script>

<ListaElegir class="min-w-0 flex-1" rotulo="Sus precios vienen" data-testid="prov-segmento" value={marcado ?? 'otros'} {opciones} onchange={elegir} />
<!-- Solo cuando hay que sumar impuestos: con el precio final no se usan (la lámina tampoco lo dibuja). -->
{#if estado.modo === 'SUMAR'}
<Campo
  class="w-32"
  rotulo="Otros impuestos"
  unidad="%"
  data-testid="costo-otros"
  inputmode="decimal"
  maxlength={7}
  invalido={!!error}
  value={estado.otros}
  oninput={(ev) => {
    estado = escribirOtros(estado, ev.currentTarget.value)
    alCambiar()
  }}
/>
{/if}
{#if error}
  <p class="m-0 w-full text-detalle font-semibold text-error" role="alert" data-testid="costo-error">✕ {error}</p>
{/if}
