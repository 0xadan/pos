<script lang="ts">
  // Reposición (lámina Q-Reposicion; RF-18, HU-14). A la izquierda los proveedores con cuántos productos hay que pedirles;
  // a la derecha, los del elegido: qué se vendió, cuánto queda, el mínimo y cuánto pedir (en packs cuando entra justo).
  // El backend calcula lo sugerido; acá se marca, se corrige y se arma el borrador, o se abre el que ya existe.
  // Lo anotado va primero, con quién lo anotó; se anota con el buscador de arriba y se quita en su renglón (T-NUE-150).
  // «Sugerencias de la IA» lleva al Asistente: el backend solo las da como borrador suyo (RF-83).
  import { onMount } from 'svelte'
  import { ErrorApi, mensajeError } from '../../../lib/api'
  import { motivoPC } from '../../../lib/encargo'
  import { formatearPantalla, importeLinea } from '../../../lib/dinero'
  import { diaAnotado, textoFueraDelBorrador, type NivelFaltante } from '../../../lib/faltantesApi'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteProductos, Producto } from '../../../lib/productosApi'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import type { ClienteReposicion, CuerpoPedido, ItemReposicion, Reposicion } from '../../../lib/reposicionApi'
  import { borradorPorProveedor, proveedoresReposicion, puedeRestar, restarPack, SIN_PROVEEDOR, sumarPack, textoCantidad, textoVacio, validarDias } from '../../../lib/reposicionVista'
  import { clienteFaltantes } from '../../../stores/faltantes.svelte'
  import { irA } from '../../../stores/ruta.svelte'
  import Aviso from '../../base/Aviso.svelte'
  import Boton from '../../base/Boton.svelte'
  import Estado from '../../base/Estado.svelte'
  import EstadoVacio from '../../base/EstadoVacio.svelte'
  import Icono from '../../base/Icono.svelte'
  import ListaElegir from '../../base/ListaElegir.svelte'
  import Panel from '../../base/Panel.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'
  import { armarPedido } from '../armarPedido'
  import ComprasTabs from '../ComprasTabs.svelte'
  import BuscarProducto from './BuscarProducto.svelte'
  import { cantidadEnPacks, textoPacks } from './packs'

  interface Props {
    reposicionApi: ClienteReposicion
    productosApi: ClienteProductos
    proveedores: FichaProveedor[]
  }
  let { reposicionApi, productosApi, proveedores }: Props = $props()

  type IdDias = 'compra' | '7' | '15' | '30' | 'otro'

  let dias = $state<IdDias>('compra')
  let otroTexto = $state('')
  let errorDias = $state<string | null>(null)
  let datos = $state<Reposicion | null>(null)
  let cargando = $state(true)
  let falloCarga = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let borradores = $state<Parameters<typeof borradorPorProveedor>[0]>([])
  let armando = $state(false)
  let asignando = $state(false)
  let quitando = $state(false)
  let elegidoId = $state<number | null>(null)
  /** Lo que se corrigió a mano, por producto (milésimas; 0 = no pedirlo). Lo demás va con lo sugerido. */
  let cambios = $state<Record<number, number>>({})
  let filaElegida = $state<number | null>(null)
  let consulta = 0
  /** Lo último que se pidió, para volver a pedir lo mismo al anotar o quitar. */
  let miradas: number | 'compra' = 'compra'

  const activos = $derived(proveedores.filter((p) => p.activo))

  /** Lo que se está por terminar. */
  function bajoElAviso(i: ItemReposicion): boolean {
    return i.stockMilesimas != null && i.stockAvisoMilesimas != null && i.stockMilesimas <= i.stockAvisoMilesimas
  }

  const grupos = $derived(datos === null ? [] : proveedoresReposicion(datos))
  const actual = $derived(grupos.find((g) => g.id === elegidoId) ?? grupos[0] ?? null)
  const borrador = $derived(actual?.grupo ? borradorPorProveedor(borradores, actual.id) : null)
  const fueraDelBorrador = $derived(borrador === null ? null : textoFueraDelBorrador(actual?.grupo?.anotadosFueraDelBorrador ?? 0))
  const items = $derived(actual?.items ?? [])
  /** Los días que se miraron en el elegido: cada uno tiene los suyos si se mira desde la última compra (RF-18). */
  const diasMirados = $derived(actual?.grupo?.dias ?? datos?.dias ?? 7)

  const pedir = (i: ItemReposicion): number => cambios[i.productoId] ?? i.cantidadSugeridaMilesimas
  const pack = (i: ItemReposicion): number => (i.tipo === 'PESABLE' ? 1 : i.unidadesPorPack)
  const marcados = $derived(items.filter((i) => pedir(i) > 0))
  const seleccion = $derived(new Set(marcados.map((i) => i.productoId)))

  /** Lo que saldría pedir lo marcado, con el último costo; `parcial` si a algún producto le falta el costo. */
  const estimado = $derived.by(() => {
    let centavos = 0
    let parcial = false
    for (const i of marcados) {
      if (i.ultimoCostoCentavos === null || i.ultimoCostoCentavos === 0) parcial = true
      else centavos += importeLinea(i.ultimoCostoCentavos, pedir(i))
    }
    return { centavos, parcial }
  })
  const minimo = $derived(actual === null ? null : (proveedores.find((p) => p.id === actual.id)?.pedidoMinimoCentavos ?? null))

  function marcar(i: ItemReposicion, marcada: boolean): void {
    if (!marcada) cambios[i.productoId] = 0
    else if (i.cantidadSugeridaMilesimas > 0) delete cambios[i.productoId]
    else cambios[i.productoId] = sumarPack(0, pack(i), i.tipo)
  }
  function sumar(i: ItemReposicion): void {
    cambios[i.productoId] = sumarPack(pedir(i), pack(i), i.tipo)
  }
  function restar(i: ItemReposicion): void {
    const c = pedir(i)
    cambios[i.productoId] = puedeRestar(c, pack(i), i.tipo) ? restarPack(c, pack(i), i.tipo) : 0
  }

  /** null: lo escrito no sirve. */
  function diasActuales(): number | 'compra' | null {
    if (dias === 'compra') return dias
    if (dias !== 'otro') return Number(dias)
    const v = validarDias(otroTexto)
    return v.ok ? v.dias : null
  }

  /** Con `conservar` queda lo que ya se corrigió a mano. */
  async function cargar(n: number | 'compra', conservar = false): Promise<void> {
    const mia = ++consulta
    miradas = n
    cargando = true
    try {
      const [r, b] = await Promise.all([reposicionApi.reposicion(n === 'compra' ? { desdeUltimaCompra: true } : { dias: n, proveedorId: null }), reposicionApi.pedidos({ estado: 'BORRADOR', limite: 500 })])
      if (mia !== consulta) return
      datos = r
      borradores = b
      if (!conservar) cambios = {}
      falloCarga = null
      errorDias = null
    } catch (e) {
      if (mia !== consulta) return
      // 400 por los días: el error va al lado del campo y la tabla queda como estaba.
      if (dias === 'otro' && e instanceof ErrorApi && e.codigo === 'datos_invalidos') errorDias = 'Elegí entre 1 y 90 días.'
      else falloCarga = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function recargar(): void {
    falloCarga = null
    const d = diasActuales()
    if (d === null) {
      errorDias = validarDias(otroTexto).ok ? null : 'Elegí entre 1 y 90 días.'
      return
    }
    errorDias = null
    void cargar(d)
  }

  function alElegirDias(): void {
    // «Otro» sin número todavía no pide nada; con uno, se valida igual que al escribirlo.
    if (dias !== 'otro' || otroTexto.trim() !== '') recargar()
  }

  function alEscribirOtro(): void {
    const v = validarDias(otroTexto)
    if (!v.ok) {
      errorDias = otroTexto.trim() === '' ? null : v.mensaje
      return
    }
    errorDias = null
    void cargar(v.dias)
  }

  /** Anota un producto que falta y lo deja elegido, en su proveedor; lo corregido a mano queda como estaba. */
  async function anotar(p: Producto, nivel: NivelFaltante): Promise<void> {
    aviso = null
    try {
      await clienteFaltantes.anotar(p.id, nivel)
      await cargar(miradas, true)
      elegidoId = grupos.find((g) => g.items.some((i) => i.productoId === p.id))?.id ?? elegidoId
      filaElegida = p.id
    } catch (e) {
      aviso = mensajeError(e)
    }
  }

  /** Quita lo anotado; el proveedor elegido y lo corregido a mano quedan como estaban. */
  async function quitarAnotado(i: ItemReposicion): Promise<void> {
    if (quitando) return
    quitando = true
    aviso = null
    elegidoId = actual?.id ?? null
    try {
      await clienteFaltantes.quitar(i.productoId)
      await cargar(miradas, true)
    } catch (e) {
      aviso = mensajeError(e)
    } finally {
      quitando = false
    }
  }

  async function asignar(i: ItemReposicion, v: string): Promise<void> {
    if (v === '' || asignando) return
    asignando = true
    aviso = null
    try {
      await reposicionApi.asignarProveedor(i.productoId, Number(v))
    } catch (e) {
      aviso = mensajeError(e)
    } finally {
      asignando = false
    }
    recargar()
  }

  async function armar(): Promise<void> {
    if (armando || actual?.grupo == null) return
    if (borrador !== null) {
      irA(hrefGestion('compras', 'reposicion', 'pedidos', borrador.id))
      return
    }
    armando = true
    aviso = null
    const cuerpo: CuerpoPedido = {
      proveedorId: actual.id,
      incluyeCostos: false,
      items: marcados.map((i) => ({ productoId: i.productoId, cantidadMilesimas: pedir(i), unidadesPorPack: pack(i), cantidadSugeridaMilesimas: i.cantidadSugeridaMilesimas, ...(i.motivo ? { motivo: i.motivo } : {}) })),
    }
    try {
      await armarPedido(reposicionApi, actual.id, actual.grupo, cuerpo)
    } catch (e) {
      aviso = mensajeError(e)
    } finally {
      armando = false
    }
  }

  const sinProveedor = $derived(actual?.id === SIN_PROVEEDOR)
  // En 1024 y 1366 las columnas de números se achican: debajo del producto tiene que entrar quién lo anotó.
  let anchoLista = $state(0)
  const angosta = $derived(anchoLista > 0 && anchoLista < 1000)
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    { id: 'vendido', titulo: diasMirados === 1 ? 'Vendido hoy' : angosta ? `Vendido ${diasMirados} d.` : `Vendido en ${diasMirados} días`, ancho: angosta ? 82 : 130, derecha: true },
    { id: 'quedan', titulo: 'Quedan', ancho: angosta ? 56 : 75, derecha: true },
    { id: 'minimo', titulo: 'Mínimo', ancho: angosta ? 56 : 70, derecha: true },
    ...(sinProveedor
      ? [{ id: 'proveedor', titulo: 'Proveedor', ancho: angosta ? 160 : 190 }]
      : [
          { id: 'viene', titulo: 'Viene en', ancho: angosta ? 66 : 90 },
          { id: 'sugerido', titulo: 'Sugerido', ancho: angosta ? 68 : 80, derecha: true },
          { id: 'pedir', titulo: 'Pedir', ancho: angosta ? 108 : 118 },
        ]),
  ])

  const vieneEn = (i: ItemReposicion): string => (i.tipo === 'PESABLE' ? 'Por kilo' : i.unidadesPorPack > 1 ? `Pack de ${i.unidadesPorPack}` : 'Unidad')

  onMount(() => recargar())
