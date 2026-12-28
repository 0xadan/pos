<script lang="ts">
  // Pantalla sin emparejar (H-Emparejar y H-Primer-PIN; RN-21, RNF-04, ADR 0087), sin menú. Mientras el Dueño no tiene
  // PIN, primero lo crea; después empareja esta pantalla como caja. El backend valida, audita y pone la cookie.
  import { onMount, tick } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../lib/api'
  import { crearPinDueno } from '../lib/primerUso'
  import { pinListo } from '../lib/ventanaPin'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import Campo from '../components/base/Campo.svelte'
  import CampoPin from '../components/base/CampoPin.svelte'
  import PinOlvidado from '../components/configuracion/PinOlvidado.svelte'
  import { api, emparejar, pedirSesion } from '../stores/sesion.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const SIN_CONEXION = 'No se puede conectar con el sistema. Fijate que el programa esté abierto.'
  let local = $state('Mi local')

  let crear = $state(false)
  let nombre = $state('')
  let pin = $state('')
  let repetido = $state('')
  let error = $state<{ titulo: string; texto?: string } | null>(null)
  let enviando = $state(false)
  let olvidado = $state(false)
  let campo = $state<HTMLInputElement>()
  const audio = crearAudioWeb()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  onMount(() => {
    // Sin respuesta se sigue con «Emparejar»: si faltara el PIN, el backend lo dice al enviar.
    void pedirSesion().then(
      (s) => {
        crear = s.falta_pin_dueno === true
        local = s.nombre_local || local
      },
      () => {},
    )
    // El lector se ignora con sonido de error (RN-15; auditoría 2026-12-26, N-03): una lectura no se manda como PIN.
    // Sin emparejar no se puede leer la configuración: va el umbral por defecto.
    return instalarLector<null>({
      umbralMs: () => UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: 'En esta pantalla no se puede escanear.', marca: ++marcaAviso }
      },
    })
  })

  $effect(() => {
    if (!crear) campo?.focus()
  })

  function fallo(e: unknown): void {
    if (!(e instanceof ErrorApi)) error = { titulo: MENSAJE_GENERICO }
    else if (e.codigo === 'sin_conexion') error = { titulo: SIN_CONEXION }
    else if (e.codigo === 'pin_incorrecto') {
      const quedan = e.detalle.intentos_restantes
      error = { titulo: 'Ese PIN no es el del Dueño.', texto: `Te quedan ${typeof quedan === 'number' ? quedan : '—'} intentos. Al quinto hay que esperar: 5 minutos la primera vez y más si se repite.` }
    } else error = { titulo: e.message }
  }

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (enviando) return
    error = null
    if (crear) {
      if (!pinListo(pin)) error = { titulo: 'El PIN tiene de 4 a 8 números.' }
      else if (pin !== repetido) error = { titulo: 'Los dos PIN no coinciden.' }
      if (error) return
    }
    enviando = true
    try {
      if (crear) {
        try {
          await crearPinDueno(api, pin, nombre.trim())
        } catch (e) {
          if (!(e instanceof ErrorApi && e.codigo === 'pin_ya_configurado')) throw e
          crear = false
          pin = ''
          error = { titulo: e.message }
          return
        }
        crear = false
      }
      await emparejar(pin)
    } catch (e) {
      // Sin emparejar se vuelve a la pantalla que corresponde, con el campo vacío.
      if (e instanceof ErrorApi && e.codigo === 'falta_dueno') {
        crear = true
        error = null
      } else fallo(e)
      pin = ''
      repetido = ''
      await tick()
      campo?.focus()
    } finally {
      enviando = false
    }
  }

  // El foco vuelve al PIN, listo para escribir.
  async function cerrarOlvidado(): Promise<void> {
    olvidado = false
    await tick()
    campo?.focus()
  }

  const PIN_GRANDE = 'h-10! w-42.5!'
</script>

<div class="flex min-h-screen flex-col items-center justify-center gap-4.5 p-4">
  <p class="m-0 text-titular font-black text-azul">{local}</p>
  <section class="flex w-full flex-col gap-3.5 rounded-bloque border border-linea bg-superficie p-5.5 {crear ? 'max-w-130' : 'max-w-110'}" aria-labelledby="titulo-emparejar" data-testid={crear ? 'primer-pin' : 'emparejar'}>
    <h1 id="titulo-emparejar" class="m-0 text-pantalla font-extrabold">{crear ? 'Bienvenido. Empecemos por tu PIN.' : 'Emparejar esta pantalla'}</h1>
    {#if crear}
      <p class="m-0 text-control text-tinta-suave">Es el PIN del Dueño: autoriza descuentos, devoluciones y cambios de configuración. No lo compartas con los cajeros.</p>
    {:else if !error}
      <p class="m-0 text-control text-tinta-suave">Poné el PIN del Dueño para habilitarla.</p>
    {/if}
    {#if error}<Aviso tipo="error" titulo={error.titulo} texto={error.texto} rol="alert" />{/if}
    <form class="flex flex-col gap-3.5" onsubmit={enviar} novalidate>
      {#if crear}
        <Campo rotulo="Tu nombre" bind:value={nombre} maxlength={60} />
        <div class="flex flex-wrap gap-6">
          <label class="flex flex-col gap-0.75">
            <span class="text-minimo font-semibold text-tinta-suave">PIN de 4 a 8 números</span>
            <CampoPin etiqueta="PIN de 4 a 8 números" class={PIN_GRANDE} bind:value={pin} bind:elemento={campo} data-testid="pin-nuevo" />
          </label>
          <label class="flex flex-col gap-0.75">
            <span class="text-minimo font-semibold text-tinta-suave">Repetilo</span>
            <CampoPin etiqueta="Repetilo" class={PIN_GRANDE} bind:value={repetido} data-testid="pin-repetido" />
          </label>
        </div>
      {:else}
        <label class="flex flex-col gap-0.75 self-start">
          <span class="text-minimo font-semibold text-tinta-suave">PIN del Dueño</span>
          <CampoPin class="{PIN_GRANDE} {error ? 'border-error!' : ''}" bind:value={pin} bind:elemento={campo} />
        </label>
        <Boton variante="fantasma" tamano="chico" class="-ml-3 self-start" data-testid="pin-olvidado" onclick={() => (olvidado = true)}>¿Olvidaste el PIN?</Boton>
      {/if}
      <div class="flex justify-end">
        <Boton type="submit" variante="principal" tamano="codigo" icono={crear ? undefined : 'candado'} disabled={enviando}>{crear ? 'Crear el PIN y seguir' : 'Emparejar'}</Boton>
      </div>
    </form>
  </section>
  {#if olvidado}<PinOlvidado onCerrar={() => void cerrarOlvidado()} />{/if}
</div>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
