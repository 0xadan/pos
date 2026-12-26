<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { operador } from '../../stores/operador.svelte'
  // Cambio del PIN de un cajero (T-PC4-02 tanda 4; RN-21; lámina H-Usuario-nuevo-y-PIN). «Repetí el PIN» lo valida la
  // pantalla. El cambio limpia el bloqueo del cajero (lo hace el backend).
  import { ErrorApi } from '../../lib/api'
  import { pinsIguales, textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador, UsuarioLista } from '../../lib/operadorApi'
  import { esErrorDePin, pinDesdeTexto, pinDirecto } from '../../lib/ventanaPin'
  import Boton from '../base/Boton.svelte'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco } from './foco'

  let {
    cliente,
    usuario,
    pedirPin,
    alGuardar,
    onCerrar,
    aviso = '',
  }: {
    cliente: ClienteOperador
    usuario: UsuarioLista
    pedirPin: PedirPin
    alGuardar: () => Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  const NO_COINCIDEN = 'Los dos PIN no coinciden.'
  let dialogo: HTMLDivElement | undefined = $state()
  let nuevo = $state('')
  let repetido = $state('')
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pinDueno = $state('')
  let ocupado = $state(false)
  let error = $state('')
  let errorDueno = $state('')

  const puede = $derived(/^\d{4,8}$/.test(nuevo) && !ocupado)

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!puede) return
    error = errorDueno = ''
    if (!pinsIguales(nuevo, repetido)) {
      error = NO_COINCIDEN
      return
    }
    ocupado = true
    const p = nuevo
    try {
      if (pinDueno !== '') await cliente.cambiarPin(usuario.id, p, pinDueno)
      else if (!(await pedirPin((d) => cliente.cambiarPin(usuario.id, p, d)))) return
      await alGuardar()
      onCerrar()
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        errorDueno = textoErrorOperador(e)
        pinDueno = ''
      } else error = textoErrorOperador(e) // incluye `pin_repetido`: el error va en el PIN nuevo
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }
</script>

<Ventana
  titulo="Cambiar el PIN de {usuario.nombre}"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="max-w-105"
  cerrarDeshabilitado={ocupado}
  testid="usuario-cambio-pin"
>
  <form id="form-usuario-pin" class="flex flex-col gap-3" onsubmit={(ev) => void guardar(ev)} novalidate>
    <div class="flex gap-6">
      <label class="flex flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">PIN nuevo</span>
        <CampoPin etiqueta="PIN nuevo" data-foco-inicial class="h-10! w-42.5! text-titular! {error && error !== NO_COINCIDEN ? 'border-error!' : ''}" value={nuevo} oninput={(ev) => ((nuevo = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = nuevo), (error = ''))} />
      </label>
      <label class="flex flex-col gap-0.75">
        <span class="text-minimo font-semibold text-tinta-suave">Repetí el PIN</span>
        <CampoPin etiqueta="Repetí el PIN" class="h-10! w-42.5! text-titular! {error ? 'border-error!' : ''}" value={repetido} oninput={(ev) => ((repetido = pinDesdeTexto(ev.currentTarget.value)), (ev.currentTarget.value = repetido), (error = ''))} />
      </label>
    </div>
    {#if error || aviso}
      <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error || aviso}</p>
    {:else}
      <p class="m-0 text-detalle text-tinta-suave">{usuario.nombre} lo va a usar desde la próxima vez que entre.</p>
    {/if}
    {#if !sinPin}<PinEnVentana texto="Cambiar el PIN de otro pide el PIN del Dueño." bind:value={pinDueno} error={errorDueno} />{/if}
  </form>
  {#snippet pie()}
    <Boton onclick={() => (ocupado ? undefined : onCerrar())}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="form-usuario-pin" disabled={!puede}>Cambiar el PIN</Boton>
  {/snippet}
</Ventana>
