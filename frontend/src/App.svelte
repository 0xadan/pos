<script lang="ts">
  // Raíz: si la pantalla no está emparejada pide el PIN; si lo está, abre la
  // conexión en vivo y muestra la pantalla del hash (la caja o una de las
  // pantallas de prueba). T-PC1-08 (a) y (b); turno en T-PC1-09; ticket en T-PC1-10.
  import { onMount } from 'svelte'
  import IndicadorConexion from './components/IndicadorConexion.svelte'
  import MarcoGestion from './components/gestion/MarcoGestion.svelte'
  import { esPantallaGestion, pantallaPermitida } from './lib/gestion'
  import CajaPC from './views/CajaPC.svelte'
  import Clientes from './views/Clientes.svelte'
  import CobrosRecibidos from './views/CobrosRecibidos.svelte'
  import Asistente from './views/Asistente.svelte'
  import Informes from './views/Informes.svelte'
  import Conciliacion from './views/Conciliacion.svelte'
  import PanelControl from './views/PanelControl.svelte'
  import Compras from './views/Compras.svelte'
  import Configuracion from './views/Configuracion.svelte'
  import FacturacionPendiente from './views/FacturacionPendiente.svelte'
  import Emparejar from './views/Emparejar.svelte'
  import Ofertas from './views/Ofertas.svelte'
  import Etiquetas from './views/Etiquetas.svelte'
  import VisorCliente from './views/VisorCliente.svelte'
  import Productos from './views/Productos.svelte'
  import PruebaRam from './views/PruebaRam.svelte'
  import PruebaTeclas from './views/PruebaTeclas.svelte'
  import { conectar, conexion, desconectar } from './stores/conexion.svelte'
  import { operador } from './stores/operador.svelte'
  import { panel } from './stores/panel.svelte'
  import { irA, ruta, seguirRuta } from './stores/ruta.svelte'
  import { cargarSesion, sesion } from './stores/sesion.svelte'
  import { ticket } from './stores/ticket.svelte'
  import { turno } from './stores/turno.svelte'

  onMount(() => {
    void cargarSesion()
    return seguirRuta()
  })

  $effect(() => {
    if (sesion.estado !== 'emparejado') return
    conectar()
    return () => desconectar()
  })

  // Operador de la caja (RF-32): al quedar emparejada y en cada reconexión (un reinicio del backend borra el
  // «verificado»). T-PC4-02.
  $effect(() => {
    if (sesion.estado === 'emparejado') void operador.cargar()
  })
  $effect(() => {
    operador.alCambiarConexion(conexion.estado)
  })

  // Al volver la conexión en vivo se relee el turno (otra pantalla pudo
  // abrirlo mientras tanto). T-PC1-09.
  $effect(() => {
    turno.alCambiarConexion(conexion.estado)
  })

  // Carga el ticket solo con turno abierto (RF-20, evita 409) y lo recarga al
  // reconectar WebSocket mientras el turno sigue abierto (RF-05). T-PC1-10.
  // RN-21: un Cajero no entra a Compras (daría 403): vuelve a la caja.
  $effect(() => {
    if (!pantallaPermitida(ruta.actual, operador.estado.rol)) irA('#/')
  })

  $effect(() => {
    ticket.alCambiarEstadoTurno(turno.estado.carga)
    panel.alCambiarEstadoTurno(turno.estado.carga)
  })

  $effect(() => {
    const abierto = turno.estado.carga === 'abierto'
    ticket.alCambiarConexion(conexion.estado, abierto)
    panel.alCambiarConexion(conexion.estado, abierto)
  })
</script>

<!-- Pantallas de gestión (T-DIS-06 tanda 0): barra lateral y contenido en el marco común. -->
{#if sesion.estado === 'emparejado' && ruta.actual === 'visor-cliente'}
  <!-- Segunda pantalla del cliente (RF-52, T-PC5-05): a pantalla completa, sin marco ni controles. -->
  <VisorCliente />
{:else if sesion.estado === 'emparejado' && esPantallaGestion(ruta.actual)}
  <MarcoGestion activa={ruta.actual}>
    {#if ruta.actual === 'clientes'}
      <Clientes />
    {:else if ruta.actual === 'productos'}
      <Productos />
    {:else if ruta.actual === 'ofertas'}
      <Ofertas />
    {:else if ruta.actual === 'etiquetas'}
      <Etiquetas />
    {:else if ruta.actual === 'compras'}
      <Compras />
    {:else if ruta.actual === 'configuracion'}
      <Configuracion />
    {:else if ruta.actual === 'cobros-recibidos'}
      <CobrosRecibidos />
    {:else if ruta.actual === 'conciliacion'}
      <Conciliacion />
    {:else if ruta.actual === 'informes'}
      <Informes />
    {:else if ruta.actual === 'asistente'}
      <Asistente />
    {:else if ruta.actual === 'control'}
      <PanelControl />
    {:else}
      <FacturacionPendiente />
    {/if}
  </MarcoGestion>
{:else}
  <main class="min-h-screen bg-slate-100 text-slate-900">
    {#if sesion.estado === 'emparejado'}
      {#if ruta.actual === 'prueba-ram'}
        <PruebaRam />
      {:else if ruta.actual === 'prueba-teclas'}
        <PruebaTeclas />
      {:else}
        <CajaPC />
      {/if}
    {:else if sesion.estado === 'no_emparejado'}
      <Emparejar />
    {:else if sesion.sinConexion}
      <div class="flex justify-center pt-24"><IndicadorConexion estado="sin_conexion" /></div>
    {:else}
      <p class="pt-24 text-center text-lg text-slate-600">Cargando…</p>
    {/if}
  </main>
{/if}
