<script lang="ts">
  // Cambio del PIN de un cajero (T-PC4-02 tanda 4; RN-21; dibujo UsuariosCambioPin): modal de 640×460. «Repetí el
  // PIN nuevo» lo valida la pantalla. El cambio limpia el bloqueo del cajero (lo hace el backend).
  import { onMount } from 'svelte'
  import { pinsIguales, textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador, UsuarioLista } from '../../lib/operadorApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import type { PedirPin } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'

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

  let dialogo: HTMLDivElement | undefined = $state()
  let nuevo = $state('')
  let repetido = $state('')
  let ocupado = $state(false)
  let error = $state('')

  const puede = $derived(/^\d{4,8}$/.test(nuevo) && !ocupado)
  const soloNumeros = (v: string): string => v.replace(/\D/g, '').slice(0, 8)

  onMount(() => {
    dialogo?.querySelector<HTMLInputElement>('input')?.focus()
  })

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!puede) return
    error = ''
    if (!pinsIguales(nuevo, repetido)) {
      error = 'Los PIN no coinciden.'
      return
    }
    ocupado = true
    const p = nuevo
    try {
      if (!(await pedirPin((pinDueno) => cliente.cambiarPin(usuario.id, p, pinDueno)))) return
      await alGuardar()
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
  titulo="Cambiar el PIN de {usuario.nombre}"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  testid="usuario-cambio-pin"
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <form id="form-usuario-pin" class="flex flex-col gap-[0.875em]" onsubmit={(ev) => void guardar(ev)} novalidate>
    <div class="grid grid-cols-2 gap-[0.875em]">
      <CampoGestion etiqueta="PIN nuevo" para="usuario-pin-nuevo">
        <input
          id="usuario-pin-nuevo"
          class="campo-gestion h-[2.5455em] px-[0.8235em] text-[1.375em] tracking-[6px]"
          type="password"
          inputmode="numeric"
          autocomplete="off"
          value={nuevo}
          oninput={(ev) => {
            nuevo = soloNumeros(ev.currentTarget.value)
            ev.currentTarget.value = nuevo
            error = ''
          }}
          aria-invalid={error ? 'true' : undefined}
        />
      </CampoGestion>
      <CampoGestion etiqueta="Repetí el PIN nuevo" para="usuario-pin-repetido">
        <input
          id="usuario-pin-repetido"
          class="campo-gestion h-[2.5455em] px-[0.8235em] text-[1.375em] tracking-[6px]"
          type="password"
          inputmode="numeric"
          autocomplete="off"
          value={repetido}
          oninput={(ev) => {
            repetido = soloNumeros(ev.currentTarget.value)
            ev.currentTarget.value = repetido
            error = ''
          }}
          aria-invalid={error ? 'true' : undefined}
        />
      </CampoGestion>
    </div>
    {#if error || aviso}
      <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {error || aviso}</p>
    {:else}
      <p class="m-0 text-[0.9375em] text-tinta-2">De 4 a 8 números.</p>
    {/if}
  </form>
  {#snippet pie()}
    <button type="submit" form="form-usuario-pin" class={BOTON_PIE} disabled={!puede}>Guardar PIN</button>
  {/snippet}
</MarcoModal>
