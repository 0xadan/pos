<script lang="ts">
  // Cobros recibidos sin venta (T-DIS-02, decisión 5; RF-80, RF-81, RN-23, CP-51), lienzo C-Cobros-recibidos: la
  // columna de la derecha, en el lugar de los productos, con «Facturar» y «No es venta» por cobro. No es un modal: se
  // sigue vendiendo y el lector suma al ticket (RN-15); Esc o «Productos» la cierran. Solo la pregunta de antes de
  // facturar es un modal.
  import { onDestroy, onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import {
    accionesCobro,
    confirmacionFacturar,
    crearClienteCobrosFacturacion,
    leerTopeConsumidorFinal,
  } from '../../lib/cobrosFacturacion'
  import { cobroComoFactura, type CobroRecibido, type EstadoCuentaCobros } from '../../lib/cobrosRecibidos'
  import { api } from '../../stores/sesion.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import Boton from '../base/Boton.svelte'
  import PanelCobrosRecibidos from '../PanelCobrosRecibidos.svelte'

  let {
    cobros,
    cuentas,
    resaltados,
    pedidas = [],
    cargando,
    actualizando,
    error,
    onActualizar,
    onRecargar,
    onFacturaPedida,
    onPregunta,
    onVistos,
    onCerrar,
  }: {
    cobros: CobroRecibido[]
    cuentas: EstadoCuentaCobros[]
    resaltados: readonly number[]
    /** Cobros con la factura recién pedida. */
    pedidas?: readonly number[]
    cargando: boolean
    actualizando: boolean
    error: string | null
    onActualizar: () => void
    /** Releer la lista tras facturar o marcar «No es venta». */
    onRecargar: () => Promise<void>
    /** Se pidió la factura de un cobro: seguirla hasta que cambie. */
    onFacturaPedida?: (id: number) => void
    /** Hay una pregunta abierta encima de la columna (cuenta como modal). */
    onPregunta: (abierta: boolean) => void
    /** Al cerrarse la columna: los cobros que se mostraron. */
    onVistos: (ids: number[]) => void
    onCerrar: () => void
  } = $props()

  const facturacion = crearClienteCobrosFacturacion(api)
  let topeCentavos = $state<number | null>(null)
  let ocupado = $state(false)
  let errorAccion = $state('')
  // «¿Facturar $X?» encima de la ventana: Esc cierra solo la pregunta.
  let facturarPara = $state<CobroRecibido | null>(null)

  // 409 `pago_anotado`: se pregunta de nuevo y «Facturar igual» confirma.
  let anotadoPara = $state<{ cobro: CobroRecibido; mensaje: string } | null>(null)
  const MENSAJE_ANOTADO = 'Puede ser un pago que ya anotaste a mano. Si lo facturás, la misma plata puede quedar con dos facturas.'

  function pedirFacturar(c: CobroRecibido): void {
    if (c.motivoARevisar === 'pago_anotado') anotadoPara = { cobro: c, mensaje: MENSAJE_ANOTADO }
    else facturarPara = c
  }

  function facturar(c: CobroRecibido, confirmado: boolean): void {
    void ejecutar(async () => {
      try {
        await facturacion.facturar(c.id, confirmado)
      } catch (e) {
        if (!confirmado && e instanceof ErrorApi && e.codigo === 'pago_anotado') {
          anotadoPara = { cobro: c, mensaje: e.message }
          return
        }
        throw e
      }
      onFacturaPedida?.(c.id)
    })
  }

  function cerrarPregunta(): void {
    facturarPara = null
    anotadoPara = null
  }

  $effect(() => {
    const abierta = facturarPara !== null || anotadoPara !== null
    untrack(() => onPregunta(abierta))
  })
  onDestroy(() => {
    onPregunta(false)
    onVistos(cobros.map((c) => c.id))
  })

  /** Esc en la caja: si está la pregunta, la cierra y avisa que ya se usó la tecla. */
  export function volver(): boolean {
    if (facturarPara === null && anotadoPara === null) return false
    cerrarPregunta()
    return true
  }

  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
  })

  function accionesDe(c: CobroRecibido) {
    const rubroId = cuentas.find((x) => x.cuentaCobroId === c.cuentaCobroId)?.rubroId ?? null
    return accionesCobro(cobroComoFactura(c), { rubroId }, topeCentavos)
  }

  async function ejecutar(accion: () => Promise<void>): Promise<void> {
    if (ocupado) return
    ocupado = true
    errorAccion = ''
    try {
      await accion()
      await onRecargar()
    } catch (e) {
      errorAccion = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      ocupado = false
    }
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
  class="flex min-h-0 w-73 shrink-0 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie text-texto text-tinta xl:w-120"
  role="region"
  aria-labelledby="titulo-ventana-cobros"
  data-testid="ventana-cobros-recibidos"
  onmousedown={(ev) => ev.preventDefault()}
>
  <header class="flex shrink-0 items-center gap-2 border-b border-linea py-2 pr-2 pl-3">
    <h2 id="titulo-ventana-cobros" class="m-0 min-w-0 flex-1 truncate text-panel font-bold">Cobros recibidos</h2>
    <Boton tamano="chico" sinFoco icono="derecha" data-testid="ventana-cerrar" onclick={onCerrar}>Productos</Boton>
  </header>
  <PanelCobrosRecibidos
    {cobros}
    {cuentas}
    {resaltados}
    {pedidas}
    {cargando}
    {actualizando}
    {error}
    limite={50}
    {accionesDe}
    {ocupado}
    {errorAccion}
    enVentana
    onFacturar={(id) => {
      const c = cobros.find((x) => x.id === id)
      if (c) pedirFacturar(c)
    }}
    onNoEsVenta={(id) => void ejecutar(() => facturacion.noEsVenta(id))}
    {onActualizar}
  />
</div>

{#if facturarPara !== null}
  {@const c = facturarPara}
  {@const t = confirmacionFacturar(c)}
  <ModalConfirmarSimple
    titulo={t.titulo}
    texto={t.texto}
    detalle={t.detalle}
    verbo={t.verbo}
    testid="modal-facturar-cobro"
    capa="encima"
    alCerrar={cerrarPregunta}
    alConfirmar={() => {
      // {@const} es derivado: el cobro se lee antes de cerrar la pregunta.
      const cobro = c
      cerrarPregunta()
      facturar(cobro, false)
    }}
  />
{/if}

{#if anotadoPara !== null}
  {@const p = anotadoPara}
  <ModalConfirmarSimple
    titulo="Puede ser un pago que ya anotaste"
    texto={p.mensaje}
    detalle="Si es el mismo, ya está contado en su cuenta."
    verbo="Facturar igual"
    testid="modal-pago-anotado"
    capa="encima"
    alCerrar={cerrarPregunta}
    alConfirmar={() => {
      const cobro = p.cobro
      cerrarPregunta()
      facturar(cobro, true)
    }}
  />
{/if}
