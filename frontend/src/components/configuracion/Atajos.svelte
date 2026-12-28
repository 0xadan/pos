<script lang="ts">
  // Editor de atajos (RF-27, CP-46): el campo captura la tecla apretada; el
  // backend valida los choques al guardar. Rige al reiniciar. La vista llama a
  // restaurarInstantanea ante una lectura del lector (RN-15). T-PC1-24.
  // Lámina H-Caja-y-teclas: tabla Acción / Tecla con «Cambiar» (apretar la tecla con el botón con foco), buscador y, al
  // costado, las llaves de «Más usados» y «Búsqueda y lector» (`pie`).
  import { untrack, type Snippet } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { ACCIONES_LAMINA, accionQueUsa, ordenarAtajos, textoAtajo } from '../../lib/atajosConfiguracion'
  import type { ClienteConfiguracion, Seccion } from '../../lib/configuracionApi'
  import type { Atajo, ConfigTeclado } from '../../lib/teclado'
  import { CapturaTecla, TECLAS_DE_PASO } from '../../teclado/capturaTecla'
  import {
    GUARDADO,
    SIN_CAMBIOS,
    mensajeDe,
    type GuardarSeccion,
    type PedirPin,
  } from './comun'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import Estado from '../base/Estado.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Panel from '../base/Panel.svelte'
  import GuardarPanel from './GuardarPanel.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    atajos,
    config,
    cliente,
    guardar,
    pedirPin,
    recargar,
    pie,
  }: {
    atajos: Seccion
    config: ConfigTeclado
    cliente: ClienteConfiguracion
    guardar: GuardarSeccion
    pedirPin: PedirPin
    recargar: () => Promise<void>
    /** Lo que va debajo de las tarjetas de teclas dentro de la misma sección (las llaves de «Lector y búsqueda»). */
    pie?: Snippet
  } = $props()

  const audio = crearAudioWeb()
  let busqueda = $state('')
  const sinAcentos = (t: string): string => t.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
  let todas = $state(false)
  const encontradas = $derived(ordenarAtajos(config.atajos).filter((a) => sinAcentos(textoAtajo(a)).includes(sinAcentos(busqueda.trim()))))
  // Sin buscar: las de la lámina (y las que se cambiaron); el resto, al pedirlo al pie de la tabla.
  const filas = $derived(
    todas || busqueda.trim() !== '' ? encontradas : encontradas.filter((a) => ACCIONES_LAMINA.has(a.accion) || teclas[a.accion] !== guardadas()[a.accion]),
  )
  const ocultas = $derived(encontradas.length - filas.length)
  // Un atajos.json de una versión anterior no trae las acciones nuevas: valen con la tecla vigente.
  const guardadas = (): Record<string, string> => ({
    ...Object.fromEntries(config.atajos.map((a) => [a.accion, a.tecla])),
    ...(atajos.valores.teclas as Record<string, string>),
  })

  let teclas = $state(untrack(guardadas))
  const cambiado = $derived(JSON.stringify(teclas) !== JSON.stringify(guardadas()))
  let estado = $state('')
  let error = $state('')
  // Lo que no es guardar: una tecla que no se puede usar y «Volver a las teclas de fábrica».
  let aviso = $state('')
  let hecho = $state('')
  let captura: { accion: string; c: CapturaTecla } | null = null
  // La acción que espera una tecla (su «Cambiar» tiene el foco) y si ya se la asignó; el valor no cambia hasta asignar.
  let enFoco = $state<string | null>(null)
  let asignada = $state(false)
  const enEspera = $derived(config.atajos.find((a) => a.accion === enFoco))

  export function instantanea(): Record<string, string> {
    return { ...teclas }
  }

  export function restaurarInstantanea(previas: Record<string, string>): void {
    teclas = { ...previas }
    captura = null
    error = ''
  }

  function alTeclear({ accion, modo }: Atajo, ev: KeyboardEvent): void {
    if (ev.key === 'Escape') {
      ev.preventDefault()
      ;(ev.currentTarget as HTMLElement).blur()
      return
    }
    if (TECLAS_DE_PASO.has(ev.key)) return
    ev.preventDefault()
    if (captura?.accion !== accion) {
      captura = { accion, c: new CapturaTecla({ tecla: teclas[accion], accion, modo, listas: config, umbralMs: config.lectorUmbralMs }) }
    }
    const r = captura.c.procesar(ev)
    if (r.tipo === 'asignada') {
      // Se avisa al apretarla, no al guardar: la tecla usada no se anota.
      const otra = accionQueUsa(config.atajos, teclas, accion, r.tecla)
      if (otra) {
        captura = null
        audio.error()
        aviso = `${r.tecla} ya es de «${textoAtajo(otra)}». Elegí otra.`
        return
      }
      teclas[accion] = r.tecla
      asignada = true
      hecho = ''
      aviso = ''
    } else if (r.tipo === 'rechazada') {
      audio.error()
      aviso = r.mensaje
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
    hecho = ''
    aviso = ''
    let sinCambios = false
    try {
      const listo = await pedirPin(async (pin) => {
        sinCambios = (await cliente.restaurarAtajos({ huella: atajos.huella, pin })).sinCambios
      }, undefined, { titulo: '¿Restaurar las teclas?', texto: 'Todos los atajos vuelven a los de fábrica y se pierden los que cambiaste.', boton: 'Restaurar', peligro: true })
      if (!listo) return
      await recargar()
      teclas = guardadas()
      captura = null
      hecho = sinCambios ? SIN_CAMBIOS : GUARDADO
    } catch (e) {
      aviso = mensajeDe(e)
    }
  }
</script>

<SeccionConfig titulo="Caja y teclas" region="Atajos" claseCuerpo="grid content-start gap-3 grid-cols-[minmax(0,1fr)_26.25rem] min-[1280px]:grid-rows-[minmax(0,1fr)] max-[1279px]:grid-cols-1">
  <Panel titulo="Teclas de la caja" class="max-[1279px]:min-h-120" claseCuerpo="flex min-h-0 flex-col gap-3 p-3">
    <div class="flex items-center gap-2">
      <Buscador etiqueta="Buscar una acción" class="flex-1" bind:value={busqueda} />
      <Boton variante="peligro" aria-label="Volver a las teclas de fábrica · PIN" data-testid="atajos-restaurar" onclick={() => void alRestaurar()}>Volver a las teclas de fábrica</Boton>
    </div>
    <Resultado estado={hecho} error={aviso} />
    {#if enEspera && !asignada}
      <Aviso tipo="info" titulo="Apretá la tecla nueva para «{textoAtajo(enEspera)}». Esc cancela." testid="atajo-esperando" />
    {/if}
    <div class="min-h-0 overflow-y-auto rounded-bloque border border-linea">
      <table class="w-full table-fixed border-collapse text-control" aria-label="Teclas de la caja">
        <thead class="sticky top-0 bg-azul text-white">
          <tr class="text-left text-detalle">
            <th class="h-6.5 w-[40%] px-3 font-bold">Acción</th>
            <th class="px-3 font-bold">Tecla</th>
            <th class="w-28 px-3"><span class="sr-only">Estado</span></th>
            <th class="w-36 px-3"><span class="sr-only">Cambiar</span></th>
          </tr>
        </thead>
        <tbody>
          {#each filas as a (a.accion)}
            {@const esperando = enFoco === a.accion}
            {@const distinta = teclas[a.accion] !== guardadas()[a.accion]}
            <tr class="border-b border-linea-renglon last:border-b-0 {esperando ? 'bg-azul-claro font-bold' : ''}" data-testid="atajo-{a.accion}">
              <td class="h-9 px-3 {esperando ? 'shadow-[inset_4px_0_0_var(--color-azul)]' : ''}">{textoAtajo(a)}</td>
              <td class="px-3"><kbd class="rounded-etiqueta border border-borde-control bg-superficie px-2.5 py-px font-sans text-detalle font-bold" data-testid="atajo-tecla">{teclas[a.accion]}</kbd></td>
              <td class="pr-3 pl-2">{#if distinta}<Estado tono="info" texto="Cambiada" />{/if}</td>
              <td class="px-3 text-right">
                <Boton
                  tamano="renglon"
                  aria-label="Cambiar la tecla de {textoAtajo(a)}"
                  onfocus={() => {
                    enFoco = a.accion
                    asignada = false
                  }}
                  onblur={() => {
                    captura = null
                    enFoco = null
                  }}
                  onclick={(ev: MouseEvent) => (ev.currentTarget as HTMLElement).focus()}
                  onkeydown={(ev: KeyboardEvent) => alTeclear(a, ev)}
                  onkeyup={(ev: KeyboardEvent) => ev.preventDefault()}>{esperando && !asignada ? 'Apretá…' : 'Cambiar'}</Boton
                >
              </td>
            </tr>
          {:else}
            <tr><td colspan="4" class="p-3 text-tinta-suave">No hay acciones con ese nombre.</td></tr>
          {/each}
          {#if ocultas > 0}
            <tr>
              <td colspan="4" class="h-9 px-3">
                <Boton variante="fantasma" tamano="renglon" data-testid="atajos-ver-todas" onclick={() => (todas = true)}>Ver las otras {ocultas} teclas</Boton>
              </td>
            </tr>
          {/if}
        </tbody>
      </table>
    </div>
    <GuardarPanel inactivo={!cambiado} {estado} {error} guardar={() => alGuardar()} />
  </Panel>
  {#if pie}<div class="flex min-w-0 flex-col gap-3 overflow-y-auto">{@render pie()}</div>{/if}
</SeccionConfig>
