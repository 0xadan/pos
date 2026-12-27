<script lang="ts">
  // Muestra de las piezas de components/base, ordenada como las láminas S1–S4. Solo en desarrollo (#/muestra-base);
  // #/muestra-base/s1 … s4 abre esa hoja. Sirve para comparar lado a lado con el lienzo «POS desde cero».
  import { SvelteSet } from 'svelte/reactivity'
  import { onMount } from 'svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import BloqueFicha from '../components/base/BloqueFicha.svelte'
  import Boton, { type VarianteBoton } from '../components/base/Boton.svelte'
  import Buscador from '../components/base/Buscador.svelte'
  import Campo from '../components/base/Campo.svelte'
  import CampoCodigo from '../components/base/CampoCodigo.svelte'
  import CampoPin from '../components/base/CampoPin.svelte'
  import Casilla from '../components/base/Casilla.svelte'
  import Circulos from '../components/base/Circulos.svelte'
  import Contador from '../components/base/Contador.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Estado from '../components/base/Estado.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import EtiquetaModo from '../components/base/EtiquetaModo.svelte'
  import EtiquetaRubro from '../components/base/EtiquetaRubro.svelte'
  import FilaBotones from '../components/base/FilaBotones.svelte'
  import Icono from '../components/base/Icono.svelte'
  import { ICONOS, type NombreIcono } from '../components/base/iconos'
  import ItemLista from '../components/base/ItemLista.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import Lista from '../components/base/Lista.svelte'
  import Llave from '../components/base/Llave.svelte'
  import Menu from '../components/base/Menu.svelte'
  import type { ItemMenu } from '../components/base/menu'
  import MenuLateral from '../components/base/MenuLateral.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Pestanas from '../components/base/Pestanas.svelte'
  import Tabla from '../components/base/Tabla.svelte'
  import type { ColumnaTabla } from '../components/base/tabla'
  import TarjetaNumero from '../components/base/TarjetaNumero.svelte'
  import Tecla from '../components/base/Tecla.svelte'
  import Ventana from '../components/base/Ventana.svelte'
  import VentanaPin from '../components/base/VentanaPin.svelte'
  import { NAV_GESTION } from '../lib/gestion'

  // Como una pantalla de gestión: Esc cierra las ventanas (en la zona de caja lo resuelve teclado/caja.ts).
  onMount(() => void (document.documentElement.dataset.zona = 'gestion'))

  const hojaDe = (): string => location.hash.split('/')[2] ?? 's1'
  let hoja = $state(hojaDe())

  const COLORES: readonly { titulo: string; nota: string; muestras: readonly [string, string, string][] }[] = [
    {
      titulo: 'Colores de marca',
      nota: 'El amarillo no se usa en botones ni avisos: así el total siempre es lo que más se ve.',
      muestras: [
        ['Azul', 'bg-azul', 'Menú, botón principal, encabezados de sección, foco'],
        ['Azul oscuro', 'bg-azul-oscuro', 'Texto sobre amarillo, borde de ventanas'],
        ['Amarillo', 'bg-amarillo', 'Solo el total, el precio y dónde estás en el menú'],
        ['Amarillo claro', 'bg-amarillo-claro', 'Reservado: fondo de un precio recién cambiado'],
        ['Azul claro', 'bg-azul-claro', 'Renglón elegido o último escaneado'],
        ['Azul muy claro', 'bg-azul-muy-claro', 'Fondo de avisos informativos'],
      ],
    },
    {
      titulo: 'Neutros',
      nota: 'Un solo modo: claro. Sin sombras; los paneles se separan con una línea.',
      muestras: [
        ['Fondo', 'bg-fondo', 'Detrás de los paneles'],
        ['Superficie', 'bg-superficie', 'Paneles, tablas, campos'],
        ['Línea', 'bg-linea', 'Borde de paneles y renglones'],
        ['Borde de control', 'bg-borde-control', 'Campos y botones (contraste 3:1)'],
        ['Tinta', 'bg-tinta', 'Texto principal'],
        ['Tinta suave', 'bg-tinta-suave', 'Texto secundario, rótulos'],
      ],
    },
    {
      titulo: 'Estados',
      nota: 'Nunca solo color: cada estado lleva ícono y palabra.',
      muestras: [
        ['Listo', 'bg-listo', 'Cobrado, guardado, facturado'],
        ['Atención', 'bg-atencion', 'Sin facturar, por vencer, en trámite'],
        ['Error', 'bg-error', 'Falló, rechazado, dar de baja'],
        ['Apagado', 'bg-apagado', 'Sin internet, función apagada'],
      ],
    },
  ]
  const LETRAS: readonly [string, string, string][] = [
    ['Total · 44 / 900', '$30.632,50', 'text-total font-black tracking-[-0.03em]'],
    ['Precio · 32 / 900', '$3.950', 'text-precio font-black tracking-[-0.03em]'],
    ['Título de pantalla · 19 / 800', 'Productos', 'text-pantalla font-extrabold tracking-[-0.01em]'],
    ['Título de panel · 16 / 800', 'Parte 2 · Transferencia', 'text-panel font-extrabold'],
    ['Texto · 14 / 400 a 700', 'Yerba Playadito 1 kg', 'text-texto font-medium'],
    ['Control · 13,5 / 600', 'Consultar precio', 'text-control font-semibold'],
    ['Rótulo y detalle · 12,5', '$14.900 el kilo · cambió hace 5 días', 'text-detalle font-medium'],
    ['Encabezado de tabla · 12 / 700', 'Cantidad · Producto · Importe', 'text-minimo font-bold'],
  ]
  const ALTURAS: readonly [string, string][] = [
    ['28 · en renglón', 'h-7'],
    ['34 · campo', 'h-8.5'],
    ['36 · botón', 'h-9'],
    ['40 · código', 'h-10'],
    ['62 · cobrar', 'h-15.5'],
  ]

  const BOTONES: readonly { variante: VarianteBoton; texto: string; icono?: NombreIcono }[] = [
    { variante: 'principal', texto: 'Guardar', icono: 'listo' },
    { variante: 'secundario', texto: 'Consultar precio', icono: 'precio' },
    { variante: 'fantasma', texto: 'No, gracias' },
    { variante: 'peligro', texto: 'Dar de baja' },
    { variante: 'peligro-lleno', texto: 'Anular la venta' },
  ]

  let medio = $state('transferencia')
  let cuenta = $state('local')
  let imprimir = $state(true)
  let facturar = $state(false)
  let fiado = $state(true)
  let stock = $state(false)
  let rubro = $state('Gaseosas')
  let pin = $state('12')

  interface Producto {
    id: number
    nombre: string
    rubro: string
    cambio: string
    precio: string
  }
  const PRODUCTOS: readonly Producto[] = [
    { id: 1, nombre: 'Coca-Cola 2,25 L', rubro: 'Almacén', cambio: 'hace 7 días', precio: '$3.950' },
    { id: 2, nombre: 'Yerba Playadito 1 kg', rubro: 'Almacén', cambio: 'ayer', precio: '$4.650' },
    { id: 3, nombre: 'Jamón cocido Paladini', rubro: 'Fiambrería', cambio: 'hace 5 días', precio: '$14.900/kg' },
    { id: 4, nombre: 'Tomate redondo', rubro: 'Verdulería', cambio: 'hoy', precio: '$2.400/kg' },
  ]
  const COLUMNAS: readonly ColumnaTabla[] = [
    { id: 'nombre', titulo: 'Producto', ordenable: true },
    { id: 'rubro', titulo: 'Rubro', ancho: 90, ordenable: true },
    { id: 'cambio', titulo: 'Cambió', ancho: 90 },
    { id: 'precio', titulo: 'Precio', ancho: 90, derecha: true, ordenable: true },
  ]
  let elegido = $state<number>(2)
  let seleccion = new SvelteSet<number>([2])
  let orden = $state({ columna: 'nombre', descendente: false })

  function marcar(id: number, si: boolean): void {
    if (si) seleccion.add(id)
    else seleccion.delete(id)
  }

  const MENU: readonly ItemMenu[] = [
    { id: 'retiro', texto: 'Retiro de efectivo', icono: 'efectivo' },
    { id: 'ingreso', texto: 'Ingreso de efectivo', icono: 'mas' },
    { id: 'pago', texto: 'Pago a proveedor', icono: 'transferencia' },
    { id: 'cajon', texto: 'Abrir el cajón', icono: 'candado' },
    { id: 'x', texto: 'Cierre X', separador: true },
    { id: 'z', texto: 'Cierre Z' },
    { id: 'usuario', texto: 'Cambiar de usuario', icono: 'usuario', separador: true },
  ]

  let ventana = $state(false)
  let ventanaPin = $state(false)
  let pestana = $state('productos')
  let panel = $state('usados')

  const ITEMS = [{ id: 'caja', texto: 'Caja', href: '#/muestra-base/s4', grupo: 'vender' }, ...NAV_GESTION.map((i) => ({ ...i, href: '#/muestra-base/s4' }))]
