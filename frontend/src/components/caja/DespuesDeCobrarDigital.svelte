<script lang="ts">
  // Después de cobrar con un pago digital (lienzo C-Despues-de-cobrar-digital; RF-55, RN-04): qué entró, cómo va la
  // factura y el ticket, y las acciones. La caja sigue en modo Escaneo: ningún control toma el foco (RN-15).
  import { onMount } from 'svelte'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../../lib/comprobantesApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { textoVentaCobrada } from '../../lib/cobroQR'
  import { horaVenta, numeroComprobante } from '../../lib/ventasLista'
  import { mostrarEnVisor } from '../../lib/visorFactura'
  import type { DatosUltimaVenta } from '../../lib/ultimaVenta'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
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
  // La factura sale por el outbox: se vuelve a preguntar un rato, hasta que tenga CAE.
  const INTENTOS = 8
  const CADA_MS = 1500
  const hora = horaVenta(new Date().toISOString())

  let factura = $state<ComprobanteVenta | null>(null)
  let terminado = $state(false)
  let avisoQR = $state<{ ok: boolean; texto: string } | null>(null)
  let mostrando = $state(false)

  const QUE = { QR: 'el pago con QR', TARJETA: 'el pago con tarjeta', TRANSFERENCIA: 'la transferencia' } as const

  onMount(() => {
    let vivo = true
    let temporizador: ReturnType<typeof setTimeout> | undefined
    let intentos = 0
    const mirar = async (): Promise<void> => {
      intentos++
      try {
        const lista = await clienteComprobantes.listar(aviso.digital.ventaId)
        if (!vivo) return
        factura = lista.find((c) => c.tipoCbte === 11) ?? null
      } catch {
        if (!vivo) return
      }
      if (factura !== null && factura.estado !== 'PendienteCAE') terminado = true
      else if (intentos >= INTENTOS) terminado = true
      else temporizador = setTimeout(() => void mirar(), CADA_MS)
    }
    void mirar()
    return () => {
      vivo = false
      clearTimeout(temporizador)
    }
  })

  const numero = $derived(factura?.numero != null ? numeroComprobante(factura.puntoVenta, factura.numero) : null)
  const conQR = $derived(factura !== null && factura.urlQr !== null && numero !== null)
  const estadoFactura = $derived.by<{ tono: TonoEstado; texto: string }>(() => {
    if (factura === null) return terminado ? { tono: 'apagado', texto: 'No salió factura' } : { tono: 'espera', texto: 'Saliendo: se imprime sola en unos segundos' }
    if (factura.estado === 'RechazadaARCA') return { tono: 'error', texto: 'Rechazada: resolvela en Facturas' }
    if (factura.estado !== 'PendienteCAE') return { tono: 'listo', texto: `Factura C ${numero ?? ''} · lista` }
    return terminado ? { tono: 'espera', texto: 'En trámite: sale sola cuando ARCA responda' } : { tono: 'espera', texto: 'Saliendo: se imprime sola en unos segundos' }
  })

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
    <span class="text-panel font-bold">Entró {QUE[aviso.digital.medio]}</span>
    <span class="text-n54 leading-none font-black tracking-[-0.03em] tabular-nums" data-testid="ultima-venta-vuelto">{formatearPantalla(aviso.totalCentavos)}</span>
    <span class="text-control text-tinta-suave tabular-nums" data-testid="ultima-venta-detalle">
      {[aviso.digital.automatico ? 'Mercado Pago' : null, aviso.digital.cuenta || null, hora, 'no hay vuelto'].filter(Boolean).join(' · ')}
    </span>
    <dl class="m-0 mt-1 w-full max-w-130 rounded-control border border-linea text-control">
      <div class="flex h-8.5 items-center gap-2.5 border-b border-linea-renglon px-3">
        <dt class="flex-1 text-left">Pago</dt>
        <dd class="m-0"><Estado tono="listo" texto={aviso.digital.automatico ? 'Aprobado por Mercado Pago' : 'Anotado a mano'} /></dd>
      </div>
      <div class="flex h-8.5 items-center gap-2.5 border-b border-linea-renglon px-3">
        <dt class="shrink-0 text-left">Factura C</dt>
        <dd class="m-0 flex min-w-0 flex-1 justify-end" data-testid="despues-factura"><Estado tono={estadoFactura.tono} texto={estadoFactura.texto} /></dd>
      </div>
      <div class="flex h-8.5 items-center gap-2.5 px-3">
        <dt class="flex-1 text-left">Ticket</dt>
        <dd class="m-0">
          {#if aviso.imprimir === false}<Estado tono="apagado" texto="No se imprime" />{:else}<Estado tono="listo" texto="Enviado a imprimir" />{/if}
        </dd>
      </div>
    </dl>
  </div>
  <div class="mt-1.5 flex flex-wrap justify-center gap-2">
    <Boton sinFoco icono="impresora" atajo={teclaReimprimir} onclick={onReimprimir}>Reimprimir el ticket</Boton>
    <Boton sinFoco icono="qr" data-testid="btn-qr-despues" disabled={!conQR || mostrando} onclick={() => void mostrarQR()}>Mostrar el QR de la factura</Boton>
    <Boton sinFoco onclick={onVerVenta}>Ver la venta</Boton>
  </div>
  {#if avisoQR}
    <p class="m-0 text-detalle font-semibold {avisoQR.ok ? 'text-listo' : 'text-error'}" role="status">{avisoQR.texto}</p>
  {/if}
  <p class="m-0 mt-1 text-control text-tinta-suave">Escaneá un producto para empezar la próxima venta.</p>
</div>
