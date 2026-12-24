<script lang="ts">
  // «Facturar» un cobro recibido (RF-81, RN-21, RN-23, ADR 0111): confirmación con el PIN del Dueño y, si el backend
  // responde que puede ser un pago ya anotado a mano (409 `pago_anotado`), un aviso por motivo (la lista solo con más
  // de un pago) con «Facturar igual» (repite con `confirmar` y el PIN) o «No facturar». El PIN no se guarda: la segunda
  // ventana lo vuelve a pedir.
  import { ErrorApi } from '../../lib/api'
  import { pagosPosiblesDe, type PagoPosible } from '../../lib/cobrosFacturacion'
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import {
    AVISOS_FACTURAR,
    avisoPagoAnotado,
    cuandoCobro,
    cuandoEnFrase,
    detalleCobro,
    type MotivoFacturar,
    numeroLienzo,
    textoFacturaAnotada,
  } from '../../lib/cobrosRecibidosVista'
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

  /** Lo que hay que mirar antes de facturar; `motivos` espera a que el backend mande los demás. */
  let revisar = $state<{ candidatos: PagoPosible[]; motivos: MotivoFacturar[] } | null>(null)
  const ahora = new Date()

  function alResultado(r: { hecho: boolean; error?: unknown }): void {
    if (revisar === null && r.error instanceof ErrorApi && r.error.codigo === 'pago_anotado') {
      revisar = { candidatos: pagosPosiblesDe(r.error), motivos: [] }
      return
    }
    alTerminar(r)
  }

  const mayuscula = (t: string): string => t.charAt(0).toUpperCase() + t.slice(1)

  const quien = (p: PagoPosible): string =>
    p.cobroDeCuenta ? `Cobro de cuenta${p.cliente ? ` de ${p.cliente}` : ''}` : `Venta ${p.ventaNumeroTicket === null ? '—' : numeroLienzo(p.ventaNumeroTicket)}${p.cliente ? ` · ${p.cliente}` : ''}`
</script>

{#if revisar === null}
  <VentanaConPin
    {titulo}
    {verbo}
    icono="listo"
    motivo="Facturar un cobro pide el PIN del Dueño."
    tamano="max-w-105"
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
  {@const { candidatos, motivos } = revisar}
  <VentanaConPin
    titulo={motivos.length === 0 ? 'Puede ser un pago que ya anotaste' : 'Revisá antes de facturar'}
    verbo="Facturar igual"
    variante="peligro"
    textoVolver="No facturar"
    motivo="Facturar igual pide el PIN del Dueño."
    tamano="max-w-100"
    testid="modal-pago-anotado"
    testidVolver="modal-pago-anotado-volver"
    testidAceptar="modal-pago-anotado-confirmar"
    {onEnviando}
    accion={(pin) => facturar(pin, true)}
    alTerminar={alTerminar}
  >
    <ResumenCobro filas={[['Cobro', `${detalleCobro(cobro)} · ${cuandoEnFrase(cobro.fechaPago, ahora)}`], ['Importe', formatearPantalla(cobro.montoCentavos)]]} />
    {#each [...(candidatos.length > 0 || motivos.length === 0 ? [avisoPagoAnotado(candidatos, ahora)] : []), ...motivos.map((m) => AVISOS_FACTURAR[m])] as a (a.titulo)}
      <Aviso tipo="atencion" titulo={a.titulo} texto={a.texto} testid="aviso-antes-de-facturar" />
    {/each}
    {#if candidatos.length > 1}
      <ul class="m-0 max-h-48 shrink-0 list-none overflow-y-auto rounded-control border border-linea p-0" data-testid="pagos-posibles">
        {#each candidatos as p (p.pagoId)}
          <li class="flex items-start gap-3 border-b border-linea-renglon px-2.5 py-1.5 last:border-b-0" data-testid="pago-posible">
            <span class="min-w-0 flex-1">
              <b class="block text-control">{quien(p)}</b>
              <span class="block text-detalle text-tinta-suave">{cuandoCobro(p.fechaHora, ahora)} · {MEDIOS[p.medio]}{p.cuenta ? ` · ${p.cuenta}` : ''} · {mayuscula(textoFacturaAnotada(p.factura))}</span>
            </span>
            <b class="shrink-0 text-panel tabular-nums">{formatearPantalla(p.montoCentavos)}</b>
          </li>
        {/each}
      </ul>
    {/if}
  </VentanaConPin>
{/if}
