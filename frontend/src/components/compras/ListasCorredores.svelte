<script lang="ts">
  // «Listas de precios» (RF-17, CU-03, CP-17, RN-17, RN-24; lámina Q-Listas-de-precios). Quién vende más barato: un
  // bloque por producto con un renglón por proveedor (el mejor primero, «Mejor») y «Sumar al pedido»; al costado, las
  // listas cargadas. Funciona sin internet y sin IA: solo lee lo ya guardado. Son cotizaciones: no cambian costos ni
  // precios. Lo que viene del archivo es texto (RN-24): nada de HTML.
  import { mensajeError } from '../../lib/api'
  import { onDestroy, onMount } from 'svelte'
  import { hrefGestion } from '../../lib/gestion'
  import type { ClienteListas, CotizacionComparada, ListaCargada, ProductoComparado } from '../../lib/listasApi'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { borradorPorProveedor, cuerpoDesdePedido } from '../../lib/reposicionVista'
  import {
    TEXTO_HAY_MAS,
    TEXTO_LISTAS_VACIA,
    textoCotizacionesGuardadas,
    textoDiferenciaPb,
    textoPorUnidad,
    textoSinResultados,
  } from '../../lib/listaVista'
  import { estadoUsoIA, type Uso } from '../../lib/usoIA'
  import { consumirGuardadaLista } from '../../stores/lista.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Panel from '../base/Panel.svelte'
  import ComprasTabs from './ComprasTabs.svelte'
  import { diaMesDeFecha, fechaCorta, hoyAR } from '../../lib/fechaAR'

  interface Props {
    listasApi: ClienteListas
    reposicionApi: Pick<ClienteReposicion, 'pedidos' | 'pedido' | 'crear' | 'guardar'>
  }
  let { listasApi, reposicionApi }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_7.5rem_6.25rem_10rem_4.375rem_5.625rem]'
  const ESPERA_BUSQUEDA_MS = 250

  let texto = $state('')
  let productos = $state<ProductoComparado[]>([])
  let hayMas = $state(false)
  let cargando = $state(true)
  let errorCarga = $state<string | null>(null)
  let guardada = $state<{ texto: string; archivo: boolean } | null>(null)
  let consulta = 0
  let espera: ReturnType<typeof setTimeout> | undefined
  let lecturas = $state<Uso | null>(null)

  let cargadas = $state<ListaCargada[]>([])

  const OPCIONES = [
    { id: 'todos', nombre: 'Todos' },
    { id: 'diferencia', nombre: 'Donde hay diferencia' },
    { id: 'compro', nombre: 'Los que compro' },
  ] as const
  type Filtro = (typeof OPCIONES)[number]['id']
  /** La lámina arranca en «Donde hay diferencia»; sin ninguna diferencia (una sola lista) se ven todos. */
  let elegido = $state<Filtro | null>(null)
  const conDiferencia = (p: ProductoComparado) => p.cantidadProveedores > 1 && p.diferenciaMaxCentavos > 0
  const filtro = $derived<Filtro>(elegido ?? (productos.some(conDiferencia) ? 'diferencia' : 'todos'))
  const visibles = $derived(
    productos.filter((p) => {
      if (filtro === 'diferencia') return conDiferencia(p)
      if (filtro === 'compro') return p.costoActualReal && p.costoActualCentavos > 0
      return true
    }),
  )

  /** Una lista de más de 30 días: el precio puede haber cambiado. */
  const DIAS_VIEJA = 30
  const hoy = hoyAR()
  const limiteVieja = new Date(Date.parse(hoy) - DIAS_VIEJA * 86_400_000).toISOString().slice(0, 10)

  /** «22/12» si es de este año; si no, con el año. */
  function diaMes(f: string): string {
    return f.slice(0, 4) === hoy.slice(0, 4) ? diaMesDeFecha(f) : fechaCorta(f)
  }

  /** Cuánto más caro que el mejor, en puntos básicos enteros (truncado, como `diferencia_max_pb` del backend). */
  function diferencia(c: CotizacionComparada, p: ProductoComparado): string {
    if (c.esMejor || p.mejorCostoUnitarioCentavos <= 0) return ''
    const pb = Math.trunc(((c.costoUnitarioCentavos - p.mejorCostoUnitarioCentavos) * 10_000) / p.mejorCostoUnitarioCentavos)
    return `+${textoDiferenciaPb(pb, p.cantidadProveedores)}`
  }

  function vieneEn(c: CotizacionComparada, p: ProductoComparado): string {
    if (p.productoTipo === 'PESABLE') return 'Por kilo'
    // El backend no dice cómo viene: hasta 6 es un pack; más, una caja (como la lámina Q-Listas).
    return c.unidadesPorPack > 1 ? `${c.unidadesPorPack > 6 ? 'Caja' : 'Pack'} de ${c.unidadesPorPack}` : 'Unidad'
  }

  let sumando = $state(false)
  let aviso = $state<{ tono: 'exito' | 'aviso' | 'error'; texto: string; pedidoId: number | null } | null>(null)

  /** Suma un pack (o 1 kg) al borrador de ese proveedor; si no tiene, lo crea. */
  async function sumarAlPedido(p: ProductoComparado, c: CotizacionComparada): Promise<void> {
    if (sumando) return
    sumando = true
    aviso = null
    try {
      const pack = p.productoTipo === 'NORMAL' ? Math.max(1, c.unidadesPorPack) : 1
      const item = { productoId: p.productoId, cantidadMilesimas: pack * 1000, unidadesPorPack: pack, cantidadSugeridaMilesimas: null }
      const borrador = borradorPorProveedor(await reposicionApi.pedidos({ estado: 'BORRADOR', proveedorId: c.proveedorId, limite: 500 }), c.proveedorId)
      if (borrador === null) {
        const nuevo = await reposicionApi.crear({ proveedorId: c.proveedorId, incluyeCostos: false, items: [item] })
        aviso = { tono: 'exito', texto: `Se armó un pedido a ${c.proveedorNombre} con ${p.productoNombre}.`, pedidoId: nuevo.id }
        return
      }
      const pedido = await reposicionApi.pedido(borrador.id)
      if (pedido.items.some((i) => i.productoId === p.productoId)) {
        aviso = { tono: 'aviso', texto: `${p.productoNombre} ya está en el pedido a ${c.proveedorNombre}.`, pedidoId: pedido.id }
        return
      }
      const cuerpo = cuerpoDesdePedido(pedido)
      await reposicionApi.guardar(pedido.id, { ...cuerpo, items: [...cuerpo.items, item] })
      aviso = { tono: 'exito', texto: `${p.productoNombre} se sumó al pedido a ${c.proveedorNombre}.`, pedidoId: pedido.id }
    } catch (e) {
      aviso = { tono: 'error', texto: mensajeError(e), pedidoId: null }
    } finally {
      sumando = false
    }
  }

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      const r = await listasApi.comparar(texto)
      if (mia !== consulta) return
      productos = r.productos
      hayMas = r.hayMas
      errorCarga = null
    } catch (e) {
      if (mia !== consulta) return
      productos = []
      hayMas = false
      errorCarga = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function alEscribir(valor: string): void {
    texto = valor
    clearTimeout(espera)
    espera = setTimeout(() => void cargar(), ESPERA_BUSQUEDA_MS)
  }

  function reintentar(): void {
    cargando = true
    void cargar()
  }

  onMount(() => {
    // Al volver de guardar: el aviso verde, o el ámbar si el archivo no se pudo archivar (la lista quedó guardada igual).
    const g = consumirGuardadaLista()
    if (g !== null) guardada = g.avisoArchivo !== null ? { texto: g.avisoArchivo, archivo: true } : { texto: textoCotizacionesGuardadas(g.itemsGuardados), archivo: false }
    void cargar()
    void listasApi.listas?.().then(
      (l) => (cargadas = l),
      () => {},
    )
    void estadoUsoIA(api).then(
      (u) => (lecturas = u.listas),
      () => {},
    )
  })
  onDestroy(() => clearTimeout(espera))
</script>

<ComprasTabs activa="listas">
  {#snippet acciones()}
    <Boton variante="principal" tamano="encabezado" icono="mas" href={hrefGestion('compras', 'listas', 'subir')} data-testid="subir-lista">Subir una lista</Boton>
  {/snippet}
</ComprasTabs>

<div class="flex min-h-0 flex-1 gap-3 max-[1279px]:flex-col max-[1279px]:overflow-y-auto">
  <Panel titulo="Quién vende más barato" class="flex-1 max-[1279px]:shrink-0">
    {#if guardada}
      <div data-testid="lista-guardada" data-tono={guardada.archivo ? 'aviso' : 'exito'} class="shrink-0">
        <Aviso tipo={guardada.archivo ? 'atencion' : 'listo'} titulo={guardada.texto} onCerrar={() => (guardada = null)} />
      </div>
    {/if}
    {#if aviso}
      <div data-testid="listas-pedido" data-tono={aviso.tono} class="shrink-0">
        <Aviso
          tipo={aviso.tono === 'exito' ? 'listo' : aviso.tono === 'aviso' ? 'atencion' : 'error'}
          titulo={aviso.texto}
          onCerrar={() => (aviso = null)}
          accion={aviso.pedidoId === null ? undefined : { texto: 'Ver pedido', href: hrefGestion('compras', 'reposicion', 'pedidos', aviso.pedidoId) }}
        />
      </div>
    {/if}
    {#if errorCarga}
      <div data-testid="listas-error" data-tono="error" class="shrink-0">
        <Aviso tipo="error" titulo={errorCarga} accion={{ texto: 'Reintentar', onclick: reintentar, testid: 'listas-reintentar' }} />
      </div>
    {:else if hayMas}
      <Aviso tipo="info" titulo={TEXTO_HAY_MAS} testid="listas-hay-mas" class="shrink-0" />
    {/if}

    <div class="flex shrink-0 flex-wrap items-center gap-3">
      <Buscador value={texto} etiqueta="Buscar producto" placeholder="Buscar un producto" class="min-w-60 flex-1" data-testid="buscar-listas" oninput={(ev) => alEscribir(ev.currentTarget.value)} />
      <FilaBotones variante="pildoras" opciones={OPCIONES} elegido={filtro} onElegir={(f) => (elegido = f)} etiqueta="Mostrar" testid="listas-filtro" />
    </div>

    {#if !errorCarga && !cargando && visibles.length === 0}
      {#if filtro !== 'todos' && productos.length > 0}
        <EstadoVacio titulo="Ningún producto con ese filtro." testid="listas-sin-baratos" />
      {:else if texto.trim() !== ''}
        <EstadoVacio titulo={textoSinResultados(texto)} testid="listas-sin-resultados" />
      {:else}
        <EstadoVacio titulo={TEXTO_LISTAS_VACIA} texto="Subí el PDF o la foto que te manda el corredor." testid="listas-vacia">
          {#snippet accion()}
            <Boton variante="principal" icono="mas" href={hrefGestion('compras', 'listas', 'subir')}>Subir una lista</Boton>
          {/snippet}
        </EstadoVacio>
      {/if}
    {:else if !errorCarga}
      <div role="table" aria-label="Comparación de listas" data-testid="tabla-listas" class="min-h-24 shrink overflow-auto rounded-control border border-linea text-control">
        <div role="row" class="sticky top-0 z-1 grid h-6.5 min-w-[40rem] items-center gap-2.5 bg-azul pr-3 pl-7 text-minimo font-bold text-white {COLUMNAS}">
          <span role="columnheader">Proveedor</span>
          <span role="columnheader">Viene en</span>
          <span role="columnheader" class="text-right">Por unidad</span>
          <span role="columnheader">Lista del</span>
          <span role="columnheader" class="text-right">Diferencia</span>
          <span role="columnheader"><span class="sr-only">Mejor precio</span></span>
        </div>
        {#each visibles as p (p.productoId)}
          {@const mejor = p.cotizaciones[0]}
          <div role="rowgroup" class="min-w-[40rem]" data-testid="lista-producto">
            <div role="row" class="flex min-h-8 items-center gap-2.5 border-b border-linea-renglon bg-azul-muy-claro px-3 py-0.5">
              <span role="cell" class="flex min-w-0 flex-1 items-baseline">
                <b class="truncate" data-testid="lista-producto-nombre">{p.productoNombre}</b>
              </span>
              {#if mejor}
                <span role="cell">
                  <Boton
                    tamano="renglon"
                    icono="mas"
                    data-testid="lista-pedir"
                    disabled={sumando || p.productoTipo === 'PRECIO_LIBRE'}
                    aria-label="Sumar {p.productoNombre} al pedido a {mejor.proveedorNombre}"
                    onclick={() => void sumarAlPedido(p, mejor)}>Sumar al pedido</Boton
                  >
                </span>
              {/if}
            </div>
            {#each p.cotizaciones as c, i (c.id)}
              {@const vieja = c.vigenciaDesde < limiteVieja}
              <div role="row" class="grid min-h-8.5 items-center gap-2.5 border-b border-linea-renglon pr-3 pl-7 {COLUMNAS}" data-testid="lista-cotizacion">
                <span role="cell" class="truncate">{c.proveedorNombre}</span>
                <span role="cell" class="truncate text-tinta-suave" title={c.unidadesPorPack > 1 ? `El pack: ${textoPorUnidad(c.precioCostoCentavos, p.productoTipo)}` : undefined}>{vieneEn(c, p)}</span>
                <b role="cell" class="truncate text-right" data-testid="lista-por-unidad">{c.estimado ? 'aprox. ' : ''}{textoPorUnidad(c.costoUnitarioCentavos, p.productoTipo)}</b>
                <span role="cell" class="truncate" title={vieja ? `${c.costoVisto ? 'Visto' : 'Lista de'} hace más de 30 días: el precio puede haber cambiado` : undefined} data-testid="lista-desde">
                  {#if vieja}<Estado tono="atencion" texto="{diaMes(c.vigenciaDesde)} · {c.costoVisto ? 'visto hace mucho' : 'lista vieja'}" />{:else}{diaMes(c.vigenciaDesde)}{c.costoVisto ? ' · costo visto' : ''}{/if}
                </span>
                <span role="cell" class="text-right text-tinta-suave" data-testid={i > 0 && i === p.cotizaciones.length - 1 ? 'lista-diferencia' : undefined}>{diferencia(c, p)}</span>
                <span role="cell">{#if c.esMejor}<Estado tono="listo" texto="Mejor" />{/if}</span>
              </div>
            {/each}
          </div>
        {/each}
      </div>
      <p class="m-0 shrink-0 text-detalle text-tinta-suave" data-testid="listas-estimado">
        Son precios de lista, no costos reales: tu costo cambia recién al cargar una compra. Una lista de más de 30 días se marca como vieja.
      </p>
    {/if}
  </Panel>

  <Panel titulo={cargadas.length > 0 ? `Listas cargadas · ${cargadas.length}` : 'Listas cargadas'} class="w-95 shrink-0 max-[1279px]:w-auto" testid="listas-cargadas">
    {#if cargadas.length > 0}
      <div role="table" aria-label="Listas cargadas" class="shrink-0 overflow-hidden rounded-control border border-linea text-control">
        <div role="row" class="grid h-6.5 grid-cols-[minmax(0,1fr)_5.5rem_4.5rem] items-center gap-2 bg-azul px-3 text-minimo font-bold text-white">
          <span role="columnheader">Proveedor</span>
          <span role="columnheader">Lista del</span>
          <span role="columnheader" class="text-right">Productos</span>
        </div>
        {#each cargadas as c (c.proveedorId)}
          <div role="row" class="grid min-h-9 grid-cols-[minmax(0,1fr)_5.5rem_4.5rem] items-center gap-2 border-b border-linea-renglon px-3 last:border-b-0">
            <span role="cell" class="truncate">{c.proveedorNombre}</span>
            <span role="cell">{#if c.vigenciaDesde < limiteVieja}<Estado tono="atencion" texto={diaMes(c.vigenciaDesde)} />{:else}{diaMes(c.vigenciaDesde)}{/if}</span>
            <span role="cell" class="text-right">{c.productos}</span>
          </div>
        {/each}
      </div>
    {/if}
    <!-- Sin listas, el recuadro vacío de la izquierda ya dice qué subir. -->
    {#if cargadas.length > 0}<p class="m-0 shrink-0 text-detalle text-tinta-suave">Subí el PDF o la foto que te manda el corredor. Se lee con IA, con los mismos topes y avisos que las boletas.</p>{/if}
    {#if lecturas}
      <div class="flex h-7.5 shrink-0 items-center justify-between gap-2 rounded-control border border-linea px-3 text-control">
        <span>Lecturas de hoy</span><b>{lecturas.usadas} de {lecturas.tope}</b>
      </div>
    {/if}
  </Panel>
</div>
