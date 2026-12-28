<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  // «Recuperar una copia» (RF-25, ADR 0087; lámina H-Recuperar-copia): paso 1, PIN y contraseña de las copias; paso 2,
  // qué se pierde y escribir RECUPERAR; después el sistema se reinicia y la ventana espera para contar cómo salió.
  // El PIN y la contraseña viajan solo en el pedido y se vacían al usarlos o al cerrar (RNF-04).
  import { onDestroy, tick } from 'svelte'
  import { fechaHoraFila } from '../../lib/backupDrive'
  import type { ClienteBackups, PreparacionRestauracion } from '../../lib/backupsApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe } from './comun'

  let {
    backups,
    copiaId,
    creadoEn,
    onCerrar,
  }: {
    backups: ClienteBackups
    copiaId: number
    creadoEn: string
    onCerrar: () => void
  } = $props()

  const PALABRA = 'RECUPERAR'
  const ESPERA_MS = 2000
  const TOPE_ESPERA_MS = 180_000

  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let campoPin = $state<HTMLInputElement>()
  let frase = $state('')
  let palabra = $state('')
  let ocupado = $state(false)
  let error = $state('')
  let preparada = $state<PreparacionRestauracion | null>(null)
  let paso = $state<1 | 2 | 'esperando' | 'resultado'>(1)
  let resultado = $state<{ estado: 'restaurada' | 'fallida'; motivo?: string; avisos: string[]; emparejar: boolean } | null>(null)
  let pinConfirmar = ''
  let vivo = true

  onDestroy(() => {
    vivo = false
    pin = ''
    frase = ''
    pinConfirmar = ''
  })

  const cuando = $derived(fechaHoraFila(preparada?.copiaDe ?? creadoEn))

  async function abrir(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    error = ''
    if (pin === '' && !sinPin) return void (error = 'Ingresá el PIN del Dueño.')
    if (frase === '') return void (error = 'Escribí la contraseña de las copias.')
    ocupado = true
    try {
      preparada = await backups.prepararRestauracion(copiaId, pin, frase)
      pinConfirmar = pin
      pin = ''
      frase = ''
      paso = 2
    } catch (e) {
      pin = ''
      error = mensajeDe(e)
    } finally {
      ocupado = false
      await tick()
      if (error) campoPin?.focus()
    }
  }

  async function confirmar(): Promise<void> {
    if (ocupado || !preparada || palabra.trim() !== PALABRA) return
    error = ''
    ocupado = true
    try {
      const desde = Date.now()
      await backups.confirmarRestauracion(pinConfirmar, preparada.restauracionId)
      pinConfirmar = ''
      paso = 'esperando'
      void esperar(desde)
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  // Con `fetch` directo: tras restaurar la sesión de esta pantalla ya no vale, y el 401 es parte de la respuesta esperada.
  async function esperar(desde: number): Promise<void> {
    while (vivo && Date.now() - desde < TOPE_ESPERA_MS) {
      await new Promise((r) => setTimeout(r, ESPERA_MS))
      try {
        const res = await fetch('/api/backups/restauracion', { credentials: 'same-origin' })
        if (res.status === 401) {
          resultado = { estado: 'restaurada', avisos: [], emparejar: true }
          paso = 'resultado'
          return
        }
        if (!res.ok) continue
        const r = (await res.json()) as { resultado: { estado: 'restaurada' | 'fallida'; motivo?: string; en: string; avisos?: string[] } | null }
        // Un resultado viejo (de otra vez) no cuenta.
        if (!r.resultado || Date.parse(r.resultado.en) < desde - 60_000) continue
        resultado = { estado: r.resultado.estado, motivo: r.resultado.motivo, avisos: r.resultado.avisos ?? [], emparejar: false }
        paso = 'resultado'
        return
      } catch {
        // El servidor todavía no volvió.
      }
    }
    if (!vivo) return
    error = 'El sistema no volvió a contestar. Apagá y prendé la PC, y revisá esta pantalla.'
  }

  function seguir(): void {
    window.location.reload()
  }

  const PERDIDAS = $derived(
    preparada
      ? [
          ['Ventas', preparada.perdidas.ventas],
          ['Facturas', preparada.perdidas.facturas],
          ['Movimientos de cuentas de clientes', preparada.perdidas.movimientosCuenta],
        ]
      : [],
  )
</script>

{#if paso === 1}
  <Ventana titulo="Recuperar la copia del {cuando}" tamano="max-w-121.5" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
    <form id="form-recuperar" class="flex flex-col gap-2.5" onsubmit={abrir}>
      <p class="m-0">Paso 1 de 2{sinPin ? '' : ' · Para abrir la copia hacen falta las dos cosas.'}</p>
      {#if !sinPin}<PinEnVentana bind:value={pin} bind:elemento={campoPin} texto="PIN del Dueño." disabled={ocupado} />{/if}
      <Campo rotulo="Contraseña de las copias" type="password" bind:value={frase} />
    </form>
    {#if error}<Aviso tipo="error" titulo={error} rol="alert" />{/if}
    {#snippet pie()}
      <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
      <Boton type="submit" form="form-recuperar" variante="principal" {ocupado}>{ocupado ? 'Abriendo…' : 'Abrir la copia'}</Boton>
    {/snippet}
  </Ventana>
{:else if paso === 2 && preparada}
  <Ventana titulo="Recuperar la copia del {cuando}" tamano="max-w-134" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
    <p class="m-0">Paso 2 de 2 · Todo lo que se hizo después de esa copia <b>se pierde</b>:</p>
    <dl class="m-0 rounded-control border border-linea text-control">
      {#each PERDIDAS as [rotulo, n] (rotulo)}
        <div class="flex h-7.5 items-center justify-between gap-2 border-b border-linea-renglon px-2.5 last:border-b-0"><dt>{rotulo}</dt><dd class="m-0 font-bold">{n}</dd></div>
      {/each}
    </dl>
    {#if preparada.perdidas.facturas > 0}
      <Aviso tipo="error" titulo={preparada.perdidas.facturas === 1 ? 'La factura sigue existiendo en ARCA.' : `Las ${preparada.perdidas.facturas} facturas siguen existiendo en ARCA.`} texto="Acá no van a figurar: avisale a tu contador." />
    {/if}
    <Aviso tipo="atencion" titulo="Las fotos de productos y de boletas no cambian." />
    {#each preparada.avisos as texto (texto)}<Aviso tipo="atencion" titulo={texto} />{/each}
    <Campo rotulo="Para confirmar, escribí {PALABRA}" bind:value={palabra} />
    <p class="m-0 text-detalle text-tinta-suave">El sistema se reinicia solo y tarda cerca de un minuto. La pantalla espera y avisa cómo salió. Si pasan 10 minutos sin confirmar, hay que empezar de nuevo.</p>
    {#if error}<Aviso tipo="error" titulo={error} rol="alert" />{/if}
    {#snippet pie()}
      <Boton data-foco-inicial disabled={ocupado} onclick={onCerrar}>Volver</Boton>
      <Boton variante="peligro-lleno" disabled={palabra.trim() !== PALABRA} {ocupado} onclick={() => void confirmar()}>Recuperar la copia del {cuando}</Boton>
    {/snippet}
  </Ventana>
{:else if paso === 'esperando'}
  <Ventana titulo="Recuperando la copia" escCierra={false} cerrarDeshabilitado={!error} onCerrar={onCerrar}>
    {#if error}
      <Aviso tipo="error" titulo={error} rol="alert" />
    {:else}
      <p class="m-0 flex items-center gap-2.5" role="status">
        <span aria-hidden="true" class="size-4 shrink-0 animate-spin rounded-full border-2 border-azul border-r-transparent"></span>El sistema se está reiniciando. No apagues la PC.
      </p>
    {/if}
  </Ventana>
{:else if resultado}
  <Ventana titulo={resultado.estado === 'restaurada' ? 'Copia recuperada' : 'No se pudo recuperar'} tamano="max-w-105" onCerrar={seguir}>
    {#if resultado.estado === 'restaurada'}
      <Aviso tipo="listo" titulo="Se recuperó la copia del {cuando}." texto="Ya podés abrir el turno." />
      {#if resultado.emparejar}<Aviso tipo="atencion" titulo="Hay que emparejar esta pantalla de nuevo." texto="Te va a pedir el PIN del Dueño." />{/if}
    {:else}
      <Aviso tipo="error" titulo="No se pudo recuperar la copia. El sistema quedó como estaba." texto={resultado.motivo ?? ''} rol="alert" />
    {/if}
    {#each resultado.avisos as texto (texto)}<Aviso tipo="atencion" titulo={texto} />{/each}
    {#snippet pie()}
      <Boton data-foco-inicial onclick={seguir}>Seguir</Boton>
    {/snippet}
  </Ventana>
{/if}
