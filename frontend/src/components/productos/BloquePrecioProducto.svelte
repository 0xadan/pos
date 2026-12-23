<script lang="ts">
  // Bloque de precio del producto, forma B (T-DIS-21; mejora-interfaz-3, 09c): «Precio de venta» (o «Precio por kg»)
  // arriba, grande y solo: se puede escribir directo sin tocar nada más (RF-40: lo escrito a mano queda tal cual). Abajo,
  // «Calcular desde el costo» en un renglón: Costo → Impuestos [Ya incluidos | + IVA 21 % | + IVA 10,5 %] + Otros % →
  // Margen %. Se calcula solo (espera corta, sin carreras): al cambiar cualquiera de esos cuatro se pide el costo final
  // y el precio al backend y el precio se escribe arriba; si se escribe el precio, el margen pasa a ser informativo
  // (lib/precioProducto.margenImplicitoPb) y no vuelve a pisar el precio. Lo que se guarda es el costo final. Solo el
  // Dueño ve costo, impuestos y margen (RN-21: `verCosto`).
  // T-DIS-23 (RF-93): el cálculo va siempre a la vista (sin título); a la derecha del precio entra la fila del grupo de
  // precio (`grupo`), debajo el aviso ámbar (`aviso`); `fijo` deja precio y costo de solo lectura (producto que toma los
  // del grupo) y `soloLectura` es la ficha del Cajero: precio grande sin costo ni margen.
  import type { Snippet } from 'svelte'
  import { onDestroy, tick, untrack } from 'svelte'
  import { centavosAEntrada, formatearPantalla } from '../../lib/dinero'
  import { crearClienteCostoImpuestos, type PreferenciaImpuestos } from '../../lib/costoImpuestos'
  import { alternarImpuesto, idsDePreferencia, pbDeElegidos, rotuloImpuesto } from '../../lib/impuestosCompra'
  import { pbAEntrada } from '../../lib/formProducto'
  import { impuestosCompra } from '../../stores/impuestosCompra.svelte'
  import { centavosDeCampo, margenInicialDeCategoria, type CamposProducto } from '../../lib/formProducto'
  import {
    crearCalculoPrecio,
    gananciaCentavos,
    margenImplicitoPb,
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
    /** Recuadros de 56 y texto 20 (alta desde la compra). */
    modal?: boolean
    campoPrecio?: HTMLInputElement
    /** Fila «Grupo de precio» a la derecha del precio (RF-93). */
    grupo?: Snippet
    /** Aviso ámbar bajo el cálculo («Este precio es del grupo…»). */
    aviso?: Snippet
    /** Precio y costo de solo lectura: el producto toma los del grupo (alta con grupo elegido). */
    fijo?: boolean
    /** Ficha del Cajero: el precio como texto grande, sin costo ni margen (RN-21). */
    soloLectura?: boolean
    /** Columna angosta (ficha del grupo): el cálculo va en una grilla de 2 columnas y el precio a todo el ancho. */
    angosto?: boolean
    /** Ficha en el panel de la derecha (lienzo 00f4): sin tarjeta, precio de 56 de alto, costo → IVA → otros → margen en un renglón de 44. */
    panel?: boolean
    /** Ficha de Productos (lienzo «desde cero»): recuadro amarillo, costo, impuestos en una ventana y margen. */
    ficha?: boolean
    /** A la derecha del precio en el recuadro amarillo («Cambió hace 7 días»). */
    notaPrecio?: string
    /** Nombre del producto, para el título de la ventana de impuestos. */
    nombre?: string
    /** Entre el recuadro del precio y el cálculo: el grupo de precio de la ficha. */
    bajoPrecio?: Snippet
    /** Solo en el panel: va a la derecha de «Costo final … Ganás …» (el enlace «Antes $X · Historial»). */
    pie?: Snippet
  }
  let {
    campos = $bindable(),
    categorias,
    productosApi,
    verCosto,
    existente,
    modal = false,
    campoPrecio = $bindable(),
    grupo,
    aviso,
    fijo = false,
    soloLectura = false,
    angosto = false,
    panel = false,
    pie,
    ficha = false,
    notaPrecio = '',
    nombre = '',
    bajoPrecio,
  }: Props = $props()

  let impuestosAbiertos = $state(false)

  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)

  // Impuestos que falta sumarle al costo: etiquetas que se tildan (la lista se arma en Configuración › Precios y
  // stock). Ninguna tildada = el costo ya es el final. Viven en `campos.impuestosIds` para que la ficha los guarde.
  void impuestosCompra.cargar()
  const lista = $derived(impuestosCompra.lista)
  const elegidos = $derived(campos.impuestosIds ?? [])
  const pbElegidos = $derived(pbDeElegidos(lista, elegidos))
  // La ficha guarda IVA y otros impuestos como porcentaje (T-NUE-26); el resto de las pantallas, por impuestos cargados.
  const otrosPb = $derived(ficha ? (campos.costoOtrosPb ?? pbElegidos.otrosPb) : pbElegidos.otrosPb)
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
      textoMargenImplicito(margenImplicitoPb(centavosDeCampo(campos.costo), centavosDeCampo(campos.tipo === 'PESABLE' ? campos.precioKg : campos.precio))),
    )
    return real !== '' ? real : deCategoria
  })
  let estado = $state<EstadoPrecio>({ fase: 'inactivo' })
  let costoFinalApi = $state<number | null>(null)
  let precioAMano = false
  let tocoImpuestos = false

  const pesable = $derived(campos.tipo === 'PESABLE')
  /** Solo los productos por unidad van en grupos (RF-93): pesables y precio libre no llevan la fila. */
  /** Panel con el costo a la vista: Costo + IVA + Otros + Margen = Precio, en un renglón. */
  const enCuenta = $derived(panel && verCosto && !soloLectura)
  const conGrupo = $derived(grupo !== undefined && campos.tipo === 'NORMAL' && !modal)
  const ivaPb = $derived(ficha ? (campos.costoIvaPb ?? pbElegidos.ivaPb) : pbElegidos.ivaPb)
  const modo = $derived((ficha ? ivaPb > 0 || otrosPb > 0 : elegidos.some((id) => lista.some((i) => i.id === id))) ? 'SUMAR' : 'FINAL')
  const precioTexto = $derived(pesable ? campos.precioKg : campos.precio)
  const precioCentavos = $derived(centavosDeCampo(precioTexto))
  const costoFinal = $derived(modo === 'FINAL' ? centavosDeCampo(campos.costo) : costoFinalApi)
  const hayCosto = $derived(costoFinal !== null && costoFinal > 0)
  const ganancia = $derived(gananciaCentavos(costoFinal, precioCentavos))
  const margenVisible = $derived(textoMargenImplicito(margenImplicitoPb(costoFinal, precioCentavos)))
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
        precioAMano = false
      } else if (precioAMano) {
        margen = textoMargenImplicito(margenImplicitoPb(modo === 'FINAL' ? centavosDeCampo(campos.costo) : e.costoFinalCentavos, centavosDeCampo(pesable ? campos.precioKg : campos.precio)))
      }
    } else if (e.fase === 'error') {
      costoFinalApi = e.costoFinalCentavos
    }
  })

  /** Cambió costo, impuestos, otros o margen: se pide el cálculo (después de que el valor ya está en el estado). */
  async function recalcular(): Promise<void> {
    await tick()
    calculo.programar(entrada())
  }

  function alternar(id: number): void {
    tocoImpuestos = true
    campos.impuestosIds = alternarImpuesto(lista, elegidos, id)
    void recalcular()
  }

  // Un producto guardado con impuestos tildados abre con su costo sin impuestos: se pide el costo final (solo el
  // costo: el precio guardado no se toca) para que la línea de abajo y el margen cierren.
  let netoVisto = ''
  $effect(() => {
    if (!verCosto || !existente || modo !== 'SUMAR' || (!ficha && lista.length === 0)) return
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
        if (ficha) {
          campos.impuestosIds = []
          campos.costoIvaPb = p.costoSinImpuestos ? p.ivaPb : null
          campos.costoOtrosPb = p.costoSinImpuestos ? p.otrosImpuestosPb : null
        } else campos.impuestosIds = p.costoSinImpuestos ? idsDePreferencia(impuestosCompra.lista, p.ivaPb, p.otrosImpuestosPb) : []
        if (campos.costo.trim() !== '') void recalcular()
      })
    })
  })

  /** Costo que se guarda: el costo final (con impuestos sumados si falta sumarlos). Espera el cálculo si está en curso. */
  export async function costoAGuardar(): Promise<{ ok: true; costo: string; netoCentavos?: number; impuestosIds?: number[]; ivaPb?: number; otrosPb?: number } | { ok: false; error: string }> {
    if (!verCosto || modo === 'FINAL' || campos.costo.trim() === '' || campos.tipo === 'PRECIO_LIBRE') return { ok: true, costo: campos.costo }
    if (centavosDeCampo(campos.costo) === null) return { ok: false, error: 'El costo no es válido.' }
    // Con el precio escrito a mano se calcula solo el costo final: guardar no toca el precio (RF-40).
    calculo.programar(entrada(), { soloCosto: precioAMano })
    const e = await calculo.terminar()
    if (e.fase === 'listo' && e.costoFinalCentavos !== null) {
      const neto = centavosDeCampo(campos.costo)
      return {
        ok: true,
        costo: centavosAEntrada(e.costoFinalCentavos),
        ...(neto === null ? {} : ficha ? { netoCentavos: neto, ivaPb, otrosPb } : { netoCentavos: neto, impuestosIds: elegidos.filter((id) => lista.some((i) => i.id === id)) }),
      }
    }
    return { ok: false, error: e.fase === 'error' ? e.mensaje : 'No se pudo calcular el costo final.' }
  }

  /**
   * Tras guardar. `conservar`: la ficha del producto ya recargó el costo sin impuestos y sus etiquetas, así que no se
   * destildan; sin él (grupo de precio, alta desde la compra) el campo Costo pasa a ser el final y no queda nada tildado.
   */
  export function reiniciar(conservar = false): void {
    calculo.cancelar()
    if (!conservar) {
      campos.impuestosIds = []
      campos.costoIvaPb = campos.costoOtrosPb = null
    }
    tocoImpuestos = false
    costoFinalApi = null
    precioAMano = false
    netoVisto = ''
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
  /** Múltiplo del redondeo (lo da «precio-sugerido»): «se redondea hacia arriba a $50». */
  let multiplo = $state<number | null>(null)
  $effect(() => {
    if (sugerido !== null) multiplo = sugerido.multiploCentavos
  })
  const textoRedondeo = $derived(multiplo === null || multiplo === 0 ? 'hacia arriba' : `hacia arriba a ${formatearPantalla(multiplo)}`)
  /** «31,6»: el porcentaje con un decimal, mitad lejos de cero. */
  const unDecimal = (pb: number): string => `${pb < 0 ? '-' : ''}${pbAEntrada(Math.floor((Math.abs(pb) + 5) / 10) * 10)}`
  const gananciaPb = $derived(margenImplicitoPb(costoFinal, precioCentavos))
  const desglose = $derived(estado.fase === 'listo' ? estado.desglose : null)

  // Un producto guardado abre con el margen que se había pedido: si el precio guardado es el que sale del margen de la
  // categoría, va ese (P-Productos: «30», aunque se gane 31,6 % por el redondeo). De paso se conoce el múltiplo.
  let margenMirado = false
  $effect(() => {
    if (!ficha || !verCosto || !existente || margenMirado || !hayCosto || costoFinal === null || !campos.categoriaId) return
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

{#snippet campoDelPrecio()}
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for={pesable ? 'prod-preciokg' : 'prod-precio'}>{pesable ? 'Precio por kg' : 'Precio de venta'}</label>
      {#if soloLectura}
        <p class="m-0 flex h-[1.6em] items-center text-[2.5em] leading-[normal] font-extrabold tabular-nums" data-testid="precio-solo-lectura">{precioCentavos === null ? '—' : formatearPantalla(precioCentavos).replace('$', '$ ')}</p>
      {:else}
        <fieldset disabled={fijo} class="m-0 min-w-0 border-0 p-0 {modal ? 'w-[16em] max-w-full' : angosto || panel ? 'w-full' : 'w-[15em] max-w-full'}">
          {#if pesable}
            <CampoConUnidad id="prod-preciokg" bind:valor={campos.precioKg} bind:campo={campoPrecio} prefijo="$" grande={modal} precio={!modal} chico={panel} importe {modal} placeholder={panel ? '0' : undefined} alEditar={() => void alEscribirPrecio()} />
          {:else}
            <CampoConUnidad id="prod-precio" bind:valor={campos.precio} bind:campo={campoPrecio} prefijo="$" grande={modal} precio={!modal} chico={panel} importe {modal} placeholder={panel ? '0' : undefined} alEditar={() => void alEscribirPrecio()} />
          {/if}
        </fieldset>
      {/if}
    </div>
{/snippet}

{#snippet nexo(mas: boolean)}
  <span aria-hidden="true" class="flex {panel ? 'h-[2.75em] w-[0.875em]' : 'h-[3.25em] w-[1.25em]'} shrink-0 items-center justify-center text-tinta-2">
    <svg class="size-[1.125em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
      {#if mas}<path d="M12 5v14M5 12h14" />{:else}<path d="M4 12h16M14 6l6 6-6 6" />{/if}
    </svg>
  </span>
{/snippet}

{#if ficha}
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
        <div class="grid grid-cols-[minmax(0,.9fr)_minmax(0,1.5fr)_minmax(0,.8fr)] items-start gap-2.5 max-[1279px]:grid-cols-2">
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
        {#if errorCalculo}
          <p class="m-0 text-minimo font-semibold text-error" role="alert" data-testid="precio-calculo-error">✕ {errorCalculo}</p>
        {:else if hayCosto && costoFinal !== null}
          <div>
            <p class="m-0 text-control font-bold" role="status" data-testid="costo-final-ganancia">
              {existente ? 'Costo' : 'Costo final'} {formatearPantalla(costoFinal)}{#if ganancia !== null}&nbsp;·&nbsp;{ganancia < 0 ? 'Perdés' : 'Ganás'} {formatearPantalla(Math.abs(ganancia))}{#if gananciaPb !== null}&nbsp;({unDecimal(gananciaPb)} %){/if}{/if}
            </p>
            <p class="m-0 text-detalle text-tinta-suave" data-testid="impuestos-ayuda">
              {#if !existente && sugerido?.sinRedondearCentavos !== undefined}
                Pediste {unDecimal(sugerido.margenPb)} %: daba {formatearPantalla(sugerido.sinRedondearCentavos)} y se redondea {textoRedondeo}.
              {:else}
                El precio calculado se redondea {textoRedondeo}.
              {/if}
            </p>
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
              <div><dt>Redondeo {textoRedondeo}</dt><dd>+ {formatearPantalla(sugerido.redondeoCentavos)}</dd></div>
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
{:else}
<section
  class="flex flex-col gap-[0.375em] leading-[normal] {panel ? '' : 'rounded-[0.875em] border border-borde bg-suave px-[0.875em] py-[0.625em]'}"
  data-testid="bloque-precio"
  aria-label="Precio"
>
  <!-- En el panel con costo a la vista, la cuenta se lee de corrido y termina en el precio (más abajo); el grupo va aparte. -->
  {#if !enCuenta}
    <div class="grid min-w-0 items-end gap-[0.875em] {conGrupo ? (panel ? 'grid-cols-[12.5em_minmax(0,1fr)]' : 'grid-cols-[15em_minmax(0,1fr)]') : 'grid-cols-1'}">
      {@render campoDelPrecio()}
      {#if conGrupo}{@render grupo!()}{/if}
    </div>
  {/if}

  {#if verCosto}
    <div class="flex flex-col gap-[0.375em] {panel ? '' : 'border-t border-borde pt-[0.375em]'}" data-testid="calcular-desde-costo">
      <h3 class="sr-only">Calcular desde el costo</h3>
      <!-- Ancho: un solo renglón (Costo → Impuestos + Otros → Margen), de borde a borde. Angosto (ficha del grupo): grilla de 2 columnas. Panel: un renglón de 44 que entra en 570 px. -->
      <fieldset
        disabled={fijo}
        class="m-0 min-w-0 border-0 p-0 {panel ? 'flex flex-wrap items-end gap-x-[0.5em] gap-y-[0.5em]' : angosto ? 'grid grid-cols-2 items-end gap-x-[0.875em] gap-y-[0.5em]' : 'flex flex-wrap items-end justify-between gap-y-[0.5em]'}"
      >
        <div class="flex flex-col {panel ? 'w-[7.5em] flex-none' : angosto ? 'col-start-1 row-start-1' : 'w-[8.25em]'}">
          <label class="etiqueta-campo" for="prod-costo">{pesable ? 'Costo por kg' : 'Costo'}</label>
          <CampoConUnidad id="prod-costo" bind:valor={campos.costo} prefijo="$" importe {modal} chico={panel} placeholder={panel ? '0' : undefined} alEditar={() => void recalcular()} />
        </div>
        {#if !angosto}{@render nexo(panel)}{/if}
        <div class="flex min-w-0 flex-col {panel ? 'flex-[0_1_auto]' : angosto ? 'col-span-2 row-start-2' : 'min-w-0 flex-1'}">
          <span class="etiqueta-campo" id="titulo-impuestos-costo">{panel ? 'Impuestos a sumar' : 'Impuestos que falta sumar'}</span>
          <div role="group" aria-labelledby="titulo-impuestos-costo" class="flex flex-wrap items-center gap-[0.375em] {panel ? 'min-h-[2.75em]' : modal ? 'min-h-[3.5em]' : 'min-h-[3.25em]'}" data-testid="impuestos-producto">
            {#each lista as i (i.id)}
              {@const tildado = elegidos.includes(i.id)}
              <button
                type="button"
                aria-pressed={tildado}
                disabled={fijo}
                data-testid="impuesto-{i.id}"
                class="flex cursor-pointer items-center gap-[0.375em] rounded-[0.625em] border px-[0.625em] text-[0.9375em] whitespace-nowrap disabled:cursor-default disabled:opacity-60 {panel ? 'h-[2.9333em]' : 'h-[3.2em]'} {tildado ? 'border-marca bg-marca-claro font-bold text-tinta' : 'border-borde bg-superficie font-semibold text-tinta-suave hover:bg-fondo'}"
                onclick={() => alternar(i.id)}
              >
                <span aria-hidden="true" class="flex size-[1.0667em] flex-none items-center justify-center rounded-[0.2667em] border {tildado ? 'border-marca bg-marca text-white' : 'border-borde bg-superficie'}">
                  {#if tildado}<svg class="size-[0.8em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 5 5 9-10" /></svg>{/if}
                </span>{rotuloImpuesto(i)}</button
              >
            {:else}
              <span class="text-tinta-2">Ya incluidos</span>
            {/each}
          </div>
        </div>
        {#if !angosto}{@render nexo(panel)}{/if}
        <div class="flex flex-col {panel ? 'w-[7em] flex-none' : angosto ? 'col-start-2 row-start-1' : 'w-[6.5em]'}">
          <label class="etiqueta-campo" for="prod-margen-calculo">Margen</label>
          <CampoConUnidad id="prod-margen-calculo" bind:valor={margen} sufijo="%" {modal} chico={panel} derecha alEditar={() => void recalcular()} />
        </div>
        {#if enCuenta}
          <span aria-hidden="true" class="flex h-[2.75em] w-[0.875em] shrink-0 items-center justify-center text-[1.125em] font-bold text-tinta-2">=</span>
          <div class="min-w-[9.5em] flex-[1_1_9.5em]">{@render campoDelPrecio()}</div>
        {/if}
      </fieldset>
      {#if errorCalculo}
        <p class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="precio-calculo-error">✕ {errorCalculo}</p>
      {:else if hayCosto && costoFinal !== null}
        <div class="flex min-w-0 items-center gap-[0.75em]">
        <p class="m-0 flex-none text-tinta-2" role="status" data-testid="costo-final-ganancia">
          {modo === 'SUMAR' ? 'Costo con impuestos' : 'Costo final'} <b class="text-tinta">{formatearPantalla(costoFinal)}</b>
          {#if ganancia !== null}
            · {ganancia < 0 ? 'Perdés' : 'Ganás'} <b class="text-tinta">{formatearPantalla(Math.abs(ganancia))}</b>{#if margenVisible !== ''}&nbsp;({margenVisible} %){/if}
          {/if}
        </p>
        {#if panel && pie}{@render pie()}{/if}
        </div>
      {:else if estado.fase === 'calculando'}
        <p class="m-0 text-tinta-2" role="status">Calculando…</p>
      {:else if !hayCosto}
        <div class="flex min-w-0 items-center gap-[0.75em]">
          <p class="m-0 min-w-0 flex-1 text-tinta-2" data-testid="precio-sin-costo">Sin costo: escribí el precio, o cargá el costo y el margen y se calcula solo.</p>
          {#if panel && pie}{@render pie()}{/if}
        </div>
      {/if}
      {#if lista.length > 0 && !fijo}
        <p class="m-0 text-[0.8125em] text-tinta-2" data-testid="impuestos-ayuda">
          {modo === 'SUMAR' ? 'El precio calculado se redondea hacia arriba: por eso la ganancia puede ser un poco más que el margen.' : 'Sin tildar ningún impuesto, el costo ya viene con todo incluido.'}
        </p>
      {/if}
    </div>
  {/if}
  {#if enCuenta && conGrupo}{@render grupo!()}{/if}
  {#if aviso}{@render aviso()}{/if}
</section>
{/if}