</script>

<svelte:window onhashchange={() => (hoja = hojaDe())} />

{#snippet titulo(t: string, sub: string)}
  <header class="flex items-baseline gap-3">
    <h1 class="m-0 text-titular font-extrabold tracking-[-0.01em]">{t}</h1>
    <span class="text-control text-tinta-suave">{sub}</span>
    <span class="flex-1"></span>
    <nav aria-label="Hojas" class="flex gap-2 text-control">
      {#each ['s1', 's2', 's3', 's4'] as h (h)}<a href="#/muestra-base/{h}" class={hoja === h ? 'font-bold' : ''}>{h.toUpperCase()}</a>{/each}
    </nav>
  </header>
{/snippet}

{#snippet nota(t: string)}<p class="m-0 text-detalle text-tinta-suave">{t}</p>{/snippet}

{#snippet dePie(t: string)}<span class="text-minimo whitespace-nowrap text-tinta-suave">{t}</span>{/snippet}

{#snippet seccion(t: string, clase: string, cuerpo: import('svelte').Snippet)}
  <section class="flex min-w-0 flex-col gap-2.5 rounded-bloque border border-linea bg-superficie px-4 py-3.5 {clase}">
    <h2 class="m-0 text-panel font-extrabold">{t}</h2>
    {@render cuerpo()}
  </section>
{/snippet}

<div class="h-screen overflow-auto bg-fondo text-texto text-tinta">
  {#if hoja === 's1'}
    <div class="flex flex-col gap-3 p-5">
      {@render titulo('Colores, letra y medidas', 'Las reglas base de todas las pantallas')}
      <div class="grid grid-cols-2 gap-3">
        {#each [...COLORES] as g (g.titulo)}
          <section class="flex min-w-0 flex-col gap-2.5 rounded-bloque border border-linea bg-superficie px-4 py-3.5">
            <h2 class="m-0 text-panel font-extrabold">{g.titulo}</h2>
            <div class="grid grid-cols-2 gap-x-4 gap-y-2.5">
              {#each g.muestras as [n, clase, uso] (n)}
                <div class="flex items-center gap-2.5">
                  <span class="h-8.5 w-11 shrink-0 rounded-control border border-linea {clase}"></span>
                  <span class="min-w-0"><b class="block text-control">{n}</b><span class="block text-minimo text-tinta-suave">{uso}</span></span>
                </div>
              {/each}
            </div>
            {@render nota(g.nota)}
          </section>
        {/each}
        {#snippet rubros()}
          <div class="grid grid-cols-2 gap-x-4 gap-y-2.5">
            {#each ['Almacén', 'Verdulería', 'Fiambrería', 'Panadería'] as r (r)}
              <div class="flex items-center gap-2"><EtiquetaRubro rubro={r} /><b class="text-control">{r}</b></div>
            {/each}
          </div>
          {@render nota('Color más letra. Solo en el ticket y en los productos rápidos.')}
        {/snippet}
        {@render seccion('Rubros', '', rubros)}
      </div>
      <div class="flex gap-3">
        {#snippet letra()}
          {#each LETRAS as [rotulo, ejemplo, clase] (rotulo)}
            <div class="flex items-baseline gap-3 border-b border-linea-renglon py-0.75">
              <span class="w-37.5 shrink-0 text-minimo text-tinta-suave">{rotulo}</span>
              <span class="whitespace-nowrap {clase}">{ejemplo}</span>
            </div>
          {/each}
        {/snippet}
        {@render seccion('Letra · Inter, números tabulares', 'flex-[1.25]', letra)}
        <div class="flex flex-1 flex-col gap-3">
          {#snippet espacios()}
            <div class="flex items-end gap-4.5">
              {#each [['4', 'size-1'], ['8', 'size-2'], ['12', 'size-3'], ['16', 'size-4'], ['24', 'size-6'], ['32', 'size-8']] as [n, c] (n)}
                <div class="flex flex-col items-center gap-1"><span class="rounded-[2px] bg-azul {c}"></span>{@render dePie(n)}</div>
              {/each}
            </div>
          {/snippet}
          {@render seccion('Espacios', '', espacios)}
          {#snippet esquinas()}
            <div class="flex items-end gap-4.5">
              {#each [['4 · etiqueta', 'rounded-etiqueta'], ['6 · control', 'rounded-control'], ['8 · panel', 'rounded-bloque'], ['10 · ventana', 'rounded-ventana']] as [n, c] (n)}
                <div class="flex flex-col items-center gap-1"><span class="h-9 w-14 border-2 border-azul {c}"></span>{@render dePie(n)}</div>
              {/each}
            </div>
          {/snippet}
          {@render seccion('Esquinas', '', esquinas)}
          {#snippet alturas()}
            <div class="flex items-end gap-3.5">
              {#each ALTURAS as [n, c] (n)}
                <div class="flex flex-col items-center gap-1"><span class="w-16 rounded-control border border-borde-control bg-superficie {c}"></span>{@render dePie(n)}</div>
              {/each}
            </div>
          {/snippet}
          {@render seccion('Alturas', '', alturas)}
          {#snippet foco()}
            <div class="flex items-center gap-5">
              <span class="p-1.5"><span class="flex h-9 items-center rounded-control border border-borde-control px-3 text-control font-semibold outline-2 outline-offset-2 outline-azul">Sobre claro</span></span>
              <span class="rounded-control bg-azul p-2.5"><span class="flex h-8.5 items-center rounded-control px-3 text-control font-semibold text-white outline-2 outline-offset-2 outline-amarillo">Sobre azul</span></span>
            </div>
            {@render nota('El foco siempre se ve: 2 px a 2 px del borde. Cambios de 120 a 160 ms, solo color y opacidad; sin animaciones si el sistema pide reducirlas.')}
          {/snippet}
          {@render seccion('Foco y movimiento', '', foco)}
          {#snippet iconos()}
            <div class="flex flex-wrap gap-3">
              {#each Object.keys(ICONOS) as n (n)}
                <span class="flex flex-col items-center gap-1" title={n}><Icono nombre={n as NombreIcono} tamano={20} />{@render dePie(n)}</span>
              {/each}
            </div>
          {/snippet}
          {@render seccion('Íconos', '', iconos)}
        </div>
      </div>
    </div>
  {:else if hoja === 's2'}
    <div class="flex flex-col gap-3 p-5">
      {@render titulo('Botones y campos', 'Controles de 28 a 40 px, pensados para mouse y teclado')}
      <div class="flex gap-3">
        {#snippet botones()}
          {#each BOTONES as b (b.variante)}
            <div class="flex items-start gap-4.5">
              {#each [['Normal', ''], ['Con foco', 'outline-2 outline-offset-2 outline-azul']] as [n, c] (n)}
                <div class="flex flex-col items-start gap-1"><Boton variante={b.variante} icono={b.icono} class={c}>{b.texto}</Boton>{@render dePie(n)}</div>
              {/each}
              <div class="flex flex-col items-start gap-1"><Boton variante={b.variante} icono={b.icono} disabled>{b.texto}</Boton>{@render dePie('Deshabilitado')}</div>
            </div>
          {/each}
          {@render nota('Un solo botón principal por pantalla o ventana. Los atajos no se escriben en el botón: aparecen al mantener Alt o en la ayuda.')}
        {/snippet}
        {@render seccion('Botones', 'flex-[1.3]', botones)}
        {#snippet especiales()}
          <div class="flex flex-wrap items-end gap-x-5 gap-y-4">
            <div class="flex flex-col items-start gap-1"><Boton variante="principal" tamano="cobrar">Cobrar</Boton>{@render dePie('Cobrar: único botón grande')}</div>
            <div class="flex flex-col items-start gap-1"><Boton tamano="renglon" soloIcono icono="mas" nombre="Sumar uno" />{@render dePie('Solo ícono, con nombre')}</div>
            <div class="flex flex-col items-start gap-1"><Boton icono="abajo">Más</Boton>{@render dePie('Con menú')}</div>
            <div class="flex flex-col items-start gap-1"><Boton variante="punteado" tamano="codigo" icono="mas">Agregar otro pago</Boton>{@render dePie('Agregar a una lista')}</div>
          </div>
          <div class="con-teclas flex flex-wrap gap-3.5 pt-2">
            <Boton icono="buscar" atajo="M">Buscar</Boton>
            <Boton icono="porcentaje" atajo={['D', 'E']}>Descuento o recargo</Boton>
            <Boton variante="principal" atajo="Espacio">Cobrar</Boton>
          </div>
          {@render nota('Con Alt apretado (acá forzado).')}
        {/snippet}
        {@render seccion('Botones especiales', 'flex-1', especiales)}
      </div>
      {#snippet campos()}
        <div class="flex flex-wrap items-start gap-4">
          <Campo rotulo="Normal" value="Coca-Cola" class="w-47.5" />
          <Campo rotulo="Con error" value="abc" error="Escribí solo números." class="w-47.5" />
          <Campo rotulo="Deshabilitado" value="1042" disabled class="w-47.5" />
          <Campo rotulo="Con unidad" value="2.480" unidad="$" class="w-47.5" />
          <Campo rotulo="Vacío con ayuda" placeholder="Ej.: 7790895000997" ayuda="El de la etiqueta." class="w-47.5" />
          <Campo rotulo="Grande" value="1.367,50" unidad="$" tamano="grande" class="w-47.5" />
        </div>
        {@render nota('El rótulo va siempre arriba y a la vista. El error se explica debajo, en una frase, y dice cómo arreglarlo. Enter confirma y Esc cierra.')}
      {/snippet}
      {@render seccion('Campos', '', campos)}
      {#snippet camposEspeciales()}
        <div class="flex flex-wrap items-end gap-5">
          <div class="flex flex-col gap-1"><CampoCodigo class="w-95" />{@render dePie('Código de la caja: siempre con borde azul')}</div>
          <div class="flex flex-col gap-1"><Buscador etiqueta="Buscar por nombre o código" class="w-65" />{@render dePie('Buscador')}</div>
          <div class="flex flex-col gap-1">
            <ListaElegir etiqueta="Categoría" bind:value={rubro} opciones={[{ id: 'Gaseosas', nombre: 'Gaseosas' }, { id: 'Lácteos', nombre: 'Lácteos' }]} class="w-47.5" />
            {@render dePie('Lista para elegir')}
          </div>
          <div class="flex flex-col gap-1"><CampoPin bind:value={pin} />{@render dePie('PIN: un solo campo, con el teclado')}</div>
        </div>
      {/snippet}
      {@render seccion('Campos especiales', '', camposEspeciales)}
      {#snippet elegir()}
        <div class="flex flex-wrap items-start gap-7">
          <div class="flex flex-col gap-1">
            <FilaBotones
              etiqueta="Medio de pago"
              elegido={medio}
              onElegir={(m) => (medio = m)}
              opciones={[
                { id: 'efectivo', nombre: 'Efectivo' },
                { id: 'transferencia', nombre: 'Transferencia' },
                { id: 'qr', nombre: 'QR' },
                { id: 'tarjeta', nombre: 'Tarjeta' },
                { id: 'fiado', nombre: 'Fiado' },
              ]}
            />
            {@render dePie('Una entre pocas, a la vista')}
            <FilaBotones
              etiqueta="Filtro"
              variante="pildoras"
              elegido={medio}
              onElegir={(m) => (medio = m)}
              opciones={[
                { id: 'efectivo', nombre: 'Todos' },
                { id: 'transferencia', nombre: 'Pesables' },
                { id: 'qr', nombre: 'De baja' },
              ]}
            />
            {@render dePie('Filtros')}
          </div>
          <div class="flex flex-col gap-1">
            <Circulos
              rotulo="Cuenta"
              rotuloOculto
              elegido={cuenta}
              onElegir={(c) => (cuenta = c)}
              opciones={[
                { id: 'local', nombre: 'Mercado Pago · Local' },
                { id: 'verduleria', nombre: 'Mercado Pago · Verdulería' },
              ]}
            />
            {@render dePie('Una entre varias, con detalle')}
          </div>
          <div class="flex flex-col items-start gap-1.5">
            <Casilla bind:checked={imprimir} texto="Imprimir el ticket" />
            <Casilla bind:checked={facturar} texto="Facturar el efectivo" />
            {@render dePie('Sí o no')}
          </div>
          <div class="flex flex-col items-start gap-1.5">
            <Llave texto="Fiado" prendida={fiado} onCambiar={(v) => (fiado = v)} />
            <Llave texto="Control de stock" prendida={stock} onCambiar={(v) => (stock = v)} />
            {@render dePie('Prender o apagar una función')}
          </div>
        </div>
      {/snippet}
      {@render seccion('Elegir', '', elegir)}
    </div>
  {:else if hoja === 's3'}
    <div class="flex flex-col gap-3 p-5">
      {@render titulo('Tablas, fichas, ventanas y avisos', 'Las piezas con las que se arma cada pantalla')}
      <div class="flex gap-3">
        {#snippet tabla()}
          <Tabla
            etiqueta="Ejemplo de tabla"
            columnas={COLUMNAS}
            filas={PRODUCTOS}
            clave={(p) => p.id}
            nombreFila={(p) => p.nombre}
            {orden}
            onOrdenar={(c) => (orden = { columna: c, descendente: orden.columna === c && !orden.descendente })}
            elegida={elegido}
            onElegir={(p) => (elegido = p.id)}
            {seleccion}
            onSeleccionar={marcar}
          >
            {#snippet celda(p, c)}
              {#if c.id === 'precio'}<b>{p.precio}</b>
              {:else if c.id === 'nombre'}{p.nombre}
              {:else}<span class="text-detalle font-normal text-tinta-suave">{c.id === 'rubro' ? p.rubro : p.cambio}</span>{/if}
            {/snippet}
          </Tabla>
          {@render nota('Renglones de 36 px. Se ordena tocando el encabezado. El elegido lleva fondo, barra azul y negrita; el anillo es solo del foco de teclado.')}
        {/snippet}
        {@render seccion('Tabla', 'flex-[1.4]', tabla)}
        {#snippet lista()}
          <Lista etiqueta="Clientes">
            <ItemLista titulo="Marta Giménez" detalle="Debe desde el 02/12 · 3 compras" importe="$18.400" elegido onclick={() => {}} />
            <ItemLista titulo="Jorge Sosa" detalle="Al día · última compra ayer" importe="$0" onclick={() => {}} />
            <ItemLista titulo="Kiosco La Esquina" detalle="Debe desde el 28/11 · 5 compras" importe="$42.150" onclick={() => {}}>
              {#snippet inicio()}<EtiquetaRubro rubro="Almacén" tamano={18} />{/snippet}
            </ItemLista>
          </Lista>
          {@render nota('Para elegir uno y ver su ficha al lado. Dos renglones: nombre y un detalle.')}
        {/snippet}
        {@render seccion('Lista', 'flex-1', lista)}
      </div>
      <div class="flex gap-3">
        {#snippet ficha()}
          <BloqueFicha titulo="Precio">
            <TarjetaNumero amarilla rotulo="Precio de venta" valor="$3.950" tamano="precio" />
            <div class="flex gap-2">
              <Campo rotulo="Costo" value="2.480" unidad="$" class="flex-1" />
              <Campo rotulo="Margen" value="30" unidad="%" class="flex-1" />
            </div>
          </BloqueFicha>
          <div class="flex gap-3">
            <TarjetaNumero rotulo="Vendido hoy · 75 ventas" valor="$735.050" class="flex-1">
              <Estado tono="listo" texto="+6,8 % que el martes" />
            </TarjetaNumero>
            <TarjetaNumero rotulo="Efectivo en el cajón" valor="$267.500" class="flex-1">
              {#snippet accion()}<Boton tamano="chico">Ver el turno</Boton>{/snippet}
            </TarjetaNumero>
          </div>
          {@render nota('Todo a la vista, sin plegables. El bloque lleva título azul sobre una línea; el dato principal va en amarillo.')}
        {/snippet}
        {@render seccion('Ficha y tarjetas de número', 'flex-1', ficha)}
        {#snippet ventanas()}
          <div class="flex flex-wrap gap-2">
            <Boton data-testid="muestra-abrir-ventana" onclick={() => (ventana = true)}>Abrir la ventana</Boton>
            <Boton data-testid="muestra-abrir-pin" icono="candado" onclick={() => (ventanaPin = true)}>Abrir la ventana del PIN</Boton>
          </div>
          {@render nota('Título que dice qué pasa, una frase con la consecuencia y el botón con el mismo verbo. Esc cierra.')}
        {/snippet}
        {@render seccion('Ventana', 'flex-1', ventanas)}
      </div>
      <div class="flex gap-3">
        {#snippet avisos()}
          <Aviso tipo="info" titulo="Llevando 100 g de queso cremoso: $300 menos." texto="Porque lleva jamón cocido." accion={{ texto: 'Agregar' }} />
          <Aviso tipo="listo" titulo="Venta cobrada." texto="Vuelto $1.367,50." />
          <Aviso tipo="atencion" titulo="1 venta sin facturar." texto="ARCA no respondió; se reintenta sola." accion={{ texto: 'Ir a Facturas' }} />
          <Aviso tipo="error" titulo="No se imprimió el ticket." texto="Revisá que la impresora esté prendida." accion={{ texto: 'Reimprimir' }} />
          <Aviso tipo="sin-internet" titulo="Sin internet." texto="Efectivo, fiado y medios a mano siguen andando." />
          {@render nota('Cinco tipos, siempre con ícono, qué pasó y qué se puede hacer. En la caja se muestra de a uno.')}
        {/snippet}
        {@render seccion('Avisos', 'flex-[1.4]', avisos)}
        <div class="flex flex-1 flex-col gap-3">
          {#snippet vacio()}
            <EstadoVacio icono="codigo" titulo="El ticket está vacío" texto="Escaneá un producto, escribí su código o elegilo de los rápidos." />
          {/snippet}
          {@render seccion('Estado vacío', '', vacio)}
          {#snippet etiquetas()}
            <div class="flex flex-wrap items-center gap-3.5">
              <EtiquetaRubro rubro="Fiambrería" />
              <EtiquetaModo modo="escaneo" />
              <EtiquetaModo modo="ventana" />
              <Contador>2 nuevos</Contador>
              <Estado tono="listo" texto="Facturado" />
              <Estado tono="atencion" texto="En trámite" />
              <Estado tono="espera" texto="Esperando" />
              <Estado tono="apagado" texto="De baja" />
              <Estado tono="error" texto="Vencido 15/12" />
              <Tecla tecla="W" />
            </div>
          {/snippet}
          {@render seccion('Etiquetas', '', etiquetas)}
        </div>
      </div>
      {#snippet menu()}
        <div class="flex min-h-80 items-start gap-4">
          <Menu texto="Caja y turno" items={MENU} alinear="izquierda" />
          {@render nota('Agrupa acciones poco frecuentes. Borde, sin sombra. Flechas y Enter para moverse.')}
        </div>
      {/snippet}
      {@render seccion('Menú', '', menu)}
    </div>
  {:else}
    <div class="flex h-screen">
      <div class="order-2 flex min-w-0 flex-1 flex-col">
        <EncabezadoPantalla titulo="Productos">
          {#snippet junto()}<EtiquetaModo modo="escaneo" />{/snippet}
          {#snippet pestanas()}
            <Pestanas
              etiqueta="Secciones"
              elegida={pestana}
              onElegir={(p) => (pestana = p)}
              pestanas={[
                { id: 'productos', nombre: 'Productos · 1.248' },
                { id: 'grupos', nombre: 'Grupos de precio · 14' },
                { id: 'categorias', nombre: 'Categorías y rubros' },
              ]}
            />
          {/snippet}
          {#snippet acciones()}<Boton tamano="encabezado" variante="principal" icono="mas">Nuevo producto</Boton>{/snippet}
        </EncabezadoPantalla>
        <div class="flex flex-col gap-3 p-3">
          <Panel titulo="Productos rápidos" class="max-w-120">
            {#snippet acciones()}<Boton tamano="chico">Ordenar</Boton>{/snippet}
            <Pestanas
              variante="llena"
              etiqueta="Rubros"
              elegida={panel}
              onElegir={(p) => (panel = p)}
              pestanas={[
                { id: 'usados', nombre: 'Más usados' },
                { id: 'fiambreria', nombre: 'Fiambrería' },
                { id: 'panaderia', nombre: 'Panadería' },
                { id: 'verduleria', nombre: 'Verdulería' },
                { id: 'otros', nombre: 'Otros' },
              ]}
            />
          </Panel>
          {@render nota('Menú: 148 px (124 a 1024). Encabezado de pantalla: título, pestañas y a la derecha las acciones, la principal última.')}
        </div>
      </div>
      <MenuLateral
        items={ITEMS}
        activa="caja"
        marca="El Molino"
        usuario="Ana · Cajero"
        detalle="Turno desde las 08:02"
        avisos={{ 'cobros-recibidos': { valor: 2, tipo: 'numero' }, 'facturacion-pendiente': { valor: 1, tipo: 'icono' } }}
        class="order-1"
      />
    </div>
  {/if}
</div>

{#if ventana}
  <Ventana titulo="Anular la venta 1.284" onCerrar={() => (ventana = false)}>
    <span class="text-control">Se devuelven <b>$30.632,50</b> y la venta queda anulada. No se puede deshacer.</span>
    <span class="flex items-center gap-2 text-detalle text-tinta-suave"><Icono nombre="candado" />Pide el PIN del Dueño y queda registrado.</span>
    {#snippet pie()}
      <Boton onclick={() => (ventana = false)}>Volver</Boton>
      <Boton variante="peligro-lleno" data-foco-inicial onclick={() => (ventana = false)}>Anular la venta</Boton>
    {/snippet}
  </Ventana>
{/if}
{#if ventanaPin}
  <VentanaPin
    pedido={{ que: 'abrir el cajón', para: 'Para', enviar: async () => ({ errorPin: 'PIN incorrecto.' }) }}
    onEnviandoChange={() => {}}
    onTerminar={() => (ventanaPin = false)}
    onCancelar={() => (ventanaPin = false)}
  />
{/if}
