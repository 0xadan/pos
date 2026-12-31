<script lang="ts">
  // Ventana para cambiar el modelo de la IA o volver al original (H-Modelo-IA-pin y -probando; T-NUE-156, RN-21). El
  // backend prueba el modelo en el mismo pedido del PIN: mientras espera no se cierra ni se manda dos veces. Con el
  // Dueño verificado no hay campo de PIN (ADR 0133).
  import { tick } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { ModelosVigentes } from '../../lib/iaApi'
  import { esErrorDePin, pinDirecto } from '../../lib/ventanaPin'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import { operador } from '../../stores/operador.svelte'
  import Boton from '../base/Boton.svelte'
  import PinEnVentana from '../base/PinEnVentana.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    /** «Volver al original»: no prueba nada. */
    volver: boolean
    renglones: ReadonlyArray<{ rotulo: string; modelo: string }>
    guardar: (pin: string) => Promise<ModelosVigentes>
    onGuardado: (v: ModelosVigentes) => void
    /** Cualquier error que no sea del PIN: la ventana se cierra y lo muestra la pantalla. */
    onError: (e: unknown) => void
    onCerrar: () => void
    onEnviando: (si: boolean) => void
  }
  let { volver, renglones, guardar, onGuardado, onError, onCerrar, onEnviando }: Props = $props()

  const verificado = $derived(pinDirecto(operador.operador))
  const boton = $derived(volver ? 'Volver al original' : 'Probar y guardar')
  let pin = $state('')
  let errorPin = $state('')
  let enviando = $state(false)
  let campo = $state<HTMLInputElement>()
  let dialogo = $state<HTMLDivElement>()

  async function confirmar(): Promise<void> {
    if (enviando) return
    if (!verificado && pin === '') {
      errorPin = 'Ingresá el PIN del Dueño.'
      campo?.focus()
      return
    }
    errorPin = ''
    enviando = true
    onEnviando(true)
    await tick()
    // Con el botón apagado el foco quedaría fuera de la ventana.
    if (!dialogo?.contains(document.activeElement)) dialogo?.focus()
    try {
      onGuardado(await guardar(pin))
    } catch (e) {
      if (!(e instanceof ErrorApi) || !esErrorDePin(e.codigo)) return onError(e)
      pin = ''
      errorPin = e.message
      if (e.codigo === 'pin_requerido') await operador.alPinRequerido()
      enviando = false
      await tick()
      campo?.focus()
    } finally {
      enviando = false
      onEnviando(false)
    }
  }

  function cerrar(): void {
    if (!enviando) onCerrar()
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || !esTeclaVolver(ev)) return
    usarTecla(ev)
    cerrar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana
  titulo={volver ? 'Volver al modelo original' : 'Cambiar el modelo de la IA'}
  onCerrar={cerrar}
  cerrarDeshabilitado={enviando}
  escCierra={false}
  alinearPie="libre"
  testid="ventana-modelo"
  bind:dialogo
>
  <div class="flex flex-col gap-1">
    {#each renglones as r (r.rotulo)}
      <p class="m-0 text-control break-all">{r.rotulo}: <b>{r.modelo}</b></p>
    {/each}
  </div>
  {#if !verificado}
    <PinEnVentana bind:value={pin} bind:elemento={campo} data-foco-inicial error={errorPin || null} readonly={enviando} onEnter={() => void confirmar()} />
  {/if}
  {#snippet pie()}
    {#if enviando && !volver}
      <span role="status" class="flex items-center gap-2 text-detalle text-tinta-suave">
        <span aria-hidden="true" class="size-3.5 shrink-0 animate-spin rounded-full border-2 border-azul border-r-transparent motion-reduce:animate-none"></span>Puede tardar hasta un minuto.
      </span>
    {/if}
    <span class="flex-1"></span>
    <Boton disabled={enviando} onclick={cerrar}>Volver</Boton>
    <Boton variante="principal" icono={enviando || volver ? undefined : 'listo'} disabled={enviando} data-foco-inicial={verificado ? true : undefined} data-testid="ventana-modelo-aceptar" onclick={() => void confirmar()}
      >{enviando ? (volver ? 'Guardando…' : 'Probando…') : boton}</Boton
    >
  {/snippet}
</Ventana>
