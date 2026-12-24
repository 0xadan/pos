<script lang="ts">
  // La compra que sale de una boleta leída («Pasar a la compra»; lámina Q-Cargar-compra, RF-72, CU-03): los renglones
  // con su casilla a la izquierda y, a la derecha, impuestos, total, pago y «Guardar la compra». El estado es el de la
  // revisión (`EstadoBoleta`) y se guarda con `/confirmar`. Las dudosas arrancan sin tildar (CP-17).
  import type { Snippet } from 'svelte'
  import {
    cambiarFecha,
    cambiarNumero,
    cambiarProveedor,
    contarTildadas,
    descuentoBoleta,
    desgloseBoleta,
    motivosVigentes,
    puedeTildar,
    tildar,
    totalTildadas,
    type EstadoBoleta,
  } from '../../lib/boleta'
  import { textoVenceEn } from '../../lib/asistente'
  import { textoRestantes, textoTildadas, textoVariacion } from '../../lib/boletaVista'
  import { etiquetaIva } from '../../lib/costoImpuestos'
  import { formatearCantidadEntera, formatearPantalla, importeLinea } from '../../lib/dinero'
  import type { ImpuestosBoleta } from '../../lib/impuestosBoleta'
  import type { FichaProveedor } from '../../lib/proveedores'
  import type { ClienteReposicion } from '../../lib/reposicionApi'
  import { hrefGestion } from '../../lib/gestion'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Estado from '../base/Estado.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import FranjaImpuestos from '../costo/FranjaImpuestos.svelte'
  import { hoyAR } from './fecha'
  import PagoDeCompra from './PagoDeCompra.svelte'
  import SelectorPedido from './SelectorPedido.svelte'

  interface Props {
    estado: EstadoBoleta
    reposicionApi: Pick<ClienteReposicion, 'pedidos'>
    fallaPedido?: number
    proveedores: FichaProveedor[]
    lecturasRestantes: number
    yaCargada?: { compraId: number } | null
    /** RF-83: si la lectura la dejó el asistente, cuándo vence; reemplaza a «Quedan N lecturas hoy». */
    venceEn?: string | null
    /** Lo que salió mal al guardar. */
    avisos?: Snippet
    /** Solo el Dueño ve y cambia los impuestos de la boleta (RN-21, RF-92). */
    puedeSumar?: boolean
    calculo?: { fase: 'inactivo' | 'calculando' | 'error'; mensaje: string | null }
    bloqueoImpuestos?: string | null
    guardando?: boolean
    guardarBloqueado?: boolean
    alAplicarImpuestos?: (i: ImpuestosBoleta) => void
    alReintentarCalculo?: () => void
    alCambiarProveedor?: (id: number | null) => void
    alReintentar: (i: number) => void
    /** Tocar el nombre del producto abre «Editar línea». */
    alEditar: (i: number) => void
    alVolver: () => void
    alGuardar: () => void
  }
  let {
    estado,
    reposicionApi,
    fallaPedido = 0,
    proveedores,
    lecturasRestantes,
    yaCargada = null,
    venceEn = null,
    avisos,
    puedeSumar = false,
    calculo = { fase: 'inactivo', mensaje: null },
    bloqueoImpuestos = $bindable(null),
    guardando = false,
    guardarBloqueado = false,
    alAplicarImpuestos = () => {},
    alReintentarCalculo = () => {},
    alCambiarProveedor = () => {},
    alReintentar,
    alEditar,
    alVolver,
    alGuardar,
  }: Props = $props()

  let verYaCargada = $state(true)
  const sumando = $derived(puedeSumar && estado.impuestos.modo === 'SUMAR')
  const ficha = $derived(proveedores.find((p) => p.id === estado.proveedorId) ?? null)
  /** Todos los renglones leídos (los que no se pueden incluir, con la casilla apagada); las bonificaciones van al total. */
  const filas = $derived(estado.lineas.flatMap((l, i) => (l.leida.descuentoCentavos === undefined ? [i] : [])))
  const descuento = $derived(descuentoBoleta(estado))
  const partes = $derived(desgloseBoleta(estado))
  const total = $derived(totalTildadas(estado))
  const rotuloIva = $derived.by(() => {
    const ivas = new Set(estado.lineas.filter((l) => l.tildada).map((l) => l.ivaPropioPb ?? estado.impuestos.ivaPb))
    const pb = ivas.size === 1 ? [...ivas][0] : 0
    return pb === 0 ? 'IVA' : `IVA ${etiquetaIva(pb)}`
  })

  let ancho = $state(1920)
  const angosto = $derived(ancho < 1536)
  const columnas = $derived<readonly ColumnaTabla[]>([
    { id: 'marca', titulo: 'Incluir', ancho: 32, tituloOculto: true },
    { id: 'producto', titulo: 'Producto' },
    ...(angosto ? [] : [{ id: 'viene', titulo: 'Viene en', ancho: 84 }]),
    { id: 'cantidad', titulo: 'Cantidad', ancho: angosto ? 84 : 64, derecha: true },
    ...(angosto ? [] : [{ id: 'son', titulo: 'Son', ancho: 50, derecha: true }]),
    { id: 'costo', titulo: 'Costo por unidad', ancho: angosto ? 100 : 112, derecha: true },
    { id: 'alerta', titulo: 'Aviso de costo', ancho: angosto ? 134 : 140, tituloOculto: true },
    { id: 'importe', titulo: 'Importe', ancho: 92, derecha: true },
  ])

  const unidades = (i: number): string => {
    const l = estado.lineas[i]
    const t = formatearCantidadEntera(l.propuesta?.cantidadMilesimas ?? 0)
    if (l.producto?.tipo === 'PESABLE') return t.endsWith('kg') ? t : `${t} kg`
    return `${t} u.`
  }

  /** «IVA 21 %» o «Sin IVA» para el IVA con que se calcula la línea. */
  function textoIvaLinea(i: number): string {
    const pb = estado.lineas[i].ivaPropioPb ?? estado.impuestos.ivaPb
    return pb === 0 ? 'Sin IVA' : `IVA ${etiquetaIva(pb)}`
  }
