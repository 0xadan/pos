<script lang="ts">
  // Esperando la autorización de Google (T-PC4-03 parte b; RF-25; dibujo BackupEsperando, 640×460): el código grande,
  // la URL sin https://www., «Vence HH:MM», «Cancelar» y la ✕ (mismo efecto). Sondea GET /api/backups/drive cada 3 s
  // (API local) solo con el código vigente; al quedar CONECTADA avisa a la sección. Vencido (o sin conexión en curso
  // sin haberse conectado): aviso rojo «El código venció. Probá de nuevo.» y se deja de sondear. Esc cierra (teclaModal).
  import { onMount } from 'svelte'
  import { SONDEO_DRIVE_MS, TEXTO_VENCIDO, debeSondearDrive, urlSinWww, venceTexto, vencido } from '../../lib/backupDrive'
  import type { ClienteBackups, ConexionDrive } from '../../lib/backupsApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { BOTON_PIE, teclaModal } from './foco'

  let {
    backups,
    conexion: inicial,
    onConectada,
    onCerrar,
  }: {
    backups: ClienteBackups
    conexion: ConexionDrive
    onConectada: () => void
    onCerrar: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let conexion = $state(inicial)
  let caducado = $state(false)
  let cancelando = $state(false)
  let dialogo = $state<HTMLDivElement>()
  let terminado = false

  async function sondear(): Promise<void> {
    if (terminado) return
    if (!debeSondearDrive(conexion, new Date())) {
      caducado = true
      return
    }
    try {
      const e = await backups.estadoDrive()
      if (terminado) return
      if (e.estado === 'CONECTADA') {
        terminado = true
        onConectada()
      } else if (e.conexion === null) caducado = true
      else conexion = e.conexion
    } catch {
      // Sin respuesta del sistema: se vuelve a probar en el próximo sondeo.
    }
  }

  async function cancelar(): Promise<void> {
    if (terminado || cancelando) return
    cancelando = true
    terminado = true
    try {
      await backups.cancelarConexion()
    } catch {
      // El backend descarta solo el código vencido; cerrar igual.
    }
    onCerrar()
  }

  onMount(() => {
    dialogo?.focus()
    caducado = vencido(conexion, new Date())
    const id = setInterval(() => {
      if (!caducado) void sondear()
    }, SONDEO_DRIVE_MS)
    return () => {
      terminado = true
      clearInterval(id)
    }
  })
</script>

{#snippet pie()}
  <button type="button" class="boton-secundario px-[1.125em]" disabled={cancelando} onclick={() => void cancelar()}>Cancelar</button>
  {#if !caducado}
    <button type="button" class={BOTON_PIE} disabled>Esperando que autorices…</button>
  {/if}
{/snippet}

<MarcoModal
  titulo="Conectar Google Drive"
  {pie}
  bind:dialogo
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  testid="backup-esperando"
  cerrarDeshabilitado={cancelando}
  onCerrar={() => void cancelar()}
  onkeydown={(ev) => teclaModal(ev, dialogo, () => void cancelar(), cancelando)}
>
  {#if caducado}
    <AvisoGestion tono="error" texto={TEXTO_VENCIDO} testid="backup-vencido" />
  {/if}
  <p class="m-0 shrink-0 text-tinta-suave">Ingresá este código en <b class="text-tinta">{urlSinWww(conexion.urlVerificacion)}</b></p>
  <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.5em] rounded-[0.75em] bg-fondo text-center">
    <div class="text-[2.5em] font-extrabold tracking-[0.06em] tabular-nums" data-testid="backup-codigo">{conexion.codigoUsuario}</div>
    <div class="text-[0.9375em] text-tinta-2 tabular-nums">{venceTexto(conexion)}</div>
  </div>
</MarcoModal>
