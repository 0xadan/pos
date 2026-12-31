<script lang="ts">
  // Panel «Clave y modelos» de Asistente e IA (H-Modelo-IA; T-DIS-16, ADR 0079, T-NUE-156; RF-82, RN-21, RNF-04), solo
  // con el Dueño. La clave: cargada, falta, no se puede leer o rechazada, nunca el valor ni parte de él. Cargar, cambiar y borrar piden el PIN
  // del Dueño. La clave vive solo en el campo password de este panel: se vacía al enviar y no va a ningún store.
  import { onMount, untrack } from 'svelte'
  import {
    CLAVE_BORRADA,
    CLAVE_GUARDADA,
    FALTA_CLAVE,
    MOTIVO_BORRAR_CLAVE,
    MOTIVO_CARGAR_CLAVE,
    type ClienteIA,
    type EstadoClaveIA,
  } from '../../lib/iaApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Panel from '../base/Panel.svelte'
  import { mensajeDe, type PedirPin } from './comun'
  import ModelosIA from './ModelosIA.svelte'
  import Resultado from './Resultado.svelte'
  import { fechaDM } from '../../lib/fechaAR'

  let { ia, pedirPin, inicial = null }: { ia: ClienteIA; pedirPin: PedirPin; inicial?: EstadoClaveIA | null } = $props()

  let estado = $state<EstadoClaveIA | null>(untrack(() => inicial))
  let cargadaEn = $state<string | null>(null)
  let noCarga = $state(false)
  let cargando = $state(false)
  let texto = $state('')
  let resultado = $state('')
  let error = $state('')
  let campo = $state<HTMLInputElement>()

  async function leerEstado(): Promise<void> {
    try {
      const f = await ia.ficha()
      ;[estado, cargadaEn] = [f.clave, f.cargadaEn]
      noCarga = false
    } catch {
      noCarga = true
    }
  }

  const cargadaEl = $derived(cargadaEn && !Number.isNaN(Date.parse(cargadaEn)) ? fechaDM(new Date(cargadaEn)) : '—')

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

  let enviando = $state(false)

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    resultado = ''
    error = ''
    const clave = texto
    // El campo se vacía antes del PIN: la clave queda solo en esta llamada.
    texto = ''
    if (clave === '') {
      error = FALTA_CLAVE
      return
    }
    enviando = true
    try {
      const hecho = await pedirPin((pin) => ia.guardarClave(clave, pin), MOTIVO_CARGAR_CLAVE)
      if (!hecho) return
      cargando = false
      resultado = CLAVE_GUARDADA
      await leerEstado()
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      enviando = false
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

<!-- La lista de modelos se abre por encima del panel de abajo. -->
<Panel titulo="Clave y modelos" class="shrink-0 overflow-visible!" testid="ia-clave" data-estado={estado ?? ''}>
  {#if estado === 'configurada'}
    <Aviso tipo="listo" titulo="La clave de la IA está cargada." texto="Se cargó el {cargadaEl}." testid="ia-clave-estado" />
  {:else if estado === 'falta'}
    <Aviso tipo="atencion" titulo="Falta cargar la clave." texto="Sin clave, las funciones con IA no andan." testid="ia-clave-estado" />
  {:else if estado === 'danada'}
    <Aviso tipo="error" titulo="No se puede leer la clave guardada." texto="Pasa si se restauró una copia en otra PC. Cargala de nuevo." testid="ia-clave-estado" />
  {:else if estado === 'rechazada'}
    <Aviso tipo="error" titulo="Google rechazó la clave." texto="Revisá que esté bien copiada y que la cuenta tenga saldo." testid="ia-clave-estado" />
  {:else if noCarga}
    <Aviso tipo="atencion" titulo="No se pudo ver si hay clave." accion={{ texto: 'Reintentar', onclick: () => void leerEstado() }} />
  {/if}
  {#if estado !== null && !cargando}
    <div class="flex gap-2">
      <Boton icono="candado" variante={estado === 'configurada' ? 'secundario' : 'principal'} onclick={abrirCarga}>{estado === 'falta' ? 'Cargar la clave' : 'Cambiar la clave'}</Boton>
      {#if estado !== 'falta'}<Boton variante="peligro" onclick={() => void borrar()}>Borrar la clave</Boton>{/if}
    </div>
  {/if}
  {#if cargando}
    <form class="flex items-end gap-2" onsubmit={(ev) => void guardar(ev)} data-testid="ia-clave-form" autocomplete="off">
      <Campo
        class="flex-1"
        rotulo="Clave de la IA (no se muestra)"
        type="password"
        autocomplete="new-password"
        autocapitalize="off"
        bind:value={texto}
        bind:elemento={campo}
      />
      <Boton type="submit" variante="principal" tamano="encabezado" icono="candado" aria-label="Guardar la clave · PIN" ocupado={enviando}>{enviando ? 'Guardando…' : 'Guardar la clave'}</Boton>
      <Boton tamano="encabezado" onclick={cancelar}>Volver</Boton>
    </form>
  {/if}
  <Resultado estado={resultado} {error} />
  <ModelosIA {ia} claveVersion="{estado} {cargadaEn}" onLlamada={() => void leerEstado()} />
  <p class="m-0 text-detalle text-tinta-suave">La clave y los modelos son de Google (Gemini).</p>
</Panel>
