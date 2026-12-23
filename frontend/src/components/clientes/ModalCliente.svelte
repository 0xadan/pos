<script lang="ts">
  // Alta y edición de cliente (L-Alta-edicion-y-baja; RF-21, RF-44, RF-71, RF-86, RN-22). La baja y «Reactivar» van en la
  // ficha. En el alta se propone el límite de fiado por defecto (ADR 0087) y, si no se toca, no se manda. El backend
  // valida igual (DNI, límite, PIN del Cajero).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import type { Cliente, ClienteClientesApi } from '../../lib/clientesApi'
  import { indicacionPlazo, MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { esErrorDePin } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'

  interface Props {
    /** null: alta. */
    cliente: Cliente | null
    clientesApi: ClienteClientesApi
    /** Plazo general en días, para la indicación del campo vacío (null: no se sabe). */
    plazoGeneralDias?: number | null
    /** Se guardó. */
    alGuardar: () => void
    alCerrar: () => void
  }
  let { cliente, clientesApi, plazoGeneralDias = null, alGuardar, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  const editando = cliente
  let nombre = $state(editando?.nombre ?? '')
  let telefono = $state(editando?.telefono ?? '')
  let docNro = $state(editando?.docNro ?? '')
  let limite = $state(editando ? centavosAEntrada(editando.limiteCentavos) : '')
  /** En el alta, sin tocarlo no se manda y el backend pone el de por defecto. */
  let limiteTocado = $state(false)
  let tipoDoc = $state<'DNI' | 'CUIT'>(editando?.docNro?.length === 11 ? 'CUIT' : 'DNI')
  let plazo = $state(editando?.plazoDias != null ? String(editando.plazoDias) : '')
  let errorPlazo = $state<string | null>(null)
  let saldoInicial = $state('')
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let campoNombre = $state<HTMLInputElement>()
  // Un Cajero que cambia el límite de fiado necesita el PIN del Dueño (RN-21): el pedido queda guardado y se reenvía con él.
  let pedidoConPin = $state.raw<((pin: string) => Promise<unknown>) | null>(null)

  function mensaje(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function ejecutar(accion: () => Promise<unknown>, conPin?: (pin: string) => Promise<unknown>): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await accion()
      alGuardar()
    } catch (e) {
      if (conPin !== undefined && e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        pedidoConPin = conPin
        return
      }
      const m = mensaje(e)
      if (m === MENSAJE_PLAZO) errorPlazo = m
      else error = m
    } finally {
      ocupado = false
    }
  }

  /** Importe con separadores mientras se escribe; el «$» va como unidad del campo. */
  const sinSigno = (e: string): string => formatearEntrada(e).replace('$', '')

  function monto(ev: Event): string {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    c.value = sinSigno(e)
    return e
  }

  function guardar(ev?: SubmitEvent): void {
    ev?.preventDefault()
    error = null
    errorPlazo = null
    const n = nombre.trim()
    if (n === '') {
      error = 'Ingresá el nombre del cliente.'
      return
    }
    let limiteCentavos = 0
    if (limite.trim() !== '') {
      const l = parsearCentavos(sinComaFinal(limite))
      if (l === null) {
        error = 'Ingresá un límite de fiado válido.'
        return
      }
      limiteCentavos = l
    }
    const pz = parsearPlazo(plazo)
    if (!pz.ok) {
      errorPlazo = pz.error
      return
    }
    let saldoInicialCentavos = 0
    if (editando === null && saldoInicial.trim() !== '') {
      const s = parsearCentavos(sinComaFinal(saldoInicial))
      if (s === null) {
        error = 'Ingresá un saldo inicial válido.'
        return
      }
      saldoInicialCentavos = s
    }
    const tel = telefono.trim() === '' ? null : telefono.trim()
    const doc = docNro.trim() === '' ? null : docNro.trim()
    const pedido = (pin?: string) =>
      editando === null
        ? clientesApi.crear({ nombre: n, telefono: tel, docNro: doc, ...(limiteTocado ? { limiteCentavos } : {}), saldoInicialCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
        : clientesApi.actualizar(editando.id, { nombre: n, telefono: tel, docNro: doc, limiteCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
    void ejecutar(() => pedido(), (pin) => pedido(pin))
  }

  function alTerminarPin(r: { hecho: boolean; error?: unknown }): void {
    pedidoConPin = null
    if (r.hecho) alGuardar()
    else if (r.error !== undefined) error = mensaje(r.error)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented && pedidoConPin === null) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }

  onMount(() => {
    campoNombre?.focus()
    if (editando !== null) return
    // Sin red o sin valor por defecto el campo queda vacío y no se manda.
    api
      .pedir<{ limite_centavos: number | null }>('GET', '/api/configuracion/fiado/limite')
      .then((r) => {
        if (!limiteTocado && typeof r.limite_centavos === 'number') limite = centavosAEntrada(r.limite_centavos)
      })
      .catch(() => {})
  })
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo (un botón que se deshabilita). -->
<svelte:window onkeydown={alTeclear} />

<Ventana
  titulo={editando === null ? 'Cliente nuevo' : 'Editar cliente'}
  tituloSufijo={operador.estado.nombre ? `${operador.estado.nombre} · ${operador.estado.rol === 'CAJERO' ? 'Cajero' : 'Dueño'}` : ''}
  onCerrar={alCerrar}
  tamano="max-w-150"
  ariaCerrar="Volver a Clientes"
  testid="modal-cliente"
  cerrarDeshabilitado={ocupado}
  escCierra={false}
>
  <form id="form-cliente" class="flex flex-col gap-3" onsubmit={guardar}>
    <Campo id="cli-nombre" rotulo="Nombre" bind:value={nombre} bind:elemento={campoNombre} maxlength={100} />
    <div class="flex gap-2">
      <Campo id="cli-telefono" rotulo="Teléfono (WhatsApp)" bind:value={telefono} inputmode="tel" placeholder="Ej: 11 5555-1234" class="flex-1" />
      <ListaElegir
        rotulo="Documento"
        class="w-27.5 shrink-0"
        bind:value={tipoDoc}
        opciones={[
          { id: 'DNI', nombre: 'DNI' },
          { id: 'CUIT', nombre: 'CUIT' },
        ]}
      />
      <Campo id="cli-doc" rotulo="Número" bind:value={docNro} inputmode="numeric" placeholder={tipoDoc === 'DNI' ? '7 u 8 dígitos' : '11 dígitos'} class="flex-1" />
    </div>
    <div class="flex gap-2">
      <Campo
        id="cli-limite"
        rotulo="Límite de fiado"
        unidad="$"
        value={sinSigno(limite)}
        oninput={(ev) => {
          limiteTocado = true
          limite = monto(ev)
        }}
        inputmode="decimal"
        placeholder="sin tope"
        class="flex-1"
      />
      <Campo
        id="cli-plazo"
        rotulo="Plazo para pagar"
        unidad="días"
        bind:value={plazo}
        inputmode="numeric"
        placeholder={indicacionPlazo(plazoGeneralDias)}
        invalido={errorPlazo !== null}
        aria-describedby={errorPlazo ? 'cli-plazo-error' : undefined}
        class="flex-1"
      />
      {#if editando === null}
        <Campo
          id="cli-saldo-inicial"
          rotulo="Ya debía (saldo inicial)"
          unidad="$"
          value={sinSigno(saldoInicial)}
          oninput={(ev) => (saldoInicial = monto(ev))}
          inputmode="decimal"
          placeholder="0"
          class="flex-1"
        />
      {/if}
    </div>
    {#if errorPlazo}
      <p id="cli-plazo-error" data-testid="cli-plazo-error" role="alert" class="m-0 flex items-center gap-1 text-minimo font-semibold text-error"><Icono nombre="atencion" tamano={13} />{errorPlazo}</p>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">
      Plazo vacío: usa el general{plazoGeneralDias === null ? '' : ` (${plazoGeneralDias} días)`}.{editando === null ? ' El saldo inicial se carga una sola vez, al crear el cliente.' : ''}
    </p>
    {#if operador.estado.rol === 'CAJERO'}
      <p class="m-0 flex items-center gap-2 rounded-control border border-linea bg-fondo px-2.5 py-2 text-detalle text-tinta-suave">
        <Icono nombre="candado" tamano={15} />Cambiar el límite de fiado pide el PIN del Dueño.
      </p>
    {/if}
  </form>
  {#if error}
    <Aviso tipo="error" titulo={error} rol="alert" />
  {/if}

  {#snippet pie()}
    <Boton disabled={ocupado} onclick={alCerrar}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="form-cliente" disabled={ocupado}>{ocupado ? 'Guardando…' : 'Guardar'}</Boton>
  {/snippet}
</Ventana>

{#if pedidoConPin !== null}
  <ModalPIN accion={pedidoConPin} alTerminar={alTerminarPin} motivo={{ para: 'Para cambiar', que: 'el límite de fiado' }} />
{/if}
