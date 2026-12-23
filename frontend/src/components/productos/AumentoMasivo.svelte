<script lang="ts">
  // Aumentar precios (P-Aumento, P-Aumento-confirmar; RF-13, RF-40, HU-06): a la izquierda qué productos y cuánto
  // (porcentaje o importe), a la derecha cómo quedan. La vista previa es obligatoria y se aplica con su huella: si los
  // precios cambiaron en el medio, el backend responde 409 y hay que volver a mirarla. El cálculo y el redondeo (hacia
  // arriba) los hace el backend.
  import { SvelteMap } from 'svelte/reactivity'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { formatearFilaAumento, validarAumento, type PedidoAumento, type TipoAumento } from '../../lib/aumento'
  import { formatearPantalla } from '../../lib/dinero'
  import type { Categoria, ClienteProductos, Rubro, VistaAumento } from '../../lib/productosApi'
  import type { Proveedor } from '../../lib/proveedores'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    productosApi: ClienteProductos
    rubros: Rubro[]
    categorias: Categoria[]
    proveedores: Proveedor[]
    /** La cola de etiquetas cambió (contador de etiquetas). */
    alCambiarEtiquetas?: () => void
  }
  let { productosApi, rubros, categorias, proveedores, alCambiarEtiquetas }: Props = $props()

  const TIPOS: readonly { id: TipoAumento; nombre: string }[] = [
    { id: 'PORCENTAJE', nombre: 'Porcentaje' },
    { id: 'IMPORTE', nombre: 'Importe fijo' },
  ]

  let categoriaTxt = $state('')
  let rubroTxt = $state('')
  let marca = $state('')
  let proveedorTxt = $state('')
  const categoriaId = $derived(numeroDe(categoriaTxt))
  const rubroId = $derived(numeroDe(rubroTxt))
  const proveedorId = $derived(numeroDe(proveedorTxt))
  const categoriasDelRubro = $derived(rubroId === null ? categorias : categorias.filter((c) => c.rubroId === rubroId))
  let confirmando = $state(false)
  let cambiaronEnElMedio = $state(false)
  let tipo = $state<TipoAumento>('PORCENTAJE')
  let valor = $state('')

  let vista = $state<VistaAumento | null>(null)
  let pedidoVista = $state<PedidoAumento | null>(null)
  let claveVista = $state('')
  let error = $state<string | null>(null)
  let ok = $state<string | null>(null)
  let trabajando = $state(false)

  // Cualquier cambio en filtros, tipo o valor invalida la vista previa.
  const claveActual = $derived(JSON.stringify([categoriaId, rubroId, marca.trim(), proveedorId, tipo, valor.trim()]))
  const vistaVigente = $derived(vista !== null && pedidoVista !== null && claveVista === claveActual)

  /** Cambio en porcentaje con un decimal, con enteros: «+7,6 %». */
  function cambio(antes: number, despues: number): string {
    if (antes <= 0) return '—'
    const d = despues - antes
    const x = Math.floor((Math.abs(d) * 1000 * 2 + antes) / (antes * 2))
    return `${d < 0 ? '−' : '+'}${String(x / 10).replace('.', ',')} %`
  }

  /** Las filas de un mismo grupo se juntan en una: el nombre del grupo y «grupo · 3 productos». */
  const filas = $derived.by(() => {
    const salida: { clave: string; titulo: string; detalle: string; nombres: string[]; antes: string; despues: string; cambio: string }[] = []
    const vistos = new SvelteMap<string, number>()
    for (const f of vista?.filas ?? []) {
      const t = formatearFilaAumento(f)
      const grupo = f.grupoPrecioNombre ?? null
      if (grupo === null) {
        salida.push({ clave: `${f.productoId}-${f.campo}`, titulo: t.nombre, detalle: f.campo === 'PRECIO' ? '' : t.campo, nombres: [], antes: t.antes, despues: t.despues, cambio: cambio(f.antesCentavos, f.despuesCentavos) })
        continue
      }
      const i = vistos.get(grupo)
      if (i === undefined) {
        vistos.set(grupo, salida.length)
        salida.push({ clave: `g-${grupo}`, titulo: grupo, detalle: '', nombres: [t.nombre], antes: t.antes, despues: t.despues, cambio: cambio(f.antesCentavos, f.despuesCentavos) })
      } else salida[i].nombres.push(t.nombre)
    }
    return salida.map((g) => (g.nombres.length === 0 ? g : { ...g, detalle: `grupo · ${g.nombres.length === 1 ? '1 producto' : `${g.nombres.length} productos`}` }))
  })
  const productosCambian = $derived(vista?.filas.length ?? 0)
  const textoProductos = $derived(productosCambian === 1 ? '1 producto' : `${productosCambian} productos`)
  /** «de Gaseosas y aguas de Distribuidora Sur», según los filtros. */
  const textoFiltros = $derived(
    [
      categorias.find((c) => c.id === categoriaId)?.nombre ?? rubros.find((r) => r.id === rubroId)?.nombre,
      marca.trim() === '' ? undefined : marca.trim(),
      proveedores.find((p) => p.id === proveedorId)?.nombre,
    ]
      .filter((x) => x !== undefined)
      .map((x) => `de ${x}`)
      .join(' '),
  )
  const cuanto = $derived(
    pedidoVista === null ? '' : pedidoVista.tipo === 'PORCENTAJE' ? `${String(pedidoVista.valorPb / 100).replace('.', ',')} %` : formatearPantalla(pedidoVista.valorCentavos),
  )

  function mensajeError(e: unknown): string {
    if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
    switch (e.codigo) {
      case 'sin_conexion':
        return MENSAJE_SIN_CONEXION
      case 'vista_previa_vencida':
        return 'Los precios cambiaron mientras tanto. Mirá la vista previa de nuevo.'
      case 'nada_para_aumentar':
        return 'No hay productos con esos filtros.'
      default:
        // aumento_fuera_de_rango y validaciones: el backend ya nombra el producto.
        return e.message
    }
  }

  function numeroDe(v: string): number | null {
    return v === '' ? null : Number(v)
  }

  async function previsualizar(ev?: SubmitEvent): Promise<void> {
    ev?.preventDefault()
    if (trabajando) return
    ok = null
    const r = validarAumento({ categoriaId, rubroId, marca, proveedorId }, tipo, valor)
    if (!r.ok) {
      error = r.error
      vista = null
      return
    }
    trabajando = true
    error = null
    const clave = claveActual
    try {
      vista = await productosApi.previsualizarAumento(r.pedido)
      pedidoVista = r.pedido
      claveVista = clave
      cambiaronEnElMedio = false
    } catch (e) {
      vista = null
      confirmando = false
      error = mensajeError(e)
    } finally {
      trabajando = false
    }
  }

  async function aplicar(): Promise<void> {
    if (trabajando || !vistaVigente || vista === null || pedidoVista === null) return
    trabajando = true
    error = null
    try {
      const r = await productosApi.aplicarAumento(pedidoVista, vista.huella)
      ok = `Listo: ${r.cambiados} precios actualizados. Las etiquetas quedaron en la cola.`
      confirmando = false
      vista = null
      pedidoVista = null
      alCambiarEtiquetas?.()
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'vista_previa_vencida') cambiaronEnElMedio = true
      else {
        confirmando = false
        error = mensajeError(e)
        if (e instanceof ErrorApi && e.codigo === 'nada_para_aumentar') vista = null
      }
    } finally {
      trabajando = false
    }
  }

  function verDeNuevo(): void {
    confirmando = false
    void previsualizar()
  }
