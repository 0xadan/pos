<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { operador } from '../../stores/operador.svelte'
  // Alta de un cajero (T-PC4-02 tanda 4; RN-21, RF-32; lámina H-Usuario-nuevo-y-PIN). «Repetí el PIN» lo valida la
  // pantalla (la API recibe un solo PIN). El PIN del Dueño puede escribirse acá; vacío, con el Dueño verificado no hace
  // falta y, si el backend igual lo pide, `pedirPin` abre la ventana. 409 `nombre_repetido` va bajo Nombre.
  import { ErrorApi } from '../../lib/api'
  import { pinsIguales, textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador } from '../../lib/operadorApi'
  import { esErrorDePin, pinDesdeTexto, pinDirecto } from '../../lib/ventanaPin'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco } from './foco'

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
  let rol = $state('CAJERO')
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
    try {
      if (pinDueno !== '') await cliente.crear(n, p, pinDueno)
      else if (!(await pedirPin((d) => cliente.crear(n, p, d)))) return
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
    <div class="flex items-start gap-2">
      <Campo class="flex-1" rotulo="Nombre" maxlength={40} data-foco-inicial bind:value={nombre} error={errorNombre || null} />
      <ListaElegir class="flex-1" rotulo="Qué puede" bind:value={rol} opciones={[{ id: 'CAJERO', nombre: 'Cajero' }]} />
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
      <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{errorPin}</p>
    {/if}
    {#if !sinPin}<PinEnVentana texto="Crear un usuario pide el PIN del Dueño." bind:value={pinDueno} error={errorDueno} />{/if}
    {#if errorGeneral || aviso}
      <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{errorGeneral || aviso}</p>
    {/if}
  </form>
  {#snippet pie()}
    <Boton onclick={() => (ocupado ? undefined : onCerrar())}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="form-usuario-alta" disabled={!puede}>Crear el usuario</Boton>
  {/snippet}
</Ventana>
