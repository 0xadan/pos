<script lang="ts">
  // Modal «Impuestos de la boleta» (RF-92, CP-75; T-PC6-20, tanda 4b; dibujos del Dueño CostoImpuestosBoleta, y los
  // propios …Final y …Error; 1110×540). La elección vale para toda la boleta (compra a mano o boleta leída); el IVA se
  // cambia después en cada producto. A la derecha, un adelanto con los primeros productos: el cálculo lo hace el
  // backend (lib/costoImpuestos), acá no se suma nada. «Recordarlo para <proveedor>» solo si hay proveedor. «Aplicar a
  // la boleta» queda apagado con un porcentaje que no se entiende. Esc y ✕ cierran sin cambiar nada.
  import { onDestroy } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import type { ClienteCostoImpuestos, EstadoCosto } from '../../lib/costoImpuestos'
  import { impuestosValidos, lineaDeImpuestos, MENSAJE_OTROS, type ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import { etiquetaIva } from '../../lib/costoImpuestos'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import SelectorImpuestos from './SelectorImpuestos.svelte'

  export interface ProductoVista {
    nombre: string
    /** Precio del proveedor (en PACK, el del pack). */
    netoCentavos: number
    ivaPropioPb: number | null
  }

  interface Props {
    inicial: ImpuestosBoleta
    /** Nombre del proveedor elegido; null = no se muestra la casilla de recordar. */
    proveedor: string | null
    /** Productos ya cargados: para el adelanto de la derecha y para «Vale para los N productos». */
    productos: ProductoVista[]
    cliente: ClienteCostoImpuestos
    alAplicar: (i: ImpuestosBoleta) => void
    alCerrar: () => void
  }
  let { inicial, proveedor, productos, cliente, alAplicar, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let estado = $state<EstadoCosto>({ modo: inicial.modo, ivaPb: inicial.ivaPb, otros: inicial.otros, neto: '' })
  // svelte-ignore state_referenced_locally
  let recordar = $state(inicial.recordar)
  let finales = $state<Array<number | null>>([])
  let calculando = $state(false)
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let pedido = 0

  const impuestos = $derived<ImpuestosBoleta>({ modo: estado.modo, ivaPb: estado.ivaPb, otros: estado.otros, recordar })
  const validos = $derived(impuestosValidos(impuestos))
  const sumando = $derived(estado.modo === 'SUMAR')
  const error = $derived(sumando && !validos ? MENSAJE_OTROS : null)
  const vista = $derived(productos.slice(0, 3))
  const restantes = $derived(Math.max(0, productos.length - vista.length))

  // Adelanto: pide al backend el final de los primeros productos con lo que se va tipeando (espera corta).
  $effect(() => {
    clearTimeout(temporizador)
    const mio = ++pedido
    const imp = impuestos
    finales = []
    if (imp.modo !== 'SUMAR' || !impuestosValidos(imp) || vista.length === 0) {
      calculando = false
      return
    }
    const lineas = vista.map((p) => lineaDeImpuestos(imp, p.netoCentavos, p.ivaPropioPb))
    if (lineas.some((l) => l === null)) return
    calculando = true
    temporizador = setTimeout(() => {
      cliente.calcular(lineas as NonNullable<(typeof lineas)[number]>[]).then(
        (r) => {
          if (mio !== pedido) return
          finales = r.map((x) => x.finalCentavos)
          calculando = false
        },
        () => {
          if (mio !== pedido) return
          finales = []
          calculando = false
        },
      )
    }, 250)
  })
  onDestroy(() => {
    clearTimeout(temporizador)
    pedido++
  })

  function aplicar(ev?: Event): void {
    ev?.preventDefault()
    if (!validos) return
    alAplicar({ ...impuestos, recordar: proveedor !== null && recordar })
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape') return
    ev.preventDefault()
    ev.stopImmediatePropagation()
    alCerrar()
  }

  const bienvenida = $derived.by(() => {
    const n = productos.length
    const quien = n === 0 ? 'todos los productos de la boleta' : n === 1 ? 'el producto de la boleta' : `los ${n} productos`
    return sumando ? `Vale para ${quien}. El IVA se puede cambiar en cada uno.` : `Vale para ${quien}. Los costos se guardan como están en la boleta.`
  })
</script>

<!-- Esc en captura: este modal está sobre la compra o la revisión; solo se cierra este. -->
<svelte:window onkeydowncapture={alTeclear} />

<MarcoModal
  titulo="Impuestos de la boleta"
  onCerrar={alCerrar}
  tamano="h-[33.75em] max-w-[69.375em]"
  ariaCerrar="Cerrar"
  testid="modal-impuestos-boleta"
  claseCuerpo="flex gap-[1.5em] overflow-y-auto px-[1.5em] py-[1.25em]"
>
  <form id="form-impuestos-boleta" class="flex min-w-0 flex-1 flex-col gap-[1.25em]" onsubmit={aplicar}>
    <p class="m-0 text-[1.0625em] text-tinta-2" data-testid="impuestos-alcance">{bienvenida}</p>
    <SelectorImpuestos bind:estado {error} errorEnOtros={error !== null} alCambiar={() => {}} idBase="boleta" />
    {#if proveedor !== null && proveedor !== ''}
      <label class="flex min-h-[2.75em] items-center gap-[0.75em] text-[1.0625em]">
        <input type="checkbox" class="size-[1.5em] accent-tinta" bind:checked={recordar} data-testid="impuestos-recordar" />
        Recordarlo para {proveedor}
      </label>
    {/if}
  </form>

  {#if sumando && vista.length > 0}
    <div class="flex w-[22.5em] shrink-0 flex-col rounded-[1em] bg-fondo px-[1.25em] py-[1.125em]" data-testid="impuestos-adelanto" aria-busy={calculando}>
      <div class="text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase">Costo final</div>
      {#each vista as p, k (k)}
        <div class="num flex items-baseline justify-between gap-[0.75em] border-b border-borde py-[0.625em] text-[1em]">
          <span class="min-w-0 flex-1 truncate">{p.nombre}</span>
          <span class="text-tinta-2">{(p.ivaPropioPb ?? estado.ivaPb) === estado.ivaPb ? '' : `IVA ${etiquetaIva(p.ivaPropioPb ?? estado.ivaPb)} · `}{formatearPantalla(p.netoCentavos)}</span>
          <b data-testid="impuestos-adelanto-final">{finales[k] !== undefined && finales[k] !== null ? formatearPantalla(finales[k] as number) : calculando ? '…' : '—'}</b>
        </div>
      {/each}
      {#if restantes > 0}
        <p class="m-0 mt-[0.75em] text-[0.9375em] text-tinta-2">y {restantes} {restantes === 1 ? 'producto más' : 'productos más'}</p>
      {/if}
    </div>
  {/if}

  {#snippet pie()}
    <button type="button" class="boton-modal-52" data-testid="impuestos-cancelar" onclick={alCerrar}>Cancelar</button>
    <button type="submit" form="form-impuestos-boleta" class="boton-modal-52 boton-modal-52-primario" data-testid="impuestos-aplicar" disabled={!validos}>Aplicar a la boleta</button>
  {/snippet}
</MarcoModal>
