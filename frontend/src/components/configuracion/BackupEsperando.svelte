<script lang="ts">
  // Esperando la autorización de Google (RF-25; lámina H-Conectar-Drive): el código grande para escribir en otro
  // dispositivo y cuánto falta para que venza. Sondea GET /api/backups/drive (API local) solo con el código vigente; al
  // quedar CONECTADA avisa. Vencido (o sin conexión en curso): se deja de sondear y se ofrece pedir otro.
  import { onMount } from 'svelte'
  import { SONDEO_DRIVE_MS, cancelarEspera, conexionTrasSondeo, debeSondearDrive, urlSinWww, vencido } from '../../lib/backupDrive'
  import { operador } from '../../stores/operador.svelte'
  import type { ClienteBackups, ConexionDrive } from '../../lib/backupsApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
  import type { PedirPin } from './comun'

  let {
    backups,
    conexion: inicial,
    pedirPin,
    onConectada,
    onCerrar,
    onPedirNuevo,
  }: {
    backups: ClienteBackups
    conexion: ConexionDrive
    pedirPin: PedirPin
    onConectada: () => void
    onCerrar: () => void
    onPedirNuevo: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let conexion = $state(inicial)
  let caducado = $state(false)
  let cancelando = $state(false)
  let errorCancelar = $state('')
  let ahora = $state(Date.now())
  let terminado = false
  /** Minutos que duraba el código cuando se pidió; 0 si al abrir ya estaba vencido. */
  let duraba = $state(0)

  const falta = $derived.by(() => {
    const s = Math.max(0, Math.floor((Date.parse(conexion.venceEn) - ahora) / 1000))
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
  })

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
        return
      }
      const c = conexionTrasSondeo(conexion, e.conexion)
      if (c === null) caducado = true
      else conexion = c
    } catch {
      // Sin respuesta del sistema: se vuelve a probar en el próximo sondeo.
    }
  }

  async function cancelar(): Promise<void> {
    if (terminado || cancelando) return
    cancelando = true
    errorCancelar = ''
    const r = await cancelarEspera({
      esDueno: operador.estado.rol === 'DUENO',
      caducado,
      cancelar: (pin) => backups.cancelarConexion(pin),
      pedirPin,
    })
    if (!r.cerrar) {
      errorCancelar = r.error
      cancelando = false
      return
    }
    terminado = true
    onCerrar()
  }

  onMount(() => {
    caducado = vencido(conexion, new Date())
    duraba = caducado ? 0 : Math.round((Date.parse(conexion.venceEn) - Date.now()) / 60_000)
    const id = setInterval(() => {
      if (!caducado) void sondear()
    }, SONDEO_DRIVE_MS)
    const reloj = setInterval(() => (ahora = Date.now()), 1000)
    return () => {
      terminado = true
      clearInterval(id)
      clearInterval(reloj)
    }
  })
</script>

<Ventana titulo={caducado ? 'El código venció' : 'Conectar con Google Drive'} tamano="max-w-143.5" testid="backup-esperando" cerrarDeshabilitado={cancelando} onCerrar={() => void cancelar()}>
  {#if caducado}
    <Aviso tipo="error" titulo={duraba > 1 ? `Pasaron ${duraba} minutos y no se autorizó.` : 'Se venció el código y no se autorizó.'} texto="Pedí un código nuevo y probá de nuevo." rol="alert" testid="backup-vencido" />
  {:else}
    <p class="m-0">Desde el celular o cualquier computadora:</p>
    <ol class="m-0 flex list-decimal flex-col gap-1 pl-5">
      <li>Entrá a <b>{urlSinWww(conexion.urlVerificacion)}</b></li>
      <li>Escribí este código:</li>
    </ol>
    <div class="mx-auto rounded-bloque border-2 border-azul px-7 py-3 text-precio font-black tracking-[0.1em]" data-testid="backup-codigo">{conexion.codigoUsuario}</div>
    <ol class="m-0 list-decimal pl-5" start="3"><li>Elegí tu cuenta de Google y tocá «Permitir».</li></ol>
    <p class="m-0 flex items-center gap-2.5 text-tinta-suave" role="status">
      <span aria-hidden="true" class="size-3.5 shrink-0 animate-spin rounded-full border-2 border-azul border-r-transparent"></span>Esperando que autorices… el código vence en {falta}
    </p>
    <p class="m-0 text-detalle text-tinta-suave">El sistema solo puede ver los archivos que él mismo sube, no el resto de tu Drive.</p>
  {/if}
  {#if errorCancelar}<Aviso tipo="error" titulo={errorCancelar} rol="alert" testid="backup-error-cancelar" />{/if}
  {#snippet pie()}
    {#if caducado}
      <Boton disabled={cancelando} onclick={() => void cancelar()}>Cerrar</Boton>
      <Boton variante="principal" data-foco-inicial onclick={onPedirNuevo}>Pedir un código nuevo</Boton>
    {:else}
      <Boton disabled={cancelando} onclick={() => void cancelar()}>Cancelar</Boton>
    {/if}
  {/snippet}
</Ventana>