</script>

{#snippet loMarcado()}
  {#if actual?.grupo}
    <span class="text-detalle whitespace-nowrap text-tinta-suave" data-testid="reposicion-estimado" title={estimado.parcial ? 'Falta el costo de algún producto' : undefined}>
      {marcados.length === 1 ? '1 marcado' : `${marcados.length} marcados`} · {estimado.parcial ? 'más de ' : ''}{formatearPantalla(estimado.centavos)} estimado
    </span>
  {/if}
{/snippet}

<div class="flex min-h-0 flex-1 flex-col gap-3 text-texto">
  <ComprasTabs activa="reposicion">
    {#snippet acciones()}
      {#if dias === 'otro'}
        <input
          class="h-8.5 w-16 rounded-control border border-borde-control bg-superficie text-center"
          type="text"
          inputmode="numeric"
          aria-label="Días"
          aria-invalid={errorDias ? 'true' : undefined}
          data-testid="reposicion-otro"
          bind:value={otroTexto}
          oninput={alEscribirOtro}
        />
      {/if}
      {#if errorDias}<span class="text-detalle font-semibold text-error" role="alert" data-testid="reposicion-error-dias">{errorDias}</span>{/if}
      <ListaElegir class="w-62.5" etiqueta="Ventas que se miran" bind:value={dias} data-testid="reposicion-dias" onchange={alElegirDias}>
        <option value="compra">Desde la última compra{dias === 'compra' && actual?.grupo?.desdeUltimaCompra ? ` · ${diasMirados === 1 ? 'hoy' : `${diasMirados} días`}` : ''}</option>
        <option value="7">Según las ventas de 7 días</option>
        <option value="15">Según las ventas de 15 días</option>
        <option value="30">Según las ventas de 30 días</option>
        <option value="otro">Según otra cantidad de días</option>
      </ListaElegir>
    {/snippet}
  </ComprasTabs>

  {#if falloCarga}
    <Aviso tipo="error" titulo={falloCarga} rol="alert" testid="reposicion-no-carga" accion={{ texto: 'Reintentar', onclick: recargar }} />
  {/if}
  {#if aviso}<Aviso tipo="error" titulo={aviso} rol="alert" testid="reposicion-aviso" onCerrar={() => (aviso = null)} />{/if}

  {#if !falloCarga || datos}
    <BuscarProducto {productosApi} texto="Anotar un producto que falta" onProducto={() => {}} onError={(m) => (aviso = m)} onBuscar={() => (aviso = null)}>
      {#snippet acciones(p, limpiar)}
        {#each [['POCO', 'Queda poco', 'atencion'], ['ACABADO', 'Se acabó', 'cerrar']] as const as [nivel, nombre, icono] (nivel)}
          <Boton
            tamano="chico"
            {icono}
            aria-label="{nombre} {p.nombre}"
            data-testid="reposicion-anotar-{nivel.toLowerCase()}"
            onclick={() => {
              limpiar()
              void anotar(p, nivel)
            }}>{nombre}</Boton
          >
        {/each}
      {/snippet}
    </BuscarProducto>
    <div class="flex min-h-0 flex-1 flex-col gap-3 xl:flex-row" data-testid="tabla-reposicion">
      {#if datos && !cargando && grupos.length === 0}
        <Panel etiqueta="Reposición" class="flex-1">
          <EstadoVacio titulo={textoVacio(datos.dias)} texto="Todavía no hay ventas suficientes para sugerir cuánto pedir." testid="reposicion-vacia" />
        </Panel>
      {:else}
        <Panel titulo="Por proveedor" class="shrink-0 max-xl:max-h-48 xl:w-62.5 2xl:w-82.5" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
          <table class="w-full table-fixed border-collapse overflow-hidden rounded-control border border-linea" aria-label="Por proveedor">
            <thead class="sobre-azul bg-azul text-minimo text-white">
              <tr class="h-7"><th class="pl-3 text-left">Proveedor</th><th class="w-24 pr-3 text-right">Para pedir</th></tr>
            </thead>
            <tbody>
              {#each grupos as g (g.id)}
                {@const si = g.id === actual?.id}
                <tr
                  class="h-10 cursor-pointer border-b border-linea-renglon {si ? 'bg-azul-claro font-bold' : 'hover:bg-azul-muy-claro'}"
                  tabindex="0"
                  aria-selected={si}
                  data-testid="reposicion-proveedor"
                  data-proveedor={g.nombre}
                  onclick={() => (elegidoId = g.id)}
                  onkeydown={(ev) => {
                    if (ev.key === 'Enter' || ev.key === ' ') {
                      ev.preventDefault()
                      elegidoId = g.id
                    }
                  }}
                >
                  <td class="truncate pl-3 {si ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">
                    {#if g.id === SIN_PROVEEDOR}<Estado tono="atencion" texto="Sin proveedor" />{:else}{g.nombre}{/if}
                    {#if g.anotados > 0}
                      <span class="block text-detalle font-normal text-tinta-suave" data-testid="reposicion-anotados">{g.anotados === 1 ? '1 anotado' : `${g.anotados} anotados`}</span>
                    {/if}
                  </td>
                  <td class="pr-3 text-right">{g.items.length}</td>
                </tr>
              {/each}
            </tbody>
          </table>
          <p class="m-0 text-detalle text-tinta-suave">Los productos sin proveedor se asignan desde su ficha o desde acá.</p>
        </Panel>

        {#if actual}
          <section bind:clientWidth={anchoLista} class="flex min-h-64 min-w-0 flex-1 flex-col overflow-hidden rounded-bloque border border-linea bg-superficie" data-testid="reposicion-grupo" data-proveedor={actual.nombre} aria-label="Para pedir a {actual.nombre}">
            <header class="flex min-h-11 shrink-0 flex-wrap items-center gap-x-3 gap-y-1 border-b border-linea px-3 py-1">
              <!-- Con el aviso del borrador, lo marcado baja debajo del título para que todo entre en una línea. -->
              <div class="min-w-0 flex-auto">
                <h2 class="m-0 truncate text-panel font-extrabold">{actual.nombre} · {items.length === 1 ? '1 producto' : `${items.length} productos`} para pedir</h2>
                {#if fueraDelBorrador}{@render loMarcado()}{/if}
              </div>
              {#if !fueraDelBorrador}{@render loMarcado()}{/if}
              <Boton tamano="encabezado" href={hrefGestion('asistente')} data-testid="reposicion-ia">Sugerencias de la IA</Boton>
              {#if actual.grupo}
                <!-- Juntos: el aviso habla del borrador que abre el botón. -->
                <span class="ml-auto flex items-center gap-3">
                  {#if fueraDelBorrador}<Estado tono="atencion" texto={fueraDelBorrador} testid="reposicion-fuera-borrador" />{/if}
                  <Boton
                    variante="principal"
                    tamano="encabezado"
                    icono="listo"
                    disabled={armando || (borrador === null && marcados.length === 0)}
                    data-testid={borrador !== null ? 'reposicion-editar' : 'reposicion-armar'}
                    onclick={() => void armar()}>{borrador !== null ? 'Editar el pedido' : 'Armar el pedido'}</Boton
                  >
                </span>
              {/if}
            </header>
            <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-3">
              <Tabla
                altoFila={42}
                {columnas}
                filas={items}
                clave={(i) => i.productoId}
                etiqueta="Productos de {actual.nombre}"
                elegida={filaElegida ?? items[0]?.productoId ?? null}
                onElegir={(i) => (filaElegida = i.productoId)}
                seleccion={sinProveedor ? undefined : seleccion}
                onSeleccionar={sinProveedor ? undefined : (k, m) => marcar(items.find((i) => i.productoId === k)!, m)}
                nombreFila={(i) => i.nombre}
                testidFila={() => 'reposicion-fila'}
                class="shrink-0"
              >
                {#snippet celda(i, c)}
                  <span class="flex min-h-10 min-w-0 items-center {c.derecha ? 'justify-end' : ''}">
                    {#if c.id === 'producto'}
                      <!-- «Quitar» va en el segundo renglón: el nombre usa todo el ancho y se lee el tamaño. -->
                      <span class="min-w-0 flex-1">
                        <span class="block truncate" data-testid="reposicion-nombre" title={[i.nombre, i.marca, i.rubroNombre].filter(Boolean).join(' · ')}>{i.nombre}{#if i.vendidoMilesimas === 0}<span class="ml-1 text-detalle font-normal text-tinta-suave">· sin ventas</span>{/if}</span>
                        {#if i.anotado}
                          {@const m = motivoPC(i.anotado.nivel === 'POCO' ? 'QUEDA_POCO' : 'SE_ACABO')!}
                          <span class="-mt-0.5 flex items-center gap-1.5" data-testid="reposicion-anotado">
                            <span class="shrink-0"><Estado tono={m.tono} texto={m.texto} icono={m.icono} /></span>
                            <!-- Se corta el nombre; el día, nunca. -->
                            <span class="flex min-w-0 text-detalle font-normal text-tinta-suave" title="{i.anotado.usuarioNombre} · {diaAnotado(i.anotado.anotadoEn)}"
                              ><span class="truncate">{i.anotado.usuarioNombre}</span><span class="shrink-0 whitespace-pre">{` · ${diaAnotado(i.anotado.anotadoEn)}`}</span></span
                            >
                            <Boton tamano="renglon" class="mr-1.5 shrink-0" aria-label="Quitar lo anotado de {i.nombre}" disabled={quitando} data-testid="reposicion-quitar-anotado" onclick={(ev) => { ev.stopPropagation(); void quitarAnotado(i) }}>Quitar</Boton>
                          </span>
                        {/if}
                      </span>
                    {:else if c.id === 'vendido'}
                      {textoCantidad(i.vendidoMilesimas, i.tipo)}{i.tipo === 'PESABLE' ? '' : ' u.'}
                    {:else if c.id === 'quedan'}
                      {#if i.stockMilesimas == null}
                        <span class="text-tinta-suave" data-testid="reposicion-quedan">—</span>
                      {:else}
                        <span class="flex items-center gap-1 {bajoElAviso(i) ? 'font-bold text-error' : ''}" data-testid="reposicion-quedan">
                          {#if bajoElAviso(i)}<Icono nombre="atencion" tamano={13} />{/if}{textoCantidad(i.stockMilesimas, i.tipo)}{i.tipo === 'PESABLE' ? '' : ' u.'}
                        </span>
                      {/if}
                    {:else if c.id === 'minimo'}
                      {#if i.stockMinimoMilesimas != null}{textoCantidad(i.stockMinimoMilesimas, i.tipo)}{i.tipo === 'PESABLE' ? '' : ' u.'}{:else}<span class="text-tinta-suave">—</span>{/if}
                    {:else if c.id === 'viene'}
                      <span class="truncate">{vieneEn(i)}</span>
                    {:else if c.id === 'sugerido'}
                      <b>{pedir(i) > 0 ? textoPacks(i.cantidadSugeridaMilesimas, pack(i), i.tipo) : '—'}</b>
                    {:else if c.id === 'pedir'}
                      <span class="flex items-center gap-1.5">
                        <Boton tamano="renglon" soloIcono icono="menos" nombre="Menos {i.nombre}" disabled={pedir(i) === 0} onclick={(ev) => { ev.stopPropagation(); restar(i) }} />
                        <b class="w-8 text-center" data-testid="reposicion-pedir">{cantidadEnPacks(pedir(i), pack(i), i.tipo).numero}</b>
                        <Boton tamano="renglon" soloIcono icono="mas" nombre="Más {i.nombre}" onclick={(ev) => { ev.stopPropagation(); sumar(i) }} />
                      </span>
                    {:else}
                      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
                      <span class="w-full" onclick={(ev) => ev.stopPropagation()}>
                        <ListaElegir value="" etiqueta="Proveedor de {i.nombre}" disabled={asignando} data-testid="reposicion-asignar" onchange={(v) => void asignar(i, v)}>
                          <option value="">Elegir proveedor</option>
                          {#each activos as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
                        </ListaElegir>
                      </span>
                    {/if}
                  </span>
                {/snippet}
              </Tabla>
              {#if minimo !== null && !estimado.parcial && marcados.length > 0}
                {#if estimado.centavos >= minimo}
                  <Aviso tipo="listo" titulo="El pedido va por {formatearPantalla(estimado.centavos)} y pasa el mínimo de {actual.nombre}." texto="El mínimo es {formatearPantalla(minimo)}." testid="reposicion-minimo" />
                {:else}
                  <Aviso tipo="atencion" titulo="Pedido mínimo {formatearPantalla(minimo)}: faltan {formatearPantalla(minimo - estimado.centavos)}." testid="reposicion-minimo" />
                {/if}
              {/if}
              <p class="m-0 text-detalle text-tinta-suave">
                El sugerido sale de lo vendido y del mínimo de cada producto.
              </p>
            </div>
          </section>
        {/if}
      {/if}
    </div>
  {/if}
</div>
