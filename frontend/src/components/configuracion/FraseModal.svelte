<script lang="ts">
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import { pinDirecto } from '../../lib/ventanaPin'
  import { operador } from '../../stores/operador.svelte'
  // Cargar o cambiar la contraseña de las copias (T-PC6-14; RNF-04, RN-21, RN-15; lámina H-Conectar-Drive): dos campos y
  // el PIN del Dueño en la misma ventana (el backend lo exige siempre). La contraseña y el PIN viajan solo en el pedido:
  // no se guardan, no se registran y se vacían al cerrar.
  import { onDestroy, tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ClienteBackups } from '../../lib/backupsApi'
  import { errorDeFrase, validarFrase, type CampoFrase } from '../../lib/fraseBackup'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe } from './comun'

  let {
    backups,
    cambiar,
    alGuardar,
    onCerrar,
    aviso = '',
  }: {
    backups: ClienteBackups
    /** true si ya hay una contraseña. */
    cambiar: boolean
    alGuardar: () => Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  let frase = $state('')
  let repetida = $state('')
  // Con el Dueño ya verificado no se pide (RN-21, propuesta 0142).
  const sinPin = $derived(pinDirecto(operador.operador))
  let pin = $state('')
  let campoPin = $state<HTMLInputElement>()
  let ocupado = $state(false)
  let error = $state<{ campo: CampoFrase; texto: string } | null>(null)
  let errorGeneral = $state('')

  onDestroy(() => {
    frase = ''
    repetida = ''
    pin = ''
  })

  async function guardar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    errorGeneral = ''
    error = validarFrase(frase, repetida)
    if (error !== null) return
    if (pin === '' && !sinPin) {
      errorGeneral = 'Ingresá el PIN del Dueño.'
      return
    }
    ocupado = true
    try {
      await backups.cargarFrase({ pin, frase, confirmacion: repetida })
      frase = ''
      repetida = ''
      pin = ''
      await alGuardar()
      onCerrar()
    } catch (e) {
      pin = ''
      if (e instanceof ErrorApi && e.codigo === 'pin_requerido') await operador.alPinRequerido()
      const de = errorDeFrase(e)
      if (de !== null) error = de
      else errorGeneral = mensajeDe(e)
    } finally {
      ocupado = false
      await tick()
      if (errorGeneral) campoPin?.focus()
    }
  }
</script>

<Ventana titulo="Contraseña de las copias" tamano="max-w-125" testid="frase-modal" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
  <form id="form-frase-backup" class="flex flex-col gap-2.5" onsubmit={guardar} novalidate>
    <Campo rotulo={cambiar ? 'Contraseña nueva' : 'Contraseña'} id="frase-backup-frase" type="password" data-foco-inicial bind:value={frase} oninput={(ev) => ((frase = ev.currentTarget.value), (error = null))} error={error?.campo === 'frase' ? error.texto : null} />
    <Campo rotulo="Repetila" id="frase-backup-repetida" type="password" value={repetida} oninput={(ev) => ((repetida = ev.currentTarget.value), (error = null))} error={error?.campo === 'repetida' ? error.texto : null} />
    <p class="m-0 text-detalle text-tinta-suave" data-testid="frase-nota">
      Anotala en papel y guardala fuera de esta PC: no se puede recuperar.
    </p>
    {#if cambiar}<p class="m-0 text-minimo text-tinta-suave" data-testid="frase-nota-anterior">Las copias de antes se abren con la contraseña anterior.</p>{/if}
    {#if errorGeneral || aviso}<Aviso tipo="error" titulo={errorGeneral || aviso} rol="alert" />{/if}
    {#if !sinPin}<PinEnVentana bind:value={pin} bind:elemento={campoPin} disabled={ocupado} />{/if}
  </form>
  {#snippet pie()}
    <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
    <Boton type="submit" form="form-frase-backup" variante="principal" icono="listo" {ocupado} aria-label="Guardar · PIN">{ocupado ? 'Guardando…' : 'Guardar'}</Boton>
  {/snippet}
</Ventana>
