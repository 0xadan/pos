<script lang="ts">
  // Los estados del cobro de cuenta que reemplazan el formulario (T-PC6-15; L-Cobro-registrado): «Revisando», «No
  // sabemos si se registró», «Cobro registrado», «El cobro ya estaba registrado» y «Ese cobro ya se registró con otros
  // datos». Solo presentación; el pie va en PiePanelCobroCC.
  import type { ResultadoCobroCC } from '../../lib/clientesApi'
  import type { EstadoPanelCC } from '../../lib/cobroCuentaPendiente'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'
  import Icono from '../base/Icono.svelte'
  import type { NombreIcono } from '../base/iconos'

  interface Props {
    estado: EstadoPanelCC
    nombre: string
    montoCentavos: number
    nombreMedio: string
    /** Solo en `registrado` y `yaRegistrado`. */
    resultado?: ResultadoCobroCC | null
    /** El cobro salió hecho pero la pantalla no se pudo actualizar. */
    aviso?: string | null
    /** Lo que se iba a facturar (cobro digital); null si no se sabe. */
    facturableCentavos?: number | null
    /** Pidió la factura de un efectivo que no tiene nada para facturar (p. ej. un saldo inicial). */
    sinNadaParaFacturar?: boolean
    /** Se pidió imprimir el comprobante. */
    imprimio?: boolean
  }
  const { estado, nombre, montoCentavos, nombreMedio, resultado = null, aviso = null, facturableCentavos = null, imprimio = false, sinNadaParaFacturar = false }: Props = $props()

  const VISUAL: Record<EstadoPanelCC, { icono: NombreIcono; color: string; tono: string; titulo: string; detalle: string | null; rol: 'status' | 'alert' }> = {
    revisando: { icono: 'reloj', color: 'text-azul', tono: 'info', titulo: 'Revisando el cobro anterior', detalle: null, rol: 'status' },
    incierto: { icono: 'atencion', color: 'text-atencion', tono: 'aviso', titulo: 'No sabemos si se registró', detalle: 'Reintentá. No se cobra dos veces.', rol: 'alert' },
    registrado: { icono: 'listo', color: 'text-listo', tono: 'exito', titulo: '', detalle: null, rol: 'status' },
    yaRegistrado: { icono: 'listo', color: 'text-listo', tono: 'exito', titulo: 'El cobro ya estaba registrado', detalle: 'No se cobró dos veces.', rol: 'status' },
    otrosDatos: { icono: 'atencion', color: 'text-atencion', tono: 'aviso', titulo: 'Ese cobro ya se registró con otros datos.', detalle: 'Revisá la cuenta del cliente.', rol: 'alert' },
  }

  const v = $derived(VISUAL[estado])
  const hecho = $derived(resultado !== null && (estado === 'registrado' || estado === 'yaRegistrado') ? resultado : null)
  const saldo = $derived(hecho === null ? 0 : estado === 'registrado' ? hecho.saldoActualCentavos : hecho.cliente.saldoCentavos)
  const titulo = $derived(estado === 'registrado' && hecho !== null ? `${nombre} pagó ${formatearPantalla(hecho.pago.montoCentavos)}` : v.titulo)
  const factura = $derived(hecho?.factura ?? null)
  const numeroFactura = $derived(
    factura === null || factura.numero === null || factura.puntoVenta === null
      ? ''
      : ` ${String(factura.puntoVenta).padStart(4, '0')}-${String(factura.numero).padStart(8, '0')}`,
  )
  const tarjeta = $derived(estado === 'otrosDatos' ? nombre : `${nombre} · ${formatearPantalla(montoCentavos)} · ${nombreMedio}`)
</script>

<div class="flex min-w-0 flex-col gap-3" data-testid="cobro-cc-panel" data-estado={estado}>
  <div role={v.rol} class="flex flex-col items-center gap-1.5 py-1.5 text-center">
    <span aria-hidden="true" class="flex {v.color}" data-testid="cobro-cc-panel-icono" data-tono={v.tono}><Icono nombre={v.icono} tamano={36} grosor={2.2} /></span>
    <h3 class="m-0 text-pantalla font-extrabold" data-testid="cobro-cc-panel-titulo">
      {#if estado === 'registrado' && hecho !== null}<span data-testid="cobro-cc-recuadro-pago">{titulo}</span>{:else}{titulo}{/if}
    </h3>
    {#if v.detalle}
      <p class="m-0 text-control text-tinta-suave" data-testid="cobro-cc-panel-detalle">{v.detalle}</p>
    {/if}
    {#if hecho !== null}
      {#if estado === 'yaRegistrado'}
        <p class="m-0 text-control text-tinta-suave" data-testid="cobro-cc-recuadro-pago">Pagó {formatearPantalla(hecho.pago.montoCentavos)}</p>
      {/if}
      <p class="m-0 text-control text-tinta-suave" data-testid="cobro-cc-recuadro-debe-ahora">Ahora debe {formatearPantalla(saldo)}</p>
      {#if hecho.pago.vueltoCentavos > 0}
        <p class="m-0 text-cifra font-black" data-testid="cobro-cc-recuadro-vuelto">Vuelto {formatearPantalla(hecho.pago.vueltoCentavos)}</p>
      {/if}
    {:else}
      <p class="m-0 mt-1 rounded-control border border-linea px-3 py-2 text-texto font-bold" data-testid="cobro-cc-panel-tarjeta">{tarjeta}</p>
    {/if}
  </div>
  {#if hecho !== null}
    {#if factura?.estado === 'emitida'}
      <Aviso tipo="listo" titulo="Factura C{numeroFactura} por {formatearPantalla(factura.montoCentavos)}." texto={imprimio ? 'Con CAE. Se imprimió con el comprobante.' : 'Con CAE.'} testid="cobro-cc-panel-factura" />
    {:else if factura?.estado === 'en_tramite'}
      <Aviso tipo="info" titulo="Comprobante en trámite." texto="Sale solo cuando ARCA responda." testid="cobro-cc-panel-factura" />
    {:else if factura?.estado === 'rechazada'}
      <Aviso tipo="atencion" titulo="ARCA rechazó la factura." texto="Miralo en Facturas." testid="cobro-cc-panel-factura" />
    {:else if hecho.pago.medio === 'EFECTIVO'}
      <Aviso tipo="info" titulo="Sin factura." texto={sinNadaParaFacturar || hecho.sinFacturaMotivo ? 'Ese pago no tiene nada para facturar.' : 'En efectivo se factura solo si lo piden.'} testid="cobro-cc-panel-factura" />
    {:else if hecho.sinFacturaMotivo}
      <Aviso tipo="info" titulo="Sin factura." texto="Ese pago no tiene nada para facturar." testid="cobro-cc-panel-factura" />
    {:else if facturableCentavos === 0 || hecho.factura === null}
      <Aviso tipo="info" titulo="Sin factura." texto="Lo que pagó ya estaba facturado." testid="cobro-cc-panel-factura" />
    {:else}
      <Aviso tipo="info" titulo={facturableCentavos === null ? 'La factura, si corresponde, sale sola.' : 'Comprobante en trámite.'} texto={facturableCentavos === null ? 'Mirala en Facturas.' : 'Sale solo cuando ARCA responda.'} testid="cobro-cc-panel-factura" />
    {/if}
  {/if}
  {#if aviso}
    <Aviso tipo="atencion" titulo={aviso} testid="cobro-cc-panel-aviso" />
  {/if}
</div>
