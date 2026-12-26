<script lang="ts">
  // Con `cuenta`, la de la factura de un cobro de cuenta (RF-38, ADR 0109): no se sabe cuánto queda (puede tener otras
  // notas), así que «Todo lo que queda» se manda sin importe y lo resuelve el backend.
  // «Hacer una nota de crédito» de una venta sin devolver plata (lienzo F-Nota-de-credito-de-una-venta; RF-33, RN-21,
  // ADR 0044). Se elige la factura, cuánto (todo lo que queda o una parte), el motivo y el PIN del Dueño. La clave de
  // la solicitud vive mientras los datos no cambien: repetir el envío no hace dos notas. Modo MODAL 'ignorar'.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import type { FacturaNC } from '../../lib/comprobantesApi'
  import { formatearPantalla, parsearCentavos } from '../../lib/dinero'
  import { avisoNcPago } from '../../lib/facturaDeNuevo'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { numeroComprobante, numeroVentaCorto } from '../../lib/ventasLista'
  import { pinDesdeTexto, pinDirecto } from '../../lib/ventanaPin'
  import { api } from '../../stores/sesion.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import { operador } from '../../stores/operador.svelte'
  import Circulos from '../base/Circulos.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

  let {
    ventaId,
    numeroTicket,
    conDevoluciones = false,
    cuenta,
    facturas,
    onListo,
    onVolver,
  }: {
    ventaId?: number
    numeroTicket?: number
    /** La venta tiene devoluciones: sus facturas no se pueden rehacer. */
    conDevoluciones?: boolean
    /** La factura es de un cobro de cuenta de este cliente (sin venta). */
    cuenta?: { nombre: string }
    /** Facturas con saldo para anular (al menos una). */
    facturas: FacturaNC[]
    onListo: (montoCentavos: number) => void
    onVolver: () => void
  } = $props()

  const audio = crearAudioWeb()
  const CUANTO = [
    { id: 'TODO', nombre: 'Todo lo que queda' },
    { id: 'PARTE', nombre: 'Una parte' },
  ] as const
  const MEDIOS = { TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta' } as const

  // svelte-ignore state_referenced_locally
  let elegida = $state(facturas[0]?.id ?? 0)
  let cuanto = $state<'TODO' | 'PARTE'>('TODO')
  let parte = $state('')
  let motivo = $state('')
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let enviando = $state(false)
  let error = $state<string | null>(null)
  let clave = crypto.randomUUID()
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoImporte: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  const factura = $derived(facturas.find((f) => f.id === elegida) ?? facturas[0])
  const queda = $derived(cuenta ? (factura?.montoCentavos ?? 0) : (factura?.saldoCentavos ?? 0))
  const todoSinImporte = $derived(cuenta !== undefined && cuanto === 'TODO')
  const centavos = $derived(cuanto === 'TODO' ? queda : (parsearCentavos(sinComaFinal(parte)) ?? 0))

  const aviso = $derived(factura ? avisoNcPago(factura.medio, { entera: cuanto === 'TODO' || centavos === queda, conDevoluciones, deCuenta: cuenta !== undefined }) : null)

  const opciones = $derived(
    facturas.map((f) => ({
      id: f.id,
      nombre: `Factura C ${f.numero === null ? '—' : numeroComprobante(f.puntoVenta, f.numero)} · ${formatearPantalla(f.montoCentavos)}`,
      detalle:
        [f.medio ? MEDIOS[f.medio] : '', f.ncConCaeCentavos > 0 ? `ya se le devolvieron ${formatearPantalla(f.ncConCaeCentavos)}` : '']
          .filter(Boolean)
          .join(' · ') || undefined,
    })),
  )

  const guarda = crearGuardaRafaga<{ parte: string; motivo: string; pin: string }>({
    capturar: () => ({ parte, motivo, pin }),
    aplicar: (s) => {
      parte = s.parte
      motivo = s.motivo
      pin = s.pin
    },
    esDeRafaga,
  })

  const mostrar = (e: string): string => formatearEntrada(e).replace('$', '')

  /** Otros datos = otra solicitud. */
  function cambio(): void {
    clave = crypto.randomUUID()
    error = null
  }

  function fallar(mensaje: string, campo?: HTMLInputElement): void {
    audio.error()
    error = mensaje
    campo?.focus()
  }

  export async function confirmar(): Promise<void> {
    if (enviando || !factura) return
    if (!todoSinImporte && centavos <= 0) return fallar('Ingresá un importe mayor a $0.', campoImporte)
    if (!todoSinImporte && centavos > queda) return fallar(`No puede superar lo que queda de la factura: ${formatearPantalla(queda)}.`, campoImporte)
    const motivoLimpio = motivo.trim()
    if (motivoLimpio === '') return fallar('Escribí el motivo.', campoMotivo)
    if (!sinPin && pin.length < 4) return fallar('Ingresá el PIN del Dueño.', campoPin)
    enviando = true
    error = null
    try {
      const ruta = cuenta ? `/api/fiscal/comprobantes/${factura.id}/nota-credito` : `/api/ventas/${ventaId}/comprobantes/${factura.id}/nota-credito`
      const r = await api.pedir<{ monto_centavos?: number }>('POST', ruta, {
        ...(todoSinImporte ? {} : { monto_centavos: centavos }),
        motivo: motivoLimpio,
        pin,
        clave_solicitud: clave,
      })
      onListo(todoSinImporte ? (r?.monto_centavos ?? centavos) : centavos)
    } catch (e) {
      pin = ''
      if (e instanceof ErrorApi) {
        fallar(e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message, campoPin)
      } else fallar(MENSAJE_GENERICO)
    } finally {
      enviando = false
    }
  }

  onMount(() => campoMotivo?.focus())
</script>

<Ventana
  titulo="Hacer una nota de crédito"
  tituloSufijo={cuenta ? `Cobro de cuenta de ${cuenta.nombre}` : `Venta ${numeroVentaCorto(numeroTicket ?? 0)}`}
  onCerrar={onVolver}
  cerrarDeshabilitado={enviando}
  tamano="max-w-187"
  testid="ventana-nota-credito-venta"
  ariaCerrar={cuenta ? 'Volver a la cuenta' : 'Volver a Ventas'}
  onkeydown={(ev) => {
    guarda.alTeclear(ev)
    // En Ventas, Enter lo resuelve la caja; en la cuenta del cliente no hay quien lo haga.
    if (cuenta && ev.key === 'Enter' && ev.target instanceof HTMLInputElement && !ev.defaultPrevented && !esDeRafaga(ev)) {
      ev.preventDefault()
      void confirmar()
    }
  }}
>
  <Circulos
    opciones={opciones}
    elegido={elegida}
    onElegir={(id) => {
      elegida = id
      cambio()
    }}
    rotulo="¿De qué factura?"
    testid="nc-factura"
    deshabilitado={enviando}
  />
  <div class="flex items-end gap-2.5">
    <div class="min-w-0 flex-2">
      <p class="m-0 mb-0.5 text-minimo font-semibold text-tinta-suave">Cuánto</p>
      <FilaBotones
        opciones={CUANTO}
        elegido={cuanto}
        onElegir={(v) => {
          cuanto = v
          cambio()
        }}
        etiqueta="Cuánto"
        testid="nc-cuanto"
        deshabilitado={enviando}
        estirar
        sinFoco
        class="[&>button]:flex-auto!"
      />
    </div>
    <Campo
      rotulo="Importe"
      id="nc-importe"
      class="flex-1"
      inputmode="decimal"
      unidad="$"
      disabled={cuanto === 'TODO' || enviando}
      importe
      value={todoSinImporte ? '' : cuanto === 'TODO' ? mostrar(entradaDesdeTexto(formatearPantalla(queda))) : mostrar(parte)}
      bind:elemento={campoImporte}
      oninput={(ev) => {
        const c = ev.currentTarget as HTMLInputElement
        const e = entradaDesdeTexto(c.value)
        if (!guarda.restaurarSi(ev, (s) => e === s.parte)) {
          parte = e
          cambio()
        }
        c.value = mostrar(parte)
      }}
    />
  </div>
  {#if factura && cuenta}
    <dl class="m-0 rounded-control border border-linea text-control tabular-nums">
      <div class="flex justify-between px-3 py-1.5"><dt>Factura</dt><dd class="m-0 font-bold">{formatearPantalla(factura.montoCentavos)}</dd></div>
    </dl>
  {:else if factura}
    <dl class="m-0 rounded-control border border-linea text-control tabular-nums">
      <div class="flex justify-between border-b border-linea-renglon px-3 py-1.5"><dt>Factura</dt><dd class="m-0 font-bold">{formatearPantalla(factura.montoCentavos)}</dd></div>
      <div class="flex justify-between border-b border-linea-renglon px-3 py-1.5"><dt>Ya devuelto con nota de crédito</dt><dd class="m-0 font-bold">{factura.ncConCaeCentavos > 0 ? `−${formatearPantalla(factura.ncConCaeCentavos)}` : formatearPantalla(0)}</dd></div>
      <div class="flex justify-between px-3 py-1.5 font-bold"><dt>Como mucho se puede hacer por</dt><dd class="m-0 font-extrabold">{formatearPantalla(queda)}</dd></div>
    </dl>
  {/if}
  {#if aviso}<Aviso {...aviso} testid="nc-aviso-refacturar" />{/if}
  <Campo
    rotulo="Motivo"
    id="nc-motivo"
    maxlength={500}
    value={motivo}
    disabled={enviando}
    bind:elemento={campoMotivo}
    oninput={(ev) => {
      const v = (ev.currentTarget as HTMLInputElement).value
      if (guarda.restaurarSi(ev, (s) => v === s.motivo)) return
      motivo = v
      cambio()
    }}
  />
  {#if !sinPin}
  <div class="flex items-center gap-3 rounded-control border border-linea bg-fondo px-3 py-2.5">
    <Icono nombre="candado" tamano={16} />
    <span class="min-w-0 flex-1 text-control text-tinta-suave">La nota de crédito pide el PIN del Dueño.</span>
    <CampoPin
      value={pin}
      disabled={enviando}
      bind:elemento={campoPin}
      oninput={(ev) => {
        const c = ev.currentTarget as HTMLInputElement
        const v = pinDesdeTexto(c.value)
        if (!guarda.restaurarSi(ev, (s) => v === s.pin)) {
          pin = v
          error = null
        }
        c.value = pin
      }}
    />
  </div>
  {/if}
  {#if error}
    <p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{error}</p>
  {/if}
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onVolver}>Volver</Boton>
    <Boton variante="peligro" sinFoco data-testid="nc-venta-confirmar" disabled={enviando} onclick={() => void confirmar()}
      >{enviando ? 'Enviando…' : `Hacer la nota de crédito${todoSinImporte ? ' por todo lo que queda' : centavos > 0 ? ` por ${formatearPantalla(centavos)}` : ''}`}</Boton
    >
  {/snippet}
</Ventana>
