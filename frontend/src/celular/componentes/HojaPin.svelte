<script lang="ts">
  // Láminas 04e «PIN del Dueño». El Dueño ve la misma hoja sin el campo. El PIN vive solo mientras se escribe.
  import { onMount } from 'svelte'
  import type { Cobro } from '../stores/venta.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    titulo,
    nota = undefined,
    boton,
    conPin,
    ocupado,
    accion,
    cerrar,
  }: {
    titulo: string
    nota?: string
    boton: string
    conPin: boolean
    ocupado: boolean
    accion: (pin: string | undefined) => Promise<Cobro | null>
    cerrar: () => void
  } = $props()

  let pin = $state('')
  let error = $state<string | null>(null)
  let bloqueado = $state(false)
  let reloj: ReturnType<typeof setTimeout> | undefined
  onMount(() => () => clearTimeout(reloj))
  // El teclado sale al abrir la hoja (y cuando el servidor recién pide el PIN).
  const enfocar = (nodo: HTMLInputElement) => nodo.focus()

  // Si el servidor pide el PIN igual (cambió el rol o el límite), se muestra el campo.
  let pedido = $state(false)
  const campo = $derived(conPin || pedido)

  async function enviar(): Promise<void> {
    if (ocupado || bloqueado || (campo && pin === '')) return
    const escrito = campo ? pin : undefined
    pin = ''
    error = null
    const r = await accion(escrito)
    if (r === null || r.ok) return
    if (r.codigo === 'pin_requerido' && !campo) pedido = true
    else error = r.mensaje
    if (r.codigo === 'pin_bloqueado') {
      bloqueado = true
      if (r.esperaSeg !== undefined) reloj = setTimeout(() => (bloqueado = false), r.esperaSeg * 1000)
    }
  }
</script>

<Hoja {titulo} cerrar={() => !ocupado && cerrar()} rotuloCerrar="Cerrar">
  {#if nota}<p class="nota">{nota}</p>{/if}
  {#if campo}
    <form
      onsubmit={(e) => {
        e.preventDefault()
        void enviar()
      }}
    >
      <label class="campo" class:mal={error}>
        <span>PIN del Dueño</span>
        <span class="caja"
          ><input type="password" inputmode="numeric" name="pin-dueno" autocomplete="off" maxlength="8" disabled={bloqueado} use:enfocar bind:value={pin} /></span
        >
        {#if error}<span class="ayuda" role="alert"><Icono nombre="error" />{error}</span>{/if}
      </label>
    </form>
  {/if}
  {#if error && !campo}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="btn texto" disabled={ocupado} onclick={cerrar}>Cancelar</button>
    <button type="button" class="btn lleno principal" disabled={ocupado || bloqueado || (campo && pin === '')} onclick={() => void enviar()}>{boton}</button>
  {/snippet}
</Hoja>
