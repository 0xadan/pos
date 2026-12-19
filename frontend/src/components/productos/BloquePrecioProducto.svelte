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
  import {
    crearClienteCostoImpuestos,
    estadoInicial,
    type PreferenciaImpuestos,
  } from '../../lib/costoImpuestos'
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
  import Segmentado from '../marco/Segmentado.svelte'
  import CampoConUnidad from './CampoConUnidad.svelte'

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
  }: Props = $props()

  type OpcionImpuestos = 'FINAL' | 'IVA_2100' | 'IVA_1050'
  const OPCIONES: readonly { id: OpcionImpuestos; nombre: string }[] = [
    { id: 'FINAL', nombre: 'Ya incluidos' },
    { id: 'IVA_2100', nombre: '+ IVA 21 %' },
    { id: 'IVA_1050', nombre: '+ IVA 10,5 %' },
  ]

  const costoApi = crearClienteCostoImpuestos(api)
  const proveedoresApi = crearClienteProveedores(api)

  let impuestos = $state<OpcionImpuestos>('FINAL')
  let otros = $state('0')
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
  const conGrupo = $derived(grupo !== undefined && campos.tipo === 'NORMAL' && !modal)
  const modo = $derived(impuestos === 'FINAL' ? 'FINAL' : 'SUMAR')
  const ivaPb = $derived(impuestos === 'IVA_1050' ? 1050 : 2100)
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

  function elegirImpuestos(o: OpcionImpuestos): void {
    tocoImpuestos = true
    impuestos = o
    void recalcular()
  }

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
      const e = estadoInicial({ preferencia: p, productoExistente: false })
      impuestos = e.modo === 'SUMAR' && e.ivaPb === 1050 ? 'IVA_1050' : e.modo === 'SUMAR' && e.ivaPb === 2100 ? 'IVA_2100' : 'FINAL'
      otros = e.otros
      if (campos.costo.trim() !== '') void recalcular()
    })
  })

  /** Costo que se guarda: el costo final (con impuestos sumados si falta sumarlos). Espera el cálculo si está en curso. */
  export async function costoAGuardar(): Promise<{ ok: true; costo: string } | { ok: false; error: string }> {
    if (!verCosto || modo === 'FINAL' || campos.costo.trim() === '' || campos.tipo === 'PRECIO_LIBRE') return { ok: true, costo: campos.costo }
    if (centavosDeCampo(campos.costo) === null) return { ok: false, error: 'El costo no es válido.' }
    calculo.programar(entrada())
    const e = await calculo.terminar()
    if (e.fase === 'listo' && e.costoFinalCentavos !== null) return { ok: true, costo: centavosAEntrada(e.costoFinalCentavos) }
    return { ok: false, error: e.fase === 'error' ? e.mensaje : 'No se pudo calcular el costo final.' }
  }

  /** Tras guardar, el campo Costo pasa a ser el final: vuelve a «Ya incluidos». */
  export function reiniciar(): void {
    calculo.cancelar()
    impuestos = 'FINAL'
    otros = '0'
    tocoImpuestos = false
    costoFinalApi = null
    precioAMano = false
  }

  export function enfocarPrecio(): void {
    campoPrecio?.focus()
  }

  onDestroy(() => calculo.cancelar())

</script>

