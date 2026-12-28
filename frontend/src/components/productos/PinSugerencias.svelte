<script lang="ts">
  // «Entrá como Dueño con tu PIN para pedir sugerencias.» (403 `dueno_sin_verificar`; RF-62, RN-21): el PIN se pone ahí
  // mismo, sin salir de la pantalla. Verifica al Dueño que está operando y vuelve a pedir.
  import { operador } from '../../stores/operador.svelte'
  import Aviso from '../base/Aviso.svelte'
  import ModalPIN from '../configuracion/ModalPIN.svelte'

  let { alEntrar, alFallar }: { alEntrar: () => void; alFallar: (e: unknown) => void } = $props()
  let pidiendo = $state(false)

  async function entrar(pin: string): Promise<void> {
    if (operador.estado.usuarioId === null) await operador.cargar()
    await operador.cambiar(operador.estado.usuarioId!, pin)
  }

  function terminar(r: { hecho: boolean; error?: unknown }): void {
    pidiendo = false
    if (r.hecho) alEntrar()
    else if (r.error !== undefined) alFallar(r.error)
  }
</script>

<Aviso tipo="atencion" texto="Poné el PIN del Dueño para pedir sugerencias." rol="alert" accion={{ texto: 'Poner el PIN', onclick: () => (pidiendo = true) }} />
{#if pidiendo}<ModalPIN siempre motivo={{ para: 'Para pedir', que: 'sugerencias a la IA' }} accion={entrar} alTerminar={terminar} />{/if}
