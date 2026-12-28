<script lang="ts">
  // «Grupo nuevo» (P-Grupo-nuevo; RF-93, ADR 0086): nombre, productos (buscados o leídos con el lector) y cuál de sus
  // precios queda. El grupo toma el costo más alto. Con 2 o más usa `juntar`; con 0 o 1 crea el grupo y después se suman.
  import { textoMargenFicha } from '../../lib/grupoPrecio'
  import { SvelteMap } from 'svelte/reactivity'
  import { onDestroy, onMount } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import { mensajeGrupo, type ClienteGruposPrecio } from '../../lib/gruposPrecioApi'
  import { gananciaCentavos, margenImplicitoPb, gananciaVisible } from '../../lib/precioProducto'
  import type { ClienteProductos, Producto } from '../../lib/productosApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    gruposApi: ClienteGruposPrecio
    productosApi: ClienteProductos
    /** Productos con los que abre (un sugerido). */
    idsIniciales?: readonly number[]
    nombreInicial?: string
    onCerrar: () => void
    onCreado: (id: number) => void
  }
  let { gruposApi, productosApi, idsIniciales = [], nombreInicial = '', onCerrar, onCreado }: Props = $props()

  // svelte-ignore state_referenced_locally
  let nombre = $state(nombreInicial)
  let elegidos = $state<Producto[]>([])
  let quedaId = $state<number | null>(null)
  let mandar = $state(true)
  let buscar = $state('')
  let resultados = $state<Producto[]>([])
  let error = $state<string | null>(null)
  let trabajando = $state(false)
  let campoBuscar = $state<HTMLInputElement>()
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined

  const importe = (c: number | null): string => (c === null || c === 0 ? '—' : formatearPantalla(c))

  /** El precio que más se repite (empate: el más bajo). */
  const precioHabitual = $derived.by(() => {
    const m = new SvelteMap<number, number>()
    for (const p of elegidos) if (p.precioVentaCentavos !== null) m.set(p.precioVentaCentavos, (m.get(p.precioVentaCentavos) ?? 0) + 1)
    return [...m.entries()].sort((a, b) => b[1] - a[1] || a[0] - b[0])[0]?.[0] ?? null
  })
  const queda = $derived(
    elegidos.find((p) => p.id === quedaId && p.precioVentaCentavos !== null) ?? elegidos.find((p) => p.precioVentaCentavos === precioHabitual) ?? null,
  )
  const precio = $derived(queda?.precioVentaCentavos ?? null)
  const costoMax = $derived(elegidos.reduce<number | null>((m, p) => (p.costoCentavos > 0 && (m === null || p.costoCentavos > m) ? p.costoCentavos : m), null))
  const ganancia = $derived(gananciaCentavos(costoMax, precio))
  const margen = $derived(margenImplicitoPb(costoMax, precio))
  const textoMargen = $derived(textoMargenFicha(margen))
  const pierde = $derived(precio !== null && costoMax !== null && precio < costoMax)
  const disponibles = $derived(resultados.filter((p) => p.tipo === 'NORMAL' && p.activo && !elegidos.some((e) => e.id === p.id)))

  async function buscarProductos(): Promise<void> {
    const t = buscar.trim()
    if (t === '') {
      resultados = []
      return
    }
    const mio = ++pedido
    try {
      const l = await productosApi.listar({ buscar: t, tipo: 'NORMAL' })
      if (mio === pedido) resultados = l
    } catch (e) {
      if (mio === pedido) error = mensajeGrupo(e)
    }
  }

  function alEscribir(v: string): void {
    buscar = v
    clearTimeout(espera)
    espera = setTimeout(() => void buscarProductos(), 250)
  }

  /** RN-15: la lectura del lector llena el buscador. */
  export function recibirLectura(codigo: string): boolean {
    buscar = codigo
    clearTimeout(espera)
    void buscarProductos()
    campoBuscar?.focus()
    return true
  }

  function sumar(p: Producto): void {
    if (p.grupoPrecio) {
      error = 'Ese producto ya está en otro grupo.'
      return
    }
    if (elegidos.length >= 200) return
    elegidos = [...elegidos, p]
    buscar = ''
    resultados = []
    error = null
    campoBuscar?.focus()
  }

  async function crear(): Promise<void> {
    if (trabajando) return
    error = null
    const n = nombre.trim()
    if (n === '') {
      error = 'Escribí el nombre del grupo (hasta 60 letras).'
      return
    }
    if (elegidos.length >= 2 && precio === null) {
      error = 'Los productos elegidos no tienen precio.'
      return
    }
    trabajando = true
    try {
      const g =
        elegidos.length >= 2 && precio !== null
          ? await gruposApi.juntar({ nombre: n, productoIds: elegidos.map((p) => p.id), precioCentavos: precio, mandarEtiquetas: mandar })
          : await gruposApi.crear(n, elegidos[0]?.id)
      onCreado(g.id)
    } catch (e) {
      error = mensajeGrupo(e)
    } finally {
      trabajando = false
    }
  }

  onMount(() => {
    void Promise.all(idsIniciales.map((i) => productosApi.ver(i).catch(() => null))).then((l) => (elegidos = l.filter((x): x is Producto => x !== null)))
  })
  onDestroy(() => clearTimeout(espera))
