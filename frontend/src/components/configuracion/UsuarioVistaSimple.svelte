<script lang="ts">
  // Prender o apagar la vista simple del celular de una persona (T-AND1-04; RF-99, RN-21; lámina
  // H-Usuarios-vista-simple-PIN): dice qué va a pasar antes de guardar. «Volver» deja la llave como estaba.
  import { textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador, UsuarioLista } from '../../lib/operadorApi'
  import { ErrorApi } from '../../lib/api'
  import { esErrorDePin, pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  import Boton from '../base/Boton.svelte'
  import ErrorCampo from '../base/ErrorCampo.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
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

  // Lo pedido se fija al abrir: la lista se vuelve a leer antes de cerrar y no tiene que dar vuelta los textos.
  // svelte-ignore state_referenced_locally
  const prender = usuario.vistaSimple !== true
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let dialogo: HTMLDivElement | undefined = $state()
  let pinDueno = $state('')
  let ocupado = $state(false)
  let errorDueno = $state('')
  let error = $state('')

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    ocupado = true
    errorDueno = error = ''
    try {
      if (pinDueno !== '') await cliente.fijarVistaSimple(usuario.id, prender, pinDueno)
      else if (!(await pedirPin((d) => cliente.fijarVistaSimple(usuario.id, prender, d)))) return
      await alGuardar()
      onCerrar()
    } catch (e) {
      if (e instanceof ErrorApi && esErrorDePin(e.codigo)) {
        errorDueno = textoErrorOperador(e)
        pinDueno = ''
      } else error = 'No se pudo guardar. Probá de nuevo.'
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }
</script>

<Ventana
  titulo="{prender ? 'Prender' : 'Apagar'} la vista simple de {usuario.nombre}"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="max-w-115"
  cerrarDeshabilitado={ocupado}
  testid="usuario-vista-simple"
>
  <form id="form-vista-simple" class="flex flex-col gap-3" onsubmit={(ev) => void guardar(ev)} novalidate>
    <p class="m-0 text-control">
      {usuario.nombre} va a ver {prender ? 'botones y letra grandes' : 'la app del celular con el menú de siempre'}. Puede hacer lo mismo que ahora.
    </p>
    {#if !sinPin}<PinEnVentana bind:value={pinDueno} error={errorDueno} />{/if}
    {#if error || aviso}
      <ErrorCampo como="p" detalle icono={14}>{error || aviso}</ErrorCampo>
    {/if}
  </form>
  {#snippet pie()}
    <Boton data-foco-inicial onclick={() => (ocupado ? undefined : onCerrar())}>Volver</Boton>
    <Boton variante="principal" icono="listo" type="submit" form="form-vista-simple" {ocupado} disabled={ocupado}>{ocupado ? 'Guardando…' : prender ? 'Prender' : 'Apagar'}</Boton>
  {/snippet}
</Ventana>
