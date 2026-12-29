<script lang="ts">
  import { onMount } from 'svelte'
  import Barra from './componentes/Barra.svelte'
  import Esqueleto from './componentes/Esqueleto.svelte'
  import Franja from './componentes/Franja.svelte'
  import Secciones from './componentes/Secciones.svelte'
  import { SECCIONES, seccionDe } from './secciones'
  import type { Celular } from './stores/celular.svelte'
  import Instalar from './vistas/Instalar.svelte'
  import Mas from './vistas/Mas.svelte'
  import NoVinculado from './vistas/NoVinculado.svelte'
  import PinDeNuevo from './vistas/PinDeNuevo.svelte'
  import QuienSos from './vistas/QuienSos.svelte'
  import Seccion from './vistas/Seccion.svelte'
  import SinConexion from './vistas/SinConexion.svelte'
  import Vincular from './vistas/Vincular.svelte'

  let { app }: { app: Celular } = $props()

  let hash = $state(location.hash)
  const seccion = $derived(SECCIONES.find((s) => s.id === seccionDe(hash))!)
  const vista = $derived(app.vista)
  const sinRed = $derived(vista.franja === 'sin_red')

  // Al entrar otra persona se arranca en Inicio.
  $effect(() => {
    if (vista.pantalla !== 'secciones' && vista.pantalla !== 'cargando') {
      if (location.hash.startsWith('#/')) history.replaceState(null, '', location.pathname)
      hash = ''
    }
  })

  onMount(() => app.abrir())
</script>

<svelte:window onhashchange={() => (hash = location.hash)} />

<div class="app">
  <div class="columna">
    {#if app.verInstalar && vista.pantalla === 'secciones'}
      <Instalar conBoton={app.puedeInstalar} reciente={false} instalar={() => void app.instalar()} seguir={app.dejarInstalar} />
    {:else if vista.pantalla === 'cargando'}
      <Barra titulo="El Molino" />
      <main class="cuerpo"><Esqueleto /></main>
    {:else if vista.pantalla === 'vincular'}
      <Vincular codigoInicial={app.codigo} vincular={(c, n) => app.vincular(c, n)} />
    {:else if vista.pantalla === 'instalar'}
      <Instalar conBoton={app.puedeInstalar} reciente instalar={() => void app.instalar()} seguir={app.dejarInstalar} />
    {:else if vista.pantalla === 'sin_conexion'}
      <SinConexion probando={app.probando} probar={() => void app.probar()} />
    {:else if vista.pantalla === 'dado_de_baja'}
      <NoVinculado vincular={() => app.vincularDeNuevo()} />
    {:else if vista.pantalla === 'quien_sos'}
      <QuienSos
        personas={app.personas}
        errorPersonas={app.errorPersonas}
        {sinRed}
        cargar={() => app.cargarPersonas()}
        entrar={(id, pin) => app.entrar(id, pin)}
      />
    {:else if vista.pantalla === 'pin' && vista.persona}
      <PinDeNuevo
        persona={vista.persona}
        vencido={app.vencido}
        {sinRed}
        entrar={(id, pin) => app.entrar(id, pin)}
        cambiar={() => void app.cambiarDePersona()}
      />
    {:else if vista.operador}
      <Barra titulo={seccion.texto} />
      <Franja estado={vista.franja} />
      {#if seccion.id === 'mas'}
        <Mas
          operador={vista.operador}
          nombre={vista.nombre ?? ''}
          vinculado={vista.vinculado}
          instalada={app.instalada}
          cambiar={() => void app.cambiarDePersona()}
          instalar={() => void app.instalar()}
        />
      {:else}
        <Seccion icono={seccion.icono} />
      {/if}
    {/if}
  </div>
  {#if vista.pantalla === 'secciones' && !app.verInstalar}<Secciones actual={seccion.id} />{/if}
  {#if app.nuevaVersion}
    <div class="aviso" role="status">
      <span class="t">Hay una versión nueva.</span>
      <button type="button" onclick={() => app.actualizar()}>Actualizar</button>
    </div>
  {/if}
</div>
