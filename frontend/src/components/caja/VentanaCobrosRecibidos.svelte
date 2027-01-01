<script lang="ts">
  // Cobros recibidos sin venta (T-DIS-02, decisión 5; RF-80, RF-81, RN-23, CP-51), lienzo C-Cobros-recibidos: la
  // columna de la derecha, en el lugar de los productos, con «Facturar» y «No es venta» por cobro. No es un modal: se
  // sigue vendiendo y el lector suma al ticket (RN-15); Esc o «Productos» la cierran. Solo la ventana de «Facturar»
  // (PIN del Dueño, ADR 0111) y la del PIN de «No es venta» (ADR 0084) son modales: ahí la lectura se ignora con sonido de error.
  import { onDestroy, onMount, untrack } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import {
    accionesCobro,
    confirmacionFacturar,
    importeAFacturar,
    crearClienteCobrosFacturacion,
    leerTopeConsumidorFinal,
    pideElPin,
  } from '../../lib/cobrosFacturacion'
  import { formatearPantalla } from '../../lib/dinero'
  import { devolverFoco } from '../../lib/foco'
  import { cobroComoFactura, type CobroRecibido, type EstadoCuentaCobros } from '../../lib/cobrosRecibidos'
  import { api } from '../../stores/sesion.svelte'
  import { operador } from '../../stores/operador.svelte'
  import FacturarCobro from '../cobros/FacturarCobro.svelte'
  import NoEsVentaConPin from '../cobros/NoEsVentaConPin.svelte'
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
    /** Releer la lista: al abrir la columna y tras facturar o marcar «No es venta». */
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
  // La ventana de «Facturar» encima de la columna: Esc cierra solo la ventana.
  let facturarPara = $state<CobroRecibido | null>(null)
  let origenFacturar: HTMLElement | null = null
  let enviandoFactura = false
  let pinNoEsVenta = $state<{ cobro: CobroRecibido; motivo: string } | null>(null)
  let enviandoPin = false
  const sinFacturar = $derived(operador.estado.rol === 'CAJERO')

  async function facturar(id: number, pin: string, confirmar: boolean): Promise<void> {
    await facturacion.facturar(id, pin, confirmar)
    onFacturaPedida?.(id)
  }

  $effect(() => {
    const abierta = facturarPara !== null || pinNoEsVenta !== null
    untrack(() => onPregunta(abierta))
  })
  onDestroy(() => {
    onPregunta(false)
    onVistos(cobros.map((c) => c.id))
  })

  /** Esc en la caja: si está la pregunta, la cierra y avisa que ya se usó la tecla. */
  export function volver(): boolean {
    if (pinNoEsVenta !== null) {
      if (!enviandoPin) pinNoEsVenta = null
      return true
    }
    if (facturarPara === null) return false
    if (!enviandoFactura) {
      facturarPara = null
      void devolverFoco(origenFacturar)
    }
    return true
  }

  onMount(() => {
    void onRecargar() // al abrirse, la lista del momento
    void leerTopeConsumidorFinal(api).then((t) => (topeCentavos = t))
  })

  function accionesDe(c: CobroRecibido) {
    const rubroId = cuentas.find((x) => x.cuentaCobroId === c.cuentaCobroId)?.rubroId ?? null
    const a = accionesCobro(cobroComoFactura(c), { rubroId }, topeCentavos)
    return sinFacturar ? { ...a, facturar: false, aviso: null } : a
  }

  // Primero sin PIN: solo lo pide el backend si el cobro hace esperar a un pago (ADR 0084).
  function noEsVenta(id: number): void {
    const cobro = cobros.find((x) => x.id === id)
    void ejecutar(async () => {
      try {
        await facturacion.noEsVenta(id)
      } catch (e) {
        const motivo = pideElPin(e)
        if (motivo === null || !cobro) throw e
        await operador.alPinRequerido()
        pinNoEsVenta = { cobro, motivo }
      }
    })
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
    ocupado={ocupado || facturarPara !== null}
    {errorAccion}
    enVentana
    {sinFacturar}
    onFacturar={(id, origen) => {
      origenFacturar = origen
      const c = cobros.find((x) => x.id === id)
      if (c) facturarPara = c
    }}
    onNoEsVenta={noEsVenta}
    onVolverARevisar={(id) => void ejecutar(() => facturacion.volverARevisar(id))}
    {onActualizar}
  />
</div>

{#if pinNoEsVenta !== null}
  {@const p = pinNoEsVenta}
  <NoEsVentaConPin
    cobro={p.cobro}
    motivo={p.motivo}
    accion={(pin) => facturacion.noEsVenta(p.cobro.id, pin)}
    onEnviando={(v) => (enviandoPin = v)}
    alTerminar={(r) => {
      pinNoEsVenta = null
      if (r.error) errorAccion = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
      else if (r.hecho) {
        errorAccion = ''
        void onRecargar()
      }
    }}
  />
{/if}

{#if facturarPara !== null}
  {@const c = facturarPara}
  {@const t = confirmacionFacturar(c)}
  <FacturarCobro
    cobro={c}
    titulo={t.titulo}
    filas={[['Cuenta', c.cuentaNombre], ['Importe', formatearPantalla(importeAFacturar(c))]]}
    aviso={t.texto}
    avisoResto={t.resto}
    detalle={t.detalle}
    verbo={t.verbo}
    facturar={(pin, confirmar) => facturar(c.id, pin, confirmar)}
    leerDudas={() => facturacion.leerDudas(c.id)}
    onEnviando={(v) => (enviandoFactura = v)}
    alTerminar={(r) => {
      facturarPara = null
      if (!r.hecho) void devolverFoco(origenFacturar)
      if (r.error) errorAccion = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
      else if (r.hecho) {
        errorAccion = ''
        void onRecargar()
      }
    }}
  />
{/if}
