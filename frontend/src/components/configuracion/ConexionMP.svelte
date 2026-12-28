<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  // Conectar una cuenta con Mercado Pago y elegir la caja del QR (RF-07, RN-21; lámina H-Conectar-Mercado-Pago).
  // Dos pasos: la clave (con el PIN en la misma ventana) y la caja (radios; el PIN lo pide al guardar). El campo de la
  // clave no se enlaza al estado: se lee al enviar y se vacía al conectar bien o al cerrar (RNF-04); el PIN tampoco queda.
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import type { CuentaCobro } from '../../lib/cuentasApi'
  import { textosAvisos, type CajaMP, type crearClienteMP, type SucursalMP } from '../../lib/cuentasMP'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Circulos from '../base/Circulos.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import Cargando from '../base/Cargando.svelte'

  let {
    mp,
    cuenta,
    recargar,
    pedirPin,
    onCerrar,
    aviso = '',
    paso: pasoInicial,
    alConectar,
  }: {
    mp: ReturnType<typeof crearClienteMP>
    cuenta: CuentaCobro
    recargar: () => Promise<void>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
    /** Por defecto: la clave si no está conectada, la caja si ya lo está. */
    paso?: 'clave' | 'caja'
    /** Se conectó: los avisos del backend («el CUIT no coincide»…). */
    alConectar?: (avisos: string[]) => void
  } = $props()

  let paso = $state(untrack(() => pasoInicial ?? (cuenta.tieneToken ? 'caja' : 'clave')))
  let campo = $state<HTMLInputElement>()
  let pin = $state('')
  let campoPin = $state<HTMLInputElement>()
  let ocupado = $state(false)
  let cargando = $state(false)
  let error = $state('')
  // Si el sistema rechaza la clave por ser de otro CUIT, se dice de cuál es la de esta cuenta.
  let otroCuit = $state(false)
  let avisos = $state<string[]>([])
  let sucursales = $state<SucursalMP[]>([])
  let cajas = $state<CajaMP[]>([])
  let caja = $state(untrack(() => cuenta.mpExternalPosId ?? ''))

  const opciones = $derived(
    cajas.map((c) => ({ id: c.externalId, nombre: c.nombre, detalle: sucursales.find((s) => s.id === c.sucursalId)?.nombre ?? '' })),
  )

  async function cargarCajas(): Promise<void> {
    cargando = true
    error = ''
    try {
      ;[sucursales, cajas] = await Promise.all([mp.sucursales(cuenta.id), mp.cajas(cuenta.id)])
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    if (paso === 'caja') void cargarCajas()
    return () => {
      if (campo) campo.value = ''
      pin = ''
    }
  })

  async function conectar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado || !campo) return
    error = ''
    otroCuit = false
    const token = campo.value.trim()
    if (token === '') {
      campo.value = ''
      error = 'Pegá la clave de Mercado Pago.'
      return
    }
    if (pin === '' && !pinDirecto(operador.operador)) {
      error = 'Ingresá el PIN del Dueño.'
      return
    }
    ocupado = true
    try {
      const r = await mp.conectar(cuenta.id, token, pin)
      campo.value = ''
      pin = ''
      await recargar()
      avisos = r.avisos
      alConectar?.(r.avisos)
      if (cuenta.admiteQr) {
        paso = 'caja'
        await cargarCajas()
      } else if (r.avisos.length === 0) onCerrar()
      else paso = 'caja'
    } catch (e) {
      pin = ''
      // El PIN mal no borra la clave: queda para reintentar.
      if (e instanceof ErrorApi && e.codigo === 'pin_requerido') await operador.alPinRequerido()
      otroCuit = e instanceof ErrorApi && e.codigo === 'cuit_distinto'
      error = mensajeDe(e)
    } finally {
      ocupado = false
      await tick()
      // El campo deshabilitado pierde el foco: sin devolverlo, Esc no cierra la ventana.
      if (error) (campoPin ?? campo)?.focus()
    }
  }

  // Si Mercado Pago rechaza la clave pero el PIN era bueno, el Dueño quedó verificado (ADR 0133): el campo del PIN
  // se va de la ventana. Si tenía el foco, pasa a la clave: sin foco adentro, Esc no cierra la ventana.
  $effect(() => {
    if (paso !== 'clave' || !pinDirecto(operador.operador)) return
    void tick().then(() => {
      if (document.activeElement === null || document.activeElement === document.body) campo?.focus()
    })
  })

  async function usarCaja(): Promise<void> {
    const elegida = cajas.find((c) => c.externalId === caja)
    if (ocupado || !elegida) return
    error = ''
    ocupado = true
    try {
      if (
        !(await pedirPin(async (p) => {
          await mp.elegirCaja(cuenta.id, elegida.sucursalId, elegida.externalId, p)
        }))
      )
        return
      await recargar()
      onCerrar()
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#if paso === 'clave'}
  <Ventana titulo="Conectar con Mercado Pago" tamano="max-w-168.5" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
    <form id="form-token-mp" class="flex flex-col gap-3" onsubmit={conectar}>
      <p class="m-0">Pegá la clave de la cuenta <b>{cuenta.nombre}</b>.</p>
      <Campo rotulo="Clave de Mercado Pago (Access Token)" ayuda="La encontrás en Mercado Pago › Tu negocio › Configuración › Credenciales. Se guarda cifrada.">
        {#snippet children({ id, describe })}
          <input {id} bind:this={campo} data-foco-inicial class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 text-texto font-medium outline-none" type="password" autocomplete="off" aria-describedby={describe} />
        {/snippet}
      </Campo>
      {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} texto={otroCuit ? `Esta cuenta factura con ${cuitConGuiones(cuenta.cuit)}. Usá la clave de esa cuenta de Mercado Pago.` : ''} rol="alert" />{/if}
      {#if !pinDirecto(operador.operador)}<PinEnVentana bind:value={pin} bind:elemento={campoPin} disabled={ocupado} />{/if}
    </form>
    {#snippet pie()}
      <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
      <Boton type="submit" form="form-token-mp" variante="principal" icono="listo" {ocupado} aria-label="Conectar · PIN">{ocupado ? 'Conectando…' : 'Conectar'}</Boton>
    {/snippet}
  </Ventana>
{:else}
  <Ventana titulo="Elegir la caja del QR" tamano="max-w-137" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
    {#if avisos.length > 0}
      <div data-testid="avisos-mp" class="flex flex-col gap-2">
        {#each textosAvisos(avisos) as texto (texto)}<Aviso tipo="atencion" titulo={texto} />{/each}
      </div>
    {/if}
    <p class="m-0 text-control text-tinta-suave">Es el QR impreso que tenés en el mostrador.</p>
    {#if cargando}
      <Cargando class="text-control" role="status" />
    {:else}
      <Circulos {opciones} elegido={caja || null} onElegir={(id) => (caja = id)} rotulo="Caja del QR" rotuloOculto />
    {/if}
    {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} rol="alert" />{/if}
    <Aviso tipo="info" titulo="¿No aparece?" texto="Creala en Mercado Pago › Tu negocio › Cajas y volvé a tocar «Actualizar»." accion={{ texto: 'Actualizar', onclick: () => void cargarCajas() }} />
    {#snippet pie()}
      <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
      <Boton variante="principal" icono="listo" {ocupado} disabled={cargando || !cajas.some((c) => c.externalId === caja)} onclick={() => void usarCaja()}>{ocupado ? 'Guardando…' : 'Usar esta caja'}</Boton>
    {/snippet}
  </Ventana>
{/if}
