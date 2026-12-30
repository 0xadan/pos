<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { crearClienteCarteles } from '../lib/cartelesApi'
  import Barra from './componentes/Barra.svelte'
  import Esqueleto from './componentes/Esqueleto.svelte'
  import Franja from './componentes/Franja.svelte'
  import Icono from './componentes/Icono.svelte'
  import Secciones from './componentes/Secciones.svelte'
  import { crearAvisoFlotante, type Aviso } from './lib/avisos'
  import { cargarCuentasMas, type CuentasMas } from './lib/cuentasMas'
  import { crearCatalogo } from './lib/fichaCelular'
  import { crearCobrosApp } from './stores/cobrosApp'
  import Vender from './vistas/Vender.svelte'
  import { SECCIONES, seccionDe } from './secciones'
  import type { Celular } from './stores/celular.svelte'
  import Alta from './vistas/Alta.svelte'
  import Avisos from './vistas/Avisos.svelte'
  import Clientes from './vistas/Clientes.svelte'
  import CobrarDeuda from './vistas/CobrarDeuda.svelte'
  import CuentaCliente from './vistas/CuentaCliente.svelte'
  import PantallaCobros from './vistas/PantallaCobros.svelte'
  import PantallaFaltantes from './vistas/PantallaFaltantes.svelte'
  import PantallaInicio from './vistas/PantallaInicio.svelte'
  import Carteles from './vistas/Carteles.svelte'
  import Escaner from './vistas/Escaner.svelte'
  import Etiquetas from './vistas/Etiquetas.svelte'
  import Ficha from './vistas/Ficha.svelte'
  import Instalar from './vistas/Instalar.svelte'
  import Mas from './vistas/Mas.svelte'
  import NoVinculado from './vistas/NoVinculado.svelte'
  import PinDeNuevo from './vistas/PinDeNuevo.svelte'
  import Productos from './vistas/Productos.svelte'
  import QuienSos from './vistas/QuienSos.svelte'
  import SinConexion from './vistas/SinConexion.svelte'
  import Vincular from './vistas/Vincular.svelte'

  let { app }: { app: Celular } = $props()

  // svelte-ignore state_referenced_locally
  const { almacen, venta, deuda } = crearCobrosApp(app.api)
  let quien: number | null = null
  $effect(() => {
    const id = app.vista.pantalla === 'secciones' ? (app.vista.operador?.usuarioId ?? null) : null
    if (id === quien) return
    quien = id
    untrack(() => {
      if (id === null) {
        venta.reiniciar()
        deuda.reiniciar()
      }
      // Quedó un cobro sin saber o en espera: se vuelve ahí.
      else if (venta.pendiente() !== null) location.hash = '#/mas/vender'
      else if (deuda.pendiente() !== null) location.hash = `#/mas/clientes/${deuda.pendiente()}/cobrar`
    })
  })

  let hash = $state(location.hash)
  const seccion = $derived(SECCIONES.find((s) => s.id === seccionDe(hash))!)
  const vista = $derived(app.vista)
  const sinRed = $derived(vista.franja === 'sin_red')
  const partes = $derived(hash.replace(/^#\//, '').split('/'))
  const escaner = $derived(partes[0] === 'escanear')
  const vendiendo = $derived(partes[0] === 'mas' && partes[1] === 'vender')
  const rol = $derived(vista.operador?.rol ?? 'CAJERO')
  // Las pantallas de «Más» que no llevan la barra de abajo.
  const deMas = $derived(partes[0] === 'mas' && ['clientes', 'cobros', 'avisos'].includes(partes[1]))

  let cuentasMas = $state.raw<CuentasMas>({})
  $effect(() => {
    if (vista.operador && seccion.id === 'mas' && !partes[1]) {
      const como = rol
      untrack(() => void cargarCuentasMas(app.api, como, almacen).then((c) => (cuentasMas = c)))
    }
  })
  const catalogo = $derived(crearCatalogo(app.api, rol))

  // Lo que ya se sabe del producto que se va a cargar.
  let previo = $state.raw<{ codigo?: string; nombre?: string; fijo?: boolean; sugerido?: boolean }>({})
  function nuevo(p: typeof previo): void {
    previo = p
    location.hash = '#/productos/nuevo'
  }

  let aviso = $state.raw<Aviso | null>(null)
  const flotante = crearAvisoFlotante((a) => (aviso = a))
  const avisar = flotante.avisar
  // Donde hay botones abajo (vender, la cámara, el alta) los avisos van arriba.
  const avisoArriba = $derived(escaner || vendiendo || partes[1] === 'nuevo')

  function alNavegar(): void {
    hash = location.hash
    flotante.navego()
  }

  // Al entrar otra persona se arranca en Inicio.
  $effect(() => {
    if (vista.pantalla !== 'secciones' && vista.pantalla !== 'cargando') {
      if (location.hash.startsWith('#/')) history.replaceState(null, '', location.pathname)
      hash = ''
    }
  })

  onMount(() => app.abrir())
</script>

<svelte:window onhashchange={alNavegar} />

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
      {#if escaner}
        <Escaner modoInicial={partes[1] === 'etiqueta' ? 'Etiqueta' : 'Consultar'} {rol} {catalogo} productos={app.productos} {avisar} {nuevo} />
      {:else if vendiendo}
        <Vender {venta} sub={partes[2]} {rol} franja={vista.franja} {catalogo} productos={app.productos} {avisar} {nuevo} />
      {:else if seccion.id === 'productos' && partes[1] === 'nuevo'}
        <Alta {previo} {catalogo} productos={app.productos} franja={vista.franja} {avisar} />
      {:else if seccion.id === 'productos' && Number(partes[1]) > 0}
        {#key partes[1]}
          <Ficha id={Number(partes[1])} {rol} {catalogo} productos={app.productos} franja={vista.franja} {avisar} />
        {/key}
      {:else if seccion.id === 'productos'}
        <Productos {catalogo} franja={vista.franja} {nuevo} />
      {:else if seccion.id === 'imprimir' && partes[1] === 'carteles' && rol === 'DUENO'}
        <Carteles api={app.api} pedirCrudo={app.fetch} {catalogo} franja={vista.franja} />
      {:else if seccion.id === 'imprimir'}
        <Etiquetas
          {catalogo}
          productos={app.productos}
          franja={vista.franja}
          ofertas={rol === 'DUENO' ? async () => (await crearClienteCarteles(app.api, app.fetch).vigentes()).carteles.length : undefined}
        />
      {:else if seccion.id === 'mas' && partes[1] === 'clientes' && Number(partes[2]) > 0 && partes[3] === 'cobrar'}
        {#key partes[2]}
          <CobrarDeuda api={app.api} {deuda} id={Number(partes[2])} {rol} franja={vista.franja} />
        {/key}
      {:else if seccion.id === 'mas' && partes[1] === 'clientes' && Number(partes[2]) > 0}
        {#key partes[2]}
          <CuentaCliente api={app.api} id={Number(partes[2])} franja={vista.franja} />
        {/key}
      {:else if seccion.id === 'mas' && partes[1] === 'clientes'}
        <Clientes api={app.api} franja={vista.franja} />
      {:else if seccion.id === 'mas' && partes[1] === 'cobros'}
        <PantallaCobros api={app.api} franja={vista.franja} />
      {:else if seccion.id === 'mas' && partes[1] === 'avisos' && rol === 'DUENO'}
        <Avisos api={app.api} {almacen} franja={vista.franja} />
      {:else if seccion.id === 'mas'}
        <Barra titulo={seccion.texto} />
        <Franja estado={vista.franja} />
        <Mas
          operador={vista.operador}
          nombre={vista.nombre ?? ''}
          vinculado={vista.vinculado}
          instalada={app.instalada}
          cambiar={() => void app.cambiarDePersona()}
          instalar={() => void app.instalar()}
          cuentas={cuentasMas}
        />
      {:else if seccion.id === 'compras'}
        <PantallaFaltantes api={app.api} franja={vista.franja} />
      {:else}
        <PantallaInicio api={app.api} franja={vista.franja} {avisar} />
      {/if}
    {/if}
  </div>
  {#if vista.pantalla === 'secciones' && !app.verInstalar && !escaner && !vendiendo && !deMas && partes[1] !== 'nuevo'}<Secciones actual={seccion.id} />{/if}
  {#if aviso && vista.operador}
    <div class="aviso" class:arriba={avisoArriba} role="status">
      <Icono nombre="ok" /><span class="t">{aviso.texto}</span>
      {#if aviso.deshacer}
        <button
          type="button"
          onclick={() => {
            const deshacer = aviso?.deshacer
            flotante.cerrar()
            deshacer?.()
          }}>Deshacer</button
        >
      {/if}
    </div>
  {/if}
  {#if app.nuevaVersion}
    <div class="aviso" class:arriba={avisoArriba} role="status">
      <span class="t">Hay una versión nueva.</span>
      <button type="button" onclick={() => app.actualizar()}>Actualizar</button>
    </div>
  {/if}
</div>
