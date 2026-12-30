<script lang="ts">
  // «Todavía no se puede cerrar» (Z-Cierre-bloqueado y Z-Cierre-celular-*). Con el ticket de la PC: dice qué falta y
  // lleva al ticket; Enter, Esc y «Volver» cierran. Con `control` (un celular traba el cierre): un aviso por celular y
  // la cancelación con motivo en un solo paso. Enter es el botón principal, Esc vuelve. Modo MODAL: el lector se ignora.
  import { tick } from 'svelte'
  import { MOTIVOS_CANCELAR } from '../../lib/cancelarTicket'
  import { formatearImpreso } from '../../lib/dinero'
  import { horaAR } from '../../lib/fechaAR'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { estaCobrando, type ControlCierreCelular, type TicketTrabado } from '../../stores/cierreCelular.svelte'
  import { ticket } from '../../stores/ticket.svelte'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { onCerrar, control }: { onCerrar: () => void; control?: ControlCierreCelular } = $props()

  const productos = $derived(ticket.estado.venta?.items.length ?? 0)
  const vista = $derived(control?.vista ?? 'lista')
  const actual = $derived(control?.actual ?? null)
  const enviando = $derived(control?.enviando ?? false)

  // Lámina: 600 la lista, 460 cancelar la venta, 480 el cobro, 520 sin respuesta.
  const TAMANO = { cancelar_venta: 'max-w-115', cancelar_cobro: 'max-w-120', pago_llego: 'max-w-120', sin_respuesta: 'max-w-130' }
  const TITULO = {
    lista: 'Todavía no se puede cerrar',
    cancelar_venta: 'Cancelar la venta del celular',
    cancelar_cobro: 'Cancelar el cobro del celular',
    sin_respuesta: 'Cancelar el cobro del celular',
    pago_llego: 'Cancelar el cobro del celular',
  }

  const plural = (n: number): string => `${n} ${n === 1 ? 'producto' : 'productos'}`
  const conMedio = (t: TicketTrabado): string => (t.medio === 'QR' ? ' con QR' : t.medio === 'TRANSFERENCIA' ? ' con transferencia' : '')
  const monto = (t: TicketTrabado): string => formatearImpreso(t.montoCentavos ?? t.totalCentavos)
  const detalle = (t: TicketTrabado): string =>
    [plural(t.productos), t.usuario, t.desde === null ? null : `desde las ${horaAR(new Date(t.desde))}`].filter(Boolean).join(' · ') + '.'

  let dialogo: HTMLDivElement | undefined = $state()
  let campoOtro: HTMLInputElement | undefined = $state()
  let vistaEnfocada = 'lista'

  // Al cambiar de ventana el foco queda en ella, no en un botón que ya no está ni en un motivo.
  $effect(() => {
    const v = vista
    if (v === vistaEnfocada) return
    vistaEnfocada = v
    void tick().then(() => dialogo?.focus({ preventScroll: true }))
  })

  // El aviso se actualiza solo mientras la ventana está abierta.
  $effect(() => control?.vigilar())

  // Si al refrescarse la lista se mueve o se va lo que tenía el foco, el foco no queda afuera de la ventana.
  $effect.pre(() => {
    void control?.tickets
    if (typeof document === 'undefined' || !dialogo?.contains(document.activeElement)) return
    const con = document.activeElement as HTMLElement
    void tick().then(() => {
      if (dialogo && !dialogo.contains(document.activeElement)) (con.isConnected ? con : dialogo).focus({ preventScroll: true })
    })
  })

  // RN-15: una ráfaga del lector en «Otro» se deshace.
  const guarda = crearGuardaRafaga<string>({
    capturar: () => control?.otro ?? '',
    aplicar: (v) => control?.escribirOtro(v),
    esDeRafaga,
  })

  async function elegirMotivo(id: (typeof MOTIVOS_CANCELAR)[number]['id']): Promise<void> {
    control?.elegirMotivo(id)
    if (id === 'otro') {
      await tick()
      campoOtro?.focus()
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    guarda.alTeclear(ev)
    if (control === undefined || vista === 'lista' || vista === 'pago_llego' || esDeRafaga(ev)) return
    if (ev.target !== campoOtro && !ev.ctrlKey && !ev.altKey && !ev.metaKey && /^[1-3]$/.test(ev.key)) {
      ev.preventDefault()
      void elegirMotivo(MOTIVOS_CANCELAR[Number(ev.key) - 1].id)
    }
  }

  export async function confirmar(): Promise<void> {
    if (control === undefined || (vista === 'lista' && !enviando)) return onCerrar()
    await control.confirmar()
  }

  /** «Volver» / Esc: true si se quedó en la ventana. */
  export function volver(): boolean {
    return control?.volver() ?? false
  }
</script>

{#snippet motivo()}
  <Circulos
    opciones={MOTIVOS_CANCELAR}
    elegido={control?.elegido ?? null}
    onElegir={(id) => void elegirMotivo(id)}
    rotulo="¿Por qué?"
    deshabilitado={enviando}
    testid="motivo-cancelar-celular"
  />
  {#if control?.elegido === 'otro'}
    <Campo
      id="campo-motivo-celular"
      rotulo="Motivo"
      placeholder="Contá qué pasó"
      value={control.otro}
      oninput={(ev: Event) => {
        const v = (ev.currentTarget as HTMLInputElement).value
        if (!guarda.restaurarSi(ev, (p) => v === p)) control?.escribirOtro(v)
      }}
      bind:elemento={campoOtro}
    />
  {/if}
{/snippet}

<Ventana
  titulo={TITULO[vista]}
  idTitulo="titulo-cierre-bloqueado"
  tamano={vista === 'lista' ? (control ? 'max-w-150' : 'max-w-140') : TAMANO[vista]}
  testid="modal-cierre-bloqueado"
  cerrarDeshabilitado={enviando}
  onkeydown={alTeclear}
  bind:dialogo
  {onCerrar}
>
  {#if control === undefined}
    <Aviso
      tipo="error"
      titulo="Hay un ticket abierto con {plural(productos)}."
      texto="Cobralo, mandalo a espera o cancelalo."
      rol="alert"
      accion={{ texto: 'Ir al ticket', onclick: onCerrar }}
    />
  {:else if vista === 'lista'}
    {#each control.tickets as t (t.ventaId)}
      {#if !t.esCelular}
        <Aviso
          tipo="error"
          titulo="Hay un ticket abierto con {plural(t.productos)}."
          texto="Cobralo, mandalo a espera o cancelalo."
          rol="alert"
          accion={{ texto: 'Ir al ticket', onclick: onCerrar }}
        />
      {:else if estaCobrando(t)}
        <Aviso
          tipo="atencion"
          titulo="«{t.dispositivo}» está cobrando {monto(t)}{conMedio(t)}."
          texto="Esperá a que termine. Si el celular no está, cancelá el cobro."
          rol="alert"
          accion={{ texto: 'Cancelar el cobro', onclick: () => control.abrir(t.ventaId) }}
        />
      {:else}
        <Aviso
          tipo="error"
          titulo="«{t.dispositivo}» tiene una venta a medio hacer por {formatearImpreso(t.totalCentavos)}."
          texto={detalle(t)}
          rol="alert"
          accion={{ texto: 'Cancelar la venta', onclick: () => control.abrir(t.ventaId) }}
        />
      {/if}
    {/each}
  {:else if actual}
    {#if vista === 'cancelar_venta'}
      <p class="m-0 text-control tabular-nums">
        Se {actual.productos === 1 ? 'borra el' : 'borran los'} <b>{plural(actual.productos)} ({formatearImpreso(actual.totalCentavos)})</b> de «{actual.dispositivo}». No
        se puede deshacer.
      </p>
      {@render motivo()}
    {:else if vista === 'cancelar_cobro'}
      <p class="m-0 text-control tabular-nums">
        Se cancelan el cobro{conMedio(actual)} y la venta de «{actual.dispositivo}»: se {actual.productos === 1 ? 'borra el' : 'borran los'}
        <b>{plural(actual.productos)} ({formatearImpreso(actual.totalCentavos)})</b>. No se puede deshacer.
      </p>
      {@render motivo()}
      {#if actual.medio !== 'TRANSFERENCIA'}
        <p class="m-0 text-detalle text-tinta-suave">Antes se le pregunta a Mercado Pago si el pago entró.</p>
      {/if}
    {:else if vista === 'sin_respuesta'}
      {#if control.aviso === null}
        <Aviso tipo="error" titulo="Mercado Pago no contesta." texto="No sabemos si pagó." rol="alert" />
      {:else}
        <Aviso tipo="error" titulo={control.aviso} rol="alert" />
      {/if}
      {@render motivo()}
      <p class="m-0 text-detalle text-tinta-suave">
        Si cancelás igual, se cancelan el cobro y la venta. {control.aviso === null
          ? 'Si el pago entra después, la caja te avisa.'
          : 'La caja te avisa qué revisar.'}
      </p>
    {:else}
      <Aviso tipo="listo" titulo="El pago llegó: la venta quedó cobrada." texto="«{actual.dispositivo}» · {monto(actual)}{conMedio(actual)}." />
    {/if}
    {#if control.error}
      <ErrorCampo como="p">{control.error}</ErrorCampo>
    {/if}
  {/if}

  {#snippet pie()}
    {#if vista === 'lista'}
      <Boton variante="principal" sinFoco onclick={onCerrar}>Volver</Boton>
    {:else if vista === 'pago_llego'}
      <Boton variante="principal" sinFoco onclick={() => control?.seguir()}>Seguir con el cierre</Boton>
    {:else if vista === 'sin_respuesta'}
      <Boton sinFoco disabled={enviando} onclick={volver}>Volver</Boton>
      <span class="flex-1"></span>
      <Boton variante="peligro" disabled={enviando || control?.elegido === null} onclick={() => void control?.cancelarIgual()}>Cancelar igual</Boton>
      <Boton variante="principal" sinFoco disabled={control?.elegido === null} ocupado={enviando} onclick={() => void control?.confirmar()}>
        {enviando ? 'Consultando a Mercado Pago…' : 'Probar de nuevo'}
      </Boton>
    {:else}
      <span class="flex-1"></span>
      <Boton sinFoco disabled={enviando} onclick={volver}>Volver</Boton>
      <Boton variante="peligro-lleno" sinFoco disabled={control?.elegido === null} ocupado={enviando} onclick={() => void control?.confirmar()}>
        {#if vista === 'cancelar_venta'}
          {enviando ? 'Cancelando…' : 'Cancelar la venta'}
        {:else if enviando}
          {actual?.medio === 'TRANSFERENCIA' ? 'Cancelando…' : 'Consultando a Mercado Pago…'}
        {:else}
          Cancelar el cobro y la venta
        {/if}
      </Boton>
    {/if}
  {/snippet}
</Ventana>
