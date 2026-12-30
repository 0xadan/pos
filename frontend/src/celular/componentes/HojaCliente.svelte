<script lang="ts">
  // Lámina 04i «Identificar al cliente» (RN-09): el documento de una venta grande. No se guarda en el celular.
  import { CONDICIONES_SIN_SISTEMA, soloCuit, validarReceptorSinSistema } from '../lib/pasarSinSistema'
  import type { Receptor } from '../stores/sinSistema.svelte'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let { nota, motivo, guardar, cerrar }: { nota: string; /** Lo que contestó la caja. */ motivo: string; guardar: (r: Receptor) => void; cerrar: () => void } = $props()

  const TIPOS = [
    { id: 96, nombre: 'DNI' },
    { id: 80, nombre: 'CUIT' },
    { id: 86, nombre: 'CUIL' },
  ] as const

  let tipo = $state<80 | 86 | 96>(96)
  let numero = $state('')
  let condicion = $state<number>(5)
  let mal = $state(false)

  function elegirCondicion(id: number): void {
    condicion = id
    if (soloCuit(id) && tipo !== 80) {
      tipo = 80
      numero = ''
      mal = false
    }
  }

  function enviar(e?: SubmitEvent): void {
    e?.preventDefault()
    const r = validarReceptorSinSistema(tipo, numero, condicion)
    if (r === null) mal = true
    else guardar(r)
  }
</script>

<Hoja titulo="Identificar al cliente" {cerrar}>
  <p class="nota">{nota}</p>
  {#if motivo}<p class="fallo" role="alert"><Icono nombre="error" />{motivo}</p>{/if}
  <div class="chips baja" role="group" aria-label="Tipo de documento">
    {#each TIPOS.filter((t) => !soloCuit(condicion) || t.id === 80) as t (t.id)}
      <button type="button" class="chip" aria-pressed={tipo === t.id} onclick={() => ((tipo = t.id), (mal = false))}>{t.nombre}</button>
    {/each}
  </div>
  <form onsubmit={enviar}>
    <label class="campo" class:mal>
      <span>Número</span>
      <span class="caja"><input type="text" inputmode="numeric" name="documento" autocomplete="off" maxlength="14" bind:value={numero} oninput={() => (mal = false)} /></span>
    </label>
  </form>
  {#if mal}<p class="fallo" role="alert"><Icono nombre="error" />Revisá el documento del cliente.</p>{/if}
  <h2 class="rotulo">Condición frente al IVA</h2>
  <div class="opciones" role="group" aria-label="Condición frente al IVA">
    {#each CONDICIONES_SIN_SISTEMA as c (c.id)}
      <button type="button" class="btn {condicion === c.id ? 'tonal' : 'borde'}" aria-pressed={condicion === c.id} onclick={() => elegirCondicion(c.id)}
        >{#if condicion === c.id}<Icono nombre="tilde" />{/if}{c.nombre}</button
      >
    {/each}
  </div>
  {#snippet pie()}
    <button type="button" class="btn texto" onclick={cerrar}>Cancelar</button>
    <button type="button" class="btn lleno principal" onclick={() => enviar()}>Guardar</button>
  {/snippet}
</Hoja>
