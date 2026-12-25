<script lang="ts">
  // Bloque de precio del producto (ficha de Productos y alta desde Cargar compra; láminas P-Productos y
  // P-Producto-nuevo): el precio en el recuadro amarillo, que se puede escribir directo (RF-40: lo escrito a mano queda
  // tal cual), y abajo «Calcular desde el costo»: Costo, Impuestos (en una ventana) y Margen. Se calcula solo (espera
  // corta, sin carreras): al cambiar cualquiera se pide el costo final y el precio al backend y el precio se escribe
  // arriba; si se escribe el precio, el margen pasa a ser informativo (lib/precioProducto.margenImplicitoPb) y no vuelve
  // a pisar el precio. Lo que se guarda es el costo final. Solo el Dueño ve costo, impuestos y margen (RN-21:
  // `verCosto`). `fijo` deja precio y costo de solo lectura (producto que toma los del grupo, RF-93) y `soloLectura` es
  // la ficha del Cajero: precio sin costo ni margen.
  import type { Snippet } from 'svelte'
  import { onDestroy, tick, untrack } from 'svelte'
  import { centavosAEntrada, formatearPantalla } from '../../lib/dinero'
  import { crearClienteCostoImpuestos, type PreferenciaImpuestos } from '../../lib/costoImpuestos'
  import { pbDeElegidos } from '../../lib/impuestosCompra'
  import { pbAEntrada } from '../../lib/formProducto'
  import { impuestosCompra } from '../../stores/impuestosCompra.svelte'
  import { centavosDeCampo, margenInicialDeCategoria, type CamposProducto } from '../../lib/formProducto'
  import {
    crearCalculoPrecio,
    gananciaCentavos,
    actuaPisoDeCosto, margenImplicitoPb,
    textoMargenImplicito,
    type EntradaPrecio,
    type EstadoPrecio,
  } from '../../lib/precioProducto'
  import type { Categoria, ClienteProductos } from '../../lib/productosApi'
  import { crearClienteProveedores } from '../../lib/proveedores'
  import { api } from '../../stores/sesion.svelte'
  import Icono from '../base/Icono.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'
  import ModalImpuestosCosto from './ModalImpuestosCosto.svelte'

  interface Props {
    campos: CamposProducto
    categorias: Categoria[]
    productosApi: Pick<ClienteProductos, 'precioSugerido'>
    /** Solo el Dueño ve el costo, los impuestos y el margen (RN-21). */
    verCosto: boolean
    /** Producto ya guardado: su costo es el final, así que arranca en «Ya incluidos». */
    existente: boolean
    campoPrecio?: HTMLInputElement
    /** Aviso ámbar bajo el cálculo («Este precio es del grupo…»). */
    aviso?: Snippet
    /** Precio y costo de solo lectura: el producto toma los del grupo (alta con grupo elegido). */
    fijo?: boolean
    /** Ficha del Cajero: el precio como texto grande, sin costo ni margen (RN-21). */
    soloLectura?: boolean
    /** A la derecha del precio en el recuadro amarillo («Cambió hace 7 días»). */
    notaPrecio?: string
    /** Nombre del producto, para el título de la ventana de impuestos. */
    nombre?: string
    /** Entre el recuadro del precio y el cálculo: el grupo de precio de la ficha. */
    bajoPrecio?: Snippet
  }
  let {
    campos = $bindable(),
    categorias,
    productosApi,
    verCosto,
    existente,
    campoPrecio = $bindable(),
    aviso,
    fijo = false,
    soloLectura = false,
    notaPrecio = '',
    nombre = '',
    bajoPrecio,
  }: Props = $props()

  let impuestosAbiertos = $state(false)

  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)

  // IVA y otros impuestos se guardan como porcentaje (T-NUE-26). Un producto guardado con impuestos tildados de la
  // lista de Configuración los trae en `campos.impuestosIds` hasta que se tocan.
  void impuestosCompra.cargar()
  const lista = $derived(impuestosCompra.lista)
  const elegidos = $derived(campos.impuestosIds ?? [])
  const pbElegidos = $derived(pbDeElegidos(lista, elegidos))
  const otrosPb = $derived(campos.costoOtrosPb ?? pbElegidos.otrosPb)
  const otros = $derived(pbAEntrada(otrosPb))
  // «Margen %»: arranca con el de la categoría; lo tipeado vale hasta que cambie la categoría (derivado escribible).
  // Un producto que ya tiene costo y precio abre con su margen real (no con el de la categoría), para que el renglón
  // cierre con el precio que se ve arriba; al cambiar de categoría vuelve a valer el margen de la categoría nueva.
  // La ficha carga el producto después de montar: se recuerda la categoría con la que llegó (variable común, no estado).
  let categoriaCargada: CamposProducto['categoriaId'] | null = null
  let margen = $derived.by(() => {
    const deCategoria = margenInicialDeCategoria(campos.categoriaId, categorias)
    if (!existente) return deCategoria
    // Sin categoría (la ficha de un grupo de precio) vale el margen real del costo y el precio con los que abre.
    if (campos.categoriaId) {
      if (categoriaCargada === null) categoriaCargada = campos.categoriaId
      if (campos.categoriaId !== categoriaCargada) return deCategoria
    }
    const real = untrack(() =>
      textoMargenImplicito(margenImplicitoPb(costoFinal, centavosDeCampo(campos.tipo === 'PESABLE' ? campos.precioKg : campos.precio))),
    )
    return real !== '' ? real : deCategoria
  })
  let estado = $state<EstadoPrecio>({ fase: 'inactivo' })
  let costoFinalApi = $state<number | null>(null)
  let precioAMano = false
  /** La persona cambió costo, impuestos o margen y el precio que sale de eso todavía no se escribió. */
  let faltaPrecio = false
  let tocoImpuestos = false

  const pesable = $derived(campos.tipo === 'PESABLE')
  const ivaPb = $derived(campos.costoIvaPb ?? pbElegidos.ivaPb)
  const modo = $derived(ivaPb > 0 || otrosPb > 0 ? 'SUMAR' : 'FINAL')
  const precioTexto = $derived(pesable ? campos.precioKg : campos.precio)
  const precioCentavos = $derived(centavosDeCampo(precioTexto))
  const costoFinal = $derived(modo === 'FINAL' ? centavosDeCampo(campos.costo) : costoFinalApi)
  const hayCosto = $derived(costoFinal !== null && costoFinal > 0)
  const ganancia = $derived(gananciaCentavos(costoFinal, precioCentavos))
  const errorCalculo = $derived(estado.fase === 'error' ? estado.mensaje : null)

  function entrada(): EntradaPrecio {
    return { tipo: campos.tipo, costo: campos.costo, modo, ivaPb, otros, margen, categoriaId: campos.categoriaId }
  }

  function escribirPrecio(centavos: number): void {
    const texto = centavosAEntrada(centavos)
    if (pesable) campos.precioKg = texto
    else campos.precio = texto
  }

  // svelte-ignore state_referenced_locally
  const calculo = crearCalculoPrecio({ costoApi, productosApi }, (e) => {
    estado = e
    if (e.fase === 'listo') {
      costoFinalApi = e.costoFinalCentavos
      if (e.precioCentavos !== null) {
        escribirPrecio(e.precioCentavos)
        precioAMano = faltaPrecio = false
      } else if (precioAMano) {
        margen = textoMargenImplicito(margenImplicitoPb(modo === 'FINAL' ? centavosDeCampo(campos.costo) : e.costoFinalCentavos, centavosDeCampo(pesable ? campos.precioKg : campos.precio)))
      }
    } else if (e.fase === 'error') {
      costoFinalApi = e.costoFinalCentavos
    }
  })

  /** Cambió costo, impuestos, otros o margen: se pide el cálculo (después de que el valor ya está en el estado). */
  async function recalcular(): Promise<void> {
    faltaPrecio = true
    await tick()
    calculo.programar(entrada())
  }

  // Un producto guardado con impuestos tildados abre con su costo sin impuestos: se pide el costo final (solo el
  // costo: el precio guardado no se toca) para que la línea de abajo y el margen cierren.
  let netoVisto = ''
  $effect(() => {
    if (!verCosto || !existente || modo !== 'SUMAR') return
    const clave = `${campos.costo}|${elegidos.join(',')}|${ivaPb}|${otrosPb}`
    if (clave === netoVisto || untrack(() => tocoImpuestos)) return
    netoVisto = clave
    untrack(() => {
      if (costoFinalApi !== null) return
      precioAMano = true
      calculo.programar(entrada(), { soloCosto: true })
    })
  })

  async function alEscribirPrecio(): Promise<void> {
    await tick()
    precioAMano = true
    faltaPrecio = false
    calculo.precioAMano()
    const pb = margenImplicitoPb(costoFinal, precioCentavos)
    if (pb !== null) margen = textoMargenImplicito(pb)
  }

  // Un producto nuevo con proveedor arranca como pasa los precios ese proveedor (RF-92), mientras no se toquen los
  // impuestos a mano. Un producto guardado ya tiene el costo final.
  let fichas: Promise<Map<number, PreferenciaImpuestos>> | null = null
  async function preferenciaDe(id: number): Promise<PreferenciaImpuestos | null> {
    fichas ??= proveedoresApi.listarFichas(false).then(
      (l) => new Map(l.map((f) => [f.id, { costoSinImpuestos: f.costoSinImpuestos, ivaPb: f.ivaPb, otrosImpuestosPb: f.otrosImpuestosPb }])),
      () => new Map<number, PreferenciaImpuestos>(),
    )
    return (await fichas).get(id) ?? null
  }
  let proveedorVisto: number | null = null
  $effect(() => {
    const id = campos.proveedorId
    if (!verCosto || existente || id === proveedorVisto) return
    proveedorVisto = id
    if (id === null || tocoImpuestos) return
    void preferenciaDe(id).then((p) => {
      if (p === null || tocoImpuestos || campos.proveedorId !== id) return
      void impuestosCompra.cargar().then(() => {
        if (tocoImpuestos || campos.proveedorId !== id) return
        campos.impuestosIds = []
        campos.costoIvaPb = p.costoSinImpuestos ? p.ivaPb : null
        campos.costoOtrosPb = p.costoSinImpuestos ? p.otrosImpuestosPb : null
        if (campos.costo.trim() !== '') void recalcular()
      })
    })
  })

  /** Costo que se guarda: el costo final (con impuestos sumados si falta sumarlos). Espera el precio si se está calculando. */
  export async function costoAGuardar(): Promise<{ ok: true; costo: string; netoCentavos?: number; ivaPb?: number; otrosPb?: number } | { ok: false; error: string }> {
    if (!verCosto || (modo === 'FINAL' && !faltaPrecio) || campos.costo.trim() === '' || campos.tipo === 'PRECIO_LIBRE') return { ok: true, costo: campos.costo }
    if (centavosDeCampo(campos.costo) === null) return { ok: false, error: 'El costo no es válido.' }
    // Guardar no toca el precio por su cuenta (RF-40): solo se espera el que la persona dejó calculándose.
    calculo.programar(entrada(), { soloCosto: !faltaPrecio })
    const e = await calculo.terminar()
    if (e.fase === 'listo' && modo === 'FINAL') return { ok: true, costo: campos.costo }
    if (e.fase === 'listo' && e.costoFinalCentavos !== null) {
      const neto = centavosDeCampo(campos.costo)
      return {
        ok: true,
        costo: centavosAEntrada(e.costoFinalCentavos),
        ...(neto === null ? {} : { netoCentavos: neto, ivaPb, otrosPb }),
      }
    }
    return { ok: false, error: e.fase === 'error' ? e.mensaje : modo === 'FINAL' ? 'No se pudo calcular el precio.' : 'No se pudo calcular el costo final.' }
  }

  /**
   * Tras guardar. `conservar`: la ficha del producto ya recargó el costo sin impuestos y sus etiquetas, así que no se
   * destildan, el precio no se toca y se vuelve a pedir el costo final; sin él (grupo elegido en el alta, alta desde la compra)
   * el campo Costo pasa a ser el final y no queda nada tildado.
   */
  export function reiniciar(conservar = false): void {
    calculo.cancelar()
    if (!conservar) {
      campos.impuestosIds = []
      campos.costoIvaPb = campos.costoOtrosPb = null
    }
    tocoImpuestos = faltaPrecio = false
    netoVisto = ''
    // Con impuestos sumados, el costo final recién guardado queda a la vista (y el margen sobre él) hasta que llega el nuevo.
    precioAMano = conservar && verCosto && modo === 'SUMAR'
    if (precioAMano) calculo.programar(entrada(), { soloCosto: true })
    else costoFinalApi = null
  }

  function usarCosto(costo: string, iva: number, otrosImpuestos: number): void {
    impuestosAbiertos = false
    tocoImpuestos = true
    campos.costo = costo
    campos.impuestosIds = []
    campos.costoIvaPb = iva
    campos.costoOtrosPb = otrosImpuestos
    costoFinalApi = null
    netoVisto = ''
    void recalcular()
  }

  const textoIva = (pb: number): string => `IVA ${pbAEntrada(pb)} %`
  const textoImpuestos = $derived(
    modo === 'FINAL' ? 'Incluidos' : `+ ${[...(ivaPb > 0 ? [textoIva(ivaPb)] : []), ...(otrosPb > 0 ? [`${pbAEntrada(otrosPb)} %`] : [])].join(' + ')}`,
  )
  const calculado = $derived(estado.fase === 'listo' && estado.precioCentavos !== null)
  const sugerido = $derived(estado.fase === 'listo' ? (estado.sugerido ?? null) : null)
  /** Múltiplo del redondeo (lo da «precio-sugerido»): «se redondea al más cercano, de a $50». */
  let multiplo = $state<number | null>(null)
  $effect(() => {
    if (sugerido !== null) multiplo = sugerido.multiploCentavos
  })
  const textoRedondeo = $derived(multiplo === null ? 'al más cercano' : `al más cercano, de a ${formatearPantalla(multiplo)}`)
  /** El piso del costo subió el redondeo: «al más cercano» sería mentira (ADR 0110). */
  const piso = $derived(
    sugerido?.sinRedondearCentavos !== undefined && costoFinal !== null && actuaPisoDeCosto(sugerido.sinRedondearCentavos, sugerido.precioCentavos, sugerido.multiploCentavos, costoFinal),
  )
  const TEXTO_PISO = 'Redondeado hacia arriba para no quedar bajo el costo'
  /** «31,6»: el porcentaje con un decimal, mitad lejos de cero. */
  const unDecimal = (pb: number): string => `${pb < 0 ? '-' : ''}${pbAEntrada(Math.floor((Math.abs(pb) + 5) / 10) * 10)}`
  const gananciaPb = $derived(margenImplicitoPb(costoFinal, precioCentavos))
  const desglose = $derived(estado.fase === 'listo' ? estado.desglose : null)

  // Un producto guardado abre con el margen que se había pedido: si el precio guardado es el que sale del margen de la
  // categoría, va ese (P-Productos: «30», aunque se gane 31,6 % por el redondeo). De paso se conoce el múltiplo.
  let margenMirado = false
  $effect(() => {
    if (!verCosto || !existente || margenMirado || !hayCosto || costoFinal === null || !campos.categoriaId) return
    margenMirado = true
    const final = costoFinal
    const categoriaId = campos.categoriaId
    const deCategoria = margenInicialDeCategoria(categoriaId, categorias)
    void productosApi.precioSugerido(final, categoriaId, null).then(
      (s) => {
        multiplo = s.multiploCentavos
        if (deCategoria !== '' && s.precioCentavos === untrack(() => precioCentavos)) margen = deCategoria
        else if (!untrack(() => tocoImpuestos)) margen = margen === '' ? margen : unDecimal(untrack(() => gananciaPb) ?? 0)
      },
      () => {},
    )
  })

  export function enfocarPrecio(): void {
    campoPrecio?.focus()
  }

  onDestroy(() => calculo.cancelar())

