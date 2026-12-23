<script lang="ts">
  // «Editar línea» de la revisión de la boleta (RF-72, CU-03; dibujo Almacén BoletaEditarLinea, 760×580). Lo leído va
  // entre «», el producto se cambia con «Cambiar» y los campos son los de la compra a mano. «Listo» valida con
  // `armarLinea` (los mismos textos de error, sin lógica nueva). Lo leído es texto (RN-24). Plan T-PC5-09, tanda 2.
  import { onDestroy, onMount } from 'svelte'
  import type { ProductoBoleta } from '../../lib/boleta'
  import type { CamposLinea } from '../../lib/compra'
  import { crearCalculo, etiquetaIva, OPCIONES_IVA, partesDesglose, type ClienteCostoImpuestos, type EstadoCalculo } from '../../lib/costoImpuestos'
  import { costoUnitarioDePack, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { lineaDeImpuestos, type ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'

  interface Props {
    /** Los textos leídos, ya con «» (descripción aparte). */
    descripcion: string
    textosLeidos: string[]
    producto: ProductoBoleta | null
    camposIniciales: CamposLinea
    /** Hay otro modal arriba (Elegir producto): este no atiende Esc. */
    cubierto: boolean
    alCambiarProducto: () => void
    /** Devuelve el error de `armarLinea` o null si se aplicó. Con impuestos por sumar lleva el IVA de este producto. */
    alListo: (c: CamposLinea, ivaPropioPb: number | null) => string | null
    alCerrar: () => void
    /** Impuestos de la boleta cuando falta sumarlos (solo el Dueño); null = no se muestra el IVA del producto (RF-92). */
    impuestos?: ImpuestosBoleta | null
    /** IVA propio de la línea si ya tenía uno. */
    ivaInicial?: number | null
    cliente?: ClienteCostoImpuestos | null
  }
  let { descripcion, textosLeidos, producto, camposIniciales, cubierto, alCambiarProducto, alListo, alCerrar, impuestos = null, ivaInicial = null, cliente = null }: Props = $props()

  // svelte-ignore state_referenced_locally
  let campos = $state<CamposLinea>({ ...camposIniciales })
  let error = $state<string | null>(null)
  // svelte-ignore state_referenced_locally
  let iva = $state<number>(ivaInicial ?? impuestos?.ivaPb ?? 2100)
  let calculo = $state<EstadoCalculo>({ fase: 'inactivo' })
  // svelte-ignore state_referenced_locally
  const motor = crearCalculo(cliente ?? { calcular: async () => [] }, (e) => (calculo = e))
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let campoCantidad = $state<HTMLInputElement>()

  const MODOS = [
    { id: 'UNIDAD', nombre: 'Por unidad' },
    { id: 'PACK', nombre: 'Por pack' },
  ] as const

  const pesable = $derived(producto?.tipo === 'PESABLE')
  const porPack = $derived(producto?.tipo === 'NORMAL' && campos.modo === 'PACK')
  const unitarioPack = $derived.by(() => {
    const costo = parsearCentavos(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })

  const sumando = $derived(impuestos !== null && impuestos.modo === 'SUMAR' && cliente !== null)
  const lineaPedida = $derived.by(() => {
    const neto = parsearCentavos(campos.costo)
    return sumando && impuestos !== null && neto !== null ? lineaDeImpuestos(impuestos, neto, iva) : null
  })

  // Adelanto del costo final con el IVA de este producto: lo calcula el backend (espera corta al tipear).
  $effect(() => {
    const l = lineaPedida
    clearTimeout(temporizador)
    motor.limpiar()
    if (l === null) return
    temporizador = setTimeout(() => void motor.pedir(l), 250)
  })
  onDestroy(() => {
    clearTimeout(temporizador)
    motor.limpiar()
  })

  /** «Cada unidad: $1.362 · $1.200 + IVA 10,5 % ($126) + otros impuestos 3 % ($36)»: lo que devolvió la API. */
  const adelanto = $derived.by(() => {
    if (calculo.fase !== 'listo' || lineaPedida === null) return null
    const r = calculo.resultado
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    const unitario = porPack && unidades >= 2 ? costoUnitarioDePack(r.finalCentavos, unidades) : r.finalCentavos
    const cuenta = partesDesglose(lineaPedida, r).join(' + ')
    return { unitario, resto: porPack ? ` · el pack: ${cuenta} = ${formatearPantalla(r.finalCentavos)}` : ` · ${cuenta}` }
  })

  // Un producto que no es por unidad (pesable) no va por pack: el modo vuelve a «Por unidad».
  $effect(() => {
    if (producto !== null && producto.tipo !== 'NORMAL' && campos.modo === 'PACK') campos.modo = 'UNIDAD'
  })

  function listo(ev?: Event): void {
    ev?.preventDefault()
    error = alListo({ ...campos, modo: producto?.tipo === 'NORMAL' ? campos.modo : 'UNIDAD' }, sumando ? iva : ivaInicial)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (cubierto || ev.defaultPrevented) return
    if (ev.key === 'Escape') {
      ev.preventDefault()
      alCerrar()
    }
  }

  onMount(() => campoCantidad?.focus())

  const CAMPO = 'campo-gestion h-[3.2941em] text-right'
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Editar línea" onCerrar={alCerrar} tamano={sumando ? 'h-[40em] max-w-[47.5em]' : 'h-[36.25em] max-w-[47.5em]'} ariaCerrar="Volver a la boleta" testid="modal-editar-linea" alinearPie="libre">
  <form class="contents" onsubmit={listo} id="form-editar-linea">
    <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
      <span class="text-[0.9375em] text-tinta-2">En la boleta</span>
      <span class="min-w-0 flex-1 truncate text-[1.25em] font-bold tabular-nums" data-testid="editar-leido">{descripcion}</span>
      {#if textosLeidos.length > 0}
        <span class="text-[0.9375em] whitespace-nowrap text-tinta-2 tabular-nums" data-testid="editar-textos">{textosLeidos.join(' · ')}</span>
      {/if}
    </div>

    <div class="flex shrink-0 flex-col gap-[0.3529em]">
      <span class="etiqueta-campo">Producto</span>
      <div class="flex items-center gap-[0.5em]">
        <span class="flex h-[3.0588em] min-w-0 flex-1 items-center truncate rounded-[0.5882em] bg-fondo px-[0.8235em] text-[1.0625em]" data-testid="editar-producto">{producto?.nombre ?? 'Sin producto'}</span>
        <button type="button" class="boton-gestion h-[3.0588em] shrink-0 rounded-[0.5882em] px-[0.9412em] text-[0.8824em] font-semibold" data-testid="editar-cambiar-producto" onclick={alCambiarProducto}>{producto === null ? 'Elegir' : 'Cambiar'}</button>
      </div>
    </div>

    {#if producto?.tipo === 'NORMAL'}
      <Segmentado opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" testid="modo-linea-boleta" />
    {/if}

    <div class="grid shrink-0 gap-[0.875em] {porPack ? 'grid-cols-3' : 'grid-cols-2'}">
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="editar-cantidad">{porPack ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'}</label>
        <input id="editar-cantidad" bind:this={campoCantidad} bind:value={campos.cantidad} class={CAMPO} type="text" inputmode="decimal" autocomplete="off" data-testid="editar-cantidad" />
      </div>
      {#if porPack}
        <div class="flex min-w-0 flex-col">
          <label class="etiqueta-campo" for="editar-unidades">Unidades por pack</label>
          <input id="editar-unidades" bind:value={campos.unidadesPorPack} class={CAMPO} type="text" inputmode="numeric" autocomplete="off" data-testid="editar-unidades" />
        </div>
      {/if}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="editar-costo">{porPack ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'}</label>
        <input id="editar-costo" bind:value={campos.costo} class={CAMPO} type="text" inputmode="decimal" autocomplete="off" data-testid="editar-costo-unitario" />
      </div>
    </div>
    {#if porPack && unitarioPack !== null}
      <p class="m-0 shrink-0 text-[0.9375em] text-tinta-2 tabular-nums" data-testid="editar-cada-unidad">Cada unidad: {formatearPantalla(unitarioPack)}</p>
    {/if}
    {#if sumando && impuestos !== null}
      <div class="flex shrink-0 flex-col gap-[0.3529em]" data-testid="editar-iva">
        <span class="etiqueta-campo" id="editar-iva-rotulo">IVA de este producto</span>
        <div class="flex flex-wrap items-center gap-[0.5em]" role="group" aria-labelledby="editar-iva-rotulo">
          {#each OPCIONES_IVA as o (o.pb)}
            {@const elegido = iva === o.pb}
            <button
              type="button"
              data-testid="editar-iva-{o.pb}"
              aria-pressed={elegido}
              class="h-[2.75em] rounded-full px-[1.125em] text-[1em] font-semibold leading-[normal] hover:bg-fondo {elegido ? 'border-2 border-foco bg-seleccion text-info-texto' : 'border border-borde bg-white'}"
              onclick={() => (iva = o.pb)}>{elegido ? '✓ ' : ''}{o.etiqueta}</button
            >
          {/each}
          <span class="ml-[0.5em] text-[0.875em] text-tinta-2" data-testid="editar-iva-boleta">La boleta va {impuestos.ivaPb === 0 ? 'sin IVA' : `con ${etiquetaIva(impuestos.ivaPb)}`}.</span>
        </div>
      </div>
      <p class="m-0 shrink-0 text-[0.9375em] text-tinta-2 tabular-nums" role="status" data-testid="editar-adelanto">
        {#if adelanto !== null}Cada unidad: <b>{formatearPantalla(adelanto.unitario)}</b>{adelanto.resto}{:else if calculo.fase === 'error'}<span class="font-bold text-error">✕ No se pudo calcular el costo final.</span>{:else if lineaPedida === null}Poné el costo para ver el final.{:else}Calculando…{/if}
      </p>
    {/if}
    {#if error !== null}
      <p class="m-0 shrink-0 text-[0.9375em] font-bold text-error" role="alert" data-testid="editar-error">{error}</p>
    {/if}
  </form>

  {#snippet pie()}
    <button type="button" class="boton-secundario" data-testid="editar-cancelar" onclick={alCerrar}>Cancelar</button>
    <span class="flex-1"></span>
    <button type="submit" form="form-editar-linea" class="boton-primario" data-testid="editar-listo">Listo</button>
  {/snippet}
</MarcoModal>
