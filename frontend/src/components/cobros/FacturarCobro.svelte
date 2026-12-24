<script lang="ts">
  // «Facturar» un cobro recibido (RF-81, RN-21, RN-23, ADR 0111): confirmación con el PIN del Dueño y, si el backend
  // responde que puede ser plata ya anotada a mano (409 `pago_anotado`), la lista con «Facturar igual» (repite con
  // `confirmar` y el PIN) o «No facturar». El PIN no se guarda: la segunda ventana lo vuelve a pedir.
  import { ErrorApi } from '../../lib/api'
  import { pagosPosiblesDe, type PagoPosible } from '../../lib/cobrosFacturacion'
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import { cuandoCobro, numeroFactura, numeroLienzo } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'
  import ResumenCobro from './ResumenCobro.svelte'
  import VentanaConPin from './VentanaConPin.svelte'

  interface Props {
    cobro: CobroRecibido
    titulo: string
    /** El cuadro de arriba de la confirmación. */
    filas: [string, string][]
    /** Qué sale: «Sale una Factura C … por lo que entró en Local.» */
    aviso: string
    /** La nota de deshacer. */
    detalle: string
    /** Texto del botón (con el monto en la pantalla). */
    verbo: string
    /** Pide la factura; el error del backend se devuelve tal cual. */
    facturar: (pin: string, confirmar: boolean) => Promise<void>
    onEnviando?: (v: boolean) => void
    /** `hecho`: factura pedida. `error`: falló (no por PIN). Sin ninguno: se cerró sin facturar. */
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
  }
  let { cobro, titulo, filas, aviso, detalle, verbo, facturar, onEnviando, alTerminar }: Props = $props()

  const MEDIOS = { TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta' } as const

  let candidatos = $state<PagoPosible[] | null>(null)
  const ahora = new Date()

  function alResultado(r: { hecho: boolean; error?: unknown }): void {
    if (candidatos === null && r.error instanceof ErrorApi && r.error.codigo === 'pago_anotado') {
      candidatos = pagosPosiblesDe(r.error)
      return
    }
    alTerminar(r)
  }

  const quien = (p: PagoPosible): string =>
    p.cobroDeCuenta ? `Cobro de cuenta${p.cliente ? ` de ${p.cliente}` : ''}` : `Venta ${p.ventaNumeroTicket === null ? '—' : numeroLienzo(p.ventaNumeroTicket)}${p.cliente ? ` · ${p.cliente}` : ''}`

  function textoFactura(f: PagoPosible['factura']): string {
    if (f === null) return 'Sin factura'
    if (f.numero === null) return 'Factura en trámite'
    return `Factura ${numeroFactura({ numero: f.numero, puntoVenta: f.puntoVenta })}`
  }
</script>

{#if candidatos === null}
  <VentanaConPin
    {titulo}
    {verbo}
    icono="listo"
    motivo="Facturar un cobro pide el PIN del Dueño."
    tamano="max-w-110"
    testid="modal-facturar-cobro"
    testidVolver="modal-facturar-cobro-volver"
    testidAceptar="modal-facturar-cobro-confirmar"
    {onEnviando}
    accion={(pin) => facturar(pin, false)}
    alTerminar={alResultado}
  >
    <ResumenCobro {filas} />
    <Aviso tipo="info" titulo={aviso} />
    <p class="m-0 text-detalle text-tinta-suave">{detalle}</p>
  </VentanaConPin>
{:else}
  <VentanaConPin
    titulo="Puede ser esta plata que ya anotaste"
    verbo="Facturar igual"
    variante="peligro"
    textoVolver="No facturar"
    motivo="Facturar igual pide el PIN del Dueño."
    tamano="max-w-125"
    testid="modal-pago-anotado"
    testidVolver="modal-pago-anotado-volver"
    testidAceptar="modal-pago-anotado-confirmar"
    {onEnviando}
    accion={(pin) => facturar(pin, true)}
    alTerminar={alTerminar}
  >
    <p class="m-0 text-control">Entraron <b>{formatearPantalla(cobro.montoCentavos)}</b> y ya hay plata anotada a mano que puede ser la misma. Si la facturás, puede quedar con dos facturas.</p>
    <ul class="m-0 max-h-48 shrink-0 list-none overflow-y-auto rounded-control border border-linea p-0" data-testid="pagos-posibles">
      {#each candidatos as p (p.pagoId)}
        <li class="flex items-start gap-3 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0" data-testid="pago-posible">
          <span class="min-w-0 flex-1">
            <b class="block text-control">{quien(p)}</b>
            <span class="block text-detalle text-tinta-suave">{cuandoCobro(p.fechaHora, ahora)} · {MEDIOS[p.medio]}{p.cuenta ? ` · ${p.cuenta}` : ''} · {textoFactura(p.factura)}</span>
          </span>
          <b class="shrink-0 text-panel tabular-nums">{formatearPantalla(p.montoCentavos)}</b>
        </li>
      {/each}
    </ul>
  </VentanaConPin>
{/if}
