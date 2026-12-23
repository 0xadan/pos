<script lang="ts">
  // Editor de atajos (RF-27, CP-46): el campo captura la tecla apretada; el
  // backend valida los choques al guardar. Rige al reiniciar. La vista llama a
  // restaurarInstantanea ante una lectura del lector (RN-15). T-PC1-24.
  // T-DIS-06: boceto ConfigTeclas (tabla de 3 columnas que se lee por filas, tecla como `kbd` de 44, solo se desplaza la tabla).
  import { untrack, type Snippet } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { atajosPorGrupo, textoAtajo, type GrupoAtajos } from '../../lib/atajosConfiguracion'
  import type { ClienteConfiguracion, Seccion } from '../../lib/configuracionApi'
  import type { Atajo, ConfigTeclado } from '../../lib/teclado'
  import { CapturaTecla, TECLAS_DE_PASO } from '../../teclado/capturaTecla'
  import {
    GUARDADO,
    SIN_CAMBIOS,
    mensajeDe,
    type Acompanante,
    type GuardarSeccion,
    type GuardarVarias,
    type PedirPin,
  } from './comun'
  import AvisoReinicio from './AvisoReinicio.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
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
    pie,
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
    /** Lo que va debajo de las tarjetas de teclas dentro de la misma sección (las llaves de «Lector y búsqueda»). */
    pie?: Snippet
  } = $props()

  const audio = crearAudioWeb()
  const porGrupo = $derived(atajosPorGrupo(config.atajos))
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
      if (parte === 'invalido') {
        // El detalle queda bajo su campo, más abajo; el aviso de la sección dice que hay algo para revisar.
        error = 'Revisá los números de «Lector y búsqueda».'
        return
      }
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
      }, undefined, { titulo: '¿Restaurar las teclas?', texto: 'Todos los atajos vuelven a los de fábrica y se pierden los que cambiaste.', boton: 'Restaurar', peligro: true })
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

{#snippet fila(a: Atajo)}
  {@const esperando = enFoco === a.accion}
  <label class="g-atajo flex min-h-[3.125em] min-w-0 break-inside-avoid items-center justify-between gap-[0.625em] border-b border-superficie-2 px-[0.875em] last:border-b-0" data-testid="atajo-{a.accion}">
    <span class="min-w-0 text-[0.9375em] leading-[1.2]">
      {textoAtajo(a)}
    </span>
    <span class="relative flex-none">
      <input
        class="g-tecla sin-aro field-sizing-content h-[2.9334em] min-w-[4.8em] shrink-0 rounded-[0.5333em] border border-b-2 border-borde-fuerte bg-superficie px-[0.8em] text-center font-caja-mono text-[0.9375em] font-semibold text-tinta outline-none {esperando
          ? 'w-[10em] border-2 border-marca bg-marca-tinte text-transparent'
          : ''}"
        readonly
        aria-label={textoAtajo(a)}
        value={teclas[a.accion]}
        onkeydown={(ev) => alTeclear(a, ev)}
        onfocus={() => (enFoco = a.accion)}
        onblur={() => {
          captura = null
          enFoco = null
        }}
      />
      {#if esperando}
        <span aria-hidden="true" class="pointer-events-none absolute inset-0 flex items-center justify-center text-[0.875em] font-bold whitespace-nowrap text-marca">Apretá una tecla…</span>
      {/if}
    </span>
  </label>
{/snippet}

{#snippet tarjeta(grupo: GrupoAtajos)}
  {#if porGrupo[grupo].length > 0}
    <div class="rounded-[0.75em] border border-borde bg-superficie box-decoration-clone" role="group" aria-label={grupo} data-testid="atajos-{grupo}">
      <h3 class="m-0 break-after-avoid rounded-t-[0.85em] border-b border-superficie-2 bg-suave px-[1.0769em] pt-[0.7692em] pb-[0.6154em] text-[0.8125em] font-bold tracking-[0.05em] text-tinta-2 uppercase">{grupo}</h3>
      {#each porGrupo[grupo] as a (a.accion)}{@render fila(a)}{/each}
    </div>
  {/if}
{/snippet}

<SeccionConfig titulo="Caja y teclas" region="Atajos" descripcion="Hacé clic en un campo y apretá la tecla nueva.">
  {#snippet accion()}
    <button type="button" class="boton-gestion" aria-label="Restaurar valores por defecto · PIN" onclick={() => void alRestaurar()}>Restaurar valores por defecto</button>
    <BotonGuardar onclick={() => void alGuardar()} />
  {/snippet}
  {#snippet avisos()}
    {#if atajos.pendienteReinicio}<AvisoReinicio />{/if}
    <Resultado {estado} {error} />
  {/snippet}
  <!-- Columnas según el ancho (auditoría de densidad, 2026-12-20): 3 en 1366 × 768 y 4 en pantallas anchas, para
       que las teclas entren sin desplazarse. Una tarjeta larga sigue en la columna de al lado; un renglón nunca se parte. -->
  <div class="-mb-[0.75em] shrink-0 columns-[18em] gap-[0.75em] [&>*]:mb-[0.75em]">
    {@render tarjeta('Venta')}{@render tarjeta('Plata del cajón')}{@render tarjeta('Turno')}{@render tarjeta('Otras')}
  </div>
  {#if pie}{@render pie()}{/if}
</SeccionConfig>
