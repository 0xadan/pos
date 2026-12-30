<script lang="ts">
  // Lámina 04f §1: solo botones grandes, según lo que la persona puede. Quién está, abajo. Sin plata.
  import BotonGrande from '../componentes/BotonGrande.svelte'
  import Icono from '../componentes/Icono.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { botonesDe, conMas, rotuloRol } from '../lib/accesoCelular'
  import type { Operador } from '../lib/apiCelular'
  import type { Avisar } from '../lib/avisos'

  let { operador, franja, cambiar, avisar }: { operador: Operador; franja: 'conectado' | 'sin_red'; cambiar: () => void; avisar: Avisar } = $props()

  // Andan con los datos guardados.
  const SIN_RED = ['#/precio', '#/mas']

  function ir(ruta: string): void {
    if (franja === 'sin_red' && !SIN_RED.includes(ruta)) avisar('No hay conexión con el local')
    else location.hash = ruta
  }
</script>

<PantallaSimple titulo="El Molino" {franja}>
  <div class="botones-grandes llena">
    {#each botonesDe(operador.rol) as b (b.ruta)}
      <BotonGrande texto={b.texto} icono={b.icono} onclick={() => ir(b.ruta)} />
    {/each}
  </div>
  {#if conMas(operador.rol)}
    <button type="button" class="btn texto ancho" onclick={() => ir('#/mas')}><Icono nombre="mas" />Más</button>
  {/if}
  {#snippet pie()}
    <div class="pie-simple persona">
      <span class="quien"><Icono nombre="persona" /><span>{operador.nombre}<small>{rotuloRol(operador.rol)}</small></span></span>
      <button type="button" class="btn borde" onclick={cambiar}>Cambiar de persona</button>
    </div>
  {/snippet}
</PantallaSimple>
