<script lang="ts">
  // Con `cuenta`, la de la factura de un cobro de cuenta (RF-38, ADR 0109): no se sabe cuánto queda (puede tener otras
  // notas), así que «Todo lo que queda» se manda sin importe y lo resuelve el backend.
  // «Hacer una nota de crédito» de una venta sin devolver plata (lienzo F-Nota-de-credito-de-una-venta; RF-33, RN-21,
  // ADR 0044). Se elige la factura, cuánto (todo lo que queda o una parte), el motivo y el PIN del Dueño. La clave de
  // la solicitud vive mientras los datos no cambien: repetir el envío no hace dos notas. Además el pedido se guarda
  // fuera de la memoria (lib/ncPendiente.ts): si la respuesta se pierde y la ventana se reabre o la página se recarga,
  // pedir lo mismo lleva la misma clave (auditoría 2026-12-26, B-002). Modo MODAL 'ignorar'.
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, mensajeError } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import type { FacturaNC } from '../../lib/comprobantesApi'
  import { centavosAEntrada, formatearPantalla, parsearCentavos, formatearRestado } from '../../lib/dinero'
  import { avisoNcPago } from '../../lib/facturaDeNuevo'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { borrarNcPendiente, claveDelEnvio, guardarNcPendiente, leerNcPendiente, pendienteTras, repiteElPendiente, restaurarNcPendiente, type NcPendiente } from '../../lib/ncPendiente'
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
  import ErrorCampo from '../base/ErrorCampo.svelte'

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
  /** El pedido de la factura elegida que quedó sin respuesta, si hay. */
  let pendiente = $state<NcPendiente | null>(null)
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoImporte: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()

  const factura = $derived(facturas.find((f) => f.id === elegida) ?? facturas[0])
  // En un cobro de cuenta sin el saldo de la factura, lo que queda es el total (F-041).
  const queda = $derived(cuenta ? (factura?.saldoCentavos ?? factura?.montoCentavos ?? 0) : (factura?.saldoCentavos ?? 0))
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

  /** Si quedó un pedido de esa factura sin respuesta, se muestra como se pidió: confirmarlo de nuevo no hace otra nota. */
  function retomar(): void {
    const f = facturas.find((x) => x.id === elegida) ?? facturas[0]
    pendiente = f ? leerNcPendiente(f.id, new Date()) : null
    if (!f || pendiente === null) return
    const todo = pendiente.montoCentavos === null || pendiente.montoCentavos === (cuenta ? (f.saldoCentavos ?? f.montoCentavos) : f.saldoCentavos)
    cuanto = todo ? 'TODO' : 'PARTE'
    parte = todo || pendiente.montoCentavos === null ? '' : centavosAEntrada(pendiente.montoCentavos)
    motivo = pendiente.motivo
  }

  function fallar(mensaje: string, campo?: HTMLInputElement): void {
    audio.error()
    error = mensaje
    campo?.focus()
  }

  export async function confirmar(): Promise<void> {
    if (enviando || !factura) return
    if (!todoSinImporte && centavos <= 0) return fallar('Ingresá un importe mayor a $0.', campoImporte)
    const motivoLimpio = motivo.trim()
    const facturaId = factura.id
    const datos = { montoCentavos: todoSinImporte ? null : centavos, motivo: motivoLimpio }
    const guardada = leerNcPendiente(facturaId, new Date())
    // Repetir lo que quedó sin respuesta no se frena por «lo que queda»: si esa nota salió, ya lo bajó, y el backend
    // devuelve la primera en vez de hacer otra.
    if (!todoSinImporte && centavos > queda && !repiteElPendiente(guardada, datos)) {
      return fallar(`No puede superar lo que queda de la factura: ${formatearPantalla(queda)}.`, campoImporte)
    }
    if (motivoLimpio === '') return fallar('Escribí el motivo.', campoMotivo)
    if (!sinPin && pin.length < 4) return fallar('Ingresá el PIN del Dueño.', campoPin)
    enviando = true
    error = null
    // Lo mismo que quedó sin respuesta va con su misma clave; antes de enviar se guarda, sin el PIN.
    const claveEnvio = claveDelEnvio(guardada, datos, clave)
    guardarNcPendiente(facturaId, { ...datos, clave: claveEnvio }, new Date())
    const enviada = leerNcPendiente(facturaId, new Date()) ?? { ...datos, clave: claveEnvio, creadoEn: new Date().toISOString() }
    try {
      const ruta = cuenta ? `/api/fiscal/comprobantes/${facturaId}/nota-credito` : `/api/ventas/${ventaId}/comprobantes/${facturaId}/nota-credito`
      const r = await api.pedir<{ monto_centavos?: number }>('POST', ruta, {
        ...(todoSinImporte ? {} : { monto_centavos: centavos }),
        motivo: motivoLimpio,
        pin,
        clave_solicitud: claveEnvio,
      })
      borrarNcPendiente(facturaId)
      onListo(todoSinImporte ? (r?.monto_centavos ?? centavos) : centavos)
    } catch (e) {
      // Un PIN mal puesto o un rechazo de otros datos no dicen nada del pedido anterior sin respuesta: ese sigue guardado.
      const quedaGuardada = pendienteTras(guardada, enviada, e)
      if (quedaGuardada === null) borrarNcPendiente(facturaId)
      else if (quedaGuardada.clave !== claveEnvio) restaurarNcPendiente(facturaId, quedaGuardada)
      pendiente = leerNcPendiente(facturaId, new Date())
      pin = ''
      if (e instanceof ErrorApi) {
        fallar(mensajeError(e), campoPin)
      } else fallar(MENSAJE_GENERICO)
    } finally {
      enviando = false
    }
  }

  onMount(() => {
    retomar()
    campoMotivo?.focus()
  })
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
      retomar()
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
        flechas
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
  {#if factura && cuenta && factura.ncConCaeCentavos === 0}
    <dl class="m-0 rounded-control border border-linea text-control tabular-nums">
      <div class="flex justify-between px-3 py-1.5"><dt>Factura</dt><dd class="m-0 font-bold">{formatearPantalla(factura.montoCentavos)}</dd></div>
    </dl>
  {:else if factura}
    <dl class="m-0 rounded-control border border-linea text-control tabular-nums">
      <div class="flex justify-between border-b border-linea-renglon px-3 py-1.5"><dt>Factura</dt><dd class="m-0 font-bold">{formatearPantalla(factura.montoCentavos)}</dd></div>
      <div class="flex justify-between border-b border-linea-renglon px-3 py-1.5"><dt>Ya devuelto con nota de crédito</dt><dd class="m-0 font-bold">{factura.ncConCaeCentavos > 0 ? formatearRestado(factura.ncConCaeCentavos) : formatearPantalla(0)}</dd></div>
      <div class="flex justify-between px-3 py-1.5 font-bold"><dt>Como mucho se puede hacer por</dt><dd class="m-0 font-extrabold">{formatearPantalla(queda)}</dd></div>
    </dl>
  {/if}
  {#if pendiente}
    <Aviso
      tipo="atencion"
      titulo="No se supo si la nota de crédito anterior salió."
      texto="Era {pendiente.montoCentavos === null ? 'por todo lo que queda' : `por ${formatearPantalla(pendiente.montoCentavos)}`} · «{pendiente.motivo}». Confirmala de nuevo así como está: si ya salió, no se repite."
      testid="nc-pendiente"
    />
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
    <ErrorCampo como="p">{error}</ErrorCampo>
  {/if}
  {#snippet pie()}
    <Boton sinFoco disabled={enviando} onclick={onVolver}>Volver</Boton>
    <Boton variante="peligro-lleno" sinFoco data-testid="nc-venta-confirmar" disabled={enviando} onclick={() => void confirmar()}
      >{enviando ? 'Enviando…' : `Hacer la nota de crédito${todoSinImporte ? ' por todo lo que queda' : centavos > 0 ? ` por ${formatearPantalla(centavos)}` : ''}`}</Boton
    >
  {/snippet}
</Ventana>
