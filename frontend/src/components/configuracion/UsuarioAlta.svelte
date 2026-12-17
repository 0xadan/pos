<script lang="ts">
  // Alta de un cajero (T-PC4-02 tanda 4; RN-21, RF-32; dibujos UsuariosAlta y UsuariosAltaError): modal de 760×520.
  // «Repetí el PIN» lo valida la pantalla (la API recibe un solo PIN). El PIN del Dueño no se pide: con el Dueño
  // verificado va vacío y, si el backend igual lo pide, `pedirPin` abre la ventanita. 409 `nombre_repetido` va bajo Nombre.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { pinsIguales, textoErrorOperador } from '../../lib/operador'
  import type { ClienteOperador } from '../../lib/operadorApi'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import type { PedirPin } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'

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

  let dialogo: HTMLDivElement | undefined = $state()
  let nombre = $state('')
  let pin = $state('')
  let repetido = $state('')
  let ocupado = $state(false)
  let errorNombre = $state('')
  let errorPin = $state('')
  let errorGeneral = $state('')

  const pinValido = $derived(/^\d{4,8}$/.test(pin))
  const puede = $derived(nombre.trim() !== '' && pinValido && !ocupado)
  const soloNumeros = (v: string): string => v.replace(/\D/g, '').slice(0, 8)

  onMount(() => {
    dialogo?.querySelector<HTMLInputElement>('input')?.focus()
  })

  async function crear(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!puede) return
    errorNombre = errorPin = errorGeneral = ''
    if (!pinsIguales(pin, repetido)) {
      errorPin = 'Los PIN no coinciden.'
      return
    }
    ocupado = true
    const n = nombre.trim()
    const p = pin
    try {
      if (!(await pedirPin((pinDueno) => cliente.crear(n, p, pinDueno)))) return
      await alCrear()
      onCerrar()
    } catch (e) {
      const texto = textoErrorOperador(e)
      const codigo = e instanceof ErrorApi ? e.codigo : ''
      if (codigo === 'nombre_repetido' || codigo === 'nombre_invalido') errorNombre = texto
      else if (codigo === 'pin_formato') errorPin = texto
      else errorGeneral = texto
    } finally {
      ocupado = false
      void recuperarFoco(dialogo)
    }
  }
</script>

<MarcoModal
  titulo="Nuevo cajero"
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[32.5em] max-w-[47.5em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  testid="usuario-alta"
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  <form id="form-usuario-alta" class="flex flex-col gap-[0.875em]" onsubmit={(ev) => void crear(ev)} novalidate>
    <CampoGestion etiqueta="Nombre" para="usuario-alta-nombre" error={errorNombre}>
      <input
        id="usuario-alta-nombre"
        class="campo-gestion h-[3.2941em] px-[0.8235em]"
        autocomplete="off"
        maxlength="40"
        bind:value={nombre}
        oninput={() => (errorNombre = '')}
        aria-invalid={errorNombre ? 'true' : undefined}
      />
    </CampoGestion>
    <div class="grid grid-cols-2 gap-[0.875em]">
      <CampoGestion etiqueta="PIN del cajero" para="usuario-alta-pin">
        <input
          id="usuario-alta-pin"
          class="campo-gestion h-[2.5455em] px-[0.8235em] text-[1.375em] tracking-[6px]"
          type="password"
          inputmode="numeric"
          autocomplete="off"
          value={pin}
          oninput={(ev) => {
            pin = soloNumeros(ev.currentTarget.value)
            ev.currentTarget.value = pin
            errorPin = ''
          }}
          aria-invalid={errorPin ? 'true' : undefined}
        />
      </CampoGestion>
      <CampoGestion etiqueta="Repetí el PIN" para="usuario-alta-repetido">
        <input
          id="usuario-alta-repetido"
          class="campo-gestion h-[2.5455em] px-[0.8235em] text-[1.375em] tracking-[6px]"
          type="password"
          inputmode="numeric"
          autocomplete="off"
          value={repetido}
          oninput={(ev) => {
            repetido = soloNumeros(ev.currentTarget.value)
            ev.currentTarget.value = repetido
            errorPin = ''
          }}
          aria-invalid={errorPin ? 'true' : undefined}
        />
      </CampoGestion>
    </div>
    {#if errorPin}
      <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errorPin}</p>
    {:else}
      <p class="m-0 text-[0.9375em] text-tinta-2">De 4 a 8 números.</p>
    {/if}
    {#if errorGeneral || aviso}
      <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {errorGeneral || aviso}</p>
    {/if}
  </form>
  {#snippet pie()}
    <button type="submit" form="form-usuario-alta" class={BOTON_PIE} disabled={!puede}>Crear cajero</button>
  {/snippet}
</MarcoModal>
