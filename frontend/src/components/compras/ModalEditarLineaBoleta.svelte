<script lang="ts">
  // «Editar línea» de la revisión de la boleta (RF-72, CU-03). Lo leído va
  // entre «», el producto se cambia con «Cambiar» y los campos son los de la compra a mano. «Listo» valida con
  // `armarLinea` (los mismos textos de error, sin lógica nueva). Lo leído es texto (RN-24). Plan T-PC5-09, tanda 2.
  import { onDestroy } from 'svelte'
  import type { ProductoBoleta } from '../../lib/boleta'
  import type { CamposLinea } from '../../lib/compra'
  import { crearCalculo, etiquetaIva, OPCIONES_IVA, partesDesglose, type ClienteCostoImpuestos, type EstadoCalculo } from '../../lib/costoImpuestos'
  import { costoUnitarioDePack, formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { lineaDeImpuestos, type ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import Icono from '../base/Icono.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Ventana from '../base/Ventana.svelte'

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

</script>

<Ventana titulo="Editar línea" onCerrar={alCerrar} escCierra={!cubierto} tamano="max-w-150" ariaCerrar="Volver a la boleta" testid="modal-editar-linea" alinearPie="libre">
  <form class="contents" onsubmit={listo} id="form-editar-linea">
    <div class="flex shrink-0 flex-wrap items-center gap-2 rounded-control border border-linea bg-fondo px-2.5 py-2 text-control">
      <span class="text-tinta-suave">En la boleta</span>
      <b class="min-w-0 flex-1 truncate text-panel" data-testid="editar-leido">{descripcion}</b>
      {#if textosLeidos.length > 0}
        <span class="whitespace-nowrap text-tinta-suave" data-testid="editar-textos">{textosLeidos.join(' · ')}</span>
      {/if}
    </div>

    <div class="flex shrink-0 flex-col gap-0.75">
      <span class="text-minimo font-semibold text-tinta-suave">Producto</span>
      <div class="flex items-center gap-2">
        <span class="flex h-8.5 min-w-0 flex-1 items-center truncate rounded-control border border-linea bg-fondo px-2.5 font-medium" data-testid="editar-producto">{producto?.nombre ?? 'Sin producto'}</span>
        <Boton tamano="encabezado" data-testid="editar-cambiar-producto" onclick={alCambiarProducto}>{producto === null ? 'Elegir' : 'Cambiar'}</Boton>
      </div>
    </div>

    {#if producto?.tipo === 'NORMAL'}
      <FilaBotones opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" testid="modo-linea-boleta" semantica="pestanas" />
    {/if}

    <div class="grid shrink-0 gap-3 {porPack ? 'grid-cols-3' : 'grid-cols-2'}">
      <Campo id="editar-cantidad" rotulo={porPack ? 'Packs' : pesable ? 'Cantidad (kg)' : 'Cantidad'} bind:value={campos.cantidad} derecha inputmode="decimal" data-testid="editar-cantidad" data-foco-inicial />
      {#if porPack}
        <Campo id="editar-unidades" rotulo="Unidades por pack" bind:value={campos.unidadesPorPack} derecha inputmode="numeric" data-testid="editar-unidades" />
      {/if}
      <Campo id="editar-costo" rotulo={porPack ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'} bind:value={campos.costo} derecha inputmode="decimal" data-testid="editar-costo-unitario" />
    </div>
    {#if porPack && unitarioPack !== null}
      <p class="m-0 shrink-0 text-control text-tinta-suave" data-testid="editar-cada-unidad">Cada unidad: {formatearPantalla(unitarioPack)}</p>
    {/if}
    {#if sumando && impuestos !== null}
      <div class="flex shrink-0 flex-col gap-1" data-testid="editar-iva">
        <span class="text-minimo font-semibold text-tinta-suave">IVA de este producto</span>
        <div class="flex flex-wrap items-center gap-2">
          <FilaBotones
            variante="pildoras"
            etiqueta="IVA de este producto"
            opciones={OPCIONES_IVA.map((o) => ({ id: String(o.pb), nombre: o.etiqueta }))}
            elegido={String(iva)}
            onElegir={(pb) => (iva = Number(pb))}
            testid="editar-iva"
          />
          <span class="text-detalle text-tinta-suave" data-testid="editar-iva-boleta">La boleta va {impuestos.ivaPb === 0 ? 'sin IVA' : `con ${etiquetaIva(impuestos.ivaPb)}`}.</span>
        </div>
      </div>
      <p class="m-0 shrink-0 text-control text-tinta-suave" role="status" data-testid="editar-adelanto">
        {#if adelanto !== null}Cada unidad: <b>{formatearPantalla(adelanto.unitario)}</b>{adelanto.resto}{:else if calculo.fase === 'error'}<span class="font-bold text-error">No se pudo calcular el costo final.</span>{:else if lineaPedida === null}Poné el costo para ver el final.{:else}Calculando…{/if}
      </p>
    {/if}
    {#if error !== null}
      <p class="m-0 flex shrink-0 items-center gap-1.5 text-control font-bold text-error" role="alert" data-testid="editar-error"><Icono nombre="atencion" tamano={14} />{error}</p>
    {/if}
  </form>

  {#snippet pie()}
    <Boton data-testid="editar-cancelar" onclick={alCerrar}>Cancelar</Boton>
    <span class="flex-1"></span>
    <Boton variante="principal" type="submit" form="form-editar-linea" data-testid="editar-listo">Listo</Boton>
  {/snippet}
</Ventana>
