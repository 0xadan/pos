<script lang="ts">
  // Baja de un cajero (T-PC4-02 tanda 4; RN-21): confirma con botón rojo. Lo vendido queda guardado (las tablas de
  // registro son de solo agregado). Con 204 se recarga la lista.
  import { textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador, UsuarioLista } from '../../lib/operadorApi'
  import Boton from '../base/Boton.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco } from './foco'

  let {
    cliente,
    usuario,
    pedirPin,
    alDarDeBaja,
    onCerrar,
    aviso = '',
  }: {
    cliente: ClienteOperador
    usuario: UsuarioLista
    pedirPin: PedirPin
    alDarDeBaja: () => Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let ocupado = $state(false)
  let error = $state('')

  async function darDeBaja(): Promise<void> {
    if (ocupado) return
    ocupado = true
    error = ''
    try {
      if (!(await pedirPin((pinDueno) => cliente.baja(usuario.id, pinDueno)))) return
      await alDarDeBaja()
      onCerrar()
    } catch (e) {
      error = textoErrorOperador(e)
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }
</script>

<Ventana titulo="¿Dar de baja a {usuario.nombre}?" onCerrar={() => (ocupado ? undefined : onCerrar())} bind:dialogo cerrarDeshabilitado={ocupado} testid="usuario-baja">
  <p class="m-0 text-panel font-bold">{usuario.nombre} no va a poder entrar más.</p>
  <p class="m-0 text-control text-tinta-suave">Lo que vendió queda guardado.</p>
  {#if error || aviso}
    <p class="m-0 flex items-center gap-1 text-detalle font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={14} />{error || aviso}</p>
  {/if}
  {#snippet pie()}
    <Boton data-foco-inicial onclick={() => (ocupado ? undefined : onCerrar())}>Volver</Boton>
    <Boton variante="peligro-lleno" disabled={ocupado} onclick={() => void darDeBaja()}>Dar de baja</Boton>
  {/snippet}
</Ventana>