</script>

<div class="flex flex-col gap-2.5 text-texto" data-testid="bloque-precio">
  <div class="flex items-end justify-between gap-2 rounded-bloque bg-amarillo px-3 py-2 text-azul-oscuro">
    <div class="flex min-w-0 flex-1 flex-col gap-0.5">
      <label class="text-detalle font-bold" for={pesable ? 'prod-preciokg' : 'prod-precio'}>{pesable ? 'Precio por kg' : 'Precio de venta'}</label>
      {#if soloLectura || fijo}
        <p class="m-0 text-precio leading-none font-black tracking-[-0.02em]" data-testid="precio-solo-lectura">{precioCentavos === null ? '—' : formatearPantalla(precioCentavos)}</p>
      {:else if pesable}
        <CampoConUnidad diseno="precio" id="prod-preciokg" bind:valor={campos.precioKg} bind:campo={campoPrecio} prefijo="$" importe placeholder="0" alEditar={() => void alEscribirPrecio()} />
      {:else}
        <CampoConUnidad diseno="precio" id="prod-precio" bind:valor={campos.precio} bind:campo={campoPrecio} prefijo="$" importe placeholder="0" alEditar={() => void alEscribirPrecio()} />
      {/if}
    </div>
    {#if calculado}
      <span class="shrink-0 self-center text-detalle font-bold">Calculado: costo + margen</span>
    {:else if notaPrecio !== ''}
      <span class="shrink-0 self-center text-detalle font-bold">{notaPrecio}</span>
    {/if}
  </div>
  {#if aviso}{@render aviso()}{/if}
  {#if bajoPrecio}{@render bajoPrecio()}{/if}
  {#if verCosto}
    <div class="flex flex-col gap-2" data-testid="calcular-desde-costo">
      <h4 class="sr-only">Calcular desde el costo</h4>
      <!-- En una columna angosta, de a dos: así el margen con decimales no se corta. -->
      <div class="@container">
      <div class="grid grid-cols-[minmax(0,.95fr)_minmax(0,1.25fr)_minmax(0,1fr)] items-start gap-2.5 @max-[300px]:grid-cols-2">
        <div class="flex min-w-0 flex-col gap-0.75">
          <label class="truncate text-minimo font-semibold text-tinta-suave" for="prod-costo">{pesable ? 'Costo por kg' : 'Costo'}</label>
          <CampoConUnidad diseno="base" id="prod-costo" bind:valor={campos.costo} sufijo="$" importe placeholder="0" alEditar={() => void recalcular()} />
        </div>
        <div class="flex min-w-0 flex-col gap-0.75">
          <span class="truncate text-minimo font-semibold text-tinta-suave" id="titulo-impuestos-costo">Impuestos</span>
          <button
            type="button"
            class="flex h-8.5 min-w-0 cursor-pointer items-center justify-between gap-1 rounded-control border border-borde-control bg-superficie px-2.5 text-left text-texto font-medium"
            aria-labelledby="titulo-impuestos-costo"
            disabled={fijo}
            data-testid="impuestos-abrir"
            onclick={() => (impuestosAbiertos = true)}
          >
            <span class="truncate">{textoImpuestos}</span>
            <Icono nombre="abajo" tamano={15} class="shrink-0 text-tinta-suave" />
          </button>
        </div>
        <div class="flex min-w-0 flex-col gap-0.75">
          <label class="truncate text-minimo font-semibold text-tinta-suave" for="prod-margen-calculo">Margen</label>
          <CampoConUnidad diseno="base" id="prod-margen-calculo" bind:valor={margen} sufijo="%" alEditar={() => void recalcular()} />
        </div>
      </div>
      </div>
      {#if errorCalculo}
        <p class="m-0 text-minimo font-semibold text-error" role="alert" data-testid="precio-calculo-error">✕ {errorCalculo}</p>
      {:else if hayCosto && costoFinal !== null}
        <div>
          <p class="m-0 text-control font-bold" role="status" data-testid="costo-final-ganancia">
            {existente ? 'Costo' : 'Costo final'} {formatearPantalla(costoFinal)}{#if ganancia !== null}&nbsp;·&nbsp;{ganancia < 0 ? 'Perdés' : 'Ganás'} {formatearPantalla(Math.abs(ganancia))}{#if gananciaPb !== null}&nbsp;({unDecimal(gananciaPb)} %){/if}{/if}
          </p>
          {#if multiplo !== 0}
          <p class="m-0 text-detalle text-tinta-suave" data-testid="impuestos-ayuda">
            {#if !existente && sugerido?.sinRedondearCentavos !== undefined}
              Pediste {unDecimal(sugerido.margenPb)} %: daba {formatearPantalla(sugerido.sinRedondearCentavos)}{#if piso}. {TEXTO_PISO}.{:else}&#32;y se redondea {textoRedondeo}.{/if}
            {:else}
              El precio calculado se redondea {textoRedondeo}.
            {/if}
          </p>
          {/if}
        </div>
      {:else if estado.fase === 'calculando'}
        <p class="m-0 text-detalle text-tinta-suave" role="status">Calculando…</p>
      {:else}
        <p class="m-0 text-detalle text-tinta-suave" data-testid="precio-sin-costo">Sin costo: escribí el precio, o cargá el costo y el margen y se calcula solo.</p>
      {/if}
      {#if !existente && !errorCalculo && hayCosto && costoFinal !== null && precioCentavos !== null}
        {@const neto = centavosDeCampo(campos.costo)}
        <h4 class="m-0 mt-1 border-b border-linea pb-1 text-control font-bold text-azul">Cómo sale el precio</h4>
        <dl class="m-0 rounded-control border border-linea text-control *:flex *:justify-between *:gap-2 *:border-b *:border-linea-renglon *:px-2.5 *:py-1 [&_dd]:m-0 [&_dd]:font-bold" data-testid="como-sale-precio">
          {#if modo === 'SUMAR' && neto !== null && desglose !== null}
            <div><dt>Costo</dt><dd>{formatearPantalla(neto)}</dd></div>
            {#if ivaPb > 0}<div><dt>{textoIva(ivaPb)}</dt><dd>+ {formatearPantalla(desglose.ivaCentavos)}</dd></div>{/if}
            {#if otrosPb > 0}<div><dt>Otros impuestos {pbAEntrada(otrosPb)} %</dt><dd>+ {formatearPantalla(desglose.otrosImpuestosCentavos)}</dd></div>{/if}
          {/if}
          <div><dt>Costo final</dt><dd>{formatearPantalla(costoFinal)}</dd></div>
          {#if sugerido?.margenCentavos !== undefined && sugerido.redondeoCentavos !== undefined}
            <div><dt>Margen {unDecimal(sugerido.margenPb)} %</dt><dd>+ {formatearPantalla(sugerido.margenCentavos)}</dd></div>
            {#if multiplo !== 0}<div><dt>{piso ? 'Redondeo para cubrir el costo' : `Redondeo ${textoRedondeo}`}</dt><dd>{sugerido.redondeoCentavos < 0 ? '−' : '+'} {formatearPantalla(Math.abs(sugerido.redondeoCentavos))}</dd></div>{/if}
          {:else if ganancia !== null}
            <div><dt>{ganancia < 0 ? 'Pérdida' : 'Ganancia'}</dt><dd>{formatearPantalla(Math.abs(ganancia))}</dd></div>
          {/if}
          <div class="border-b-0! font-extrabold"><dt>Precio de venta</dt><dd>{formatearPantalla(precioCentavos)}</dd></div>
        </dl>
      {/if}
    </div>
  {/if}
</div>
{#if impuestosAbiertos}
  <ModalImpuestosCosto {nombre} costo={campos.costo} {ivaPb} {otrosPb} {costoApi} onCerrar={() => (impuestosAbiertos = false)} onUsar={usarCosto} />
{/if}
