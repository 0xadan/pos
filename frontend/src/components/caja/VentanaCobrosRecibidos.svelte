<script lang="ts">
  // Ventana de cobros recibidos sin venta (T-DIS-02, decisión 5; RF-80, RF-81, RN-23, CP-51). Se abre con
  // el botón de la caja; muestra la lista y, por cobro, «Facturar» y «No es venta». Es un modal más de la
  // caja (lib/modalesCaja, bandera `cobrosRecibidos`): Esc la cierra, el lector se ignora (RN-15).
  import { onMount } from 'svelte'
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
  import MarcoModal from '../marco/MarcoModal.svelte'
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
    onCerrar: () => void
  } = $props()

  const facturacion = crearClienteCobrosFacturacion(api)
  let topeCentavos = $state<number | null>(null)
  let ocupado = $state(false)
  let errorAccion = $state('')
  let cuerpo: HTMLDivElement | undefined = $state()
  // «¿Facturar $X?» encima de la ventana: Esc cierra solo la pregunta.
  let facturarPara = $state<CobroRecibido | null>(null)

  function cerrarPregunta(): void {
    facturarPara = null
    cuerpo?.focus()
  }

  /** Esc en la caja: si está la pregunta, la cierra y avisa que ya se usó la tecla. */
  export function volver(): boolean {
    if (facturarPara === null) return false
    cerrarPregunta()
    return true
  }

  onMount(() => {
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
    // El foco queda en la ventana: lo que se teclea no llega al campo Código.
    cuerpo?.focus()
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

<!-- Lienzo 00f4 (CajaCobrosRecibidos): MarcoModal de 600 px; «Actualizar» y «Ver todos» a la derecha, filtro por cuenta y tarjetas. -->
<MarcoModal titulo="Cobros recibidos" {onCerrar} tamano="h-[42.5em] max-w-[37.5em]" ariaCerrar="Cerrar" idTitulo="titulo-ventana-cobros" testid="ventana-cobros-recibidos" claseCuerpo="flex flex-col overflow-y-auto px-[1.25em] py-[1em]">
  <div class="min-h-0 flex-1 outline-none" tabindex="-1" bind:this={cuerpo}>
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
      onFacturar={(id) => (facturarPara = cobros.find((c) => c.id === id) ?? null)}
      onNoEsVenta={(id) => void ejecutar(() => facturacion.noEsVenta(id))}
      {onActualizar}
    />
  </div>
</MarcoModal>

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
      // {@const} es derivado: el id se lee antes de cerrar la pregunta.
      const id = c.id
      cerrarPregunta()
      void ejecutar(async () => {
        await facturacion.facturar(id)
        onFacturaPedida?.(id)
      })
    }}
  />
{/if}
