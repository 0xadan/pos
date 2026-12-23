<script lang="ts">
  // Transferencias iguales ya facturadas (una o varias, incluso de días antes) (RN-23.3, ADR 0084): la factura del pago espera hasta que se elige a
  // cuál corresponde. Sin boceto propio: usa la tarjeta de Facturación pendiente. Dos pasos (marcar y confirmar).
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import { formatearPantalla } from '../../lib/dinero'
  import { elegirTransferencia, listarTransferenciasAElegir, tituloTransferencia, type TransferenciaAElegir } from '../../lib/transferenciasAElegir'
  import { api } from '../../stores/sesion.svelte'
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
  let enviando = $state(false)
  let lectura = 0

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
    if (enviando || elegida === undefined) return
    enviando = true
    error = null
    try {
      await elegirTransferencia(api, t.pagoId, elegida === 'ninguna' ? null : elegida)
      alElegir(elegida === 'ninguna' ? 'Listo. Este cobro se factura aparte.' : 'Listo. Quedó anotado a qué transferencia corresponde.')
    } catch (e) {
      error = e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
    } finally {
      enviando = false
      void cargar()
    }
  }
</script>

{#if error}<p class="m-0 text-[0.9375em] text-error-texto" role="alert">{error}</p>{/if}
<ul class="m-0 flex list-none flex-col gap-[0.625em] p-0" data-testid="lista-a-elegir">
  {#each lista as t (t.pagoId)}
    <TarjetaPendiente
      estado="aviso"
      simbolo="!"
      titulo="{tituloTransferencia(t)}: ¿cuál es su transferencia?"
      frase="Puede ser una transferencia anterior. Elegila solo si es la de este cobro."
      datos="Cobrado {fechaHora(t.creado)} · {formatearPantalla(t.montoCentavos)} en {t.cuentaNombre}"
      detalleAbierto
      testid="a-elegir-{t.pagoId}"
    >
      {#snippet acciones()}
        <button type="button" class="boton-gestion" disabled={enviando || elegidas[t.pagoId] === undefined} onclick={() => void confirmar(t)}>Confirmar</button>
      {/snippet}
      {#snippet detalle()}
        <fieldset class="m-0 flex flex-col gap-[0.25em] border-0 p-0" disabled={enviando}>
          <legend class="sr-only">Transferencias de {formatearPantalla(t.montoCentavos)}</legend>
          {#each t.candidatos as c (c.id)}
            <label class="flex min-h-[2.75em] cursor-pointer items-center gap-[0.75em] tabular-nums">
              <input type="radio" class="size-[1.25em]" name="transferencia-{t.pagoId}" value={c.id} bind:group={elegidas[t.pagoId]} />
              <b class="font-bold">{fechaHora(c.fechaPago)}</b> · Operación {c.operacionId} · {c.factura}
            </label>
          {/each}
          <label class="flex min-h-[2.75em] cursor-pointer items-center gap-[0.75em]">
            <input type="radio" class="size-[1.25em]" name="transferencia-{t.pagoId}" value="ninguna" bind:group={elegidas[t.pagoId]} />
            Ninguna de estas (se factura aparte)
          </label>
        </fieldset>
      {/snippet}
    </TarjetaPendiente>
  {/each}
</ul>
