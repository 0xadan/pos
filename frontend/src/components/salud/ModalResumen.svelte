<script lang="ts">
  // «Resumen del día» (RF-58, CP-09; lámina Z-Resumen-del-dia): el mensaje que arma el backend, el tope anual por
  // negocio y la copia de seguridad. «Copiar» pasa un momento a «✓ Copiado»; «Abrir WhatsApp» es un enlace (wa.me, sin
  // teléfono): nunca se abre solo. Mientras carga o si falla, los dos quedan apagados.
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearClienteSalud, type ResumenDiario } from '../../lib/saludApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    turnoId: number
    onCerrar: () => void
  }
  const { turnoId, onCerrar }: Props = $props()

  /** Cuánto dura «✓ Copiado». */
  const MS_COPIADO = 2000

  const salud = crearClienteSalud(api)
  const audio = crearAudioWeb()
  let dialogo: HTMLDivElement | undefined = $state()
  let resumen = $state<ResumenDiario | null>(null)
  let cargando = $state(true)
  let fallo = $state(false)
  let copiado = $state(false)
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let vivo = true

  async function cargar(): Promise<void> {
    cargando = true
    fallo = false
    try {
      const r = await salud.resumenDiario(turnoId)
      if (vivo) resumen = r
    } catch {
      if (vivo) fallo = true
    } finally {
      if (vivo) cargando = false
    }
  }

  async function copiar(): Promise<void> {
    if (resumen === null) return
    try {
      await navigator.clipboard.writeText(resumen.texto)
    } catch {
      // El diseño no dibuja un texto para esto: solo el sonido de error (el botón no cambia).
      audio.error()
      return
    }
    copiado = true
    clearTimeout(temporizador)
    temporizador = setTimeout(() => (copiado = false), MS_COPIADO)
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      vivo = false
      clearTimeout(temporizador)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  const listo = $derived(resumen !== null && !cargando && !fallo)

  const cuit = (c: string): string => (c.length === 11 ? `${c.slice(0, 2)}-${c.slice(2, 10)}-${c.slice(10)}` : c)
  const porcentaje = (pb: number | null): string => (pb === null ? 'Sin tope' : `${Math.floor(pb / 100)} %`)
  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })
  /** Renglón de la copia (lámina: «Hecha a las 20:14. Subida a Google Drive.»; la hora es la del cierre). */
  function copia(r: ResumenDiario): { tipo: 'listo' | 'atencion' | 'error'; titulo: string; texto: string } {
    const hecha = `Hecha a las ${hora.format(new Date(r.cierre))}.`
    const estado = r.backup.estado
    if (estado === 'SUBIDO') return { tipo: 'listo', titulo: hecha, texto: 'Subida a Google Drive.' }
    if (estado === 'PENDIENTE') return { tipo: 'listo', titulo: hecha, texto: 'Subiendo a Google Drive.' }
    if (estado === 'LOCAL') return { tipo: 'listo', titulo: hecha, texto: 'Guardada en esta PC.' }
    if (estado === 'NO_SUBIDO') return { tipo: 'atencion', titulo: hecha, texto: 'No se subió a Google Drive.' }
    return { tipo: estado === 'SIN_FRASE' || estado === 'NO_CREADO' ? 'error' : 'atencion', titulo: r.backup.texto, texto: '' }
  }

  const TITULO = 'm-0 flex h-7.5 shrink-0 items-center border-b border-linea text-detalle font-bold text-azul'
</script>

<Ventana
  titulo="Resumen del día"
  tituloSufijo="Solo el Dueño"
  idTitulo="titulo-resumen"
  tamano="max-w-205"
  capa="encima"
  testid="modal-resumen"
  testidCerrar="modal-resumen-cerrar"
  bind:dialogo
  {onCerrar}
>
  {#if fallo}
    <div role="alert" data-testid="resumen-error">
      <Aviso tipo="error" titulo="No se pudo armar el resumen." texto="Probá de nuevo.">
        {#snippet acciones()}
          <Boton tamano="chico" sinFoco data-testid="resumen-reintentar" onclick={() => void cargar()}>Reintentar</Boton>
        {/snippet}
      </Aviso>
    </div>
  {:else if resumen === null}
    <p class="m-0 py-6 text-center text-panel text-tinta-suave" role="status" data-testid="resumen-cargando">Armando el resumen…</p>
  {:else}
    <div class="grid grid-cols-1 items-start gap-4 md:grid-cols-2">
      <div class="flex min-w-0 flex-col gap-2">
        <h3 class={TITULO}>Así sale el mensaje</h3>
        <div class="rounded-control border border-linea bg-fondo px-3.5 py-3 text-control leading-[1.6] whitespace-pre-line" data-testid="resumen-texto">{resumen.texto}</div>
      </div>
      <div class="flex min-w-0 flex-col gap-2">
        {#if resumen.topes.length > 0}
          <h3 class={TITULO}>Tope anual por negocio</h3>
          <div class="rounded-control border border-linea text-control" data-testid="resumen-topes">
            {#each resumen.topes as t (t.cuit)}
              <div class="flex min-h-7.5 items-center gap-2 border-b border-linea-renglon px-2.5 last:border-b-0">
                <span class="min-w-0 flex-1">{t.razonSocial} · CUIT {cuit(t.cuit)}</span>
                <b>{porcentaje(t.porcentajePb)}</b>
              </div>
            {/each}
          </div>
        {/if}
        <h3 class={TITULO}>Copia de seguridad</h3>
        {#if resumen.backup}
          {@const c = copia(resumen)}
          <Aviso tipo={c.tipo} titulo={c.titulo} texto={c.texto || undefined} />
        {/if}
      </div>
    </div>
  {/if}

  {#snippet pie()}
    <Boton sinFoco data-testid="resumen-copiar" aria-live="polite" disabled={!listo} onclick={() => void copiar()}>{copiado ? '✓ Copiado' : 'Copiar'}</Boton>
    {#if listo && resumen && resumen.urlWhatsapp !== ''}
      <a
        href={resumen.urlWhatsapp}
        target="_blank"
        rel="noopener"
        tabindex="-1"
        data-testid="resumen-whatsapp"
        class="kbd-clara inline-flex h-9 items-center rounded-control border border-azul bg-azul px-3 text-control font-semibold text-white no-underline hover:bg-azul-encima"
        onmousedown={(ev) => ev.preventDefault()}>Abrir WhatsApp</a
      >
    {:else}
      <span aria-disabled="true" data-testid="resumen-whatsapp" class="inline-flex h-9 items-center rounded-control border border-azul bg-azul px-3 text-control font-semibold text-white opacity-45">Abrir WhatsApp</span>
    {/if}
  {/snippet}
</Ventana>
