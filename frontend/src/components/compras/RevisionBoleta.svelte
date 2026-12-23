<script lang="ts">
  // Revisión de la boleta leída (RF-72, RF-41, CU-03, HU-12, CP-17; lámina Q-Boleta-revisar). Un renglón por línea
  // leída: lo que dice la boleta, el producto, cantidad, costo por unidad y cómo se leyó (ícono + palabra). Las dudosas
  // no arrancan marcadas y las bloqueadas no se pueden marcar. El renglón elegido se edita con Enter o con «Editar».
  // Costos, variación, margen y precio sugerido salen del backend. Todo lo leído por la IA va como texto (RN-24, CP-54).
  import type { Snippet } from 'svelte'
  import {
    bloqueada,
    cambiarFecha,
    cambiarNumero,
    cambiarProveedor,
    contarTildadas,
    estadoFila,
    motivosVigentes,
    puedeTildar,
    tildar,
    totalTildadas,
    type EstadoBoleta,
  } from '../../lib/boleta'
  import { textoVenceEn } from '../../lib/asistente'
  import { motivoPrincipal, textoDescartadas, textoMotivo, textoRestantes, textoTildadas, textoVariacion } from '../../lib/boletaVista'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { etiquetaIva } from '../../lib/costoImpuestos'
  import type { FichaProveedor } from '../../lib/proveedores'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import type { ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import FranjaImpuestos from '../costo/FranjaImpuestos.svelte'
  import SelectorPedido from './SelectorPedido.svelte'
  import PagoDeCompra from './PagoDeCompra.svelte'
  import { hoyAR } from './fecha'

  interface Props {
    estado: EstadoBoleta
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    fallaPedido?: number
    proveedores: FichaProveedor[]
    descartadas: number
    yaCargada: { compraId: number } | null
    lecturasRestantes: number
    /** RF-83: si la lectura la dejó el asistente, cuándo vence; reemplaza a «Quedan N lecturas hoy». */
    venceEn?: string | null
    /** «Descartar» y «Guardar compra», en la cabecera del panel. */
    acciones?: Snippet
    /** Lo que salió mal al guardar. */
    avisos?: Snippet
    alElegir: (i: number) => void
    alEditar: (i: number) => void
    alReintentar: (i: number) => void
    /** Solo el Dueño ve y cambia los impuestos de la boleta (RN-21, RF-92). */
    puedeSumar?: boolean
    calculo?: { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
    alAplicarImpuestos?: (i: ImpuestosBoleta) => void
    /** Lo que la franja de impuestos todavía no aplicó o no entiende: el que guarda lo mira antes. */
    bloqueoImpuestos?: string | null
    alReintentarCalculo?: () => void
    /** Cambió el proveedor: la pantalla precarga cómo pasa los precios (RF-92). */
    alCambiarProveedor?: (id: number | null) => void
  }
  let {
    estado,
    reposicionApi,
    fallaPedido = 0,
    proveedores,
    descartadas,
    yaCargada,
    lecturasRestantes,
    venceEn = null,
    acciones,
    avisos,
    alElegir,
    alEditar,
    alReintentar,
    puedeSumar = false,
    calculo = { fase: 'inactivo', mensaje: null },
    alAplicarImpuestos = () => {},
    bloqueoImpuestos = $bindable(null),
    alReintentarCalculo = () => {},
    alCambiarProveedor = () => {},
  }: Props = $props()

  let verDescartadas = $state(true)
  let verYaCargada = $state(true)

  // Lámina (px/16 en rem): casilla · «Dice la boleta» · Producto · Cantidad · Costo unidad · estado · Editar.
  const COLUMNAS = 'grid-cols-[1.25rem_minmax(0,1.7fr)_minmax(0,2fr)_minmax(0,1.15fr)_minmax(0,0.95fr)_minmax(0,2fr)_3.75rem] max-[1279px]:gap-1.5 max-[1279px]:grid-cols-[1.25rem_minmax(0,1.6fr)_minmax(0,1.6fr)_4.5rem_5.25rem_minmax(0,1.6fr)_3.25rem]'

  const total = $derived(totalTildadas(estado))
  const sumando = $derived(puedeSumar && estado.impuestos.modo === 'SUMAR')
  const ficha = $derived(proveedores.find((p) => p.id === estado.proveedorId) ?? null)
  const paraRevisar = $derived(estado.lineas.filter((_, i) => estadoFila(estado, i) !== 'buena').length)

  // El elegido arranca en el primer renglón que pide revisión.
  let tocada = $state<number | null>(null)
  const elegida = $derived(tocada ?? Math.max(0, estado.lineas.findIndex((_, i) => estadoFila(estado, i) !== 'buena')))

  function cantidadDe(i: number): string {
    const l = estado.lineas[i]
    const milesimas = l.propuesta?.cantidadMilesimas ?? l.leida.cantidadMilesimas
    if (milesimas === null) return '—'
    const t = formatearCantidadEntera(milesimas)
    if (l.producto?.tipo === 'PESABLE') return t.endsWith('kg') ? t : `${t} kg`
    const packs = l.propuesta?.modo === 'PACK' ? l.propuesta.packs : 0
    return packs > 0 ? `${packs} ${packs === 1 ? 'pack' : 'packs'} · ${t} u.` : `${t} u.`
  }

  function subtotalDe(i: number): string {
    const l = estado.lineas[i]
    if (l.propuesta === null || bloqueada(estado, i)) return '—'
    return formatearPantalla(importeLinea(l.propuesta.costoUnitarioCentavos, l.propuesta.cantidadMilesimas))
  }

  /** «IVA 21 %» o «Sin IVA» para el IVA con que se calcula la línea. */
  function textoIvaLinea(i: number): string {
    const pb = estado.lineas[i].ivaPropioPb ?? estado.impuestos.ivaPb
    return pb === 0 ? 'Sin IVA' : `IVA ${etiquetaIva(pb)}`
  }

  function entre(t: string | null): string | null {
    return t === null || t === '' ? null : `«${t}»`
  }

  /** El motivo que se ve en la fila: el error de `armarLinea` si lo hay, si no el principal de los vigentes. */
  function motivoDe(i: number): string | null {
    const l = estado.lineas[i]
    if (l.errorPropuesta !== null) return l.errorPropuesta
    const m = motivoPrincipal(motivosVigentes(estado, i))
    return m === null ? null : textoMotivo(m)
  }

  function chipDe(i: number): { variacion: string | null; antes: string } | null {
    const l = estado.lineas[i]
    const v = motivosVigentes(estado, i)
    if (l.revision === null || !(v.includes('variacion_grande') || v.includes('factor_sospechoso'))) return null
    return { variacion: textoVariacion(l.revision.variacionPb), antes: `Antes ${formatearPantalla(l.revision.costoAnteriorCentavos)}` }
  }

  /** Cómo se leyó la línea: ícono y palabra. */
  function lecturaDe(i: number): { tono: TonoEstado; texto: string } {
    const fila = estadoFila(estado, i)
    if (fila === 'buena') return { tono: 'listo', texto: 'Seguro' }
    if (estado.lineas[i].producto === null) return { tono: 'error', texto: 'No lo encontramos' }
    return fila === 'bloqueada' ? { tono: 'error', texto: 'No se puede incluir' } : { tono: 'atencion', texto: 'Dudoso' }
  }

  function alTecladoFila(ev: KeyboardEvent & { currentTarget: HTMLDivElement }, i: number): void {
    if (ev.target !== ev.currentTarget) return
    if (ev.key === 'Enter') {
      ev.preventDefault()
      alEditar(i)
    } else if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      const otra = ev.key === 'ArrowDown' ? ev.currentTarget.nextElementSibling : ev.currentTarget.previousElementSibling
      if (!(otra instanceof HTMLElement)) return
      ev.preventDefault()
      otra.focus()
    }
  }
</script>

<Panel titulo="Revisá lo que se leyó" {acciones} class="flex-1" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
  {@render avisos?.()}
  {#if verYaCargada && yaCargada !== null}
    <div data-testid="boleta-ya-cargada" data-tono="aviso" class="shrink-0">
      <Aviso
        tipo="atencion"
        titulo="Esta foto ya se cargó como compra."
        onCerrar={() => (verYaCargada = false)}
        accion={{ texto: 'Ver compra', href: hrefGestion('compras', yaCargada.compraId), testid: 'boleta-ver-compra' }}
      />
    </div>
  {/if}
  {#if verDescartadas && descartadas > 0}
    <div data-testid="boleta-descartadas" data-tono="aviso" class="shrink-0">
      <Aviso tipo="atencion" titulo={textoDescartadas(descartadas)} onCerrar={() => (verDescartadas = false)} />
    </div>
  {/if}
  <div class="shrink-0">
    {#if paraRevisar > 0}
      <Aviso tipo="atencion" titulo="Revisá {paraRevisar} {paraRevisar === 1 ? 'renglón' : 'renglones'} antes de guardar." texto="Los demás se leyeron bien." testid="boleta-revisar-n" />
    {:else}
      <Aviso tipo="listo" titulo="Todo se leyó bien." testid="boleta-revisar-n" />
    {/if}
  </div>

  <div class="grid shrink-0 grid-cols-[1.5fr_1fr_1fr_1.4fr] items-start gap-2 max-[1279px]:grid-cols-2">
    <ListaElegir
      id="boleta-revision-proveedor"
      rotulo="Proveedor"
      value={estado.proveedorId === null ? '' : String(estado.proveedorId)}
      opciones={[{ id: '', nombre: 'Elegí uno' }, ...proveedores.map((p) => ({ id: String(p.id), nombre: p.nombre }))]}
      onchange={(v) => {
        cambiarProveedor(estado, v === '' ? null : Number(v))
        alCambiarProveedor(estado.proveedorId)
      }}
    />
    <Campo id="boleta-revision-numero" rotulo="N.º de factura" maxlength={40} value={estado.numero} oninput={(ev) => cambiarNumero(estado, ev.currentTarget.value)} />
    <Campo id="boleta-revision-fecha" rotulo="Fecha" type="date" value={estado.fecha} oninput={(ev) => cambiarFecha(estado, ev.currentTarget.value)} />
    <SelectorPedido id="boleta-revision-pedido" proveedorId={estado.proveedorId} bind:valor={estado.pedidoId} {reposicionApi} recargar={fallaPedido} />
  </div>

  {#if puedeSumar}
    <FranjaImpuestos impuestos={estado.impuestos} proveedor={ficha?.nombre ?? null} {calculo} alAplicar={alAplicarImpuestos} alReintentar={alReintentarCalculo} bind:bloqueo={bloqueoImpuestos} />
  {/if}

  <div role="grid" aria-label="Renglones de la boleta" data-testid="revision-boleta" class="max-h-[65vh] shrink-0 overflow-auto rounded-control border border-linea text-control">
    <div role="row" class="sticky top-0 z-1 grid h-6.5 min-w-[36rem] items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white {COLUMNAS}">
      <span role="columnheader"><span class="sr-only">Incluir</span></span>
      <span role="columnheader" class="truncate">Dice la boleta</span>
      <span role="columnheader" class="truncate">Producto</span>
      <span role="columnheader" class="truncate">Cantidad</span>
      <span role="columnheader" class="text-right leading-tight">Costo unidad</span>
      <span role="columnheader"><span class="sr-only">Lectura</span></span>
      <span role="columnheader"><span class="sr-only">Editar</span></span>
    </div>
    {#each estado.lineas as l, i (l.leida.indice)}
      {@const fila = estadoFila(estado, i)}
      {@const motivo = motivoDe(i)}
      {@const chip = chipDe(i)}
      {@const lectura = lecturaDe(i)}
      {@const si = i === elegida}
      <div
        role="row"
        tabindex={si ? 0 : -1}
        aria-selected={si}
        data-testid="boleta-linea"
        data-estado={fila}
        data-tildada={l.tildada ? 'si' : 'no'}
        onfocusin={() => (tocada = i)}
        onclick={() => (tocada = i)}
        onkeydown={(ev) => alTecladoFila(ev, i)}
        class="grid min-h-10.5 min-w-[36rem] items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS} {si ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : ''}"
      >
        <span role="gridcell">
          <label class="-m-2.75 flex size-10 cursor-pointer items-center justify-center">
            <input
              type="checkbox"
              class="m-0 size-4.5 cursor-pointer accent-azul disabled:cursor-default"
              aria-label={fila === 'bloqueada' ? 'No se puede incluir' : `Incluir ${l.leida.descripcion}`}
              aria-describedby={fila === 'bloqueada' && motivo !== null ? `boleta-motivo-${i}` : undefined}
              data-testid="boleta-tildar"
              checked={l.tildada}
              disabled={!puedeTildar(estado, i)}
              onchange={(ev) => tildar(estado, i, ev.currentTarget.checked)}
            />
          </label>
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col" data-testid="boleta-leido">
          <span class="break-words" data-testid="boleta-leido-descripcion" title={l.leida.descripcion}>{l.leida.descripcion}</span>
          {#if (l.leida.codigo ?? '') !== '' || entre(l.leida.cantidadTexto) !== null || entre(l.leida.precioTexto) !== null}
            <span class="truncate text-minimo font-normal text-tinta-suave">
              {#if (l.leida.codigo ?? '') !== ''}<span>{l.leida.codigo}</span>{/if}
              {#if entre(l.leida.cantidadTexto) !== null || entre(l.leida.packTexto) !== null}
                <span data-testid="boleta-cantidad-texto">{entre([l.leida.cantidadTexto, l.leida.packTexto].filter((t) => t !== null && t !== '').join(' · '))}</span>
              {/if}
              {#if entre(l.leida.precioTexto) !== null}<span data-testid="boleta-costo-texto">{entre(l.leida.precioTexto)}</span>{/if}
            </span>
          {/if}
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start gap-0.5">
          {#if l.producto === null}
            <Boton tamano="renglon" data-testid="boleta-elegir-producto" onclick={() => alElegir(i)}>Elegir el producto</Boton>
          {:else if si && fila !== 'buena'}
            <Boton tamano="renglon" class="max-w-full" data-testid="boleta-cambiar-producto" title="Cambiar el producto" onclick={() => alElegir(i)}>
              <span class="truncate" data-testid="boleta-producto">{l.producto.nombre}</span><Icono nombre="abajo" tamano={14} />
            </Boton>
          {:else}
            <span class="max-w-full break-words" data-testid="boleta-producto">{l.producto.nombre}</span>
          {/if}
          {#if l.estadoRev === 'fallo'}
            <span class="flex flex-wrap items-center gap-1.5 text-minimo text-atencion">
              <span data-testid="boleta-revision-fallo">No se pudo comparar el costo. Reintentá.</span>
              <Boton tamano="renglon" data-testid="boleta-revision-reintentar" onclick={() => alReintentar(i)}>Reintentar</Boton>
            </span>
          {:else}
            {#if chip !== null}
              <span class="flex max-w-full flex-wrap items-center gap-x-1.5 text-minimo font-semibold text-atencion">
                {#if chip.variacion !== null}<span data-testid="boleta-variacion">{chip.variacion}</span>{/if}
                <span class="font-normal text-tinta-suave" data-testid="boleta-antes">{chip.antes}</span>
              </span>
            {/if}
            {#if l.revision?.margenBajo}
              <span class="text-minimo font-semibold text-atencion" data-testid="boleta-margen">
                Margen bajo{l.revision.precioSugeridoCentavos === null ? '' : ` · sugerido ${formatearPantalla(l.revision.precioSugeridoCentavos)}`}
              </span>
            {/if}
          {/if}
        </span>
        <span role="gridcell" data-testid="boleta-cantidad">{cantidadDe(i)}</span>
        <span role="gridcell" class="flex min-w-0 flex-col text-right">
          <span class="whitespace-nowrap" data-testid="boleta-costo">{l.propuesta === null ? '—' : formatearPantalla(l.propuesta.costoUnitarioCentavos)}</span>
          {#if sumando && l.precioProveedorCentavos !== null}
            <span class="text-minimo font-normal text-tinta-suave" data-testid="boleta-costo-iva">{formatearPantalla(l.precioProveedorCentavos)}{l.propuesta?.modo === 'PACK' ? ' el pack' : ''} · {textoIvaLinea(i)}</span>
          {/if}
          <span class="text-minimo font-normal text-tinta-suave">Total <span data-testid="boleta-subtotal">{subtotalDe(i)}</span></span>
        </span>
        <span role="gridcell" class="flex min-w-0 flex-col items-start">
          <Estado tono={lectura.tono} texto={lectura.texto} />
          {#if motivo !== null}<span id="boleta-motivo-{i}" class="text-minimo font-normal text-tinta-suave" data-testid="boleta-motivo">{motivo}</span>{/if}
        </span>
        <span role="gridcell" class="flex justify-end">
          <Boton variante="fantasma" tamano="renglon" data-testid="boleta-editar" onclick={() => alEditar(i)}>Editar</Boton>
        </span>
      </div>
    {/each}
  </div>

  <div class="w-137.5 max-w-full shrink-0 rounded-control border border-linea text-control">
    <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-3">
      <span>Suma de los renglones marcados</span>
      <b data-testid="boleta-total">{formatearPantalla(total)}</b>
    </div>
    <div class="flex min-h-7.5 flex-wrap items-center justify-between gap-x-3 px-3">
      <span data-testid="boleta-tildadas">{textoTildadas(contarTildadas(estado), estado.lineas.length)}</span>
      <span class="text-detalle text-tinta-suave" data-testid="boleta-restantes">{venceEn !== null && textoVenceEn(venceEn) !== '' ? `${textoVenceEn(venceEn)}.` : textoRestantes(lecturasRestantes)}</span>
    </div>
  </div>

  <div class="shrink-0"><PagoDeCompra bind:pago={estado.pago} hoy={hoyAR()} idBase="boleta" /></div>
</Panel>
