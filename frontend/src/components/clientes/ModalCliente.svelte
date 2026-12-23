<script lang="ts">
  // Alta y edición de cliente en un modal (T-DIS-06 carril B; bocetos ClienteNuevo y ClienteEditar, 760×520; base
  // lienzo Cliente). RF-21, RF-44, RN-22. La ✕ y Esc hacen lo que hacía «Cancelar»; «Dar de baja» y «Reactivar» pasan
  // de la fila a este modal (3.9). El backend valida igual (baja con saldo, DNI, límite).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../../lib/api'
  import type { Cliente, ClienteClientesApi } from '../../lib/clientesApi'
  import { indicacionPlazo, MENSAJE_PLAZO, parsearPlazo } from '../../lib/clientesVista'
  import { centavosAEntrada, parsearCentavos } from '../../lib/dinero'
  import { entradaDesdeTexto, formatearEntrada, sinComaFinal } from '../../lib/montoEntrada'
  import { esErrorDePin } from '../../lib/ventanaPin'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    /** null: alta. */
    cliente: Cliente | null
    clientesApi: ClienteClientesApi
    /** Plazo general en días, para la indicación del campo vacío (null: no se sabe). */
    plazoGeneralDias?: number | null
    /** Se guardó, se dio de baja o se reactivó. */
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
  let plazo = $state(editando?.plazoDias != null ? String(editando.plazoDias) : '')
  let errorPlazo = $state<string | null>(null)
  let saldoInicial = $state('')
  let error = $state<string | null>(null)
  let ocupado = $state(false)
  let confirmandoBaja = $state(false)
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

  /** Importe con formato mientras se escribe («$30.000»), como el boceto. */
  function monto(ev: Event): string {
    const c = ev.currentTarget as HTMLInputElement
    const e = entradaDesdeTexto(c.value)
    c.value = formatearEntrada(e)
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
        ? clientesApi.crear({ nombre: n, telefono: tel, docNro: doc, limiteCentavos, saldoInicialCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
        : clientesApi.actualizar(editando.id, { nombre: n, telefono: tel, docNro: doc, limiteCentavos, plazoDias: pz.valor, ...(pin !== undefined ? { pin } : {}) })
    void ejecutar(() => pedido(), (pin) => pedido(pin))
  }

  function alTerminarPin(r: { hecho: boolean; error?: unknown }): void {
    pedidoConPin = null
    if (r.hecho) alGuardar()
    else if (r.error !== undefined) error = mensaje(r.error)
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented && pedidoConPin === null && !confirmandoBaja) {
      ev.preventDefault()
      if (!ocupado) alCerrar()
    }
  }

  onMount(() => campoNombre?.focus())

  const CAMPO = 'campo-chico h-[2.8em]'
</script>

<!-- Esc en la ventana: el foco puede quedar fuera del diálogo (un botón que se deshabilita). -->
<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo={editando === null ? 'Nuevo cliente' : 'Editar cliente'}
  onCerrar={alCerrar}
  tamano="h-[32.5em] max-w-[47.5em]"
  ariaCerrar="Volver a Clientes"
  testid="modal-cliente"
  cerrarDeshabilitado={ocupado}
  alinearPie="libre"
>
  <form id="form-cliente" class="grid grid-cols-2 gap-[0.875em]" onsubmit={guardar}>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="cli-nombre">Nombre</label>
      <input id="cli-nombre" bind:this={campoNombre} bind:value={nombre} class={CAMPO} type="text" autocomplete="off" maxlength="100" />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="cli-telefono">Teléfono</label>
      <input id="cli-telefono" bind:value={telefono} class={CAMPO} type="text" inputmode="tel" autocomplete="off" placeholder="Ej: 11 5555-1234" />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="cli-doc">DNI / CUIT</label>
      <input id="cli-doc" bind:value={docNro} class={CAMPO} type="text" inputmode="numeric" autocomplete="off" placeholder="7, 8 u 11 dígitos" />
    </div>
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="cli-limite">Límite de fiado</label>
      <input id="cli-limite" value={formatearEntrada(limite)} oninput={(ev) => (limite = monto(ev))} class="{CAMPO} text-right" type="text" inputmode="decimal" autocomplete="off" placeholder="0 (sin tope)" />
    </div>
    {#if editando === null}
      <div class="flex min-w-0 flex-col">
        <label class="etiqueta-campo" for="cli-saldo-inicial">Saldo inicial</label>
        <input id="cli-saldo-inicial" value={formatearEntrada(saldoInicial)} oninput={(ev) => (saldoInicial = monto(ev))} class="{CAMPO} text-right" type="text" inputmode="decimal" autocomplete="off" placeholder="0" />
      </div>
    {/if}
    <div class="flex min-w-0 flex-col">
      <label class="etiqueta-campo" for="cli-plazo">Plazo de pago (días)</label>
      <input
        id="cli-plazo"
        bind:value={plazo}
        class="{CAMPO} text-right {errorPlazo ? 'border-2! border-error!' : ''}"
        type="text"
        inputmode="numeric"
        autocomplete="off"
        placeholder={indicacionPlazo(plazoGeneralDias)}
        aria-invalid={errorPlazo ? 'true' : undefined}
        aria-describedby={errorPlazo ? 'cli-plazo-error' : undefined}
      />
    </div>
    {#if errorPlazo}
      <p id="cli-plazo-error" data-testid="cli-plazo-error" role="alert" class="col-span-2 -mt-[0.375em] text-[0.875em] font-semibold text-error">✕ {errorPlazo}</p>
    {/if}
  </form>
  {#if error}
    <p class="text-[0.9375em] font-semibold text-error" role="alert">✕ {error}</p>
  {/if}

  {#snippet pie()}
    {#if editando !== null}
      {#if editando.activo}
        <button type="button" class="boton-peligro-claro" disabled={ocupado} data-testid="cliente-dar-de-baja" onclick={() => (confirmandoBaja = true)}>Dar de baja</button>
      {:else}
        <button type="button" class="boton-secundario" disabled={ocupado} onclick={() => void ejecutar(() => clientesApi.reactivar(editando.id))}>Reactivar</button>
      {/if}
    {/if}
    <span class="flex-1"></span>
    <button type="submit" form="form-cliente" class="boton-primario" disabled={ocupado}>{ocupado ? 'Guardando…' : 'Guardar cliente'}</button>
  {/snippet}
</MarcoModal>

{#if confirmandoBaja && editando !== null}
  <ModalConfirmarSimple
    capa="encima"
    titulo="¿Dar de baja a este cliente?"
    texto={editando.nombre}
    detalle="Deja de aparecer en la caja. Después lo podés reactivar."
    verbo="Dar de baja"
    peligro
    {ocupado}
    testid="modal-baja-cliente"
    alCerrar={() => (confirmandoBaja = false)}
    alConfirmar={() => {
      confirmandoBaja = false
      void ejecutar(() => clientesApi.darDeBaja(editando.id))
    }}
  />
{/if}

{#if pedidoConPin !== null}
  <ModalPIN accion={pedidoConPin} alTerminar={alTerminarPin} motivo={{ para: 'Para cambiar', que: 'el límite de fiado' }} />
{/if}
