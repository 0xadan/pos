<script lang="ts">
  import { onMount, setContext, untrack } from 'svelte'
  import { crearClienteCarteles } from '../lib/cartelesApi'
  import Barra from './componentes/Barra.svelte'
  import PieSimple from './componentes/PieSimple.svelte'
  import Esqueleto from './componentes/Esqueleto.svelte'
  import Franja from './componentes/Franja.svelte'
  import Icono from './componentes/Icono.svelte'
  import Secciones from './componentes/Secciones.svelte'
  import { arma, conMas, puedeVer } from './lib/accesoCelular'
  import { crearAvisoFlotante, type Aviso } from './lib/avisos'
  import { cargarCostos } from './lib/costosCelular'
  import { crearFotosCelular } from './lib/fotoRapida'
  import { crearBorradores, crearPublicarCelular, idsDe } from './lib/publicarCelular'
  import { crearCostosVistos, type Mayorista } from './lib/mayorista'
  import { crearControl } from './lib/controlGondola'
  import { seCorto } from './lib/anotarProducto'
  import { cargarCuentasMas, type CuentasMas } from './lib/cuentasMas'
  import { catalogoConCopia } from './lib/catalogoConCopia'
  import { crearCatalogo } from './lib/fichaCelular'
  import ContarStock from './vistas/ContarStock.svelte'
  import ControlGondola from './vistas/ControlGondola.svelte'
  import Datos from './vistas/Datos.svelte'
  import ElDia from './vistas/ElDia.svelte'
  import PorVencer from './vistas/PorVencer.svelte'
  import { crearRecorrida } from './stores/recorrida.svelte'
  import { crearTablero } from './stores/tablero.svelte'
  import { crearCobrosApp } from './stores/cobrosApp'
  import Vender from './vistas/Vender.svelte'
  import { SECCIONES, seccionDe } from './secciones'
  import type { Celular } from './stores/celular.svelte'
  import Alta from './vistas/Alta.svelte'
  import AltaSimple from './vistas/AltaSimple.svelte'
  import EtiquetasSimple from './vistas/EtiquetasSimple.svelte'
  import FichaSimple from './vistas/FichaSimple.svelte'
  import InicioSimple from './vistas/InicioSimple.svelte'
  import CartelesSimple from './vistas/CartelesSimple.svelte'
  import OfertaBorrador from './vistas/OfertaBorrador.svelte'
  import Ofertas from './vistas/Ofertas.svelte'
  import PedidoBorrador from './vistas/PedidoBorrador.svelte'
  import PedidoSugerido from './vistas/PedidoSugerido.svelte'
  import Pedidos from './vistas/Pedidos.svelte'
  import RecibirPedido from './vistas/RecibirPedido.svelte'
  import { crearClienteOfertas } from './lib/ofertasCelular'
  import { crearClientePedidos } from './lib/pedidosCelular'
  import { crearRecepcion } from './lib/recepcion'
  import CompraEncargada from './vistas/CompraEncargada.svelte'
  import VerPrecio from './vistas/VerPrecio.svelte'
  import Asistente from './vistas/Asistente.svelte'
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
  import Publicar from './vistas/Publicar.svelte'
  import QuienSos from './vistas/QuienSos.svelte'
  import PasarCaja from './vistas/PasarCaja.svelte'
  import SinSistema from './vistas/SinSistema.svelte'
  import { cambioDeVenta, seVeSinSistema, SIN_SISTEMA } from './lib/rutaSinSistema'
  import SinConexion from './vistas/SinConexion.svelte'
  import Vincular from './vistas/Vincular.svelte'

  let { app }: { app: Celular } = $props()

  // svelte-ignore state_referenced_locally
  const { almacen, venta, deuda } = crearCobrosApp(app.api)
  // svelte-ignore state_referenced_locally
  const sinSistema = app.sinSistema
  // Viven acá para que un reintento repita la clave aunque se haya cambiado de pantalla.
  // svelte-ignore state_referenced_locally
  const ofertas = crearClienteOfertas(app.api, () => crypto.randomUUID())
  // svelte-ignore state_referenced_locally
  const pedidosApi = crearClientePedidos(app.api, () => crypto.randomUUID())
  // svelte-ignore state_referenced_locally
  const recepcion = crearRecepcion(app.api)
  // svelte-ignore state_referenced_locally
  const anotaciones = app.anotaciones
  // svelte-ignore state_referenced_locally
  const compras = app.compras
  // svelte-ignore state_referenced_locally
  const fotos = crearFotosCelular({ api: { pedir: app.api.pedir, fetch: app.fetch }, cola: anotaciones })
  // svelte-ignore state_referenced_locally
  const publicar = crearPublicarCelular({ pedir: app.api.pedir, fetch: app.fetch })
  const porPublicar = crearBorradores()
  // svelte-ignore state_referenced_locally
  const tablero = crearTablero(app.api)
  const recorrida = crearRecorrida()
  // svelte-ignore state_referenced_locally
  const control = crearControl({ cola: anotaciones, productos: app.productos, recorrida, sinRed: () => sinRed })
  // svelte-ignore state_referenced_locally
  const guardarCostoVisto = crearCostosVistos({ api: app.api, nuevaClave: () => crypto.randomUUID(), sinRed: () => sinRed, anotar: anotaciones.anotar })
  // svelte-ignore state_referenced_locally
  const mayorista: Mayorista = { sugerido: app.copia.sugerido, proveedores: proveedoresDeCosto, guardar: guardarCostoVisto }
  async function proveedoresDeCosto(): Promise<{ id: number; nombre: string }[]> {
    try {
      if (!sinRed) return await pedidosApi.proveedores()
    } catch (e) {
      if (!seCorto(e) || !app.copia.conCostos) throw e
    }
    return app.copia.proveedores
  }
  // Lo que ya se sabe del producto que se va a cargar.
  let previo = $state.raw<{ codigo?: string; nombre?: string; fijo?: boolean; sugerido?: boolean }>({})
  let quien: number | null = null
  let recorre: number | null = null
  $effect(() => {
    const id = app.vista.pantalla === 'secciones' ? (app.vista.operador?.usuarioId ?? null) : null
    if (id === quien) return
    const salio = quien !== null
    quien = id
    untrack(() => {
      // La cuenta del control sigue si vuelve la misma persona (se venció el PIN).
      if (id !== null && id !== recorre) {
        recorrida.olvidar()
        recorre = id
      }
      // Lo que se empezó a cargar es de quien lo empezó.
      previo = {}
      porPublicar.olvidar()
      // Al salir, no al entrar: el Inicio de quien entra ya empezó a cargar.
      if (salio) tablero.olvidar()
      if (id === null) {
        venta.reiniciar()
        deuda.reiniciar()
      }
      // El Encargado no cobra: lo que haya quedado en el celular es de otra persona.
      else if (app.vista.operador?.rol === 'ENCARGADO') return
      // Quedó un cobro sin saber o en espera: se vuelve ahí.
      else if (venta.pendiente() !== null) location.hash = '#/mas/vender'
      else if (deuda.pendiente() !== null) location.hash = `#/mas/clientes/${deuda.pendiente()}/cobrar`
      // Una venta sin sistema a medias se termina primero.
      else if (sinSistema.ticket !== null) location.hash = SIN_SISTEMA
    })
  })

  let hash = $state(location.hash)
  const vista = $derived(app.vista)
  const sinRed = $derived(vista.franja === 'sin_red')
  const rol = $derived(vista.operador?.rol ?? 'CAJERO')
  // Sin conexión y sin nadie adentro se consulta con la copia (lámina 04g). Al abrir la app, directo; desde el PIN o
  // «¿Quién sos?», con su botón.
  let quiereConsultar = $state(false)
  const puedeConsultar = $derived(sinRed && app.copia.hay)
  /** La compra encargada: también al abrir la app sin conexión, aunque la copia de datos todavía no se haya leído. */
  const enCompra = $derived.by(() => {
    const [a, id] = hash.replace(/^#\//, '').split('/')
    return a === 'compra' && Number(id) > 0 && (consultando || vista.pantalla === 'sin_conexion' || (vista.pantalla === 'secciones' && conMas(rol)))
  })
  const consultando = $derived(
    puedeConsultar && (vista.pantalla === 'sin_conexion' || (quiereConsultar && (vista.pantalla === 'pin' || vista.pantalla === 'quien_sos'))),
  )
  $effect(() => {
    if (!sinRed) quiereConsultar = false
  })
  const simple = $derived(vista.pantalla === 'secciones' && vista.operador?.vistaSimple === true)
  const pedidas = $derived(hash.replace(/^#\//, '').split('/'))

  // ── Vender sin sistema (RF-95, láminas 04h) ──
  const enCurso = $derived(sinSistema.ticket !== null || sinSistema.hecha !== null)
  const hayPendiente = $derived(venta.pendiente() !== null)
  const verSinSistema = $derived(
    pedidas[0] === 'sin-sistema' &&
      seVeSinSistema({ pantalla: vista.pantalla, rol: vista.operador?.rol ?? null, sinRed, enCurso, hayPendiente: hayPendiente && pedidas[1] !== 'guardadas' }),
  )
  const porError = $derived(sinSistema.porError.length)
  const sinPasar = $derived(!sinRed && (sinSistema.resumen.cantidad > 0 || porError > 0) ? { ...sinSistema.resumen, porError } : undefined)
  const volverAlTicket = $derived(!sinRed && sinSistema.ticket !== null && conMas(rol) ? () => (location.hash = SIN_SISTEMA) : undefined)
  const guardadas = $derived(sinSistema.guardadas.length > 0 ? sinSistema.resumen : undefined)
  $effect(() => {
    const a = cambioDeVenta({
      partes: pedidas,
      rol: vista.pantalla === 'secciones' ? rol : null,
      sinRed,
      hayCopia: app.copia.hay,
      enCurso,
      enLineaLibre: venta.fase === 'libre' && (venta.ticket?.items.length ?? 0) === 0 && venta.pendiente() === null,
    })
    if (a !== null) location.replace(a)
  })
  function salirDeSinSistema(): void {
    // Sin nadie adentro se vuelve a consultar precios.
    if (!vista.operador) quiereConsultar = sinRed
    location.hash = vista.operador ? (simple ? '#/inicio' : '#/mas') : '#/productos'
  }
  setContext('celular-simple', () => simple)
  let ahora = $state.raw(new Date())
  onMount(() => {
    const reloj = setInterval(() => (ahora = new Date()), 30_000)
    return () => clearInterval(reloj)
  })
  setContext('celular-copia', () => ({
    sinRed,
    cambios: { porSubir: anotaciones.porSubir.length, rechazados: anotaciones.rechazadas.length, enviando: anotaciones.enviando },
    cuando: app.copia.cuando,
    ahora: app.copia.cuando !== null && app.copia.cuando > ahora ? app.copia.cuando : ahora,
    // Solo en la portada de cada sección: adentro se podría perder lo que se está cargando.
    tocable: !partes[1] && !escaner && !enCompra && !verSinSistema && (consultando || (vista.pantalla === 'secciones' && (!simple || partes[0] === '' || partes[0] === 'inicio'))),
  }))
  // Lo que esa persona no puede ver vuelve a Inicio.
  const partes = $derived(puedeVer(rol, pedidas) ? pedidas : ['inicio'])
  // Ofertas y Pedidos entran por Compras en la vista común.
  const seccion = $derived(SECCIONES.find((s) => s.id === seccionDe(`#/${partes.join('/')}`))!)
  const escaner = $derived(partes[0] === 'escanear')
  const enAsistente = $derived(partes[0] === 'asistente')
  /** Las ofertas que se están publicando; null si la dirección no las dice bien. */
  const enPublicar = $derived(partes[0] === 'publicar' ? idsDe(partes[1]) : null)
  const vendiendo = $derived(partes[0] === 'mas' && partes[1] === 'vender')
  const deOfertas = $derived(partes[0] === 'ofertas' || partes[1] === 'ofertas')
  const dePedidos = $derived(partes[0] === 'pedidos' || partes[1] === 'pedidos')
  // Lo que en la vista simple entra por «Más» o por Pedidos, con las pantallas de la vista común.
  const verFaltantes = $derived((partes[0] === 'pedidos' || partes[0] === 'mas') && partes[1] === 'faltantes')
  const verDia = $derived(partes[1] === 'hoy' && (partes[0] === 'inicio' || partes[0] === 'mas'))
  const verVencen = $derived((partes[0] === 'productos' || partes[0] === 'mas') && partes[1] === 'vencen')
  const verNotas = $derived(partes[0] === 'mas' && partes[1] === 'notas')
  const enConteo = $derived(partes[0] === 'mas' && partes[1] === 'conteo')
  // Adentro de una oferta o un pedido no está la barra de abajo.
  const enBorrador = $derived((partes[0] === 'ofertas' || partes[0] === 'pedidos') && !!partes[1] && !verFaltantes)
  const listado = (que: 'ofertas' | 'pedidos') => (simple ? `#/${que}` : `#/compras/${que}`)
  // Las pantallas de «Más» que no llevan la barra de abajo.
  const deMas = $derived(partes[0] === 'mas' && ['clientes', 'cobros', 'avisos', 'datos', 'pasar'].includes(partes[1]))

  let cuentasMas = $state.raw<CuentasMas>({})
  $effect(() => {
    if (vista.operador && conMas(rol) && seccion.id === 'mas' && !partes[1]) {
      const como = rol
      untrack(() => void cargarCuentasMas(app.api, como, almacen).then((c) => (cuentasMas = c)))
    }
  })
  const catalogo = $derived(catalogoConCopia(crearCatalogo(app.api, rol), app.copia, () => sinRed, app.revisarConexion))

  function nuevo(p: typeof previo): void {
    previo = p
    location.hash = '#/productos/nuevo'
  }

  let aviso = $state.raw<Aviso | null>(null)
  const flotante = crearAvisoFlotante((a) => (aviso = a))
  const avisar = flotante.avisar
  // Donde hay botones abajo (vender, la cámara, el alta) los avisos van arriba.
  const avisoArriba = $derived(simple || enPublicar !== null || escaner || enCompra || enConteo || vendiendo || enAsistente || verSinSistema || partes[1] === 'nuevo')

  function alNavegar(): void {
    // Al salir del alta se olvida con qué se había empezado.
    if (hash.startsWith('#/productos/nuevo') && !location.hash.startsWith('#/productos/nuevo')) previo = {}
    hash = location.hash
    flotante.navego()
  }

  // Al entrar otra persona se arranca en Inicio.
  $effect(() => {
    if (vista.pantalla !== 'secciones' && vista.pantalla !== 'cargando' && !consultando && !enCompra && !verSinSistema) {
      if (location.hash.startsWith('#/')) history.replaceState(null, '', location.pathname)
      hash = ''
    }
  })

  onMount(() => app.abrir())
</script>

<svelte:window onhashchange={alNavegar} />

<div class="app" class:simple>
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
    {:else if verSinSistema}
      <SinSistema
        venta={sinSistema}
        partes={pedidas.slice(1)}
        {rol}
        franja={vista.franja}
        hayCopia={app.copia.hay}
        {hayPendiente}
        {catalogo}
        productos={app.productos}
        {avisar}
        elegirVendedor={(v) => app.elegirVendedor(v)}
        salir={salirDeSinSistema}
      />
    {:else if enCompra}
      {#key partes[1]}
        <CompraEncargada
          id={Number(partes[1])}
          terminando={partes[2] === 'terminar'}
          {compras}
          {catalogo}
          franja={vista.franja}
          {avisar}
          inicio={vista.operador ? '#/inicio' : '#/productos'}
        />
      {/key}
    {:else if consultando}
      {#if escaner}
        <Escaner {anotaciones} {control} modoInicial={partes[1] === 'mayorista' ? 'Mayorista' : 'Consultar'} {catalogo} productos={app.productos} {avisar} soloConsultar mayorista={app.copia.conCostos ? mayorista : undefined} fotos={app.copia.conCostos ? fotos : undefined} />
      {:else if partes[0] === 'mas' && partes[1] === 'datos'}
        <Datos {anotaciones} operador={vista.operador} copia={app.copia} franja={vista.franja} probando={app.probando} probar={() => void app.probar()} />
      {:else if partes[0] === 'productos' && Number(partes[1]) > 0}
        {#key partes[1]}
          <Ficha {anotaciones} id={Number(partes[1])} rol="CAJERO" {catalogo} productos={app.productos} franja={vista.franja} {avisar} />
        {/key}
      {:else}
        <Productos compras={compras.lista} {catalogo} franja={vista.franja} {nuevo} volver={quiereConsultar ? () => (quiereConsultar = false) : undefined} vender={() => (location.hash = SIN_SISTEMA)} enDuda={hayPendiente} />
      {/if}
    {:else if vista.pantalla === 'sin_conexion'}
      <SinConexion probando={app.probando} probar={() => void app.probar()} />
    {:else if vista.pantalla === 'dado_de_baja'}
      <NoVinculado ventas={sinSistema.resumen.cantidad} vincular={() => app.vincularDeNuevo()} />
    {:else if vista.pantalla === 'quien_sos'}
      <QuienSos
        personas={app.personas}
        errorPersonas={app.errorPersonas}
        {sinRed}
        cargar={() => app.cargarPersonas()}
        entrar={(id, pin) => app.entrar(id, pin)}
        consultar={puedeConsultar ? () => (quiereConsultar = true) : undefined}
      />
    {:else if vista.pantalla === 'pin' && vista.persona}
      <PinDeNuevo
        persona={vista.persona}
        vencido={app.vencido}
        {sinRed}
        entrar={(id, pin) => app.entrar(id, pin)}
        cambiar={() => void app.cambiarDePersona()}
        consultar={puedeConsultar ? () => (quiereConsultar = true) : undefined}
      />
    {:else if vista.operador}
      {#if partes[0] === 'mas' && partes[1] === 'pasar'}
        <PasarCaja venta={sinSistema} {rol} franja={vista.franja} salir={() => (location.hash = simple ? '#/inicio' : '#/mas')} />
      {:else if enAsistente}
        <Asistente api={app.api} franja={vista.franja} {simple} alVencer={app.revisarConexion} />
      {:else if enPublicar !== null}
        {#key partes[1]}
          <Publicar ids={enPublicar} api={app.api} {publicar} borradores={porPublicar} franja={vista.franja} {avisar} alVencer={app.revisarConexion} />
        {/key}
      {:else if verDia}
        <ElDia {tablero} franja={vista.franja} volver={simple ? '#/mas' : '#/inicio'} />
      {:else if verVencen}
        <PorVencer api={app.api} franja={vista.franja} volver={simple ? '#/mas' : '#/inicio'} />
      {:else if verFaltantes}
        <PantallaFaltantes api={app.api} franja={vista.franja} />
      {:else if verNotas}
        <PantallaInicio {anotaciones} api={app.api} franja={vista.franja} {avisar} soloNotas />
      {:else if partes[0] === 'mas' && partes[1] === 'datos'}
        <Datos {anotaciones} operador={vista.operador} copia={app.copia} franja={vista.franja} probando={app.probando} probar={() => void app.probar()} />
      {:else if enConteo}
        <ContarStock api={app.api} {catalogo} {rol} franja={vista.franja} {avisar} />
      {:else if deOfertas && enBorrador}
        {#key partes[1]}
          <OfertaBorrador
            id={Number(partes[1]) > 0 ? Number(partes[1]) : null}
            api={app.api}
            {ofertas}
            {catalogo}
            yo={vista.operador.nombre}
            franja={vista.franja}
            {avisar}
            listado={listado('ofertas')}
          />
        {/key}
      {:else if deOfertas}
        <Ofertas {ofertas} yo={vista.operador.nombre} comun={!simple} franja={vista.franja} />
      {:else if partes[0] === 'pedidos' && Number(partes[1]) > 0 && partes[2] === 'recibir' && rol === 'DUENO'}
        {#key partes[1]}
          <RecibirPedido id={Number(partes[1])} api={app.api} franja={vista.franja} {avisar} listado={listado('pedidos')} />
        {/key}
      {:else if dePedidos && enBorrador}
        {#key partes[1]}
          {#if rol === 'DUENO'}
            <PedidoSugerido
              id={Number(partes[1]) > 0 ? Number(partes[1]) : null}
              api={app.api}
              pedidos={pedidosApi}
              {catalogo}
              yo={vista.operador}
              franja={vista.franja}
              {avisar}
              listado={listado('pedidos')}
              mandada={() => compras.actualizar()}
            />
          {:else}
            <PedidoBorrador
              id={Number(partes[1]) > 0 ? Number(partes[1]) : null}
              api={app.api}
              pedidos={pedidosApi}
              {catalogo}
              yo={vista.operador.nombre}
              franja={vista.franja}
              {avisar}
              listado={listado('pedidos')}
            />
          {/if}
        {/key}
      {:else if dePedidos}
        <Pedidos pedidos={pedidosApi} recepcion={rol === 'DUENO' ? recepcion : undefined} yo={vista.operador.nombre} comun={!simple} franja={vista.franja} />
      {:else if partes[0] === 'imprimir' && partes[1] === 'control'}
        <ControlGondola api={app.api} {catalogo} {control} franja={vista.franja} {avisar} />
      {:else if partes[0] === 'imprimir' && partes[1] === 'carteles' && (simple || rol === 'ENCARGADO')}
        <CartelesSimple publica={rol === 'DUENO'} api={app.api} pedirCrudo={app.fetch} franja={vista.franja} />
      {:else if escaner && partes[1] === 'foto' && rol === 'DUENO' && Number(partes[2]) > 0}
        <Escaner {anotaciones} modoInicial="Foto" fotoDe={Number(partes[2])} {fotos} {rol} {catalogo} productos={app.productos} {avisar} />
      {:else if escaner}
        <Escaner {anotaciones} modoInicial={partes[1] === 'etiqueta' ? 'Etiqueta' : partes[1] === 'mayorista' ? 'Mayorista' : partes[1] === 'control' ? 'Control' : 'Consultar'} {control} mayorista={arma(rol) ? mayorista : undefined} fotos={rol === 'DUENO' ? fotos : undefined} {rol} {catalogo} productos={app.productos} {avisar} {nuevo} />
      {:else if vendiendo}
        <Vender sinSistema={app.copia.hay ? () => (location.hash = SIN_SISTEMA) : undefined} {volverAlTicket} {venta} sub={partes[2]} {rol} franja={vista.franja} {catalogo} productos={app.productos} {avisar} {nuevo} />
      {:else if simple && partes[0] === 'precio'}
        <VerPrecio {partes} franja={vista.franja} {catalogo} {nuevo} />
      {:else if simple && partes[0] === 'productos' && partes[1] === 'nuevo'}
        <AltaSimple api={app.api} {previo} {rol} {catalogo} productos={app.productos} franja={vista.franja} />
      {:else if simple && partes[0] === 'productos' && Number(partes[1]) > 0}
        {#key partes[1]}
          <FichaSimple {anotaciones} api={app.api} id={Number(partes[1])} {rol} {catalogo} productos={app.productos} franja={vista.franja} />
        {/key}
      {:else if simple && partes[0] === 'productos'}
        <VerPrecio partes={['precio', 'buscar']} franja={vista.franja} {catalogo} {nuevo} />
      {:else if simple && partes[0] === 'imprimir' && partes[1] !== 'carteles'}
        <EtiquetasSimple {catalogo} productos={app.productos} franja={vista.franja} {avisar} />
      {:else if simple && (seccion.id === 'inicio' || seccion.id === 'compras' || (seccion.id === 'mas' && !conMas(rol)))}
        <InicioSimple compras={compras.lista} operador={vista.operador} franja={vista.franja} cambiar={() => void app.cambiarDePersona()} {avisar} {sinPasar} vendeSinRed={app.copia.hay} {hayPendiente} {volverAlTicket} />
      {:else if seccion.id === 'productos' && partes[1] === 'nuevo'}
        <Alta api={app.api} {rol} {previo} {catalogo} productos={app.productos} franja={vista.franja} {avisar} />
      {:else if seccion.id === 'productos' && Number(partes[1]) > 0}
        {#key partes[1]}
          <Ficha
            {anotaciones}
            {fotos}
            id={Number(partes[1])}
            {rol}
            {catalogo}
            productos={app.productos}
            franja={vista.franja}
            {avisar}
            costos={rol === 'ENCARGADO' ? async () => (await cargarCostos(app.api, Number(partes[1]))).cotizaciones : undefined}
          />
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
          ofertas={rol !== 'CAJERO' ? async () => (await crearClienteCarteles(app.api, app.fetch).vigentes()).carteles.length : undefined}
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
          {simple}
          operador={vista.operador}
          nombre={vista.nombre ?? ''}
          vinculado={vista.vinculado}
          instalada={app.instalada}
          cambiar={() => void app.cambiarDePersona()}
          instalar={() => void app.instalar()}
          cuentas={cuentasMas}
          copia={app.copia.cuando}
          {guardadas}
          puedePasar={!sinRed}
          {porError}
        />
      {:else if seccion.id === 'compras'}
        <PantallaFaltantes api={app.api} franja={vista.franja} conPestanas={rol !== 'CAJERO'} />
      {:else}
        <PantallaInicio compras={compras.lista} {anotaciones} api={app.api} franja={vista.franja} {avisar} encargado={rol === 'ENCARGADO'} asistente={rol === 'DUENO'} tablero={rol === 'DUENO' ? tablero : undefined} sinPasar={rol === 'ENCARGADO' ? undefined : sinPasar} {volverAlTicket} />
      {/if}
      {#if simple && (verDia || verVencen || verFaltantes || (seccion.id === 'mas' && conMas(rol) && !vendiendo && !enConteo && partes[1] !== 'pasar'))}<PieSimple />{/if}
    {/if}
  </div>
  {#if vista.pantalla === 'secciones' && !simple && !app.verInstalar && !escaner && !enCompra && !vendiendo && !enAsistente && enPublicar === null && !verSinSistema && !verDia && !enConteo && !deMas && !enBorrador && partes[1] !== 'nuevo'}<Secciones actual={seccion.id} />{/if}
  {#if aviso && (vista.operador || consultando || enCompra)}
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
