<script lang="ts">
  // «¿Olvidaste el PIN?» (RF-26, RNF-04; propuesta 0126, ADR 0121): solo dice cómo se pone un PIN nuevo. Se hace por
  // terminal, a propósito: acá no se pide ni se manda ningún dato. La abren Emparejar y Configuración › PIN del Dueño.
  import { COMANDO_PIN_OLVIDADO } from '../../lib/pinOlvidado'
  import { copiarTexto } from '../../lib/publicar/portapapeles'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../../teclado/volver'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  let copiado = $state<'si' | 'no' | null>(null)

  async function copiar(): Promise<void> {
    copiado = (await copiarTexto(COMANDO_PIN_OLVIDADO)) ? 'si' : 'no'
  }

  // Emparejar no es gestión y ahí la ventana no toca Esc (lo haría la caja, que no está): se resuelve acá.
  function alTeclear(ev: KeyboardEvent): void {
    if (teclaUsada(ev) || !esTeclaVolver(ev)) return
    usarTecla(ev)
    onCerrar()
  }
</script>

<svelte:window onkeydown={alTeclear} />

<Ventana titulo="¿Olvidaste el PIN?" {onCerrar} testid="ventana-pin-olvidado">
  <p class="m-0 text-control">Con la contraseña de las copias podés poner un PIN nuevo. Se hace en esta PC, desde la terminal, con la contraseña de administrador:</p>
  <Campo rotulo="Comando para la terminal" rotuloOculto readonly value={COMANDO_PIN_OLVIDADO} onfocus={(ev) => ev.currentTarget.select()} />
  {#if copiado === 'no'}
    <Aviso tipo="error" titulo="No se pudo copiar." texto="Seleccioná el comando y copialo a mano." rol="alert" />
  {/if}
  {#snippet pie()}
    <Boton data-testid="pin-olvidado-cerrar" onclick={onCerrar}>Cerrar</Boton>
    <Boton variante="principal" aria-live="polite" icono={copiado === 'si' ? 'listo' : undefined} data-testid="pin-olvidado-copiar" onclick={() => void copiar()}>{copiado === 'si' ? 'Copiado' : 'Copiar el comando'}</Boton>
  {/snippet}
</Ventana>