</script>

<div class="flex min-h-0 flex-1 gap-3">
  <Panel titulo="Aumentar precios" class="w-85 max-w-[35%] shrink-0" claseCuerpo="overflow-y-auto p-3">
    <form class="flex flex-col gap-2.5" aria-label="Aumentar precios" onsubmit={(ev) => void previsualizar(ev)}>
      <h3 class="m-0 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">1 · Qué productos</h3>
      <ListaElegir rotulo="Rubro" id="aum-rubro" bind:value={rubroTxt} onchange={() => (categoriaTxt = '')}>
        <option value="">Todos</option>
        {#each rubros as r (r.id)}<option value={String(r.id)}>{r.nombre}</option>{/each}
      </ListaElegir>
      <ListaElegir rotulo="Categoría" id="aum-categoria" bind:value={categoriaTxt}>
        <option value="">Todas</option>
        {#each categoriasDelRubro as c (c.id)}<option value={String(c.id)}>{c.nombre}</option>{/each}
      </ListaElegir>
      <Campo rotulo="Marca" id="aum-marca" bind:value={marca} placeholder="Todas" />
      <ListaElegir rotulo="Proveedor" id="aum-proveedor" bind:value={proveedorTxt}>
        <option value="">Todos</option>
        {#each proveedores as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
      </ListaElegir>
      <h3 class="m-0 mt-1 flex h-6 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul">2 · Cuánto</h3>
      <FilaBotones opciones={TIPOS} elegido={tipo} onElegir={(t) => (tipo = t)} etiqueta="Tipo de aumento" semantica="pestanas" estirar testid="tipo-aumento" />
      <div class="flex gap-2.5">
        <Campo rotulo="Aumento" id="aum-valor" bind:value={valor} unidad={tipo === 'PORCENTAJE' ? '%' : '$'} inputmode="decimal" class="flex-1" />
        <Campo rotulo="Redondear hacia arriba a" value={vista === null ? 'Lo configurado' : vista.multiploCentavos === 0 ? 'Sin redondeo' : formatearPantalla(vista.multiploCentavos)} disabled class="flex-1" />
      </div>
      <Boton tamano="codigo" type="submit" disabled={trabajando}>Ver cómo quedan</Boton>
      <p class="m-0 text-detalle text-tinta-suave">El redondeo siempre es hacia arriba.</p>
    </form>
  </Panel>

  <Panel titulo={vista === null ? 'Cómo quedan' : `Cómo quedan · ${textoProductos}`} class="min-w-0 flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#snippet acciones()}
      {#if vista !== null}
        <span class="text-detalle text-tinta-suave max-xl:hidden" data-testid="barra-aumento">{textoProductos} {productosCambian === 1 ? 'cambia' : 'cambian'} de precio · todavía no se cambió nada</span>
        <Boton variante="principal" tamano="chico" icono="listo" disabled={trabajando || !vistaVigente} data-testid="aumento-aplicar" onclick={() => ((cambiaronEnElMedio = false), (confirmando = true))}>Aplicar el aumento</Boton>
      {/if}
    {/snippet}
    {#if error}<Aviso tipo="error" texto={error} rol="alert" onCerrar={() => (error = null)} />{/if}
    {#if ok}<Aviso tipo="listo" texto={ok} onCerrar={() => (ok = null)} />{/if}
    {#if vista === null}
      <EstadoVacio titulo="Todavía no hay vista previa." texto="Elegí los productos y cuánto, y tocá «Ver cómo quedan»." />
    {:else}
      {#if !vistaVigente}
        <Aviso tipo="atencion" titulo="Cambiaste los datos de la izquierda." texto="Tocá «Ver cómo quedan» para actualizar la lista." accion={{ texto: 'Actualizar', onclick: () => void previsualizar() }} />
      {/if}
      {#if vista.packsConPrecio > 0}
        <Aviso tipo="atencion" texto="{vista.packsConPrecio === 1 ? 'Hay 1 pack' : `Hay ${vista.packsConPrecio} packs`} con precio propio: no se aumentan. Revisalos a mano." />
      {/if}
      <div class="shrink-0 overflow-hidden rounded-control border border-linea">
        <table class="w-full table-fixed border-collapse text-control" aria-label="Vista previa" data-testid="tabla-aumento">
          <thead class="sobre-azul bg-azul text-minimo font-bold text-white">
            <tr class="h-6.5">
              <th class="pl-3 text-left">Producto</th>
              <th class="w-[28%] text-left max-xl:w-24"><span class="sr-only">Detalle</span></th>
              <th class="w-19 text-right">Antes</th>
              <th class="w-22 text-right">Después</th>
              <th class="w-20 pr-3 text-right">Cambio</th>
            </tr>
          </thead>
          <tbody>
            {#each filas as f (f.clave)}
              <tr class="h-9 border-b border-linea-renglon last:border-b-0" title={f.nombres.join(', ') || undefined}>
                <td class="truncate pl-3">{f.titulo}</td>
                <td class="truncate text-detalle text-tinta-suave">{f.detalle}</td>
                <td class="text-right">{f.antes}</td>
                <td class="text-right font-bold">{f.despues}</td>
                <td class="pr-3 text-right">{f.cambio}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <p class="m-0 text-detalle text-tinta-suave">Un grupo de precio cuenta como una sola fila.</p>
    {/if}
  </Panel>
</div>

{#if confirmando && vista !== null && pedidoVista !== null}
  <Ventana titulo="¿Aplicar el aumento?" onCerrar={() => (confirmando = false)} tamano="max-w-130" testid="modal-aplicar-aumento" cerrarDeshabilitado={trabajando}>
    <p class="m-0">Sube <b>{cuanto}</b> el precio de <b>{textoProductos}</b> {textoFiltros}.</p>
    <dl class="m-0 shrink-0 overflow-hidden rounded-control border border-linea text-control">
      <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Productos que cambian</dt><dd class="m-0 font-bold">{productosCambian}</dd></div>
      <div class="flex h-7.5 items-center justify-between border-b border-linea-renglon px-3"><dt>Packs con precio propio que no cambian</dt><dd class="m-0 font-bold">{vista.packsConPrecio}</dd></div>
      <div class="flex h-7.5 items-center justify-between px-3"><dt>Etiquetas que van a la cola</dt><dd class="m-0 font-bold">{productosCambian}</dd></div>
    </dl>
    {#if cambiaronEnElMedio}
      <Aviso tipo="error" rol="alert" titulo="Algunos precios cambiaron mientras mirabas la lista." texto="Revisá de nuevo antes de aplicar." accion={{ texto: 'Ver de nuevo', onclick: verDeNuevo }} />
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">Queda registrado quién aplicó el aumento.</p>
    {#snippet pie()}
      <Boton tamano="codigo" data-foco-inicial onclick={() => (confirmando = false)}>Volver</Boton>
      <Boton variante="principal" tamano="codigo" icono="listo" disabled={trabajando || cambiaronEnElMedio} data-testid="aumento-confirmar" onclick={() => void aplicar()}>Aplicar a los {productosCambian}</Boton>
    {/snippet}
  </Ventana>
{/if}
