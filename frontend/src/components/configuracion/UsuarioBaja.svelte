<script lang="ts">
  // Baja de un cajero (T-PC4-02 tanda 4; RN-21; dibujo UsuariosBaja): modal de 640×460 con el botón rojo lleno. Lo
  // vendido queda guardado (las tablas de registro son de solo agregado). Con 204 se recarga la lista.
  import { onMount } from 'svelte'
  import { textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador, UsuarioLista } from '../../lib/operadorApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import type { PedirPin } from './comun'
  import { recuperarFoco, teclaModal } from './foco'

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

  onMount(() => dialogo?.focus())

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

<MarcoModal
  titulo="¿Dar de baja a {usuario.nombre}?"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  testid="usuario-baja"
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <p class="m-0 text-[1.25em] font-bold">{usuario.nombre} no va a poder entrar más.</p>
  <p class="m-0 text-tinta-2">Lo que vendió queda guardado.</p>
  {#if error || aviso}
    <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {error || aviso}</p>
  {/if}
  {#snippet pie()}
    <button type="button" class="boton-peligro" disabled={ocupado} onclick={() => void darDeBaja()}>Dar de baja</button>
  {/snippet}
</MarcoModal>
