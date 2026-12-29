<script lang="ts">
  import { fechaDMA4 } from '../../lib/fechaAR'
  import Icono from '../componentes/Icono.svelte'
  import type { Operador } from '../lib/apiCelular'

  let {
    operador,
    nombre,
    vinculado,
    instalada,
    cambiar,
    instalar,
  }: {
    operador: Operador
    nombre: string
    vinculado: string | null
    instalada: boolean
    cambiar: () => void
    instalar: () => void
  } = $props()
</script>

<main class="cuerpo">
  <h2 class="rotulo primero">Quién está</h2>
  <div class="panel">
    <div class="renglon">
      <Icono nombre="persona" /><span class="t"><b>{operador.nombre}</b><small>{operador.rol === 'DUENO' ? 'Dueño' : 'Cajero'}</small></span>
    </div>
  </div>
  <button type="button" class="btn borde ancho" onclick={cambiar}>Cambiar de persona</button>
  <h2 class="rotulo">Este celular</h2>
  <div class="panel datos">
    <div class="dato"><span>Nombre</span><b>{nombre}</b></div>
    {#if vinculado !== null}<div class="dato"><span>Vinculado</span><b>{fechaDMA4(new Date(vinculado))}</b></div>{/if}
  </div>
  {#if !instalada}
    <div class="panel">
      <button type="button" class="renglon" onclick={instalar}>
        <Icono nombre="celular" /><span class="t"><b>Instalar la app</b></span><Icono nombre="ir" clase="ir" />
      </button>
    </div>
  {/if}
</main>
