<script lang="ts">
  // Al lado de una compra encargada (RF-78, CP-108): mientras compra, con qué se la mandó y cuánto lleva; al terminar, la
  // rendición y las fotos de la boleta. «Leer la boleta» deja la hoja elegida lista en «Leer una boleta con IA»: recién
  // ahí se manda a leer (RF-41). Nada de esto mueve la caja (RN-27).
  import { voyYo } from '../../../celular/lib/compra'
  import { mensajeError } from '../../../lib/api'
  import { formatearPantalla, porcentajeSinCeros } from '../../../lib/dinero'
  import { rendicionPC, urlHoja, type ClienteEncargo, type EncargoPC } from '../../../lib/encargo'
  import { cuandoVisible } from '../../../lib/fechaAR'
  import { vistaDeFoto } from '../../../lib/foto'
  import { hrefGestion } from '../../../lib/gestion'
  import { prepararBoleta } from '../../../stores/boleta.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import { moverEnFila } from '../../../teclado/flechas'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Panel from '../../base/Panel.svelte'
  import Ventana from '../../base/Ventana.svelte'

  interface Props {
    encargo: EncargoPC
    proveedorId: number
    /** El pedido sigue enviado: se puede leer la boleta. */
    abierto: boolean
    encargoApi: Pick<ClienteEncargo, 'hoja'>
  }
  let { encargo, proveedorId, abierto, encargoApi }: Props = $props()

  let elegidaId = $state<number | null>(null)
  let grande = $state(false)
  let ocupado = $state(false)
  let error = $state<string | null>(null)
  let sinArchivo = $state<Record<number, boolean>>({})

  const hojas = $derived(encargo.hojas)
  const i = $derived(Math.max(0, hojas.findIndex((h) => h.id === elegidaId)))
  const hoja = $derived(hojas[i] ?? null)
  const final = $derived(rendicionPC(encargo))
  const yo = $derived(voyYo(encargo))
  const nombre = (n: number): string => (hojas.length <= 1 ? 'la boleta' : `la hoja ${n + 1}`)

  async function leer(): Promise<void> {
    if (ocupado || hoja === null) return
    ocupado = true
    error = null
    try {
      const blob = await encargoApi.hoja(encargo.id, hoja.id)
      const foto = { blob, nombre: `Boleta de ${encargo.comprador}${hojas.length > 1 ? `, hoja ${i + 1}` : ''}`, vista: await vistaDeFoto(blob), pedido: { id: encargo.id, proveedorId } }
      if (prepararBoleta(foto, proveedorId)) irA(hrefGestion('compras', 'boleta'))
      else error = 'Hay otra boleta sin terminar. Guardala o descartala en «Leer una boleta» y volvé.'
    } catch (e) {
      error = mensajeError(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#snippet dato(que: string, valor: string, fuerte = false, testid?: string)}
  <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5 last:border-b-0 {fuerte ? 'font-bold' : ''}">
    <dt>{que}</dt>
    <dd class="m-0 text-right {fuerte ? 'font-extrabold' : 'font-bold'}" data-testid={testid}>{valor}</dd>
  </div>
{/snippet}

<Panel titulo={!encargo.terminada ? 'La compra' : yo ? 'Rendición' : `Rendición de ${encargo.comprador}`} class="shrink-0 xl:w-62.5 2xl:w-75" claseCuerpo="flex min-h-0 flex-col gap-3 overflow-y-auto p-3 {encargo.terminada ? 'max-xl:flex-row max-xl:items-start' : ''}" testid="encargo-panel">
  <!-- Debajo de la tabla (1024), la rendición y la boleta van lado a lado: la tabla se queda con el alto. -->
  <div class="flex shrink-0 flex-col gap-3 max-xl:min-w-0 max-xl:flex-1">
  <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
    {#if encargo.terminada}
      {@render dato('Gastó', formatearPantalla(encargo.gastado), false, 'encargo-gastado')}
      {#if final}
        {@render dato(yo ? 'Llevaste' : 'Le diste', formatearPantalla(encargo.efectivo))}
        {@render dato(final.texto, formatearPantalla(final.importe), true, 'encargo-vuelto')}
      {/if}
    {:else}
      {@render dato('Quién compra', encargo.comprador)}
      {@render dato('Tope', formatearPantalla(encargo.tope))}
      {@render dato(yo ? 'Efectivo que llevás' : 'Efectivo que le diste', formatearPantalla(encargo.efectivo))}
      {@render dato(yo ? 'Avisa desde' : 'Consulta desde', `${porcentajeSinCeros(encargo.consultarDesde)} %`)}
      {@render dato('Ve el último costo', encargo.conCostos ? 'Sí' : 'No')}
      {@render dato('Última respuesta', encargo.ultimaRespuesta === null ? '—' : cuandoVisible(new Date(encargo.ultimaRespuesta)))}
      {@render dato('Lleva', formatearPantalla(encargo.gastado), true, 'encargo-lleva')}
    {/if}
  </dl>
  {#if encargo.terminada}<p class="m-0 text-detalle text-tinta-suave">No mueve la caja.</p>{/if}
  </div>
  {#if encargo.terminada}
    <div class="flex shrink-0 flex-col gap-3 max-xl:min-w-0 max-xl:flex-1">
    <h3 class="m-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Boleta{hojas.length === 0 ? '' : hojas.length === 1 ? ' · 1 foto' : ` · ${hojas.length} fotos`}</h3>
    {#if hojas.length === 0}
      <p class="m-0 text-control text-tinta-suave" data-testid="encargo-sin-fotos">{yo ? 'No sacaste' : `${encargo.comprador} no sacó`} la foto de la boleta.</p>
    {:else}
      <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
      <div class="flex shrink-0 gap-2" role="group" aria-label="Fotos de la boleta" onkeydown={moverEnFila}>
        {#each hojas as h, n (h.id)}
          <button
            type="button"
            class="h-20 min-w-0 flex-1 cursor-pointer xl:h-28 overflow-hidden rounded-control border bg-fondo p-0 {n === i ? 'border-azul shadow-[inset_0_0_0_1px_var(--color-azul)]' : 'border-linea'}"
            aria-pressed={n === i}
            aria-label="Hoja {n + 1}"
            data-testid="encargo-hoja"
            onclick={() => {
              if (n === i) grande = true
              elegidaId = h.id
            }}
          >
            {#if sinArchivo[h.id]}
              <span class="text-detalle text-tinta-suave">No está en esta PC</span>
            {:else}
              <img class="size-full object-contain p-0.5" src={urlHoja(encargo.id, h.id)} alt="Boleta, hoja {n + 1}" onerror={() => (sinArchivo[h.id] = true)} />
            {/if}
          </button>
        {/each}
      </div>
    {/if}
    {#if error}<Aviso tipo="error" titulo={error} rol="alert" testid="encargo-error-boleta" onCerrar={() => (error = null)} />{/if}
    <div class="flex shrink-0 flex-wrap gap-2">
      {#if hoja}<Boton tamano="codigo" data-testid="encargo-ver-hoja" disabled={sinArchivo[hoja.id]} onclick={() => (grande = true)}>Ver grande</Boton>{/if}
      <Boton variante="principal" tamano="codigo" icono="imagen" class="flex-1" data-testid="encargo-leer-boleta" {ocupado} disabled={!abierto || hoja === null || sinArchivo[hoja.id]} onclick={() => void leer()}>Leer {nombre(i)}</Boton>
    </div>
    </div>
  {/if}
</Panel>

{#if grande && hoja}
  <Ventana titulo={hojas.length === 1 ? 'La boleta' : `La boleta, hoja ${i + 1} de ${hojas.length}`} tamano="max-w-195" onCerrar={() => (grande = false)} testid="encargo-hoja-grande">
    <img class="max-h-[70vh] w-full object-contain" src={urlHoja(encargo.id, hoja.id)} alt="Boleta, hoja {i + 1}" />
    {#snippet pie()}<Boton data-foco-inicial onclick={() => (grande = false)}>Volver</Boton>{/snippet}
  </Ventana>
{/if}
