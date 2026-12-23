<script lang="ts">
  // Tarjeta «Clave de la IA» en Asistente e IA (T-DIS-16, ADR 0079; RF-82, RN-21, RNF-04), solo con el Dueño: estado
  // «Clave cargada / Sin clave» (nunca el valor, ni parcial) y Cargar, Cambiar o Borrar, cada una con el PIN del Dueño
  // (la valida y la audita el backend, igual que `pos-server llm-clave`). La clave vive solo en el campo tipo password
  // de esta tarjeta: se vacía al enviar, no va a ningún store ni a localStorage. La forma es la de «Frase del backup».
  import { onMount, untrack } from 'svelte'
  import {
    CLAVE_BORRADA,
    CLAVE_GUARDADA,
    FALTA_CLAVE,
    MOTIVO_BORRAR_CLAVE,
    MOTIVO_CARGAR_CLAVE,
    tarjetaClaveIA,
    type ClienteIA,
    type EstadoClaveIA,
  } from '../../lib/iaApi'
  import Insignia from '../gestion/Insignia.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import BotonGuardar from './BotonGuardar.svelte'
  import Resultado from './Resultado.svelte'

  let { ia, pedirPin, inicial = null }: { ia: ClienteIA; pedirPin: PedirPin; inicial?: EstadoClaveIA | null } = $props()

  let estado = $state<EstadoClaveIA | null>(untrack(() => inicial))
  let noCarga = $state(false)
  let cargando = $state(false)
  let texto = $state('')
  let resultado = $state('')
  let error = $state('')
  let campo = $state<HTMLInputElement>()

  const tarjeta = $derived(estado === null ? null : tarjetaClaveIA(estado))

  async function leerEstado(): Promise<void> {
    try {
      estado = await ia.estado()
      noCarga = false
    } catch {
      noCarga = true
    }
  }

  function abrirCarga(): void {
    resultado = ''
    error = ''
    texto = ''
    cargando = true
    queueMicrotask(() => campo?.focus())
  }

  function cancelar(): void {
    texto = ''
    error = ''
    cargando = false
  }

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    resultado = ''
    error = ''
    const clave = texto
    // El campo se vacía antes del PIN: la clave queda solo en esta llamada.
    texto = ''
    if (clave === '') {
      error = FALTA_CLAVE
      return
    }
    try {
      const hecho = await pedirPin((pin) => ia.guardarClave(clave, pin), MOTIVO_CARGAR_CLAVE)
      if (!hecho) return
      cargando = false
      resultado = CLAVE_GUARDADA
      await leerEstado()
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  async function borrar(): Promise<void> {
    resultado = ''
    error = ''
    cargando = false
    texto = ''
    try {
      const confirmar = { titulo: '¿Borrar la clave de la IA?', texto: 'Dejan de funcionar el asistente, la lectura de boletas y listas y «Quitar fondo» hasta que cargues otra.', boton: 'Borrar la clave', peligro: true }
      const hecho = await pedirPin((pin) => ia.borrarClave(pin), MOTIVO_BORRAR_CLAVE, confirmar)
      if (!hecho) return
      resultado = CLAVE_BORRADA
      await leerEstado()
    } catch (e) {
      error = mensajeDe(e)
    }
  }

  onMount(() => {
    if (estado === null) void leerEstado()
    // Al salir de la sección no queda nada escrito.
    return () => (texto = '')
  })
</script>

<div class="shrink-0 rounded-[0.75em] border border-borde bg-superficie leading-[normal]" data-testid="ia-clave" data-estado={estado ?? ''}>
  <div class="flex min-h-[4.5em] items-center gap-[1em] px-[1.125em] py-[0.75em]">
    <div class="min-w-0 flex-1">
      <div class="font-semibold">Clave de la IA</div>
      {#if tarjeta}
        <div class="mt-[0.125em] text-[0.875em] text-tinta-2" data-testid="ia-clave-detalle">{tarjeta.detalle}</div>
      {:else if noCarga}
        <div class="mt-[0.125em] text-[0.875em] text-tinta-2">No se pudo ver si hay clave.</div>
      {/if}
    </div>
    {#if tarjeta}
      <Insignia tono={tarjeta.insignia.tono} texto={tarjeta.insignia.texto} testid="ia-clave-estado" />
      {#if !cargando}
        <button type="button" class="boton-gestion" onclick={abrirCarga}>{tarjeta.boton}</button>
      {/if}
      {#if tarjeta.puedeBorrar}
        <button type="button" class="boton-gestion" onclick={() => void borrar()}>Borrar clave</button>
      {/if}
    {:else if noCarga}
      <button type="button" class="boton-gestion" onclick={() => void leerEstado()}>Reintentar</button>
    {/if}
  </div>
  {#if resultado || error}
    <div class="px-[1.125em] pb-[0.75em]"><Resultado estado={resultado} {error} /></div>
  {/if}
  {#if cargando}
    <form class="flex items-end gap-[0.75em] border-t border-superficie-2 px-[1.125em] py-[0.875em]" onsubmit={(ev) => void guardar(ev)} data-testid="ia-clave-form" autocomplete="off">
      <label class="flex min-w-0 flex-1 flex-col etiqueta-campo" for="ia-clave-campo">
        Clave de la IA (no se muestra)
        <input
          bind:this={campo}
          id="ia-clave-campo"
          class="campo-gestion mt-[0.3529em] h-[2.8235em]"
          type="password"
          autocomplete="new-password"
          autocapitalize="off"
          spellcheck="false"
          bind:value={texto}
        />
      </label>
      <BotonGuardar type="submit" />
      <button type="button" class="boton-gestion" onclick={cancelar}>Cancelar</button>
    </form>
  {/if}
</div>
