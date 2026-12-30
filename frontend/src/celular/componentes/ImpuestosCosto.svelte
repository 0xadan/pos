<script lang="ts">
  // Qué impuestos faltan sumar al costo (RF-92; lámina 04f §4). La cuenta la hace el servidor, como en la PC.
  import type { Api } from '../../lib/api'
  import { crearCalculo, crearClienteCostoImpuestos, mensajeSinLinea, otrosPbDeTexto, OPCIONES_IVA, type EstadoCalculo } from '../../lib/costoImpuestos'
  import { plata } from '../lib/fichaCelular'
  import ErrorReintento from './ErrorReintento.svelte'
  import Icono from './Icono.svelte'

  let {
    api,
    neto,
    ivaPb = $bindable(),
    otros = $bindable(),
    final = $bindable(null),
  }: {
    api: Pick<Api, 'pedir'>
    neto: number | null
    ivaPb: number
    otros: string
    /** null mientras no haya respuesta para lo escrito. */
    final?: number | null
  } = $props()

  let estado = $state.raw<EstadoCalculo>({ fase: 'inactivo' })
  // svelte-ignore state_referenced_locally
  const calculo = crearCalculo(crearClienteCostoImpuestos(api as Api), (e) => {
    estado = e
    final = e.fase === 'listo' ? e.resultado.finalCentavos : null
  })
  const otrosPb = $derived(otrosPbDeTexto(otros))

  function calcular(): void {
    if (neto === null || otrosPb === null) calculo.limpiar()
    else void calculo.pedir({ netoCentavos: neto, ivaPb, otrosImpuestosPb: otrosPb })
  }
  $effect(calcular)
</script>

<div>
  <span class="rotulo" id="r-iva">IVA</span>
  <div class="chips altas" role="group" aria-labelledby="r-iva">
    {#each OPCIONES_IVA as o (o.pb)}
      <button type="button" class="chip" aria-pressed={ivaPb === o.pb} onclick={() => (ivaPb = o.pb)}>
        {#if ivaPb === o.pb}<Icono nombre="tilde" />{/if}{o.etiqueta}
      </button>
    {/each}
  </div>
</div>
<label class="campo" class:mal={otrosPb === null}>
  <span>Otros impuestos</span>
  <span class="caja"><input type="text" inputmode="decimal" name="otros" autocomplete="off" bind:value={otros} /><span class="u">%</span></span>
</label>
{#if final !== null}
  <div class="panel datos"><div class="dato grande"><span>Costo final</span><b>{plata(final)}</b></div></div>
{:else if estado.fase === 'error'}
  <ErrorReintento mensaje={mensajeSinLinea(estado.mensaje)} probar={calcular} />
{/if}
