<script lang="ts">
  // «Impuestos del costo» (RF-92, F-Impuestos): el costo que pasó el proveedor, si falta sumarle impuestos y cuáles, y el
  // desglose que calcula el backend. No guarda nada: «Usar este costo» devuelve el costo tipeado y los impuestos tildados
  // a la ficha, y se guardan con su «Guardar». Los impuestos son los de Configuración (IVA y otros con su %).
  import { untrack } from 'svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { ClienteCostoImpuestos, ResultadoCosto } from '../../lib/costoImpuestos'
  import { formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo, pbAEntrada } from '../../lib/formProducto'
  import { pbDeElegidos, rotuloImpuesto, type ImpuestoCompra } from '../../lib/impuestosCompra'

  interface Props {
    nombre: string
    costo: string
    elegidos: readonly number[]
    lista: readonly ImpuestoCompra[]
    costoApi: ClienteCostoImpuestos
    onCerrar: () => void
    onUsar: (costo: string, ids: number[]) => void
  }
  let { nombre, costo, elegidos, lista, costoApi, onCerrar, onUsar }: Props = $props()

  let texto = $state(untrack(() => costo))
  let ids = $state<number[]>(untrack(() => elegidos.filter((id) => lista.some((i) => i.id === id))))
  let modo = $state<'SUMAR' | 'FINAL'>(untrack(() => (ids.length > 0 ? 'SUMAR' : 'FINAL')))
  let resultado = $state<ResultadoCosto | null>(null)
  let error = $state<string | null>(null)

  const ivas = $derived(lista.filter((i) => i.esIva))
  const otros = $derived(lista.filter((i) => !i.esIva))
  const iva = $derived(ivas.find((i) => ids.includes(i.id))?.id ?? 0)
  const centavos = $derived(centavosDeCampo(texto))
  const pb = $derived(pbDeElegidos(lista, ids))

  function elegirIva(valor: number): void {
    ids = [...ids.filter((id) => !ivas.some((i) => i.id === id)), ...(valor === 0 ? [] : [valor])]
  }

  function alternar(id: number): void {
    ids = ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]
  }

  // El desglose lo calcula el backend (RF-92); la última respuesta gana.
  let pedido = 0
  $effect(() => {
    const neto = centavos
    const { ivaPb, otrosPb } = pb
    const mio = ++pedido
    if (modo === 'FINAL' || neto === null) {
      resultado = null
      error = null
      return
    }
    void costoApi
      .calcular([{ netoCentavos: neto, ivaPb, otrosImpuestosPb: otrosPb }])
      .then((r) => {
        if (mio !== pedido) return
        resultado = r[0]
        error = null
      })
      .catch(() => {
        if (mio !== pedido) return
        resultado = null
        error = 'No se pudo calcular el costo final.'
      })
  })

  const filas = $derived(
    resultado === null
      ? []
      : [
          { rotulo: 'Precio del proveedor', valor: formatearPantalla(resultado.netoCentavos) },
          { rotulo: ivas.find((i) => i.id === iva)?.nombre ?? 'Sin IVA', valor: `+ ${formatearPantalla(resultado.ivaCentavos)}` },
          { rotulo: `Otros impuestos ${pbAEntrada(pb.otrosPb)} %`, valor: `+ ${formatearPantalla(resultado.otrosImpuestosCentavos)}` },
        ],
  )
  const usable = $derived(centavos !== null && (modo === 'FINAL' || resultado !== null))
</script>

<Ventana titulo="Impuestos del costo" tituloSufijo={nombre} {onCerrar} tamano="max-w-120" testid="modal-impuestos">
  <Campo rotulo="Costo que te pasó el proveedor" unidad="$" inputmode="decimal" data-testid="impuestos-costo" data-foco-inicial bind:value={texto} />
  <Circulos
    rotulo="Cómo te pasó el precio"
    rotuloOculto
    testid="impuestos-modo"
    opciones={[
      { id: 'SUMAR', nombre: 'Falta sumar impuestos', detalle: 'el proveedor te pasó el precio sin IVA' },
      { id: 'FINAL', nombre: 'Ya es el precio final', detalle: 'no se le suma nada' },
    ]}
    elegido={modo}
    onElegir={(m) => (modo = m as 'SUMAR' | 'FINAL')}
  />
  {#if modo === 'SUMAR'}
    <div class="grid grid-cols-2 gap-2.5" data-testid="impuestos-producto">
      <ListaElegir rotulo="IVA" value={iva} onchange={elegirIva} data-testid="impuestos-iva">
        <option value={0}>Sin IVA</option>
        {#each ivas as i (i.id)}<option value={i.id}>{i.nombre.replace(/^IVA\s*/, '')}</option>{/each}
      </ListaElegir>
      <fieldset class="m-0 flex min-w-0 flex-col gap-0.75 border-0 p-0">
        <legend class="p-0 text-minimo font-semibold text-tinta-suave">Otros impuestos</legend>
        {#each otros as i (i.id)}
          <label class="flex min-h-8.5 cursor-pointer items-center gap-2 text-control">
            <input type="checkbox" class="size-4" data-testid="impuesto-{i.id}" checked={ids.includes(i.id)} onchange={() => alternar(i.id)} />{rotuloImpuesto(i)}
          </label>
        {:else}
          <span class="flex min-h-8.5 items-center text-detalle text-tinta-suave">No hay otros cargados.</span>
        {/each}
      </fieldset>
    </div>
    <p class="m-0 text-detalle text-tinta-suave">Los impuestos se calculan sobre el precio del proveedor, sin IVA. La lista se arma en Configuración.</p>
    {#if error}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {error}</p>{/if}
    {#if resultado !== null}
      <dl class="m-0 rounded-control border border-linea text-control">
        {#each filas as f (f.rotulo)}
          <div class="flex justify-between gap-2 border-b border-linea-renglon px-2.5 py-1.5"><dt>{f.rotulo}</dt><dd class="m-0 font-bold">{f.valor}</dd></div>
        {/each}
        <div class="flex justify-between gap-2 px-2.5 py-1.5 font-extrabold"><dt>Costo final, el que se guarda</dt><dd class="m-0" data-testid="impuestos-final">{formatearPantalla(resultado.finalCentavos)}</dd></div>
      </dl>
    {/if}
  {/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" disabled={!usable} data-testid="impuestos-usar" onclick={() => onUsar(texto, modo === 'SUMAR' ? ids : [])}>Usar este costo</Boton>
  {/snippet}
</Ventana>
