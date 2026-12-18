<script lang="ts">
  // Editor de atajos (RF-27, CP-46): el campo captura la tecla apretada; el
  // backend valida los choques al guardar. Rige al reiniciar. La vista llama a
  // restaurarInstantanea ante una lectura del lector (RN-15). T-PC1-24.
  // T-DIS-06: boceto ConfigTeclas (tabla de 3 columnas que se lee por filas, tecla como `kbd` de 44, solo se desplaza la tabla).
  import { untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import type { ClienteConfiguracion, Seccion } from '../../lib/configuracionApi'
  import type { Atajo, ConfigTeclado } from '../../lib/teclado'
  import { CapturaTecla, TECLAS_DE_PASO } from '../../teclado/capturaTecla'
  import { ETAPA_ACTUAL } from '../../teclado/mapa'
  import {
    CLASE_BOTON,
    GUARDADO,
    SIN_CAMBIOS,
    mensajeDe,
    type Acompanante,
    type GuardarSeccion,
    type GuardarVarias,
    type PedirPin,
  } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    atajos,
    config,
    cliente,
    guardar,
    guardarVarias,
    acompanante,
    pedirPin,
    recargar,
  }: {
    atajos: Seccion
    config: ConfigTeclado
    cliente: ClienteConfiguracion
    guardar: GuardarSeccion
    /** Con un acompañante (la tarjeta de llaves de la sección), el botón guarda las dos partes con un solo PIN. */
    guardarVarias?: GuardarVarias
    acompanante?: () => Acompanante | undefined
    pedirPin: PedirPin
    recargar: () => Promise<void>
  } = $props()

  const audio = crearAudioWeb()
  const guardadas = () => ({ ...(atajos.valores.teclas as Record<string, string>) })

  let teclas = $state(untrack(guardadas))
  let estado = $state('')
  let error = $state('')
  let captura: { accion: string; c: CapturaTecla } | null = null
  // La que espera una tecla se ve con foco y «Apretá una tecla…» (boceto ConfigTeclas); el valor no cambia hasta asignar.
  let enFoco = $state<string | null>(null)


  export function instantanea(): Record<string, string> {
    return { ...teclas }
  }

  export function restaurarInstantanea(previas: Record<string, string>): void {
    teclas = { ...previas }
    captura = null
    error = ''
  }

  function alTeclear({ accion, modo }: Atajo, ev: KeyboardEvent): void {
    if (TECLAS_DE_PASO.has(ev.key)) return
    ev.preventDefault()
    if (captura?.accion !== accion) {
      captura = { accion, c: new CapturaTecla({ tecla: teclas[accion], modo, listas: config, umbralMs: config.lectorUmbralMs }) }
    }
    const r = captura.c.procesar(ev)
    if (r.tipo === 'asignada') {
      teclas[accion] = r.tecla
      estado = ''
      error = ''
    } else if (r.tipo === 'rechazada') {
      audio.error()
      error = r.mensaje
    }
  }

  async function alGuardar(): Promise<void> {
    estado = ''
    error = ''
    const otro = acompanante?.()
    try {
      if (!otro || !guardarVarias) {
        estado = await guardar('atajos', { teclas: { ...teclas } })
        return
      }
      const parte = otro.preparar()
      if (parte === 'invalido') return
      estado = await guardarVarias([{ nombre: 'atajos', cambios: { teclas: { ...teclas } } }, parte])
      otro.terminar(estado, '')
    } catch (e) {
      error = mensajeDe(e)
      otro?.terminar('', '')
    }
  }

  async function alRestaurar(): Promise<void> {
    estado = ''
    error = ''
    let sinCambios = false
    try {
      const hecho = await pedirPin(async (pin) => {
        sinCambios = (await cliente.restaurarAtajos({ huella: atajos.huella, pin })).sinCambios
      })
      if (!hecho) return
      await recargar()
      teclas = guardadas()
      captura = null
      estado = sinCambios ? SIN_CAMBIOS : GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Caja y teclas" region="Atajos" descripcion="Hacé clic en un campo y apretá la tecla nueva.">
  {#snippet accion()}
    <button type="button" class="boton-gestion" onclick={() => void alRestaurar()}>Restaurar valores por defecto · PIN</button>
    <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar · PIN</button>
  {/snippet}
  {#snippet avisos()}
    {#if atajos.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <div class="grid min-h-0 flex-1 auto-rows-min grid-cols-3 overflow-y-auto rounded-[0.75em] border border-borde bg-superficie">
    {#each config.atajos as a, i (a.accion)}
      {@const esperando = enFoco === a.accion}
      <label
        class="flex min-h-[calc(3.5em+1px)] min-w-0 items-center justify-between gap-[0.625em] border-b border-superficie-2 px-[0.875em] {i % 3 > 0 ? 'border-l' : ''}"
        data-testid="atajo-{a.accion}"
      >
        <span class="min-w-0 text-[0.9375em] leading-[1.2]">
          {a.descripcion}
          {#if a.etapa !== ETAPA_ACTUAL}<span class="block text-[0.8em] font-semibold text-tinta-2">desde {a.etapa}</span>{/if}
        </span>
        <span class="relative flex-none">
          <input
            class="sin-aro field-sizing-content h-[2.9334em] min-w-[4.8em] shrink-0 rounded-[0.5333em] border border-b-2 border-borde-fuerte bg-superficie px-[0.8em] text-center font-caja-mono text-[0.9375em] font-semibold text-tinta outline-none {esperando
              ? 'w-[10em] border-[2.5px] border-foco text-transparent shadow-[0_0_0_4px_var(--color-foco-halo)]'
              : ''}"
            readonly
            value={teclas[a.accion]}
            onkeydown={(ev) => alTeclear(a, ev)}
            onfocus={() => (enFoco = a.accion)}
            onblur={() => {
              captura = null
              enFoco = null
            }}
          />
          {#if esperando}
            <span aria-hidden="true" class="pointer-events-none absolute inset-0 flex items-center justify-center text-[0.8125em] font-bold whitespace-nowrap text-info-texto"
              >Apretá una tecla…</span
            >
          {/if}
        </span>
      </label>
    {/each}
  </div>
</SeccionConfig>
