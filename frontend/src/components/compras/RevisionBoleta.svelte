<script lang="ts">
  // Revisión de la boleta leída (RF-72, RF-41, CU-03, HU-12, CP-17; dibujos Almacén BoletaRevision, BoletaDescartadas
  // y BoletaYaCargada). Tabla con una fila por renglón: las dudosas en ámbar con su motivo, las bloqueadas con la
  // casilla punteada y deshabilitada. «Subió 15%» sale de `variacion_pb` (la pantalla no calcula porcentajes). Todo
  // lo leído por la IA va como texto (RN-24, CP-54): sin interpretar HTML. Plan T-PC5-09, tanda 2.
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
  import { motivoPrincipal, textoDescartadas, textoLeido, textoMotivo, textoRestantes, textoTildadas, textoVariacion } from '../../lib/boletaVista'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { etiquetaIva } from '../../lib/costoImpuestos'
  import type { FichaProveedor } from '../../lib/proveedores'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import SelectorPedido from './SelectorPedido.svelte'
  import Desplegable from '../gestion/Desplegable.svelte'
  import FranjaImpuestos from '../costo/FranjaImpuestos.svelte'
  import PagoDeCompra from './PagoDeCompra.svelte'
  import { hoyAR } from './fecha'
  import type { ImpuestosBoleta } from '../../lib/impuestosBoleta'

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

  // Dibujo BoletaRevision: 24 · 1fr · 1,3fr · 96 · 120 · 96 · 76, separación 12, relleno 5 × 18.
  const COLUMNAS = 'grid-cols-[1.5em_minmax(0,1fr)_minmax(0,1.3fr)_6em_7.5em_6em_4.75em]'
  const BOTON_FILA = 'boton-fila shrink-0 whitespace-nowrap'

  const total = $derived(totalTildadas(estado))
  const sumando = $derived(puedeSumar && estado.impuestos.modo === 'SUMAR')
  const ficha = $derived(proveedores.find((p) => p.id === estado.proveedorId) ?? null)

  function cantidadDe(i: number): string {
    const l = estado.lineas[i]
    const milesimas = l.propuesta?.cantidadMilesimas ?? l.leida.cantidadMilesimas
    if (milesimas === null) return '—'
    const t = formatearCantidadEntera(milesimas)
    return l.producto?.tipo === 'PESABLE' && !t.endsWith('kg') ? `${t} kg` : t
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
</script>

{#if verYaCargada && yaCargada !== null}
  {@const compraId = yaCargada.compraId}
  <AvisoGestion tono="aviso" texto="Esta foto ya se cargó como compra." testid="boleta-ya-cargada" onCerrar={() => (verYaCargada = false)}>
    {#snippet accion()}
      <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="boleta-ver-compra" href={hrefGestion('compras', compraId)}>Ver compra</a>
    {/snippet}
  </AvisoGestion>
{/if}
{#if verDescartadas && descartadas > 0}
  <AvisoGestion tono="aviso" texto={textoDescartadas(descartadas)} testid="boleta-descartadas" onCerrar={() => (verDescartadas = false)} />
{/if}

<div class="grid shrink-0 grid-cols-[1.25fr_1fr_0.75fr_1.4fr] gap-[0.875em]">
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="boleta-revision-proveedor">Proveedor</label>
    <Desplegable
      id="boleta-revision-proveedor"
      valor={estado.proveedorId === null ? '' : String(estado.proveedorId)}
      onchange={(v) => {
        cambiarProveedor(estado, v === '' ? null : Number(v))
        alCambiarProveedor(estado.proveedorId)
      }}
    >
      <option value="">Elegí uno</option>
      {#each proveedores as p (p.id)}
        <option value={String(p.id)}>{p.nombre}</option>
      {/each}
    </Desplegable>
  </div>
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="boleta-revision-numero">Factura (opcional)</label>
    <input
      id="boleta-revision-numero"
      class="campo-gestion"
      type="text"
      autocomplete="off"
      maxlength="40"
      value={estado.numero}
      oninput={(ev) => cambiarNumero(estado, ev.currentTarget.value)}
    />
  </div>
  <div class="flex min-w-0 flex-col">
    <label class="etiqueta-campo" for="boleta-revision-fecha">Fecha</label>
    <input
      id="boleta-revision-fecha"
      class="campo-gestion [&::-webkit-calendar-picker-indicator]:hidden"
      type="date"
      value={estado.fecha}
      oninput={(ev) => cambiarFecha(estado, ev.currentTarget.value)}
      onclick={(ev) => {
        try {
          ev.currentTarget.showPicker()
        } catch {
          // Sin calendario (navegador viejo o sin gesto): se escribe la fecha igual.
        }
      }}
    />
  </div>
  <SelectorPedido id="boleta-revision-pedido" proveedorId={estado.proveedorId} bind:valor={estado.pedidoId} {reposicionApi} recargar={fallaPedido} />
</div>

{#if puedeSumar}
  <FranjaImpuestos impuestos={estado.impuestos} proveedor={ficha?.nombre ?? null} {calculo} alAplicar={alAplicarImpuestos} alReintentar={alReintentarCalculo} bind:bloqueo={bloqueoImpuestos} />
{/if}

<div role="table" aria-label="Renglones de la boleta" data-testid="revision-boleta" class="flex min-h-0 flex-1 flex-col overflow-auto rounded-[0.75em] border border-borde bg-superficie">
  <div role="rowgroup" class="sticky top-0 z-[1]">
    <div role="row" class="grid {COLUMNAS} gap-[0.75em] border-b border-borde bg-suave px-[1.125em] py-[0.75em] leading-[normal]">
      {#each [{ t: '' }, { t: 'En la boleta' }, { t: 'Producto' }, { t: 'Cantidad', d: true }, { t: 'Costo unitario', d: true }, { t: 'Subtotal', d: true }, { t: '' }] as c, k (k)}
        <span role="columnheader" class="celda-gestion overflow-visible whitespace-nowrap text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase {c.d ? 'text-right' : ''}">{c.t}</span>
      {/each}
    </div>
  </div>
  <div role="rowgroup" class="flex flex-1 flex-col">
    {#each estado.lineas as l, i (l.leida.indice)}
      {@const fila = estadoFila(estado, i)}
      {@const motivo = motivoDe(i)}
      {@const chip = chipDe(i)}
      {@const sinProducto = l.producto === null}
      <div
        role="row"
        data-testid="boleta-linea"
        data-estado={fila}
        data-tildada={l.tildada ? 'si' : 'no'}
        class="grid {COLUMNAS} min-h-[3.5em] items-center gap-[0.75em] border-b px-[1.125em] py-[0.3125em] leading-[normal] {fila === 'buena' ? 'border-superficie-2' : 'border-aviso-halo bg-aviso-fondo'}"
      >
        <span role="cell">
          <label class="flex size-[2.75em] cursor-pointer items-center justify-center">
            <input
              type="checkbox"
              class="m-0 size-[1.5em] accent-tinta {fila === 'bloqueada' ? 'appearance-none rounded-[0.25em] border border-dashed border-punto-vacio bg-superficie-2' : 'disabled:appearance-none disabled:rounded-[0.25em] disabled:border disabled:border-tinta disabled:bg-white'}"
              aria-label={fila === 'bloqueada' ? 'No se puede incluir' : 'Incluir'}
              aria-describedby={fila === 'bloqueada' && motivo !== null ? `boleta-motivo-${i}` : undefined}
              data-testid="boleta-tildar"
              checked={l.tildada}
              disabled={!puedeTildar(estado, i)}
              onchange={(ev) => tildar(estado, i, ev.currentTarget.checked)}
            />
          </label>
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-left tabular-nums" data-testid="boleta-leido">
          <span class="line-clamp-2 break-words" data-testid="boleta-leido-descripcion">{l.leida.descripcion}</span>
          {#if l.leida.codigo !== null && l.leida.codigo !== ''}
            <span class="truncate text-[0.875em] text-tinta-2">{l.leida.codigo}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 {sinProducto ? 'items-center gap-[0.625em]' : 'flex-col gap-[0.1875em]'}">
          {#if l.producto !== null}
            <span class="truncate font-semibold" data-testid="boleta-producto">{l.producto.nombre}</span>
          {:else}
            <button type="button" class={BOTON_FILA} data-testid="boleta-elegir-producto" onclick={() => alElegir(i)}>Elegir producto</button>
          {/if}
          {#if l.estadoRev === 'fallo'}
            <span class="flex items-center gap-[0.5em] text-[0.875em] font-bold text-aviso-texto">
              <span data-testid="boleta-revision-fallo">No se pudo comparar el costo. Reintentá.</span>
              <button type="button" class={BOTON_FILA} data-testid="boleta-revision-reintentar" onclick={() => alReintentar(i)}>Reintentar</button>
            </span>
          {:else}
            {#if chip !== null}
              <span class="flex min-w-0 items-center gap-[0.5em] text-[0.875em] font-bold text-aviso-texto">
                {#if chip.variacion !== null}
                  <span class="inline-flex flex-none rounded-[0.5em] border border-aviso-borde bg-superficie px-[0.5625em] py-[0.1875em] whitespace-nowrap tabular-nums" data-testid="boleta-variacion">{chip.variacion}</span>
                {/if}
                <span class="truncate font-normal" data-testid="boleta-antes">{chip.antes}</span>
              </span>
            {/if}
            {#if motivo !== null}
              <span id="boleta-motivo-{i}" class="text-[0.875em] font-bold whitespace-nowrap text-aviso-texto" data-testid="boleta-motivo">! {motivo}</span>
            {/if}
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-right tabular-nums">
          <span class="truncate" data-testid="boleta-cantidad">{cantidadDe(i)}</span>
          {#if entre(textoLeido(l.leida.cantidadTexto, l.leida.packTexto)) !== null}
            <span class="truncate text-[0.875em] text-tinta-2" data-testid="boleta-cantidad-texto">{entre(textoLeido(l.leida.cantidadTexto, l.leida.packTexto))}</span>
          {/if}
        </span>
        <span role="cell" class="flex min-w-0 flex-col text-right tabular-nums">
          <span class="truncate" data-testid="boleta-costo">{l.propuesta === null ? '—' : formatearPantalla(l.propuesta.costoUnitarioCentavos)}</span>
          {#if sumando && l.precioProveedorCentavos !== null}
            <span class="truncate text-[0.875em] text-tinta-2" data-testid="boleta-costo-iva">{formatearPantalla(l.precioProveedorCentavos)}{l.propuesta?.modo === 'PACK' ? ' el pack' : ''} · {textoIvaLinea(i)}</span>
          {:else if entre(l.leida.precioTexto) !== null}
            <span class="truncate text-[0.875em] text-tinta-2" data-testid="boleta-costo-texto">{entre(l.leida.precioTexto)}</span>
          {/if}
        </span>
        <span role="cell" class="text-right font-bold tabular-nums" data-testid="boleta-subtotal">{subtotalDe(i)}</span>
        <span role="cell" class="flex justify-end">
          <button type="button" class={BOTON_FILA} data-testid="boleta-editar" onclick={() => alEditar(i)}>Editar</button>
        </span>
      </div>
    {/each}
  </div>
</div>

<div class="flex shrink-0 flex-wrap items-center justify-between gap-x-[1em] gap-y-[0.5em] rounded-[0.75em] border border-borde bg-superficie px-[1.125em] py-[0.625em] leading-[normal]">
  <PagoDeCompra bind:pago={estado.pago} hoy={hoyAR()} idBase="boleta" />
  <span class="flex items-baseline gap-[1em] tabular-nums">
    <span data-testid="boleta-tildadas">{textoTildadas(contarTildadas(estado), estado.lineas.length)}</span>
    <span class="text-[0.875em] text-tinta-2" data-testid="boleta-restantes">{venceEn !== null && textoVenceEn(venceEn) !== '' ? `${textoVenceEn(venceEn)}.` : textoRestantes(lecturasRestantes)}</span>
  </span>
  <span class="flex items-baseline gap-[0.75em]">
    <span class="text-[1.0625em] text-tinta-2">Total</span>
    <span class="text-[1.875em] font-extrabold tabular-nums" data-testid="boleta-total">{formatearPantalla(total)}</span>
  </span>
</div>
