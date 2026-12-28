<script lang="ts">
  // Caja sin turno (C-Sin-turno): abrir el turno y lo que quedó pendiente (notas, facturas, cobros sin venta, pagos
  // por vencer; propuesta 0059). Solo presentación: los conteos vienen de los stores, sin consultas nuevas. Ningún
  // control toma el foco (RN-15): el lector sigue escribiendo en Código.
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'
  import type { AvisoPago } from '../../lib/agendaApi'

  let {
    onAbrirTurno,
    notasPendientes = 0,
    textoNota = null,
    facturasPendientes = 0,
    cobrosSinVenta = 0,
    pagos = [],
    teclaAbrir = 'F',
    onAbrirNotas = () => {},
    onAbrirCobros = () => {},
  }: {
    onAbrirTurno: () => void
    /** Notas del turno sin marcar (RF-91). */
    notasPendientes?: number
    /** Texto de la nota más vieja. */
    textoNota?: string | null
    /** Facturas pendientes de CAE (las que marcan alerta en Facturación pendiente). */
    facturasPendientes?: number
    /** Cobros recibidos sin venta (RF-80). */
    cobrosSinVenta?: number
    /** Pagos a proveedores vencidos o por vencer (RF-43), ya ordenados: vacío para el Cajero, que no pide esa ruta. */
    pagos?: readonly AvisoPago[]
    teclaAbrir?: string
    onAbrirNotas?: () => void
    onAbrirCobros?: () => void
  } = $props()

  const plural = (n: number, uno: string, varios: string): string => `${n} ${n === 1 ? uno : varios}`
  const hayPendientes = $derived(notasPendientes > 0 || facturasPendientes > 0 || cobrosSinVenta > 0 || pagos.length > 0)

  function cuandoVence(dias: number): string {
    if (dias === 0) return 'Vence hoy'
    if (dias === 1) return 'Vence mañana'
    return dias === -1 ? 'Venció ayer' : `Venció hace ${-dias} días`
  }
</script>

{#snippet fila(testid: string, icono: NombreIcono, titulo: string, detalle: string, boton: string, href: string | undefined, onclick: (() => void) | undefined)}
  <li class="flex min-h-11 items-center gap-2.5 border-t border-linea px-3 py-1" data-testid={testid}>
    <Icono nombre={icono} tamano={16} class="text-tinta-suave" />
    <span class="min-w-0 flex-1 truncate">
      <b>{titulo}</b>
      {#if detalle}<span class="text-detalle text-tinta-suave">{detalle}</span>{/if}
    </span>
    <Boton tamano="chico" sinFoco {href} {onclick}>{boton}</Boton>
  </li>
{/snippet}

<div class="flex min-h-full flex-col items-center justify-center gap-3 px-6 py-3 text-center" data-testid="caja-sin-turno">
  <Icono nombre="candado" tamano={28} class="text-tinta-suave" />
  <p class="m-0 text-pantalla font-extrabold">La caja está cerrada</p>
  <p class="m-0 text-control text-tinta-suave">Abrí un turno para empezar a vender.</p>
  <Boton variante="principal" tamano="codigo" class="px-5.5! text-panel!" sinFoco atajo={teclaAbrir} onclick={onAbrirTurno}>Abrir turno</Boton>
  {#if hayPendientes}
    <div class="mt-2 w-full max-w-130 rounded-control border border-linea text-left text-control">
      <p class="m-0 px-3 py-1.5 text-detalle font-bold text-tinta-suave">Quedó pendiente</p>
      <ul class="m-0 list-none p-0" data-testid="sin-turno-pendientes" aria-label="Pendientes">
        {#if notasPendientes > 0}
          {@render fila('pendiente-notas', 'nota', `${plural(notasPendientes, 'nota', 'notas')} del turno anterior.`, textoNota ? `«${textoNota}»` : '', notasPendientes === 1 ? 'Ver la nota' : 'Ver las notas', undefined, onAbrirNotas)}
        {/if}
        {#if facturasPendientes > 0}
          {@render fila('pendiente-facturas', 'atencion', `${plural(facturasPendientes, 'factura sin terminar', 'facturas sin terminar')}.`, facturasPendientes === 1 ? 'Se reintenta sola.' : 'Se reintentan solas.', 'Ir a Facturas', '#/facturacion-pendiente', undefined)}
        {/if}
        {#if cobrosSinVenta > 0}
          {@render fila('pendiente-cobros', 'transferencia', `${plural(cobrosSinVenta, 'cobro recibido', 'cobros recibidos')} sin venta.`, '', 'Ir a Cobros', undefined, onAbrirCobros)}
        {/if}
        {#if pagos.length > 0}
          {@const primero = pagos[0]}
          {@render fila('pendiente-pagos', 'efectivo', pagos.length === 1 ? `Pago a ${primero.datos.proveedorNombre}.` : `Pago a ${primero.datos.proveedorNombre} y ${pagos.length - 1} más.`, `${cuandoVence(primero.datos.diasParaVencer)} · solo el Dueño`, pagos.length === 1 ? 'Ver el pago' : 'Ver los pagos', '#/compras', undefined)}
        {/if}
      </ul>
    </div>
  {/if}
  <p class="m-0 text-detalle text-tinta-suave">Sin turno igual podés consultar precios, ver ventas, reimprimir y cambiar de usuario.</p>
</div>
