<script lang="ts">
  // «Mandar la compra» (láminas Q-Mandar-la-compra; RF-78, RF-94, RN-27): quién va, hasta cuánto, con cuánto efectivo y
  // desde qué aumento consultar. Vienen puestos los valores de la última vez. No pide PIN: queda en la auditoría.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import { centavosAEntrada, porcentajeSinCeros } from '../../../lib/dinero'
  import { datosDeEncargo, type CampoEncargo, type ClienteEncargo, type Comprador } from '../../../lib/encargo'
  import { hrefGestion } from '../../../lib/gestion'
  import { accionError } from '../../../lib/reposicionVista'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Campo from '../../base/Campo.svelte'
  import Cargando from '../../base/Cargando.svelte'
  import ErrorCarga from '../../base/ErrorCarga.svelte'
  import ErrorCampo from '../../base/ErrorCampo.svelte'
  import FilaBotones from '../../base/FilaBotones.svelte'
  import Ventana from '../../base/Ventana.svelte'
  import AjusteLlave from '../../configuracion/AjusteLlave.svelte'

  interface Props {
    pedidoId: number
    /** «Maxiconsumo · 5 productos · $238.980». */
    resumen: string
    encargoApi: Pick<ClienteEncargo, 'opciones' | 'encargar'>
    alMandado: () => void
    /** El pedido ya no es un borrador. */
    alYaEnviado: (mensaje: string) => void
    alCerrar: () => void
  }
  let { pedidoId, resumen, encargoApi, alMandado, alYaEnviado, alCerrar }: Props = $props()

  let compradores = $state.raw<Comprador[] | null>(null)
  let quien = $state<number | null>(null)
  let tope = $state('')
  let efectivo = $state('')
  let consultar = $state('')
  let conCostos = $state(true)
  let ocupado = $state(false)
  let falloCarga = $state<string | null>(null)
  let error = $state<{ campo: CampoEncargo | null; texto: string } | null>(null)
  let dialogo = $state<HTMLDivElement>()

  const elegido = $derived(compradores?.find((c) => c.id === quien) ?? null)
  const soloDueno = $derived(compradores !== null && compradores.every((c) => c.dueno))
  const de = (campo: CampoEncargo): string | undefined => (error?.campo === campo ? error.texto : undefined)

  async function cargar(): Promise<void> {
    falloCarga = null
    try {
      const o = await encargoApi.opciones()
      quien = o.elegido.compradorId
      tope = o.elegido.tope === null ? '' : centavosAEntrada(o.elegido.tope)
      efectivo = o.elegido.efectivo === null ? '' : centavosAEntrada(o.elegido.efectivo)
      consultar = porcentajeSinCeros(o.elegido.consultarDesde)
      conCostos = o.elegido.conCostos
      compradores = o.compradores
      // Recién ahora hay campos: el foco pasa al primero, salvo que ya se haya ido de la ventana.
      await tick()
      if (dialogo?.contains(document.activeElement)) dialogo.querySelector<HTMLInputElement>('[data-testid="mandar-tope"]')?.focus()
    } catch (e) {
      falloCarga = mensajeError(e)
    }
  }
  onMount(() => void cargar())

  async function mandar(): Promise<void> {
    if (ocupado) return
    const d = datosDeEncargo({ compradorId: quien, tope, efectivo, consultar, conCostos })
    if (!d.ok) {
      error = { campo: d.campo, texto: d.error }
      return
    }
    ocupado = true
    error = null
    try {
      await encargoApi.encargar(pedidoId, d.datos)
      alMandado()
    } catch (e) {
      if (e instanceof ErrorApi && accionError(e.codigo) === 'recargar_enviado') alYaEnviado(e.message)
      else error = { campo: null, texto: mensajeError(e) }
    } finally {
      ocupado = false
    }
  }
</script>

<Ventana bind:dialogo titulo="Mandar la compra" tamano="max-w-140" onCerrar={alCerrar} cerrarDeshabilitado={ocupado} testid="modal-mandar-compra">
  {#if falloCarga}
    <ErrorCarga mensaje={falloCarga} onReintentar={() => void cargar()} testid="mandar-no-carga" />
  {:else if compradores === null}
    <Cargando role="status" />
  {:else}
    <form
      id="mandar-compra"
      class="flex flex-col gap-3"
      onsubmit={(ev) => {
        ev.preventDefault()
        void mandar()
      }}
    >
      <div>
        <div class="mb-1 text-detalle font-semibold text-tinta-suave">¿Quién va a comprar?</div>
        <FilaBotones
          etiqueta="¿Quién va a comprar?"
          estirar
          opciones={compradores.toSorted((a, b) => Number(a.dueno) - Number(b.dueno)).map((c) => ({ id: String(c.id), nombre: c.dueno ? 'Voy yo' : c.nombre }))}
          elegido={String(quien ?? '')}
          onElegir={(id) => (quien = Number(id))}
          testid="mandar-quien"
        />
        {#if de('quien')}<ErrorCampo>{de('quien')}</ErrorCampo>{/if}
      </div>
      {#if soloDueno}
        <Aviso tipo="info" titulo="Nadie más puede hacer las compras." texto="Se da el permiso en Configuración › Usuarios y PIN." testid="mandar-sin-nadie" accion={{ texto: 'Ir a Usuarios', href: hrefGestion('configuracion', 'usuarios') }} />
      {/if}
      <div class="grid grid-cols-3 items-start gap-2">
        <Campo rotulo={elegido?.dueno ? 'No gastar más de' : 'Que no gaste más de'} unidad="$" inputmode="decimal" autocomplete="off" data-testid="mandar-tope" bind:value={tope} error={de('tope')} />
        <Campo rotulo={elegido?.dueno ? 'Efectivo que llevás' : 'Efectivo que le das'} unidad="$" inputmode="decimal" autocomplete="off" data-testid="mandar-efectivo" bind:value={efectivo} error={de('efectivo')} />
        <Campo rotulo={elegido?.dueno ? 'Avisarte desde' : 'Consultarte desde'} unidad="% de aumento" inputmode="decimal" autocomplete="off" data-testid="mandar-consultar" bind:value={consultar} error={de('consultar')} />
      </div>
      <AjusteLlave titulo={elegido?.dueno ? 'Ver el último costo' : 'Que vea el último costo'} detalle={elegido?.dueno ? 'En el celular, al lado de cada producto.' : 'Nunca ve precios de venta ni ganancias.'} prendida={conCostos} onCambiar={(v) => (conCostos = v)} testid="mandar-costos" />
      <p class="m-0 text-detalle text-tinta-suave">El efectivo no sale de la caja: el retiro se anota aparte.</p>
      {#if error?.campo === null}<Aviso tipo="error" titulo={error.texto} rol="alert" testid="mandar-error" />{/if}
    </form>
  {/if}
  {#snippet pie()}
    <span class="mr-auto min-w-0 truncate text-detalle text-tinta-suave">{resumen}</span>
    <Boton disabled={ocupado} onclick={alCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="mandar-compra" data-testid="mandar-confirmar" {ocupado} disabled={compradores === null}
      >{elegido === null ? 'Mandar' : elegido.dueno ? 'Mandar a mi celular' : `Mandar a ${elegido.nombre}`}</Boton
    >
  {/snippet}
</Ventana>
