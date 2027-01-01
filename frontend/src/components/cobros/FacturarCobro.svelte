<script lang="ts">
  // «Facturar» un cobro recibido (RF-81, RN-21, RN-23, ADR 0111): confirmación con el PIN del Dueño y, si el backend
  // tiene dudas (409 `pago_anotado` con `motivos[]`, ADR 0114), un aviso por motivo (la lista de pagos anotados solo
  // con más de uno) con «Facturar igual» (repite con `confirmar` y el PIN) o «No facturar». El PIN no se guarda: la segunda
  // ventana lo vuelve a pedir.
  // Un cobro «A revisar» abre directo la de las dudas, leídas sin PIN (I-Facturar-o-no-es-venta; propuesta 0161, U-141).
  import { onMount, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { dudasDe, facturarConDudasVistas, importeAFacturar, pagosPosiblesDe, type DudaFacturar, type DudasCobro, type PagoPosible } from '../../lib/cobrosFacturacion'
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import {
    avisoDeDuda,
    avisoPagoAnotado,
    cuandoCobro,
    cuandoEnFrase,
    detalleCobro,
    numeroLienzo,
    textoFacturaAnotada,
  } from '../../lib/cobrosRecibidosVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'
  import ResumenCobro from './ResumenCobro.svelte'
  import { operador } from '../../stores/operador.svelte'
  import VentanaConPin from './VentanaConPin.svelte'

  interface Props {
    cobro: CobroRecibido
    titulo: string
    /** El cuadro de arriba de la confirmación. */
    filas: [string, string][]
    /** Qué sale, en negrita: «Sale una Factura C … por $12.500,» */
    aviso: string
    /** El resto de esa frase, sin negrita. */
    avisoResto: string
    /** La nota de deshacer. */
    detalle: string
    /** Texto del botón (con el monto en la pantalla). */
    verbo: string
    /** Pide la factura; el error del backend se devuelve tal cual. */
    facturar: (pin: string, confirmar: boolean) => Promise<void>
    /** Las dudas de un cobro «A revisar», antes de pedir el PIN. */
    leerDudas: () => Promise<DudasCobro>
    onEnviando?: (v: boolean) => void
    /** `hecho`: factura pedida. `error`: falló (no por PIN). Sin ninguno: se cerró sin facturar. */
    alTerminar: (r: { hecho: boolean; error?: unknown }) => void
  }
  let { cobro, titulo, filas, aviso, avisoResto, detalle, verbo, facturar, leerDudas, onEnviando, alTerminar }: Props = $props()

  const MEDIOS = { TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta' } as const

  /** Lo que hay que mirar antes de facturar. */
  let revisar = $state<(DudasCobro & { delAviso: boolean }) | null>(null)
  /** «A revisar»: no se abre ninguna ventana hasta saber cuál va. */
  let leyendo = $state(untrack(() => cobro.estado === 'ARevisar' || importeAFacturar(cobro) === 0))
  const ahora = new Date()

  onMount(() => {
    if (!leyendo) return
    if (importeAFacturar(cobro) === 0) {
      terminar({ hecho: false, error: new ErrorApi('cobro_devuelto', '', 409) })
      return
    }
    // Si la lectura falla o tarda, va la confirmación de siempre: el backend avisa la duda igual.
    const dejarDeEsperar = (): void => void (leyendo = false)
    const tope = setTimeout(dejarDeEsperar, 1_500)
    leerDudas()
      .then(
        (d) => {
          if (leyendo && (d.dudas.length > 0 || d.candidatos.length > 0)) revisar = { ...d, delAviso: false }
        },
        (error: unknown) => {
          if (leyendo && error instanceof ErrorApi && error.codigo === 'cobro_devuelto') terminar({ hecho: false, error })
        },
      )
      .finally(dejarDeEsperar)
    return () => {
      clearTimeout(tope)
      dejarDeEsperar()
    }
  })

  async function alResultado(r: { hecho: boolean; error?: unknown }): Promise<void> {
    if (revisar?.delAviso !== true && r.error instanceof ErrorApi && r.error.codigo === 'pago_anotado') {
      const { error } = r
      // El PIN de recién fue bueno aunque el pedido volvió con dudas: el Dueño quedó verificado (ADR 0133). Se espera
      // a saberlo antes de abrir «Facturar igual», para que esa ventana no lo vuelva a pedir.
      // Con un tope: si la relectura no vuelve, la ventana se abre igual (a lo sumo pide el PIN otra vez).
      await Promise.race([operador.alErrorConPin(), new Promise((r) => setTimeout(r, 1_500))])
      revisar = { candidatos: pagosPosiblesDe(error), dudas: dudasDe(error), delAviso: true }
      return
    }
    terminar(r)
  }

  // Toda la plata devuelta: no hay nada que confirmar.
  function terminar(r: { hecho: boolean; error?: unknown }): void {
    if (r.error instanceof ErrorApi && r.error.codigo === 'cobro_devuelto') {
      alTerminar({ hecho: false, error: new ErrorApi('cobro_devuelto', 'No se puede facturar: la plata se devolvió entera.', r.error.estado) })
      return
    }
    alTerminar(r)
  }

  /** El de pagos anotados va primero; sin `motivos` (o sin ninguno conocido) queda solo ese. */
  function avisos(candidatos: readonly PagoPosible[], dudas: readonly DudaFacturar[]) {
    const anotado = candidatos.length > 0 || dudas.length === 0 || dudas.some((d) => d.motivo === 'pago_anotado')
    return [
      ...(anotado ? [avisoPagoAnotado(candidatos, ahora)] : []),
      ...dudas.filter((d) => d.motivo !== 'pago_anotado').map((d) => avisoDeDuda(d, ahora)),
    ]
  }

  // Con parte de la plata devuelta, la factura sale por lo que quedó (lo dice el backend).
  const importeConDudas = (dudas: readonly DudaFacturar[]): number => dudas.find((d) => d.aFacturarCentavos > 0)?.aFacturarCentavos ?? importeAFacturar(cobro)

  const mayuscula = (t: string): string => t.charAt(0).toUpperCase() + t.slice(1)

  const quien = (p: PagoPosible): string =>
    p.cobroDeCuenta ? `Cobro de cuenta${p.cliente ? ` de ${p.cliente}` : ''}` : `Venta ${p.ventaNumeroTicket === null ? '—' : numeroLienzo(p.ventaNumeroTicket)}${p.cliente ? ` · ${p.cliente}` : ''}`
</script>

{#if leyendo}
  <!-- Todavía no se sabe qué ventana va. -->
{:else if revisar === null}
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
    <Aviso tipo="info" titulo={aviso} texto={avisoResto} />
    <p class="m-0 text-detalle text-tinta-suave">{detalle}</p>
  </VentanaConPin>
{:else}
  {@const { candidatos, dudas, delAviso } = revisar}
  <!-- Si al facturar aparece una duda que no se había mostrado, la ventana se abre de nuevo con todas. -->
  {#key revisar}
  <VentanaConPin
    titulo={dudas.every((d) => d.motivo === 'pago_anotado') ? 'Puede ser un pago que ya anotaste' : 'Revisá antes de facturar'}
    verbo="Facturar igual"
    variante="peligro"
    textoVolver="No facturar"
    motivo="Facturar igual pide el PIN del Dueño."
    tamano="max-w-100"
    testid="modal-pago-anotado"
    testidVolver="modal-pago-anotado-volver"
    testidAceptar="modal-pago-anotado-confirmar"
    {onEnviando}
    accion={(pin) => (delAviso ? facturar(pin, true) : facturarConDudasVistas(facturar, pin, { candidatos, dudas }))}
    alTerminar={alResultado}
  >
    <ResumenCobro filas={[['Cobro', `${detalleCobro(cobro)} · ${cuandoEnFrase(cobro.fechaPago, ahora)}`], ['Importe', formatearPantalla(importeConDudas(dudas))]]} />
    {#each avisos(candidatos, dudas) as a (a.titulo)}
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
  {/key}
{/if}
