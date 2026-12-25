<script lang="ts">
  // «Anular cobro» (propuesta 0122, ADR 0126; RF-21, RN-21, RN-22): un cobro de cuenta mal cargado se anula entero, con
  // motivo y PIN del Dueño. Antes dice cuánto va a deber y de qué caja se descuenta; con la factura sin anular no deja y
  // ofrece la nota de crédito. Al terminar ofrece cargarlo de nuevo. La clave de la solicitud vive mientras los datos no
  // cambien: repetir un envío sin respuesta no anula dos veces. El lector se ignora (RN-15).
  import { onMount, tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { crearAudioWeb } from '../../lib/audio'
  import type { Cliente, ClienteClientesApi, FacturaCobroCC, MovimientoCC, ResultadoAnulacionCC } from '../../lib/clientesApi'
  import {
    MAX_MOTIVO_ANULACION,
    MOTIVOS_ANULACION,
    avisosAnulacion,
    fechaHoraCorta,
    nombreMedioCC,
    resumenAnulacion,
    textoBloqueoAnulacion,
    validarMotivoAnulacion,
    type MotivoAnulacion,
  } from '../../lib/clientesVista'
  import { MENSAJE_SIN_TURNO_ANULAR } from '../../lib/cobroCuentaVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { crearPinInline } from '../pendientes/pinInline.svelte'
  import { mensajeError } from './errores'

  interface Props {
    cliente: Cliente
    /** El cobro que se anula. */
    cobro: MovimientoCC
    clientesApi: ClienteClientesApi
    /** La cuenta cambió o pudo cambiar: se vuelve a leer. */
    alReleer: () => Promise<void>
    alHacerNota: (f: FacturaCobroCC) => void
    /** Cargarlo de nuevo con el monto anterior: al mismo cliente o a otro. */
    alCobrarDeNuevo: (montoCentavos: number, aOtro: boolean) => void
    alCerrar: () => void
  }
  let { cliente, cobro, clientesApi, alReleer, alHacerNota, alCobrarDeNuevo, alCerrar }: Props = $props()

  // Con estos la cuenta ya no es la que se ve.
  const CAMBIO_LA_CUENTA = new Set(['cobro_anulado', 'clave_repetida'])

  const audio = crearAudioWeb()
  const pin = crearPinInline()
  // svelte-ignore state_referenced_locally
  let codigoBloqueo = $state(cobro.bloqueoAnulacion ?? null)
  let elegido = $state<MotivoAnulacion | null>(null)
  let escrito = $state('')
  let error = $state<{ campo: 'motivo' | 'general'; mensaje: string } | null>(null)
  let hecho = $state.raw<ResultadoAnulacionCC | null>(null)
  let clave = crypto.randomUUID()
  /** Un envío quedó sin respuesta: pudo haberse guardado. */
  let incierto = false
  let campoMotivo: HTMLInputElement | undefined = $state()
  let campoPin: HTMLInputElement | undefined = $state()
  let zonaMotivo: HTMLDivElement | undefined = $state()
  let botonDeNuevo: HTMLElement | undefined = $state()
  let botonOtro: HTMLElement | undefined = $state()

  const monto = $derived(Math.abs(cobro.montoCentavos))
  const bloqueo = $derived(textoBloqueoAnulacion(codigoBloqueo))
  const facturaParaNota = $derived(codigoBloqueo === 'requiere_nota_credito' && cobro.factura?.comprobanteId ? cobro.factura : null)
  // Si ya no debe nada no hay qué cobrarle.
  const debeTodavia = $derived(hecho !== null && hecho.saldoActualCentavos > 0)

  const aOtroPrimero = $derived(elegido === 'cliente' || !debeTodavia)

  const guarda = crearGuardaRafaga<string>({
    capturar: () => escrito,
    aplicar: (p) => (escrito = p),
    esDeRafaga,
  })

  const enfocarMotivo = (): void => {
    if (elegido === 'otro') campoMotivo?.focus()
    else zonaMotivo?.querySelector('button')?.focus()
  }

  /** Otros datos = otra solicitud. */
  function cambio(): void {
    clave = crypto.randomUUID()
    error = null
  }

  async function confirmar(): Promise<void> {
    if (pin.enviando || hecho !== null || bloqueo !== null || cobro.pagoId == null) return
    const v = validarMotivoAnulacion(elegido, escrito)
    if (!v.ok) {
      audio.error()
      error = { campo: 'motivo', mensaje: v.error }
      enfocarMotivo()
      return
    }
    error = null
    const pagoId = cobro.pagoId
    let res: ResultadoAnulacionCC | null = null
    const r = await pin.enviar(async (p) => {
      res = await clientesApi.anularCobroCC(cliente.id, pagoId, { motivo: v.motivo, claveSolicitud: clave, pin: p })
    })
    if (r === null) {
      if (pin.error) audio.error()
      await tick()
      campoPin?.focus()
      return
    }
    if (r.hecho) {
      hecho = res
      void alReleer()
      await tick()
      // El segundo paso que corresponde al motivo queda a un Enter.
      ;(aOtroPrimero ? botonOtro : botonDeNuevo)?.focus()
      return
    }
    audio.error()
    const codigo = r.error instanceof ErrorApi ? r.error.codigo : ''
    if (textoBloqueoAnulacion(codigo) !== null) {
      // La factura cambió desde que se abrió la ficha.
      codigoBloqueo = codigo
      await alReleer()
      return
    }
    error = { campo: 'general', mensaje: codigo === 'sin_turno' ? MENSAJE_SIN_TURNO_ANULAR : mensajeError(r.error) }
    if (codigo === 'sin_conexion') incierto = true
    if (CAMBIO_LA_CUENTA.has(codigo)) {
      clave = crypto.randomUUID()
      pin.pin = ''
      await alReleer()
    }
  }

  function cerrar(): void {
    if (incierto && hecho === null) void alReleer()
    alCerrar()
  }

  onMount(() => {
    if (bloqueo === null) void tick().then(enfocarMotivo)
  })
</script>

{#snippet aOtro()}
  <Boton variante={aOtroPrimero ? 'principal' : 'secundario'} class="shrink-0" bind:elemento={botonOtro} data-testid="cobrar-a-otro" onclick={() => alCobrarDeNuevo(monto, true)}>Cobrarle a otro cliente</Boton>
{/snippet}
{#snippet deNuevo()}
  {#if debeTodavia}
    <Boton variante={aOtroPrimero ? 'secundario' : 'principal'} class="min-w-0" bind:elemento={botonDeNuevo} data-testid="cobrar-de-nuevo" onclick={() => alCobrarDeNuevo(monto, false)}><span class="truncate">Cobrar de nuevo a {cliente.nombre}</span></Boton>
  {/if}
{/snippet}

<Ventana
  titulo={hecho ? 'Cobro anulado' : 'Anular cobro'}
  tituloSufijo={cliente.nombre}
  onCerrar={cerrar}
  cerrarDeshabilitado={pin.enviando}
  ariaCerrar="Volver a la cuenta"
  tamano={hecho ? 'max-w-160' : 'max-w-130'}
  testid="modal-anular-cobro"
  onkeydown={(ev) => {
    guarda.alTeclear(ev)
    if (ev.key === 'Enter' && ev.target instanceof HTMLInputElement && !ev.defaultPrevented && !esDeRafaga(ev)) {
      ev.preventDefault()
      void confirmar()
    }
  }}
>
  {#if hecho}
    <Aviso
      tipo="listo"
      titulo="Se anuló el cobro de {formatearPantalla(hecho.montoCentavos)}."
      texto="{cliente.nombre} {hecho.saldoActualCentavos < 0 ? 'tiene a favor' : 'debe'} {formatearPantalla(Math.abs(hecho.saldoActualCentavos))}."
      testid="cobro-anulado-listo"
    />
    <p class="m-0 text-control">Si la plata entró, cargala de nuevo como corresponde.</p>
  {:else}
    <dl class="m-0 rounded-control border border-linea text-control tabular-nums" data-testid="resumen-anulacion">
      <div class="flex justify-between gap-2 border-b border-linea-renglon px-3 py-1.5">
        <dt class="min-w-0 truncate">Cobro del {fechaHoraCorta(cobro.fechaHora)}{cobro.medio ? ` · ${nombreMedioCC(cobro.medio)}` : ''}</dt>
        <dd class="m-0 font-bold">{formatearPantalla(monto)}</dd>
      </div>
      {#each resumenAnulacion(cliente.saldoCentavos, monto) as [rotulo, importe], i (rotulo)}
        <div class="flex justify-between gap-2 px-3 py-1.5 {i === 0 ? 'border-b border-linea-renglon' : 'font-bold'}">
          <dt>{rotulo}</dt>
          <dd class="m-0 font-bold">{importe}</dd>
        </div>
      {/each}
    </dl>
    {#if bloqueo}
      <Aviso tipo="atencion" titulo={bloqueo.texto} texto={bloqueo.detalle} rol="alert" testid="anular-bloqueo" />
    {:else}
      <div bind:this={zonaMotivo}>
        <div class="mb-0.75 text-minimo font-semibold text-tinta-suave">¿Por qué?</div>
        <FilaBotones
          etiqueta="¿Por qué?"
          testid="anular-motivo"
          opciones={MOTIVOS_ANULACION}
          {elegido}
          onElegir={(m) => {
            elegido = m
            cambio()
            if (m === 'otro') void tick().then(() => campoMotivo?.focus())
          }}
          deshabilitado={pin.enviando}
          estirar
          class="[&>button]:flex-auto"
        />
      </div>
      {#if elegido === 'otro'}
        <Campo
          rotulo="Motivo"
          maxlength={MAX_MOTIVO_ANULACION}
          value={escrito}
          bind:elemento={campoMotivo}
          readonly={pin.enviando}
          error={error?.campo === 'motivo' ? error.mensaje : null}
          oninput={(ev) => {
            const v = (ev.currentTarget as HTMLInputElement).value
            if (guarda.restaurarSi(ev, (p) => v === p)) return
            escrito = v
            cambio()
          }}
        />
      {:else if error?.campo === 'motivo'}
        <Aviso tipo="error" titulo={error.mensaje} rol="alert" />
      {/if}
      {#each avisosAnulacion(cobro) as a (a.titulo)}
        <Aviso tipo={a.tono} titulo={a.titulo} texto={a.texto} testid="anular-aviso" />
      {/each}
      {#if error?.campo === 'general'}
        <Aviso tipo="error" titulo={error.mensaje} rol="alert" />
      {/if}
      {#if !pin.oculto}
        <PinEnVentana bind:value={pin.pin} bind:elemento={campoPin} error={pin.error} disabled={pin.enviando || pin.bloqueado} />
      {/if}
    {/if}
  {/if}
  {#snippet pie()}
    {#if hecho}
      <Boton data-testid="anular-cerrar" onclick={cerrar}>Cerrar</Boton>
      <!-- El que corresponde al motivo va último y en azul. -->
      {#if aOtroPrimero}
        {@render deNuevo()}
        {@render aOtro()}
      {:else}
        {@render aOtro()}
        {@render deNuevo()}
      {/if}
    {:else if bloqueo}
      <Boton onclick={cerrar} data-foco-inicial>Volver</Boton>
      {#if facturaParaNota}
        <Boton variante="principal" data-testid="anular-hacer-nota" onclick={() => alHacerNota(facturaParaNota)}>Hacer la nota de crédito</Boton>
      {:else if bloqueo.enFacturas}
        <Boton variante="principal" href={hrefGestion('facturacion-pendiente')} data-testid="anular-ir-facturas">Ir a Facturas</Boton>
      {/if}
    {:else}
      <Boton disabled={pin.enviando} onclick={cerrar}>Cancelar</Boton>
      <Boton variante="peligro" data-testid="anular-confirmar" disabled={pin.enviando || pin.bloqueado} onclick={() => void confirmar()}>{pin.enviando ? 'Anulando…' : `Anular el cobro de ${formatearPantalla(monto)}`}</Boton>
    {/if}
  {/snippet}
</Ventana>
