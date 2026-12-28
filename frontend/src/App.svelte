<script lang="ts">
  // Raíz: si la pantalla no está emparejada pide el PIN; si lo está, abre la
  // conexión en vivo y muestra la pantalla del hash (la caja o una de las
  // pantallas de prueba). T-PC1-08 (a) y (b); turno en T-PC1-09; ticket en T-PC1-10.
  import Cargando from './components/base/Cargando.svelte'
  import { onMount, type Component } from 'svelte'
  import AvisoEnlace from './components/AvisoEnlace.svelte'
  import IndicadorConexion from './components/IndicadorConexion.svelte'
  import MarcoGestion from './components/gestion/MarcoGestion.svelte'
  import MenuPrincipal from './components/marco/MenuPrincipal.svelte'
  import VistaDiferida from './components/VistaDiferida.svelte'
  import { aplicarZona } from './lib/densidad'
  import { esPantallaGestion, pantallaPermitida, type PantallaGestion } from './lib/gestion'
  import CajaPC from './views/CajaPC.svelte'
  import Emparejar from './views/Emparejar.svelte'
  import VisorCliente from './views/VisorCliente.svelte'
  import { crearClientePrimerUso, hrefPaso } from './lib/primerUso'
  import { conectar, conexion, desconectar } from './stores/conexion.svelte'
  import { operador } from './stores/operador.svelte'
  import { panel } from './stores/panel.svelte'
  import { irA, ruta, seguirRuta } from './stores/ruta.svelte'
  import { api, cargarSesion, sesion } from './stores/sesion.svelte'
  import { ticket } from './stores/ticket.svelte'
  import { turno } from './stores/turno.svelte'

  // Las pantallas de Gestión se bajan aparte (un archivo por pantalla): la caja abre con menos código que leer.
  // Cada una se trae recién al abrirla; no se adelantan, para no sacarle tiempo a la caja mientras se escanea (RNF-01).
  type Vista = () => Promise<{ default: Component }>
  const VISTAS_GESTION: Record<PantallaGestion, Vista> = {
    hoy: () => import('./views/Hoy.svelte'),
    clientes: () => import('./views/Clientes.svelte'),
    productos: () => import('./views/Productos.svelte'),
    ofertas: () => import('./views/Ofertas.svelte'),
    etiquetas: () => import('./views/Etiquetas.svelte'),
    compras: () => import('./views/Compras.svelte'),
    configuracion: () => import('./views/Configuracion.svelte'),
    'cobros-recibidos': () => import('./views/CobrosRecibidos.svelte'),
    'facturacion-pendiente': () => import('./views/FacturacionPendiente.svelte'),
    conciliacion: () => import('./views/Conciliacion.svelte'),
    'lotes-tarjeta': () => import('./views/LotesTarjeta.svelte'),
    informes: () => import('./views/Informes.svelte'),
    asistente: () => import('./views/Asistente.svelte'),
  }

  // Muestra de las piezas (components/base): solo en desarrollo; en el build no existe.
  const vistaMuestra: Vista | null = import.meta.env.DEV ? () => import('./views/MuestraBase.svelte') : null
  // Tampoco las usa la caja (F-050): el primer uso y las pantallas de prueba.
  const vistaPrimerUso: Vista = () => import('./components/primeruso/PrimerUso.svelte')
  const vistaPruebaRam: Vista = () => import('./views/PruebaRam.svelte')
  const vistaPruebaTeclas: Vista = () => import('./views/PruebaTeclas.svelte')
  let hash = $state(location.hash)

  onMount(() => {
    void cargarSesion()
    return seguirRuta()
  })

  // Zona de la pantalla para el tamaño (lib/densidad): Gestión se compacta; la caja, el cobro y el visor no.
  $effect(() => {
    aplicarZona(esPantallaGestion(ruta.actual) ? 'gestion' : 'caja')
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
  // RN-21: un Cajero no entra a Compras (daría 403) ni a Configuración: vuelve a la caja.
  $effect(() => {
    if (!pantallaPermitida(ruta.actual, operador.estado.rol)) irA('#/')
  })

  // Primer uso (ADR 0087): si el backend dice que la guía no se terminó, se ofrece. Una sola vez por arranque y solo
  // desde la caja; el Cajero no la ve.
  let primerUsoVisto = false
  $effect(() => {
    if (primerUsoVisto || sesion.estado !== 'emparejado' || ruta.actual !== 'inicio') return
    if (operador.estado.carga === 'cargando' || operador.estado.rol === 'CAJERO') return
    primerUsoVisto = true
    crearClientePrimerUso(api)
      .estado()
      .then((e) => {
        if (!e.terminado) irA(hrefPaso(1))
      })
      .catch(() => {})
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

<svelte:window onhashchange={() => (hash = location.hash)} />
<AvisoEnlace />

<!-- Pantallas sin menú: visor del cliente, primer uso, emparejar y las de prueba. -->
{#if vistaMuestra !== null && hash.startsWith('#/muestra-base')}
  <VistaDiferida cargar={vistaMuestra} />
{:else if sesion.estado === 'emparejado' && ruta.actual === 'visor-cliente'}
  <!-- Segunda pantalla del cliente (RF-52, T-PC5-05): a pantalla completa, sin marco ni controles. -->
  <VisorCliente />
{:else if sesion.estado === 'emparejado' && ruta.actual === 'primer-uso'}
  <VistaDiferida cargar={vistaPrimerUso} />
{:else if sesion.estado === 'emparejado' && esPantallaGestion(ruta.actual)}
  <MarcoGestion activa={ruta.actual}>
    <!-- Con `key`, la pantalla anterior se desmonta en el mismo cambio de ruta (antes de que corran sus efectos):
         si no, Conciliación volvía a poner su ruta mientras se bajaba la siguiente. -->
    {#if operador.estado.carga === 'cargando' && !pantallaPermitida(ruta.actual, 'CAJERO')}
      <!-- Pantalla solo del Dueño y todavía no se sabe quién opera (recarga): no se monta ni pide nada hasta saberlo. -->
      <Cargando class="pt-[4em] text-center" role="status" />
    {:else}
      {#key ruta.actual}
        <VistaDiferida cargar={VISTAS_GESTION[ruta.actual]} />
      {/key}
    {/if}
  </MarcoGestion>
{:else if sesion.estado === 'emparejado' && ruta.actual !== 'prueba-ram' && ruta.actual !== 'prueba-teclas'}
  <!-- La caja con el menú: va después en el DOM y primero en pantalla (orden del foco: código, ticket, cobrar,
       rápidos y al final el menú). -->
  <div class="flex h-screen bg-fondo">
    <main class="min-w-0 flex-1 overflow-auto"><CajaPC /></main>
    <MenuPrincipal activa="caja" class="order-first" />
  </div>
{:else}
  <main class="min-h-screen bg-fondo text-tinta">
    {#if sesion.estado === 'emparejado'}
      {#if ruta.actual === 'prueba-ram'}
        <VistaDiferida cargar={vistaPruebaRam} />
      {:else}
        <VistaDiferida cargar={vistaPruebaTeclas} />
      {/if}
    {:else if sesion.estado === 'no_emparejado'}
      <Emparejar />
    {:else if sesion.sinConexion}
      <div class="flex justify-center pt-24"><IndicadorConexion estado="sin_conexion" /></div>
    {:else}
      <Cargando class="pt-24 text-center text-lg" />
    {/if}
  </main>
{/if}
