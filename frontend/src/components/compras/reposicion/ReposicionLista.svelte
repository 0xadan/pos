<script lang="ts">
  // Lista sugerida de reposición (RF-18, HU-14; T-PC6-02, dibujos Reposicion, ReposicionFiltro, ReposicionVacia,
  // ReposicionErrorDias, ReposicionNoCarga, ReposicionProveedorBaja). El backend calcula; acá se muestra, se arma el
  // borrador de un proveedor («Armar pedido») o se abre el que ya existe («Editar pedido»).
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../../lib/api'
  import ComprasTabs from '../ComprasTabs.svelte'
  import { hrefGestion } from '../../../lib/gestion'
  import type { ClienteReposicion, GrupoReposicion, ItemReposicion, Reposicion } from '../../../lib/reposicionApi'
  import {
    borradorPorProveedor,
    insigniasGrupo,
    rangoTexto,
    textoCantidad,
    textoPack,
    textoVacio,
    validarDias,
  } from '../../../lib/reposicionVista'
  import { formatearPantalla, importeLinea } from '../../../lib/dinero'
  import { armarPedido } from '../armarPedido'
  import type { FichaProveedor } from '../../../lib/proveedores'
  import { irA } from '../../../stores/ruta.svelte'
  import AvisoGestion from '../../gestion/AvisoGestion.svelte'
  import CabeceraGestion from '../../gestion/CabeceraGestion.svelte'
  import SubVistas from '../../gestion/SubVistas.svelte'
  import Chips from '../../gestion/Chips.svelte'
  import Desplegable from '../../gestion/Desplegable.svelte'
  import EstadoVacio from '../../gestion/EstadoVacio.svelte'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'
  import { mensajeError } from '../errores'

  interface Props {
    reposicionApi: ClienteReposicion
    proveedores: FichaProveedor[]
  }
  let { reposicionApi, proveedores }: Props = $props()

  type IdDias = '7' | '15' | '30' | 'otro'
  const OPCIONES: readonly { id: IdDias; texto: string }[] = [
    { id: '7', texto: '7 días' },
    { id: '15', texto: '15 días' },
    { id: '30', texto: '30 días' },
    { id: 'otro', texto: 'Otro' },
  ]
  /** «Quedan» en ámbar cuando el stock está en el aviso o por debajo (lienzo 64be, GestReposicion). */
  function bajoElAviso(i: ItemReposicion): boolean {
    return i.stockMilesimas != null && i.stockAvisoMilesimas != null && i.stockMilesimas <= i.stockAvisoMilesimas
  }
  /** Lo que se está por terminar, primero; el resto queda en el orden del backend (más vendido primero). */
  function ordenar(items: readonly ItemReposicion[]): ItemReposicion[] {
    return [...items.filter(bajoElAviso), ...items.filter((i) => !bajoElAviso(i))]
  }
  /** Lo que saldría pedir lo sugerido, con el último costo; `parcial` si a algún producto le falta el costo. */
  function estimado(items: readonly ItemReposicion[]): { centavos: number; parcial: boolean } {
    let centavos = 0
    let parcial = false
    for (const i of items) {
      if (i.ultimoCostoCentavos === null || i.ultimoCostoCentavos === 0) parcial = true
      else centavos += importeLinea(i.ultimoCostoCentavos, i.cantidadSugeridaMilesimas)
    }
    return { centavos, parcial }
  }
  /** «Pedido mínimo $50.000: faltan $12.000»; null si llega, si no tiene mínimo o si no se sabe el total. */
  function faltaMinimo(proveedor: number, e: { centavos: number; parcial: boolean }): string | null {
    const minimo = proveedores.find((p) => p.id === proveedor)?.pedidoMinimoCentavos ?? null
    if (minimo === null || e.parcial || e.centavos >= minimo) return null
    return `Pedido mínimo ${formatearPantalla(minimo)}: faltan ${formatearPantalla(minimo - e.centavos)}`
  }
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_6.875em_6.875em_6.25em_7.5em]'

  let chip = $state<IdDias>('7')
  let otroTexto = $state('')
  let errorDias = $state<string | null>(null)
  let proveedorId = $state('')
  let datos = $state<Reposicion | null>(null)
  let cargando = $state(true)
  let falloCarga = $state<string | null>(null)
  let aviso = $state<string | null>(null)
  let borradores = $state<Parameters<typeof borradorPorProveedor>[0]>([])
  let armando = $state(false)
  let consulta = 0

  const activos = $derived(proveedores.filter((p) => p.activo))
  const hayItems = $derived(datos !== null && (datos.grupos.length > 0 || datos.sinProveedor.length > 0))

  function diasActuales(): number | null {
    if (chip !== 'otro') return Number(chip)
    const v = validarDias(otroTexto)
    return v.ok ? v.dias : null
  }

  async function cargar(dias: number): Promise<void> {
    const mia = ++consulta
    cargando = true
    try {
      const [r, b] = await Promise.all([
        reposicionApi.reposicion({ dias, proveedorId: proveedorId === '' ? null : Number(proveedorId) }),
        reposicionApi.pedidos({ estado: 'BORRADOR', limite: 500 }),
      ])
      if (mia !== consulta) return
      datos = r
      borradores = b
      falloCarga = null
      errorDias = null
    } catch (e) {
      if (mia !== consulta) return
      // 400 por los días: el error va al lado del campo y la tabla queda como estaba.
      if (chip === 'otro' && e instanceof ErrorApi && e.codigo === 'datos_invalidos') errorDias = 'Elegí entre 1 y 90 días.'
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

  function elegirChip(id: IdDias): void {
    chip = id
    if (id === 'otro') {
      // Sin número todavía no hay nada que pedir; con uno, se valida igual que al escribirlo.
      if (otroTexto.trim() !== '') recargar()
      return
    }
    recargar()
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

  function textoMarca(i: ItemReposicion): string {
    return i.marca ? `${i.marca} · ${i.rubroNombre}` : i.rubroNombre
  }

  let asignando = $state(false)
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

  async function armar(g: GrupoReposicion): Promise<void> {
    if (armando) return
    armando = true
    aviso = null
    try {
      await armarPedido(reposicionApi, g.proveedorId, g)
    } catch (e) {
      aviso = mensajeError(e)
    } finally {
      armando = false
    }
  }

  function editar(id: number): void {
    irA(hrefGestion('compras', 'reposicion', 'pedidos', id))
  }

  onMount(() => recargar())
</script>

<CabeceraGestion titulo="Compras">
  {#snippet acciones()}
    <SubVistas items={[
      { id: 'sugerido' as const, texto: 'Para reponer', href: hrefGestion('compras', 'reposicion') },
      { id: 'pedidos' as const, texto: 'Pedidos', href: hrefGestion('compras', 'reposicion', 'pedidos') },
    ]} activa="sugerido" etiqueta="Vistas de reposición" testid="vistas-reposicion" />
  {/snippet}
</CabeceraGestion>

<ComprasTabs activa="reposicion" />

<div class="flex shrink-0 items-end gap-[1em]">
  <div class="flex flex-col gap-[0.375em]">
    <span class="etiqueta-campo m-0" id="reposicion-dias">Ventas de los últimos</span>
    <div class="flex min-h-[3.25em] items-center gap-[0.5em]">
      <Chips opciones={OPCIONES} elegido={chip} onElegir={elegirChip} etiqueta="Ventas de los últimos" testid="reposicion-dias" />
      {#if chip === 'otro'}
        <input
          class="campo-gestion w-[6em] text-center"
          type="text"
          inputmode="numeric"
          aria-label="Días"
          aria-invalid={errorDias ? 'true' : undefined}
          data-testid="reposicion-otro"
          bind:value={otroTexto}
          oninput={alEscribirOtro}
        />
        {#if errorDias}<span class="text-[0.875em] font-semibold text-error" role="alert" data-testid="reposicion-error-dias">✕ {errorDias}</span>{/if}
      {/if}
    </div>
  </div>
  {#if datos && !errorDias}
    <span class="flex h-[3.25em] items-center text-[0.9375em] whitespace-nowrap text-tinta-2 tabular-nums" data-testid="reposicion-rango">{rangoTexto(datos.desdeFecha, datos.hastaFecha)}</span>
  {/if}
  <span class="flex-1"></span>
  <div class="flex w-[18.75em] shrink-0 flex-col gap-[0.375em]">
    <label class="etiqueta-campo m-0" for="reposicion-proveedor">Proveedor</label>
    <Desplegable id="reposicion-proveedor" bind:valor={proveedorId} testid="reposicion-proveedor" onchange={recargar}>
      <option value="">Todos</option>
      {#each activos as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
    </Desplegable>
  </div>
</div>

{#if falloCarga}
  <AvisoGestion tono="error" texto={falloCarga} testid="reposicion-no-carga">
    {#snippet accion()}
      <button type="button" class="boton-fila" onclick={recargar}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{/if}

{#if aviso}
  <AvisoGestion tono="error" texto={aviso} onCerrar={() => (aviso = null)} testid="reposicion-aviso" />
{/if}

{#if !falloCarga || datos}
  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[{ texto: 'Producto' }, { texto: 'Vendido', alinear: 'derecha' }, { texto: 'Quedan', alinear: 'derecha' }, { texto: 'Pack', alinear: 'derecha' }, { texto: 'Sugerido', alinear: 'derecha' }]}
    etiqueta="Reposición sugerida"
    testid="tabla-reposicion"
    vacia={datos !== null && !cargando && !hayItems}
  >
    {#if datos}
      {#each datos.grupos as g (g.proveedorId)}
        {@const borrador = borradorPorProveedor(borradores, g.proveedorId)}
        {@const vista = insigniasGrupo(g, borrador)}
        {@const est = estimado(g.items)}
        {@const falta = faltaMinimo(g.proveedorId, est)}
        <div class="flex min-h-[3.5em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 bg-suave px-[1.125em]" data-testid="reposicion-grupo" data-proveedor={g.proveedorNombre}>
          <span class="truncate text-[1.125em] font-bold">{g.proveedorNombre}</span>
          <span class="text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums">{g.items.length === 1 ? '1 producto' : `${g.items.length} productos`}</span>
          {#each vista.insignias as t (t)}<Insignia tono="neutra" texto={t} />{/each}
          {#if falta !== null}<Insignia tono="aviso" texto={falta} testid="reposicion-minimo" />{/if}
          <span class="flex-1"></span>
          {#if est.centavos > 0}
            <span class="whitespace-nowrap tabular-nums" title={est.parcial ? 'Falta el costo de algún producto' : undefined} data-testid="reposicion-estimado"
              ><span class="text-[0.875em] text-tinta-2">{est.parcial ? 'Más de' : 'Estimado'}</span> <b>{formatearPantalla(est.centavos)}</b></span
            >
          {/if}
          <button
            type="button"
            class="boton-fila"
            disabled={armando}
            data-testid={borrador !== null ? 'reposicion-editar' : 'reposicion-armar'}
            aria-label="{vista.boton} de {g.proveedorNombre}"
            onclick={() => (borrador !== null ? editar(borrador.id) : void armar(g))}>{vista.boton}</button
          >
        </div>
        {#each ordenar(g.items) as i (i.productoId)}
          {@render fila(i, false)}
        {/each}
      {/each}
      {#if datos.sinProveedor.length > 0}
        <div class="flex min-h-[3.5em] shrink-0 items-center gap-[0.75em] border-b border-superficie-2 bg-suave px-[1.125em]" data-testid="reposicion-grupo" data-proveedor="Sin proveedor">
          <span class="text-[1.125em] font-bold">Sin proveedor</span>
          <span class="text-[0.875em] whitespace-nowrap text-tinta-2 tabular-nums">{datos.sinProveedor.length === 1 ? '1 producto' : `${datos.sinProveedor.length} productos`}</span>
        </div>
        {#each ordenar(datos.sinProveedor) as i (i.productoId)}
          {@render fila(i, true)}
        {/each}
      {/if}
    {/if}
    {#snippet vacio()}
      <EstadoVacio texto={textoVacio(datos?.dias ?? 7)} testid="reposicion-vacia" />
    {/snippet}
  </TablaGestion>
{/if}

{#snippet fila(i: ItemReposicion, sinProveedor: boolean)}
  <FilaGestion columnas={COLUMNAS} testid="reposicion-fila" etiqueta={i.nombre}>
    <span role="cell" class="flex min-w-0 items-center gap-[1em]">
      <span class="min-w-0 flex-1">
        <span class="block truncate">{i.nombre}</span>
        <span class="block truncate text-[0.875em] text-tinta-2">{textoMarca(i)}</span>
      </span>
      {#if sinProveedor}
        <span class="w-[14em] flex-none">
          <Desplegable valor="" alto={44} etiqueta="Proveedor de {i.nombre}" deshabilitado={asignando} testid="reposicion-asignar" onchange={(v) => void asignar(i, v)}>
            <option value="">Elegir proveedor</option>
            {#each activos as p (p.id)}<option value={String(p.id)}>{p.nombre}</option>{/each}
          </Desplegable>
        </span>
      {/if}
    </span>
    <span role="cell" class="celda-gestion text-right tabular-nums">{textoCantidad(i.vendidoMilesimas, i.tipo)}</span>
    <span
      role="cell"
      data-testid="reposicion-quedan"
      class="celda-gestion text-right tabular-nums {bajoElAviso(i) ? 'font-bold text-aviso-texto' : 'text-tinta-2'}"
      >{i.stockMilesimas == null ? '—' : textoCantidad(i.stockMilesimas, i.tipo)}</span
    >
    <span role="cell" class="celda-gestion text-right tabular-nums">{textoPack(i.unidadesPorPack, i.tipo)}</span>
    <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoCantidad(i.cantidadSugeridaMilesimas, i.tipo)}</span>
  </FilaGestion>
{/snippet}
