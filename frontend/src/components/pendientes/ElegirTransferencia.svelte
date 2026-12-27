<script lang="ts">
  // Un pago anotado a mano que puede ser un cobro ya facturado o con factura pedida (RN-23.3, ADR 0084 y 0114): su
  // factura espera hasta que se elige cuál es, o ninguno. Usa la tarjeta de Facturación pendiente. Dos pasos (marcar y confirmar).
  // Elegir es solo del Dueño, con su PIN en el mismo pedido (RN-21; B-024 y F-018, ADR 0084 enmendado): con el Dueño
  // verificado no se pide; operando un Cajero las opciones quedan apagadas y la tarjeta dice quién lo hace.
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import { AVISO_ELIGE_DUENO, elegirTransferencia, listarTransferenciasAElegir, tituloTransferencia, type TransferenciaAElegir } from '../../lib/transferenciasAElegir'
  import Boton from '../base/Boton.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import { crearPinInline } from './pinInline.svelte'
  import TarjetaPendiente from './TarjetaPendiente.svelte'

  interface Props {
    /** Cambia con cada lectura de pendientes: se vuelve a pedir la lista. */
    marca: unknown
    fechaHora: (iso: string) => string
    alElegir: (texto: string) => void
  }
  let { marca, fechaHora, alElegir }: Props = $props()

  let lista = $state<TransferenciaAElegir[]>([])
  let elegidas = $state<Record<number, number | 'ninguna'>>({})
  let error = $state<string | null>(null)
  let lectura = 0
  const cajero = $derived(operador.estado.rol === 'CAJERO')
  const pin = crearPinInline()
  // El PIN se escribe en una sola tarjeta por vez: la última en la que se marcó una opción. Al pasar a otra se borra.
  let conPin = $state<number | null>(null)

  function alMarcar(pagoId: number): void {
    if (conPin === pagoId) return
    conPin = pagoId
    pin.pin = ''
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const l = await listarTransferenciasAElegir(api)
      if (mia === lectura) lista = l
    } catch (e) {
      if (mia === lectura) error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    }
  }

  $effect(() => {
    void marca
    void cargar()
  })

  async function confirmar(t: TransferenciaAElegir): Promise<void> {
    const elegida = elegidas[t.pagoId]
    if (cajero || elegida === undefined) return
    error = null
    alMarcar(t.pagoId)
    const r = await pin.enviar((p) => elegirTransferencia(api, t.pagoId, elegida === 'ninguna' ? null : elegida, p))
    if (r === null) return // falta el PIN o estaba mal: la tarjeta queda como está, con el mensaje al lado del campo
    pin.pin = '' // el PIN no queda escrito después de usarlo, haya salido bien o no
    if (r.hecho) {
      alElegir(elegida === 'ninguna' ? 'Listo. Este cobro se factura aparte.' : 'Listo. Quedó anotado qué cobro es.')
    } else error = r.error instanceof ErrorApi ? r.error.message : MENSAJE_GENERICO
    void cargar()
  }
</script>

{#if error}<p class="m-0 text-control text-error" role="alert">{error}</p>{/if}
<ul class="m-0 flex list-none flex-col gap-2.5 p-0" data-testid="lista-a-elegir">
  {#each lista as t (t.pagoId)}
    <TarjetaPendiente
      estado="aviso"
      simbolo="!"
      titulo="{tituloTransferencia(t)}: ¿cuál es su cobro?"
      frase="Esta plata puede ser un cobro que ya se facturó. Elegí cuál es, o “Ninguna de estas” si es otra plata."
      datos="Cobrado {fechaHora(t.creado)} · {formatearPantalla(t.montoCentavos)} en {t.cuentaNombre}"
      detalleAbierto
      testid="a-elegir-{t.pagoId}"
    >
      {#snippet acciones()}
        {#if !cajero}
          <Boton tamano="chico" disabled={pin.enviando || pin.bloqueado || elegidas[t.pagoId] === undefined} onclick={() => void confirmar(t)}>Confirmar</Boton>
        {/if}
      {/snippet}
      {#snippet detalle()}
        {#if cajero}<p class="m-0 text-control" data-testid="elige-dueno-{t.pagoId}">{AVISO_ELIGE_DUENO}</p>{/if}
        <fieldset class="m-0 flex flex-col gap-1 border-0 p-0" disabled={pin.enviando || cajero}>
          <legend class="sr-only">Cobros que pueden ser los {formatearPantalla(t.montoCentavos)}</legend>
          {#each t.candidatos as c (c.id)}
            <label class="flex min-h-9 cursor-pointer items-center gap-3 tabular-nums">
              <input type="radio" class="size-4" name="transferencia-{t.pagoId}" value={c.id} bind:group={elegidas[t.pagoId]} onchange={() => alMarcar(t.pagoId)} />
              <span class="min-w-0 py-1">
                <b class="font-bold">{fechaHora(c.fechaPago)}</b> · {c.detalle} · <b class="font-bold">{formatearPantalla(c.montoCentavos)}</b>{c.otraCuenta ? ` · de la cuenta ${c.otraCuenta}` : ''}
                <span class="block text-detalle text-tinta-suave">{c.factura} · Operación {c.operacionId}</span>
              </span>
            </label>
          {/each}
          <label class="flex min-h-9 cursor-pointer items-center gap-3">
            <input type="radio" class="size-4" name="transferencia-{t.pagoId}" value="ninguna" bind:group={elegidas[t.pagoId]} onchange={() => alMarcar(t.pagoId)} />
            Ninguna de estas (es otra plata: se factura aparte)
          </label>
        </fieldset>
        {#if !cajero && !pin.oculto && conPin === t.pagoId}
          <PinEnVentana
            errorChico
            texto="Elegir a qué cobro corresponde pide el PIN del Dueño y queda registrado."
            bind:value={pin.pin}
            error={pin.error}
            disabled={pin.bloqueado || pin.enviando}
            onEnter={() => void confirmar(t)}
          />
        {/if}
      {/snippet}
    </TarjetaPendiente>
  {/each}
</ul>
