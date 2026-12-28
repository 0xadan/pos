<script lang="ts">
  // Después de cobrar con un pago digital (lienzo C-Despues-de-cobrar-digital; RF-55, RN-04): qué entró, cómo va la
  // factura y las acciones. La caja sigue en modo Escaneo: ningún control toma el foco (RN-15).
  import { onMount } from 'svelte'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../../lib/comprobantesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoVentaCobrada } from '../../lib/cobroQR'
  import { horaVenta, numeroComprobante } from '../../lib/ventasLista'
  import { mostrarEnVisor } from '../../lib/visorFactura'
  import { seguirFactura } from '../../lib/seguirFactura'
  import { estadoFacturaDespues, type DatosUltimaVenta } from '../../lib/ultimaVenta'
  import { hrefGestion } from '../../lib/gestion'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Icono from '../base/Icono.svelte'

  let {
    aviso,
    onReimprimir,
    onVerVenta,
    teclaReimprimir = 'Alt+P',
  }: {
    aviso: DatosUltimaVenta & { digital: NonNullable<DatosUltimaVenta['digital']>; imprimir?: boolean | null }
    onReimprimir: () => void
    onVerVenta: () => void
    teclaReimprimir?: string
  } = $props()

  const clienteComprobantes = crearClienteComprobantes(api)
  // La factura sale por el outbox: se vuelve a preguntar un rato, hasta que tenga CAE (lib/seguirFactura).
  const hora = horaVenta(new Date().toISOString())

  let factura = $state<ComprobanteVenta | null>(null)
  let terminado = $state(false)
  let avisoQR = $state<{ ok: boolean; texto: string } | null>(null)
  let mostrando = $state(false)

  const QUE = { QR: 'el pago con QR', TARJETA: 'el pago con tarjeta', TRANSFERENCIA: 'la transferencia' } as const

  onMount(() =>
    seguirFactura((id) => clienteComprobantes.listar(id), aviso.digital.ventaId, (f, fin) => {
      factura = f
      terminado = fin
    }),
  )

  const numero = $derived(factura?.numero != null ? numeroComprobante(factura.puntoVenta, factura.numero) : null)
  const conQR = $derived(factura !== null && factura.urlQr !== null && numero !== null)
  const estadoFactura = $derived(estadoFacturaDespues(factura, terminado, aviso.imprimir !== false))

  async function mostrarQR(): Promise<void> {
    const f = factura
    if (!f || f.urlQr === null || numero === null || mostrando) return
    mostrando = true
    avisoQR = null
    const visto = await mostrarEnVisor({ urlQr: f.urlQr, titulo: `Factura C ${numero}`, montoCentavos: f.montoCentavos })
    if (visto) {
      avisoQR = { ok: true, texto: 'El QR está en la pantalla del cliente.' }
      await clienteComprobantes.registrarEntrega(f.id, 'DIGITAL').catch(() => {})
    } else {
      avisoQR = { ok: false, texto: 'No hay un visor del cliente abierto.' }
    }
    mostrando = false
  }
</script>

<div class="flex h-full flex-col items-center justify-center gap-2.5 px-6 py-3 text-center" data-testid="ticket-vacio">
  <div class="flex w-full flex-col items-center gap-2.5" data-testid="aviso-ultima-venta" role="status">
    <span class="flex items-center gap-1.5 font-bold text-listo"><Icono nombre="listo" tamano={18} />{textoVentaCobrada(aviso.numeroTicket)}</span>
    <span class="text-panel font-bold">{aviso.digital.automatico ? `Entró ${QUE[aviso.digital.medio]}` : 'Pago anotado a mano'}</span>
    <span class="text-n54 leading-none font-black tracking-[-0.03em] tabular-nums" data-testid="ultima-venta-vuelto">{formatearPantalla(aviso.totalCentavos)}</span>
    <span class="text-control text-tinta-suave tabular-nums" data-testid="ultima-venta-detalle">
      {[aviso.digital.cuenta || null, hora].filter(Boolean).join(' · ')}
    </span>
    <dl class="m-0 mt-1 w-full max-w-130 rounded-control border border-linea text-control">
      {#if aviso.digital.automatico}
        <div class="flex h-8.5 items-center gap-2.5 border-b border-linea-renglon px-3">
          <dt class="flex-1 text-left">Pago</dt>
          <dd class="m-0"><Estado tono="listo" texto="Aprobado por Mercado Pago" /></dd>
        </div>
      {/if}
      <div class="flex h-8.5 items-center gap-2.5 px-3">
        <dt class="shrink-0 text-left">Factura</dt>
        <dd class="m-0 flex min-w-0 flex-1 justify-end" data-testid="despues-factura"><Estado tono={estadoFactura.tono} texto={estadoFactura.texto} /></dd>
      </div>
    </dl>
  </div>
  <div class="mt-1.5 flex flex-wrap justify-center gap-2">
    <Boton sinFoco icono="impresora" atajo={teclaReimprimir} onclick={onReimprimir}>Reimprimir el ticket</Boton>
    {#if estadoFactura.tono === 'error' || estadoFactura.tono === 'atencion'}
      <!-- No hay QR que mostrar: la factura se resuelve en Facturas. -->
      <Boton sinFoco data-testid="ir-a-facturas" onclick={() => irA(hrefGestion('facturacion-pendiente'))}>Ir a Facturas</Boton>
    {:else}
      <Boton sinFoco icono="qr" data-testid="btn-qr-despues" disabled={!conQR || mostrando} onclick={() => void mostrarQR()}>Mostrar el QR de la factura</Boton>
    {/if}
    <Boton sinFoco onclick={onVerVenta}>Ver la venta</Boton>
  </div>
  {#if avisoQR}
    <p class="m-0 text-detalle font-semibold {avisoQR.ok ? 'text-listo' : 'text-error'}" role="status">{avisoQR.texto}</p>
  {/if}
</div>