{#snippet nexo(mas: boolean)}
  <span aria-hidden="true" class="flex h-[3.25em] w-[1.25em] shrink-0 items-center justify-center text-tinta-2">
    <svg class="size-[1.125em]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
      {#if mas}<path d="M12 5v14M5 12h14" />{:else}<path d="M4 12h16M14 6l6 6-6 6" />{/if}
    </svg>
  </span>
{/snippet}

<section
  class="flex flex-col gap-[0.375em] rounded-[0.875em] border border-borde bg-suave px-[0.875em] py-[0.625em] leading-[normal]"
  data-testid="bloque-precio"
  aria-label="Precio"
>
  <div class="grid min-w-0 items-end gap-[0.875em] {conGrupo ? 'grid-cols-[15em_minmax(0,1fr)]' : 'grid-cols-1'}">
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for={pesable ? 'prod-preciokg' : 'prod-precio'}>{pesable ? 'Precio por kg' : 'Precio de venta'}</label>
      {#if soloLectura}
        <p class="m-0 flex h-[1.6em] items-center text-[2.5em] leading-[normal] font-extrabold tabular-nums" data-testid="precio-solo-lectura">{precioCentavos === null ? '—' : formatearPantalla(precioCentavos).replace('$', '$ ')}</p>
      {:else}
        <fieldset disabled={fijo} class="m-0 min-w-0 border-0 p-0 {modal ? 'w-[16em] max-w-full' : angosto ? 'w-full' : 'w-[15em] max-w-full'}">
          {#if pesable}
            <CampoConUnidad id="prod-preciokg" bind:valor={campos.precioKg} bind:campo={campoPrecio} prefijo="$" grande={modal} precio={!modal} importe {modal} alEditar={() => void alEscribirPrecio()} />
          {:else}
            <CampoConUnidad id="prod-precio" bind:valor={campos.precio} bind:campo={campoPrecio} prefijo="$" grande={modal} precio={!modal} importe {modal} alEditar={() => void alEscribirPrecio()} />
          {/if}
        </fieldset>
      {/if}
    </div>
    {#if conGrupo}{@render grupo!()}{/if}
  </div>

  {#if verCosto}
    <div class="flex flex-col gap-[0.375em] border-t border-borde pt-[0.375em]" data-testid="calcular-desde-costo">
      <h3 class="sr-only">Calcular desde el costo</h3>
      <!-- Ancho: un solo renglón (Costo → Impuestos + Otros → Margen), de borde a borde. Angosto (ficha del grupo): grilla de 2 columnas. -->
      <fieldset
        disabled={fijo}
        class="m-0 min-w-0 border-0 p-0 {angosto ? 'grid grid-cols-2 items-end gap-x-[0.875em] gap-y-[0.5em]' : 'flex flex-wrap items-end justify-between gap-y-[0.5em]'}"
      >
        <div class="flex flex-col {angosto ? 'col-start-1 row-start-1' : 'w-[8.25em]'}">
          <label class="etiqueta-campo" for="prod-costo">{pesable ? 'Costo por kg' : 'Costo'}</label>
          <CampoConUnidad id="prod-costo" bind:valor={campos.costo} prefijo="$" importe {modal} alEditar={() => void recalcular()} />
        </div>
        {#if !angosto}{@render nexo(false)}{/if}
        <div class="flex min-w-0 flex-col {angosto ? 'col-span-2 row-start-2' : 'w-[18.75em]'}">
          <span class="etiqueta-campo">Impuestos</span>
          <Segmentado ficha opciones={OPCIONES} elegido={impuestos} etiqueta="Impuestos del costo" testid="impuestos-producto" deshabilitado={fijo} onElegir={elegirImpuestos} />
        </div>
        {#if !angosto}{@render nexo(true)}{/if}
        <div class="flex flex-col {angosto ? 'col-start-1 row-start-3' : 'w-[4.625em]'}">
          <label class="etiqueta-campo" for="prod-otros">Otros</label>
          <CampoConUnidad id="prod-otros" bind:valor={otros} sufijo="%" {modal} derecha alEditar={() => void recalcular()} />
        </div>
        {#if !angosto}{@render nexo(false)}{/if}
        <div class="flex flex-col {angosto ? 'col-start-2 row-start-1' : 'w-[6.5em]'}">
          <label class="etiqueta-campo" for="prod-margen-calculo">Margen</label>
          <CampoConUnidad id="prod-margen-calculo" bind:valor={margen} sufijo="%" {modal} derecha alEditar={() => void recalcular()} />
        </div>
      </fieldset>
      {#if errorCalculo}
        <p class="m-0 text-[0.875em] font-semibold text-error" role="alert" data-testid="precio-calculo-error">✕ {errorCalculo}</p>
      {:else if hayCosto && costoFinal !== null}
        <p class="m-0 text-tinta-2" role="status" data-testid="costo-final-ganancia">
          Costo final <b class="text-tinta">{formatearPantalla(costoFinal)}</b>
          {#if ganancia !== null}
            · {ganancia < 0 ? 'Perdés' : 'Ganás'} <b class="text-tinta">{formatearPantalla(Math.abs(ganancia))}</b>{#if margenVisible !== ''}&nbsp;({margenVisible} %){/if}
          {/if}
        </p>
      {:else if estado.fase === 'calculando'}
        <p class="m-0 text-tinta-2" role="status">Calculando…</p>
      {:else if !hayCosto}
        <p class="m-0 text-tinta-2" data-testid="precio-sin-costo">Sin costo: escribí el precio, o cargá el costo y el margen y se calcula solo.</p>
      {/if}
    </div>
  {/if}
  {#if aviso}{@render aviso()}{/if}
</section>
