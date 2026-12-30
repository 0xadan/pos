<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { operador } from '../../stores/operador.svelte'
  // Alta de un cajero o un encargado (T-PC4-02, T-AND1-04; RN-21, RF-26, RF-32; lámina H-Usuario-nuevo-encargado). «Repetí el PIN» lo valida la
  // pantalla (la API recibe un solo PIN). El PIN del Dueño puede escribirse acá; vacío, con el Dueño verificado no hace
  // falta y, si el backend igual lo pide, `pedirPin` abre la ventana. 409 `nombre_repetido` va bajo Nombre.
  import { ErrorApi } from '../../lib/api'
  import { pinsIguales, textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador } from '../../lib/operadorApi'
  import { esErrorDePin, pinDesdeTexto, pinDirecto } from '../../lib/ventanaPin'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Aviso from '../base/Aviso.svelte'
  import ElegirOpcion from '../cobro/ElegirOpcion.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco } from './foco'
  import ErrorCampo from '../base/ErrorCampo.svelte'

  let {
    cliente,
    pedirPin,
    alCrear,
    onCerrar,
    aviso = '',
  }: {
    cliente: ClienteOperador
    pedirPin: PedirPin
    alCrear: () => Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  const NO_COINCIDEN = 'Los dos PIN no coinciden.'
  let dialogo: HTMLDivElement | undefined = $state()
  let nombre = $state('')
  let pin = $state('')
  let repetido = $state('')
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pinDueno = $state('')
  let rol = $state<'CAJERO' | 'ENCARGADO'>('CAJERO')
  const ROLES = [
    { id: 'CAJERO', nombre: 'Cajero', detalle: 'Usa la caja y el celular.' },
    { id: 'ENCARGADO', nombre: 'Encargado', detalle: 'Usa solo el celular.' },
  ] as const
  let ocupado = $state(false)
  let errorNombre = $state('')
  let errorPin = $state('')
  let errorDueno = $state('')
  let errorGeneral = $state('')

  const pinValido = $derived(/^\d{4,8}$/.test(pin))
  const puede = $derived(nombre.trim() !== '' && pinValido && !ocupado)

  async function crear(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!puede) return
    errorNombre = errorPin = errorDueno = errorGeneral = ''
    if (!pinsIguales(pin, repetido)) {
      errorPin = NO_COINCIDEN
      return
    }
    ocupado = true
    const n = nombre.trim()
    const p = pin
    const r = rol
    try {
      if (pinDueno !== '') await cliente.crear(n, p, pinDueno, r)
      else if (!(await pedirPin((d) => cliente.crear(n, p, d, r)))) return
      await alCrear()
      onCerrar()
    } catch (e) {
      const texto = textoErrorOperador(e)
      const codigo = e instanceof ErrorApi ? e.codigo : ''
      if (codigo === 'nombre_repetido' || codigo === 'nombre_invalido') errorNombre = texto
      else if (codigo === 'pin_formato' || codigo === 'pin_repetido') errorPin = texto
      else if (esErrorDePin(codigo)) {
        errorDueno = texto
        pinDueno = ''
      } else errorGeneral = texto
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }
</script>

<Ventana
  titulo="Usuario nuevo"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="max-w-115"
  cerrarDeshabilitado={ocupado}
  testid="usuario-alta"
>
  <form id="form-usuario-alta" class="flex flex-col gap-3" onsubmit={(ev) => void crear(ev)} novalidate>
    <Campo rotulo="Nombre" maxlength={40} data-foco-inicial bind:value={nombre} error={errorNombre || null} />
    <div class="flex flex-col gap-0.75">
      <span class="text-minimo font-semibold text-tinta-suave" aria-hidden="true">Qué es</span>
      <ElegirOpcion horizontal opciones={ROLES} elegido={rol} onElegir={(id) => (rol = id)} etiqueta="Qué es" />
    </div>
    <div class="flex gap-6">
      <label class="flex flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">PIN</span>
        <CampoPin etiqueta="PIN" class="h-10! w-42.5! text-titular! {errorPin && errorPin !== NO_COINCIDEN ? 'border-error!' : ''}" value={pin} oninput={(ev) => ((pin = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = pin), (errorPin = ''))} />
      </label>
      <label class="flex flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">Repetí el PIN</span>
        <CampoPin etiqueta="Repetí el PIN" class="h-10! w-42.5! text-titular! {errorPin ? 'border-error!' : ''}" value={repetido} oninput={(ev) => ((repetido = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = repetido), (errorPin = ''))} />
      </label>
    </div>
    {#if errorPin}
      <ErrorCampo como="p" detalle icono={14}>{errorPin}</ErrorCampo>
    {/if}
    {#if rol === 'ENCARGADO'}<Aviso tipo="info" titulo="Entra con la vista simple prendida." texto="Se apaga después, desde la lista." testid="usuario-alta-vista-simple" />{/if}
    {#if !sinPin}<PinEnVentana texto="Crear un usuario pide el PIN del Dueño." bind:value={pinDueno} error={errorDueno} />{/if}
    {#if errorGeneral || aviso}
      <ErrorCampo como="p" detalle icono={14}>{errorGeneral || aviso}</ErrorCampo>
    {/if}
  </form>
  {#snippet pie()}
    <Boton onclick={() => (ocupado ? undefined : onCerrar())}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="form-usuario-alta" {ocupado} disabled={!puede}>{ocupado ? 'Creando…' : 'Crear el usuario'}</Boton>
  {/snippet}
</Ventana>
