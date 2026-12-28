<script lang="ts">
  // Fiado (lienzo K-Fiado): el cliente con «Cambiar cliente», debe hoy / esta compra / queda en la cuenta, el aviso si
  // pasa su límite y, en el paso del PIN (RN-21), el campo en la misma ventana. Las cifras salen de lib/cifrasFiado
  // (mismo «supera» que la validación); el backend valida igual.
  import { cifrasFiado } from '../../lib/cifrasFiado'
  import type { Snippet } from 'svelte'
  import { formatearPantalla } from '../../lib/dinero'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import Icono from '../base/Icono.svelte'
  import { tomarCambiarClienteFiado } from './contextoFiado'
  import { fechaDM } from '../../lib/fechaAR'

  interface Props {
    cliente: { nombre: string; saldoCentavos: number; limiteCentavos: number } | null
    /** Monto fiado del tramo en centavos (null si el campo todavía no es válido). */
    montoCentavos: number | null
    enviando: boolean
    /** El Dueño ya está verificado: pasar el límite no pide PIN. */
    sinPin?: boolean
    /** Paso del PIN: se muestra el campo. */
    pin?: { texto: string; elemento?: HTMLInputElement; error?: string | null; onInput: (ev: Event) => void } | null
    campoPin?: HTMLInputElement
    /** RF-86: fecha de la deuda más vieja del cliente (ISO); null si no debe o no se pudo leer. */
    debeDesde?: string | null
    /** Tecla de asignar cliente. */
    tecla: string
    monto: Snippet
    /** En el paso del PIN, sale de él antes de cambiar de cliente. */
    onCambiarCliente?: () => void
  }
  let { cliente, montoCentavos, enviando, sinPin = false, pin = null, campoPin = $bindable(), debeDesde = null, tecla, monto, onCambiarCliente }: Props = $props()

  const cifras = $derived(cliente === null ? null : cifrasFiado(cliente, montoCentavos ?? 0))
  const cambiarCliente = tomarCambiarClienteFiado()
  const desde = $derived(debeDesde === null || Number.isNaN(Date.parse(debeDesde)) ? null : fechaDM(new Date(debeDesde)))
</script>

<div class="flex flex-col gap-3" data-testid="cobro-fiado">
  {#if cliente && cifras}
    <div class="flex items-end gap-3">
    <div class="shrink-0">{@render monto()}</div>
    <div class="flex h-11.5 min-w-0 flex-1 items-center gap-2.5 rounded-control border border-linea px-3" data-testid="cobro-fiado-cliente">
      <Icono nombre="usuario" tamano={20} />
      <span class="min-w-0 flex-1">
        <b class="block truncate text-texto leading-tight">{cliente.nombre}</b>
        <span class="text-detalle text-tinta-suave">{cifras.sinTope ? 'Sin tope' : `Límite ${formatearPantalla(cliente.limiteCentavos)}`}{desde && cliente.saldoCentavos > 0 ? ` · debe desde el ${desde}` : ''}</span>
      </span>
      {#if cambiarCliente}
        <Boton
          tamano="chico"
          sinFoco
          disabled={enviando}
          onclick={() => {
            onCambiarCliente?.()
            cambiarCliente()
          }}>Cambiar cliente</Boton
        >
      {/if}
    </div>
    </div>

    <dl class="m-0 rounded-control border border-linea">
      <div class="flex h-9 items-center px-3 border-b border-linea-renglon">
        <dt class="flex-1">Debe hoy</dt>
        <dd class="m-0 font-bold" data-testid="cobro-fiado-debe-hoy">{formatearPantalla(cifras.debeHoyCentavos)}</dd>
      </div>
      <div class="flex h-9 items-center px-3 border-b border-linea-renglon">
        <dt class="flex-1">Esta compra</dt>
        <dd class="m-0 font-bold" data-testid="cobro-fiado-esta-compra">{formatearPantalla(cifras.estaCompraCentavos)}</dd>
      </div>
      <div class="flex h-11 items-center px-3">
        <dt class="flex-1 font-bold">Queda en la cuenta</dt>
        <dd class="m-0 flex items-center gap-1.5 {cifras.supera ? 'text-error' : ''}">
          {#if cifras.supera}<Icono nombre="atencion" tamano={15} />{/if}
          <b class="text-pantalla" data-testid="cobro-fiado-va-a-deber">{formatearPantalla(cifras.vaADeberCentavos)}</b>
        </dd>
      </div>
    </dl>
  {:else}
    <Aviso tipo="atencion" testid="cobro-fiado-sin-cliente" titulo="¿A la cuenta de quién va?">
      {#snippet acciones()}
        {#if cambiarCliente}
          <Boton icono="usuario" sinFoco disabled={enviando} atajo={tecla} onclick={() => cambiarCliente()}>Elegir cliente</Boton>
        {/if}
      {/snippet}
    </Aviso>
  {/if}

  {#if cifras?.supera}
    <Aviso tipo="atencion" testid="cobro-alerta-limite">
      <b>Pasa su límite por {formatearPantalla(cifras.vaADeberCentavos - (cliente?.limiteCentavos ?? 0))}.</b>
      <span class="text-tinta-suave">{sinPin ? 'Se puede anotar igual.' : 'Se puede anotar igual con el PIN del Dueño.'}</span>
      {#snippet acciones()}
        {#if pin !== null}
          <span class="flex flex-col gap-0.75" data-testid="cobro-pin">
            <label class="text-minimo font-semibold text-tinta-suave" for="cobro-pin-input">PIN del Dueño</label>
            <CampoPin id="cobro-pin-input" bind:elemento={campoPin} value={pin.texto} oninput={pin.onInput} />
            {#if pin.error}<ErrorCampo>{pin.error}</ErrorCampo>{/if}
          </span>
        {/if}
      {/snippet}
    </Aviso>
  {:else if cifras && cifras.leQuedanCentavos !== null}
    <p class="m-0 flex items-center gap-2 text-control text-listo" data-testid="cobro-fiado-dentro">
      <Icono nombre="listo" tamano={16} /><span><b>Dentro del límite.</b> Le quedan {formatearPantalla(cifras.leQuedanCentavos)}.</span>
    </p>
  {:else if cifras?.sinTope}
    <p class="m-0 text-control text-tinta-suave" data-testid="cobro-fiado-sin-tope"><b>Sin tope</b> de fiado para este cliente.</p>
  {/if}
</div>