</script>

<svelte:window bind:innerWidth={ancho} />

<div class="flex min-h-0 min-w-0 flex-1 gap-3 text-texto max-[1279px]:w-full max-[1279px]:flex-none max-[1279px]:flex-col" data-testid="compra-de-boleta">
  <Panel titulo="Cargar una compra" class="flex-1 max-[1279px]:flex-none" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#snippet acciones()}
      <Boton tamano="chico" class="h-8!" data-testid="boleta-volver-revision" disabled={guardando} onclick={alVolver}>Volver a la revisión</Boton>
    {/snippet}

    {@render avisos?.()}
    {#if verYaCargada && yaCargada !== null}
      <div data-testid="boleta-ya-cargada" data-tono="aviso" class="shrink-0">
        <Aviso tipo="atencion" titulo="Esta foto ya se cargó como compra." onCerrar={() => (verYaCargada = false)} accion={{ texto: 'Ver compra', href: hrefGestion('compras', yaCargada.compraId), testid: 'boleta-ver-compra' }} />
      </div>
    {/if}

    <div class="grid shrink-0 grid-cols-[1.6fr_1fr_1fr_1.2fr] items-start gap-2 max-[1535px]:grid-cols-2">
      <ListaElegir
        id="boleta-compra-proveedor"
        rotulo="Proveedor"
        value={estado.proveedorId === null ? '' : String(estado.proveedorId)}
        opciones={[{ id: '', nombre: 'Elegí uno' }, ...proveedores.map((p) => ({ id: String(p.id), nombre: p.nombre }))]}
        onchange={(v) => {
          cambiarProveedor(estado, v === '' ? null : Number(v))
          alCambiarProveedor(estado.proveedorId)
        }}
      />
      <Campo id="boleta-compra-numero" rotulo="N.º de factura" maxlength={40} value={estado.numero} oninput={(ev) => cambiarNumero(estado, ev.currentTarget.value)} />
      <Campo id="boleta-compra-fecha" rotulo="Fecha" type="date" class="[&_input::-webkit-calendar-picker-indicator]:hidden" value={estado.fecha} oninput={(ev) => cambiarFecha(estado, ev.currentTarget.value)} />
      <SelectorPedido id="boleta-revision-pedido" proveedorId={estado.proveedorId} bind:valor={estado.pedidoId} {reposicionApi} recargar={fallaPedido} />
    </div>

    <h3 class="m-0 shrink-0 border-b border-linea pb-1 text-detalle font-bold text-azul">Productos</h3>
    <Tabla class="shrink-0 [&_table]:min-w-150 [&_tbody_tr]:h-10" {columnas} {filas} clave={(i) => estado.lineas[i].leida.indice} etiqueta="Productos de la compra" testidFila={() => 'boleta-linea'}>
      {#snippet celda(i, col)}
        {@const l = estado.lineas[i]}
        {#if col.id === 'marca'}
          <Casilla etiqueta="Incluir {l.leida.descripcion}" data-testid="boleta-tildar" checked={l.tildada} disabled={!puedeTildar(estado, i)} onchange={(m) => tildar(estado, i, m)} />
        {:else if col.id === 'producto'}
          <button type="button" class="block max-w-full cursor-pointer truncate border-0 bg-transparent p-0 text-left font-[inherit] hover:underline" data-testid="boleta-editar" aria-label="Editar {l.leida.descripcion}" title={l.leida.descripcion} onclick={() => alEditar(i)}>
            <span data-testid="boleta-producto">{l.producto?.nombre ?? l.leida.descripcion}</span>
          </button>
          {#if l.producto === null}<span class="block text-minimo font-normal text-tinta-suave">Sin producto</span>{/if}
          {#if l.estadoRev === 'fallo'}
            <span class="flex flex-wrap items-center gap-1.5 text-minimo font-normal text-atencion">
              <span data-testid="boleta-revision-fallo">No se pudo comparar el costo. Reintentá.</span>
              <Boton tamano="renglon" data-testid="boleta-revision-reintentar" onclick={() => alReintentar(i)}>Reintentar</Boton>
            </span>
          {/if}
        {:else if col.id === 'viene'}
          {l.propuesta?.modo === 'PACK' ? `Pack de ${l.propuesta.unidadesPorPack}` : l.producto?.tipo === 'PESABLE' ? 'Por kg' : 'Unidad'}
        {:else if col.id === 'cantidad'}
          <b>{l.propuesta === null ? '—' : l.propuesta.modo === 'PACK' ? (angosto ? `${l.propuesta.packs} × ${l.propuesta.unidadesPorPack}` : l.propuesta.packs) : unidades(i)}</b>
        {:else if col.id === 'son'}
          {l.propuesta === null ? '—' : unidades(i)}
        {:else if col.id === 'costo'}
          <span class="block whitespace-nowrap" data-testid="boleta-costo">{l.propuesta === null ? '—' : formatearPantalla(l.propuesta.costoUnitarioCentavos)}</span>
          {#if sumando && l.precioProveedorCentavos !== null}
            <span class="block text-minimo font-normal text-tinta-suave" data-testid="boleta-costo-iva">{formatearPantalla(l.precioProveedorCentavos)}{l.propuesta?.modo === 'PACK' ? ' el pack' : ''} · {textoIvaLinea(i)}</span>
          {/if}
        {:else if col.id === 'alerta'}
          {@const vigentes = motivosVigentes(estado, i)}
          {@const variacion = l.revision !== null && (vigentes.includes('variacion_grande') || vigentes.includes('factor_sospechoso')) ? textoVariacion(l.revision.variacionPb) : null}
          <span class="flex min-w-0 flex-col">
            {#if variacion !== null && l.revision !== null}
              <span title="Antes {formatearPantalla(l.revision.costoAnteriorCentavos)}"><Estado tono="atencion" texto={variacion} testid="boleta-variacion" /></span>
              <span class="sr-only" data-testid="boleta-antes">Antes {formatearPantalla(l.revision.costoAnteriorCentavos)}</span>
            {/if}
            {#if l.revision?.margenBajo}<Estado tono="error" texto="Margen bajo" testid="boleta-margen" />{/if}
          </span>
        {:else}
          <b data-testid="boleta-subtotal">{l.propuesta === null ? '—' : formatearPantalla(importeLinea(l.propuesta.costoUnitarioCentavos, l.propuesta.cantidadMilesimas))}</b>
        {/if}
      {/snippet}
    </Tabla>
    <p class="m-0 text-detalle text-tinta-suave" data-testid="boleta-tildadas">{textoTildadas(contarTildadas(estado), filas.length)}</p>
    <p class="m-0 text-detalle text-tinta-suave" data-testid="boleta-restantes">{venceEn !== null && textoVenceEn(venceEn) !== '' ? `${textoVenceEn(venceEn)}.` : textoRestantes(lecturasRestantes)}</p>
  </Panel>

  <Panel titulo="Totales y pago" class="w-95 shrink-0 max-[1365px]:w-75 max-[1279px]:w-full" claseCuerpo="flex flex-col gap-2.5 overflow-y-auto p-3">
    {#if puedeSumar}
      <FranjaImpuestos impuestos={estado.impuestos} proveedor={ficha?.nombre ?? null} {calculo} alAplicar={alAplicarImpuestos} alReintentar={alReintentarCalculo} bind:bloqueo={bloqueoImpuestos} />
    {/if}
    <dl class="m-0 shrink-0 rounded-control border border-linea text-control">
      {#if partes !== null}
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Subtotal</dt><dd class="m-0 font-bold">{formatearPantalla(partes.subtotalCentavos)}</dd></div>
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>{rotuloIva}{descuento > 0 ? ' (antes del descuento)' : ''}</dt><dd class="m-0 font-bold">{formatearPantalla(partes.ivaCentavos)}</dd></div>
        {#if partes.percepcionesCentavos > 0}
          <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Otros impuestos {estado.impuestos.otros.trim().replace('.', ',')} %{descuento > 0 ? ' (antes del descuento)' : ''}</dt><dd class="m-0 font-bold">{formatearPantalla(partes.percepcionesCentavos)}</dd></div>
        {/if}
      {/if}
      {#if descuento > 0}
        <div class="flex min-h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5"><dt>Descuento</dt><dd class="m-0 font-bold" data-testid="boleta-descuento">−{formatearPantalla(descuento)}</dd></div>
      {/if}
      <div class="flex min-h-7.5 items-center justify-between gap-2 px-2.5 font-bold"><dt>Total de la boleta</dt><dd class="m-0" data-testid="boleta-total">{formatearPantalla(Math.max(0, total - descuento))}</dd></div>
    </dl>
    <PagoDeCompra bind:pago={estado.pago} hoy={hoyAR()} idBase="boleta" />
    <span class="flex-1"></span>
    <Boton
      variante="principal"
      tamano="codigo"
      icono="listo"
      class="w-full shrink-0"
      data-testid="guardar-boleta"
      disabled={guardando || guardarBloqueado || bloqueoImpuestos !== null || contarTildadas(estado) === 0 || calculo.fase !== 'inactivo'}
      title={bloqueoImpuestos ?? undefined}
      onclick={alGuardar}>{guardando ? 'Guardando…' : 'Guardar la compra'}</Boton
    >
    <p class="m-0 text-detalle text-tinta-suave">Guardar suma el stock y actualiza los costos. Los precios de venta no cambian solos.</p>
  </Panel>
</div>
