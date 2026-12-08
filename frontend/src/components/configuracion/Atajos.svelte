<script lang="ts">
  // Editor de atajos (RF-27, CP-46): el campo captura la tecla apretada; el
  // backend valida los choques al guardar. Rige al reiniciar. La vista llama a
  // restaurarInstantanea ante una lectura del lector (RN-15). T-PC1-24.
  import { untrack } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import type { ClienteConfiguracion, Seccion } from '../../lib/configuracionApi'
  import type { Atajo, ConfigTeclado } from '../../lib/teclado'
  import { CapturaTecla, TECLAS_DE_PASO } from '../../teclado/capturaTecla'
  import { ETAPA_ACTUAL } from '../../teclado/mapa'
  import {
    AVISO_REINICIO,
    CLASE_BOTON,
    CLASE_BOTON_SUAVE,
    CLASE_CAMPO,
    CLASE_SECCION,
    CLASE_TITULO,
    GUARDADO,
    SIN_CAMBIOS,
    mensajeDe,
    type GuardarSeccion,
    type PedirPin,
  } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    atajos,
    config,
    cliente,
    guardar,
    pedirPin,
    recargar,
  }: {
    atajos: Seccion
    config: ConfigTeclado
    cliente: ClienteConfiguracion
    guardar: GuardarSeccion
    pedirPin: PedirPin
    recargar: () => Promise<void>
  } = $props()

  const audio = crearAudioWeb()
  const guardadas = () => ({ ...(atajos.valores.teclas as Record<string, string>) })

  let teclas = $state(untrack(guardadas))
  let estado = $state('')
  let error = $state('')
  let captura: { accion: string; c: CapturaTecla } | null = null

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
    try {
      estado = await guardar('atajos', { teclas: { ...teclas } })
    } catch (e) {
      error = mensajeDe(e)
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

<section class={CLASE_SECCION} aria-label="Atajos">
  <h2 class={CLASE_TITULO}>Atajos</h2>
  <p class="mt-1 text-slate-600">Hacé clic en un campo y apretá la tecla nueva.</p>
  {#if atajos.pendienteReinicio}
    <p class="mt-2 rounded-lg bg-amber-50 px-4 py-2 font-medium text-amber-900">{AVISO_REINICIO}</p>
  {/if}
  <div class="mt-3 grid gap-3 md:grid-cols-3">
    {#each config.atajos as a (a.accion)}
      <label class="block text-sm font-medium text-slate-700" data-testid="atajo-{a.accion}">
        {a.descripcion}
        {#if a.etapa !== ETAPA_ACTUAL}<span class="text-slate-500">(desde {a.etapa})</span>{/if}
        <input
          class={CLASE_CAMPO}
          readonly
          value={teclas[a.accion]}
          onkeydown={(ev) => alTeclear(a, ev)}
          onblur={() => (captura = null)}
        />
      </label>
    {/each}
  </div>
  <div class="sticky bottom-0 mt-4 bg-white py-2">
    <div class="flex gap-3">
      <button type="button" class={CLASE_BOTON} onclick={() => void alGuardar()}>Guardar</button>
      <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void alRestaurar()}>Restaurar valores por defecto</button>
    </div>
    <Resultado {estado} {error} />
  </div>
</section>
