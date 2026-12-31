<script lang="ts">
  // Alta y edición de cliente (L-Alta-edicion-y-baja; RF-21, RF-44, RF-71, RF-86, RN-22). La baja y «Reactivar» van en la
  // ficha. En el alta se propone el límite de fiado por defecto (ADR 0087) y, si no se toca, no se manda. El backend
  // valida igual (DNI, límite, PIN del Cajero).
  import { onMount } from 'svelte'
  import { ErrorApi, mensajeError } from '../../lib/api'
  import type { Cliente, ClienteClientesApi } from '../../lib/clientesApi'
  import { MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import { validarDocumento } from '../../lib/cobro'
  import { centavosAEntrada, parsearCentavos, miles } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { esErrorDePin, pinDesdeTexto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'

  interface Props {
    /** null: alta. */
    cliente: Cliente | null
    clientesApi: ClienteClientesApi
    /** Plazo general en días, para la indicación del campo vacío (null: no se sabe). */
    plazoGeneralDias?: number | null
    /** Con el fiado apagado no se carga saldo inicial (409). */
    fiadoHabilitado?: boolean
    /** Se guardó. */
    alGuardar: () => void
    alCerrar: () => void
  }
  let { cliente, clientesApi, plazoGeneralDias = null, fiadoHabilitado = true, alGuardar, alCerrar }: Props = $props()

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
  /** Edición: la deuda inicial vigente; se muestra y se corrige desde la ficha (ADR 0120). */
  let saldoInicial = $state(editando ? centavosAEntrada(editando.deudaInicialCentavos ?? 0) : '')
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let campoNombre = $state<HTMLInputElement>()
  // El error de un dato va debajo de su campo, con el foco ahí; `error` queda para lo que no es de un dato.
  let errorCampo = $state<{ campo: 'nombre' | 'doc' | 'limite' | 'saldo'; mensaje: string } | null>(null)
  let campoDoc = $state<HTMLInputElement>()
  let campoLimite = $state<HTMLInputElement>()
  let campoSaldo = $state<HTMLInputElement>()
  function marcarCampo(campo: 'nombre' | 'doc' | 'limite' | 'saldo', mensaje: string): void {
    errorCampo = { campo, mensaje }
    ;({ nombre: campoNombre, doc: campoDoc, limite: campoLimite, saldo: campoSaldo })[campo]?.focus()
  }
  // Un Cajero que cambia el límite de fiado necesita el PIN del Dueño (RN-21): el campo está a la vista en la ventana.
  let pin = $state('')
  let campoPin = $state<HTMLInputElement>()
  let pidioPin = $state(false)
  const conPin = $derived(operador.estado.rol === 'CAJERO' || pidioPin)

  async function ejecutar(accion: () => Promise<unknown>): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = null
    try {
      await accion()
      alGuardar()
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        pidioPin = true
        error = e.codigo === 'pin_requerido' ? 'Escribí el PIN del Dueño.' : e.message
        pin = ''
        queueMicrotask(() => campoPin?.focus())
        return
      }
      const m = mensajeError(e)
      if (m === MENSAJE_PLAZO) errorPlazo = m
      else error = m
    } finally {
      ocupado = false
    }
  }

  /** DNI con puntos («14.552.871»); lo escrito se guarda sin ellos. */
  const conPuntos = (d: string): string => (tipoDoc === 'DNI' && /^\d{5,8}$/.test(d) ? miles(d) : d)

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
    errorCampo = null
    const n = nombre.trim()
    if (n === '') {
      marcarCampo('nombre', 'Ingresá el nombre del cliente.')
      return
    }
    const doc = docNro.trim() === '' ? null : docNro.trim()
    if (doc?.length === 11 && !validarDocumento(80, doc).valido) {
      marcarCampo('doc', 'El CUIT no es válido: revisá los números.')
      return
    }
    let limiteCentavos = 0
    if (limite.trim() !== '') {
      const l = parsearCentavos(sinComaFinal(limite))
      if (l === null) {
        marcarCampo('limite', 'Ingresá un límite de fiado válido.')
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
        marcarCampo('saldo', 'Ingresá una deuda inicial válida.')
        return
      }
      saldoInicialCentavos = s
    }
    const tel = telefono.trim() === '' ? null : telefono.trim()
    const pedido = (pin?: string) =>
      editando === null
        ? clientesApi.crear({ nombre: n, telefono: tel, docNro: doc, ...(limiteTocado ? { limiteCentavos } : {}), saldoInicialCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
        : clientesApi.actualizar(editando.id, { nombre: n, telefono: tel, docNro: doc, limiteCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
    void ejecutar(() => pedido(pin === '' ? undefined : pin))
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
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
  tituloSufijo={editando?.nombre ?? ''}
  onCerrar={alCerrar}
  tamano="max-w-150"
  ariaCerrar="Volver a Clientes"
  testid="modal-cliente"
  cerrarDeshabilitado={ocupado}
  escCierra={false}
>
  <form id="form-cliente" class="flex flex-col gap-3" onsubmit={guardar}>
    <Campo id="cli-nombre" rotulo="Nombre" bind:value={nombre} bind:elemento={campoNombre} maxlength={100} error={errorCampo?.campo === 'nombre' ? errorCampo.mensaje : null} />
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
      <Campo id="cli-doc" rotulo="Número" value={conPuntos(docNro)} oninput={(ev) => {
        const c = ev.currentTarget as HTMLInputElement
        docNro = c.value.replace(/[.\s]/g, '')
        c.value = conPuntos(docNro)
      }} inputmode="numeric" placeholder={tipoDoc === 'DNI' ? '7 u 8 dígitos' : '11 dígitos'} bind:elemento={campoDoc} error={errorCampo?.campo === 'doc' ? errorCampo.mensaje : null} class="flex-1" />
    </div>
    <div class="flex gap-2">
      <Campo
        id="cli-limite"
        rotulo="Límite de fiado"
        unidad="$"
        importe
        value={sinSigno(limite)}
        oninput={(ev) => {
          limiteTocado = true
          limite = monto(ev)
        }}
        inputmode="decimal"
        placeholder="sin tope"
        bind:elemento={campoLimite}
        error={errorCampo?.campo === 'limite' ? errorCampo.mensaje : null}
        class="flex-1"
      />
      <Campo
        id="cli-plazo"
        rotulo="Plazo para pagar"
        unidad="días"
        bind:value={plazo}
        inputmode="numeric"
        invalido={errorPlazo !== null}
        aria-describedby={errorPlazo ? 'cli-plazo-error' : undefined}
        class="flex-1"
      />
        <Campo
          id="cli-saldo-inicial"
          rotulo="Ya debía (deuda inicial)"
          bind:elemento={campoSaldo}
          error={errorCampo?.campo === 'saldo' ? errorCampo.mensaje : null}
          unidad="$"
          importe
          value={sinSigno(saldoInicial)}
          oninput={(ev) => (saldoInicial = monto(ev))}
          disabled={editando !== null || !fiadoHabilitado}
          inputmode="decimal"
          placeholder="0"
          class="flex-1"
        />
    </div>
    {#if errorPlazo}
      <ErrorCampo como="p" id="cli-plazo-error" data-testid="cli-plazo-error">{errorPlazo}</ErrorCampo>
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">
      Plazo vacío: usa el general{plazoGeneralDias === null ? '' : ` (${plazoGeneralDias} días)`}.{editando === null ? '' : ' La deuda inicial se corrige desde la ficha del cliente.'}
    </p>
    {#if conPin}
      <div class="flex min-h-13 items-center gap-2 rounded-control border border-linea bg-fondo px-2.5 py-2 text-detalle text-tinta-suave">
        <Icono nombre="candado" tamano={15} /><span class="min-w-0 flex-1">Cambiar el límite de fiado pide el PIN del Dueño.</span>
        <CampoPin bind:value={pin} bind:elemento={campoPin} data-testid="cli-pin" oninput={(ev) => (pin = (ev.currentTarget.value = pinDesdeTexto(ev.currentTarget.value)))} />
      </div>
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

