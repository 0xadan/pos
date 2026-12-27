<script lang="ts">
  // «Impuestos del costo» (RF-92, F-Impuestos, T-NUE-26): el costo que pasó el proveedor, si falta sumarle impuestos, el
  // IVA y otros impuestos como porcentaje libre, y el desglose que calcula el backend. No guarda nada: «Usar este costo»
  // devuelve lo tipeado y los porcentajes a la ficha, y se guardan con su «Guardar».
  import { untrack } from 'svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { IVA_PB_DEFECTO, OPCIONES_IVA, etiquetaIva, otrosPbDeTexto, type ClienteCostoImpuestos, type ResultadoCosto } from '../../lib/costoImpuestos'
  import { formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo, entradaCanonica, importeVisible, pbAEntrada } from '../../lib/formProducto'
  import { esDeRafaga } from '../../teclado/lectorDom'

  interface Props {
    nombre: string
    costo: string
    ivaPb: number
    otrosPb: number
    costoApi: ClienteCostoImpuestos
    onCerrar: () => void
    onUsar: (costo: string, ivaPb: number, otrosPb: number) => void
  }
  let { nombre, costo, ivaPb, otrosPb, costoApi, onCerrar, onUsar }: Props = $props()

  let texto = $state(untrack(() => importeVisible(costo)))
  let modo = $state<'SUMAR' | 'FINAL'>(untrack(() => (ivaPb > 0 || otrosPb > 0 ? 'SUMAR' : 'FINAL')))
  let iva = $state(untrack(() => (ivaPb > 0 || otrosPb > 0 ? ivaPb : IVA_PB_DEFECTO)))
  let otros = $state(untrack(() => pbAEntrada(otrosPb)))
  let resultado = $state<ResultadoCosto | null>(null)
  let error = $state<string | null>(null)

  const centavos = $derived(centavosDeCampo(texto))
  const otrosNumero = $derived(otrosPbDeTexto(otros))

  // El desglose lo calcula el backend (RF-92); la última respuesta gana.
  let pedido = 0
  $effect(() => {
    const neto = centavos
    const ivaElegido = iva
    const o = otrosNumero
    const mio = ++pedido
    if (modo === 'FINAL' || neto === null || o === null) {
      resultado = null
      error = o === null && modo === 'SUMAR' ? 'Los otros impuestos van de 0 a 100 %.' : null
      return
    }
    void costoApi
      .calcular([{ netoCentavos: neto, ivaPb: ivaElegido, otrosImpuestosPb: o }])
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

  const usable = $derived(centavos !== null && (modo === 'FINAL' || resultado !== null))

  function usar(): void {
    if (usable) onUsar(entradaCanonica(texto) ?? texto, modo === 'SUMAR' ? iva : 0, modo === 'SUMAR' ? (otrosNumero ?? 0) : 0)
  }

  /** Enter confirma, como en las demás ventanas (U-070). */
  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Enter' || !(ev.target instanceof HTMLInputElement) || ev.repeat || ev.defaultPrevented || esDeRafaga(ev)) return
    ev.preventDefault()
    usar()
  }
</script>

<Ventana titulo="Impuestos del costo" tituloSufijo={nombre} {onCerrar} tamano="max-w-120" testid="modal-impuestos" onkeydown={alTeclear}>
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
      <ListaElegir rotulo="IVA" value={iva} onchange={(v) => (iva = v)} data-testid="impuestos-iva">
        {#each OPCIONES_IVA as o (o.pb)}<option value={o.pb}>{o.etiqueta}</option>{/each}
      </ListaElegir>
      <Campo rotulo="Otros impuestos" unidad="%" inputmode="decimal" data-testid="impuestos-otros" bind:value={otros} />
    </div>
    <p class="m-0 text-detalle text-tinta-suave">IVA: 21 %, 10,5 % o sin IVA. Los dos porcentajes se calculan sobre el precio del proveedor, sin IVA.</p>
    {#if error}<p class="m-0 text-minimo font-semibold text-error" role="alert">✕ {error}</p>{/if}
    {#if resultado !== null}
      <dl class="m-0 rounded-control border border-linea text-control">
        <div class="flex justify-between gap-2 border-b border-linea-renglon px-2.5 py-1.5"><dt>Precio del proveedor</dt><dd class="m-0 font-bold">{formatearPantalla(resultado.netoCentavos)}</dd></div>
        <div class="flex justify-between gap-2 border-b border-linea-renglon px-2.5 py-1.5"><dt>{iva === 0 ? 'Sin IVA' : `IVA ${etiquetaIva(iva)}`}</dt><dd class="m-0 font-bold">+ {formatearPantalla(resultado.ivaCentavos)}</dd></div>
        <div class="flex justify-between gap-2 border-b border-linea-renglon px-2.5 py-1.5"><dt>Otros impuestos {pbAEntrada(otrosNumero ?? 0)} %</dt><dd class="m-0 font-bold">+ {formatearPantalla(resultado.otrosImpuestosCentavos)}</dd></div>
        <div class="flex justify-between gap-2 px-2.5 py-1.5 font-extrabold"><dt>Costo final, el que se guarda</dt><dd class="m-0" data-testid="impuestos-final">{formatearPantalla(resultado.finalCentavos)}</dd></div>
      </dl>
    {/if}
  {/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" disabled={!usable} data-testid="impuestos-usar" onclick={usar}>Usar este costo</Boton>
  {/snippet}
</Ventana>