</script>

<Ventana
  titulo="Grupo nuevo"
  tituloSufijo="Todos pasan a valer lo mismo. Elegí cuál de los precios queda."
  {onCerrar}
  tamano="max-w-205"
  testid="modal-grupo-nuevo"
  cerrarDeshabilitado={trabajando}
>
  <form id="form-grupo-nuevo" class="flex flex-col gap-3" onsubmit={(ev) => (ev.preventDefault(), void crear())}>
    <Campo rotulo="Nombre del grupo" bind:value={nombre} maxlength={60} data-foco-inicial />
  </form>
  <div class="flex items-end justify-between border-b border-linea pb-1">
    <h3 class="m-0 text-detalle font-bold text-azul">Productos · {elegidos.length}</h3>
    <span class="text-minimo text-azul">de 2 a 200</span>
  </div>
  <Buscador
    etiqueta="Escaneá o buscá un producto para sumarlo"
    value={buscar}
    bind:elemento={campoBuscar}
    oninput={(ev) => alEscribir(ev.currentTarget.value)}
    data-testid="buscar-producto-sumar"
  />
  {#if buscar.trim() !== ''}
    <ul class="m-0 max-h-40 shrink-0 list-none overflow-y-auto rounded-control border border-linea p-0" data-testid="lista-productos-sumar">
      {#each disponibles as p (p.id)}
        <li class="flex min-h-9 items-center gap-2 border-b border-linea-renglon px-3 py-1" data-testid="producto-opcion">
          <span class="min-w-0 flex-1 truncate">
            {p.nombre}{#if p.grupoPrecio}<span class="text-atencion"> · ya está en «{p.grupoPrecio.nombre}»</span>{/if}
          </span>
          <b>{importe(p.precioVentaCentavos)}</b>
          <Boton tamano="renglon" disabled={!!p.grupoPrecio} onclick={() => sumar(p)}>Sumar</Boton>
        </li>
      {:else}
        <li class="px-3 py-2 text-tinta-suave">No hay productos con eso.</li>
      {/each}
    </ul>
  {/if}
  {#if elegidos.length > 0}
    <div class="shrink-0 overflow-hidden rounded-control border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Productos del grupo">
        <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
          <tr class="h-6.5">
            <th class="pl-3 text-left">Producto</th>
            <th class="w-35 text-left">Código</th>
            <th class="w-16 text-right">Costo</th>
            <th class="w-19 text-right">Precio</th>
            <th class="w-37 pl-2.5 text-left">Precio del grupo</th>
            <th class="w-22"><span class="sr-only">Sacar</span></th>
          </tr>
        </thead>
        <tbody>
          {#each elegidos as p (p.id)}
            <tr class="h-10.5 border-b border-linea-renglon" data-testid="producto-del-grupo">
              <td class="truncate pl-3">{p.nombre}</td>
              <td class="truncate">{p.codigoPrincipal ?? '—'}</td>
              <td class="text-right">{importe(p.costoCentavos)}</td>
              <td class="text-right">{importe(p.precioVentaCentavos)}</td>
              <td class="pl-2.5">
                <label class="inline-flex cursor-pointer items-center gap-2">
                  <input type="radio" name="queda" class="size-4 accent-azul" checked={queda?.id === p.id} disabled={p.precioVentaCentavos === null} onchange={() => (quedaId = p.id)} />
                  Queda este
                </label>
              </td>
              <td class="pr-3 text-right"><Boton tamano="renglon" onclick={() => (elegidos = elegidos.filter((x) => x.id !== p.id))}>Sacar</Boton></td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control">
      <div class="flex min-h-10 items-center justify-between bg-amarillo px-3 font-bold text-azul-oscuro"><dt>Precio del grupo</dt><dd class="m-0 text-cifra font-black">{importe(precio)}</dd></div>
      <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Costo del grupo · el más alto</dt><dd class="m-0 font-bold">{importe(costoMax)}</dd></div>
      <div class="flex h-7.5 items-center justify-between px-3 font-bold"><dt>{ganancia === null ? 'Ganás' : gananciaVisible(ganancia).verbo}</dt><dd class="m-0 font-black">{ganancia === null ? '—' : `${gananciaVisible(ganancia).importe}${textoMargen}`}</dd></div>
    </dl>
    {#if pierde && precio !== null && costoMax !== null}
      <Aviso tipo="atencion" titulo="Con {formatearPantalla(precio)} de precio perdés plata:" texto="el costo del grupo es {formatearPantalla(costoMax)}." testid="grupo-pierde" />
    {/if}
    <Casilla bind:checked={mandar} data-testid="mandar-etiquetas" texto="Mandar las etiquetas que cambian a la cola de impresión" />
  {/if}
  {#if error}<Aviso tipo="error" texto={error} rol="alert" testid="grupo-error" />{/if}
  {#snippet pie()}
    <Boton tamano="codigo" onclick={onCerrar}>Volver</Boton>
    <Boton variante="principal" tamano="codigo" icono="listo" type="submit" form="form-grupo-nuevo" disabled={trabajando} data-testid="juntar-crear">Crear el grupo</Boton>
  {/snippet}
</Ventana>
